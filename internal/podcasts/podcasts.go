// Package podcasts is the family's podcasts (haus#123; owner 2026-10-25):
// subscribed by a link, a new episode told only to who subscribed. Homes
// keeps who subscribed to what (podcasts.json in HOMES_DATA) and reads the
// feeds itself; no episode is kept on the box (owner 2026-12-27: „Homes ist
// unsere neue Podcasts App.“), the phone and the speakers play the
// publisher's.
package podcasts

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// File is the store's name in HOMES_DATA.
const File = "podcasts.json"

// Abo is one podcast and who subscribed to it.
type Abo struct {
	Feed     string   `json:"feed"`
	Title    string   `json:"title"`
	Personen []string `json:"personen"`
	// Bis is when the newest known episode was published: a later one is
	// new. Zero: not looked at yet.
	Bis time.Time `json:"bis,omitzero"`
}

type state struct {
	Abos []Abo `json:"abos"`
}

// ErrNoFeed is an address with no podcast's feed.
var ErrNoFeed = protokoll.Errorf("Unter dieser Adresse ist kein Podcast-Feed.")

// Service is the podcasts: how feeds are fetched, and the store.
type Service struct {
	Fetch   abruf.Fetcher
	Stimme  string // the voice's file; "": none
	Quellen string // the box's own directories to search (Quelle); "": Homes' alone
	path    string
	mu      sync.Mutex

	feedsMu sync.Mutex
	feeds   map[string]gelesen

	bilderMu sync.Mutex
	bilder   map[string]string // bildMerken
}

// Open is the service with its store in dir.
func Open(dir string) *Service {
	return &Service{path: filepath.Join(dir, File)}
}

// FromEnv is Open, with the voice's file in HOMES_RADIO_DIR if there is one;
// nil on a box with neither a folder for radio nor one for audiobooks.
func FromEnv(dir string) *Service {
	d := os.Getenv("HOMES_RADIO_DIR")
	if d == "" && os.Getenv("HOMES_HOERBUECHER_DIR") == "" {
		return nil
	}
	s := Open(dir)
	s.Quellen = os.Getenv("HOMES_PODCAST_QUELLEN")
	if d != "" {
		s.Stimme = filepath.Join(d, Stimme)
	}
	return s
}

func (s *Service) load() (state, error) {
	var st state
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, err
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return st, protokoll.Errorf("podcasts: %s: %w", protokoll.Wort(s.path), err)
	}
	return st, nil
}

func (s *Service) save(st state) error {
	return jsonfile.Save(s.path, st)
}

// Ergebnis is what subscribing did, in a sentence to say.
type Ergebnis struct {
	Title, Satz string
	Schon       bool
}

// Abonnieren subscribes person to the podcast behind link: the feed found
// and read, the person noted as one to tell.
func (s *Service) Abonnieren(ctx context.Context, person, link string) (Ergebnis, error) {
	if person == "" {
		return Ergebnis{}, protokoll.Errorf("Abonnieren geht nur angemeldet.")
	}
	found, err := FindFeed(ctx, s.Fetch, quellen(s.Quellen), link)
	if err != nil {
		return Ergebnis{}, err
	}
	k, err := s.kanal(ctx, found.Feed, folgenFrisch)
	if errors.Is(err, abruf.ErrNoPage) {
		err = ErrNoFeed
	}
	if err != nil {
		return Ergebnis{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.load()
	if err != nil {
		return Ergebnis{}, err
	}
	i := slices.IndexFunc(st.Abos, func(a Abo) bool { return a.Feed == found.Feed })
	if i < 0 {
		i = len(st.Abos)
		st.Abos = append(st.Abos, Abo{Feed: found.Feed, Title: k.titel, Bis: time.Now()})
	}
	a := &st.Abos[i]
	if slices.Contains(a.Personen, person) {
		return Ergebnis{Title: a.Title, Schon: true, Satz: "Du hast „" + a.Title + "“ schon abonniert."}, nil
	}
	a.Personen = append(a.Personen, person)
	if err := s.save(st); err != nil {
		return Ergebnis{}, err
	}
	if err := s.sagen(ctx, st.Abos); err != nil {
		protokoll.Printf("homes: podcasts: the voice's list: %v", err)
	}
	return Ergebnis{Title: a.Title, Satz: satz(a.Title, found)}, nil
}

func satz(title string, f Found) string {
	s := "Abonniert: „" + title + "“. Bei jeder neuen Folge sage ich dir Bescheid."
	if f.ByName != "" {
		s = "Über den Namen gefunden: " + s
	}
	return s
}

// Meine are the podcasts person subscribed to, by title.
func (s *Service) Meine(person string) ([]Abo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.load()
	if err != nil {
		return nil, err
	}
	var out []Abo
	for _, a := range st.Abos {
		for _, p := range a.Personen {
			if p == person {
				out = append(out, a)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Title) < strings.ToLower(out[j].Title) })
	return out, nil
}

// Beenden ends person's subscription to feed, and says so.
func (s *Service) Beenden(ctx context.Context, person, feed string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.load()
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(st.Abos, func(a Abo) bool { return a.Feed == feed && slices.Contains(a.Personen, person) })
	if i < 0 {
		return "", protokoll.Errorf("Diesen Podcast hast du nicht abonniert.")
	}
	a := &st.Abos[i]
	say := "Abo beendet: „" + a.Title + "“."
	if a.Personen = slices.DeleteFunc(a.Personen, func(p string) bool { return p == person }); len(a.Personen) > 0 {
		say += " Andere hören ihn weiter."
	} else {
		st.Abos = slices.Delete(st.Abos, i, i+1)
	}
	if err := s.save(st); err != nil {
		return "", err
	}
	if err := s.sagen(ctx, st.Abos); err != nil {
		protokoll.Printf("homes: podcasts: the voice's list: %v", err)
	}
	return say, nil
}

func plain(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
			b.WriteRune(' ')
		case !in:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func firstSentence(s string) string {
	for i, r := range s {
		if (r == '.' || r == '!' || r == '?') && i > 30 {
			return s[:i+1]
		}
		if i > 240 {
			return s[:i] + "…"
		}
	}
	return s
}

// AusLink is a shared link as a subscription, when it is a podcast (a
// podcast app's address, a feed with audio, a page whose feed has audio):
// false for any other link, and for none on a box without podcasts (s nil).
func (s *Service) AusLink(ctx context.Context, person, link string) (Ergebnis, bool, error) {
	if s == nil || !PodcastLink(ctx, s.Fetch, link) {
		return Ergebnis{}, false, nil
	}
	res, err := s.Abonnieren(ctx, person, link)
	return res, true, err
}

// Bekannt is a refusal said in the family's words already (shown as it
// is); any other error is the box's trouble, said in a sentence by the
// caller.
func Bekannt(err error) bool {
	for _, e := range []error{ErrNoFeed, ErrNoFeedFound, ErrSpotifyOnly, ErrStumm, abruf.ErrNoAddress, abruf.ErrPrivate, abruf.ErrNoAnswer} {
		if errors.Is(err, e) {
			return true
		}
	}
	msg := err.Error()
	return strings.HasPrefix(msg, "Diesen Podcast") || strings.HasPrefix(msg, "Abonnieren geht")
}
