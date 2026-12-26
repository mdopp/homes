package pages

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/texte"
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

// Each invitation with one plain state: who waits on top, who is in with
// their time, who was sent out nowhere, what is over apart.
func TestGaesteAppEinladungen(t *testing.T) {
	_, cfg, _ := gastHaus(t) // „Oma“, one signed in and nothing switched yet
	jetzt := time.Now()
	cfg.PublicURL = "https://www.box.test"
	cfg.Einrichtung = &einrichten.Quellen{Module: &modul.Liste{}, Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"anna"}, true }}}
	h := GaesteApp(cfg)
	ruf := func(body string) (out gaAntwort, roh string) {
		r := httptest.NewRequest("GET", "/napi/gaeste", nil)
		if body != "" {
			r = httptest.NewRequest("POST", "/napi/gaeste", strings.NewReader(body))
		}
		rec := httptest.NewRecorder()
		h(rec, r, "anna")
		json.Unmarshal(rec.Body.Bytes(), &out)
		return out, rec.Body.String()
	}
	a, roh := ruf("")
	oma := a.Einladungen[0]
	if oma.Name != "Oma" || oma.Text != "Ist dabei · bis du es beendest" || oma.Darf != "1 Raum, 3 Geräte, bis du es beendest" ||
		len(oma.Dabei) != 1 || !strings.HasPrefix(oma.Dabei[0].Text, "Seit heute, ") || oma.Dabei[0].Knoepfe[0].Wort != "Rauswerfen" || len(a.Fragen)+len(a.Vorbei) != 0 {
		t.Fatalf("%s", roh)
	}
	mustNotContain(t, roh, "noch nicht benutzt")

	neu := func(name string, tage int) gaOffen {
		t.Helper()
		a, roh := ruf(`{"tun":"neu","name":"` + name + `","raum":["Flur"],"bis":"` + jetzt.AddDate(0, 0, tage).Format(time.DateOnly) + `"}`)
		if len(a.Einladungen) == 0 || a.Einladungen[0].Name != name {
			t.Fatalf("a new one: %s", roh)
		}
		return a.Einladungen[0]
	}
	if e := neu("Tom", 0); e.Text != "Noch nicht angemeldet · nur heute" {
		t.Errorf("nobody yet: %+v", e)
	}
	if e := neu("Tina", 3); !strings.HasSuffix(e.Text, "bis "+texte.Wochentage[jetzt.AddDate(0, 0, 3).Weekday()]) {
		t.Errorf("till a day of this week: %+v", e)
	}
	e := neu("Fest", 9)
	if !strings.HasSuffix(e.Text, "bis "+jetzt.AddDate(0, 0, 9).Format("02.01.")) {
		t.Errorf("till a day further off: %+v", e)
	}

	// two of the same name wait; one is let in and sent out, one gets a new code's peace
	for range 2 {
		if _, _, err := cfg.Gaeste.Anmelden(e.ID, "Clara"); err != nil {
			t.Fatal(err)
		}
	}
	a, roh = ruf("")
	if len(a.Fragen) != 2 || a.Fragen[0].Titel != "Clara" || !strings.HasPrefix(a.Fragen[0].Text, "Möchte herein, seit ") || a.Fragen[0].Knoepfe[0].Wort != "Ja" || a.Fragen[0].Knoepfe[1].Wort != "Nein" {
		t.Fatalf("who waits: %s", roh)
	}
	for _, f := range a.Fragen {
		a, _ = ruf(`{"tun":"herein","name":"` + f.Knoepfe[0].Name + `"}`)
	}
	if a.Einladungen[0].Text[:len("2 sind dabei")] != "2 sind dabei" || len(a.Fragen) != 0 {
		t.Errorf("two are in: %+v", a.Einladungen[0])
	}
	a, _ = ruf(`{"tun":"hinaus","name":"` + a.Einladungen[0].Dabei[0].Knoepfe[0].Name + `"}`)
	if a, _ = ruf(`{"tun":"neuer","name":"` + e.ID + `"}`); a.Link == "" || len(a.Einladungen[0].Dabei) != 1 || !strings.HasPrefix(a.Einladungen[0].Text, "Ist dabei") {
		t.Errorf("a new code, who is in stays, who was sent out is gone: %+v", a.Einladungen[0])
	}
	if a, _ = ruf(`{"tun":"beenden","name":"` + e.ID + `"}`); len(a.Einladungen) != 3 || len(a.Vorbei) != 1 || a.Vorbei[0].Titel != "Fest" || a.Vorbei[0].Text != "Vorbei seit heute" {
		t.Errorf("ended: %+v", a.Vorbei)
	}
}
