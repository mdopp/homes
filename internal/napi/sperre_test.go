package napi

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/protokoll/protokollfake"

	"github.com/mdopp/homes/internal/kontaktantwort"
)

// The tests of the way names go to the phone run with it lifted; the pause's own tests
// (namenPause) switch it on (Schutz 2026-11-30).
func TestMain(m *testing.M) {
	kontaktantwort.NamenAnsTelefon = true
	protokollfake.Main(m)
}

// namenPause runs t with names held from the phone, as the box runs by default.
func namenPause(t *testing.T) {
	t.Helper()
	kontaktantwort.NamenAnsTelefon = false
	t.Cleanup(func() { kontaktantwort.NamenAnsTelefon = true })
}

// Schutz 2026-11-30: while names do not go to the phone, GET /napi/kontakte/korrekturen serves
// no name — neither one taken before (held, still kept) nor a review's — and the rest of the
// same correction as before; a correction that is a name only is not served at all; the phone's
// report leaves the held name as it is. Another person's phone sees none of it.
func TestKorrekturenServeNoNameWhilePaused(t *testing.T) {
	store := &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	ct := caldav.Contact{UID: "k1", Name: "Björn Würfel (Geb. Siebrands)", Given: "Björn Würfel (Geb.", Family: "Siebrands)"}
	nurName, _ := store.FuersTelefon("anna", ct, []kontaktantwort.Aenderung{{Art: "vorname", Vorher: "Björn Würfel (Geb.", Nachher: "Björn"}})
	mit, _ := store.FuersTelefon("anna", ct, []kontaktantwort.Aenderung{{Art: "nachname", Vorher: "Siebrands)", Nachher: "Würfel"}, {Art: kontaktantwort.ArtGruppe, Nachher: "Familie"}})
	namenPause(t)
	vorher := kontaktantwort.Felder{Vorname: "Oma", Nachname: "Hilde"}
	token, f, _ := store.Neu("anna", "Anna", kontaktantwort.Privat, "k2", vorher)
	store.Beantworten(token, kontaktantwort.Antwort{Aenderungen: kontaktantwort.Vergleich(vorher, kontaktantwort.Felder{Vorname: "Hilde", Nachname: "Meier", Position: "Rentnerin"})})
	got, _ := store.Eine(f.ID, "anna")
	store.Entscheiden(f.ID, "anna", kontaktantwort.Stand(got, true, nil))
	people := map[string]string{"anna1": "anna", "ben1": "ben"}
	h := Handler(Config{Validate: StaticValidator([]string{"anna1", "ben1"}), Haushalt: haushalt.Config{Contacts: &caldav.Client{URL: "http://127.0.0.1:1"}},
		Antworten: store, Whoami: func(b string) (string, bool) { p, ok := people[b]; return p, ok }})
	call := func(method, path, bearer, body string) (int, string) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+bearer)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	_, body := call("GET", "/napi/kontakte/korrekturen", "anna1", "")
	var out struct {
		Korrekturen []struct {
			ID          string
			Aenderungen []map[string]any
		}
	}
	json.Unmarshal([]byte(body), &out)
	if len(out.Korrekturen) != 2 || strings.Contains(body, nurName.ID) || strings.Contains(body, `"art":"name"`) || strings.Contains(body, "vorname\":\"Björn\"") {
		t.Fatalf("served: %s", body)
	}
	for _, k := range out.Korrekturen {
		if len(k.Aenderungen) != 1 || k.Aenderungen[0]["art"] != map[bool]string{true: "gruppe", false: "position"}[k.ID == mit.ID] {
			t.Errorf("%s: %v", k.ID, k.Aenderungen)
		}
	}
	if _, body := call("GET", "/napi/kontakte/korrekturen", "ben1", ""); body != `{"korrekturen":[]}`+"\n" {
		t.Errorf("ben's phone: %s", body)
	}
	if code, _ := call("POST", "/napi/kontakte/korrekturen/"+mit.ID, "anna1", `{"geschrieben":[1]}`); code != 200 {
		t.Fatalf("report: %d", code)
	}
	if g, _ := store.Eine(mit.ID, "anna"); g.Aenderungen[0].Stand != kontaktantwort.Angenommen || g.Aenderungen[1].Stand != kontaktantwort.Uebernommen {
		t.Errorf("after the report: %+v", g.Aenderungen)
	}
	if _, err := store.Eine(nurName.ID, "anna"); err != nil {
		t.Errorf("the held name is gone: %v", err)
	}
}
