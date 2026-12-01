package napi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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
)

// fragenHandler is a house with Anna (lacks address and birthday), two Beispiels on one landline
// and a complete Ben; michael and petra admins, anna not (as einrichten.Admins last saw them).
// michael's own Handy-Kontakte hold Michael Ende (an e-mail only, the owner's field test), his own
// Anna on her number, and Tom and Tim on one landline; petra and anna have no own book.
func fragenHandler(t *testing.T, basis string) (http.Handler, *davfake.Server, *kontaktantwort.Store) {
	t.Helper()
	fake := davfake.New("homes", "pw")
	t.Cleanup(fake.Close)
	fake.AddAddressBook("/homes/haushalt-kontakte/", "Haushalt")
	fake.Put("/homes/haushalt-kontakte/a.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:a\r\nFN:Anna Beispiel\r\nN:Beispiel;Anna;;;\r\nTEL;TYPE=CELL:+49 151 23456789\r\nEMAIL:anna@example.org\r\nEND:VCARD\r\n")
	fake.Put("/homes/haushalt-kontakte/c.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:c\r\nFN:Clara Beispiel\r\nTEL;TYPE=HOME:0711 445566\r\nEND:VCARD\r\n")
	fake.Put("/homes/haushalt-kontakte/d.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:d\r\nFN:Dora Beispiel\r\nTEL;TYPE=HOME:0711 445566\r\nEND:VCARD\r\n")
	fake.Put("/homes/haushalt-kontakte/b.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:b\r\nFN:Ben Muster\r\nN:Muster;Ben;;;\r\nTEL:0160 9876543\r\nEMAIL:ben@example.org\r\n"+
		"ADR:;;Hauptstraße 5;Stadt;;12345;\r\nBDAY:1990-04-01\r\nEND:VCARD\r\n")
	fake.AddPrincipal("michael") // another account's home: never listed as the household's
	fake.AddAddressBook("/michael/handy-kontakte/", "Handy-Kontakte")
	fake.Put("/michael/handy-kontakte/e.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:lk-ENDE\r\nFN:Michael Ende\r\nN:Ende;Michael;;;\r\nEMAIL:ende@example.org\r\nEND:VCARD\r\n")
	fake.Put("/michael/handy-kontakte/a.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:lk-ANNA\r\nFN:Anni\r\nTEL;TYPE=CELL:+4915123456789\r\nEND:VCARD\r\n")
	fake.Put("/michael/handy-kontakte/t.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:lk-TOM\r\nFN:Tom Ohne\r\nTEL;TYPE=HOME:0221 112233\r\nEND:VCARD\r\n")
	fake.Put("/michael/handy-kontakte/u.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:lk-TIM\r\nFN:Tim Ohne\r\nTEL;TYPE=HOME:0221 112233\r\nEND:VCARD\r\n")
	q := &einrichten.Quellen{Admins: einrichten.OpenAdmins(t.TempDir())}
	q.SahAdmin("michael", true)
	q.SahAdmin("petra", true)
	q.SahAdmin("anna", false)
	store := &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	people := map[string]string{"m1": "michael", "p1": "petra", "a1": "anna", "x1": "../x"}
	h := Handler(Config{Validate: StaticValidator([]string{"m1", "p1", "a1", "x1"}), Whoami: func(b string) (string, bool) { p, ok := people[b]; return p, ok },
		Haushalt:  haushalt.Config{Contacts: &caldav.Client{URL: fake.URL, User: "homes", Password: "pw"}, PhoneCountry: "49"},
		Antworten: store, KontaktURL: basis, Einrichtung: q})
	return h, fake, store
}

// fragenAntwort is what the app reads.
type fragenAntwort struct {
	OK         bool                `json:"ok"`
	Error      string              `json:"error"`
	Wo         string              `json:"wo"`
	Kontakt    string              `json:"kontakt"`
	Vorname    string              `json:"vorname"`
	Link       string              `json:"link"`
	Text       string              `json:"text"`
	Fehlt      []string            `json:"fehlt"`
	Telefon    *string             `json:"telefon"`
	Mail       *string             `json:"mail"`
	GueltigBis string              `json:"gueltig_bis"`
	Kandidaten []map[string]string `json:"kandidaten"`
}

func frage(t *testing.T, h http.Handler, bearer, body string) (int, fragenAntwort, string) {
	t.Helper()
	req := httptest.NewRequest("POST", "/napi/kontakte/fragen", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+bearer)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out fragenAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("not JSON (%d): %s", rec.Code, rec.Body.String())
	}
	return rec.Code, out, rec.Body.String()
}

var fragenLink = regexp.MustCompile(`^https://kontakt\.example\.org/[A-Za-z0-9_-]{43}$`)

// fragenFrage is the link's question in the store.
func fragenFrage(t *testing.T, store *kontaktantwort.Store, link string) kontaktantwort.Frage {
	t.Helper()
	f, err := store.Zum(strings.TrimPrefix(link, "https://kontakt.example.org/"))
	if err != nil {
		t.Fatalf("the link %q: %v", link, err)
	}
	return f
}

// Owner field test 2026-11-29: Michael Ende, an e-mail only, in the owner's own phone contacts — found
// there, the link for that own card (Privat, its lookup key), not „steht nicht im Haushalts-Adressbuch“.
// Per viewer: michael's own card first even where the household has one; petra (admin, no own book)
// the household's; anna (no admin, no own book) never a household card — what her phone knows, asked new.
func TestKontakteFragenEigeneZuerst(t *testing.T) {
	h, fake, store := fragenHandler(t, "https://kontakt.example.org/")
	vorher := len(fake.Objects())
	code, out, raw := frage(t, h, "m1", `{"name":"Michael Ende","mail":["Ende@Example.org"]}`)
	if code != 200 || !out.OK || out.Wo != "eigen" || out.Kontakt != "Michael Ende" || out.Vorname != "Michael" || !fragenLink.MatchString(out.Link) ||
		*out.Telefon != "" || *out.Mail != "ende@example.org" || strings.Join(out.Fehlt, ",") != "Mobilnummer,Adresse,Geburtstag" || strings.Contains(raw, "Haushalt") {
		t.Fatalf("own: %d %s", code, raw)
	}
	if !strings.HasPrefix(out.Text, "Hallo Michael, ") || !strings.HasSuffix(out.Text, out.Link) || !strings.Contains(out.Text, "14 Tage") {
		t.Errorf("the message: %q", out.Text)
	}
	if f := fragenFrage(t, store, out.Link); f.Buch != kontaktantwort.Privat || f.UID != "lk-ENDE" || f.Wer != "michael" || f.Neu || f.Vorher.Mails[0].Adresse != "ende@example.org" {
		t.Errorf("the link's question: %+v", f)
	}
	body := `{"name":"Anna","telefon":["0151 2345 6789"]}`
	if code, out, raw := frage(t, h, "m1", body); code != 200 || out.Wo != "eigen" || out.Kontakt != "Anni" || fragenFrage(t, store, out.Link).UID != "lk-ANNA" {
		t.Errorf("michael, own before the household's: %d %s", code, raw)
	}
	if code, out, raw := frage(t, h, "p1", body); code != 200 || out.Wo != "haushalt" || out.Kontakt != "Anna Beispiel" || fragenFrage(t, store, out.Link).Buch != kontaktantwort.Haushalt {
		t.Errorf("petra, the household's: %d %s", code, raw)
	}
	code, out, raw = frage(t, h, "a1", body)
	if code != 200 || out.Wo != "neu" || out.Kontakt != "Anna" || strings.Contains(raw, "Beispiel") || *out.Telefon != "+4915123456789" {
		t.Fatalf("anna, no household card: %d %s", code, raw)
	}
	if f := fragenFrage(t, store, out.Link); !f.Neu || f.Buch != kontaktantwort.Privat || f.Wer != "anna" || f.UID != "" || f.Vorher.Vorname != "Anna" || f.Vorher.Telefone[0].Nummer != "+49 151 23456789" {
		t.Errorf("anna's link: %+v", f)
	}
	if n := len(fake.Objects()); n != vorher {
		t.Errorf("an address book written: %d → %d", vorher, n)
	}
}

// The household's book for an admin as before: by a number, an e-mail, the exact name; what it lacks.
func TestKontakteFragenFoundByNumber(t *testing.T) {
	h, _, store := fragenHandler(t, "https://kontakt.example.org/")
	code, out, raw := frage(t, h, "p1", `{"name":"Anni","telefon":["0151 2345 6789"],"mail":["falsch@example.org"]}`)
	if code != 200 || !out.OK || out.Wo != "haushalt" || out.Kontakt != "Anna Beispiel" || out.Vorname != "Anna" || !fragenLink.MatchString(out.Link) ||
		*out.Telefon != "+4915123456789" || *out.Mail != "anna@example.org" || strings.Join(out.Fehlt, ",") != "Adresse,Geburtstag" {
		t.Fatalf("%d %s", code, raw)
	}
	if !strings.HasPrefix(out.Text, "Hallo Anna, ") || !strings.HasSuffix(out.Text, out.Link) || !strings.Contains(out.Text, "nur einmal") {
		t.Errorf("the message: %q", out.Text)
	}
	if f := fragenFrage(t, store, out.Link); f.Buch != kontaktantwort.Haushalt || f.UID != "a" || f.Wer != "petra" || f.Vorher.Vorname != "Anna" {
		t.Errorf("the link's question: %+v", f)
	}
	// a complete card lacks nothing; by its e-mail when no number fits
	code, out, raw = frage(t, h, "m1", `{"name":"B. Muster","telefon":["0170 0000000"],"mail":["BEN@example.org"]}`)
	if code != 200 || out.Kontakt != "Ben Muster" || len(out.Fehlt) != 0 || !strings.Contains(raw, `"fehlt":[]`) || *out.Telefon != "+491609876543" {
		t.Errorf("by e-mail: %d %s", code, raw)
	}
	// by the exact name last; no mobile, no e-mail: ""
	code, out, raw = frage(t, h, "m1", `{"name":"Clara Beispiel"}`)
	if code != 200 || out.Kontakt != "Clara Beispiel" || *out.Telefon != "" || *out.Mail != "" || strings.Join(out.Fehlt, ",") != "Mobilnummer,E-Mail,Adresse,Geburtstag" {
		t.Errorf("by name: %d %s", code, raw)
	}
}

// Two cards on one number, no other hint: 409 with both, in the words of their book; the app's
// choice by uid; a uid gone 404.
func TestKontakteFragenAmbiguous(t *testing.T) {
	h, _, store := fragenHandler(t, "https://kontakt.example.org")
	code, out, raw := frage(t, h, "m1", `{"name":"Beispiel","telefon":["+49 711 445566"]}`)
	if code != http.StatusConflict || out.OK || out.Error != "Zu Beispiel passen mehrere Kontakte im Haushalts-Adressbuch. Wähle den richtigen." || len(out.Kandidaten) != 2 ||
		out.Kandidaten[0]["kontakt"] != "Clara Beispiel" || out.Kandidaten[0]["uid"] != "c" || out.Kandidaten[1]["uid"] != "d" {
		t.Fatalf("ambiguous: %d %s", code, raw)
	}
	if code, out, raw := frage(t, h, "m1", `{"name":"Dora","telefon":["+49 711 445566"]}`); code != http.StatusConflict || len(out.Kandidaten) != 2 {
		t.Errorf("a name that is neither: %d %s", code, raw) // narrowing keeps both when the name fits none
	}
	if code, out, raw := frage(t, h, "m1", `{"name":"Dora Beispiel","telefon":["+49 711 445566"]}`); code != 200 || out.Kontakt != "Dora Beispiel" {
		t.Errorf("narrowed by name: %d %s", code, raw)
	}
	if code, out, raw := frage(t, h, "m1", `{"name":"Beispiel","telefon":["+49 711 445566"],"uid":"d"}`); code != 200 || out.Kontakt != "Dora Beispiel" || out.Vorname != "Dora Beispiel" || out.Wo != "haushalt" { // a card of FN alone: never split
		t.Errorf("chosen: %d %s", code, raw)
	}
	code, out, raw = frage(t, h, "m1", `{"name":"Ohne","telefon":["0221 112233"]}`)
	if code != http.StatusConflict || out.Error != "Zu Ohne passen mehrere deiner Kontakte. Wähle den richtigen." || len(out.Kandidaten) != 2 || out.Kandidaten[0]["uid"] != "lk-TOM" {
		t.Fatalf("own ambiguous: %d %s", code, raw)
	}
	if code, out, raw := frage(t, h, "m1", `{"name":"Ohne","telefon":["0221 112233"],"uid":"lk-TOM"}`); code != 200 || out.Wo != "eigen" || fragenFrage(t, store, out.Link).UID != "lk-TOM" {
		t.Errorf("own chosen: %d %s", code, raw)
	}
	// a household uid is no one's for anna, who is no admin; a uid gone
	for _, c := range []struct{ bearer, body string }{{"m1", `{"name":"Beispiel","uid":"weg"}`}, {"a1", `{"name":"Beispiel","uid":"d"}`}} {
		if code, out, raw := frage(t, h, c.bearer, c.body); code != 404 || out.Error != "Diesen Kontakt gibt es nicht mehr. Teile ihn noch einmal aus den Kontakten." {
			t.Errorf("%s: a uid gone: %d %s", c.bearer, code, raw)
		}
	}
}

// In no book: no „aufnehmen“ step (owner field test 2026-11-29) — the link at once, its form showing
// what the phone knows (the name, the numbers in the household's form, the e-mails that hold), its
// answer a new person's for the asker's own Handy-Kontakte; nothing is written into a book. An old
// app's "anlegen" changes nothing; without a first name the message is a new person's.
func TestKontakteFragenNirgends(t *testing.T) {
	h, fake, store := fragenHandler(t, "https://kontakt.example.org")
	body := `{"name":"Emil Neu","telefon":["0171 7654321","kein Telefon"],"mail":["emil@example.org","kaputt@"]}`
	for _, b := range []string{body, strings.Replace(body, `{`, `{"anlegen":true,`, 1)} {
		code, out, raw := frage(t, h, "m1", b)
		if code != 200 || !out.OK || out.Wo != "neu" || out.Kontakt != "Emil Neu" || out.Vorname != "Emil" || *out.Telefon != "+491717654321" || *out.Mail != "emil@example.org" ||
			strings.Join(out.Fehlt, ",") != "Adresse,Geburtstag" || !fragenLink.MatchString(out.Link) || strings.Contains(raw, "Haushalt") {
			t.Fatalf("%s: %d %s", b, code, raw)
		}
		if !strings.HasPrefix(out.Text, "Hallo Emil, ") || !strings.Contains(out.Text, "7 Tage") || !strings.HasSuffix(out.Text, ": "+out.Link) {
			t.Errorf("the message: %q", out.Text)
		}
		if bis, err := time.Parse(time.RFC3339, out.GueltigBis); err != nil || time.Until(bis) < 7*24*time.Hour-time.Minute || time.Until(bis) > 7*24*time.Hour+time.Minute {
			t.Errorf("gueltig_bis %q", out.GueltigBis)
		}
		f := fragenFrage(t, store, out.Link)
		v := f.Vorher
		if !f.Neu || !f.Vorgefuellt() || f.Buch != kontaktantwort.Privat || f.Wer != "michael" || f.UID != "" || v.Vorname != "Emil" || v.Nachname != "Neu" ||
			len(v.Telefone) != 1 || v.Telefone[0].Nummer != "+49 171 7654321" || len(v.Mails) != 1 || v.Mails[0].Adresse != "emil@example.org" {
			t.Errorf("the link's question: %+v", f)
		}
	}
	if n := len(fake.Objects()); n != 8 {
		t.Errorf("an address book written: %d", n)
	}
	code, out, raw := frage(t, h, "m1", `{"telefon":["0170 2222222"]}`)
	if code != 200 || out.Wo != "neu" || out.Kontakt != "0170 2222222" || !strings.HasPrefix(out.Text, "Hallo, magst du mir deine Kontaktdaten geben?") || strings.Join(out.Fehlt, ",") != "E-Mail,Adresse,Geburtstag" {
		t.Errorf("no name: %d %s", code, raw)
	}
}

// Who may ask, and what is refused in words: a device without a person 403, nothing sent 400, the
// request unreadable 400, no public page 503; with kontakte off no route. Not being an admin is no
// refusal any more: one's own contacts are one's own.
func TestKontakteFragenRefusals(t *testing.T) {
	h, _, store := fragenHandler(t, "https://kontakt.example.org")
	for _, c := range []struct {
		bearer, body, want string
		code               int
	}{
		{"x1", `{"name":"Anna Beispiel"}`, "", 403},
		{"m1", `{}`, "Der Kontakt kam ohne Namen, Nummer und E-Mail an.", 400},
		{"m1", `{"name":`, "Die Anfrage war nicht lesbar.", 400},
	} {
		code, out, raw := frage(t, h, c.bearer, c.body)
		if code != c.code || out.OK || out.Error == "" || !strings.Contains(out.Error, c.want) || strings.Contains(raw, "kontakt.example.org") {
			t.Errorf("%s %s: %d %s", c.bearer, c.body, code, raw)
		}
	}
	if fs := store.ZuPruefen("michael"); len(fs) != 0 {
		t.Errorf("a link for michael: %v", fs)
	}
	ohne, _, _ := fragenHandler(t, "")
	if code, out, _ := frage(t, ohne, "m1", `{"name":"Anna Beispiel"}`); code != 503 || !strings.Contains(out.Error, "Sag dem Admin Bescheid") {
		t.Errorf("no public page: %d %+v", code, out)
	}
	aus := Handler(Config{Validate: StaticValidator([]string{"m1"}), Whoami: func(string) (string, bool) { return "michael", true }, Antworten: store, KontaktURL: "https://k.example.org"})
	req := httptest.NewRequest("POST", "/napi/kontakte/fragen", strings.NewReader(`{"name":"Anna"}`))
	req.Header.Set("Authorization", "Bearer m1")
	rec := httptest.NewRecorder()
	aus.ServeHTTP(rec, req)
	if rec.Code != 404 || !strings.Contains(rec.Body.String(), "not_found") {
		t.Errorf("kontakte off: %d %s", rec.Code, rec.Body.String())
	}
}

// Radicale not answering: 502 in words, for an admin and for anyone (the own book first), no link.
func TestKontakteFragenRadicaleDown(t *testing.T) {
	q := &einrichten.Quellen{Admins: einrichten.OpenAdmins(t.TempDir())}
	q.SahAdmin("michael", true)
	store := &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), "a.json")}
	h := Handler(Config{Validate: StaticValidator([]string{"m1", "a1"}), Whoami: func(b string) (string, bool) { return map[string]string{"m1": "michael", "a1": "anna"}[b], true }, Einrichtung: q,
		Haushalt: haushalt.Config{Contacts: &caldav.Client{URL: "http://127.0.0.1:1"}}, Antworten: store, KontaktURL: "https://k.example.org"})
	for _, bearer := range []string{"m1", "a1"} {
		if code, out, _ := frage(t, h, bearer, `{"name":"Anna"}`); code != http.StatusBadGateway || out.OK || out.Error != "Die Kontakte lassen sich gerade nicht lesen. Versuch es gleich noch einmal." {
			t.Errorf("%s down: %d %+v", bearer, code, out)
		}
	}
	if fs := store.FuersHandy("michael"); len(fs) != 0 {
		t.Errorf("stored: %v", fs)
	}
}

// owner 2026-11-28 (Kontaktdaten eintragen lassen): a new person's link from the app — any paired
// person gets it with the message and when it ends, its answer for their own Handy-Kontakte; no
// person, or a box without the public page, a sentence.
func TestKontakteEinladen(t *testing.T) {
	h, fake, store := fragenHandler(t, "https://kontakt.example.org/")
	send := func(h http.Handler, bearer string) (int, map[string]any) {
		req := httptest.NewRequest("POST", "/napi/kontakte/einladen", nil)
		req.Header.Set("Authorization", "Bearer "+bearer)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var out map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("not JSON (%d): %s", rec.Code, rec.Body.String())
		}
		return rec.Code, out
	}
	code, out := send(h, "m1")
	link, _ := out["link"].(string)
	text, _ := out["text"].(string)
	bis, err := time.Parse(time.RFC3339, fmt.Sprint(out["gueltig_bis"]))
	if code != 200 || out["ok"] != true || !fragenLink.MatchString(link) || !strings.HasSuffix(text, ": "+link) || !strings.Contains(text, "7 Tage") ||
		err != nil || time.Until(bis) < 7*24*time.Hour-time.Minute || time.Until(bis) > 7*24*time.Hour+time.Minute || len(out) != 4 {
		t.Fatalf("%d %v", code, out)
	}
	if f, err := store.Zum(strings.TrimPrefix(link, "https://kontakt.example.org/")); err != nil || !f.Neu || f.Wer != "michael" || f.UID != "" || f.Buch != kontaktantwort.Privat {
		t.Errorf("the link: %+v %v", f, err)
	}
	if n := len(fake.Objects()); n != 8 {
		t.Errorf("an address book written: %d", n)
	}
	if code, out := send(h, "a1"); code != 200 || out["ok"] != true {
		t.Errorf("anna, no admin: %d %v", code, out)
	}
	for bearer, want := range map[string]int{"x1": 403} {
		if code, out := send(h, bearer); code != want || out["ok"] != false || out["error"] == "" {
			t.Errorf("%s: %d %v", bearer, code, out)
		}
	}
	ohne, _, _ := fragenHandler(t, "")
	if code, out := send(ohne, "m1"); code != 503 || !strings.Contains(fmt.Sprint(out["error"]), "nicht eingerichtet") {
		t.Errorf("no public page: %d %v", code, out)
	}
}
