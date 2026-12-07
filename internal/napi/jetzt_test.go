package napi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/favoriten"
)

// GET /napi/jetzt (owner 2026-12-07: the app's live notification): what is
// broken, what waits for an admin, and today's few facts — per viewer: the
// owner (an admin), petra (an admin who is not the owner) and anna, who
// gets her own things only, never wartet nor a card.
var jetztNow = time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)

func jetztHaus(t *testing.T, tune func(*Config)) (*brettfake.Brett, *davfake.Server, func(bearer string) jetztAntwort) {
	t.Helper()
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	dav.AddCalendar("/homes/haushalt/", "Haushalt", "VEVENT", "VTODO")
	dav.AddCalendar("/homes/abo-muell/", "Müllabfuhr")
	favs := favoriten.Open(t.TempDir())
	for _, f := range [][2]string{{"michael", "sensor.drucker"}, {"michael", "light.kueche"}, {"anna", "light.flur"}} {
		if err := favs.Set(f[0], f[1], true); err != nil {
			t.Fatal(err)
		}
	}
	bf, fake, h := brettHaus(t, func(c *Config) {
		c.Favorites = favs
		c.Haushalt.Calendar = &caldav.Client{URL: dav.URL, User: "homes", Password: "pw", Loc: time.UTC}
		c.Haushalt.Loc = time.UTC
		c.Now = func() time.Time { return jetztNow }
		c.LaibURL = "https://laib.example/"
		c.EnergieKurz = func(context.Context) string { return "Haus 260 W · heute 5,3 kWh erzeugt" }
		if tune != nil {
			tune(c)
		}
	})
	fake.Set("sensor.drucker", "unavailable", map[string]any{"friendly_name": "Drucker"})
	return bf, dav, func(bearer string) jetztAntwort {
		t.Helper()
		code, body := raw(t, h, "GET", "/napi/jetzt", bearer, "")
		if code != 200 {
			t.Fatalf("%s: %d %s", bearer, code, body)
		}
		var a jetztAntwort
		if err := json.Unmarshal([]byte(body), &a); err != nil {
			t.Fatal(err)
		}
		return a
	}
}

func texteVon(zs []jetztZeile) string {
	var out []string
	for _, z := range zs {
		out = append(out, z.Art+"="+z.Text)
	}
	return strings.Join(out, " | ")
}

// Broken: the owner's printer and a red service; what waits: the Inbox and
// the cards that ask; the switch: his lamp, the printer is none.
func TestJetztAdmin(t *testing.T) {
	_, dav, jetzt := jetztHaus(t, nil)
	dav.Put("/homes/abo-muell/1.ics", ev("gelb", "20261208T050000Z", "Gelbe Tonne"))
	dav.Put("/homes/haushalt/2.ics", ev("arzt", "20261207T130000Z", "Zahnarzt"))
	dav.Put("/homes/haushalt/3.ics", ev("frueh", "20261207T060000Z", "Schon vorbei"))
	a := jetzt("devM")
	if got := texteVon(a.Kaputt); got != "geraet=Drucker: nicht erreichbar" {
		t.Errorf("kaputt: %s", got)
	}
	if a.Kaputt[0].Seite != "/raeume/sensor.drucker" {
		t.Errorf("the printer's page: %q", a.Kaputt[0].Seite)
	}
	if a.Wartet == nil || a.Wartet.Entscheidungen != 1 || a.Wartet.Fragen != 3 || a.Wartet.Inbox != "https://laib.example/inbox" {
		t.Errorf("wartet: %+v", a.Wartet)
	}
	if got := texteVon(a.Fakten); got != "muell=Morgen: Gelbe Tonne | kalender=Heute 13:00: Zahnarzt | energie=Haus 260 W · heute 5,3 kWh erzeugt" {
		t.Errorf("fakten: %s", got)
	}
	if a.Schalter == nil || a.Schalter.EntityID != "light.kueche" || a.Schalter.Name != "Küche" || !a.Schalter.An {
		t.Errorf("schalter: %+v", a.Schalter)
	}
	if p := jetzt("devP"); p.Wartet == nil || p.Wartet.Fragen != 3 || len(p.Kaputt) != 0 || p.Schalter != nil {
		t.Errorf("petra, an admin with no favourites: %+v", p)
	}
}

// Anna is no admin: no Inbox, no cards, no running card's line; her own
// lamp, the household's calendar.
func TestJetztFamilie(t *testing.T) {
	bf, dav, jetzt := jetztHaus(t, nil)
	bf.Arbeitet(brettfake.Frage, 1796418500, map[string]any{"text": "liest die Logs", "schritte": 2})
	dav.Put("/homes/haushalt/2.ics", ev("arzt", "20261207T130000Z", "Zahnarzt"))
	vorher := len(bf.Anfragen())
	a := jetzt("dev1")
	if a.Wartet != nil || len(a.Kaputt) != 0 {
		t.Errorf("anna sees what is not hers: %+v", a)
	}
	if got := texteVon(a.Fakten); strings.Contains(got, "auftrag") || !strings.Contains(got, "Zahnarzt") {
		t.Errorf("fakten: %s", got)
	}
	if n := len(bf.Anfragen()); n != vorher {
		t.Errorf("the board was asked for anna: %v", bf.Anfragen()[vorher:])
	}
	if a.Schalter == nil || a.Schalter.EntityID != "light.flur" || a.Schalter.An {
		t.Errorf("her lamp: %+v", a.Schalter)
	}
	m := jetzt("devM")
	if got := texteVon(m.Fakten); !strings.Contains(got, "auftrag=Qwen 4 arbeitet: liest die Logs") {
		t.Errorf("the owner's running card: %s", got)
	}
	if m.Wartet.Fragen != 2 {
		t.Errorf("the running card asks nothing: %+v", m.Wartet)
	}
}

// Calm: nothing broken, nothing waiting, no backend set but HA: the
// lists are empty, never null; an overdue reminder before an appointment.
func TestJetztRuhig(t *testing.T) {
	_, dav, jetzt := jetztHaus(t, func(c *Config) { c.Brett, c.EnergieKurz = nil, nil })
	dav.Put("/homes/haushalt/arzt.ics", "BEGIN:VCALENDAR\r\nBEGIN:VTODO\r\nUID:arzt\r\nSUMMARY:Arzt anrufen\r\nDUE:20261206T080000Z\r\nEND:VTODO\r\nEND:VCALENDAR\r\n")
	dav.Put("/homes/haushalt/2.ics", ev("arzt", "20261207T130000Z", "Zahnarzt"))
	a := jetzt("dev1")
	if got := texteVon(a.Fakten); got != "kalender=Überfällig: Arzt anrufen" {
		t.Errorf("fakten: %s", got)
	}
	_, body := raw(t, Handler(Config{Validate: StaticValidator([]string{"x"})}), "GET", "/napi/jetzt", "x", "")
	if body != `{"gut":false,"kaputt":[],"fakten":[]}`+"\n" {
		t.Errorf("nothing set: %s", body)
	}
	if code, _ := raw(t, Handler(Config{Validate: StaticValidator([]string{"x"})}), "GET", "/napi/jetzt", "fremd", ""); code != 401 {
		t.Errorf("a stranger: %d", code)
	}
}

// ev is one appointment of a minute at start (UTC, iCalendar's basic form).
func ev(uid, start, summary string) string {
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:" + uid + "\r\nDTSTART:" + start + "\r\nDTEND:" + start + "\r\nSUMMARY:" + summary + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
}

// A red service of the box is broken for everyone: its name as Laib's page says it, the Box page only an admin's.
func TestJetztBoxRot(t *testing.T) {
	_, h := houseWith(t, func(c *Config) { c.Whoami = func(string) (string, bool) { return "anna", true } })
	_, body := raw(t, h, "GET", "/napi/jetzt", "dev1", "")
	var a jetztAntwort
	json.Unmarshal([]byte(body), &a)
	if a.Gut || texteVon(a.Kaputt) != "box=media geht gerade nicht" || a.Kaputt[0].Seite != "" {
		t.Errorf("a red service, to anna without the admins' Box page: %s", body)
	}
}
