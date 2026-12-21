package pages

import (
	"context"
	"html"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// HauskartePath is the house map (owner 2026-12-15: „eine Hauskarte auf
// Hausebene, nicht auf Roboterebene“; 2026-12-19: „Die Karte ist die
// Bedienung“; 2026-12-21: one picture of the house): each floor's plan as
// the Rundgang's family top view draws it, with the devices on it, floor
// pills on top, the layers switched at the plan's foot (Geräte, Roberts
// Karte, WLAN), under it „Im Haus ansehen“ and, for an admin,
// „Einrichten“. The plan, the devices' places and the laid maps are the
// Rundgang's (ADR 0008: Homes holds no house model): Homes asks it on each
// view (hauskarte_karten.go) and draws its list (hauskarte_plan.go). A tap
// on a room opens its sheet (hauskarte_blatt.go), a tap on a lamp switches
// it, a tap on Robert opens his. A floor without a plan, or a Rundgang that
// does not answer, shows the floor's rooms with their devices to switch.
const HauskartePath = "/hauskarte"

// karteSicht is one view of the page: who asks, the house, the floor shown,
// the robots with their rooms of the house (raeume).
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
			func(ctx context.Context) { haus = hausVomRundgang(ctx, cfg) })
		b := familyHead(r, cfg, k.sp.T(texte.Hauskarte))
		if err == nil && ok {
			k.vs = sauger.Find(k.sp, k.states, reg, cfg.jetzt())
		}
		// live: a lamp switched elsewhere glows here by push, a window by the poll (sensors send no push)
		b.WriteString(liveRefresh("seite", 20))
		k.e = neueEtagen(reg, haus, k.states, k.vs, r.URL.Query().Get("etage"))
		k.lesen()
		b.WriteString(saugerStyle + fahrenStyle + hauskarteStyle + planStyle + platzStyle + etagenStyle + wlanStyle + blattStyle + "<h1>" + html.EscapeString(k.sp.T(texte.Hauskarte)) + "</h1>" + etagenWahl(k.sp, k.e))
		switch {
		case err != nil || !ok:
			log.Printf("homes: hauskarte: states %v, registry read %v", err, ok)
			b.WriteString("<p class=k role=status>" + html.EscapeString(saysNoHouse) + "</p>")
		case len(k.vs) == 0 && k.e.zeichnung() == nil:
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

// etage is the floor shown: its plan as the Rundgang draws it, with the
// devices on it; without a plan (none stored yet, no Rundgang, or one that
// does not answer in time) the floor's rooms with their devices to switch
// and each robot's sheet to open; nothing without a robot or a plan.
func (k karteSicht) etage() string {
	if z := k.e.zeichnung(); z != nil {
		return k.plan(z)
	}
	if len(k.vs) == 0 {
		return ""
	}
	return k.liste()
}

// liste is the floor without its plan: each robot's sheet to open, each
// room's devices to switch.
func (k karteSicht) liste() string {
	var b strings.Builder
	b.WriteString(`<div class=raum-liste>`)
	for _, v := range k.vs {
		b.WriteString(k.saugerChip(v))
	}
	b.WriteString(`</div>`)
	namen := k.e.namen()
	for _, id := range nachName(namen) {
		b.WriteString(k.raumKarte(namen[id]))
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
	for _, n := range []string{"etage", "karte", "wlan", "geraete"} {
		if w := k.r.URL.Query().Get(n); w != "" {
			q.Set(n, w)
		}
	}
	if len(q) == 0 {
		return HauskartePath
	}
	return HauskartePath + "?" + q.Encode()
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

// hauskarteStyle: the plan's layers over it; the links into the Rundgang
// as buttons, side by side, „Einrichten“ quieter.
const hauskarteStyle = `<style>.hauskarte{margin:0 0 16px}.hauskarte .ebenen{position:absolute;inset:0;pointer-events:none}
a.knopf{display:inline-flex;align-items:center;min-height:44px;padding:0 18px;border-radius:999px;background:var(--accent);color:var(--accent-ink);font-weight:600;text-decoration:none}
.haus-knoepfe{display:flex;flex-wrap:wrap;gap:10px;margin:12px 0}a.knopf.leise{background:var(--accent-soft);color:var(--accent)}</style>`
