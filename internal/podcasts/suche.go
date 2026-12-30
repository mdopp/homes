package podcasts

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/protokoll"
)

// Quelle is a directory of podcasts, described and not programmed (owner
// 2026-12-28: „eine erweiterbare Liste mit Hinweise für die Apis“): where it
// is asked, and under which names its JSON answer has what a hit needs. A
// name with dots goes deeper, a number into a list („feedUrls.0.url“). A new one is an entry in
// quellen.json, or in the box's own file (HOMES_PODCAST_QUELLEN), and a
// recorded answer in testdata/quellen. What wants a login does not fit here.
type Quelle struct {
	Name    string `json:"name"`
	Adresse string `json:"adresse"` // {suche}: the words typed
	Treffer string `json:"treffer"` // the list; "": the answer is the list
	Feed    string `json:"feed"`
	Titel   string `json:"titel"`
	Von     string `json:"von"`
	Bild    string `json:"bild"`
	Folgen  string `json:"folgen"`
	Zuletzt string `json:"zuletzt"` // when its newest episode came, a date first
	Probe   string `json:"probe"`   // words that always find something: asked once a day (Pruefen)
	Aus     bool   `json:"aus"`     // in the box's file: this one is not asked
}

// Treffer is a podcast a directory knows.
type Treffer struct {
	Feed, Titel, Von, Bild string
	Zuletzt                string // „2026-12-28“
	Folgen                 int
}

//go:embed quellen.json
var mitgeliefert []byte

const (
	sucheWarten = 8 * time.Second // for the slowest directory; the others' hits are shown without it
	sucheZeigen = 30
	bilderMax   = 1000
)

// ErrStumm is a search no directory answered.
var ErrStumm = protokoll.Errorf("Die Podcast-Verzeichnisse antworten gerade nicht. Versuch es gleich noch einmal oder füge den Link ein.")

// quellen are the directories to ask: Homes' own, then the box's file over
// them by name. A broken file is said in the log and left out.
func quellen(datei string) []Quelle {
	var qs, eigene []Quelle
	if err := json.Unmarshal(mitgeliefert, &qs); err != nil {
		panic(err) // built in, held by TestJedeQuelle
	}
	if datei != "" {
		b, err := os.ReadFile(datei)
		if err == nil {
			err = json.Unmarshal(b, &eigene)
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			protokoll.Printf("homes: podcasts: the box's directories: %v", err)
			eigene = nil
		}
	}
	for _, e := range eigene {
		if i := slices.IndexFunc(qs, func(q Quelle) bool { return q.Name == e.Name }); i >= 0 {
			qs[i] = e
		} else {
			qs = append(qs, e)
		}
	}
	return slices.DeleteFunc(qs, func(q Quelle) bool { return q.Aus })
}

// lesen takes the hits out of an answer.
func (q Quelle) lesen(raw []byte) ([]Treffer, error) {
	var o any
	if err := json.Unmarshal(raw, &o); err != nil {
		return nil, err
	}
	zeilen, ok := feldVon(o, q.Treffer).([]any)
	if !ok {
		return nil, fmt.Errorf("no list under %q", q.Treffer)
	}
	var out []Treffer
	for _, z := range zeilen {
		t := Treffer{Feed: feldWort(z, q.Feed), Titel: feldWort(z, q.Titel), Von: feldWort(z, q.Von), Bild: feldWort(z, q.Bild)}
		if z := feldWort(z, q.Zuletzt); len(z) >= len(time.DateOnly) {
			t.Zuletzt = z[:len(time.DateOnly)]
		}
		t.Folgen, _ = strconv.Atoi(feldWort(z, q.Folgen))
		if webadresse(t.Feed) && t.Titel != "" { // one without a feed cannot be heard here
			if !webadresse(t.Bild) {
				t.Bild = ""
			}
			out = append(out, t)
		}
	}
	return out, nil
}

func webadresse(s string) bool {
	return strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")
}

// feldVon is what o has under a name, or a path of names with dots.
func feldVon(o any, pfad string) any {
	if pfad == "" {
		return o
	}
	for n := range strings.SplitSeq(pfad, ".") {
		if l, ok := o.([]any); ok {
			i, err := strconv.Atoi(n)
			if err != nil || i < 0 || i >= len(l) {
				return nil
			}
			o = l[i]
			continue
		}
		m, _ := o.(map[string]any)
		o = m[n]
	}
	return o
}

func feldWort(o any, pfad string) string {
	switch v := feldVon(o, cmp.Or(pfad, "-")).(type) {
	case string:
		return strings.TrimSpace(v)
	case float64:
		return strconv.Itoa(int(v))
	}
	return ""
}

func (q Quelle) fragen(ctx context.Context, f abruf.Fetcher, was string) ([]Treffer, error) {
	u, err := url.Parse(strings.ReplaceAll(q.Adresse, "{suche}", url.QueryEscape(was)))
	if err != nil {
		return nil, err
	}
	_, _, raw, _, err := f.Get(ctx, u)
	if err != nil {
		return nil, err
	}
	return q.lesen(raw)
}

// suchen asks every directory at once: each podcast once, the ones whose
// name has most of the words first, of those the ones still going on, else
// in the directories' own order. An
// error only when none answered.
func suchen(ctx context.Context, f abruf.Fetcher, qs []Quelle, was string) ([]Treffer, error) {
	ctx, cancel := context.WithTimeout(ctx, sucheWarten)
	defer cancel()
	je, fehler := make([][]Treffer, len(qs)), make([]error, len(qs))
	var wg sync.WaitGroup
	for i, q := range qs {
		wg.Go(func() { je[i], fehler[i] = q.fragen(ctx, f, was) })
	}
	wg.Wait()
	stumm := 0
	for i, err := range fehler {
		if err != nil {
			stumm++
			protokoll.Printf("homes: podcasts: %s did not answer: %v", protokoll.Wort(qs[i].Name), err)
		}
	}
	if stumm == len(qs) {
		return nil, ErrStumm
	}
	var alle []Treffer
	for _, t := range slices.Concat(je...) {
		if !slices.ContainsFunc(alle, func(a Treffer) bool { return derselbe(a, t) }) {
			alle = append(alle, t)
		}
	}
	ws := woerter(was)
	vorEinemJahr := time.Now().AddDate(-1, 0, 0).Format(time.DateOnly)
	ruht := func(t Treffer) int {
		if t.Zuletzt != "" && t.Zuletzt < vorEinemJahr {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(alle, func(a, b Treffer) int {
		return cmp.Or(cmp.Compare(passend(b, ws), passend(a, ws)), cmp.Compare(ruht(a), ruht(b)))
	})
	return alle[:min(len(alle), sucheZeigen)], nil
}

// woerter are s's words, without what only decorates them: „&“ and „und“
// are typed one for the other.
func woerter(s string) []string {
	ws := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	if ohne := slices.DeleteFunc(slices.Clone(ws), func(w string) bool { return w == "und" || w == "and" }); len(ohne) > 0 {
		return ohne
	}
	return ws
}

// passend counts the words typed that begin a word of the name.
func passend(t Treffer, ws []string) (n int) {
	hat := woerter(t.Titel)
	for _, w := range ws {
		if slices.ContainsFunc(hat, func(h string) bool { return strings.HasPrefix(h, w) }) {
			n++
		}
	}
	return n
}

// derselbe podcast in two directories: one feed, or one name by one maker
// (a directory that does not say who makes it: the name is enough).
func derselbe(a, b Treffer) bool {
	if ohneArt(a.Feed) == ohneArt(b.Feed) {
		return true
	}
	if !slices.Equal(woerter(a.Titel), woerter(b.Titel)) {
		return false
	}
	von := woerter(b.Von)
	return a.Von == "" || b.Von == "" ||
		slices.ContainsFunc(woerter(a.Von), func(w string) bool { return len(w) > 3 && slices.Contains(von, w) })
}

func ohneArt(adresse string) string {
	_, rest, _ := strings.Cut(strings.TrimSuffix(adresse, "/"), "://")
	return strings.ToLower(rest)
}

// nachName is the podcast of exactly this name, for a link that only says it.
func nachName(ctx context.Context, f abruf.Fetcher, qs []Quelle, name string) (string, error) {
	ts, err := suchen(ctx, f, qs, name)
	if err != nil {
		return "", err
	}
	ws := woerter(name)
	for _, t := range ts {
		if hat := woerter(t.Titel); len(hat) >= len(ws) && slices.Equal(hat[:len(ws)], ws) {
			return t.Feed, nil
		}
	}
	return "", ErrNoFeedFound
}

// Gefunden is a hit as the app shows it: Bild is BildVon's key, so the phone
// asks no directory itself, and Da: the person has it already.
type Gefunden struct {
	Feed    string `json:"feed"`
	Titel   string `json:"titel"`
	Zuletzt string `json:"zuletzt,omitempty"`
	Von     string `json:"von,omitempty"`
	Bild    string `json:"bild,omitempty"`
	Folgen  int    `json:"folgen,omitempty"`
	Da      bool   `json:"da,omitempty"`
}

// nachLink is the one podcast behind link; the directories, asked by its
// name, add who makes it and its picture when they know this very one.
func (s *Service) nachLink(ctx context.Context, qs []Quelle, link string) ([]Treffer, error) {
	found, err := FindFeed(ctx, s.Fetch, qs, link)
	if err != nil {
		return nil, err
	}
	k, err := s.kanal(ctx, found.Feed, folgenFrisch)
	if err != nil {
		return nil, err
	}
	er := Treffer{Feed: found.Feed, Titel: k.titel, Folgen: len(k.folgen)}
	ts, _ := suchen(ctx, s.Fetch, qs, k.titel) // without them it is shown plainer
	if i := slices.IndexFunc(ts, func(t Treffer) bool { return derselbe(t, er) }); i >= 0 {
		er.Von, er.Bild = ts[i].Von, ts[i].Bild
	}
	return []Treffer{er}, nil
}

// Suchen finds podcasts by their name for person, or the one behind a link
// (a page shared to Homes, owner 2026-12-28: „Seite an Homes teilen startet
// den hinzufügen für Podcasts Prozess“). Only the words go out.
func (s *Service) Suchen(ctx context.Context, person, was string) ([]Gefunden, error) {
	out := []Gefunden{}
	if len(woerter(was)) == 0 {
		return out, nil
	}
	qs, finden := quellen(s.Quellen), s.nachLink
	if was = strings.TrimSpace(was); !webadresse(was) {
		finden = func(ctx context.Context, qs []Quelle, was string) ([]Treffer, error) {
			return suchen(ctx, s.Fetch, qs, was)
		}
	}
	ts, err := finden(ctx, qs, was)
	if err != nil {
		return nil, err
	}
	abos, err := s.Meine(person)
	if err != nil {
		return nil, err
	}
	for _, t := range ts {
		out = append(out, Gefunden{Feed: t.Feed, Titel: t.Titel, Von: t.Von, Bild: s.bildMerken(t.Bild), Folgen: t.Folgen, Zuletzt: t.Zuletzt,
			Da: slices.ContainsFunc(abos, func(a Abo) bool { return ohneArt(a.Feed) == ohneArt(t.Feed) })})
	}
	return out, nil
}

// bildMerken keeps a hit's picture under a key; only those are ever fetched.
func (s *Service) bildMerken(adresse string) string {
	if adresse == "" {
		return ""
	}
	h := fnv.New64a()
	h.Write([]byte(adresse))
	k := strconv.FormatUint(h.Sum64(), 36)
	s.bilderMu.Lock()
	defer s.bilderMu.Unlock()
	if s.bilder == nil || len(s.bilder) > bilderMax {
		s.bilder = map[string]string{}
	}
	s.bilder[k] = adresse
	return k
}

// BildVon is the picture of a hit shown lately: its media type and its bytes.
func (s *Service) BildVon(ctx context.Context, k string) (string, []byte, error) {
	s.bilderMu.Lock()
	adresse := s.bilder[k]
	s.bilderMu.Unlock()
	u, err := url.Parse(adresse)
	if err != nil || adresse == "" {
		return "", nil, abruf.ErrNoPage
	}
	_, art, raw, _, err := s.Fetch.Get(ctx, u)
	if err != nil {
		return "", nil, err
	}
	if art = strings.TrimSpace(strings.Split(art, ";")[0]); !slices.Contains([]string{"image/jpeg", "image/png", "image/webp", "image/gif"}, art) {
		return "", nil, abruf.ErrNoPage
	}
	return art, raw, nil
}

// Pruefen asks every directory its probe once a day and says in the log
// which one no longer answers as its entry describes it.
func (s *Service) Pruefen(ctx context.Context) {
	for s != nil {
		for _, q := range quellen(s.Quellen) {
			if q.Probe == "" {
				continue
			}
			ts, err := q.fragen(ctx, s.Fetch, q.Probe)
			switch {
			case err != nil:
				protokoll.Printf("homes: podcasts: check: %s does not answer: %v", protokoll.Wort(q.Name), err)
			case len(ts) == 0 || passend(ts[0], woerter(q.Probe)) == 0:
				protokoll.Printf("homes: podcasts: check: %s answers, but not as described", q.Name)
			default:
				protokoll.Printf("homes: podcasts: check: %s ok, %d hits", protokoll.Wort(q.Name), len(ts))
			}
		}
		s.vorschlaegePruefen(ctx)
		select {
		case <-ctx.Done():
			return
		case <-time.After(24 * time.Hour):
		}
	}
}
