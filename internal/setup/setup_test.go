package setup

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/ha"
)

// haus is a Home Assistant with one find, one device and an app store.
type haus struct {
	laden     bool // has a store of apps
	stumm     error
	funde     []ha.Fund
	neue      []ha.Neuling
	da        []ha.Da
	raeume    map[string]string
	felder    []any
	ablauf    ha.Ablauf
	eintraege []ha.Eintrag
	getan     []string
}

func (h *haus) tat(s ...string) { h.getan = append(h.getan, strings.Join(s, " ")) }
func (h *haus) Einrichten(_ context.Context, d string) (ha.Ablauf, error) {
	h.tat("einrichten", d)
	h.ablauf = ha.Ablauf{ID: "m1", Art: "form", Schritt: "manual"}
	if h.laden {
		h.ablauf.Schritt = "on_supervisor"
	}
	return h.ablauf, h.stumm
}
func (h *haus) Ablauf(_ context.Context, id string) (ha.Ablauf, error) {
	if id == "f1" && len(h.funde) > 0 {
		return ha.Ablauf{ID: id, Art: "form", Felder: h.felder}, h.stumm
	}
	if h.ablauf.ID != id {
		return ha.Ablauf{}, ha.ErrNotFound
	}
	return h.ablauf, h.stumm
}
func (h *haus) Weiter(_ context.Context, id string, was map[string]any) (ha.Ablauf, error) {
	b, _ := json.Marshal(was)
	h.tat("weiter", id, string(b))
	if id == "f1" {
		h.funde = nil
		return ha.Ablauf{Art: "create_entry"}, h.stumm
	}
	h.ablauf = ha.Ablauf{ID: id, Art: "progress", Schritt: "install_app"}
	return h.ablauf, h.stumm
}
func (h *haus) Abbrechen(_ context.Context, id string) error {
	h.tat("abbrechen", id)
	h.ablauf = ha.Ablauf{}
	return h.stumm
}
func (h *haus) Gefunden(context.Context) ([]ha.Fund, error) { return h.funde, h.stumm }
func (h *haus) Ablehnen(_ context.Context, id, name string) error {
	h.tat("ablehnen", id, name)
	h.funde = nil
	return h.stumm
}
func (h *haus) Eintraege(context.Context, string) ([]ha.Eintrag, error) { return h.eintraege, h.stumm }
func (h *haus) Vorhandenes(context.Context) ([]ha.Da, error)            { return h.da, h.stumm }
func (h *haus) Adresse(context.Context, string) string                  { return "" }
func (h *haus) OhneRaum(context.Context) ([]ha.Neuling, error)          { return h.neue, h.stumm }
func (h *haus) Raeume(context.Context) (map[string]string, error)       { return h.raeume, h.stumm }
func (h *haus) NeuerRaum(_ context.Context, n string) (string, error) {
	h.tat("raum", n)
	return "r-neu", h.stumm
}
func (h *haus) Benennen(_ context.Context, id, name string) error {
	h.tat("name", id, name)
	return h.stumm
}
func (h *haus) InRaum(_ context.Context, r string, d []string) error {
	h.tat("in", r, strings.Join(d, ","))
	h.neue = nil
	return h.stumm
}

const hier, weg = "192.168.1.5", "203.0.113.9"

func frag(t *testing.T, s *Setup, art, pfad, von, wer, body string) (stand, int, string) {
	t.Helper()
	r := httptest.NewRequest(art, pfad, strings.NewReader(body))
	r.Header.Set("X-Forwarded-For", von)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Remote-Groups", wer)
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	var j stand
	json.Unmarshal(w.Body.Bytes(), &j)
	return j, w.Code, w.Body.String()
}

func tipp(t *testing.T, s *Setup, body string) stand {
	t.Helper()
	j, c, b := frag(t, s, "POST", "/tun", hier, "admins", body)
	if c != 200 {
		t.Fatalf("%s: %d %s", body, c, b)
	}
	return j
}

func neu(t *testing.T) (*haus, *Setup) {
	h := &haus{laden: true, funde: []ha.Fund{{ID: "f1", Dienst: "ipp", Name: "Drucker im Flur"}}, neue: []ha.Neuling{{ID: "d1", Name: "Dimmer 7", Modell: "Firma X"}},
		raeume: map[string]string{"bad": "Bad", "az": "Arbeitszimmer"}}
	return h, &Setup{Haus: h, Dir: t.TempDir()}
}

func TestANewDeviceGetsItsNameAndRoom(t *testing.T) {
	h, s := neu(t)
	j, _, _ := frag(t, s, "GET", "/stand", hier, "admins", "")
	if len(j.Gefunden) != 1 || j.Gefunden[0].Name != "Drucker im Flur" || len(j.Geraete) != 1 || len(j.Raeume) != 2 || j.Raeume[0].Name != "Arbeitszimmer" {
		t.Fatalf("%+v", j)
	}
	if j = tipp(t, s, `{"tun":"verbinden","id":"f1"}`); len(j.Gefunden) != 0 || !strings.Contains(j.Satz, "Verbunden") {
		t.Errorf("%+v", j)
	}
	if j = tipp(t, s, `{"tun":"raum","id":"d1","name":" "}`); len(h.getan) != 1 || !strings.Contains(j.Satz, "fehlt") {
		t.Errorf("without a name: %+v %v", j, h.getan)
	}
	if j = tipp(t, s, `{"tun":"raum","id":"d1","name":"Licht","neu":"Flur"}`); len(j.Geraete) != 0 {
		t.Errorf("%+v", j)
	}
	if g := strings.Join(h.getan, "; "); g != "weiter f1 {}; raum Flur; name d1 Licht; in r-neu d1" {
		t.Error(g)
	}
	h.getan = nil
	if tipp(t, s, `{"tun":"raum","id":"d1","name":"Licht","neu":"bad"}`); strings.Join(h.getan, "; ") != "name d1 Licht; in bad d1" {
		t.Error("a room that is there:", h.getan)
	}
}

func TestWhatNeedsNoRoomIsAskedOnce(t *testing.T) {
	h, s := neu(t)
	h.felder = []any{map[string]any{"name": "password"}}
	if j := tipp(t, s, `{"tun":"verbinden","id":"f1"}`); j.Link != haGeraete || len(h.getan) != 0 {
		t.Errorf("one that wants a password: %+v %v", j, h.getan)
	}
	if j := tipp(t, s, `{"tun":"ablehnen","id":"f1","name":"Drucker im Flur"}`); len(j.Gefunden) != 0 {
		t.Errorf("%+v", j)
	}
	for range 2 {
		if j := tipp(t, s, `{"tun":"keinraum","id":"d1"}`); len(j.Geraete) != 0 || len(s.lesen().OhneRaum) != 1 {
			t.Errorf("%+v", j)
		}
	}
}

func TestMusicIsSetUpByHomeAssistantAndSaidInWords(t *testing.T) {
	h, s := neu(t)
	if j := tipp(t, s, `{"tun":"musik"}`); j.Musik.Teil != 1 || j.Musik.Stand != "laeuft" {
		t.Errorf("%+v", j.Musik)
	}
	n := len(h.getan)
	if tipp(t, s, `{"tun":"musik"}`); len(h.getan) != n {
		t.Error("a second tap began again:", h.getan)
	}
	schritt := func(a ha.Ablauf) musik {
		a.ID = "m1"
		h.ablauf = a
		if a.Art == "" {
			h.ablauf = ha.Ablauf{}
		}
		j, _, _ := frag(t, s, "GET", "/stand", hier, "admins", "")
		return j.Musik
	}
	if m := schritt(ha.Ablauf{Art: "progress", Schritt: "start_app"}); m.Teil != 2 {
		t.Errorf("%+v", m)
	}
	if m := schritt(ha.Ablauf{Art: "external", Schritt: "onboarding", Adresse: "http://homeassistant.local:8123/app/x_music"}); m.Stand != "du" || m.Link != "/app/x_music" {
		t.Errorf("%+v", m)
	}
	if m := schritt(ha.Ablauf{}); m.Stand != "fehler" || m.Link != "" {
		t.Errorf("broken off: %+v", m)
	}
	if j := tipp(t, s, `{"tun":"musik"}`); j.Musik.Teil != 1 {
		t.Errorf("again: %+v", j.Musik)
	}
	h.eintraege = []ha.Eintrag{{Stand: "loaded"}}
	if m := schritt(ha.Ablauf{}); m.Stand != "da" || s.lesen().Musik != "" {
		t.Errorf("there: %+v", m)
	}
	h.eintraege[0].Stand = "setup_retry"
	if m := schritt(ha.Ablauf{}); m.Stand != "fehler" || m.Link == "" {
		t.Errorf("there and silent: %+v", m)
	}
	h, s = neu(t)
	h.laden = false
	if j := tipp(t, s, `{"tun":"musik"}`); !strings.Contains(j.Satz, "compose.yaml") || j.Musik.Stand != "" || h.getan[len(h.getan)-1] != "abbrechen m1" {
		t.Errorf("without a store: %+v %v", j, h.getan)
	}
}

func TestOnlyAnAdminAtHomeSetsUp(t *testing.T) {
	h, s := neu(t)
	const a = `{"tun":"musik"}`
	for _, x := range []struct {
		art, pfad, von, wer, body string
		soll                      int
	}{
		{"GET", "/", hier, "", "", 403}, {"GET", "/stand", hier, "users", "", 403}, {"POST", "/tun", hier, "", a, 403},
		{"POST", "/tun", weg, "admins", a, 409}, {"POST", "/tun", "", "admins", a, 409},
		{"POST", "/tun", hier, "admins", "{", 400}, {"POST", "/tun", hier, "admins", `{"tun":"alles"}`, 400},
		{"GET", "/", hier, "admins", "", 200}, {"GET", "/stand", weg, "admins", "", 409}, {"GET", "/tun", hier, "admins", "", 404},
	} {
		if _, c, b := frag(t, s, x.art, x.pfad, x.von, x.wer, x.body); c != x.soll {
			t.Errorf("%+v: %d %s", x, c, b)
		}
	}
	r := httptest.NewRequest("POST", "/tun", strings.NewReader(a)) // another page's form
	r.Header.Set("X-Forwarded-For", hier)
	r.Header.Set("Remote-Groups", "admins")
	r.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()
	if s.ServeHTTP(w, r); w.Code != 403 {
		t.Error("another page's form:", w.Code)
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	if w = httptest.NewRecorder(); true {
		s.ServeHTTP(w, r)
	}
	if w.Code != 403 || len(h.getan) != 0 {
		t.Error("another page:", w.Code, h.getan)
	}
	h.stumm = errors.New("gone")
	if _, c, b := frag(t, s, "GET", "/stand", hier, "admins", ""); c != 502 || !strings.Contains(b, "antwortet gerade nicht") {
		t.Error(c, b)
	}
}

func TestTheMusicIsOfferedOnce(t *testing.T) {
	h, s := neu(t)
	h.funde = append(h.funde, ha.Fund{ID: "f2", Dienst: "music_assistant", Name: "Music Assistant"}, ha.Fund{ID: "f3", Dienst: "mcp", Name: "Homes (Experiment)"})
	namen := func() string {
		j, _, _ := frag(t, s, "GET", "/stand", hier, "admins", "")
		out := ""
		for _, f := range j.Gefunden {
			out += f.Name + ";"
		}
		return out
	}
	if got := namen(); got != "Drucker im Flur;Homes für den Sprachassistenten;Music Assistant;" {
		t.Error("found beside a NAS, it is the way to connect it:", got)
	}
	h.eintraege = []ha.Eintrag{{Stand: "loaded"}}
	if got := namen(); got != "Drucker im Flur;Homes für den Sprachassistenten;" {
		t.Error("there already:", got)
	}
}
