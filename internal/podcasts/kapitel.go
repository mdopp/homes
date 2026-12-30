package podcasts

import (
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"html"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/buecher"
)

// Kapitel is a chapter of an episode and where it begins, in seconds.
type Kapitel struct {
	Start float64
	Titel string
}

const (
	hoechstTag     = 8 << 20 // a longer tag than that is not read for its chapters
	hoechstKapitel = 500
	langerAnfang   = 60 // seconds before the first time
	wenigMarken    = 3  // fewer times in the words are a remark, no list
)

// Kapitel are an episode's chapters, from the same places the app takes them:
// its sound's own (ID3), else the list its feed names or holds, else the times
// in its words. nil: it has none, as most have.
func (s *Service) Kapitel(ctx context.Context, f Folge) []Kapitel {
	if u, err := url.Parse(f.Klang); err == nil {
		if kopf, err := s.Fetch.Anfang(ctx, u, 10); err == nil && len(kopf) == 10 && string(kopf[:3]) == "ID3" {
			if n := buecher.ID3Zahl(kopf[6:]) + 10; n <= hoechstTag {
				if tag, err := s.Fetch.Anfang(ctx, u, int64(n)); err == nil {
					if ks := ausID3(tag); ks != nil {
						return ks
					}
				}
			}
		}
	}
	if u, err := url.Parse(f.kapitelVon); err == nil && f.kapitelVon != "" {
		if raw, err := s.Fetch.Anfang(ctx, u, 1<<20); err == nil {
			if ks := ausListe(raw); ks != nil {
				return ks
			}
		}
	}
	return f.kapitel
}

func ausListe(raw []byte) (ks []Kapitel) {
	var l struct {
		Chapters []struct {
			StartTime float64
			Title     string
			TOC       *bool
		}
	}
	if json.Unmarshal(raw, &l) != nil {
		return nil
	}
	for _, c := range l.Chapters {
		if c.TOC == nil || *c.TOC {
			ks = append(ks, Kapitel{c.StartTime, c.Title})
		}
	}
	return ordnen(ks)
}

// ordnen sorts them and drops those without a name; a single one is none.
func ordnen(ks []Kapitel) []Kapitel {
	ks = slices.DeleteFunc(slices.Clone(ks), func(k Kapitel) bool { return strings.TrimSpace(k.Titel) == "" || k.Start < 0 })
	slices.SortStableFunc(ks, func(a, b Kapitel) int { return cmp.Compare(a.Start, b.Start) })
	ks = slices.CompactFunc(ks, func(a, b Kapitel) bool { return a.Start == b.Start })
	if len(ks) < 2 {
		return nil
	}
	return ks[:min(len(ks), hoechstKapitel)]
}

var (
	reMarke = regexp.MustCompile(`^\W*(?:\d{1,2}\.\s+)?\W*((?:\d{1,2}:)?\d{1,2}:\d{2})([\s)\]|:–—-]*)(\S.*)$`)
	// „Rate mal (05:18)“, as the WDR writes them; who made it may stand behind
	reHinten = regexp.MustCompile(`^[\s•*–-]*(\S.*?)\s*[(\[]((?:\d{1,2}:)?\d{1,2}:\d{2})[)\]][.\s]*(?:[Vv]on .{1,80})?$`)
	reZeile  = regexp.MustCompile(`(?i)<br\s*/?>|</p>|</li>|</div>`)
	reTag    = regexp.MustCompile(`<[^>]*>`)
)

// marken are the times publishers write into the words, one a line („(12:30)
// Thema“ or „Thema (12:30)“): three at least, in their order and within the
// episode. What comes long before the first is a chapter too.
func marken(text string, dauer float64) (ks []Kapitel) {
	text = html.UnescapeString(reTag.ReplaceAllString(reZeile.ReplaceAllString(text, "\n"), ""))
	for z := range strings.Lines(text) {
		k, ok := marke(strings.TrimSpace(z))
		if !ok {
			continue
		}
		if len(ks) > 0 && k.Start <= ks[len(ks)-1].Start || dauer > 0 && k.Start >= dauer {
			return nil
		}
		ks = append(ks, k)
	}
	if len(ks) < wenigMarken {
		return nil
	}
	if ks[0].Start >= langerAnfang {
		ks = append(ks, Kapitel{0, "Anfang"})
	}
	return ordnen(ks)
}

// marke is the chapter a line names.
func marke(z string) (Kapitel, bool) {
	if m := reMarke.FindStringSubmatch(z); m != nil && m[2] != "" && !strings.HasPrefix(m[3], "Uhr") {
		return Kapitel{sekunden(m[1]), strings.TrimSpace(m[3])}, true
	}
	if m := reHinten.FindStringSubmatch(z); m != nil {
		return Kapitel{sekunden(m[2]), m[1]}, true
	}
	return Kapitel{}, false
}

// sekunden reads „1:02:03“, „12:30“, „750“ and „00:01:02.500“; 0 when it is none.
func sekunden(t string) (s float64) {
	for _, x := range strings.Split(strings.TrimSpace(t), ":") {
		n, err := strconv.ParseFloat(x, 64)
		if err != nil || n < 0 || n > 1e6 {
			return 0
		}
		s = s*60 + n
	}
	return s
}

// rahmen calls f with each frame of an ID3v2.3 or 2.4 tag's body.
func rahmen(b []byte, version byte, f func(name string, inhalt []byte)) {
	for len(b) > 10 && b[0] != 0 {
		n := int(binary.BigEndian.Uint32(b[4:]))
		if version == 4 {
			n = buecher.ID3Zahl(b[4:])
		}
		if n <= 0 || n > len(b)-10 {
			return
		}
		f(string(b[:4]), b[10:10+n])
		b = b[10+n:]
	}
}

// ausID3 are the CHAP frames of a tag: an id, four numbers (the first is the
// begin in milliseconds), and frames of their own, the title among them.
func ausID3(b []byte) (ks []Kapitel) {
	if len(b) < 10 || b[3] < 3 || b[3] > 4 {
		return nil
	}
	rahmen(b[10:], b[3], func(name string, x []byte) {
		id := strings.IndexByte(string(x), 0)
		if name != "CHAP" || id < 0 || len(x) < id+17 {
			return
		}
		k := Kapitel{Start: float64(binary.BigEndian.Uint32(x[id+1:])) / 1000}
		rahmen(x[id+17:], b[3], func(name string, x []byte) {
			if name == "TIT2" {
				k.Titel = buecher.ID3Text(x)
			}
		})
		ks = append(ks, k)
	})
	return ordnen(ks)
}
