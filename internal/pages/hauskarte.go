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
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// HauskartePath is the house map (owner 2026-12-15: „eine Hauskarte auf
// Hausebene, nicht auf Roboterebene“): the map a robot vacuum drew of the
// home, fetched through Homes, „nur diesen Raum saugen“ for each room HA's
// mapping names, and, for an admin, that mapping itself: each of the
// robot's rooms to a room of the house, saved where HA's own dialog saves
// it (the vacuum's entity registry options), as Räume's standard speaker
// is saved in HA. The map is a figure with room for layers on top of the
// picture (.ebenen): a Wi-Fi coverage layer can go there later.
const HauskartePath = "/hauskarte"

// Hauskarte is the page; a POST is an admin's mapping.
func Hauskarte(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != HauskartePath {
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/raeume", "Alle Räume"}.write(w, r, cfg)
			return
		}
		if r.Method == http.MethodPost && cfg.HA != nil {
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
		b := familyHead(r, cfg, sp.T(texte.Hauskarte))
		b.WriteString(saugerStyle + fahrenStyle + hauskarteStyle + "<h1>" + html.EscapeString(sp.T(texte.Hauskarte)) + "</h1>")
		var vs []sauger.Sauger
		if err == nil && ok {
			vs = sauger.Find(sp, states, reg)
		}
		switch {
		case err != nil || !ok:
			log.Printf("homes: hauskarte: states %v, registry read %v", err, ok)
			b.WriteString("<p class=k role=status>" + html.EscapeString(saysNoHouse) + "</p>")
		case len(vs) == 0:
			b.WriteString("<p class=k>" + html.EscapeString(sp.T(texte.HauskarteKeine)) + "</p>")
		}
		for _, v := range vs {
			b.WriteString(hauskarteSauger(r, cfg, sp, v, reg, len(vs) > 1))
		}
		writePage(w, http.StatusOK, b)
	}
}

// hauskarteSauger is one robot's part of the page: its map, its rooms, an
// admin's mapping of them.
func hauskarteSauger(r *http.Request, cfg StartConfig, sp texte.Sprache, v sauger.Sauger, reg ha.Registry, mehrere bool) string {
	namen := areaNamen(reg)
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
	if v.Karte == "" {
		b.WriteString("<p class=k>" + html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerKeineKarte), v.Name())) + "</p>")
	} else {
		b.WriteString(`<p class=k>` + html.EscapeString(fmt.Sprintf(sp.T(texte.HauskarteHinweis), v.Name())) + `</p><figure class=hauskarte><img src="` +
			html.EscapeString(cards.ThingPage(v.Vacuum.EntityID)+saugerKartePfad) + `" alt="` + html.EscapeString(fmt.Sprintf(sp.T(texte.SaugerKarteAlt), v.Name())) +
			`"><div class=ebenen aria-hidden=true></div></figure>`)
	}
	b.WriteString(saugerRaeume(sp, v, raeume, rerr, admin, HauskartePath))
	if admin && v.KannRaeume() {
		b.WriteString(hauskarteForm(sp, v, z, zerr, namen, r.URL.Query().Get("gespeichert") == v.Vacuum.EntityID))
	}
	b.WriteString(`<p><a href="` + html.EscapeString(cards.ThingPage(v.Vacuum.EntityID)) + `">` + html.EscapeString(v.Name()) + `</a></p>`)
	return b.String()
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
	v, found := sauger.Of(sp, states, reg, id)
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

// hauskarteStyle: the map as wide as the page, its layers over it; the mapping's rows.
const hauskarteStyle = `<style>.hauskarte{position:relative;margin:0 0 16px}.hauskarte img{display:block;width:100%;height:auto;max-height:80vh;object-fit:contain;border-radius:14px;background:var(--card)}
.hauskarte .ebenen{position:absolute;inset:0;pointer-events:none}.hauskarte-zuordnen form{display:grid;gap:10px}.hauskarte-zuordnen .zuordnung{display:grid;grid-template-columns:1fr auto;gap:8px;align-items:center}</style>`
