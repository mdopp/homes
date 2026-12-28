// Package ueber says in a few sentences who a band or an author is and what a
// station plays (owner 2026-12-28: „Können wir das auch für Autoren von
// Büchern und Bands und Radiosendern machen“). Only what is certain: a band by
// its id, else a name whose article is about one of its kind; a station too
// small for Wikipedia by what its own website says of it.
package ueber

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/merken"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/wikipedia"
)

// Eintrag is what is known: Von where it stands, Link its page; empty: nothing.
type Eintrag struct {
	Text string `json:"text,omitempty"`
	Von  string `json:"von,omitempty"`
	Link string `json:"link,omitempty"`
}

type gemerkt struct {
	Eintrag
	Am time.Time `json:"am"`
}

const (
	frisch     = 3 * 24 * time.Hour  // what is older is said at once, and asked for anew beside it
	giltNichts = 14 * 24 * time.Hour // so long nobody is asked beforehand again about whom there was nothing
	kuerzest   = 30                  // a website's word shorter than this is its name again
	hoechstens = 5000                // names kept; past it the one asked for longest ago goes
)

// Service keeps the answers in Datei, for everyone and for good (owner 2026-12-28:
// „Dann ist immer sofort etwas zum Anzeigen da“).
type Service struct {
	Wiki    *wikipedia.Client
	Fetch   abruf.Fetcher
	Kennung func(ctx context.Context, band string) string // the band's id in the household's music, "" unknown; nil: no music
	Datei   string
	Now     func() time.Time

	mu   sync.Mutex
	neu  map[string]bool // asked for anew just now
	warm sync.WaitGroup
}

// Neu asks the services themselves.
func Neu(f abruf.Fetcher, kennung func(context.Context, string) string, datei string) *Service {
	return &Service{Wiki: wikipedia.New(f), Fetch: f, Kennung: kennung, Datei: datei, Now: time.Now}
}

var (
	istBand   = regexp.MustCompile(`(?i)band\b|gruppe|\bduo\b|trio|quartett|ensemble|orchester|\bchor\b|säng|musiker|musikprojekt|rapper|\bdj\b|komponist|liedermacher|songwriter|pianist|gitarrist`)
	istAutor  = regexp.MustCompile(`(?i)schriftsteller|autor|dichter|lyriker|journalist|publizist|philosoph|historiker|wissenschaftler|psycholog|dramatiker`)
	istSender = regexp.MustCompile(`(?i)radio|hörfunk|rundfunk|sender`)
)

// Band is a band of the household's music.
func (s *Service) Band(ctx context.Context, name string) (Eintrag, error) {
	return s.einmal(ctx, "band:"+name, s.band(name))
}

func (s *Service) band(name string) func(context.Context) (Eintrag, error) {
	return func(ctx context.Context) (Eintrag, error) {
		if s.Kennung != nil {
			if id := s.Kennung(ctx, name); id != "" {
				heisst, titel, err := s.Wiki.Band(ctx, id)
				if err != nil {
					return Eintrag{}, err
				}
				if wer := namen.Plain(name); hat(heisst, wer) { // else the id is a namesake's
					if titel == "" {
						return Eintrag{}, wikipedia.ErrKeiner
					}
					return s.artikel(ctx, nil, titel)
				}
			}
		}
		return s.artikel(ctx, istBand, name+" (Band)", name)
	}
}

func hat(heisst []string, wer string) bool {
	for _, n := range heisst {
		if namen.Plain(n) == wer {
			return true
		}
	}
	return false
}

// Autor is who wrote a book.
func (s *Service) Autor(ctx context.Context, name string) (Eintrag, error) {
	return s.einmal(ctx, "autor:"+name, func(ctx context.Context) (Eintrag, error) { return s.artikel(ctx, istAutor, name) })
}

// Sender is a station, by its name or its website.
func (s *Service) Sender(ctx context.Context, name, web string) (Eintrag, error) {
	return s.einmal(ctx, "sender:"+name, func(ctx context.Context) (Eintrag, error) {
		e, err := s.artikel(ctx, istSender, name)
		if err == nil || web == "" {
			return e, err
		}
		u, err := url.Parse(web)
		if err != nil {
			return Eintrag{}, wikipedia.ErrKeiner
		}
		_, _, raw, zeichen, err := s.Fetch.Get(ctx, u)
		if err != nil {
			return Eintrag{}, err
		}
		if t := merken.Lesen(web, abruf.Text(raw, zeichen)).Beschreibung; utf8.RuneCountInString(t) >= kuerzest {
			return Eintrag{t, "Webseite des Senders", web}, nil
		}
		return Eintrag{}, wikipedia.ErrKeiner
	})
}

// artikel is the first of the titles that is about one of the kind; nil: any.
func (s *Service) artikel(ctx context.Context, art *regexp.Regexp, titel ...string) (Eintrag, error) {
	for _, t := range titel {
		a, err := s.Wiki.Artikel(ctx, t)
		if errors.Is(err, wikipedia.ErrKeiner) {
			continue
		}
		if err != nil {
			return Eintrag{}, err
		}
		satz, _, _ := strings.Cut(a.Text, ". ")
		if art == nil || art.MatchString(a.Kurz) || a.Kurz == "" && art.MatchString(satz) {
			return Eintrag{a.Text, "Wikipedia", a.Link}, nil
		}
	}
	return Eintrag{}, wikipedia.ErrKeiner
}

// einmal answers from what is kept, at once whatever its age; a text older than
// frisch is asked for anew beside that. Nobody known yet, or nothing known for
// that long: asked now. What did not answer is asked again next time.
func (s *Service) einmal(ctx context.Context, wer string, fragen func(context.Context) (Eintrag, error)) (Eintrag, error) {
	s.mu.Lock()
	k, da := s.lesen()[wer]
	alt := !da || s.Now().Sub(k.Am) >= frisch
	erneuern := alt && k.Text != "" && !s.neu[wer]
	if erneuern {
		if s.neu == nil {
			s.neu = map[string]bool{}
		}
		s.neu[wer] = true
		s.warm.Add(1)
	}
	s.mu.Unlock()
	if erneuern {
		go func() {
			defer s.warm.Done()
			ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
			defer stop()
			if _, err := s.holen(ctx, wer, fragen); err != nil {
				protokoll.Printf("homes: ueber: not renewed: %v", err)
			}
			s.mu.Lock()
			delete(s.neu, wer)
			s.mu.Unlock()
		}()
	}
	if !alt || k.Text != "" {
		return k.Eintrag, nil
	}
	return s.holen(ctx, wer, fragen)
}

// holen asks and keeps the answer, also that there is nothing; a text once
// there stays when its page is gone.
func (s *Service) holen(ctx context.Context, wer string, fragen func(context.Context) (Eintrag, error)) (Eintrag, error) {
	e, err := fragen(ctx)
	if err != nil && !errors.Is(err, wikipedia.ErrKeiner) {
		return Eintrag{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	alle := s.lesen()
	if e.Text == "" {
		e = alle[wer].Eintrag
	}
	if _, da := alle[wer]; !da && len(alle) >= hoechstens {
		aeltester := ""
		for w, g := range alle {
			if aeltester == "" || g.Am.Before(alle[aeltester].Am) {
				aeltester = w
			}
		}
		delete(alle, aeltester)
	}
	alle[wer] = gemerkt{e, s.Now()}
	if err := jsonfile.Save(s.Datei, alle); err != nil {
		protokoll.Printf("homes: ueber: not kept: %v", err)
	}
	return e, nil
}

// Vorholen asks beforehand about every band of the household's music, so that
// a new one is known before somebody opens its page: one after the other with
// pause between them, a new look every takt, until ctx ends.
func (s *Service) Vorholen(ctx context.Context, bands func() []string, takt, pause time.Duration) {
	for {
		s.runde(ctx, bands(), pause)
		if !warten(ctx, takt) {
			return
		}
	}
}

func (s *Service) runde(ctx context.Context, bands []string, pause time.Duration) {
	s.mu.Lock()
	da := s.lesen()
	s.mu.Unlock()
	neu, stumm := 0, 0
	for _, b := range bands {
		if g, ja := da["band:"+b]; ja && (g.Text != "" || s.Now().Sub(g.Am) < giltNichts) {
			continue
		}
		if _, err := s.holen(ctx, "band:"+b, s.band(b)); err != nil {
			if stumm++; stumm == 3 { // the service is down: the next round goes on
				break
			}
		} else {
			neu, stumm = neu+1, 0
		}
		if !warten(ctx, pause) {
			return
		}
	}
	if neu > 0 {
		protokoll.Printf("homes: ueber: %d of %d bands asked about beforehand", neu, len(bands))
	}
}

func warten(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}

func (s *Service) lesen() map[string]gemerkt {
	m := map[string]gemerkt{}
	if b, err := os.ReadFile(s.Datei); err == nil {
		json.Unmarshal(b, &m) // broken: asked again
	}
	return m
}
