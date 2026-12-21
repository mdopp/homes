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

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// HauskartePath is the house map (owner 2026-12-15: „eine Hauskarte auf
// Hausebene, nicht auf Roboterebene“; 2026-12-19: „Die Karte ist die
// Bedienung“): each floor's robot maps with the devices on them, floor
// pills on top, the layers switched on the map itself (Geräte, WLAN),
// under it „Im Haus ansehen“ and, for an admin, „Einrichten“. Which maps lie on a floor and where each
// device sits on them is the Rundgang's (owner 2026-12-21, ADR 0008: Homes
// holds no house model): Homes asks it on each view (hauskarte_karten.go)
// and draws a map Robert has loaded live from Home Assistant, any other as
// the Rundgang kept it. A tap on a room opens its sheet
// (hauskarte_blatt.go), a tap on a lamp switches it, a tap on Robert opens
// his. When the Rundgang does not answer, one sentence stands where the
// map would be, and the floor's rooms with their devices to switch under
// it.
const HauskartePath = "/hauskarte"

// karteSicht is one view of the page: who asks, the house, the floor shown,
// the robots with their rooms of the house (raeume), the Rundgang's model
// of the house (haus) or why there is none (herr).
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
	herr   error
}

// Hauskarte is the page.
func Hauskarte(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != HauskartePath {
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/raeume", "Alle Räume"}.write(w, r, cfg)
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
		var haus rundgang.Haus
		var ok bool
		fetch(r, func(ctx context.Context) { k.states, err = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) },
			func(ctx context.Context) { haus, k.herr = hausVomRundgang(ctx, cfg) })
		b := familyHead(r, cfg, k.sp.T(texte.Hauskarte))
		if err == nil && ok {
			k.vs = sauger.Find(k.sp, k.states, reg, cfg.jetzt())
		}
		// live: a lamp switched elsewhere glows here by push, a window by the poll (sensors send no push); the map every few seconds while Robert drives
		b.WriteString(liveRefresh("seite", saugerKarteAlle(k.vs, 20)))
		k.e = neueEtagen(reg, haus, k.vs, r.URL.Query().Get("etage"))
		k.lesen()
		b.WriteString(saugerStyle + fahrenStyle + hauskarteStyle + platzStyle + etagenStyle + wlanStyle + blattStyle + "<h1>" + html.EscapeString(k.sp.T(texte.Hauskarte)) + "</h1>" + etagenWahl(k.sp, k.e))
		switch {
		case err != nil || !ok:
			log.Printf("homes: hauskarte: states %v, registry read %v", err, ok)
			b.WriteString("<p class=k role=status>" + html.EscapeString(saysNoHouse) + "</p>")
		case len(k.vs) == 0:
			b.WriteString("<p class=k>" + html.EscapeString(k.sp.T(texte.HauskarteKeine)) + "</p>")
		}
		b.WriteString(k.etage() + k.imHausKnoepfe() + k.blaetter() + blattSkript)
		writePage(w, http.StatusOK, b)
	}
}

// lesen fetches each robot's rooms of the house and, for an admin, how
// its rooms are matched, the clear ones matched by Homes itself.
func (k *karteSicht) lesen() {
	k.raeume, k.rerr = map[string][]sauger.Raum{}, map[string]error{}
	if k.admin {
		zuordnungenLesen(k.r, k.cfg, k.vs, areaNamen(k.e.reg))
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

// etage is the floor shown: a robot that says nothing first (his map
// shows where he last was, not where he is; owner 2026-12-17), then each
// of the floor's maps with its layers, the robot's own name over it when
// the house has several; else the sentence why there is none and the
// floor's rooms with their devices.
func (k karteSicht) etage() string {
	var b strings.Builder
	for _, v := range k.vs {
		if seit, stumm := v.Stumm(); stumm {
			b.WriteString("<p class=k>" + html.EscapeString(v.Name()+": "+sauger.StummText(k.sp, seit, k.cfg.jetzt())) + "</p>" + saugerStummHinweis(k.sp, v))
		}
	}
	if len(k.vs) == 0 && k.herr == nil && len(k.e.karten()) == 0 {
		return b.String()
	}
	if satz := k.ohneKarte(); satz != "" {
		return b.String() + `<p class=k role=status>` + html.EscapeString(satz) + `</p>` + k.liste()
	}
	for _, m := range k.e.karten() {
		if len(k.vs) > 1 {
			b.WriteString("<h2>" + html.EscapeString(k.saugerName(m.Sauger)) + "</h2>")
		}
		b.WriteString(k.figur(m))
	}
	return b.String()
}

// ohneKarte is why the floor shown has no map: no Rundgang, one that did
// not answer or not in time, none put on it; "" when it has one.
func (k karteSicht) ohneKarte() string {
	switch {
	case k.cfg.Rundgang == nil:
		return k.sp.T(texte.HauskarteOhneRundgang)
	case errors.Is(k.herr, context.DeadlineExceeded):
		return k.sp.T(texte.HauskarteRundgangLangsam)
	case k.herr != nil:
		return k.sp.T(texte.HauskarteRundgangWeg)
	case len(k.e.karten()) > 0:
		return ""
	}
	return fmt.Sprintf(k.sp.T(texte.HauskarteEtageOhneKarte), k.vs[0].Name()) // a floor without a map, a robot there (etage)
}

// liste is the floor without its map: each room's devices to switch, each
// robot's sheet to open.
func (k karteSicht) liste() string {
	var b strings.Builder
	b.WriteString(`<div class=raum-liste>`)
	for _, v := range k.vs {
		b.WriteString(`<button type=button class=chip popovertarget="` + html.EscapeString(blattID(v)) + `">` + html.EscapeString(v.Name()) + `</button>`)
	}
	b.WriteString(`</div>`)
	namen := k.e.namen()
	for _, id := range nachName(namen) {
		b.WriteString(k.raumKarte(namen[id]))
	}
	return b.String()
}

// figur is map m with its layers over it: the Wi-Fi coverage while it is
// the robot's loaded map, the devices placed on it, live, and the rooms;
// on it the layers' switch; for another person that an admin places the
// devices when none is.
func (k karteSicht) figur(m rundgang.Karte) string {
	esc, sp := html.EscapeString, k.sp
	v, _ := k.saugerVon(m.Sauger)
	ps := k.e.plaetze(m)
	an := k.ebenenAn()
	var w wlanTeil
	src := k.cfg.bildVom(m)
	if k.live(m) {
		src = karteBild(v, k.states)
		if wlanFuer(k.cfg, k.e, v) {
			w = hauskarteWLAN(k.r, k.cfg, sp, v, k.e)
		}
	}
	var b strings.Builder
	if !k.live(m) { // the map as the Rundgang kept it, while the robot has another loaded (owner 2026-12-18)
		_, loc := k.cfg.clock()
		b.WriteString(`<p class=k role=status>` + esc(fmt.Sprintf(sp.T(texte.HauskarteBewahrt), m.Stand.In(loc).Format("02.01."), k.saugerName(m.Sauger))) + `</p>`)
	}
	b.WriteString(`<figure class="hauskarte` + map[bool]string{false: " bewahrt"}[k.live(m)] + `" data-teil="karte-` + esc(m.Sauger+"-"+kartenID(m.Karte)) + `"><img src="` + esc(src) + `" alt="` +
		esc(fmt.Sprintf(sp.T(texte.SaugerKarteAlt), k.saugerName(m.Sauger))) + `" draggable=false><div class=ebenen><div class="ebene wlan"` + map[bool]string{true: " hidden"}[w.ebene == ""] + `>` + w.ebene +
		`</div><div class="ebene geraete"` + map[bool]string{true: " hidden"}[!an["geraete"]] + `>` + hauskartePunkte(sp, k.zurueck(), k.states, k.e.reg, ps, k.vs) + `</div><div class="ebene raeume">` + k.raumMarken(ps) + `</div></div>`)
	b.WriteString(`<div class=karte-knoepfe>` + k.ebenenWahl(an, len(ps) > 0, w.wlan))
	if _, da := ps[m.Sauger]; !da && v.Vacuum.EntityID != "" { // his sheet even while he is on no spot of the map
		b.WriteString(`<button type=button class=chip popovertarget="` + esc(blattID(v)) + `">` + esc(v.Name()) + `</button>`)
	}
	b.WriteString(`</div></figure>` + w.unter)
	if len(ps) == 0 && !k.admin {
		b.WriteString(`<p class=k>` + esc(sp.T(texte.HauskarteKeinePlaetze)+" "+sp.T(texte.HauskarteOrdnenAdmin)) + `</p>`)
	}
	return b.String()
}

// imHausKnoepfe are the ways into the Rundgang under the map (owner
// 2026-12-21, ADR 0008: the house is set up there): „Im Haus ansehen“, its
// walk through the house, for everyone; „Einrichten“, its mode with the
// tabs Grundriss, Räume, Möbel & Geräte and Ebenen, for an admin, quieter
// beside it; in a house without floors in HA, for an admin, how to make
// them there. None without a robot (no map, nothing to walk) or the apps'
// address.
func (k karteSicht) imHausKnoepfe() string {
	if len(k.vs) == 0 {
		return ""
	}
	b := ""
	if k.cfg.AppsURL != "" {
		b = `<p class=haus-knoepfe><a class=knopf href="` + html.EscapeString(k.cfg.rundgangZiel("", "")) + `">` + html.EscapeString(k.sp.T(texte.HauskarteImHausAnsehen)) + `</a>`
		if k.admin {
			b += `<a class="knopf leise" href="` + html.EscapeString(k.cfg.rundgangZiel("grundriss", "")) + `">` + html.EscapeString(k.sp.T(texte.HauskarteEinrichten)) + `</a>`
		}
		b += `</p>`
	}
	if k.admin && len(k.e.reg.Floors) == 0 {
		b += keineEtagen(k.cfg, k.sp)
	}
	return b
}

// rundgangZiel is the Rundgang's address: its top view, or with tab its
// mode „Einrichten“ at that tab (grundriss, raeume, moebel, ebenen; owner
// 2026-12-21, ADR 0008), with raum at that room (its HA area).
func (cfg StartConfig) rundgangZiel(tab, raum string) string {
	ziel := cfg.AppsURL + "/rundgang/"
	if tab != "" {
		ziel += "?einrichten=" + url.QueryEscape(tab)
	}
	if raum != "" {
		ziel += "&raum=" + url.QueryEscape(raum)
	}
	return ziel
}

// imHaus is a link into the Rundgang's „Einrichten“ at tab and raum, as a
// paragraph of class im-haus; "" without the apps' address.
func (cfg StartConfig) imHaus(tab, raum, wort string) string {
	if cfg.AppsURL == "" {
		return ""
	}
	return `<p class=im-haus><a class=knopf href="` + html.EscapeString(cfg.rundgangZiel(tab, raum)) + `">` + html.EscapeString(wort) + `</a></p>`
}

// zurueck is where a button on the page lands: the floor and its layers as shown.
func (k karteSicht) zurueck() string {
	q := url.Values{}
	for _, n := range []string{"etage", "wlan", "geraete"} {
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

// hauskarteStyle: the map as wide as the page, its layers over it; the
// links into the Rundgang as buttons, side by side, „Einrichten“ quieter.
const hauskarteStyle = `<style>.hauskarte{position:relative;margin:0 0 16px}.hauskarte img{display:block;width:100%;height:auto;max-height:80vh;object-fit:contain;border-radius:14px;background:var(--card)}
.hauskarte .ebenen{position:absolute;inset:0;pointer-events:none}
a.knopf{display:inline-flex;align-items:center;min-height:44px;padding:0 18px;border-radius:999px;background:var(--accent);color:var(--accent-ink);font-weight:600;text-decoration:none}
.haus-knoepfe{display:flex;flex-wrap:wrap;gap:10px;margin:12px 0}a.knopf.leise{background:var(--accent-soft);color:var(--accent)}</style>`
