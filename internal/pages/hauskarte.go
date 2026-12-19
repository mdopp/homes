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
			case "etagen": // an admin puts a robot's map on the floor (owner 2026-12-16)
				hauskarteEtagen(w, r, cfg)
			default:
				hauskarteZuordnen(w, r, cfg)
			}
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
		q := r.URL.Query()
		ordnen, einrichten := q.Get("ordnen") != "" && isAdmin(r) && cfg.Plaetze != nil, q.Get("einrichten") != "" && isAdmin(r)
		b := familyHead(r, cfg, sp.T(texte.Hauskarte))
		var vs []sauger.Sauger
		if err == nil && ok {
			vs = sauger.Find(sp, states, reg, cfg.jetzt())
			kartenEntscheiden(r, cfg, reg, vs) // where a map lies, as far as Homes can tell itself (owner 2026-12-19)
		}
		if !ordnen && q.Get("ausrichten") == "" { // live: a lamp switched elsewhere glows here by push, a window by the poll (sensors send no push); the map every few seconds while Robert drives
			b.WriteString(liveRefresh("seite", saugerKarteAlle(vs, erkennenTakt(cfg, 20))))
		}
		e := neueEtagen(reg, cfg.Plaetze, vs, q.Get("etage"))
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
		case einrichten: // the whole setup, behind „Einrichtung ansehen“ (owner 2026-12-19)
			b.WriteString(einrichtenAnsicht(r, cfg, sp, e, vs, states))
		default: // the floor; for an admin its next step of the setup (owner 2026-12-19)
			b.WriteString(hauskarteEtage(r, cfg, sp, e, vs, states, ordnen) + einrichtenKarte(r, cfg, sp, e, vs, states))
		}
		writePage(w, http.StatusOK, b)
	}
}

// hauskarteEtage is the floor shown: each robot whose loaded map is on
// it, else the map Homes kept of it or why there is none; the floor's rooms.
func hauskarteEtage(r *http.Request, cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger, states []ha.State, ordnen bool) string {
	var b strings.Builder
	gezeigt := 0
	for _, v := range vs {
		if e.zeigt(v) {
			b.WriteString(hauskarteSauger(r, cfg, sp, v, states, e, len(vs) > 1, ordnen))
			gezeigt++
		}
	}
	if ordnen || len(vs) == 0 || e.etage == "" {
		return b.String()
	}
	if bewahrt, ok := bewahrteKarte(cfg, sp, e, vs); gezeigt == 0 && ok { // the floor's map as Homes kept it, while another is loaded (owner 2026-12-18)
		b.WriteString(bewahrt)
	} else if gezeigt == 0 {
		b.WriteString(etageOhneKarte(sp, e, vs))
	}
	return b.String() + etageRaeume(sp, e)
}

// hauskarteSauger is one robot's part of the floor: its map, its rooms.
func hauskarteSauger(r *http.Request, cfg StartConfig, sp texte.Sprache, v sauger.Sauger, states []ha.State, e etagenBlick, mehrere, ordnen bool) string {
	var raeume []sauger.Raum
	var rerr error
	admin := isAdmin(r)
	fetch(r, func(ctx context.Context) { raeume, rerr = v.Raeume(ctx, cfg.HA, e.namen()) })
	if rerr != nil {
		log.Printf("homes: hauskarte %s: rooms %v", v.Vacuum.EntityID, rerr)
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
	return b.String() + saugerRaeume(sp, v, raeume, rerr, admin, HauskartePath) + `<p><a href="` + html.EscapeString(cards.ThingPage(v.Vacuum.EntityID)) + `">` + html.EscapeString(v.Name()) + `</a></p>`
}

// hauskarteFigur is the map with its layers over it: the Wi-Fi coverage
// when it is switched on (w: its chip above, its legend under the map),
// the devices placed on it, live; then the edit mode's tray, or for
// another person that an admin places them.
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
	case store == nil || admin: // an admin's way to place them is a step of the setup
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
	http.Redirect(w, r, HauskartePath+"?einrichten=1&gespeichert="+url.QueryEscape(id)+"#zuordnen", http.StatusSeeOther)
}

// hauskarteStyle: the map as wide as the page, its layers over it; the
// mapping's rows; deleting the map in the colour of danger.
const hauskarteStyle = `<style>.hauskarte{position:relative;margin:0 0 16px}.hauskarte img{display:block;width:100%;height:auto;max-height:80vh;object-fit:contain;border-radius:14px;background:var(--card)}
.hauskarte .ebenen{position:absolute;inset:0;pointer-events:none}.hauskarte.ordnen img{touch-action:none}.hauskarte-zuordnen form,.hauskarte-etagen form,.einrichten form{display:grid;gap:10px}.hauskarte-zuordnen .zuordnung{display:grid;grid-template-columns:1fr auto;gap:8px;align-items:center}
.hauskarte-loeschen{margin:16px 0}.hauskarte-loeschen button.gefahr{color:var(--bad)}.hauskarte-loeschen form button.gefahr{background:var(--bad);color:var(--bg)}</style>`
