package podcasts

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/podcasts/feedfake"
)

func service(t *testing.T) (*Service, *feedfake.Server) {
	t.Helper()
	feeds := feedfake.New()
	t.Cleanup(feeds.Close)
	feeds.Add("/lage", "Lage der Nation")
	feeds.Add("/zeit", "Was jetzt?")
	dir := t.TempDir()
	s := Open(dir)
	s.Fetch, s.Stimme = abruf.Fetcher{AllowPrivate: true}, filepath.Join(dir, Stimme)
	return s, feeds
}

func gesagt(t *testing.T, s *Service) map[string]string {
	t.Helper()
	b, err := os.ReadFile(s.Stimme)
	var l []gesprochen
	if err != nil || json.Unmarshal(b, &l) != nil {
		t.Fatalf("%v %s", err, b)
	}
	m := map[string]string{}
	for _, g := range l {
		m[g.Name] = g.URL
	}
	return m
}

// haus#123: subscribing by a link notes the person; a second person shares
// the podcast; the same person again is told so. Ending: the person goes,
// with the last one the podcast. What the voice can play follows at once.
func TestAbonnierenUndBeenden(t *testing.T) {
	s, feeds := service(t)
	ctx := context.Background()
	got, err := s.Abonnieren(ctx, "anna", feeds.URL+"/lage")
	if err != nil || got.Title != "Lage der Nation" || !strings.Contains(got.Satz, "Bei jeder neuen Folge") {
		t.Fatalf("%+v %v", got, err)
	}
	if m := gesagt(t, s); m["Lage der Nation"] != "https://example.org/5.mp3" {
		t.Errorf("the voice: %v", m)
	}
	if again, _ := s.Abonnieren(ctx, "anna", feeds.URL+"/lage"); !again.Schon {
		t.Fatalf("again %+v", again)
	}
	if _, err := s.Abonnieren(ctx, "ben", feeds.URL+"/lage"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Abonnieren(ctx, "", feeds.URL+"/lage"); err == nil {
		t.Error("nobody subscribed")
	}
	if _, err := s.Abonnieren(ctx, "anna", feeds.URL+"/weg"); !Bekannt(err) && !errors.Is(err, abruf.ErrNoPage) {
		t.Errorf("no feed there: %v", err)
	}
	meine, _ := s.Meine("ben")
	if len(meine) != 1 || !reflect.DeepEqual(meine[0].Personen, []string{"anna", "ben"}) {
		t.Fatalf("%+v", meine)
	}
	if say, err := s.Beenden(ctx, "anna", meine[0].Feed); err != nil || !strings.Contains(say, "Andere hören ihn weiter") || len(gesagt(t, s)) != 1 {
		t.Fatalf("%q %v", say, err)
	}
	if say, err := s.Beenden(ctx, "ben", meine[0].Feed); err != nil || say != "Abo beendet: „Lage der Nation“." || len(gesagt(t, s)) != 0 {
		t.Fatalf("%q %v", say, err)
	}
	if _, err := s.Beenden(ctx, "ben", meine[0].Feed); err == nil {
		t.Error("ended twice")
	}
}

// A new episode is told only to who subscribed to its podcast, once; an old
// one, one announced ahead and more than three at a time are not.
func TestNeueFolgenNurAnAbonnenten(t *testing.T) {
	s, feeds := service(t)
	ctx := context.Background()
	s.Abonnieren(ctx, "anna", feeds.URL+"/lage")
	s.Abonnieren(ctx, "ben", feeds.URL+"/zeit")
	feeds.Folge("/lage", "LdN 400", "", time.Now().Add(-time.Hour))
	if got, err := s.Neue(ctx); err != nil || len(got) != 0 {
		t.Fatalf("from before the subscription: %v %v", got, err)
	}
	bald := time.Now().Add(2 * time.Second) // a feed says the second only
	feeds.Folge("/lage", "LdN 401", "<p>Diesmal geht es um Wärmepumpen und Fernwärme. Und mehr.</p>", bald)
	feeds.Folge("/lage", "Morgen erst", "", time.Now().Add(24*time.Hour))
	feeds.Folge("/zeit", "Morgen", "", bald)
	time.Sleep(time.Until(bald) + 10*time.Millisecond)
	got, err := s.Neue(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []Nachricht{
		{Person: "anna", Text: "Neue Folge von „Lage der Nation“: LdN 401\nDiesmal geht es um Wärmepumpen und Fernwärme."},
		{Person: "ben", Text: "Neue Folge von „Was jetzt?“: Morgen"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%#v", got)
	}
	if m := gesagt(t, s); m["Lage der Nation"] != "https://example.org/neu2.mp3" || m["Was jetzt?"] != "https://example.org/neu4.mp3" {
		t.Errorf("the voice plays the newest that is out: %v", m)
	}
	if got, _ := s.Neue(ctx); len(got) != 0 {
		t.Fatalf("told twice: %v", got)
	}
}

// What Homes kept while Audiobookshelf had the podcasts reads on: the first
// look tells nothing, a silent feed changes nothing, a season at once is
// told as three.
func TestVonVorher(t *testing.T) {
	s, feeds := service(t)
	ctx := context.Background()
	alt := `{"abos":[{"feed":"` + feeds.URL + `/lage","item":"li_1","title":"Lage der Nation","personen":["anna"],"seit":"2026-10-26T10:00:00Z","geladen":true},
		{"feed":"` + feeds.URL + `/fort","item":"li_2","title":"Fort","personen":["anna"]}],"gesehen":["ep1"],"bereit":true}`
	if err := os.WriteFile(s.path, []byte(alt), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Neue(ctx); err != nil || len(got) != 0 {
		t.Fatalf("the first look: %v %v", got, err)
	}
	st, _ := s.load()
	if len(st.Abos) != 2 || st.Abos[0].Bis.IsZero() || !st.Abos[1].Bis.IsZero() {
		t.Fatalf("%+v", st.Abos)
	}
	for i := range 5 {
		feeds.Folge("/lage", "Staffel "+string(rune('A'+i)), "", time.Now().Add(-time.Duration(10-i)*time.Minute))
	}
	got, _ := s.Neue(ctx)
	if len(got) != 3 || !strings.HasSuffix(got[0].Text, "Staffel C") || !strings.HasSuffix(got[2].Text, "Staffel E") {
		t.Errorf("a season: %v", got)
	}
	if eps, err := s.Neueste(ctx, "anna", 2); err == nil || len(eps) != 2 || eps[0].Titel != "Staffel E" {
		t.Errorf("the newest, one feed being silent: %v %v", eps, err)
	}
}

// Feeds as they come: another encoding, a namespace's title beside its own,
// HTML's entities, a character no XML may hold, an item without sound, one
// broken off.
func TestLesen(t *testing.T) {
	kopf := `<?xml version="1.0" encoding="ISO-8859-1"?><rss><channel><image><title>Bild</title></image><title>H` + "\xf6" + `ren &uuml;ber</title>`
	k, err := lesen([]byte(kopf+`<item><itunes:title>kurz</itunes:title><title>Eins`+"\x0b"+`</title><pubDate>Mon, 7 Dec 2026 06:00:00 GMT</pubDate><itunes:summary><![CDATA[<p>worum</p>]]></itunes:summary><enclosure url=" https://a.example/1.mp3 " type="audio/mpeg"/></item>`+
		`<item><title>Nur Text</title></item><item><title>Zwei</title><pubDate>Tue, 08 Dec 2026 06:00:00 +0100</pubDate><enclosure url="https://a.example/2.mp3"/></item><item><title>Halb`), "")
	if err != nil || k.titel != "Hören über" || len(k.folgen) != 2 {
		t.Fatalf("%+v %v", k, err)
	}
	if f := k.folgen[1]; f.Titel != "Eins" || f.Klang != "https://a.example/1.mp3" || plain(f.Text) != "worum" || f.Am.Day() != 7 || f.Podcast != k.titel {
		t.Errorf("%+v", f)
	}
	for _, kein := range []string{"", "<html><head><title>Seite</title></head></html>", `<rss><channel></channel></rss>`} {
		if k, err := lesen([]byte(kein), ""); err != ErrNoFeed {
			t.Errorf("%q: %+v %v", kein, k, err)
		}
	}
}

// An episode's address counts only for who subscribed to its podcast, and a
// feed is not read again for each address that is not in it.
func TestHatFolge(t *testing.T) {
	s, feeds := service(t)
	ctx := context.Background()
	if err := s.save(state{Abos: []Abo{{Feed: feeds.URL + "/lage", Title: "A", Personen: []string{"anna"}}}}); err != nil {
		t.Fatal(err)
	}
	const da = "https://example.org/5.mp3"
	for _, c := range []struct {
		person, adresse string
		will            bool
	}{{"anna", "https://example.org/weg.mp3", false}, {"anna", da, true}, {"ben", da, false}, {"anna", "", false}, {"anna", "https://example.org/auch-weg.mp3", false}} {
		if got, err := s.HatFolge(ctx, c.person, c.adresse); got != c.will || err != nil {
			t.Errorf("%s, %q: %v, %v", c.person, c.adresse, got, err)
		}
	}
	if feeds.Mal != 1 {
		t.Errorf("read %d times", feeds.Mal)
	}
	feeds.Close()
	if got, err := s.HatFolge(ctx, "anna", da); !got || err != nil {
		t.Errorf("known already: %v, %v", got, err)
	}
	s.feeds = nil
	if got, err := s.HatFolge(ctx, "anna", da); got || err == nil {
		t.Errorf("no answer from the feed: %v, %v", got, err)
	}
}

// A speaker is never sent to an address in the house by a feed.
func TestStimmeNurInsInternet(t *testing.T) {
	s, _ := service(t)
	s.Fetch = abruf.Fetcher{}
	s.feeds = map[string]gelesen{"f": {time.Now(), kanal{titel: "A", folgen: []Folge{{Klang: "http://192.168.178.1/a.mp3", Am: time.Now()}}}}}
	if err := s.sagen(context.Background(), []Abo{{Feed: "f", Title: "A"}}); err != nil || len(gesagt(t, s)) != 0 {
		t.Errorf("%v %v", err, gesagt(t, s))
	}
}

// The cover: iTunes' large one before RSS's own, which comes first in some feeds; none is none.
func TestBildImFeed(t *testing.T) {
	const itunes, rss = `<itunes:image href="https://example.org/gross.jpg"/>`, `<image><url>https://example.org/klein.png</url><title>x</title></image>`
	for name, x := range map[string][2]string{"both": {rss + itunes, "gross.jpg"}, "the other way": {itunes + rss, "gross.jpg"}, "only RSS": {rss, "klein.png"}, "none": {"", ""}} {
		k, err := lesen([]byte(`<rss xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel>`+x[0]+`<title>Waldfunk</title></channel></rss>`), "")
		if err != nil || k.titel != "Waldfunk" || !strings.HasSuffix(k.bild, x[1]) || (x[1] == "") != (k.bild == "") {
			t.Errorf("%s: %+v %v", name, k, err)
		}
	}
}
