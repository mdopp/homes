package pages

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/bumper"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
)

// The Rundgang (laib-apps apps/rundgang, owner 2026-12-19: „Auf der
// Darstellung sieht man nichts von den Fotos, also nichts von der
// Einrichtung. Und damit auch nichts Echtes, was geschaltet werden
// kann.“) asks Homes service to service, on Homes' own port and never
// through Caddy, with the bearer only it holds (HOMES_RUNDGANG_TOKEN):
//
//   - GET  RundgangPfad + ".json": per floor its plan's size, the devices
//     (kind, room, state, where they sit on the plan; a garage, a door or a
//     gate marked tor) and the rooms (their photos' ids). The furniture
//     from the photos is the Rundgang's own (ADR 0008 step 3);
//   - POST RundgangPfad + "/schalten" {geraet, person}: one tap, switched
//     for the person the Rundgang's login named, as a family page does;
//   - GET  RundgangPfad + "/foto/<room>/<id>.jpg" (?klein=1): a room's photo;
//     ?px=1024: made at most that many pixels, as „Möbel erkennen“ shows it
//     to the models;
//   - GET  RundgangPfad + "/erkennen-alt.json", once: Homes' erkennen.json from
//     before the recognition moved (ADR 0008 step 3), for the Rundgang to take
//     over; DELETE when it has it, and Homes deletes its copy; 410 when there
//     is none (erkennenAlt);
//   - GET  RundgangPfad + "/bilder-alt.json", until it has them all: the
//     plans and room photos the Hauskarte took before the house's setup
//     moved to the Rundgang (owner 2026-12-21, ADR 0008): each floor's plan's
//     size, each room's photos' ids; the plan's picture at
//     RundgangPfad + "/bilder-alt/grundriss/<floor>.jpg", a photo at
//     /foto/<room>/<id>.jpg as ever; DELETE when it has every file, and
//     Homes deletes its own; 410 when there are none (bilderAlt);
//   - GET  RundgangPfad + "/sauger.json": the robots as HA shows them now,
//     for the Rundgang to keep their maps (owner 2026-12-21, ADR 0008: Homes
//     keeps none): each one's id, name, the HA floor of its area, its loaded
//     map and every map it reports, when HA drew its picture and its type
//     (null while HA has none), Robert's last Wi-Fi measurement (null for
//     none); GET RundgangPfad + "/sauger/<vacuum>/bild" is that picture,
//     the robot taken out, header X-Karte the map it shows, 404 while HA has
//     none or it does not surely show the loaded map (saugerRelais);
//   - GET  RundgangPfad + "/hausmodell-alt.json", until it has it all: what
//     Homes kept of the house model before the Rundgang did (ADR 0008):
//     etagen.json, kartenstand.json, plaetze.json as they are and the map
//     pictures kept, each at RundgangPfad +
//     "/hausmodell-alt/karte/<vacuum>/<map's name in hex>"; DELETE when it
//     has every picture, and Homes deletes its own; 410 when there is none
//     (hausmodellAlt);
//   - GET  RundgangPfad + "/karte/<floor>", while Homes still has the old
//     files (hausmodell-alt): the picture Homes kept of the
//     robot's map the floor's plan is aligned on (owner 2026-12-19: where the
//     robot never gets stands something big), as HA drew it, the robot taken
//     out; the floor's "karte" says its type, when it was drawn and the
//     alignment (plaetze.Ausrichtung). What it means is the Rundgang's: Homes
//     keeps no geometry (ADR 0008). Whether or not a plan is aligned, the
//     floor's "roboterkarten" are the maps put on it (etagen.json) that Homes
//     keeps a picture of, each with its id and size; ?sauger=&karte=<id>
//     serves that one (owner 2026-12-19: the Rundgang lays the map on the
//     house itself, the plan photo of a double house being hard to use).
//     A floor's "wlan" is Robert's last Wi-Fi measurement (Bumper's
//     bumper-wlan, asked at most once a minute) when its map is one put on
//     that floor or the one its plan is aligned on (owner 2026-12-21: „Wäre
//     cool, wenn man Roberts WLAN-Abdeckung auch beim Haus begehen sieht.“):
//     its map's name, when, and each level's rectangles in the map picture's
//     viewBox; the Rundgang lays them as it lays that map. The Rundgang holds
//     no key to Bumper: it gets the measurement only through Homes.
//
// Homes knows a device's place in the plan's pixels only where its floor's
// plan is aligned on the robot's map and it was placed there; else none,
// Geschaetzt, and the Rundgang puts it into its room. Metres are the
// Rundgang's: its plan of the house says where Homes' plan picture lies.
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
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Art        string      `json:"art"`
	Raum       string      `json:"raum"`
	Zustand    string      `json:"zustand"`
	An         bool        `json:"an"`
	Farbe      []float64   `json:"farbe,omitempty"`
	Schaltbar  bool        `json:"schaltbar"`
	PlanPx     *[2]float64 `json:"plan_px,omitempty"`
	Geschaetzt bool        `json:"geschaetzt,omitempty"`
	Tor        bool        `json:"tor,omitempty"` // a garage, a door or a gate: never a thing of the photos
	// HAGeraet is the physical device the entity belongs to: HA's device, or, where devices of several integrations
	// share an identifier (Cast and Music Assistant of one speaker), that identifier for all of them; the Rundgang
	// draws one symbol for them (owner 2026-12-21: the TV listed as media_player.tv, tv_2, wohnzimmer_tv …)
	HAGeraet string `json:"ha_geraet,omitempty"`
}

type rundgangRaum struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Fotos []string `json:"fotos"`
}

type rundgangEtage struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	Grundriss *[2]int          `json:"grundriss_px,omitempty"` // the plan picture's width and height
	Karte     *rundgangKarte   `json:"karte,omitempty"`
	Karten    []rundgangBild   `json:"roboterkarten,omitempty"`
	WLAN      *rundgangWLAN    `json:"wlan,omitempty"`
	Geraete   []rundgangGeraet `json:"geraete"`
	Raeume    []rundgangRaum   `json:"raeume"`
}

// rundgangKarte is the robot's map the floor's plan lies on: its picture's
// type and time (served at RundgangPfad + "/karte/<floor>") and the
// alignment, a point p of the plan in plan widths (y down) being
// S·rot(W)·p + (X, Y) on the picture in its widths (its height Seite
// widths); with Spiegel the plan turned over first, p's y taken as -y.
type rundgangKarte struct {
	Typ     string    `json:"typ"`
	Stand   time.Time `json:"stand"`
	S       float64   `json:"s"`
	W       float64   `json:"w"`
	X       float64   `json:"x"`
	Y       float64   `json:"y"`
	Seite   float64   `json:"seite"`
	Spiegel bool      `json:"spiegel,omitempty"`
	Karte   string    `json:"karte,omitempty"` // the map's name as the robot calls it (plaetze.Ausrichtung.Karte)
}

// rundgangWLAN is Robert's Wi-Fi measured on a map of the floor: the map's
// name (bumper-wlan's mid), when, each level's rectangles [x, y, w, h] in
// the map picture's viewBox.
type rundgangWLAN struct {
	Karte    string                  `json:"karte"`
	Gemessen time.Time               `json:"gemessen"`
	Stufen   map[string][][4]float64 `json:"stufen"`
}

// rundgangBild is a robot's map put on the floor, its picture kept: the
// robot, the map's id (plaetze.KartenID) and name, the picture's type,
// time and size in its pixels (an SVG's: its embedded PNG's).
type rundgangBild struct {
	Sauger string    `json:"sauger"`
	Karte  string    `json:"karte"`
	Name   string    `json:"name"`
	Typ    string    `json:"typ"`
	Stand  time.Time `json:"stand"`
	BildPx *[2]int   `json:"bild_px,omitempty"`
}

// Rundgang serves RundgangPfad; nil-safe parts: no places.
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
		case strings.HasPrefix(r.URL.Path, RundgangPfad+"/foto/") && r.Method == http.MethodGet:
			rundgangFoto(w, r, cfg)
		case strings.HasPrefix(r.URL.Path, RundgangPfad+"/karte/") && r.Method == http.MethodGet:
			rundgangKarteSenden(w, r, cfg)
		case r.URL.Path == RundgangPfad+"/sauger.json" && r.Method == http.MethodGet:
			saugerRelais(w, r, cfg)
		case strings.HasPrefix(r.URL.Path, RundgangPfad+"/sauger/") && strings.HasSuffix(r.URL.Path, "/bild") && r.Method == http.MethodGet:
			saugerBildRelais(w, r, cfg)
		case r.URL.Path == RundgangPfad+"/erkennen-alt.json":
			erkennenAlt(w, r, cfg)
		case r.URL.Path == RundgangPfad+"/bilder-alt.json":
			bilderAlt(w, r, cfg)
		case strings.HasPrefix(r.URL.Path, RundgangPfad+"/bilder-alt/grundriss/") && r.Method == http.MethodGet:
			bilderAltGrundriss(w, r, cfg)
		case r.URL.Path == RundgangPfad+"/hausmodell-alt.json":
			hausmodellAlt(w, r, cfg)
		case strings.HasPrefix(r.URL.Path, RundgangPfad+"/hausmodell-alt/karte/") && r.Method == http.MethodGet:
			hausmodellAltKarte(w, r, cfg)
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
	q := rundgangQuellen{reg: reg, states: states, sp: texte.Von(r), namen: areaNamen(reg), cfg: cfg}
	q.lesen()
	q.wlanLesen(r.Context())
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

// rundgangQuellen is what one answer is made of: HA's, and Homes' own files.
type rundgangQuellen struct {
	reg    ha.Registry
	states []ha.State
	sp     texte.Sprache
	namen  map[string]string
	cfg    StartConfig
	ps     map[string]plaetze.Platz
	gs     map[string]plaetze.Grundriss
	wlan   *bumper.Ebene
}

// lesen reads the places and the plans; a file that does not read is
// logged, and the rest still shown.
func (q *rundgangQuellen) lesen() {
	var err, gerr error
	if q.cfg.Plaetze != nil {
		q.ps, err = q.cfg.Plaetze.Alle()
		q.gs, gerr = q.cfg.Plaetze.Grundrisse()
	}
	if err = errors.Join(err, gerr); err != nil {
		log.Printf("homes: rundgang: Homes' own files: %v", err)
	}
}

// rundgangWLANZeit is how long one measurement of bumper-wlan is kept: the
// Rundgang asks every few seconds, the robot measures once a clean.
var rundgangWLANZeit = time.Minute

var rundgangWLANStand struct {
	sync.Mutex
	url string
	bis time.Time
	e   *bumper.Ebene
}

// wlanLesen is bumper-wlan's last measurement, at most once a minute; none
// without Bumper, before the first measurement or when it does not answer
// (said in the log, the rest of the answer stands).
func (q *rundgangQuellen) wlanLesen(ctx context.Context) {
	c := q.cfg.WLAN
	if c == nil {
		return
	}
	st := &rundgangWLANStand
	st.Lock()
	defer st.Unlock()
	if st.url == c.URL && time.Now().Before(st.bis) {
		q.wlan = st.e
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	e, err := c.WLAN(ctx)
	switch {
	case err != nil && !errors.Is(err, bumper.ErrNochNicht):
		log.Printf("homes: rundgang: wifi map: %v", err)
		return // asked again next time
	case err != nil || e.Leer():
		st.e = nil
	default:
		st.e = &e
	}
	st.url, st.bis = c.URL, time.Now().Add(rundgangWLANZeit)
	q.wlan = st.e
}

// etage is floor f: its plan's size, its rooms, its devices.
func (q *rundgangQuellen) etage(f ha.Floor) rundgangEtage {
	e := rundgangEtage{ID: f.ID, Name: f.Name, Geraete: []rundgangGeraet{}, Raeume: []rundgangRaum{}}
	g, hatPlan := q.gs[f.ID]
	if hatPlan {
		e.Grundriss = &[2]int{g.Breite, g.Hoehe}
		if kb, ok := q.cfg.karteVon(g); ok {
			a := g.Ausrichtung
			e.Karte = &rundgangKarte{Typ: kb.Typ, Stand: kb.Stand.UTC(), S: a.S, W: a.W, X: a.X, Y: a.Y, Seite: a.Seite, Spiegel: a.Spiegel, Karte: a.Karte}
		}
	}
	e.Karten = q.cfg.roboterkarten(f.ID)
	if w := q.wlan; w != nil && (e.Karte != nil && e.Karte.Karte == w.Karte || slices.ContainsFunc(e.Karten, func(b rundgangBild) bool { return b.Name == w.Karte })) {
		e.WLAN = &rundgangWLAN{Karte: w.Karte, Gemessen: w.Gemessen.UTC(), Stufen: w.Stufen}
	}
	auf := func(area string) bool { return area != "" && (f.ID == "" || q.reg.AreaFloors[area] == f.ID) }
	for _, id := range nachName(q.namen) {
		if auf(id) {
			fotos, _ := q.cfg.fotos(id)
			e.Raeume = append(e.Raeume, rundgangRaum{ID: id, Name: q.namen[id], Fotos: append([]string{}, fotos...)})
		}
	}
	for _, s := range q.states {
		area := q.reg.AreaIDs[q.reg.Rooms[s.EntityID]]
		d, ok := rundgangDing(q.sp, s, q.reg, area)
		if !ok || !auf(area) || !platzbar(s, q.reg) {
			continue
		}
		if p, da := q.ps[s.EntityID]; da && hatPlan && g.Ausrichtung != nil && (p.Etage == f.ID || p.Etage == "") {
			k := g.Ausrichtung.AufPlan(p.X, p.Y)
			d.PlanPx = &[2]float64{real(k) * float64(g.Breite), imag(k) * float64(g.Breite)}
		}
		d.Geschaetzt = d.PlanPx == nil
		e.Geraete = append(e.Geraete, d)
	}
	return e
}

// roboterkarten are the maps put on floor etage whose picture Homes keeps.
func (cfg StartConfig) roboterkarten(etage string) []rundgangBild {
	if cfg.Plaetze == nil {
		return nil
	}
	var out []rundgangBild
	for _, k := range cfg.Plaetze.KartenAuf(etage) {
		b := rundgangBild{Sauger: k.Sauger, Karte: plaetze.KartenID(k.Karte), Name: k.Karte, Typ: k.Bild.Typ, Stand: k.Bild.Stand.UTC()}
		if px, ok := k.Bild.Groesse(); ok {
			b.BildPx = &px
		}
		out = append(out, b)
	}
	return out
}

// fotos are a room's photos' ids; none without the store.
func (cfg StartConfig) fotos(raum string) ([]string, error) {
	if cfg.Plaetze == nil {
		return nil, nil
	}
	return cfg.Plaetze.Fotos(raum)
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

// karteVon is the picture Homes keeps of the map the plan g is aligned on; false for none.
func (cfg StartConfig) karteVon(g plaetze.Grundriss) (plaetze.KarteBild, bool) {
	if cfg.Plaetze == nil || g.Ausrichtung == nil || g.Ausrichtung.Seite <= 0 {
		return plaetze.KarteBild{}, false
	}
	return cfg.Plaetze.KarteBewahrt(g.Ausrichtung.Sauger, g.Ausrichtung.Karte)
}

// rundgangKarteSenden is the kept picture of a map of floor: with
// ?sauger=&karte=<id> that one of its maps, else the one its plan lies on,
// else its first; 404 for none.
func rundgangKarteSenden(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	etage := strings.TrimPrefix(r.URL.Path, RundgangPfad+"/karte/")
	var b []byte
	err := os.ErrNotExist
	if cfg.Plaetze != nil && plaetze.Name(etage) {
		if kb, ok := cfg.bildAuf(etage, r.URL.Query().Get("sauger"), r.URL.Query().Get("karte")); ok {
			b, err = os.ReadFile(kb.Pfad)
			w.Header().Set("Content-Type", kb.Typ)
		}
	}
	if err != nil {
		w.Header().Del("Content-Type")
		rundgangAntwort(w, http.StatusNotFound, map[string]any{"satz": "Für dieses Geschoss liegt der Grundriss auf keiner Karte des Saugers."})
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(b)
}

// bildAuf is the picture of floor etage's map as rundgangKarteSenden picks it.
func (cfg StartConfig) bildAuf(etage, sauger, id string) (plaetze.KarteBild, bool) {
	ks := cfg.Plaetze.KartenAuf(etage)
	if sauger != "" || id != "" {
		for _, k := range ks {
			if k.Sauger == sauger && plaetze.KartenID(k.Karte) == id {
				return k.Bild, true
			}
		}
		return plaetze.KarteBild{}, false
	}
	gs, err := cfg.Plaetze.Grundrisse()
	if kb, ok := cfg.karteVon(gs[etage]); err == nil && ok {
		return kb, true
	}
	if len(ks) > 0 {
		return ks[0].Bild, true
	}
	return plaetze.KarteBild{}, false
}

// rundgangFoto is one room photo, or its thumbnail with ?klein=1.
func rundgangFoto(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	raum, datei, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, RundgangPfad+"/foto/"), "/")
	id, _ := strings.CutSuffix(datei, ".jpg")
	var b []byte
	err := os.ErrNotExist
	if cfg.Plaetze != nil {
		if pfad := cfg.Plaetze.FotoPfad(raum, id, r.URL.Query().Get("klein") != ""); pfad != "" {
			b, err = os.ReadFile(pfad)
		}
	}
	if px, _ := strconv.Atoi(r.URL.Query().Get("px")); err == nil && px >= 64 && px <= 2048 { // „Möbel erkennen“: smaller for the models
		b, err = kontaktantwort.Bild(b, plaetze.BildBytes, px)
	}
	if err != nil {
		rundgangAntwort(w, http.StatusNotFound, map[string]any{"satz": "Dieses Foto gibt es nicht mehr."})
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Write(b)
}

// erkennenAlt is the one-time door to Homes' erkennen.json from before „Möbel erkennen“ moved to the Rundgang (ADR
// 0008 step 3; AGENTS.md: a one-time migration, not read under both): GET hands it over as it is, DELETE once the
// Rundgang has it deletes it, logged; 410 when there is none (taken over, or never made), so asking again changes
// nothing. Homes itself never reads it.
func erkennenAlt(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	pfad := filepath.Join(cfg.Daten, "erkennen.json")
	b, err := os.ReadFile(pfad)
	switch {
	case cfg.Daten == "" || errors.Is(err, os.ErrNotExist):
		rundgangAntwort(w, http.StatusGone, map[string]any{"satz": "Homes hat keine alten Ergebnisse von „Möbel erkennen“ mehr."})
	case err != nil:
		log.Printf("homes: erkennen.json for the Rundgang: %v", err)
		rundgangAntwort(w, http.StatusInternalServerError, map[string]any{"satz": "Die alten Ergebnisse lassen sich nicht lesen."})
	case r.Method == http.MethodGet:
		log.Printf("homes: erkennen.json handed to the Rundgang (%d bytes)", len(b))
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	case r.Method == http.MethodDelete:
		err = os.Remove(pfad)
		log.Printf("homes: erkennen.json: the Rundgang has it, deleted here: %v", err)
		rundgangAntwort(w, map[bool]int{true: http.StatusOK, false: http.StatusInternalServerError}[err == nil], map[string]any{"satz": "Gelöscht."})
	default:
		rundgangAntwort(w, http.StatusMethodNotAllowed, map[string]any{"satz": "GET oder DELETE."})
	}
}

// tuerAlt is a one-time door (a migration done once, AGENTS.md; as erkennenAlt): what there is (lesen; false:
// none, taken over or never made: 410, so asking again changes nothing), GET hands it over, DELETE once the Rundgang
// has it all deletes it here (weg: what went, for the log), logged; a file that does not read a 500 with kaputt.
type tuerAlt struct {
	was, keine, kaputt string
	lesen              func() (any, bool, error)
	weg                func() (string, error)
}

func (t tuerAlt) oeffnen(w http.ResponseWriter, r *http.Request) {
	liste, da, err := t.lesen()
	switch {
	case err != nil:
		log.Printf("homes: %s for the Rundgang: %v", t.was, err)
		rundgangAntwort(w, http.StatusInternalServerError, map[string]any{"satz": t.kaputt})
	case !da:
		rundgangAntwort(w, http.StatusGone, map[string]any{"satz": t.keine})
	case r.Method == http.MethodGet:
		rundgangAntwort(w, http.StatusOK, liste)
	case r.Method == http.MethodDelete:
		was, err := t.weg()
		log.Printf("homes: %s: the Rundgang has them, deleted here: %s: %v", t.was, was, err)
		rundgangAntwort(w, map[bool]int{true: http.StatusOK, false: http.StatusInternalServerError}[err == nil], map[string]any{"satz": "Gelöscht."})
	default:
		rundgangAntwort(w, http.StatusMethodNotAllowed, map[string]any{"satz": "GET oder DELETE."})
	}
}

// bilderAlt is the one-time door to the plans and room photos the Hauskarte took before the house's setup moved to
// the Rundgang (owner 2026-12-21, ADR 0008): GET says each floor's plan's size and each room's photos' ids; DELETE
// deletes them all here, the plans' alignment with them.
func bilderAlt(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	tuerAlt{was: "plans and room photos", keine: "Homes hat keine alten Grundrisse und Raumfotos mehr.", kaputt: "Die alten Grundrisse und Fotos lassen sich nicht lesen.",
		lesen: func() (any, bool, error) {
			if cfg.Plaetze == nil {
				return nil, false, nil
			}
			gs, fotos, err := cfg.Plaetze.BilderAlt()
			plaene := map[string]map[string]int{}
			for etage, g := range gs {
				plaene[etage] = map[string]int{"breite": g.Breite, "hoehe": g.Hoehe}
			}
			return map[string]any{"grundrisse": plaene, "fotos": fotos}, len(gs) > 0 || len(fotos) > 0, err
		},
		weg: func() (string, error) {
			p, f, err := cfg.Plaetze.BilderWeg()
			return fmt.Sprintf("%d plans, %d photos", p, f), err
		}}.oeffnen(w, r)
}

// hausmodellAlt is the one-time door to what Homes kept of the house model before the Rundgang did (owner
// 2026-12-21, ADR 0008: Homes holds none): GET hands over etagen.json, kartenstand.json, plaetze.json as they are and
// the list of the map pictures kept; DELETE deletes them all here.
func hausmodellAlt(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	tuerAlt{was: "the house model (floors of the maps, places, map pictures)", keine: "Homes hat kein altes Hausmodell mehr.", kaputt: "Das alte Hausmodell lässt sich nicht lesen.",
		lesen: func() (any, bool, error) {
			if cfg.Plaetze == nil {
				return nil, false, nil
			}
			return cfg.Plaetze.HausmodellAlt()
		},
		weg: func() (string, error) {
			p, k, err := cfg.Plaetze.HausmodellWeg()
			return fmt.Sprintf("%d places, %d map pictures", p, k), err
		}}.oeffnen(w, r)
}

// bilderAltGrundriss is one floor's plan picture for bilderAlt; 404 for a floor without one or no floor's name.
func bilderAltGrundriss(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	etage, jpg := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, RundgangPfad+"/bilder-alt/grundriss/"), ".jpg")
	pfad := ""
	if cfg.Plaetze != nil && jpg && plaetze.Name(etage) {
		pfad = cfg.Plaetze.GrundrissPfad(etage)
	}
	dateiAlt(w, pfad, "image/jpeg", "Für dieses Geschoss hat Homes keinen Grundriss.")
}

// hausmodellAltKarte is one map picture for hausmodellAlt, as it was kept; 404 for one Homes does not keep or a
// name that is none.
func hausmodellAltKarte(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	vacuum, id, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, RundgangPfad+"/hausmodell-alt/karte/"), "/")
	kb, ok := plaetze.KarteBild{}, false
	if cfg.Plaetze != nil && ha.EntityRE.MatchString(vacuum) {
		kb, ok = cfg.Plaetze.KarteAlt(vacuum, id)
	}
	if !ok {
		kb.Pfad = ""
	}
	dateiAlt(w, kb.Pfad, kb.Typ, "Diese Karte hat Homes nicht.")
}

// dateiAlt serves the file at pfad as typ, for a one-time door; 404 with satz for none ("").
func dateiAlt(w http.ResponseWriter, pfad, typ, satz string) {
	b, err := []byte(nil), os.ErrNotExist
	if pfad != "" {
		b, err = os.ReadFile(pfad)
	}
	if err != nil {
		rundgangAntwort(w, http.StatusNotFound, map[string]any{"satz": satz})
		return
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(b)
}
