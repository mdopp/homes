package napi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
)

// Kontakt prüfen lassen (owner 2026-11-07): the phone gets only its
// person's accepted changes, says which it wrote, and gets none again.
func TestKorrekturenForThePhone(t *testing.T) {
	store := &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	vorher := kontaktantwort.Felder{Vorname: "Oma", Nachname: "Hilde", Telefone: []kontaktantwort.Telefon{{Nummer: "0711 445566", Art: "privat"}}}
	nachher := vorher
	nachher.Telefone = []kontaktantwort.Telefon{{Nummer: "0711 445577", Art: "privat"}}
	nachher.Position = "Rentnerin"
	token, f, _ := store.Neu("anna", "Anna", kontaktantwort.Privat, "3789r1-2B4D", vorher)
	store.Beantworten(token, kontaktantwort.Antwort{Aenderungen: kontaktantwort.Vergleich(vorher, nachher)})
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
	if code, body := call("GET", "/napi/kontakte/korrekturen", "anna1", ""); code != 200 || body != `{"korrekturen":[]}`+"\n" {
		t.Fatalf("undecided: %d %s", code, body)
	}
	got, _ := store.Eine(f.ID, "anna")
	store.Entscheiden(f.ID, "anna", kontaktantwort.Stand(got, false, []int{0}))
	code, body := call("GET", "/napi/kontakte/korrekturen", "anna1", "")
	var out struct {
		Korrekturen []struct {
			ID, UID     string
			Aenderungen []map[string]any
		}
	}
	json.Unmarshal([]byte(body), &out)
	if code != 200 || len(out.Korrekturen) != 1 || out.Korrekturen[0].UID != "3789r1-2B4D" || len(out.Korrekturen[0].Aenderungen) != 1 {
		t.Fatalf("accepted: %d %s", code, body)
	}
	a := out.Korrekturen[0].Aenderungen[0]
	if a["nr"] != 0.0 || a["art"] != "telefon" || a["vorher"] != "0711 445566" || a["nachher"] != "0711 445577" || a["nachher_art"] != "privat" || a["stand"] != nil {
		t.Errorf("the change as the app reads it: %v", a)
	}
	if _, body := call("GET", "/napi/kontakte/korrekturen", "ben1", ""); strings.Contains(body, "3789") {
		t.Errorf("ben's phone gets anna's: %s", body)
	}
	if code, _ := call("POST", "/napi/kontakte/korrekturen/"+f.ID, "ben1", `{"geschrieben":[0]}`); code != http.StatusNotFound {
		t.Errorf("ben's phone marks anna's: %d", code)
	}
	if code, body := call("POST", "/napi/kontakte/korrekturen/"+f.ID, "anna1", `{"geschrieben":[0]}`); code != 200 {
		t.Fatalf("done: %d %s", code, body)
	}
	if _, body := call("GET", "/napi/kontakte/korrekturen", "anna1", ""); body != `{"korrekturen":[]}`+"\n" {
		t.Errorf("a written one again: %s", body)
	}
	if done, _ := store.Eine(f.ID, "anna"); done.Aenderungen[0].Stand != kontaktantwort.Uebernommen || done.Aenderungen[1].Stand != kontaktantwort.Abgelehnt {
		t.Errorf("stand %+v", done.Aenderungen)
	}
}

// owner 2026-11-08: the phone gets one street line (the card's own as
// before, the new one street and number as the country writes them), the
// main number, the photo as base64 and the message for the note.
func TestKorrekturenCarryTheStreetLineTheMainOneThePhotoAndTheNote(t *testing.T) {
	store := &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	vorher := kontaktantwort.Felder{Vorname: "Oma", Adressen: []kontaktantwort.Adresse{{Strasse: "Hauptstraße", Hausnummer: "5", PLZ: "12345", Ort: "Stadt", Wie: "5 Hauptstraße"}}}
	nachher := kontaktantwort.Felder{Vorname: "Oma", Telefone: []kontaktantwort.Telefon{{Nummer: "0711 1", Art: "privat", Haupt: true}},
		Adressen: []kontaktantwort.Adresse{{Strasse: "Hauptstraße", Hausnummer: "7", PLZ: "12345", Ort: "Stadt"}}, Foto: []byte{0xff, 0xd8}, Nachricht: "Neu hier"}
	token, f, _ := store.Neu("anna", "Anna", kontaktantwort.Privat, "k", vorher)
	store.Beantworten(token, kontaktantwort.Antwort{Aenderungen: kontaktantwort.Vergleich(vorher, nachher)})
	got, _ := store.Eine(f.ID, "anna")
	store.Entscheiden(f.ID, "anna", kontaktantwort.Stand(got, false, []int{0, 1, 2, 3}))
	h := Handler(Config{Validate: StaticValidator([]string{"anna1"}), Haushalt: haushalt.Config{Contacts: &caldav.Client{URL: "http://127.0.0.1:1"}},
		Antworten: store, Whoami: func(string) (string, bool) { return "anna", true }})
	req := httptest.NewRequest("GET", "/napi/kontakte/korrekturen", nil)
	req.Header.Set("Authorization", "Bearer anna1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	for _, want := range []string{`"nachher_haupt":true`, `"vorher_adresse":{"strasse":"5 Hauptstraße","plz":"12345","ort":"Stadt"}`,
		`"nachher_adresse":{"strasse":"Hauptstraße 7","plz":"12345","ort":"Stadt"}`, `"art":"foto"`, `"bild":"/9g="`, `"art":"notiz"`, `"nachher":"Neu hier"`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("missing %s in %s", want, rec.Body.String())
		}
	}
	if strings.Contains(rec.Body.String(), `"wie"`) || strings.Contains(rec.Body.String(), `"hausnummer"`) {
		t.Errorf("the page's parts reach the phone: %s", rec.Body.String())
	}
}

// Field bug 2026-11-30: what the phone says it wrote, Homes writes into its mirror of the phone
// itself (the pages read it; the app's backup may never run): every kind the phone writes — the
// names and Zusatz, a group, the Über, a relation — and only what it wrote; another person's
// answer touches no card of anna's.
func TestKorrekturGeschriebenBringtDenSpiegelMit(t *testing.T) {
	fake := davfake.New("homes", "pw")
	t.Cleanup(fake.Close)
	fake.AddAddressBook("/anna/handy-kontakte/", "Handy-Kontakte")
	uid := "3789r1.2B4D%2F"
	fake.Put("/anna/handy-kontakte/"+caldav.CardHref(uid), "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:"+uid+"\r\nFN:Thomas - Kita\r\nX-ANDROID-CUSTOM:vnd.android.cursor.item/relation;Björn;11;;;;;;;;;;;;;\r\nX-HOMES-INHALT:abc\r\nEND:VCARD\r\n")
	dav := &caldav.Client{URL: fake.URL, User: "homes", Password: "pw"}
	store := &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	ct := caldav.Contact{UID: uid, Name: "Thomas - Kita", Ueber: "Björn"}
	v := kontaktantwort.Vorschlag{Contact: ct, Vorname: "Thomas", Zusatz: "Kita", Gruppe: "Kita"}
	as := append(v.Aenderungen(), kontaktantwort.Aenderung{Art: kontaktantwort.ArtUeber, Vorher: "Björn", Nachher: "Eva"}, kontaktantwort.Aenderung{Art: "position", Nachher: "Erzieher"})
	f, err := store.FuersTelefon("anna", ct, as)
	if err != nil {
		t.Fatal(err)
	}
	store.Handy("anna", gesichter.HandyAenderung{UID: uid, AltVorname: "Thomas", Mit: "Eva", Art: "freund"})
	people := map[string]string{"anna1": "anna", "ben1": "ben"}
	h := Handler(Config{Validate: StaticValidator([]string{"anna1", "ben1"}), Haushalt: haushalt.Config{Contacts: dav},
		Antworten: store, Whoami: func(b string) (string, bool) { p, ok := people[b]; return p, ok }})
	post := func(bearer, id, body string) int {
		req := httptest.NewRequest("POST", "/napi/kontakte/korrekturen/"+id, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+bearer)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	karte := func() string { return fake.Objects()["/anna/handy-kontakte/"+caldav.CardHref(uid)] }
	if post("ben1", f.ID, `{"geschrieben":[0,1,2,3,4]}`) != http.StatusNotFound || strings.Contains(karte(), "Kita;") {
		t.Fatalf("ben's answer touched anna's mirror:\n%s", karte())
	}
	nr := len(as) - 1 // the position: the phone could not
	geschrieben, _ := json.Marshal(slicesUpTo(nr))
	if code := post("anna1", f.ID, `{"geschrieben":`+string(geschrieben)+`}`); code != 200 {
		t.Fatalf("done: %d", code)
	}
	got := karte()
	for _, want := range []string{"N:;Thomas;;;Kita\r\n", "FN:Thomas (Kita)\r\n", "CATEGORIES:Kita\r\n", "RELATED;TYPE=x-referred-by;VALUE=text:Eva\r\n", "X-HOMES-INHALT:abc\r\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("the mirror lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "X-ANDROID-CUSTOM") || strings.Contains(got, "Erzieher") {
		t.Errorf("the old Über or what the phone did not write:\n%s", got)
	}
	rel := store.FuersHandy("anna")
	if len(rel) != 1 || post("anna1", rel[0].ID, `{"geschrieben":[0]}`) != 200 || !strings.Contains(karte(), "RELATED;TYPE=friend;VALUE=text:Eva\r\n") || !strings.Contains(karte(), "x-referred-by") {
		t.Errorf("the relation:\n%s", karte())
	}
}

// slicesUpTo is 0 … n-1.
func slicesUpTo(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}
