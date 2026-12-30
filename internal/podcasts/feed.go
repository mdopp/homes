package podcasts

import (
	"bytes"
	"cmp"
	"context"
	"encoding/xml"
	"io"
	"net/mail"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/abruf"
)

const (
	maxFeed  = 24 << 20 // a feed keeps every episode there ever was
	feedWait = 40 * time.Second
	langWort = 4000 // how much of an episode's text is kept
)

// Folge is one episode as its publisher's feed has it; Klang is the sound's address.
type Folge struct {
	ID, Podcast, Titel, Text, Klang string    // ID: the feed's guid, else the sound's address, as the app names a place in it
	Am                              time.Time // when it was published; zero: the feed does not say
	Bild                            string    // its own picture's address; "": the podcast's
	Dauer                           float64   // seconds; 0: the feed does not say
	kapitel                         []Kapitel // from the feed
	kapitelVon                      string    // where a list of them lies
}

type kanal struct {
	titel  string
	folgen []Folge // the newest first
	bild   string  // its cover's address
}

type wort struct {
	XMLName xml.Name
	Text    string `xml:",chardata"`
}

// eigen is the feed's own word, before the same one of a namespace (itunes:title).
func eigen(ws []wort) string {
	for _, w := range ws {
		if w.XMLName.Space == "" && strings.TrimSpace(w.Text) != "" {
			return strings.TrimSpace(w.Text)
		}
	}
	for _, w := range ws {
		if t := strings.TrimSpace(w.Text); t != "" {
			return t
		}
	}
	return ""
}

var reKodierung = regexp.MustCompile(`^\s*<\?xml[^>]*encoding\s*=\s*["']([^"']+)["']`)

// lesen reads an RSS feed: what came until it broke off counts, a stranger's
// markup being what it is; without a title it is none.
func lesen(raw []byte, charset string) (kanal, error) {
	raw = bytes.TrimPrefix(raw, []byte("\ufeff"))
	if m := reKodierung.FindSubmatch(raw[:min(len(raw), 300)]); m != nil {
		charset = string(m[1])
	}
	text := strings.Map(func(r rune) rune {
		if r < ' ' && r != '\n' && r != '\t' && r != '\r' {
			return -1 // no XML may hold it, some do
		}
		return r
	}, abruf.Text(raw, charset))
	d := xml.NewDecoder(strings.NewReader(text))
	d.Strict, d.Entity = false, xml.HTMLEntity
	d.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil } // it is UTF-8 by now
	var k kanal
	tiefe := 0
	for {
		t, err := d.Token()
		if err != nil {
			break
		}
		switch e := t.(type) {
		case xml.EndElement:
			tiefe--
		case xml.StartElement:
			switch {
			case tiefe == 0 && e.Name.Local != "rss" && e.Name.Local != "RDF":
				return kanal{}, ErrNoFeed
			case e.Name.Local == "item":
				if f, ok := folge(d, e); ok {
					k.folgen = append(k.folgen, f)
				}
			case tiefe == 2 && e.Name.Local == "title" && e.Name.Space == "" && k.titel == "":
				var w wort
				_ = d.DecodeElement(&w, &e)
				k.titel = strings.Join(strings.Fields(w.Text), " ")
			case tiefe == 2 && e.Name.Local == "image": // itunes:image has it in href, RSS's own in url
				var b struct {
					Href string `xml:"href,attr"`
					URL  string `xml:"url"`
				}
				_ = d.DecodeElement(&b, &e)
				if a := strings.TrimSpace(cmp.Or(b.Href, b.URL)); b.Href != "" || k.bild == "" {
					k.bild = a // iTunes' is the large one
				}
			default:
				tiefe++
			}
		}
	}
	if k.titel == "" {
		return kanal{}, ErrNoFeed
	}
	for i := range k.folgen {
		k.folgen[i].Podcast = k.titel
	}
	slices.SortStableFunc(k.folgen, func(a, b Folge) int { return b.Am.Compare(a.Am) })
	for i := 10; i < len(k.folgen); i++ {
		k.folgen[i].Text = "" // only a new one's is ever read
	}
	return k, nil
}

// folge is an item with sound.
func folge(d *xml.Decoder, e xml.StartElement) (Folge, bool) {
	var x struct {
		Title       []wort `xml:"title"`
		Description []wort `xml:"description"`
		Summary     []wort `xml:"summary"`
		PubDate     string `xml:"pubDate"`
		GUID        string `xml:"guid"`
		Bild        []struct {
			Href string `xml:"href,attr"`
		} `xml:"image"`
		Dauer   string `xml:"duration"`
		Kapitel []struct {
			URL   string `xml:"url,attr"` // podcast:chapters: a list elsewhere
			Marke []struct {
				Start string `xml:"start,attr"`
				Titel string `xml:"title,attr"`
			} `xml:"chapter"` // psc:chapters: here
		} `xml:"chapters"`
		Enclosure []struct {
			URL  string `xml:"url,attr"`
			Type string `xml:"type,attr"`
		} `xml:"enclosure"`
	}
	if d.DecodeElement(&x, &e) != nil {
		return Folge{}, false
	}
	f := Folge{Titel: strings.Join(strings.Fields(eigen(x.Title)), " "), Text: cmp.Or(eigen(x.Description), eigen(x.Summary)), Am: zeit(x.PubDate)}
	if len(f.Text) > langWort {
		f.Text = strings.ToValidUTF8(f.Text[:langWort], "")
	}
	for _, k := range x.Enclosure {
		if a := strings.TrimSpace(k.URL); a != "" && f.Klang == "" && !strings.HasPrefix(k.Type, "image/") {
			f.Klang = a
		}
	}
	for _, b := range x.Bild {
		f.Bild = cmp.Or(f.Bild, strings.TrimSpace(b.Href))
	}
	f.Dauer = sekunden(x.Dauer)
	for _, k := range x.Kapitel {
		f.kapitelVon = cmp.Or(f.kapitelVon, strings.TrimSpace(k.URL))
		for _, m := range k.Marke {
			f.kapitel = append(f.kapitel, Kapitel{sekunden(m.Start), m.Titel})
		}
	}
	if f.kapitel = ordnen(f.kapitel); f.kapitel == nil {
		f.kapitel = marken(f.Text, f.Dauer)
	}
	f.ID = cmp.Or(strings.TrimSpace(x.GUID), f.Klang)
	return f, f.Klang != ""
}

func zeit(t string) time.Time {
	t = strings.TrimSpace(t)
	if am, err := mail.ParseDate(t); err == nil {
		return am
	}
	am, _ := time.Parse(time.RFC3339, t)
	return am
}

// gelesen is a feed as it was read last.
type gelesen struct {
	am time.Time
	k  kanal
}

// kanal is the podcast at feed, not older than frisch; a feed that does not
// answer is an error, whatever was read before.
func (s *Service) kanal(ctx context.Context, feed string, frisch time.Duration) (kanal, error) {
	s.feedsMu.Lock()
	g := s.feeds[feed]
	s.feedsMu.Unlock()
	if !g.am.IsZero() && time.Since(g.am) < frisch {
		return g.k, nil
	}
	u, err := url.Parse(feed)
	if err != nil {
		return kanal{}, ErrNoFeed
	}
	f := s.Fetch
	f.Max, f.Wait = maxFeed, feedWait
	_, _, raw, charset, err := f.Get(ctx, u)
	if err != nil {
		return kanal{}, err
	}
	k, err := lesen(raw, charset)
	if err != nil {
		return kanal{}, err
	}
	s.feedsMu.Lock()
	defer s.feedsMu.Unlock()
	if s.feeds == nil {
		s.feeds = map[string]gelesen{}
	}
	s.feeds[feed] = gelesen{time.Now(), k}
	return k, nil
}
