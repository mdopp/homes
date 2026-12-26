package pages

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/modul"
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
	mustNotContain(t, roh, "Emil Geheim", `"gaeste"`)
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
