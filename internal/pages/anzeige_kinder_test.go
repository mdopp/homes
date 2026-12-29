package pages

import (
	"context"
	"encoding/json"
	"image/png"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/podcasts/feedfake"
)

// Der Spieler im Kinderzimmer: ein Elternteil wählt aus den eigenen Podcasts,
// das Kind tippt auf ein Bild, es spielt auf dem einen Lautsprecher und nie
// lauter als erlaubt.
func TestAnzeigeKinder(t *testing.T) {
	const box = "media_player.kind"
	fake, cfg, _ := gastHaus(t)
	fake.Set(box, "idle", map[string]any{"friendly_name": "Kinderzimmer", "volume_level": 0.9, "supported_features": 512.0 + 1 + 4 + 16384})
	feeds := feedfake.New()
	t.Cleanup(feeds.Close)
	pods := podcasts.Open(t.TempDir())
	pods.Fetch = abruf.Fetcher{AllowPrivate: true}
	var feed string
	for person, name := range map[string]string{"anna": "Waldfunk", "ben": "Bens Geheimtipp"} {
		f := feeds.Add("/"+person+".xml", name)
		if _, err := pods.Abonnieren(context.Background(), person, f); err != nil {
			t.Fatal(err)
		}
		if person == "anna" {
			feed = f
		}
	}
	var err error
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	boxen, hoeren := &player.Lautsprecher{HA: cfg.HA, Fetch: abruf.Fetcher{AllowPrivate: true}, Schritt: time.Millisecond}, player.Open(nil, t.TempDir())
	cfg.Kinder = &KinderSpieler{Pods: pods, Boxen: boxen, Mit: &player.Mitschrift{Boxen: boxen, Stellen: hoeren, Takt: 5 * time.Millisecond}}
	cfg.Einrichtung = &einrichten.Quellen{Module: &modul.Liste{}, Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"anna"}, true }}}
	code, _, _ := cfg.Anzeigen.Anbieten("anna")
	a, key, err := cfg.Anzeigen.Einloesen(code)
	if err != nil {
		t.Fatal(err)
	}
	admin := func(body string) (out azListe, code int) {
		rec := httptest.NewRecorder()
		AnzeigenApp(cfg)(rec, httptest.NewRequest("POST", "/napi/anzeigen", strings.NewReader(body)), "anna")
		json.Unmarshal(rec.Body.Bytes(), &out)
		return out, rec.Code
	}
	tuer := Anzeige(cfg)
	ruf := func(ip, pfad, body, marke string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", pfad, nil)
		if body != "" {
			r = httptest.NewRequest("POST", pfad, strings.NewReader(body))
		}
		r.Header.Set("X-Forwarded-For", ip)
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Set("If-None-Match", marke)
		rec := httptest.NewRecorder()
		tuer(rec, r)
		return rec
	}
	tippen := func(x, y string) {
		t.Helper()
		if rec := ruf(imWLAN, kinderTippPfad, `{"x":`+x+`,"y":`+y+`}`, ""); rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
	}
	bis := func(was string, f func() bool) {
		t.Helper()
		for range 400 {
			if f() {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("never: %s", was)
	}
	stand := func() (string, any, any) {
		s, _ := cfg.HA.State(context.Background(), box)
		return s.State, s.Attributes["media_content_id"], s.Attributes["volume_level"]
	}

	// before a parent chose: a picture that says so, and a touch does nothing
	leer := ruf(imWLAN, kinderBildPfad, "", "")
	if m, err := png.Decode(leer.Body); leer.Code != 200 || err != nil || m.Bounds().Dx() != 600 {
		t.Fatalf("%d %v", leer.Code, err)
	}
	if rec := ruf(imWLAN, kinderBildPfad, "", leer.Header().Get("ETag")); rec.Code != 304 {
		t.Errorf("the same picture again: %d", rec.Code)
	}
	tippen("100", "100")

	l, _ := admin(`{"tun":"auswahl"}`)
	if l.Auswahl == nil || len(l.Auswahl.Dinge) != 1 || l.Auswahl.Dinge[0].Titel != "Waldfunk" {
		t.Fatalf("only what is hers: %+v", l.Auswahl)
	}
	for name, body := range map[string]string{"another's podcast": strings.ReplaceAll(feed, "anna", "ben"), "a lamp": ""} {
		b := box
		if body == "" {
			b, body = "light.kueche", feed
		}
		if _, code := admin(`{"tun":"kinder","id":"` + a.ID + `","kinder":{"box":"` + b + `","laut":40,"dinge":[{"art":"podcast","id":"` + body + `"}]}}`); code != 410 {
			t.Errorf("%s: %d", name, code)
		}
	}
	l, codeN := admin(`{"tun":"kinder","id":"` + a.ID + `","kinder":{"box":"` + box + `","laut":40,"dinge":[{"art":"podcast","id":"` + feed + `","titel":"x"}]}}`)
	if codeN != 200 || l.Anzeigen[0].Kinder == nil || l.Anzeigen[0].Kinder.Dinge[0].Titel != "Waldfunk" {
		t.Fatalf("%d %+v", codeN, l.Anzeigen)
	}
	if rec := ruf(vonFern, kinderTippPfad, `{"x":100,"y":100}`, ""); rec.Code != 403 {
		t.Errorf("from outside: %d", rec.Code)
	}

	tippen("100", "100") // the first cover
	bis("the newest, not louder than allowed", func() bool { s, was, laut := stand(); return s == "playing" && was == folge5 && laut == 0.4 })
	bis("it knows that it plays", func() bool {
		x, _ := cfg.Anzeigen.Wer(key)
		j := cfg.Kinder.jetzt(t.Context(), x, cfg.Kinder.lesen(a.ID))
		return j != nil && j.Laut == 5
	})
	tippen("500", "730")
	if _, _, laut := stand(); laut != 0.4 {
		t.Errorf("louder than allowed: %v", laut)
	}
	tippen("80", "730")
	if _, _, laut := stand(); laut != 0.32 {
		t.Errorf("a step quieter: %v", laut)
	}
	tippen("300", "590")
	if s, _, _ := stand(); s != "paused" {
		t.Errorf("pause: %s", s)
	}
	taste := func(wie, will string) { // the reader's key: pause and on, held the covers
		t.Helper()
		rec := ruf(imWLAN, kinderTippPfad, `{"taste":"`+wie+`"}`, "")
		if s, _, _ := stand(); rec.Code != 200 || s != will || cfg.Kinder.lesen(a.ID).spieler != (wie == tasteKurz) {
			t.Errorf("the key, %s: %d %s", wie, rec.Code, s)
		}
	}
	taste(tasteKurz, "playing")
	taste(tasteKurz, "paused")
	taste(tasteLang, "paused")
	if rec := ruf(imWLAN, kinderTippPfad, `{"taste":"oben"}`, ""); rec.Code != 400 {
		t.Errorf("a key nobody knows: %d", rec.Code)
	}
	cfg.Kinder.setzen(a.ID, func(s *kinderStand) { s.spieler = true })
	tippen("480", "590") // the next, an older one
	bis("the next episode", func() bool { _, was, _ := stand(); return was == "https://example.org/4.mp3" })
	bis("and back", func() bool {
		if _, was, _ := stand(); was == folge5 {
			return true
		}
		if cfg.Kinder.lesen(a.ID).folge == 1 {
			tippen("120", "590")
		}
		return false
	})

	// somebody plays something else there: it is not the child's to stop
	bis("started", func() bool {
		x, _ := cfg.Anzeigen.Wer(key)
		return cfg.Kinder.jetzt(t.Context(), x, cfg.Kinder.lesen(a.ID)) != nil
	})
	cfg.Kinder.setzen(a.ID, func(s *kinderStand) { s.seit = time.Now().Add(-time.Hour) })
	fake.Set(box, "playing", map[string]any{"friendly_name": "Kinderzimmer", "media_content_id": "https://example.org/anderes", "volume_level": 0.3, "supported_features": 512.0 + 1 + 4 + 16384})
	tippen("300", "590")
	if s, _, _ := stand(); s != "playing" {
		t.Error("stopped somebody else's")
	}

	if _, code := admin(`{"tun":"kinder","id":"` + a.ID + `"}`); code != 200 || cfg.Anzeigen.Alle()[0].Kinder != nil {
		t.Errorf("a room's page again: %d", code)
	}
}
