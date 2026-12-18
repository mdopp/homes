package pages

import (
	"context"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"os"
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
		for _, k := range saugerKarten(v) {
			kb, ok := cfg.Plaetze.KarteBewahrt(v.Vacuum.EntityID, k)
			if k == v.AktiveKarte.State || e.von(v, k) != e.etage || !ok {
				continue
			}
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

// neueKarten asks an admin, at the top of the page, on which floor each
// of the robots' maps lies that is on none yet: its picture when Homes
// has one, the floors to choose, Speichern (hauskarteEtagen). Nothing for
// another person, without floors or without the store.
func neueKarten(r *http.Request, cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger, states []ha.State) string {
	if !isAdmin(r) || cfg.Plaetze == nil || len(e.reg.Floors) == 0 {
		return ""
	}
	esc := html.EscapeString
	var b strings.Builder
	for _, v := range vs {
		for _, k := range saugerKarten(v) {
			if e.von(v, k) != "" {
				continue
			}
			name, bild := fmt.Sprintf(sp.T(texte.HauskarteKarteName), k), ""
			if kb, ok := cfg.Plaetze.KarteBewahrt(v.Vacuum.EntityID, k); k == v.AktiveKarte.State && v.Karte != "" {
				name, bild = name+", "+sp.T(texte.HauskarteKarteGeladen), karteBild(v, states)
			} else if ok {
				bild = bewahrtBild(v, k, kb.Stand.Unix())
			}
			frage := fmt.Sprintf(sp.T(texte.HauskarteNeueKarte), v.Name(), name)
			b.WriteString(`<section class="karte neue-karte"><p><b>` + esc(frage) + `</b></p>`)
			if bild != "" {
				b.WriteString(`<img src="` + esc(bild) + `" alt="` + esc(fmt.Sprintf(sp.T(texte.SaugerKarteAlt), v.Name())) + `">`)
			}
			b.WriteString(`<form method=post action="` + HauskartePath + `?` + esc(e.q()) + `">` + verborgen("tun", "etagen") + verborgen("geraet", v.Vacuum.EntityID) +
				etageAuswahl(sp, e, v, k, ` required aria-label="`+esc(frage)+`"`) + `<button data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` + esc(sp.T(texte.RaeumeSpeichern)) + `</button></form></section>`)
		}
	}
	return b.String()
}
