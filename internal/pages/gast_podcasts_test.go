package pages

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/abs"
	"github.com/mdopp/homes/internal/abs/absfake"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/podcasts"
)

const folge5 = "https://example.org/5.mp3" // the fake's newest

// mitPodcasts lets anna and ben each subscribe to one.
func mitPodcasts(t *testing.T, cfg *StartConfig) (*podcasts.Service, *absfake.Server) {
	t.Helper()
	fake := absfake.New("k")
	t.Cleanup(fake.Close)
	svc := podcasts.Open(&abs.Client{URL: fake.URL, Token: "k"}, t.TempDir())
	svc.Fetch = abruf.Fetcher{AllowPrivate: true}
	feeds := http.NewServeMux()
	srv := httptest.NewServer(feeds)
	t.Cleanup(srv.Close)
	for person, name := range map[string]string{"anna": "Waldfunk", "ben": "Bens Geheimtipp"} {
		weg := "/" + person + ".xml"
		feeds.HandleFunc(weg, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/rss+xml")
			w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel><title>x</title></channel></rss>`))
		})
		fake.AddFeed(srv.URL+weg, name)
		if _, err := svc.Abonnieren(context.Background(), person, srv.URL+weg); err != nil {
			t.Fatal(err)
		}
	}
	cfg.GastMusik.Pods = svc
	return svc, fake
}

// With the tick a guest has the inviter's podcasts, not another person's, no
// position, and no way to change them; without it there are none; over, nothing.
func TestGastPodcasts(t *testing.T) {
	_, cfg, g, _ := gastAppHaus(t, gast.Musik{Podcasts: true})
	mitPodcasts(t, cfg)
	code, o, rec := g.frag("GET", "/napi/hoeren/podcasts", "")
	ps, _ := o["podcasts"].([]any)
	if code != 200 || len(ps) != 1 || ps[0].(map[string]any)["titel"] != "Waldfunk" || strings.Contains(rec.Body.String(), "Geheimtipp") {
		t.Errorf("the inviter's: %d %s", code, rec.Body)
	}
	if st, da := o["stellen"].([]any); !da || len(st) != 0 {
		t.Errorf("positions: %s", rec.Body)
	}
	feed := ps[0].(map[string]any)["feed"].(string)
	for weg, body := range map[string]string{"podcasts": `{"link":"` + feed + `"}`, "podcasts/beenden": `{"feed":"` + feed + `"}`, "stelle": `{"feed":"` + feed + `","folge":"x","sekunden":5}`} {
		if code, _, rec := g.frag("POST", "/napi/hoeren/"+weg, body); code != http.StatusNotFound && code != http.StatusMethodNotAllowed {
			t.Errorf("%s: %d %s", weg, code, rec.Body)
		}
	}
	if code, _, _ := g.frag("GET", "/napi/hoeren/buecher", ""); code != http.StatusNotFound {
		t.Errorf("the audiobooks: %d", code)
	}
	if meine, _ := cfg.GastMusik.Pods.Meine("anna"); len(meine) != 1 {
		t.Errorf("anna's subscriptions: %v", meine)
	}

	fake, ohne, g2, _ := gastAppHaus(t, alleMusik)
	mitPodcasts(t, ohne)
	if code, _, rec := g2.frag("GET", "/napi/hoeren/podcasts", ""); code != http.StatusNotFound || strings.Contains(rec.Body.String(), "Waldfunk") {
		t.Errorf("without the tick: %d %s", code, rec.Body)
	}
	if code, _, _ := g2.frag("POST", "/napi/hoeren/lautsprecher", `{"entity_id":"media_player.kueche_ma","url":"`+folge5+`"}`); code != http.StatusNotFound || gespielt(fake) != 0 {
		t.Errorf("an episode without the tick: %d", code)
	}

	e, _, err := cfg.Gaeste.Gast(g.wert)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.Gaeste.Beenden(e.ID); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := g.frag("GET", "/napi/hoeren/podcasts", ""); code != http.StatusUnauthorized {
		t.Errorf("ended: %d", code)
	}
}

// An episode on a speaker: only one of the inviter's podcasts, from where the
// guest was, and back to the phone with how far it is.
func TestGastSpieltFolge(t *testing.T) {
	fake, cfg, g, nord := gastAppHaus(t, gast.Musik{Podcasts: true})
	mitPodcasts(t, cfg)
	const box, weg = "media_player.kueche_ma", "/napi/hoeren/lautsprecher"
	auf := func(box, url string) string { return `{"entity_id":"` + box + `","url":"` + url + `","sekunden":120}` }
	for _, body := range []string{auf(box, "https://example.org/fremd.mp3"), auf(box, nord), auf(box, "buch:1"), auf(box, ""), auf("media_player.bad_ma", folge5)} {
		if code, _, rec := g.frag("POST", weg, body); code != http.StatusNotFound || gespielt(fake) != 0 {
			t.Errorf("%s: %d %s", body, code, rec.Body)
		}
	}
	if code, o, rec := g.frag("POST", weg, auf(box, folge5)); code != 200 || o["sprung"] == nil || gespielt(fake) != 1 {
		t.Fatalf("%d %s", code, rec.Body)
	}
	spielt := func(inhalt string) {
		fake.Set(box, "playing", map[string]any{"friendly_name": "Küchenbox", "supported_features": 512.0 + 1 + 2 + 4 + 4096, "media_content_id": inhalt, "volume_level": 0.4, "media_position": 130.0, "media_position_updated_at": time.Now().UTC().Format(time.RFC3339)})
	}
	spielt(folge5)
	steuern := func(was string) string {
		return strings.TrimSuffix(auf(box, folge5), "}") + `,"was":"` + was + `","wert":300}`
	}
	if _, o, rec := g.frag("POST", weg+"/steuern", steuern("stand")); o["da"] != true || o["springt"] != true {
		t.Errorf("how it stands: %s", rec.Body)
	}
	if code, _, rec := g.frag("POST", weg+"/steuern", steuern("springen")); code != 200 || fake.Calls()[len(fake.Calls())-1].Service != "media_seek" {
		t.Errorf("a jump: %d %s", code, rec.Body)
	}
	if rec := gastReq(t, g.h, "GET", GastPrefix+g.token, zuhauseIP, nil, map[string]string{"Cookie": gastKekse[g.token]}); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Podcasts") || strings.Contains(rec.Body.String(), "Waldfunk") {
		t.Errorf("the page only points to the app: %d", rec.Code)
	}
	if _, o, rec := g.frag("POST", weg+"/holen", auf(box, folge5)); o["sekunden"] == nil {
		t.Errorf("back to the phone: %s", rec.Body)
	}
	spielt("https://example.org/familie.mp3") // somebody at home took over
	vorher := len(fake.Calls())
	if _, o, rec := g.frag("POST", weg+"/holen", auf(box, folge5)); o["sekunden"] != nil || len(fake.Calls()) != vorher {
		t.Errorf("taken over: %s", rec.Body)
	}
}

// The tick is offered to who has podcasts, is off by itself, and is kept as set.
func TestGastPodcastsImFormular(t *testing.T) {
	_, cfg, _, _ := gastAppHaus(t, alleMusik)
	mitPodcasts(t, cfg)
	hat := func(person string) bool {
		for _, x := range cfg.GastMusik.angebot(context.Background(), "de", person) {
			if x.Feld == "musik" && x.Wert == "podcasts" {
				return true
			}
		}
		return false
	}
	if !hat("anna") || hat("carl") {
		t.Errorf("offered to anna: %v, to carl without any: %v", hat("anna"), hat("carl"))
	}
	for name, c := range map[string]struct {
		person string
		musik  []string
		will   bool
	}{"ticked": {"anna", []string{"podcasts"}, true}, "not": {"anna", []string{"radio"}, false}, "has none": {"carl", []string{"podcasts"}, false}} {
		m, warum := cfg.GastMusik.gewaehlt(context.Background(), c.person, url.Values{"musik": c.musik, "raum": {"Küche"}})
		if warum != "" || m.Podcasts != c.will {
			t.Errorf("%s: %+v %q", name, m, warum)
		}
	}
}
