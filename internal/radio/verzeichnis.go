package radio

import (
	"cmp"
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"time"
)

// eintrag is a station as radio-browser.info has it, filled in by anybody.
type eintrag struct {
	Name     string `json:"name"`
	URL      string `json:"url_resolved"`
	Favicon  string `json:"favicon"`
	Homepage string `json:"homepage"`
	Tags     string `json:"tags"`
	Land     string `json:"state"`
	HLS      int    `json:"hls"`
}

// mehr is what the directory says of a station of the house, until bis.
type mehr struct {
	text, bild, web string
	bis             time.Time
}

// arten are the directory's words worth a person's time, in the family's
// words; the rest („ard“, „top100“, „#“) says nothing or says it twice.
var arten = map[string]string{
	"pop": "Pop", "rock": "Rock", "oldies": "Oldies", "goldies": "Oldies", "hits": "Hits", "charts": "Charts", "top 40": "Charts", "top hits": "Hits",
	"news": "Nachrichten", "nachrichten": "Nachrichten", "information": "Information", "talk": "Gespräche", "culture": "Kultur", "kultur": "Kultur", "sport": "Sport", "sports": "Sport",
	"classical": "Klassik", "klassik": "Klassik", "classic": "Klassik", "jazz": "Jazz", "smooth jazz": "Jazz", "soul": "Soul", "blues": "Blues", "schlager": "Schlager", "volksmusik": "Volksmusik", "country": "Country", "folk": "Folk",
	"techno": "Techno", "house": "House", "dance": "Dance", "electronic": "Elektronisch", "electro": "Elektronisch", "trance": "Trance", "chillout": "Zum Entspannen", "chill": "Zum Entspannen", "lounge": "Zum Entspannen", "ambient": "Zum Entspannen", "relax": "Zum Entspannen", "easy listening": "Zum Entspannen",
	"hip hop": "Hip-Hop", "hiphop": "Hip-Hop", "hip-hop": "Hip-Hop", "rap": "Hip-Hop", "rnb": "R&B", "reggae": "Reggae", "alternative": "Alternative", "indie": "Indie", "metal": "Metal", "heavy metal": "Metal", "punk": "Punk",
	"1960s": "60er", "1970s": "70er", "1980s": "80er", "1990s": "90er", "2000s": "2000er", "60s": "60er", "70s": "70er", "80s": "80er", "90s": "90er",
	"weihnachten": "Weihnachten", "christmas": "Weihnachten", "christmas music": "Weihnachten", "kinder": "Für Kinder", "children": "Für Kinder", "kids": "Für Kinder", "christian": "Christlich", "hörspiel": "Hörspiele",
}

// text says „Pop, Rock · Nordrhein-Westfalen“, as far as the directory knows.
func (e eintrag) text() string {
	var ws []string
	for t := range strings.SplitSeq(strings.ToLower(e.Tags), ",") {
		if w := arten[strings.TrimSpace(t)]; w != "" && !slices.Contains(ws, w) && len(ws) < 3 {
			ws = append(ws, w)
		}
	}
	return strings.Join(slices.DeleteFunc([]string{strings.Join(ws, ", "), sauber(e.Land)}, func(t string) bool { return t == "" }), " · ")
}

// name is it as one says it: „Deutschlandfunk | DLF | MP3 128k“ is the first.
func (e eintrag) name() string {
	n, _, _ := strings.Cut(klammer.ReplaceAllString(e.Name, " "), " | ")
	return strings.Trim(sauber(n), "- ")
}

func (s *Service) fragen(ctx context.Context, was string, v url.Values) ([]eintrag, error) {
	u, err := url.Parse(s.Verzeichnis + "/json/stations/" + was + "?" + v.Encode())
	if err != nil {
		return nil, err
	}
	_, _, raw, _, err := s.Fetch.Get(ctx, u)
	if err != nil {
		return nil, ErrStumm
	}
	var es []eintrag
	if json.Unmarshal(raw, &es) != nil {
		return nil, ErrStumm
	}
	return es, nil
}

// ergaenzen gives d the words and the picture its list lacks: the directory's
// for its address, else for its very name. Kept a week, no answer an hour.
func (s *Service) ergaenzen(ctx context.Context, d *Sender) {
	s.mu.Lock()
	m, ok := s.mehr[d.URL]
	s.mu.Unlock()
	if !ok || time.Now().After(m.bis) {
		es, err := s.fragen(ctx, "byurl", url.Values{"url": {d.URL}})
		if err == nil && len(es) == 0 {
			es, err = s.fragen(ctx, "search", url.Values{"name": {d.Name}, "nameExact": {"true"}, "order": {"clickcount"}, "reverse": {"true"}, "limit": {"1"}})
		}
		m = mehr{bis: time.Now().Add(time.Hour)}
		if err == nil {
			m.bis = time.Now().Add(7 * 24 * time.Hour)
		}
		if len(es) > 0 {
			m.text, m.bild, m.web = es[0].text(), bild(es[0].Favicon), seite(es[0].Homepage)
		}
		if ctx.Err() == nil {
			s.mu.Lock()
			s.mehr[d.URL] = m
			s.mu.Unlock()
		}
	}
	d.Text, d.Bild, d.Web = cmp.Or(d.Text, m.text), cmp.Or(d.Bild, m.bild), m.web
}
