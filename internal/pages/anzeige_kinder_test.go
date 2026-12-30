package pages

import (
	"context"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/buecher/buecherfake"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/kinderbild"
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
	tippen("150", "200")

	l, _ := admin(`{"tun":"auswahl"}`)
	if l.Auswahl == nil || len(l.Auswahl.Dinge) != 1+len(podcasts.FuerKinder()) || l.Auswahl.Dinge[0].Titel != "Waldfunk" || l.Auswahl.Dinge[0].Gruppe != "" || l.Auswahl.Dinge[1].Gruppe != "vorschlag" {
		t.Fatalf("what is hers, then what is free: %+v", l.Auswahl)
	}
	for name, body := range map[string]string{"no podcast": strings.ReplaceAll(feed, "anna", "niemand"), "a lamp": ""} {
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

	tippen("150", "200") // the podcast: its episodes, as a series' volumes
	x, _ := cfg.Anzeigen.Wer(key)
	if ds, _, kopf := cfg.Kinder.offen(t.Context(), x, cfg.Kinder.lesen(a.ID)); len(ds) != 5 || kopf != "Waldfunk" || ds[0].Titel != "Folge 5" {
		t.Errorf("in %q: %+v", kopf, ds)
	}
	if s, _, _ := stand(); s != "idle" {
		t.Error("it plays before anybody chose one")
	}
	tippen("150", "200") // the newest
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
	// its radio: on while something plays, else a moon says that it sleeps, and
	// the finger that wakes it does nothing else
	ruht := func() string {
		return ruf(imWLAN, kinderTippPfad, `{"taste":"ruht"}`, "").Header().Get(ruhtKopf)
	}
	if h := ruf(imWLAN, kinderBildPfad, "", "").Header(); h.Get(schlafKopf) != kinderSchlaf {
		t.Errorf("paused it may rest: %v", h)
	}
	if ruht() == "" || cfg.Kinder.lesen(a.ID).spieler {
		t.Error("no moon on the first page")
	}
	if rec := ruf(imWLAN, kinderTippPfad, `{"x":210,"y":730,"ruhte":true}`, ""); rec.Code != 200 || rec.Header().Get(ruhtKopf) != "" {
		t.Errorf("it does not wake: %d", rec.Code)
	}
	if s, _, _ := stand(); s != "paused" {
		t.Errorf("the finger on the moon started what lay under it: %s", s)
	}
	tippen("210", "730")
	if s, _, _ := stand(); s != "playing" {
		t.Errorf("awake, a finger counts: %s", s)
	}
	if h := ruf(imWLAN, kinderBildPfad, "", "").Header(); h.Get(schlafKopf) != "" || ruht() != "" {
		t.Error("it sleeps while something plays")
	}
	cfg.Kinder.setzen(a.ID, func(s *kinderStand) { s.spieler = true })
	tippen("300", "590")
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

	tippen("540", "172") // no chapters: nothing there
	if s := cfg.Kinder.lesen(a.ID); !s.spieler {
		t.Errorf("left the player: %+v", s)
	}
	tippen("60", "172") // the pile beside the cover: what else there is
	if s := cfg.Kinder.lesen(a.ID); s.spieler || s.reihe != "podcast:"+feed {
		t.Errorf("not the episodes: %+v", s)
	}
	tippen("60", "60") // the house
	if s := cfg.Kinder.lesen(a.ID); s.spieler || s.reihe != "" {
		t.Errorf("not the first page: %+v", s)
	}
	cfg.Kinder.setzen(a.ID, func(s *kinderStand) { s.spieler = true })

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

// Eine Reihe wird als Ganzes ausgesucht: das Kind sieht ein Bild, tippt sich
// hinein und wieder hinaus, und ein neuer Band ist von selbst dabei. Ein
// Podcast aus der Suche geht auch, ohne dass ihn jemand abonniert hat.
func TestKinderReihe(t *testing.T) {
	const box = "media_player.kind"
	fake, cfg, _ := gastHaus(t)
	fake.Set(box, "idle", map[string]any{"friendly_name": "Kinderzimmer", "volume_level": 0.2, "supported_features": 512.0 + 1 + 4 + 16384})
	ordner, jetzt := t.TempDir(), time.Now()
	lege := func(name string) {
		if err := buecherfake.Lege(ordner, name+"/1.mp3", buecherfake.MP3(60, "")); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 6 {
		lege("B/Waldbande/00" + strconv.Itoa(i+1) + " - Band " + strconv.Itoa(i+1))
	}
	lege("B/Allein")
	regal := buecher.Open(ordner, t.TempDir())
	regal.Now = func() time.Time { return jetzt }
	feeds := feedfake.New()
	t.Cleanup(feeds.Close)
	suche := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"results": []map[string]any{{"feedUrl": feeds.Add("/neu.xml", "Sternenfunk"), "collectionName": "Sternenfunk", "artistName": "Radio Nord", "trackCount": 5}}})
	}))
	t.Cleanup(suche.Close)
	pods := podcasts.Open(t.TempDir())
	pods.Fetch = abruf.Fetcher{AllowPrivate: true}
	pods.Quellen = filepath.Join(t.TempDir(), "quellen.json")
	os.WriteFile(pods.Quellen, []byte(`[{"name":"Apple","adresse":"`+suche.URL+`/?{suche}","treffer":"results","feed":"feedUrl","titel":"collectionName","von":"artistName","folgen":"trackCount"},{"name":"fyyd","aus":true},{"name":"Podverse","aus":true}]`), 0o600)
	var err error
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	boxen := &player.Lautsprecher{HA: cfg.HA, Fetch: abruf.Fetcher{AllowPrivate: true}, Schritt: time.Millisecond}
	k := &KinderSpieler{Pods: pods, Regal: regal, Boxen: boxen, Mit: &player.Mitschrift{Boxen: boxen, Stellen: player.Open(nil, t.TempDir()), Takt: 5 * time.Millisecond}}
	code, _, _ := cfg.Anzeigen.Anbieten("anna")
	a, key, err := cfg.Anzeigen.Einloesen(code)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	w := k.auswahl(ctx, "anna", "sternenfunk")
	eins := func(titel string) azWahl {
		t.Helper()
		i := slices.IndexFunc(w.Dinge, func(x azWahl) bool { return x.Titel == titel })
		if i < 0 {
			t.Fatalf("no %s in %+v", titel, w)
		}
		return w.Dinge[i]
	}
	reihe, band, allein, neu := eins("Waldbande"), eins("Band 1"), eins("Allein"), eins("Sternenfunk")
	if reihe.Art != anzeige.Reihe || !strings.HasPrefix(reihe.Unter, "6 Hörbücher") || band.Reihe != reihe.ID || allein.Reihe != "" || neu.Gruppe != "suche" || neu.Unter != "Radio Nord · 5 Folgen" {
		t.Errorf("%+v %+v %+v %+v", reihe, band, allein, neu)
	}
	if err := k.waehlen(ctx, cfg.Anzeigen, "anna", a.ID, &azKinder{Box: box, Laut: 40, Dinge: []anzeige.Ding{reihe.Ding, neu.Ding}}); err != nil {
		t.Fatal(err)
	}
	if abos, _ := pods.Meine("anna"); len(abos) != 0 {
		t.Errorf("subscribed for her: %+v", abos)
	}
	a, _ = cfg.Anzeigen.Wer(key)
	tun := func(was, id string) { k.tun(daheim.Erlaubt(ctx), cfg, a, kinderbild.Feld{Tun: was, ID: id}) }
	sieht := func(will int, drin bool) {
		t.Helper()
		if ds, _, kopf := k.offen(ctx, a, k.lesen(a.ID)); len(ds) != will || (kopf != "") != drin {
			t.Errorf("%d covers, in %q; want %d %v", len(ds), kopf, will, drin)
		}
	}
	sieht(2, false)
	tun(kinderbild.Oeffnen, "reihe:"+reihe.ID)
	sieht(6, true)
	tun(kinderbild.Seite, "1")
	lege("B/Waldbande/007 - Band 7")
	jetzt = jetzt.Add(time.Minute)
	sieht(7, true)
	sechs := k.baende(reihe.ID)[5]
	tun(kinderbild.Oeffnen, kinderID(sechs))
	if s := k.lesen(a.ID); s.ding != sechs || !s.spieler || !k.darf(a, sechs) || k.darf(a, allein.Ding) {
		t.Errorf("a volume plays: %+v", s)
	}
	tun(kinderbild.Regal, "")
	sieht(2, false)
	tun(kinderbild.Oeffnen, "reihe:"+reihe.ID)
	if s := k.lesen(a.ID); s.darin != 1 {
		t.Errorf("it opens where the book is that was heard: page %d", s.darin)
	}
	tun(kinderbild.Oeffnen, kinderID(allein.Ding))
	if s := k.lesen(a.ID); s.ding != sechs {
		t.Error("a book nobody chose")
	}
	k.malen(ctx, cfg, a)
	feeds.Close()
	if w = k.auswahl(ctx, "anna", ""); len(w.Stumm) != 0 {
		t.Errorf("without a search nobody is asked: %v", w.Stumm)
	}
}
