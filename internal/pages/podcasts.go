package pages

import (
	"context"
	"errors"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/protokoll"
)

// PodcastsPath is the family's podcasts (haus#123): subscribe by a link,
// one's own subscriptions with Abo beenden, their newest episodes.
const PodcastsPath = "/podcasts"

const (
	saysPodcastsHow  = "Ein Link von Apple Podcasts, von der Website des Podcasts oder die Feed-Adresse. Bei jeder neuen Folge bekommst du auf Signal Bescheid."
	saysPodcastsHear = "Anhören in der Homes-App unter Hören."
	saysPodcastsDown = "Der Podcast antwortet gerade nicht."
)

// Podcasts is the page and its two POSTs: tun=abonnieren (link), and
// tun=beenden (feed), each for the person signed in.
func Podcasts(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.Podcasts == nil || r.URL.Path != PodcastsPath {
			modulAus(w, r, cfg, "podcasts", PodcastsPath)
			return
		}
		person := r.Header.Get("Remote-User")
		if r.Method == http.MethodPost {
			r.ParseForm()
			ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
			defer cancel()
			var said string
			var err error
			switch r.PostForm.Get("tun") {
			case "abonnieren":
				res, e := cfg.Podcasts.Abonnieren(ctx, person, r.PostForm.Get("link"))
				said, err = res.Satz, e
			case "beenden":
				said, err = cfg.Podcasts.Beenden(ctx, person, r.PostForm.Get("feed"))
			default:
				http.Error(w, "Das geht hier nicht.", http.StatusBadRequest)
				return
			}
			if err != nil {
				if !knownPodcastError(err) {
					protokoll.Printf("homes: podcasts: %s: %v", person, err)
					err = errors.New(saysPodcastsDown)
				}
				writePodcasts(w, r, cfg, http.StatusBadRequest, "", err.Error(), r.PostForm.Get("link"))
				return
			}
			protokoll.Printf("homes: podcasts: %s %s", person, r.PostForm.Get("tun"))
			writePodcasts(w, r, cfg, http.StatusOK, said, "", "") // said on the page, never through its address
			return
		}
		if !showOnly(w, r, "Podcasts") {
			return
		}
		writePodcasts(w, r, cfg, http.StatusOK, "", "", "")
	}
}

// knownPodcastError is a refusal said in the family's words already.
func knownPodcastError(err error) bool { return podcasts.Bekannt(err) }

// writePodcasts is the page: what was just said, the subscribe form, one's
// podcasts and their newest episodes.
func writePodcasts(w http.ResponseWriter, r *http.Request, cfg StartConfig, code int, done, problem, link string) {
	person := r.Header.Get("Remote-User")
	b := familyHead(r, cfg, "Podcasts")
	oben, unten := einrichtenHier(r, cfg, "podcasts")
	b.WriteString(noteStyle + "<h1>Podcasts</h1>" + oben + gesagt(done, problem))
	mine, err := cfg.Podcasts.Meine(person)
	if err != nil {
		protokoll.Printf("homes: podcasts: %v", err)
	}
	abo := `<section class="karte abo" aria-labelledby=k-abo><h2 id=k-abo>Podcast abonnieren</h2><form class=notizform method=post action=` + PodcastsPath + `>` +
		`<input type=hidden name=tun value=abonnieren><label for=link>Link zum Podcast</label><div class=zeile><input id=link type=url name=link required inputmode=url autocomplete=off placeholder="https://podcasts.apple.com/…" value="` + html.EscapeString(link) + `">` +
		`<button data-laeuft="Sucht den Feed …">Abonnieren</button></div></form><p class=k>` + html.EscapeString(saysPodcastsHow) + `</p></section>` +
		`<style>.abo .zeile{display:flex;gap:8px;align-items:center}.abo .zeile button{margin:0;flex:none}.abo p.k{font-size:.85rem}</style>`
	if len(mine) == 0 { // nothing yet: subscribing is what the page is for
		b.WriteString(abo + unten)
		writePage(w, code, b)
		return
	}
	var b2 strings.Builder
	for _, a := range mine { // ending one is rare: quiet, and asked first
		b2.WriteString(`<li class=tu><div>` + html.EscapeString(a.Title) + `</div><form method=post action=` + PodcastsPath + ` data-frage="„` + html.EscapeString(a.Title) + `“ nicht mehr abonnieren?">` +
			`<input type=hidden name=tun value=beenden><input type=hidden name=feed value="` + html.EscapeString(a.Feed) + `"><button class=leise data-laeuft="Beendet …">Abo beenden</button></form></li>`)
	}
	b.WriteString(neuesteFolgen(r, cfg) + `<section class=karte aria-labelledby=k-meine><h2 id=k-meine>Meine Podcasts</h2><ul>` + b2.String() + `</ul></section>` + abo + unten)
	writePage(w, code, b)
}

// neuesteFolgen is the newest episodes of one's podcasts, ten at most, the
// way to hear them as the card's note; first on the page once there are any.
func neuesteFolgen(r *http.Request, cfg StartConfig) string {
	var eps []podcasts.Folge
	var eerr error
	fetch(r, func(ctx context.Context) {
		eps, eerr = cfg.Podcasts.Neueste(ctx, r.Header.Get("Remote-User"), 10)
	})
	f := cards.Card{Title: "Neueste Folgen", Note: saysPodcastsHear}
	if eerr != nil {
		protokoll.Printf("homes: podcasts: recent: %v", eerr)
		f.Add(saysPodcastsDown, "")
	}
	now, loc := cfg.clock()
	for _, e := range eps {
		f.Add(e.Titel, e.Podcast+" · "+dayWord(e.Am, now, loc))
	}
	if eerr == nil && len(eps) == 0 {
		f.Add("Noch keine Folge erschienen", "")
	}
	return f.HTML()
}
