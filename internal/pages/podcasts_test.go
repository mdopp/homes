package pages

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/podcasts/feedfake"
)

// haus#123: Podcasts under Mehr — subscribe by a link, one's own podcasts
// with Abo beenden (asked first), their newest episodes; the sentence of
// what happened on the page itself; what cannot be found said plainly, the
// link kept; only for the person signed in, only from Homes' own page.
func TestPodcastsPage(t *testing.T) {
	feeds := feedfake.New()
	defer feeds.Close()
	feeds.Add("/lage", "Lage der Nation")
	svc := podcasts.Open(t.TempDir())
	svc.Fetch = abruf.Fetcher{AllowPrivate: true}
	cfg := StartConfig{Podcasts: svc, Module: modulListe(t, "podcasts")}
	h := Podcasts(cfg)

	_, body, _ := familyPage(t, Podcasts, cfg, "GET", PodcastsPath, "family")
	mustContain(t, body, "<h1>Podcasts</h1>", saysPodcastsHow, `<input type=hidden name=tun value=abonnieren>`)
	mustNotContain(t, body, "Meine Podcasts", "Neueste Folgen")
	mustContain(t, body, `<nav class=zurueck`) // the way back to Start, where its tile is

	rec := post(t, h, PodcastsPath, url.Values{"tun": {"abonnieren"}, "link": {feeds.URL + "/lage"}}, "anna", nil)
	if rec.Code != 200 {
		t.Fatalf("%d", rec.Code)
	}
	mustContain(t, rec.Body.String(), "<div class=gut role=status><span class=punkt></span><p>Abonniert: „Lage der Nation“.", "<h2 id=k-meine>Meine Podcasts</h2>",
		`data-frage="„Lage der Nation“ nicht mehr abonnieren?"`, "Folge 5 <span class=k>Lage der Nation · ")
	feeds.Folge("/lage", "LdN 401", "", time.Now())
	svc.Neue(t.Context()) // the next look
	_, body, _ = familyPageAs(t, Podcasts, cfg, "GET", PodcastsPath, "anna", "family")
	mustContain(t, body, "LdN 401 <span class=k>Lage der Nation · ", `<button class=leise data-laeuft="Beendet …">Abo beenden</button>`)
	// the Mehr audit (owner 2026-11-04): with a subscription, the newest episodes first, then one's podcasts, then subscribing
	before(t, body, "Neueste Folgen", "Meine Podcasts")
	before(t, body, "Meine Podcasts", "Podcast abonnieren")
	_, body, _ = familyPageAs(t, Podcasts, cfg, "GET", PodcastsPath, "ben", "family")
	mustContain(t, body, "Podcast abonnieren")
	mustNotContain(t, body, "LdN 401")

	rec = post(t, h, PodcastsPath, url.Values{"tun": {"abonnieren"}, "link": {"kein link"}}, "anna", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("no link: %d", rec.Code)
	}
	mustContain(t, rec.Body.String(), abruf.ErrNoAddress.Error(), `value="kein link"`)
	if rec := post(t, h, PodcastsPath, url.Values{"tun": {"abonnieren"}, "link": {feeds.URL + "/lage"}}, "anna", map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Errorf("cross-site → %d", rec.Code)
	}
	mine, _ := svc.Meine("anna")
	rec = post(t, h, PodcastsPath, url.Values{"tun": {"beenden"}, "feed": {mine[0].Feed}}, "anna", nil)
	mustContain(t, rec.Body.String(), "Abo beendet: „Lage der Nation“.")
	if code, body, _ := familyPage(t, Podcasts, StartConfig{}, "GET", PodcastsPath, "family"); code != http.StatusOK || !strings.Contains(body, "Gibt es hier noch nicht") {
		t.Errorf("without ABS → %d, want the trace", code)
	}
}
