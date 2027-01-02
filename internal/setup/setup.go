// Package setup is Homes Setup (homes#702): what an admin does once, in words
// of everyday life. Home Assistant finds, installs and connects; Setup asks
// for its yes, a name and a room, and says what happens meanwhile.
//
// It holds no right of its own to install anything: Home Assistant's own
// setup of Music Assistant brings that app.
package setup

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// Haus is what Setup asks of Home Assistant (ha.Client).
type Haus interface {
	Einrichten(ctx context.Context, dienst string) (ha.Ablauf, error)
	Ablauf(ctx context.Context, id string) (ha.Ablauf, error)
	Weiter(ctx context.Context, id string, was map[string]any) (ha.Ablauf, error)
	Abbrechen(ctx context.Context, id string) error
	Gefunden(ctx context.Context) ([]ha.Fund, error)
	Ablehnen(ctx context.Context, id, name string) error
	Eintraege(ctx context.Context, dienst string) ([]ha.Eintrag, error)
	Vorhandenes(ctx context.Context) ([]ha.Da, error)
	OhneRaum(ctx context.Context) ([]ha.Neuling, error)
	Raeume(ctx context.Context) (map[string]string, error)
	NeuerRaum(ctx context.Context, name string) (string, error)
	Benennen(ctx context.Context, id, name string) error
	InRaum(ctx context.Context, areaID string, devices []string) error
}

// Setup is the program.
type Setup struct {
	Haus Haus
	Dir  string // where it keeps what it was told
	// Wege are the pages for an admin that are reached from here: address, name, what for.
	Wege [][3]string
	// HA is Home Assistant's address in a browser, "" where this page is under it.
	HA string
	// Fest: what the house has is decided elsewhere (Laib); music is shown where it is there, never offered.
	Fest bool

	mu    sync.Mutex
	fund  *ha.Fund   // the appliance that sign-in is for: its find is taken out of the way meanwhile
	offen *anmeldung // the sign-in that waits for its person; gone with a restart, as Home Assistant's
}

// gemerkt is what Setup keeps: devices that need no room, and Home
// Assistant's setup of the music while it runs.
type gemerkt struct {
	OhneRaum []string `json:"ohneRaum,omitempty"`
	Musik    string   `json:"musik,omitempty"`
}

func (s *Setup) datei() string { return filepath.Join(s.Dir, "setup.json") }

func (s *Setup) lesen() (g gemerkt) {
	if b, err := os.ReadFile(s.datei()); err == nil {
		if err := json.Unmarshal(b, &g); err != nil {
			protokoll.Printf("setup: reading what it kept: %v", err)
		}
	}
	return g
}

func (s *Setup) aendern(f func(*gemerkt)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.lesen()
	f(&g)
	return jsonfile.Save(s.datei(), g)
}

// fund and geraet are what waits; raum is a room to choose.
type (
	fund struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Was  string `json:"was"`           // what it is and what it is good for
		Da   []da   `json:"da,omitempty"`  // what the house has of it already
		Neu  string `json:"neu,omitempty"` // then: what this one would add
	}
	geraet struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Modell string `json:"modell"`
	}
	raum struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	// stand is the whole page.
	stand struct {
		Gefunden []fund     `json:"gefunden"`
		Geraete  []geraet   `json:"geraete"`
		Raeume   []raum     `json:"raeume"`
		Musik    musik      `json:"musik"`
		Anmelden *anmeldung `json:"anmelden,omitempty"`
		Satz     string     `json:"satz,omitempty"`
		Link     string     `json:"link,omitempty"` // Home Assistant's own page, where Setup cannot ask
	}
)

const (
	saysHaus  = "Home Assistant antwortet gerade nicht. Versuch es gleich noch einmal."
	saysAdmin = "Hier richtet nur ein Admin etwas ein."
	saysWeg   = "Das ist inzwischen nicht mehr da."
	saysFragt = "Dieses Gerät will noch etwas wissen, zum Beispiel ein Passwort. Das fragt Home Assistant selbst; danach gibst du ihm hier seinen Raum."
	// haGeraete is Home Assistant's own page of integrations.
	haGeraete = "/config/integrations/dashboard"
)

// jetzt is the page as it stands.
func (s *Setup) jetzt(ctx context.Context) (stand, error) {
	out := stand{Gefunden: []fund{}, Geraete: []geraet{}, Raeume: []raum{}}
	s.mu.Lock()
	out.Anmelden = s.offen
	s.mu.Unlock()
	funde, err := s.funde(ctx)
	if err != nil {
		return out, err
	}
	zuHause := slices.ContainsFunc(funde, func(f ha.Fund) bool { return f.Dienst == hausgeraet })
	if out.Musik, err = s.musik(ctx); err != nil {
		return out, err
	}
	if out.Musik.Link = s.dort(out.Musik.Link); s.Fest && out.Musik.Stand == "" {
		out.Musik = musik{Stand: "weg"}
	}
	gefunden := map[string]ha.Fund{}
	for _, f := range funde {
		if f.Dienst == musicAssistant && out.Musik.Stand != "" && out.Musik.Stand != "weg" { // below already
			continue
		}
		if zuHause && f.Dienst == hausgeraetWolke { // the same appliances, by way of the maker
			continue
		}
		out.Gefunden = append(out.Gefunden, fund{ID: f.ID, Name: nameVon(f), Was: wasIst(f.Dienst)})
		gefunden[f.ID] = f
	}
	neue, err := s.Haus.OhneRaum(ctx)
	if err != nil {
		return out, err
	}
	keinen := s.lesen().OhneRaum
	for _, n := range neue {
		if !slices.Contains(keinen, n.ID) {
			out.Geraete = append(out.Geraete, geraet{n.ID, cmp.Or(n.Name, n.Modell, "Gerät ohne Namen"), n.Modell})
		}
	}
	da, err := s.Haus.Raeume(ctx)
	if err != nil {
		return out, err
	}
	for _, id := range slices.Sorted(maps.Keys(da)) {
		out.Raeume = append(out.Raeume, raum{id, da[id]})
	}
	if len(out.Gefunden) > 0 {
		vorhanden, err := s.Haus.Vorhandenes(ctx)
		if err != nil {
			return out, err
		}
		for i, f := range out.Gefunden {
			out.Gefunden[i].Da, out.Gefunden[i].Neu = schonDa(gefunden[f.ID], f.Name, vorhanden, da)
		}
	}
	nachNamen := func(a, b string) int { return cmp.Compare(strings.ToLower(a), strings.ToLower(b)) }
	slices.SortFunc(out.Raeume, func(a, b raum) int { return nachNamen(a.Name, b.Name) })
	slices.SortFunc(out.Geraete, func(a, b geraet) int { return nachNamen(a.Name, b.Name) })
	slices.SortFunc(out.Gefunden, func(a, b fund) int { return nachNamen(a.Name, b.Name) })
	return out, nil
}

// dort is a page of Home Assistant's own as this browser reaches it.
func (s *Setup) dort(pfad string) string {
	if pfad == "" {
		return ""
	}
	return s.HA + pfad
}

// nameVon is a find as somebody knows it: its own name, else its kind's.
func nameVon(f ha.Fund) string {
	if f.Dienst == "mcp" && strings.HasPrefix(f.Name, "Homes") { // what Homes offers Home Assistant's assistant
		return "Homes für den Sprachassistenten"
	}
	if f.Dienst == "bluetooth" { // its own name is the chip's
		return "Bluetooth der Box"
	}
	if t := strings.Split(f.Name, "-"); f.Dienst == hausgeraet && len(t) > 2 { // maker, model, serial number
		return t[0] + " " + t[1]
	}
	if f.Name == "" {
		return heisst(f.Dienst)
	}
	name, _, _ := strings.Cut(f.Name, " @ ") // the computer that says so
	return name
}

// auftrag is one tap.
type auftrag struct {
	Tun  string `json:"tun"`
	ID   string `json:"id"`
	Name string `json:"name"`
	Raum string `json:"raum"`
	Neu  string `json:"neu"`  // a room that is not there yet
	Wert string `json:"wert"` // the answer to a sign-in's step
}

// tun does one and says what came of it, with Home Assistant's page where
// only that can go on.
func (s *Setup) tun(ctx context.Context, a auftrag) (satz, link string, err error) {
	switch a.Tun {
	case "verbinden":
		return s.verbinden(ctx, a.ID)
	case "anmelden":
		return s.weiter(ctx, a.Wert)
	case "abbrechen":
		s.offeneWeg(ctx)
		return "", "", nil
	case "ablehnen":
		if s.istGemerkt(a.ID) { // Home Assistant asks again when the appliance says it is there
			s.offeneWeg(ctx)
			s.merkeFund(nil)
			return "Ausgeblendet, bis Home Assistant es wieder findet.", "", nil
		}
		return "Ausgeblendet. In Home Assistant steht es unter „Ignoriert“, falls du es doch einmal brauchst.", "", s.Haus.Ablehnen(ctx, a.ID, a.Name)
	case "raum":
		return s.einraeumen(ctx, a)
	case "keinraum":
		return "Gut, das bleibt ohne Raum.", "", s.aendern(func(g *gemerkt) {
			if a.ID != "" && !slices.Contains(g.OhneRaum, a.ID) {
				g.OhneRaum = append(g.OhneRaum, a.ID)
			}
		})
	case "musik":
		if s.Fest {
			return "", "", errUnbekannt
		}
		return s.musikLos(ctx)
	}
	return "", "", errUnbekannt
}

var errUnbekannt = errors.New("setup: no such act")

// verbinden says yes to a find. What asks for more than a yes goes on in Home
// Assistant's own dialog.
func (s *Setup) verbinden(ctx context.Context, id string) (string, string, error) {
	if s.istGemerkt(id) {
		return s.anmelden(ctx, id)
	}
	a, err := s.Haus.Ablauf(ctx, id)
	if err != nil {
		return "", "", err
	}
	if a.Dienst == hausgeraet || a.Dienst == hausgeraetWolke {
		return s.anmelden(ctx, id)
	}
	if a.Art == "form" && len(a.Felder) == 0 {
		if a, err = s.Haus.Weiter(ctx, id, map[string]any{}); err != nil {
			return "", "", err
		}
	}
	switch a.Art {
	case "create_entry":
		return "Verbunden. Gib ihm jetzt noch einen Raum.", "", nil
	case "abort":
		return "Das hat nicht geklappt. Schau in Home Assistant nach, was das Gerät braucht.", haGeraete, nil
	}
	return saysFragt, haGeraete, nil
}

// einraeumen gives a device its name and its room, one that is made if need be.
func (s *Setup) einraeumen(ctx context.Context, a auftrag) (string, string, error) {
	a.Name, a.Neu = strings.TrimSpace(a.Name), strings.TrimSpace(a.Neu)
	if a.ID == "" || a.Name == "" || a.Raum == "" && a.Neu == "" {
		return "Es fehlt noch der Name oder der Raum.", "", nil
	}
	if a.Neu != "" {
		da, err := s.Haus.Raeume(ctx)
		if err != nil {
			return "", "", err
		}
		for id, name := range da { // there already, whatever its capitals
			if strings.EqualFold(name, a.Neu) {
				a.Raum = id
			}
		}
		if a.Raum == "" {
			if a.Raum, err = s.Haus.NeuerRaum(ctx, a.Neu); err != nil {
				return "", "", err
			}
		}
	}
	if err := s.Haus.Benennen(ctx, a.ID, a.Name); err != nil {
		return "", "", err
	}
	return "„" + a.Name + "“ hat jetzt seinen Raum.", "", s.Haus.InRaum(ctx, a.Raum, []string{a.ID})
}

// ServeHTTP is the page (GET /), where things stand (GET /stand) and a tap
// (POST /tun): for an admin of Home Assistant, and acting only at home.
func (s *Setup) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	if !slices.Contains(strings.Split(r.Header.Get("Remote-Groups"), ","), "admins") {
		http.Error(w, saysAdmin, http.StatusForbidden)
		return
	}
	ctx := daheim.NachAdresse(r)
	switch wo := r.Method + " " + r.URL.Path; {
	case wo == "GET /":
		s.seite(w)
	case wo != "GET /stand" && wo != "POST /tun":
		http.NotFound(w, r)
	case daheim.Hier(ctx) != nil:
		sagen(w, http.StatusConflict, "Einrichten geht nur zu Hause im WLAN.")
	case wo == "POST /tun":
		s.getippt(w, r.WithContext(ctx))
	default:
		j, err := s.jetzt(ctx)
		antwort(w, j, err)
	}
}

func (s *Setup) getippt(w http.ResponseWriter, r *http.Request) {
	// another page can send neither this kind of body nor this word unasked
	if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Sec-Fetch-Site") != "" && r.Header.Get("Sec-Fetch-Site") != "same-origin" {
		http.Error(w, "nur von dieser Seite", http.StatusForbidden)
		return
	}
	var a auftrag
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&a) != nil {
		sagen(w, http.StatusBadRequest, "Das hat Homes nicht verstanden.")
		return
	}
	satz, link, err := s.tun(r.Context(), a)
	var j stand
	if err == nil {
		j, err = s.jetzt(r.Context())
	}
	j.Satz, j.Link = satz, s.dort(link)
	antwort(w, j, err)
}

func antwort(w http.ResponseWriter, j stand, err error) {
	switch {
	case errors.Is(err, ha.ErrNotFound):
		sagen(w, http.StatusNotFound, saysWeg)
	case errors.Is(err, errUnbekannt):
		sagen(w, http.StatusBadRequest, "Das kennt Homes Setup nicht.")
	case err != nil:
		protokoll.Printf("setup: Home Assistant: %v", err)
		sagen(w, http.StatusBadGateway, saysHaus)
	default:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(j)
	}
}

func sagen(w http.ResponseWriter, code int, satz string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"fehler": satz})
}
