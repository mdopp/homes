package pages

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/paperless"
	"github.com/mdopp/homes/internal/paperless/paperlessfake"
)

// Kontakte in the app, per viewer: each one's own Handy-Kontakte only, the
// guests and the asking of the house's people only an admin.
func TestKontakteApp(t *testing.T) {
	_, haus, token := gastHaus(t)
	cfg, _ := privatConfig(t)
	cfg.Gaeste = haus.Gaeste
	cfg.Antworten = &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	cfg.KontaktURL = "https://kontakt.box.test"
	cfg.Einrichtung = &einrichten.Quellen{Module: &modul.Liste{}, Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"carla"}, true }}}
	h := KontakteApp(cfg)
	ruf := func(person string) (out koAntwort, roh string) {
		r := httptest.NewRequest("GET", "/napi/kontakte", nil)
		r.Header.Set("Remote-Groups", "admins") // what a phone claims of itself counts nothing
		rec := httptest.NewRecorder()
		h(rec, r, person)
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil {
			t.Fatalf("%s: %d %s", person, rec.Code, rec.Body)
		}
		return out, rec.Body.String()
	}
	titel := func(a koAntwort) (s []string) {
		for _, x := range a.Teile {
			s = append(s, x.Titel)
		}
		return s
	}

	a, roh := ruf("anna")
	if strings.Join(titel(a), " ") != "Haushalt Meine" || len(a.Teile[1].Kontakte) != 2 || a.Teile[0].Fragen || !a.Teile[1].Fragen {
		t.Fatalf("anna: %s", roh)
	}
	mustNotContain(t, roh, "Emil Geheim", `"gaeste"`, `"einladungen"`)
	oma := a.Teile[0].Kontakte[0]
	if oma.UID != "oma" || oma.Name != "Oma Erna" || oma.Seite != "/kontakte/oma" || oma.Zeilen[0].Art != "telefon" || oma.Zeilen[0].Wert != "0170 1234567" || oma.Zeilen[1].Art != "mail" {
		t.Errorf("a contact of the house: %+v", oma)
	}
	if c := a.Teile[1].Kontakte[0]; c.Name != "Carla Berg" || c.Seite != MeineKontaktePath+"/c" {
		t.Errorf("one's own: %+v", c)
	}

	b, roh := ruf("ben")
	if len(b.Teile) != 2 || len(b.Teile[1].Kontakte) != 1 || b.Teile[1].Kontakte[0].Name != "Emil Geheim" {
		t.Errorf("ben: %s", roh)
	}
	mustNotContain(t, roh, "Carla Berg", `"gaeste"`)

	c, roh := ruf("carla") // the admin: no phone's contacts yet, the guests, nobody else's own
	if strings.Join(titel(c), " ") != "Haushalt Meine Gäste" || !c.Teile[0].Fragen || c.Teile[1].Hinweis == "" || !c.Teile[2].Gaeste || c.Teile[2].Kontakte[0].Name != "Oma" {
		t.Errorf("the admin: %s", roh)
	}
	if len(c.Einladungen) == 0 { // the same as on /napi/gaeste: they are answered in „Kontakte“
		t.Errorf("the admin's invitations: %s", roh)
	}
	mustNotContain(t, roh, "Emil Geheim", "Carla Berg", token)
}

// What is known of somebody, in the order one looks for it; a card with
// only a name is still a person.
func TestKontakteAppKarte(t *testing.T) {
	k := koKarte(caldav.Contact{UID: "k", Name: "Klara Klempner", Org: "Rohr & Co", Phones: []string{"030 1", "0170 2"}, PhoneKinds: []string{"", "mobil"},
		Emails: []string{"k@example.org"}, Addresses: []string{"Hauptstr. 1, 12345 Musterstadt"}, Birthday: "--04-01", Nicknames: []string{"Klärchen"}}, kontaktantwort.Haushalt)
	var s []string
	for _, z := range k.Zeilen {
		s = append(s, z.Text+" "+z.Wert)
	}
	if got := strings.Join(s, "; "); k.Text != "Rohr & Co" || got != "Telefon 030 1; Mobil 0170 2; E-Mail k@example.org; Adresse Hauptstr. 1, 12345 Musterstadt; Geburtstag 01.04.; Spitzname Klärchen; Firma Rohr & Co" {
		t.Errorf("%q %s", k.Text, got)
	}
	if k = koKarte(caldav.Contact{Name: "Nur Name"}, kontaktantwort.Privat); k.Name != "Nur Name" || k.Seite != "" || len(k.Zeilen) != 0 {
		t.Errorf("%+v", k)
	}
}

func TestKontakteAppOhneRadicale(t *testing.T) {
	dav, c := addressBook(t)
	dav.Close()
	var f map[string]string
	if code, _ := appRuf(t, KontakteApp(StartConfig{Contacts: c}), "/napi/kontakte", "", "", &f); code != 503 || f["fehler"] != saysNoContacts {
		t.Errorf("%d %v", code, f)
	}
}

// A person's page in the app: groups and answers by the page's own rules, a
// button only where there is something.
func TestKontakteAppMensch(t *testing.T) {
	cfg, dav := pruefenCfg(t)
	cfg.PublicURL = "https://www.box.test"
	cfg.Einrichtung = &einrichten.Quellen{Module: &modul.Liste{}, Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"anna"}, true }}}
	pl := paperlessfake.New("pl")
	t.Cleanup(pl.Close)
	pl.Correspondent(7, "Hilde Muster")
	pl.Add(paperlessfake.Doc{ID: 1, Title: "Brief", Correspondent: 7})
	cfg.Docs = &paperless.Client{URL: pl.URL, Token: "pl", PublicURL: "https://dokumente.box.test"}
	cfg.PaperlessPublicURL = "https://dokumente.box.test"
	dav.Put("/homes/haushalt-kontakte/h2.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:h2\r\nFN:Hilde Muster\r\nNICKNAME:Hildchen\r\nCATEGORIES:Stammtisch\r\nEND:VCARD\r\n")
	dav.Put("/homes/haushalt-kontakte/h3.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:h3\r\nFN:Nur Name\r\nEND:VCARD\r\n")
	h := KontakteApp(cfg)
	ruf := func(person, body string) (out koAntwort, code int, roh string) {
		r := httptest.NewRequest("GET", "/napi/kontakte", nil)
		if body != "" {
			r = httptest.NewRequest("POST", "/napi/kontakte/tun", strings.NewReader(body))
		}
		r.Header.Set("Remote-Groups", "admins")
		rec := httptest.NewRecorder()
		h(rec, r, person)
		json.Unmarshal(rec.Body.Bytes(), &out)
		return out, rec.Code, rec.Body.String()
	}
	wer := func(a koAntwort, uid string) koKontakt {
		for _, p := range a.Teile {
			for _, k := range p.Kontakte {
				if k.UID == uid {
					return k
				}
			}
		}
		t.Fatalf("no %s", uid)
		return koKontakt{}
	}

	a, _, roh := ruf("anna", "")
	hilde := wer(a, "h2")
	if strings.Join(a.Teile[0].Gruppen, ",") != "Stammtisch" || strings.Join(hilde.Gruppen, ",") != "Stammtisch" || hilde.Zeilen[0].Art != "spitzname" ||
		len(hilde.Knoepfe) != 1 || hilde.Knoepfe[0].Link != "https://www.box.test/kontakte/h2/dokumente" || len(wer(a, "h3").Knoepfe) != 0 {
		t.Fatalf("somebody: %s", roh)
	}
	b, _, _ := ruf("ben", "")
	if len(b.Teile[0].Gruppen) != 0 || len(wer(b, "h2").Gruppen) != 1 {
		t.Error("no admin sees the groups, and none to choose")
	}
	if _, code, roh := ruf("ben", `{"tun":"gruppe-dazu","name":"h3","wert":"Stammtisch"}`); code != 409 || !strings.Contains(roh, `"fehler"`) {
		t.Errorf("no admin changes a group: %d %s", code, roh)
	}
	a, code, roh := ruf("anna", `{"tun":"gruppe-dazu","name":"h3","wert":"Stammtisch"}`)
	if code != 200 || a.Satz == "" || strings.Join(wer(a, "h3").Gruppen, ",") != "Stammtisch" {
		t.Errorf("into a group: %d %s", code, roh)
	}
	if a, code, roh = ruf("anna", `{"tun":"gruppe-weg","name":"h3","wert":"Stammtisch"}`); code != 200 || len(wer(a, "h3").Gruppen) != 0 {
		t.Errorf("out of it: %d %s", code, roh)
	}

	// an answer: its asker's alone, each change with a tick, a removal only by hand
	antworten := func(neu kontaktantwort.Felder) string {
		all, _, err := cfg.Contacts.Contacts(t.Context())
		i := slices.IndexFunc(all, func(ct caldav.Contact) bool { return ct.UID == "h2" })
		link, f, lErr := cfg.Antworten.Link("anna", "Anna", kontaktantwort.Haushalt, all[i], cfg.KontaktURL)
		if err != nil || lErr != nil {
			t.Fatal(err, lErr)
		}
		neu.Vorname, neu.Nachname = f.Vorher.Vorname, f.Vorher.Nachname
		if _, err := cfg.Antworten.Beantworten(link[strings.LastIndexByte(link, '/')+1:], kontaktantwort.Antwort{Aenderungen: kontaktantwort.Vergleich(f.Vorher, neu)}); err != nil {
			t.Fatal(err)
		}
		return f.ID
	}
	id := antworten(kontaktantwort.Felder{Firma: "Mühle", Geburtstag: "1950-05-03"})
	a, _, roh = ruf("anna", "")
	o := wer(a, "h2").Antwort
	if o == nil || len(o.Knoepfe) != 2 || o.Knoepfe[0].Wort != "Übernehmen" || o.Knoepfe[0].Name != id || o.Knoepfe[1].Frage == "" || len(o.Zeilen) != 3 {
		t.Fatalf("the answer: %s", roh)
	}
	var firma int
	for _, z := range o.Zeilen {
		if z.Text == "Firma" {
			firma = z.Nr
		}
		if z.An != (z.Wert != "") {
			t.Errorf("a removal is ticked at first: %+v", z)
		}
	}
	if b, _, _ := ruf("ben", ""); wer(b, "h2").Antwort != nil {
		t.Error("another's answer")
	}
	if _, code, _ := ruf("ben", `{"tun":"alle","name":"`+id+`"}`); code != 409 {
		t.Errorf("another decides it: %d", code)
	}
	a, code, roh = ruf("anna", fmt.Sprintf(`{"tun":"auswahl","name":%q,"nimm":[%d]}`, id, firma))
	if hilde = wer(a, "h2"); code != 200 || hilde.Antwort != nil || hilde.Text != "Mühle" || strings.Contains(roh, `"text":"Geburtstag"`) || a.Satz == "" {
		t.Errorf("only what was ticked: %d %s", code, roh)
	}
	id = antworten(kontaktantwort.Felder{Firma: "Bäckerei"})
	if a, code, roh = ruf("anna", `{"tun":"verwerfen","name":"`+id+`"}`); code != 200 || wer(a, "h2").Text != "Mühle" || wer(a, "h2").Antwort != nil {
		t.Errorf("refused: %d %s", code, roh)
	}
	if _, code, _ := ruf("anna", `{"tun":"alle","name":"`+id+`"}`); code != 409 {
		t.Errorf("decided twice: %d", code)
	}
	if _, code, _ := ruf("anna", `{"tun":"weg"}`); code != 400 {
		t.Errorf("an unknown button: %d", code)
	}
}
