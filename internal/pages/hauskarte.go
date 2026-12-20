package pages

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log"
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
// Hausebene, nicht auf Roboterebene“; 2026-12-19: „Die Karte ist die
// Bedienung“): the map a robot vacuum drew of the home, fetched through
// Homes, floor pills on top, the layers switched on the map itself
// (Geräte, WLAN, Grundriss), under it „Durchs Haus gehen“. A tap on a room
// opens its sheet (hauskarte_blatt.go), a tap on a lamp switches it, a tap
// on Robert opens his. An admin's pencil turns the same map into the edit
// mode (?ordnen=1, hauskarte_einrichten.go); what is still open is one
// line above the map.
const HauskartePath = "/hauskarte"

// karteSicht is one view of the page: who asks, the house, the floor shown,
// the robots with their rooms of the house (raeume) and, for an admin, how
// their rooms are matched to the house's (z).
type karteSicht struct {
	r      *http.Request
	cfg    StartConfig
	sp     texte.Sprache
	e      etagenBlick
	vs     []sauger.Sauger
	states []ha.State
	admin  bool
	raeume map[string][]sauger.Raum
	rerr   map[string]error
	z      map[string]zuordnungStand
	erk    erkennenDaten // „Möbel erkennen“ as the Rundgang has it, asked once per page
}

// Hauskarte is the page; a POST is an admin's change.
func Hauskarte(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != HauskartePath {
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/raeume", "Alle Räume"}.write(w, r, cfg)
			return
		}
		if r.Method == http.MethodPost && cfg.HA != nil {
			r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
			switch r.FormValue("tun") {
			case "platz", "weg": // a device or a room placed on the map (owner 2026-12-16)
				hauskartePlatz(w, r, cfg)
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
		k := karteSicht{r: r, cfg: cfg, sp: texte.Von(r), admin: isAdmin(r)}
		var err error
		var reg ha.Registry
		var ok bool
		fetch(r, func(ctx context.Context) { k.states, err = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) })
		q := r.URL.Query()
		ordnen := q.Get("ordnen") != "" && k.admin && cfg.Plaetze != nil
		b := familyHead(r, cfg, k.sp.T(texte.Hauskarte))
		if err == nil && ok {
			k.vs = sauger.Find(k.sp, k.states, reg, cfg.jetzt())
			kartenEntscheiden(r, cfg, reg, k.vs) // where a map lies, as far as Homes can tell itself (owner 2026-12-19)
		}
		k.erk = erkennenHolen(r, cfg, k.admin)
		if !ordnen && q.Get("ausrichten") == "" { // live: a lamp switched elsewhere glows here by push, a window by the poll (sensors send no push); the map every few seconds while Robert drives
			b.WriteString(liveRefresh("seite", saugerKarteAlle(k.vs, erkennenTakt(k.erk, 20))))
		}
		k.e = neueEtagen(reg, cfg.Plaetze, k.vs, q.Get("etage"))
		k.lesen()
		b.WriteString(saugerStyle + fahrenStyle + hauskarteStyle + platzStyle + etagenStyle + wlanStyle + bilderStyle + blattStyle + erkennenStyle + verbindenStyle + "<h1>" + html.EscapeString(k.sp.T(texte.Hauskarte)) + "</h1>" + etagenWahl(k.sp, k.e))
		switch {
		case err != nil || !ok:
			log.Printf("homes: hauskarte: states %v, registry read %v", err, ok)
			b.WriteString("<p class=k role=status>" + html.EscapeString(saysNoHouse) + "</p>")
		case len(k.vs) == 0:
			b.WriteString("<p class=k>" + html.EscapeString(k.sp.T(texte.HauskarteKeine)) + "</p>")
		}
		switch teil, ok := grundrissAusrichtenTeil(r, cfg, k.sp, k.e, k.vs, k.states); {
		case ok: // laying the floor's plan on the map (owner 2026-12-18)
			b.WriteString(teil + bilderSkript)
		case ordnen:
			b.WriteString(k.bearbeiten() + ordnenSkript + bilderSkript)
		default:
			b.WriteString(k.offen() + k.gemacht() + k.etage() + k.rundgang() + k.blaetter() + bilderSkript + blattSkript)
		}
		writePage(w, http.StatusOK, b)
	}
}

// lesen fetches each robot's rooms of the house and, for an admin, how
// its rooms are matched, the clear ones matched by Homes itself.
func (k *karteSicht) lesen() {
	k.raeume, k.rerr, k.z = map[string][]sauger.Raum{}, map[string]error{}, map[string]zuordnungStand{}
	if k.admin {
		k.z = zuordnungenLesen(k.r, k.cfg, k.vs, areaNamen(k.e.reg))
	}
	for _, v := range k.vs {
		id := v.Vacuum.EntityID
		var rs []sauger.Raum
		var err error
		fetch(k.r, func(ctx context.Context) { rs, err = v.Raeume(ctx, k.cfg.HA, areaNamen(k.e.reg)) })
		if err != nil {
			log.Printf("homes: hauskarte %s: rooms %v", id, err)
		}
		k.raeume[id], k.rerr[id] = rs, err
	}
}

// etage is the floor shown: each robot whose loaded map is on it, else
// the map Homes kept of it or why there is none, with its rooms to open.
func (k karteSicht) etage() string {
	var b strings.Builder
	gezeigt := 0
	for _, v := range k.vs {
		if k.e.zeigt(v) {
			b.WriteString(k.sauger(v))
			gezeigt++
		}
	}
	if len(k.vs) == 0 || gezeigt > 0 {
		return b.String()
	}
	if bewahrt, ok := bewahrteKarte(k.cfg, k.sp, k.e, k.vs); ok { // the floor's map as Homes kept it, while another is loaded (owner 2026-12-18)
		b.WriteString(bewahrt)
	} else {
		b.WriteString(etageOhneKarte(k.sp, k.e, k.vs))
	}
	if k.admin && k.cfg.Plaetze != nil { // the pencil, with no map to sit on
		b.WriteString(`<p><a class=knopf href="` + html.EscapeString(k.e.pfad("ordnen=1")) + `">` + html.EscapeString(k.sp.T(texte.HauskarteBearbeiten)) + `</a></p>`)
	}
	b.WriteString(`<div class=raum-liste>`)
	for _, id := range nachName(k.e.namen()) {
		b.WriteString(`<button type=button class=chip popovertarget="raum-` + html.EscapeString(id) + `">` + html.EscapeString(k.e.namen()[id]) + `</button>`)
	}
	return b.String() + `</div>`
}

// sauger is one robot's part of the floor: its map with its layers.
func (k karteSicht) sauger(v sauger.Sauger) string {
	var b strings.Builder
	if len(k.vs) > 1 {
		b.WriteString("<h2>" + html.EscapeString(v.Name()) + "</h2>")
	}
	if seit, stumm := v.Stumm(); stumm { // the map shows where it last was, not where it is (owner 2026-12-17)
		b.WriteString("<p class=k>" + html.EscapeString(v.Name()+": "+sauger.StummText(k.sp, seit, k.cfg.jetzt())) + "</p>" + saugerStummHinweis(k.sp, v))
	}
	if v.Karte == "" {
		return b.String() + "<p class=k>" + html.EscapeString(fmt.Sprintf(k.sp.T(texte.SaugerKeineKarte), v.Name())) + "</p>"
	}
	var w wlanTeil
	if wlanFuer(k.cfg, k.e, v) {
		w = hauskarteWLAN(k.r, k.cfg, k.sp, v, k.e)
	}
	if k.cfg.Plaetze != nil {
		w = grundrissEbene(k.r, k.cfg, k.sp, v, k.e, w)
	}
	return b.String() + k.figur(v, w, false)
}

// figur is the map with its layers over it: the plan, the Wi-Fi coverage,
// the devices placed on it, live, and the rooms; on it the layers' switch
// and an admin's pencil; then the edit mode's tray, or for another person
// that an admin places the devices.
func (k karteSicht) figur(v sauger.Sauger, w wlanTeil, ordnen bool) string {
	esc, sp := html.EscapeString, k.sp
	ps := map[string]plaetze.Platz{}
	etage, eigene := k.e.platzEtage(v)
	if k.cfg.Plaetze != nil {
		var err error
		if ps, err = k.cfg.Plaetze.Auf(v.Karte, etage, eigene); err != nil {
			log.Printf("homes: hauskarte: places: %v", err)
		}
	}
	an := k.ebenenAn()
	raeume, ohne := k.raumMarken(ps, ordnen)
	var b strings.Builder
	b.WriteString(`<figure class="hauskarte` + map[bool]string{true: " ordnen"}[ordnen] + `" data-karte="` + esc(v.Karte) + `" data-etage="` + esc(etage) + `" data-speichert="` +
		esc(sp.T(texte.HauskarteSpeichert)) + `" data-fehler="` + esc(sp.T(texte.HauskartePlatzFehler)) + `" data-teil="karte-` + esc(v.Karte) + `"><img src="` + esc(karteBild(v, k.states)) + `" alt="` +
		esc(fmt.Sprintf(sp.T(texte.SaugerKarteAlt), v.Name())) + `" draggable=false><div class=ebenen>` + w.plan + `<div class="ebene wlan"` + map[bool]string{true: " hidden"}[w.ebene == ""] + `>` + w.ebene +
		`</div><div class="ebene geraete"` + map[bool]string{true: " hidden"}[!ordnen && !an["geraete"]] + `>` + hauskartePunkte(sp, k.states, k.e.reg, ps, ordnen, k.vs) + `</div><div class="ebene raeume">` + raeume + `</div></div>`)
	if !ordnen {
		b.WriteString(`<div class=karte-knoepfe>` + k.ebenenWahl(an, len(ps) > 0, w.wlan, w.grundriss))
		if _, da := ps[v.Vacuum.EntityID]; !da { // his sheet even while he is on no spot of the map
			b.WriteString(`<button type=button class=chip popovertarget="` + esc(blattID(v)) + `">` + esc(v.Name()) + `</button>`)
		}
		if k.admin && k.cfg.Plaetze != nil {
			b.WriteString(`<a class=stift href="` + esc(k.e.pfad("ordnen=1")) + `" aria-label="` + esc(sp.T(texte.HauskarteBearbeiten)) + `">✎</a>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString(`</figure>` + w.unter)
	switch {
	case ordnen:
		b.WriteString(hauskarteAblage(sp, k.states, k.e, ps, ohne))
	case k.cfg.Plaetze == nil || k.admin:
	case len(ps) == 0:
		b.WriteString(`<p class=k>` + esc(sp.T(texte.HauskarteKeinePlaetze)+" "+sp.T(texte.HauskarteOrdnenAdmin)) + `</p>`)
	}
	return b.String()
}

// rundgang is „Durchs Haus gehen“: the 3D walk through the house among
// the box's apps (apps.<domain>/rundgang/); none without the apps' address.
func (k karteSicht) rundgang() string {
	if k.cfg.AppsURL == "" || len(k.vs) == 0 {
		return ""
	}
	return `<p class=rundgang><a class=knopf href="` + html.EscapeString(k.cfg.AppsURL+"/rundgang/") + `">` + html.EscapeString(k.sp.T(texte.HauskarteRundgang)) + `</a></p>`
}

// zurueck is where a button on the page lands: the floor and its layers as shown.
func (k karteSicht) zurueck() string {
	q := url.Values{}
	for _, n := range []string{"etage", "wlan", "grundriss", "geraete"} {
		if w := k.r.URL.Query().Get(n); w != "" {
			q.Set(n, w)
		}
	}
	if len(q) == 0 {
		return HauskartePath
	}
	return HauskartePath + "?" + q.Encode()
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
	neu := map[string]string{}
	for k, vals := range r.PostForm {
		if seg, ok := strings.CutPrefix(k, "seg."); ok && len(vals) == 1 {
			neu[seg] = vals[0]
		}
	}
	z, err := v.ZuordnungLesen(ctx, cfg.HA) // the rooms not asked keep theirs
	if err == nil {
		err = v.ZuordnungSetzen(ctx, cfg.HA, zuordnungMit(z, neu), areaNamen(reg))
	}
	if err != nil {
		log.Printf("homes: hauskarte %s: mapping: %v", id, err)
		if errors.Is(err, sauger.ErrUnbekannt) {
			http.Error(w, "Die Räume haben sich inzwischen geändert. Lade die Seite neu und ordne sie noch einmal zu.", http.StatusConflict)
			return
		}
		http.Error(w, sp.T(texte.RaeumeFehler), http.StatusBadGateway)
		return
	}
	ziel := url.Values{"ordnen": {"1"}, "gespeichert": {id}}
	if f := r.URL.Query().Get("etage"); f != "" {
		ziel.Set("etage", f)
	}
	http.Redirect(w, r, HauskartePath+"?"+ziel.Encode()+"#zuordnen", http.StatusSeeOther)
}

// hauskarteStyle: the map as wide as the page, its layers over it; the
// mapping's rows; deleting the map in the colour of danger.
const hauskarteStyle = `<style>.hauskarte{position:relative;margin:0 0 16px}.hauskarte img{display:block;width:100%;height:auto;max-height:80vh;object-fit:contain;border-radius:14px;background:var(--card)}
.hauskarte .ebenen{position:absolute;inset:0;pointer-events:none}.hauskarte.ordnen img{touch-action:none}.hauskarte-zuordnen form,.hauskarte-etagen form{display:grid;gap:10px}.hauskarte-zuordnen .zuordnung{display:grid;grid-template-columns:1fr auto;gap:8px;align-items:center}
.hauskarte-loeschen{margin:16px 0}.hauskarte-loeschen button.gefahr{color:var(--bad)}.hauskarte-loeschen form button.gefahr{background:var(--bad);color:var(--bg)}</style>`
