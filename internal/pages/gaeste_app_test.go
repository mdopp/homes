package pages

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/modul"
)

// Der Bildschirm „Einladen“ der App: nur ein Admin, dieselben Regeln wie die
// Seite, der Link nur in der Antwort, die ihn macht.
func TestGaesteApp(t *testing.T) {
	_, cfg, token := gastHaus(t)
	cfg.PublicURL = "https://www.box.test"
	cfg.Einrichtung = &einrichten.Quellen{Module: &modul.Liste{}, Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"anna"}, true }}}
	h := GaesteApp(cfg)
	ruf := func(person, body string) (out gaAntwort, code int, roh string) {
		r := httptest.NewRequest("GET", "/napi/gaeste", nil)
		if body != "" {
			r = httptest.NewRequest("POST", "/napi/gaeste", strings.NewReader(body))
		}
		r.Header.Set("Remote-Groups", "admins") // what a phone claims of itself counts nothing
		rec := httptest.NewRecorder()
		h(rec, r, person)
		json.Unmarshal(rec.Body.Bytes(), &out)
		return out, rec.Code, rec.Body.String()
	}
	morgen := time.Now().AddDate(0, 0, 1).Format(time.DateOnly)
	neu := `{"tun":"neu","name":"Opa","raum":["Flur"],"geraet":["light.bad"],"bis":"` + morgen + `"}`
	for _, body := range []string{"", neu} {
		if _, code, roh := ruf("ben", body); code != 403 || strings.Contains(roh, "Oma") || !strings.Contains(roh, `"fehler"`) {
			t.Errorf("no admin: %d %s", code, roh)
		}
	}
	if alle, _ := cfg.Gaeste.Alle(); len(alle) != 1 {
		t.Fatalf("someone who is no admin made an invitation: %d", len(alle))
	}

	a, code, roh := ruf("anna", "")
	if code != 200 || len(a.Karten) != 1 || a.Karten[0].Titel != "Oma" || len(a.Karten[0].Zeilen) != 2 || a.Karten[0].Zeilen[1].Titel != "Oma" {
		t.Fatalf("%d %s", code, roh)
	}
	mustContain(t, roh, `"Küche"`, "Alles in Küche", "Küchenlicht", "Küchenrollo", `"Rauswerfen"`, `"Beenden"`)
	mustNotContain(t, roh, "Haustür", "Garagentor", "Versteckte Lampe", "Küchenautomatik", token, `"link"`)

	a, code, roh = ruf("anna", neu)
	if code != 200 || !strings.HasPrefix(a.Link, "https://www.box.test"+GastPrefix) || a.Satz != "Die Einladung für Opa ist fertig." || a.Karten[0].Titel != "Opa" {
		t.Fatalf("a new one: %d %s", code, roh)
	}
	e, err := cfg.Gaeste.Zum(strings.TrimPrefix(a.Link, "https://www.box.test"+GastPrefix))
	if err != nil || e.Von != "anna" || !e.Erlaubt("light.flur", "Flur") || !e.Erlaubt("light.bad", "") || e.Bis.Before(time.Now()) {
		t.Errorf("what was made: %+v %v", e, err)
	}
	if b, _, roh := ruf("anna", ""); b.Link != "" || strings.Contains(roh, GastPrefix) {
		t.Error("the link is said a second time")
	}

	// a person who waits, let in; a new link; the end
	if _, _, err := cfg.Gaeste.Anmelden(e.ID, "Mia"); err != nil {
		t.Fatal(err)
	}
	a, _, _ = ruf("anna", "")
	mia := a.Karten[0].Zeilen[1]
	if mia.Titel != "Mia" || len(mia.Knoepfe) != 2 || mia.Knoepfe[0].Wort != "Reinlassen" || !mia.Knoepfe[0].Haupt || mia.Knoepfe[1].Wort != "Ablehnen" {
		t.Fatalf("who waits: %+v", mia)
	}
	drueck := func(k fdKnopf) gaAntwort {
		t.Helper()
		body, _ := json.Marshal(k)
		a, code, roh := ruf("anna", string(body))
		if code != 200 {
			t.Fatalf("%s: %d %s", k.Tun, code, roh)
		}
		return a
	}
	if a = drueck(mia.Knoepfe[0]); a.Satz != "Mia ist drin." || a.Karten[0].Zeilen[1].Knoepfe[0].Wort != "Rauswerfen" || a.Karten[0].Zeilen[1].Knoepfe[0].Frage == "" {
		t.Errorf("after the yes: %+v", a)
	}
	ende, neuer := a.Karten[0].Zeilen[0].Knoepfe[0], a.Karten[0].Zeilen[0].Knoepfe[1]
	if a = drueck(neuer); a.Link == "" || neuer.Frage == "" {
		t.Errorf("a new link: %+v", a)
	}
	a = drueck(ende)
	if k := a.Karten[len(a.Karten)-1]; ende.Frage == "" || k.Titel != "Vorbei" || !k.Zu || k.Zeilen[0].Titel != "Opa" || len(k.Zeilen[0].Knoepfe) != 0 {
		t.Errorf("ended: %+v", a.Karten)
	}

	for body, want := range map[string]int{`{"tun":"neu","name":"x"}`: 409, `{"tun":"neu","raum":["Flur"],"bis":"2001-01-01"}`: 409,
		`{"tun":"beenden","name":"0000"}`: 409, `{"tun":"alles"}`: 400, `nichts`: 400} {
		if _, code, roh := ruf("anna", body); code != want || !strings.Contains(roh, `"fehler"`) {
			t.Errorf("%s → %d %s, want %d", body, code, roh, want)
		}
	}
	if a, _, _ := ruf("anna", `{"tun":"neu","raum":["Flur"],"bis":""}`); !strings.Contains(a.Karten[0].Zeilen[0].Text, "gilt, bis du sie beendest") || a.Karten[0].Titel != "Gast ohne Namen" {
		t.Errorf("without an end: %+v", a.Karten)
	}
}
