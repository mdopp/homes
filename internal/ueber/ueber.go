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
	"github.com/mdopp/homes/internal/musicbrainz"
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
	gilt       = 120 * 24 * time.Hour
	giltNichts = 14 * 24 * time.Hour
	kuerzest   = 30   // a website's word shorter than this is its name again
	hoechstens = 5000 // names kept; whoever asks for more only makes Homes ask again
)

// Service keeps the answers in Datei, for everyone.
type Service struct {
	Wiki    *wikipedia.Client
	MB      *musicbrainz.Client
	Fetch   abruf.Fetcher
	Kennung func(ctx context.Context, band string) string // the band's id in the household's music, "" unknown; nil: no music
	Datei   string
	Now     func() time.Time

	mu sync.Mutex
}

// Neu asks the services themselves.
func Neu(f abruf.Fetcher, kennung func(context.Context, string) string, datei string) *Service {
	return &Service{Wiki: wikipedia.New(f), MB: musicbrainz.New(f), Fetch: f, Kennung: kennung, Datei: datei, Now: time.Now}
}

var (
	istBand   = regexp.MustCompile(`(?i)band\b|gruppe|\bduo\b|trio|quartett|ensemble|orchester|\bchor\b|säng|musiker|musikprojekt|rapper|\bdj\b|komponist|liedermacher|songwriter|pianist|gitarrist`)
	istAutor  = regexp.MustCompile(`(?i)schriftsteller|autor|dichter|lyriker|journalist|publizist|philosoph|historiker|wissenschaftler|psycholog|dramatiker`)
	istSender = regexp.MustCompile(`(?i)radio|hörfunk|rundfunk|sender`)
)

// Band is a band of the household's music.
func (s *Service) Band(ctx context.Context, name string) (Eintrag, error) {
	return s.einmal("band:"+name, func() (Eintrag, error) {
		if s.Kennung != nil {
			if id := s.Kennung(ctx, name); id != "" {
				heisst, wd, err := s.MB.Wikidata(ctx, id)
				if err != nil {
					return Eintrag{}, err
				}
				if wer := namen.Plain(name); hat(heisst, wer) { // else the id is a namesake's
					if wd == "" {
						return Eintrag{}, wikipedia.ErrKeiner
					}
					titel, err := s.Wiki.Titel(ctx, wd)
					if err != nil {
						return Eintrag{}, err
					}
					return s.artikel(ctx, nil, titel)
				}
			}
		}
		return s.artikel(ctx, istBand, name+" (Band)", name)
	})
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
	return s.einmal("autor:"+name, func() (Eintrag, error) { return s.artikel(ctx, istAutor, name) })
}

// Sender is a station, by its name or its website.
func (s *Service) Sender(ctx context.Context, name, web string) (Eintrag, error) {
	return s.einmal("sender:"+name, func() (Eintrag, error) {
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

// einmal answers from what is kept, else asks and keeps it, also that there is
// nothing; what did not answer is asked again next time.
func (s *Service) einmal(wer string, fragen func() (Eintrag, error)) (Eintrag, error) {
	s.mu.Lock()
	k, da := s.lesen()[wer]
	s.mu.Unlock()
	if alt := s.Now().Sub(k.Am); da && (alt < giltNichts || k.Text != "" && alt < gilt) {
		return k.Eintrag, nil
	}
	e, err := fragen()
	if err != nil && !errors.Is(err, wikipedia.ErrKeiner) {
		return k.Eintrag, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	alle := s.lesen()
	if len(alle) >= hoechstens {
		clear(alle)
	}
	alle[wer] = gemerkt{e, s.Now()}
	if err := jsonfile.Save(s.Datei, alle); err != nil {
		protokoll.Printf("homes: ueber: not kept: %v", err)
	}
	return e, nil
}

func (s *Service) lesen() map[string]gemerkt {
	m := map[string]gemerkt{}
	if b, err := os.ReadFile(s.Datei); err == nil {
		json.Unmarshal(b, &m) // broken: asked again
	}
	return m
}
