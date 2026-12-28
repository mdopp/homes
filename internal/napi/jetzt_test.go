package napi

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/warten"
)

// GET /napi/jetzt (owner 2026-12-10: the app's permanent notification, „es
// ist kein Kalender!“): at most three lines, das Wichtigste, the
// Werkstatt, the house — per viewer: the owner (an admin), petra (an
// admin who is not the owner) and anna, who gets her own favourites and
// the household's lines only, never wartet nor a card.
func jetztHaus(t *testing.T, tune func(*Config)) (*brettfake.Brett, *hafake.HA, func(bearer string) jetztAntwort) {
	t.Helper()
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	dav.AddCalendar("/homes/haushalt/", "Haushalt", "VEVENT")
	dav.AddCalendar("/homes/abo-muell/", "Müllabfuhr")
	heute := time.Now().UTC().Add(time.Hour).Format("20060102T150405Z")
	dav.Put("/homes/abo-muell/1.ics", ev("gelb", heute, "Gelbe Tonne"))
	dav.Put("/homes/haushalt/2.ics", ev("arzt", heute, "Zahnarzt"))
	favs := favoriten.Open(t.TempDir())
	for _, f := range [][2]string{{"michael", "sensor.drucker"}, {"michael", "light.kueche"}, {"anna", "light.flur"}} {
		if err := favs.Set(f[0], f[1], true); err != nil {
			t.Fatal(err)
		}
	}
	bf, fake, h := brettHaus(t, func(c *Config) {
		c.Favorites = favs
		c.Haushalt.Calendar = &caldav.Client{URL: dav.URL, User: "homes", Password: "pw", Loc: time.UTC}
		c.LaibURL = "https://laib.example/"
		if tune != nil {
			tune(c)
		}
		c.Wartet = &warten.Quellen{Laib: c.Laib, Brett: c.Brett, LaibURL: c.LaibURL, HomesURL: "https://homes.example"}
	})
	fake.Set("sensor.drucker", "unavailable", map[string]any{"friendly_name": "Drucker"})
	return bf, fake, func(bearer string) jetztAntwort {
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

// The owner: his printer first, what waits for his yes, the lamp that is
// on; the garage open is a fourth and stays out, each kind's first going
// before any kind's second. No waste pickup, no appointment.
func TestJetztAdmin(t *testing.T) {
	_, _, jetzt := jetztHaus(t, nil)
	a := jetzt("devM")
	want := "geraet=Drucker: nicht erreichbar | wartet=Für dich: 1 Freigabe · 1 Auftrag fragt dich · 1 Auftrag kommt nicht weiter | an=An: Küche"
	if got := texteVon(a.Zeilen); got != want {
		t.Errorf("zeilen:\n got %s\nwant %s", got, want)
	}
	if a.Zeilen[0].Seite != "/raeume/sensor.drucker" || a.Zeilen[1].Seite != "/fuer-dich" || a.Zeilen[2].Seite != "/raeume" {
		t.Errorf("where a tap leads: %+v", a.Zeilen)
	}
	if a.Wartet == nil || a.Wartet.Anzahl != 3 || a.Wartet.Entscheidungen != 1 || a.Wartet.Fragen != 2 || a.Wartet.Liste != "/fuer-dich" || a.Wartet.Inbox != "https://laib.example/inbox" {
		t.Errorf("wartet, the badge's: %+v", a.Wartet)
	}
	p := jetzt("devP")
	if got := texteVon(p.Zeilen); got != "offen=Offen: Garagentor | wartet=Für dich: 1 Freigabe · 1 Auftrag fragt dich · 1 Auftrag kommt nicht weiter | an=An: Küche" {
		t.Errorf("petra, an admin who is not the owner, no favourites: %s", got)
	}
	if p.Zeilen[0].Seite != "/raeume/cover.garage" {
		t.Errorf("the one open thing's page: %q", p.Zeilen[0].Seite)
	}
}

// Anna is no admin: no Inbox, no cards, the board not asked; not the
// owner's printer; the household's garage and lamp.
func TestJetztFamilie(t *testing.T) {
	bf, _, jetzt := jetztHaus(t, nil)
	bf.Arbeitet(brettfake.Frage, 1796418500, map[string]any{"text": "liest die Logs", "schritte": 2})
	vorher := len(bf.Anfragen())
	a := jetzt("dev1")
	if got := texteVon(a.Zeilen); got != "offen=Offen: Garagentor | an=An: Küche" || a.Wartet != nil {
		t.Errorf("anna: %s %+v", got, a.Wartet)
	}
	if n := len(bf.Anfragen()); n != vorher {
		t.Errorf("the board was asked for anna: %v", bf.Anfragen()[vorher:])
	}
}

// The Werkstatt's second line fills a place the house leaves: the owner's
// running card after what waits, when nothing is on; the running card
// waits for nobody; the line leads to the list of what waits, as always.
func TestJetztWerkstatt(t *testing.T) {
	bf, fake, jetzt := jetztHaus(t, func(c *Config) { c.Laib = nil })
	bf.Arbeitet(brettfake.Frage, 1796418500, map[string]any{"text": "liest die Logs", "schritte": 2})
	fake.Set("light.kueche", "off", map[string]any{"friendly_name": "Küche"})
	fake.Set("cover.garage", "closed", map[string]any{"friendly_name": "Garagentor", "device_class": "garage"})
	m := jetzt("devM")
	want := "geraet=Drucker: nicht erreichbar | wartet=Für dich: 1 Auftrag kommt nicht weiter | auftrag=Qwen 4 arbeitet: liest die Logs"
	if got := texteVon(m.Zeilen); got != want {
		t.Errorf("zeilen:\n got %s\nwant %s", got, want)
	}
	if m.Zeilen[1].Seite != "/fuer-dich" || m.Zeilen[2].ID == "" {
		t.Errorf("what waits leads to its list, the card by its id: %+v", m.Zeilen)
	}
}

// Nothing counted because the board did not answer: `satz` says so, and the
// app's row with it; nothing to notify about.
func TestJetztSagtWasNichtGelesenWurde(t *testing.T) {
	bf, _, jetzt := jetztHaus(t, func(c *Config) { c.Laib = nil })
	bf.Status = 502
	m := jetzt("devM")
	if m.Wartet == nil || m.Wartet.Anzahl != 0 || m.Wartet.Satz != "Die Werkstatt hat nicht geantwortet: was dort wartet, fehlt hier." || strings.Contains(texteVon(m.Zeilen), "wartet=") {
		t.Errorf("%+v %s", m.Wartet, texteVon(m.Zeilen))
	}
}

// Calm: nothing broken, open, waiting or on: no line at all, never null.
func TestJetztRuhig(t *testing.T) {
	fake, h := houseWith(t, func(c *Config) { c.Laib = nil })
	for _, id := range []string{"light.kueche", "cover.garage"} {
		fake.Set(id, "off", nil)
	}
	if _, body := raw(t, h, "GET", "/napi/jetzt", "dev1", ""); body != `{"gut":false,"zeilen":[]}`+"\n" {
		t.Errorf("calm: %s", body)
	}
	if code, _ := raw(t, Handler(Config{Validate: StaticValidator([]string{"x"})}), "GET", "/napi/jetzt", "fremd", ""); code != 401 {
		t.Errorf("a stranger: %d", code)
	}
}

// ev is one appointment of a minute at start (UTC, iCalendar's basic form).
func ev(uid, start, summary string) string {
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:" + uid + "\r\nDTSTART:" + start + "\r\nDTEND:" + start + "\r\nSUMMARY:" + summary + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
}

// A red service of the box is everyone's: its name as Laib's page says it,
// the Box page only an admin's; the first of each kind, then the rest.
func TestJetztBoxRot(t *testing.T) {
	_, h := houseWith(t, func(c *Config) { c.Whoami = func(string) (string, bool) { return "anna", true } })
	_, body := raw(t, h, "GET", "/napi/jetzt", "dev1", "")
	var a jetztAntwort
	json.Unmarshal([]byte(body), &a)
	if a.Gut || texteVon(a.Zeilen) != "offen=Offen: Garagentor | box=media geht gerade nicht | an=An: Küche" || a.Zeilen[1].Seite != "" {
		t.Errorf("a red service, to anna without the admins' Box page: %s", body)
	}
}

// Many lamps: three names by the alphabet and how many more.
func TestJetztNamenListe(t *testing.T) {
	if got := namenListe([]string{"flur", "Bad", "Küche", "Arbeit", "Diele"}); got != "Arbeit, Bad, Diele und 2 weitere" {
		t.Errorf("%s", got)
	}
}

// GET /napi/wartet (owner 2026-12-11): the badge's number with exactly its
// items, each with the address that opens it — the same for the owner and
// petra (an admin who is not the owner), nothing for anna, whose board is
// not asked; /napi/jetzt's wartet says the same number.
func TestNapiWartetPerViewer(t *testing.T) {
	_, _, jetzt := jetztHaus(t, nil)
	bf, _, h := brettHaus(t, func(c *Config) {
		c.LaibURL = "https://laib.example/"
		c.Wartet = &warten.Quellen{Laib: c.Laib, Brett: c.Brett, LaibURL: c.LaibURL, HomesURL: "https://homes.example"}
	})
	for _, dev := range []string{"devM", "devP"} {
		code, body := raw(t, h, "GET", "/napi/wartet", dev, "")
		var st warten.Stand
		if code != 200 || json.Unmarshal([]byte(body), &st) != nil {
			t.Fatalf("%s: %d %s", dev, code, body)
		}
		if st.Anzahl != 3 || len(st.Eintraege) != 3 || st.Eintraege[0].Link != "https://laib.example/inbox#7" ||
			st.Eintraege[1].Link != "https://homes.example/auftraege/"+brettfake.Frage || st.Eintraege[2].Art != warten.Fehler {
			t.Errorf("%s: %s", dev, body)
		}
		if a := jetzt(dev); a.Wartet == nil || a.Wartet.Anzahl != st.Anzahl {
			t.Errorf("%s: jetzt %+v, wartet %d", dev, a.Wartet, st.Anzahl)
		}
	}
	vorher := len(bf.Anfragen())
	if _, body := raw(t, h, "GET", "/napi/wartet", "dev1", ""); body != `{"anzahl":0,"teile":[],"eintraege":[]}`+"\n" {
		t.Errorf("anna: %s", body)
	}
	if len(bf.Anfragen()) != vorher {
		t.Error("the board was asked for anna")
	}
}

func TestNamenListe(t *testing.T) {
	if got := namenListe([]string{"Wohnzimmer ", "Küche", "Wohnzimmer"}); got != "Küche, Wohnzimmer" {
		t.Errorf("a name twice: %q", got)
	}
	if got := namenListe([]string{"d", "c", "b", "a", "a"}); got != "a, b, c und 1 weitere" {
		t.Errorf("%q", got)
	}
}
