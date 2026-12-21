package pages

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/bumper"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
)

// The Rundgang (laib-apps apps/rundgang, owner 2026-12-19: „Auf der
// Darstellung sieht man nichts von den Fotos, also nichts von der
// Einrichtung. Und damit auch nichts Echtes, was geschaltet werden
// kann.“) asks Homes service to service, on Homes' own port and never
// through Caddy, with the bearer only it holds (HOMES_RUNDGANG_TOKEN).
// The house model is the Rundgang's (ADR 0008: Homes holds none); Homes
// tells it what Home Assistant says:
//
//   - GET  RundgangPfad + ".json": per HA floor its rooms (HA's areas) and
//     the devices (kind, room, state, colour, the physical device; a garage,
//     a door or a gate marked tor). Where a device sits is the Rundgang's;
//   - POST RundgangPfad + "/schalten" {geraet, person}: one tap, switched
//     for the person the Rundgang's login named, as a family page does;
//   - GET  RundgangPfad + "/sauger.json": the robots as HA shows them now,
//     for the Rundgang to keep their maps: each one's id, name, the HA floor
//     of its area, its loaded map and every map it reports, when HA drew its
//     picture and its type (null while HA has none), Robert's last Wi-Fi
//     measurement (Bumper's bumper-wlan, asked at most once a minute; null
//     for none; the Rundgang holds no key to Bumper); GET RundgangPfad +
//     "/sauger/<vacuum>/bild" is that picture, the robot taken out, header
//     X-Karte the map it shows, 404 while HA has none or it does not surely
//     show the loaded map (rundgang_sauger.go).
const RundgangPfad = "/intern/rundgang"

// What the Rundgang shows when a tap did not switch.
const (
	saysRundgangNicht = "Das lässt sich im Rundgang nicht schalten."
	saysRundgangTor   = "Tore und Türen schaltest du in Homes, dort fragt es vorher nach."
	saysRundgangWer   = "Der Rundgang hat nicht gesagt, wer schaltet."
)

// rundgangArten is a device's kind in the Rundgang, by its domain.
var rundgangArten = map[string]string{"light": "licht", "switch": "schalter", "cover": "rollo", "media_player": "lautsprecher",
	"binary_sensor": "fenster", "vacuum": "sauger", "climate": "heizung"}

// rundgangPerson is a login as Authelia names it.
var rundgangPerson = regexp.MustCompile(`^[A-Za-z0-9._@-]{1,64}$`)

type rundgangGeraet struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Art       string    `json:"art"`
	Raum      string    `json:"raum"`
	Zustand   string    `json:"zustand"`
	An        bool      `json:"an"`
	Farbe     []float64 `json:"farbe,omitempty"`
	Schaltbar bool      `json:"schaltbar"`
	Tor       bool      `json:"tor,omitempty"` // a garage, a door or a gate: never a thing of the photos
	// HAGeraet is the physical device the entity belongs to: HA's device, or, where devices of several integrations
	// share an identifier (Cast and Music Assistant of one speaker), that identifier for all of them; the Rundgang
	// draws one symbol for them (owner 2026-12-21: the TV listed as media_player.tv, tv_2, wohnzimmer_tv …)
	HAGeraet string `json:"ha_geraet,omitempty"`
}

type rundgangRaum struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type rundgangEtage struct {
	ID      string           `json:"id"`
	Name    string           `json:"name"`
	Geraete []rundgangGeraet `json:"geraete"`
	Raeume  []rundgangRaum   `json:"raeume"`
}

// rundgangWLAN is Robert's Wi-Fi measured on one of his maps: the map's id
// (bumper-wlan's mid, the name HA gives a map without one), its name where
// the robot has one, when, each level's rectangles [x, y, w, h] in the map
// picture's viewBox.
type rundgangWLAN struct {
	Karte    string                  `json:"karte"`
	Name     string                  `json:"name,omitempty"`
	Gemessen time.Time               `json:"gemessen"`
	Stufen   map[string][][4]float64 `json:"stufen"`
}

// Rundgang serves RundgangPfad.
func Rundgang(cfg StartConfig, token string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tok, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch {
		case r.Header.Get("X-Homes-Proxy") != "" || r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("Remote-User") != "":
			rundgangAntwort(w, http.StatusForbidden, map[string]any{"satz": "Nur von der Box, nicht über die öffentliche Route."})
		case token == "" || subtle.ConstantTimeCompare([]byte(tok), []byte(token)) != 1:
			rundgangAntwort(w, http.StatusUnauthorized, map[string]any{"satz": "Nur der Rundgang fragt hier, mit seinem Schlüssel."})
		case cfg.HA == nil:
			rundgangAntwort(w, http.StatusServiceUnavailable, map[string]any{"satz": saysSwitchFailed})
		case r.URL.Path == RundgangPfad+".json" && r.Method == http.MethodGet:
			rundgangHaus(w, r, cfg)
		case r.URL.Path == RundgangPfad+"/schalten" && r.Method == http.MethodPost:
			rundgangSchalten(w, r, cfg)
		case r.URL.Path == RundgangPfad+"/sauger.json" && r.Method == http.MethodGet:
			saugerRelais(w, r, cfg)
		case strings.HasPrefix(r.URL.Path, RundgangPfad+"/sauger/") && strings.HasSuffix(r.URL.Path, "/bild") && r.Method == http.MethodGet:
			saugerBildRelais(w, r, cfg)
		default:
			rundgangAntwort(w, http.StatusNotFound, map[string]any{"satz": "GET " + RundgangPfad + ".json, POST " + RundgangPfad + "/schalten, GET " + RundgangPfad + "/sauger.json"})
		}
	}
}

func rundgangAntwort(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// rundgangHaus is the house as the Rundgang draws it, floor by floor in
// HA's order; a house without floors is one floor without an id.
func rundgangHaus(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	var states []ha.State
	var reg ha.Registry
	var ok bool
	var err error
	fetch(r, func(ctx context.Context) { states, err = cfg.HA.States(ctx) }, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) })
	if err != nil || !ok {
		log.Printf("homes: rundgang: states %v, registry %v", err, ok)
		rundgangAntwort(w, http.StatusBadGateway, map[string]any{"satz": saysSwitchFailed})
		return
	}
	q := rundgangQuellen{reg: reg, states: states, sp: texte.Von(r), namen: areaNamen(reg)}
	floors := append([]ha.Floor{}, reg.Floors...)
	if len(floors) == 0 {
		floors = []ha.Floor{{}}
	}
	out := []rundgangEtage{}
	for _, f := range floors {
		out = append(out, q.etage(f))
	}
	rundgangAntwort(w, http.StatusOK, map[string]any{"etagen": out, "stand": time.Now().UTC()})
}

// rundgangQuellen is what one answer is made of: HA's.
type rundgangQuellen struct {
	reg    ha.Registry
	states []ha.State
	sp     texte.Sprache
	namen  map[string]string
}

// rundgangWLANZeit is how long one measurement of bumper-wlan is kept: the
// Rundgang asks every few seconds, the robot measures once a clean.
var rundgangWLANZeit = time.Minute

var rundgangWLANStand struct {
	sync.Mutex
	url string
	bis time.Time
	e   []bumper.Ebene
}

// rundgangWLANLesen is bumper-wlan's measurements, one per map, newest
// first, at most once a minute; none without Bumper, before the first
// measurement or when it does not answer (said in the log, the rest of
// the answer stands).
func rundgangWLANLesen(ctx context.Context, c *bumper.Client) []bumper.Ebene {
	if c == nil {
		return nil
	}
	st := &rundgangWLANStand
	st.Lock()
	defer st.Unlock()
	if st.url == c.URL && time.Now().Before(st.bis) {
		return st.e
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	e, err := c.WLAN(ctx)
	switch {
	case err != nil && !errors.Is(err, bumper.ErrNochNicht):
		log.Printf("homes: rundgang: wifi map: %v", err)
		return nil // asked again next time
	case err != nil:
		st.e = nil
	default:
		st.e = e
	}
	st.url, st.bis = c.URL, time.Now().Add(rundgangWLANZeit)
	return st.e
}

// etage is floor f: its rooms, its devices.
func (q *rundgangQuellen) etage(f ha.Floor) rundgangEtage {
	e := rundgangEtage{ID: f.ID, Name: f.Name, Geraete: []rundgangGeraet{}, Raeume: []rundgangRaum{}}
	auf := func(area string) bool { return area != "" && (f.ID == "" || q.reg.AreaFloors[area] == f.ID) }
	for _, id := range nachName(q.namen) {
		if auf(id) {
			e.Raeume = append(e.Raeume, rundgangRaum{ID: id, Name: q.namen[id]})
		}
	}
	for _, s := range q.states {
		area := q.reg.AreaIDs[q.reg.Rooms[s.EntityID]]
		if d, ok := rundgangDing(q.sp, s, q.reg, area); ok && auf(area) && platzbar(s, q.reg) {
			e.Geraete = append(e.Geraete, d)
		}
	}
	return e
}

// rundgangDing is a device as the Rundgang shows it; false for a kind it does not draw.
// haGeraet: the physical device of entity id, its twins' shared identifier first (ha.Registry.Twins)
func haGeraet(reg ha.Registry, id string) string {
	if t := reg.Twins[id]; t != "" {
		return "zwilling:" + t
	}
	return reg.Devices[id]
}

func rundgangDing(sp texte.Sprache, s ha.State, reg ha.Registry, area string) (rundgangGeraet, bool) {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	art, ok := rundgangArten[domain]
	if !ok {
		return rundgangGeraet{}, false
	}
	d := rundgangGeraet{ID: s.EntityID, Name: kurzname(reg.Name(s)), Art: art, Raum: area, Zustand: geraetewort.Text(sp, s, reg.TempUnit), HAGeraet: haGeraet(reg, s.EntityID),
		An: s.State == "on" || s.State == "open" || s.State == "opening" || s.State == "playing" || s.State == "cleaning" || s.State == "heat"}
	if rgb, ok := s.Attributes["rgb_color"].([]any); ok && len(rgb) == 3 {
		for _, c := range rgb {
			v, _ := c.(float64)
			d.Farbe = append(d.Farbe, v)
		}
	}
	_, call := rundgangRuf(s)
	dc, _ := s.Attributes["device_class"].(string)
	d.Schaltbar, d.Tor = call != "", domain == "cover" && (dc == "garage" || dc == "door" || dc == "gate")
	return d, true
}

// rundgangRuf is what a tap does to s: a lamp or a switch on or off, a
// blind (never a garage, a door or a gate) open or shut, a player on or
// paused; "" for anything else or a device that is away. tor: refused
// because it wants Homes' question first.
func rundgangRuf(s ha.State) (tor bool, call string) {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	switch {
	case s.State == "unavailable" || s.State == "unknown" || s.State == "":
	case domain == "light" || domain == "switch":
		return false, domain + map[bool]string{true: ".turn_off", false: ".turn_on"}[s.State == "on"]
	case domain == "cover" && !schalter.CoverFree(s):
		return true, ""
	case domain == "cover":
		return false, "cover." + map[bool]string{true: "close_cover", false: "open_cover"}[s.State == "open" || s.State == "opening"]
	case domain == "media_player":
		return false, "media_player." + map[bool]string{true: "media_pause", false: "media_play"}[s.State == "playing"]
	}
	return false, ""
}

// rundgangSchalten is one tap in the Rundgang, for the person its login
// named: the same rule as a family page (pageDoes, then package schalter,
// unconfirmed), never on what HA hides; who switched goes to the journal.
func rundgangSchalten(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	var q struct{ Geraet, Person string }
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&q); err != nil || !ha.EntityRE.MatchString(q.Geraet) {
		rundgangAntwort(w, http.StatusBadRequest, map[string]any{"satz": saysRundgangNicht})
		return
	}
	if !rundgangPerson.MatchString(q.Person) {
		rundgangAntwort(w, http.StatusForbidden, map[string]any{"satz": saysRundgangWer})
		return
	}
	var s ha.State
	var reg ha.Registry
	var err error
	fetch(r, func(ctx context.Context) { s, err = cfg.HA.State(ctx, q.Geraet) }, func(ctx context.Context) { reg, _ = cfg.HA.CachedRegistry(ctx) })
	tor, call := rundgangRuf(s)
	if err == nil && (reg.Hidden[q.Geraet] || call == "" || !pageDoes[call]) {
		err = &schalter.Refusal{Code: http.StatusForbidden, Reason: "not the Rundgang's"}
	}
	said := ""
	if err == nil {
		call, _ = cfg.asHA(q.Geraet, call, 0) // a cover wired the wrong way round (haus#64)
		said, err = schalter.Do(r.Context(), cfg.HA, q.Geraet, call, nil, false)
	}
	var no *schalter.Refusal
	var refused *ha.Error
	switch {
	case err == nil:
	case errors.As(err, &no):
		log.Printf("homes: rundgang: %s may not %q on %q: %s", q.Person, call, q.Geraet, no.Reason)
		rundgangAntwort(w, http.StatusForbidden, map[string]any{"satz": map[bool]string{true: saysRundgangTor, false: saysRundgangNicht}[tor]})
		return
	case errors.As(err, &refused) && refused.Status == http.StatusInternalServerError && strings.HasPrefix(q.Geraet, "media_player."):
		rundgangAntwort(w, http.StatusBadGateway, map[string]any{"satz": saysPlayerNo})
		return
	default:
		log.Printf("homes: rundgang: %s: %q on %q: %v", q.Person, call, q.Geraet, err)
		rundgangAntwort(w, http.StatusBadGateway, map[string]any{"satz": saysSwitchFailed})
		return
	}
	cfg.Witness.Saw(q.Person, call, q.Geraet, said)
	if neu, err := cfg.HA.State(r.Context(), q.Geraet); err == nil {
		s = neu
	}
	d, _ := rundgangDing(texte.Von(r), s, reg, reg.AreaIDs[reg.Rooms[q.Geraet]])
	rundgangAntwort(w, http.StatusOK, map[string]any{"satz": d.Name + ": " + d.Zustand, "geraet": d})
}
