package napi

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/teilen"
)

// teilenHandler: michael an admin, anna not; both paired; anna's phone mirrors one contact, Erika Beispiel.
func teilenHandler(t *testing.T) (*teilen.Store, *kontaktantwort.Store, func(method, path, bearer, body string) (int, map[string]any)) {
	t.Helper()
	q := &einrichten.Quellen{Admins: einrichten.OpenAdmins(t.TempDir())}
	q.SahAdmin("michael", true)
	q.SahAdmin("anna", false)
	fake := davfake.New("homes", "pw")
	t.Cleanup(fake.Close)
	fake.AddAddressBook("/anna/handy-kontakte/", "Handy-Kontakte")
	fake.Put("/anna/handy-kontakte/e.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:0r7-ERIKA\r\nFN:Erika Beispiel\r\nN:Beispiel;Erika;;;\r\nTEL;TYPE=CELL:+49 151 23456789\r\nEND:VCARD\r\n")
	st, antworten := &teilen.Store{}, &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	people := map[string]string{"m1": "michael", "a1": "anna", "x1": "../x"}
	h := Handler(Config{Validate: StaticValidator([]string{"m1", "a1", "x1"}), Whoami: func(b string) (string, bool) { p, ok := people[b]; return p, ok },
		Haushalt: haushalt.Config{Contacts: &caldav.Client{URL: fake.URL, User: "homes", Password: "pw"}, PhoneCountry: "49"},
		Teilen:   st, Antworten: antworten, KontaktURL: "https://kontakt.example.org", Einrichtung: q})
	return st, antworten, func(method, path, bearer, body string) (int, map[string]any) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+bearer)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s %s: not JSON (%d): %s", method, path, rec.Code, rec.Body.String())
		}
		return rec.Code, out
	}
}

var teilenLink = regexp.MustCompile(`^https://kontakt\.example\.org/t/([A-Za-z0-9_-]{43})$`)

// owner 2026-11-28: a session for any paired person, its link, 30 minutes; the app sets what the
// page shows, reads whether it was opened, and ends it — its own only.
func TestTeilenSession(t *testing.T) {
	st, _, call := teilenHandler(t)
	code, out := call("POST", "/napi/teilen", "a1", `{"vorname":"Anna"}`)
	m := teilenLink.FindStringSubmatch(out["link"].(string))
	bis, err := time.Parse(time.RFC3339, out["gueltig_bis"].(string))
	if code != 201 || out["ok"] != true || m == nil || err != nil || time.Until(bis) < 29*time.Minute || out["id"] == "" {
		t.Fatalf("POST: %d %v", code, out)
	}
	id, token := out["id"].(string), m[1]
	if a, _, _ := st.Zum(token, false); a.Vorname != "Anna" {
		t.Errorf("the page's name: %q", a.Vorname)
	}
	if code, out := call("GET", "/napi/teilen/"+id, "a1", ""); code != 200 || out["geoeffnet"] != false || out["eingetragen"] != false || out["gueltig_bis"] == nil {
		t.Errorf("GET: %d %v", code, out)
	}
	if code, out := call("PUT", "/napi/teilen/"+id, "a1", `{"vorname":"Anna","karte":{"mobil":"0151 2345678"},"wlan":{"ssid":"Gast","kennwort":"pw"}}`); code != 200 || out["ok"] != true {
		t.Errorf("PUT: %d %v", code, out)
	}
	a, _, _ := st.Zum(token, true)
	if a.Karte == nil || a.Karte.Mobil != "0151 2345678" || a.Karte.Name != "" || a.WLAN.SSID != "Gast" || a.Eintragen {
		t.Errorf("released: %+v", a)
	}
	if _, out := call("GET", "/napi/teilen/"+id, "a1", ""); out["geoeffnet"] != true {
		t.Errorf("opened: %v", out)
	}
	// owner 2026-11-29: the nicknames and tags the sharer ticked; a card of none of them is none
	if code, _ := call("PUT", "/napi/teilen/"+id, "a1", `{"karte":{"spitznamen":["Anni"],"profile":[{"plattform":"steam","name":"anni_88"}]}}`); code != 200 {
		t.Errorf("PUT spitznamen: %d", code)
	}
	if a, _, _ := st.Zum(token, false); a.Karte == nil || a.Karte.Spitznamen[0] != "Anni" || a.Karte.Profile[0] != (teilen.Profil{Plattform: "Steam", Name: "anni_88"}) {
		t.Errorf("released: %+v", a.Karte)
	}
	if call("PUT", "/napi/teilen/"+id, "a1", `{"karte":{"spitznamen":[],"profile":[]}}`); func() bool { a, _, _ := st.Zum(token, false); return a.Karte != nil }() {
		t.Error("an empty card released")
	}
	if code, out := call("PUT", "/napi/teilen/"+id, "a1", `{"karte":{"geburtstag":"morgen"}}`); code != 400 || out["ok"] != false || out["error"] == "" {
		t.Errorf("a birthday that is no day: %d %v", code, out)
	}
	if code, _ := call("DELETE", "/napi/teilen/"+id, "a1", ""); code != 200 {
		t.Errorf("DELETE: %d", code)
	}
	if a, _, _ := st.Zum(token, false); !a.Beendet || a.Karte != nil || a.WLAN != nil {
		t.Errorf("ended: %+v", a)
	}
	for _, method := range []string{"GET", "PUT"} {
		if code, out := call(method, "/napi/teilen/"+id, "a1", `{}`); code != 410 || out["error"] != "Dieses Teilen ist schon vorbei. Starte ein neues." {
			t.Errorf("%s after the end: %d %v", method, code, out)
		}
	}
	if code, _ := call("POST", "/napi/teilen", "m1", ""); code != 201 { // no body: the login's name
		t.Errorf("POST without a body: %d", code)
	}
}

// Another person's session answers as one that never was; a device without a person is refused.
func TestTeilenOnlyItsPerson(t *testing.T) {
	_, _, call := teilenHandler(t)
	_, out := call("POST", "/napi/teilen", "m1", "")
	id := out["id"].(string)
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		if code, out := call(method, "/napi/teilen/"+id, "a1", `{"wlan":{"ssid":"x"}}`); code != 404 || out["error"] != "Dieses Teilen gibt es nicht (mehr)." {
			t.Errorf("%s by anna: %d %v", method, code, out)
		}
	}
	if code, _ := call("GET", "/napi/teilen/"+id, "m1", ""); code != 200 {
		t.Errorf("michael's own: %d", code)
	}
	if code, _ := call("POST", "/napi/teilen", "x1", ""); code != 403 {
		t.Errorf("no person: %d", code)
	}
}

// eintragen is any person's (owner 2026-11-28: „Warum ins Haushalt-Telefonbuch und nicht meins?“):
// it makes one link of Kontaktdaten eintragen lassen for the page, kept across PUTs, its answer for
// the sharer's own Handy-Kontakte; GET says once the guest answered it, with what came.
func TestTeilenEintragenForTheSharersOwnBook(t *testing.T) {
	st, antworten, call := teilenHandler(t)
	_, out := call("POST", "/napi/teilen", "a1", `{"vorname":"Anna"}`)
	id, token := out["id"].(string), teilenLink.FindStringSubmatch(out["link"].(string))[1]
	if code, out := call("PUT", "/napi/teilen/"+id, "a1", `{"eintragen":true}`); code != 200 || out["ok"] != true {
		t.Fatalf("anna, no admin: %d %v", code, out)
	}
	a, _, _ := st.Zum(token, false)
	call("PUT", "/napi/teilen/"+id, "a1", `{"eintragen":true,"wlan":{"ssid":"Gast"}}`)
	b, _, _ := st.Zum(token, false)
	if !a.Eintragen || a.Einladung.Token == "" || b.Einladung != a.Einladung {
		t.Fatalf("the form's link: %+v then %+v", a.Einladung, b.Einladung)
	}
	f, err := antworten.Zum(a.Einladung.Token)
	if err != nil || !f.Neu || f.Wer != "anna" || f.Von != "Anna" || f.Buch != kontaktantwort.Privat {
		t.Fatalf("the link: %+v %v", f, err)
	}
	if _, out := call("GET", "/napi/teilen/"+id, "a1", ""); out["eingetragen"] != false || out["eingang"] != nil {
		t.Errorf("before the answer: %v", out)
	}
	antworten.Beantworten(a.Einladung.Token, kontaktantwort.Antwort{Aenderungen: kontaktantwort.Vergleich(kontaktantwort.Felder{}, kontaktantwort.Felder{
		Vorname: "Erika", Nachname: "Beispiel", Telefone: []kontaktantwort.Telefon{{Nummer: "0151 2345 6789", Art: "mobil"}}, Mails: []kontaktantwort.Mail{{Adresse: "erika@example.org"}},
		Adressen: []kontaktantwort.Adresse{{Strasse: "Hauptstraße", Hausnummer: "5", PLZ: "12345", Ort: "Stadt"}}, Geburtstag: "--04-12"})})
	_, out = call("GET", "/napi/teilen/"+id, "a1", "")
	e, _ := out["eingang"].(map[string]any)
	got, _ := json.Marshal(e)
	want := `{"felder":[{"art":"telefon","wert":"0151 2345 6789"},{"art":"mail","wert":"erika@example.org"},{"art":"adresse","wert":"Hauptstraße 5, 12345 Stadt"},` +
		`{"art":"geburtstag","wert":"12.04."}],"id":"` + f.ID + `","initialen":"EB","kandidat":{"gruende":["mobil","name"],"name":"Erika Beispiel","uid":"0r7-ERIKA"},"name":"Erika Beispiel","stand":"offen"}`
	if out["eingetragen"] != true || string(got) != want {
		t.Errorf("after the answer:\n got %s\nwant %s", got, want)
	}
	if len(antworten.ZuPruefen("anna")) != 1 {
		t.Errorf("the answer waits for anna's review: %v", antworten.ZuPruefen("anna"))
	}
	if code, out := call("GET", "/napi/teilen/"+id, "m1", ""); code != 404 || out["eingang"] != nil {
		t.Errorf("another person: %d %v", code, out)
	}
}

// „In meine Kontakte“ (owner 2026-11-28): one tap decides the answer for the sharer's phone — into
// the card it may be, or as a new contact — and answers what the phone writes now; asked again
// while it waits, the same; decided otherwise, a sentence; nothing arrived yet, a sentence; and an
// ended session still takes it, as the answer outlives it. Nothing is written to an address book.
func TestTeilenUebernehmen(t *testing.T) {
	st, antworten, call := teilenHandler(t)
	// gesendet is a session of anna's whose guest sent nachher
	gesendet := func(t *testing.T, nachher kontaktantwort.Felder) string {
		t.Helper()
		_, out := call("POST", "/napi/teilen", "a1", `{"vorname":"Anna"}`)
		id, token := out["id"].(string), teilenLink.FindStringSubmatch(out["link"].(string))[1]
		call("PUT", "/napi/teilen/"+id, "a1", `{"eintragen":true}`)
		if code, out := call("POST", "/napi/teilen/"+id+"/uebernehmen", "a1", `{"ziel":""}`); code != 400 || out["error"] != "Es ist noch nichts angekommen." {
			t.Errorf("nothing yet: %d %v", code, out)
		}
		a, _, _ := st.Zum(token, false)
		if _, err := antworten.Beantworten(a.Einladung.Token, kontaktantwort.Antwort{Aenderungen: kontaktantwort.Vergleich(kontaktantwort.Felder{}, nachher)}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	arten := func(k any) string {
		var out []string
		for _, a := range k.(map[string]any)["aenderungen"].([]any) {
			out = append(out, a.(map[string]any)["art"].(string))
		}
		return strings.Join(out, " ")
	}

	t.Run("new", func(t *testing.T) {
		id := gesendet(t, kontaktantwort.Felder{Vorname: "Maria", Nachname: "Muster", Telefone: []kontaktantwort.Telefon{{Nummer: "0160 1112223", Art: "mobil"}}})
		code, out := call("POST", "/napi/teilen/"+id+"/uebernehmen", "a1", `{"ziel":""}`)
		k, _ := out["korrektur"].(map[string]any)
		if code != 200 || out["name"] != "Maria Muster" || k == nil || k["uid"] != "" || k["name"] != "Maria Muster" || arten(k) != "name telefon" {
			t.Fatalf("%d %v", code, out)
		}
		if again, out2 := call("POST", "/napi/teilen/"+id+"/uebernehmen", "a1", `{"ziel":""}`); again != 200 || out2["korrektur"].(map[string]any)["id"] != k["id"] {
			t.Errorf("again while it waits: %d %v", again, out2)
		}
		if _, out := call("GET", "/napi/teilen/"+id, "a1", ""); out["eingang"].(map[string]any)["stand"] != "wartet" {
			t.Errorf("stand: %v", out)
		}
		if _, err := antworten.VomHandy(k["id"].(string), "anna", []int{0, 1, 2}, nil); err != nil {
			t.Fatal(err)
		}
		if _, out := call("GET", "/napi/teilen/"+id, "a1", ""); out["eingang"].(map[string]any)["stand"] != "fertig" {
			t.Errorf("stand after the phone: %v", out)
		}
		if code, out := call("POST", "/napi/teilen/"+id+"/uebernehmen", "a1", `{"ziel":""}`); code != 409 || out["error"] != "Das ist schon erledigt." {
			t.Errorf("after the phone: %d %v", code, out)
		}
	})
	t.Run("into the own card, after the end", func(t *testing.T) {
		id := gesendet(t, kontaktantwort.Felder{Vorname: "Erika", Nachname: "Beispiel", Telefone: []kontaktantwort.Telefon{{Nummer: "0151 2345 6789", Art: "mobil"}}, Mails: []kontaktantwort.Mail{{Adresse: "erika@example.org"}}})
		call("DELETE", "/napi/teilen/"+id, "a1", "")
		if code, out := call("POST", "/napi/teilen/"+id+"/uebernehmen", "a1", `{"ziel":"nicht-da"}`); code != 409 || out["error"] != "Diesen Kontakt gibt es in deinen Kontakten nicht mehr. Leg ihn neu an." {
			t.Errorf("a card not there: %d %v", code, out)
		}
		code, out := call("POST", "/napi/teilen/"+id+"/uebernehmen", "a1", `{"ziel":"0r7-ERIKA"}`)
		k, _ := out["korrektur"].(map[string]any)
		if code != 200 || k == nil || k["uid"] != "0r7-ERIKA" || arten(k) != "mail" {
			t.Fatalf("%d %v", code, out)
		}
	})
	t.Run("nothing new", func(t *testing.T) {
		id := gesendet(t, kontaktantwort.Felder{Vorname: "Erika", Nachname: "Beispiel", Telefone: []kontaktantwort.Telefon{{Nummer: "0151 2345 6789", Art: "mobil"}}})
		code, out := call("POST", "/napi/teilen/"+id+"/uebernehmen", "a1", `{"ziel":"0r7-ERIKA"}`)
		if code != 200 || out["korrektur"] != nil {
			t.Fatalf("%d %v", code, out)
		}
		if _, out := call("GET", "/napi/teilen/"+id, "a1", ""); out["eingang"].(map[string]any)["stand"] != "fertig" {
			t.Errorf("stand: %v", out)
		}
	})
	t.Run("a name into the own card while names wait", func(t *testing.T) { // Schutz 2026-11-30
		namenPause(t)
		id := gesendet(t, kontaktantwort.Felder{Vorname: "Erika-Maria", Nachname: "Beispiel", Mails: []kontaktantwort.Mail{{Adresse: "erika@example.org"}}})
		code, out := call("POST", "/napi/teilen/"+id+"/uebernehmen", "a1", `{"ziel":"0r7-ERIKA"}`)
		k, _ := out["korrektur"].(map[string]any)
		if code != 200 || k == nil || arten(k) != "mail" || out["namen"] != "Namen ändert Homes gerade nicht auf deinem Telefon. Bitte im Telefon selbst ändern: Erika-Maria / Beispiel" {
			t.Fatalf("%d %v", code, out)
		}
		id = gesendet(t, kontaktantwort.Felder{Vorname: "Maria", Nachname: "Muster"}) // a new contact: its name, nothing said
		if code, out := call("POST", "/napi/teilen/"+id+"/uebernehmen", "a1", `{"ziel":""}`); code != 200 || arten(out["korrektur"]) != "name" || out["namen"] != nil {
			t.Fatalf("new: %d %v", code, out)
		}
	})
	t.Run("another person, unreadable", func(t *testing.T) {
		id := gesendet(t, kontaktantwort.Felder{Vorname: "Ben"})
		if code, _ := call("POST", "/napi/teilen/"+id+"/uebernehmen", "m1", `{"ziel":""}`); code != 404 {
			t.Errorf("michael: %d", code)
		}
		if code, _ := call("POST", "/napi/teilen/"+id+"/uebernehmen", "a1", `{"ziel":`); code != 400 {
			t.Errorf("unreadable: %d", code)
		}
		if len(antworten.ZuPruefen("anna")) == 0 {
			t.Errorf("decided by a refused request")
		}
	})
}

// At most five open: the sixth is said in words.
func TestTeilenFiveOpen(t *testing.T) {
	_, _, call := teilenHandler(t)
	for range teilen.OffenJePerson {
		call("POST", "/napi/teilen", "a1", "")
	}
	if code, out := call("POST", "/napi/teilen", "a1", ""); code != 429 || out["error"] != "Du teilst gerade schon fünfmal. Beende eins davon, dann geht es wieder." {
		t.Errorf("a sixth: %d %v", code, out)
	}
}

// The Wi-Fi password never reaches the log, not even from a request Homes could not read.
func TestTeilenPasswordNotLogged(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	_, _, call := teilenHandler(t)
	_, out := call("POST", "/napi/teilen", "m1", "")
	id := out["id"].(string)
	call("PUT", "/napi/teilen/"+id, "m1", `{"wlan":{"ssid":"Gast-Netz","kennwort":"Sup3rGeheim"},"karte":{"mobil":"0170 999"}}`)
	call("PUT", "/napi/teilen/"+id, "m1", `{"wlan":{"ssid":"Gast-Netz","kennwort":"Sup3rGeheim"`)
	call("PUT", "/napi/teilen/"+id, "m1", `{"wlan":{"ssid":"Gast-Netz","kennwort":"`+strings.Repeat("Sup3rGeheim", 20)+`"}}`)
	call("DELETE", "/napi/teilen/"+id, "m1", "")
	for _, secret := range []string{"Sup3rGeheim", "Gast-Netz", "0170 999"} {
		if strings.Contains(logs.String(), secret) {
			t.Errorf("%q in the log:\n%s", secret, logs.String())
		}
	}
	if !strings.Contains(logs.String(), "released karte=true wlan=true") {
		t.Errorf("the log says nothing (the check could not fail):\n%s", logs.String())
	}
}
