package pages

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// HauskartePath is the house map (owner 2026-12-15: „eine Hauskarte auf
// Hausebene, nicht auf Roboterebene“): the map a robot vacuum drew of the
// home, fetched through Homes, „nur diesen Raum saugen“ for each room HA's
// mapping names, and, for an admin, that mapping itself: each of the
// robot's rooms to a room of the house, saved where HA's own dialog saves
// it (the vacuum's entity registry options), as Räume's standard speaker
// is saved in HA. The map is a figure with layers on top of the picture
// (.ebenen): the devices placed on it, and the Wi-Fi coverage
// (hauskarte_wlan.go).
const HauskartePath = "/hauskarte"

// Hauskarte is the page; a POST is an admin's mapping.
func Hauskarte(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != HauskartePath {
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/raeume", "Alle Räume"}.write(w, r, cfg)
			return
		}
		if r.Method == http.MethodPost && cfg.HA != nil {
			r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
			if t := r.FormValue("tun"); t == "platz" || t == "weg" { // a device placed on the map (owner 2026-12-16)
				hauskartePlatz(w, r, cfg)
				return
			}
			switch r.FormValue("tun") {
			case "karte-loeschen": // an admin deletes the robot's map (owner 2026-12-16)
				hauskarteLoeschen(w, r, cfg)
				return
			case "etagen": // an admin puts the robot's maps on the floors (owner 2026-12-16)
				hauskarteEtagen(w, r, cfg)
				return
			}
			hauskarteZuordnen(w, r, cfg)
			return
		}
		if !showOnly(w, r, "Hauskarte") {
			return
		}
		if cfg.HA == nil {
			notSetHA.write(w, r, cfg, "Räume")
			return
		}
		sp := texte.Von(r)
		var states []ha.State
		var err error
		var reg ha.Registry
		var ok bool
		fetch(r, func(ctx context.Context) { states, err = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) })
		ordnen := r.URL.Query().Get("ordnen") != "" && isAdmin(r) && cfg.Plaetze != nil
		b := familyHead(r, cfg, sp.T(texte.Hauskarte))
		var vs []sauger.Sauger
		if err == nil && ok {
			vs = sauger.Find(sp, states, reg, cfg.jetzt())
		}
		if !ordnen && r.URL.Query().Get("ausrichten") == "" { // live: a lamp switched elsewhere glows here by push, a window by the poll (sensors send no push); the map every few seconds while Robert drives
			b.WriteString(liveRefresh("seite", saugerKarteAlle(vs, erkennenTakt(cfg, 20))))
		}
		e := neueEtagen(reg, cfg.Plaetze, vs, r.URL.Query().Get("etage"))
		b.WriteString(saugerStyle + fahrenStyle + hauskarteStyle + platzStyle + etagenStyle + wlanStyle + bilderStyle + "<h1>" + html.EscapeString(sp.T(texte.Hauskarte)) + "</h1>" + etagenWahl(sp, e))
		switch {
		case err != nil || !ok:
			log.Printf("homes: hauskarte: states %v, registry read %v", err, ok)
			b.WriteString("<p class=k role=status>" + html.EscapeString(saysNoHouse) + "</p>")
		case len(vs) == 0:
			b.WriteString("<p class=k>" + html.EscapeString(sp.T(texte.HauskarteKeine)) + "</p>")
		}
		switch teil, ok := grundrissAusrichtenTeil(r, cfg, sp, e, vs, states); {
		case ok: // laying the floor's plan on the map (owner 2026-12-18)
			b.WriteString(teil + bilderSkript)
		case ordnen:
			b.WriteString(hauskarteEtage(r, cfg, sp, e, vs, states, ordnen) + ordnenSkript)
		default: // an admin's: where a new map lies, the floor's plan, the rooms' photos (owner 2026-12-18)
			b.WriteString(neueKarten(r, cfg, sp, e, vs, states) + hauskarteEtage(r, cfg, sp, e, vs, states, ordnen) + hauskarteBilder(r, cfg, sp, e, vs))
		}
		writePage(w, http.StatusOK, b)
	}
}

// hauskarteEtage is the floor shown: each robot whose loaded map is on
// it, else why there is no map; the floor's rooms; for an admin, the
// floors of the robots' maps, or how to make floors in HA.
func hauskarteEtage(r *http.Request, cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger, states []ha.State, ordnen bool) string {
	var b strings.Builder
	gezeigt := 0
	for _, v := range vs {
		if e.zeigt(v) {
			b.WriteString(hauskarteSauger(r, cfg, sp, v, states, e, len(vs) > 1, ordnen))
			gezeigt++
		}
	}
	if ordnen || len(vs) == 0 {
		return b.String()
	}
	if e.etage != "" {
		if bewahrt, ok := bewahrteKarte(cfg, sp, e, vs); gezeigt == 0 && ok { // the floor's map as Homes kept it, while another is loaded (owner 2026-12-18)
			b.WriteString(bewahrt)
		} else if gezeigt == 0 {
			b.WriteString(etageOhneKarte(sp, e, vs))
		}
		b.WriteString(etageRaeume(sp, e))
	}
	if !isAdmin(r) || cfg.Plaetze == nil {
		return b.String()
	}
	if e.etage == "" {
		return b.String() + etagenForm(sp, e, vs[0], cfg.HAPublicURL, false)
	}
	for _, v := range vs {
		if !e.zeigt(v) { // a robot whose map is on this floor has the form under its map
			b.WriteString(etagenForm(sp, e, v, cfg.HAPublicURL, r.URL.Query().Get("etagen-gespeichert") == v.Vacuum.EntityID))
		}
	}
	return b.String()
}

// hauskarteSauger is one robot's part of the page: its map, its rooms, an
// admin's mapping of them, all of the floor shown.
func hauskarteSauger(r *http.Request, cfg StartConfig, sp texte.Sprache, v sauger.Sauger, states []ha.State, e etagenBlick, mehrere, ordnen bool) string {
	namen := e.namen()
	var raeume []sauger.Raum
	var rerr, zerr error
	var z sauger.Zuordnung
	admin := isAdmin(r)
	reads := []func(context.Context){func(ctx context.Context) { raeume, rerr = v.Raeume(ctx, cfg.HA, namen) }}
	if admin && v.KannRaeume() {
		reads = append(reads, func(ctx context.Context) { z, zerr = v.ZuordnungLesen(ctx, cfg.HA) })
	}
	fetch(r, reads...)
	if rerr != nil || zerr != nil {
		log.Printf("homes: hauskarte %s: rooms %v, mapping %v", v.Vacuum.EntityID, rerr, zerr)
	}
	var b strings.Builder
	if mehrere {
		b.WriteString("<h2>" + html.EscapeString(v.Name()) + "</h2>")
	}
	if seit, stumm := v.Stumm(); stumm { // the map shows where it last was, not where it is (owner 2026-12-17)
		b.WriteString("<p class=k>" + html.EscapeString(v.Name()+": "+sauger.StummText(sp, seit, cfg.jetzt())) + "</p>" + saugerStummHinweis(sp, v))
	}
	if v.Karte == "" {
		b.WriteString("<p class=k>" + html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerKeineKarte), v.Name())) + "</p>")
	} else {
		var w wlanTeil
		if !ordnen && wlanFuer(cfg, e, v) {
			w = hauskarteWLAN(r, cfg, sp, v, e)
		}
		if !ordnen && admin && cfg.Plaetze != nil {
			w = grundrissEbene(r, cfg, sp, v, e, w)
		}
		b.WriteString(hauskarteFigur(sp, v, states, e, cfg.Plaetze, ordnen, admin, w))
	}
	if ordnen {
		return b.String() // the edit mode is the map and its tray alone
	}
	if admin && cfg.Plaetze != nil && len(e.reg.Floors) > 0 { // which floor the map is on, right under it (owner 2026-12-16: „ich kann nicht sagen wohin eine Karte gehört“)
		b.WriteString(etagenForm(sp, e, v, cfg.HAPublicURL, r.URL.Query().Get("etagen-gespeichert") == v.Vacuum.EntityID))
	}
	b.WriteString(saugerRaeume(sp, v, raeume, rerr, admin, HauskartePath))
	if admin && v.KannRaeume() {
		b.WriteString(hauskarteForm(sp, v, z, zerr, namen, r.URL.Query().Get("gespeichert") == v.Vacuum.EntityID))
	}
	if admin {
		b.WriteString(hauskarteLoeschenTeil(sp, v, r.URL.Query().Get("karte-geloescht") == v.Vacuum.EntityID))
	}
	b.WriteString(`<p><a href="` + html.EscapeString(cards.ThingPage(v.Vacuum.EntityID)) + `">` + html.EscapeString(v.Name()) + `</a></p>`)
	return b.String()
}

// hauskarteFigur is the map with its layers over it: the Wi-Fi coverage
// when it is switched on (w: its chip above, its legend under the map),
// the devices placed on it, live; then the way into the edit mode for an
// admin, or the edit mode's tray.
func hauskarteFigur(sp texte.Sprache, v sauger.Sauger, states []ha.State, e etagenBlick, store *plaetze.Store, ordnen, admin bool, w wlanTeil) string {
	reg, ps := e.reg, map[string]plaetze.Platz{}
	etage, eigene := e.platzEtage(v)
	if store != nil {
		var err error
		if ps, err = store.Auf(v.Karte, etage, eigene); err != nil {
			log.Printf("homes: hauskarte: places: %v", err)
		}
	}
	var b strings.Builder
	if ordnen {
		b.WriteString(`<h2>` + html.EscapeString(sp.T(texte.HauskarteOrdnen)) + `</h2>`)
	}
	b.WriteString(`<p class=k>` + html.EscapeString(fmt.Sprintf(sp.T(texte.HauskarteHinweis), v.Name())) + `</p>` + w.chip + `<figure class="hauskarte` + map[bool]string{true: " ordnen"}[ordnen] +
		`" data-karte="` + html.EscapeString(v.Karte) + `" data-etage="` + html.EscapeString(etage) + `" data-speichert="` + html.EscapeString(sp.T(texte.HauskarteSpeichert)) + `" data-fehler="` +
		html.EscapeString(sp.T(texte.HauskartePlatzFehler)) + `"><img src="` + html.EscapeString(karteBild(v, states)) + `" alt="` +
		html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerKarteAlt), v.Name())) + `" draggable=false><div class=ebenen>` + w.plan + `<div class="ebene wlan"` + map[bool]string{true: " hidden"}[w.ebene == ""] + `>` + w.ebene + `</div><div class="ebene geraete">` +
		hauskartePunkte(sp, states, reg, ps, ordnen) + `</div></div></figure>` + w.unter)
	switch {
	case ordnen:
		b.WriteString(hauskarteAblage(sp, states, e, ps))
	case store == nil:
	case admin:
		if len(ps) == 0 {
			b.WriteString(`<p class=k>` + html.EscapeString(sp.T(texte.HauskarteKeinePlaetze)) + `</p>`)
		}
		b.WriteString(`<p><a href="` + html.EscapeString(HauskartePath+"?ordnen=1"+map[bool]string{true: "&" + e.q()}[e.etage != ""]) + `">` + html.EscapeString(sp.T(texte.HauskarteOrdnen)) + `</a></p>`)
	case len(ps) == 0:
		b.WriteString(`<p class=k>` + html.EscapeString(sp.T(texte.HauskarteKeinePlaetze)+" "+sp.T(texte.HauskarteOrdnenAdmin)) + `</p>`)
	}
	return b.String()
}

// karteBild is v's map picture through Homes, its address new when HA has
// a new picture: where the robot is now.
func karteBild(v sauger.Sauger, states []ha.State) string {
	if i := indexOfState(states, v.Karte); i >= 0 {
		return cards.ThingPage(v.Vacuum.EntityID) + saugerKartePfad + "?v=" + url.QueryEscape(states[i].State)
	}
	return cards.ThingPage(v.Vacuum.EntityID) + saugerKartePfad
}

// indexOfState is where id is in states; -1 when it is not.
func indexOfState(states []ha.State, id string) int {
	return slices.IndexFunc(states, func(s ha.State) bool { return s.EntityID == id })
}

// areaNamen is an area's id → its name.
func areaNamen(reg ha.Registry) map[string]string {
	out := map[string]string{}
	for name, id := range reg.AreaIDs {
		out[id] = name
	}
	return out
}

// hauskarteForm is the mapping: each of the robot's rooms with a choice of
// the house's rooms, one Speichern.
func hauskarteForm(sp texte.Sprache, v sauger.Sauger, z sauger.Zuordnung, err error, namen map[string]string, gespeichert bool) string {
	var b strings.Builder
	b.WriteString(`<section class="karte hauskarte-zuordnen" id=zuordnen><h2>` + html.EscapeString(sp.T(texte.RaeumeZuordnen)) + `</h2>`)
	if err != nil {
		b.WriteString(`<p class=k role=status>` + html.EscapeString(fmt.Sprintf(sp.T(texte.RaeumeStumm), v.Name())) + `</p></section>`)
		return b.String()
	}
	areas := slices.SortedFunc(maps.Keys(namen), func(a, c string) int { return cmp.Compare(namen[a], namen[c]) })
	gruppen := map[string]bool{}
	for _, s := range z.Segmente {
		gruppen[s.Group] = true
	}
	b.WriteString(`<p class=k>` + html.EscapeString(fmt.Sprintf(sp.T(texte.RaeumeZuordnenHinweis), v.Name())) + `</p><form method=post action=` + HauskartePath +
		`><input type=hidden name=geraet value="` + html.EscapeString(v.Vacuum.EntityID) + `">`)
	for _, s := range z.Segmente {
		label := s.Name
		if len(gruppen) > 1 && s.Group != "" {
			label += " · " + s.Group
		}
		b.WriteString(`<label class=zuordnung><span>` + html.EscapeString(label) + `</span><select name="seg.` + html.EscapeString(s.ID) + `"><option value="">` +
			html.EscapeString(sp.T(texte.RaeumeKeiner)) + `</option>`)
		for _, a := range areas {
			sel := map[bool]string{true: " selected"}[z.Area[s.ID] == a]
			b.WriteString(`<option value="` + html.EscapeString(a) + `"` + sel + `>` + html.EscapeString(namen[a]) + `</option>`)
		}
		b.WriteString(`</select></label>`)
	}
	b.WriteString(`<button data-laeuft="` + html.EscapeString(sp.T(texte.RaeumeSpeichert)) + `">` + html.EscapeString(sp.T(texte.RaeumeSpeichern)) + `</button></form>`)
	if gespeichert {
		b.WriteString(`<p class=k role=status>` + html.EscapeString(sp.T(texte.RaeumeGespeichert)) + `</p>`)
	}
	b.WriteString(`</section>`)
	return b.String()
}

// hauskarteZuordnen saves an admin's mapping in HA, from Homes' own page;
// then the page again, saying „Gespeichert.“. A room or an area that is
// gone since the page was drawn is a 409; HA not taking it a 502, each
// with its sentence (the page script shows it where the button was).
func hauskarteZuordnen(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	if !fromHomes(r) || !isAdmin(r) {
		http.Error(w, "Die Räume des Saugroboters ordnet ein Admin zu, auf Homes' eigener Seite.", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Das Formular ist nicht lesbar.", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	states, err := cfg.HA.States(ctx)
	reg, ok := cfg.HA.CachedRegistry(ctx)
	if err != nil || !ok {
		http.Error(w, saysNoHouse, http.StatusServiceUnavailable)
		return
	}
	sp := texte.Von(r)
	id := r.PostForm.Get("geraet")
	v, found := sauger.Of(sp, states, reg, id, cfg.jetzt())
	if !found {
		http.Error(w, "Diesen Saugroboter gibt es nicht mehr. Lade die Seite neu.", http.StatusConflict)
		return
	}
	wahl := map[string]string{}
	for k, vals := range r.PostForm {
		if seg, ok := strings.CutPrefix(k, "seg."); ok && len(vals) == 1 {
			wahl[seg] = vals[0]
		}
	}
	if err := v.ZuordnungSetzen(ctx, cfg.HA, wahl, areaNamen(reg)); err != nil {
		log.Printf("homes: hauskarte %s: mapping: %v", id, err)
		if errors.Is(err, sauger.ErrUnbekannt) {
			http.Error(w, "Die Räume haben sich inzwischen geändert. Lade die Seite neu und ordne sie noch einmal zu.", http.StatusConflict)
			return
		}
		http.Error(w, sp.T(texte.RaeumeFehler), http.StatusBadGateway)
		return
	}
	http.Redirect(w, r, HauskartePath+"?gespeichert="+id+"#zuordnen", http.StatusSeeOther)
}

// hauskarteStyle: the map as wide as the page, its layers over it; the
// mapping's rows; deleting the map in the colour of danger.
const hauskarteStyle = `<style>.hauskarte{position:relative;margin:0 0 16px}.hauskarte img{display:block;width:100%;height:auto;max-height:80vh;object-fit:contain;border-radius:14px;background:var(--card)}
.hauskarte .ebenen{position:absolute;inset:0;pointer-events:none}.hauskarte.ordnen img{touch-action:none}.hauskarte-zuordnen form,.hauskarte-etagen form{display:grid;gap:10px}.hauskarte-zuordnen .zuordnung,.hauskarte-etagen .zuordnung{display:grid;grid-template-columns:1fr auto;gap:8px;align-items:center}
.hauskarte-loeschen{margin:16px 0}.hauskarte-loeschen button.gefahr{color:var(--bad)}.hauskarte-loeschen form button.gefahr{background:var(--bad);color:var(--bg)}</style>`
