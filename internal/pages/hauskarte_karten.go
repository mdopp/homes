package pages

import (
	"cmp"
	"context"
	"fmt"
	"html"
	"log"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// A robot's maps on the Hauskarte (owner 2026-12-18: „Die Karte von
// Robert sieht aus wie von der Fahrt im Büro. Und zeigt nur den Raum.“):
// HA's image shows only the map loaded, so each time Homes serves it, it
// keeps a copy of that map (package plaetze), when picture and map surely
// belong together (sauger.KarteStand). A floor whose map is not loaded
// shows that copy, with its age and why it is not live, nothing of the
// robot on it. A map no admin put on a floor is shown on none; an admin
// is asked at the top of the page where it lies.

// karteBewahren keeps bild (typ), just fetched for v, as v's loaded map
// when v read again still names that map and the picture is newer than
// its change; then drops the pictures of maps v no longer has.
func karteBewahren(ctx context.Context, cfg StartConfig, sp texte.Sprache, v sauger.Sauger, bild []byte, typ string) {
	if cfg.Plaetze == nil {
		return
	}
	states, err := cfg.HA.States(ctx)
	reg, ok := cfg.HA.CachedRegistry(ctx)
	nach, found := sauger.Of(sp, states, reg, v.Vacuum.EntityID, cfg.jetzt())
	stand, passt := v.KarteStand(nach)
	if err != nil || !ok || !found || !passt {
		return
	}
	id := v.Vacuum.EntityID
	if err := cfg.Plaetze.KarteBewahren(id, v.AktiveKarte.State, sauger.OhneRoboter(bild, typ), typ, stand); err != nil {
		log.Printf("homes: sauger %s: keeping map %q: %v", id, v.AktiveKarte.State, err)
	}
	if _, alle := v.AktiveKarte.Attributes["options"].([]any); alle {
		if err := cfg.Plaetze.KartenBehalten(id, saugerKarten(v)); err != nil {
			log.Printf("homes: sauger %s: maps gone: %v", id, err)
		}
	}
}

// bewahrteKarteSenden serves the picture kept of v's map karte; 404 for none.
func bewahrteKarteSenden(w http.ResponseWriter, r *http.Request, cfg StartConfig, v sauger.Sauger, karte string) {
	if cfg.Plaetze != nil {
		if kb, ok := cfg.Plaetze.KarteBewahrt(v.Vacuum.EntityID, karte); ok {
			if b, err := os.ReadFile(kb.Pfad); err == nil && sauger.KarteSenden(w, b, kb.Typ) {
				return
			}
		}
	}
	http.NotFound(w, r)
}

// bewahrteKarte is the floor shown with the last picture Homes kept of a
// robot's map on it, while the robot has another loaded: when it was
// drawn and why it is not live, above the picture alone; false for none.
func bewahrteKarte(cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger) (string, bool) {
	if cfg.Plaetze == nil {
		return "", false
	}
	_, loc := cfg.clock()
	esc := html.EscapeString
	for _, v := range vs {
		if k := gezeigteKarte(cfg, e, v); k != "" && k != v.AktiveKarte.State {
			kb, _ := cfg.Plaetze.KarteBewahrt(v.Vacuum.EntityID, k)
			return `<p class=k role=status>` + esc(fmt.Sprintf(sp.T(texte.HauskarteBewahrt), kb.Stand.In(loc).Format("02.01."), v.Name())) + `</p><figure class="hauskarte bewahrt"><img src="` +
				esc(bewahrtBild(v, k, kb.Stand.Unix())) + `" alt="` + esc(fmt.Sprintf(sp.T(texte.SaugerKarteAlt), v.Name())) + `"></figure>`, true
		}
	}
	return "", false
}

// bewahrtBild is where the picture kept of v's map k is served, its
// address new with each new picture.
func bewahrtBild(v sauger.Sauger, k string, stand int64) string {
	return cards.ThingPage(v.Vacuum.EntityID) + saugerKartePfad + "?karte=" + url.QueryEscape(k) + "&s=" + strconv.FormatInt(stand, 10)
}

// neueKarten asks an admin, at the top of the floor's page, whether one
// of a robot's maps that is on no floor yet is this floor's: their
// pictures to tap (karteWahl). Nothing for another person, without
// floors or without the store.
func neueKarten(r *http.Request, cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger, states []ha.State) string {
	if !isAdmin(r) || cfg.Plaetze == nil || len(e.reg.Floors) == 0 {
		return ""
	}
	var b strings.Builder
	for _, v := range vs {
		if neu := slices.DeleteFunc(saugerKarten(v), func(k string) bool { return e.von(v, k) != "" }); len(neu) > 0 {
			frage := fmt.Sprintf(sp.T(texte.HauskarteNeueKarte), v.Name(), texte.Anzahl(len(neu), sp.T(texte.HauskarteKarte), sp.T(texte.HauskarteKarten)), e.name(e.etage))
			b.WriteString(`<section class="karte neue-karte"><p><b>` + html.EscapeString(frage) + `</b></p>` + karteWahl(cfg, sp, e, v, states, neu) + `</section>`)
		}
	}
	return b.String()
}

// karteName is how map k is called: a name of digits only (the robot
// gave it none) is „Karte ohne Namen“, with its number apart.
func karteName(sp texte.Sprache, k string) (string, string) {
	if k != "" && strings.Trim(k, "0123456789") == "" {
		return sp.T(texte.HauskarteKarteOhneName), k
	}
	return fmt.Sprintf(sp.T(texte.HauskarteKarteName), k), ""
}

// karteNennen is map k's name in a sentence, a number after „Karte ohne Namen“.
func karteNennen(sp texte.Sprache, k string) string {
	n, nr := karteName(sp, k)
	return strings.TrimSpace(n + " " + nr)
}

// gezeigteKarte is the map of v the floor shown shows: the loaded one when
// it is on it, else the first on it Homes kept a picture of; "" for none.
func gezeigteKarte(cfg StartConfig, e etagenBlick, v sauger.Sauger) string {
	if e.von(v, v.AktiveKarte.State) == e.etage {
		return v.AktiveKarte.State
	}
	for _, k := range saugerKarten(v) {
		if _, ok := cfg.Plaetze.KarteBewahrt(v.Vacuum.EntityID, k); ok && e.von(v, k) == e.etage {
			return k
		}
	}
	return ""
}

// karteWahl is an admin's choice of the floor's map among v's maps
// karten (owner 2026-12-19: „Warum sortiere ich alle Ebenen ein wo ich
// doch angeblich gerade auf einer Ebene bin?“): one tile each, those whose
// name says this floor first, the one the floor shows chosen; when
// several are on it, which it shows. Taken (hauskarteEtagen), a map is
// this floor's alone.
func karteWahl(cfg StartConfig, sp texte.Sprache, e etagenBlick, v sauger.Sauger, states []ha.State, karten []string) string {
	esc := html.EscapeString
	karten = slices.Clone(karten)
	vorn := func(k string) int { return map[bool]int{false: 1}[e.namensEtage(k) == e.etage] }
	slices.SortStableFunc(karten, func(a, c string) int { return vorn(a) - vorn(c) })
	wahl, b := gezeigteKarte(cfg, e, v), ""
	if hier := slices.DeleteFunc(slices.Clone(karten), func(k string) bool { return e.von(v, k) != e.etage }); len(hier) > 1 {
		anzahl := texte.Anzahl(len(hier), sp.T(texte.HauskarteKarte), sp.T(texte.HauskarteKarten))
		b = `<p class=k>` + esc(fmt.Sprintf(sp.T(texte.HauskarteGleicheEtageKeine), anzahl)) + `</p>`
		if wahl != "" {
			b = `<p class=k>` + esc(fmt.Sprintf(sp.T(texte.HauskarteGleicheEtage), anzahl, karteNennen(sp, wahl))) + `</p>`
		}
	}
	if !slices.Contains(karten, wahl) && e.namensEtage(karten[0]) == e.etage {
		wahl = karten[0]
	}
	b += `<form method=post action="` + HauskartePath + `?` + esc(e.q()) + `">` + verborgen("tun", "etagen") + verborgen("geraet", v.Vacuum.EntityID) + verborgen("auf", e.etage) + `<div class=kacheln>`
	for _, k := range karten {
		b += karteKachel(cfg, sp, e, v, k, states, k == wahl)
	}
	return b + `</div><button data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` + esc(sp.T(texte.HauskarteKarteNehmen)) + `</button></form>`
}

// karteKachel is v's map k as a tile to tap: its picture, its name, when
// Homes last saw it or that it has none yet, the floor it is on when that
// is another, the floor its name says when that is yet another.
func karteKachel(cfg StartConfig, sp texte.Sprache, e etagenBlick, v sauger.Sauger, k string, states []ha.State, gewaehlt bool) string {
	esc := html.EscapeString
	n, nr := karteName(sp, k)
	b := `<label class=kachel><input type=radio name=karte value="` + esc(k) + `" required` + map[bool]string{true: " checked"}[gewaehlt] + `>`
	bild, zeilen := "", []string{}
	kb, ok := cfg.Plaetze.KarteBewahrt(v.Vacuum.EntityID, k)
	switch {
	case k == v.AktiveKarte.State:
		bild, zeilen = map[bool]string{true: karteBild(v, states)}[v.Karte != ""], append(zeilen, sp.T(texte.HauskarteKarteGeladen))
	case ok:
		_, loc := cfg.clock()
		bild, zeilen = bewahrtBild(v, k, kb.Stand.Unix()), append(zeilen, fmt.Sprintf(sp.T(texte.HauskarteZuletzt), kb.Stand.In(loc).Format("02.01.2006")))
	default:
		zeilen = append(zeilen, fmt.Sprintf(sp.T(texte.HauskarteKeinBild), v.Name()))
	}
	if bild != "" {
		b += `<img src="` + esc(bild) + `" alt="` + esc(fmt.Sprintf(sp.T(texte.SaugerKarteAlt), v.Name())) + `" loading=lazy>`
	}
	if f := e.von(v, k); f != "" && f != e.etage {
		zeilen = append(zeilen, fmt.Sprintf(sp.T(texte.HauskarteLiegtAuf), e.name(f)))
	}
	if sagt := e.namensEtage(k); sagt != "" && sagt != e.etage && sagt != e.von(v, k) {
		zeilen = append(zeilen, fmt.Sprintf(sp.T(texte.HauskarteNameSagt), e.name(sagt)))
	}
	b += `<b>` + esc(n) + map[bool]string{true: ` <small>` + esc(nr) + `</small>`}[nr != ""] + `</b>`
	for _, z := range zeilen {
		b += `<small>` + esc(z) + `</small>`
	}
	return b + `</label>`
}

// vergessene are v's maps on floor etage in gesetzt (its maps → floors)
// that v no longer names, by name; none while HA lists none of v's maps.
func vergessene(v sauger.Sauger, gesetzt map[string]string, etage string) []string {
	if _, alle := v.AktiveKarte.Attributes["options"].([]any); !alle {
		return nil
	}
	return slices.DeleteFunc(slices.Sorted(maps.Keys(gesetzt)), func(k string) bool { return gesetzt[k] != etage || slices.Contains(saugerKarten(v), k) })
}

// namensEtage is the floor map k's name says, its name or id alike
// („1.OG“ ≈ „1 OG“ ≈ 1_og); "" for none.
func (e etagenBlick) namensEtage(k string) string {
	gleich := strings.NewReplacer(".", "", " ", "", "_", "", "-", "")
	n := gleich.Replace(strings.ToLower(k))
	for _, f := range e.reg.Floors {
		if n != "" && (n == gleich.Replace(strings.ToLower(f.ID)) || n == gleich.Replace(strings.ToLower(f.Name))) {
			return f.ID
		}
	}
	return ""
}

// name is floor id's name, its id when it has none or HA does not have it.
func (e etagenBlick) name(id string) string {
	if i := slices.IndexFunc(e.reg.Floors, func(f ha.Floor) bool { return f.ID == id }); i >= 0 {
		return cmp.Or(e.reg.Floors[i].Name, id)
	}
	return id
}
