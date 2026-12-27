package podcasts

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// Takt is how often the feeds are read for new episodes.
const Takt = time.Hour

// hoechstens is how many new episodes of one podcast are told at a time:
// some publish a whole season at once.
const hoechstens = 3

// Stimme is the file in the share's radio folder the voice reads („Spiele
// den Podcast …“, laib's home-assistant-sender.py): each podcast and the
// address of its newest episode. Hidden: no list of stations is there.
const Stimme = ".podcasts.json"

// Nachricht is one person to tell of one new episode.
type Nachricht struct {
	Person, Text string
}

// Neue reads the feeds: the episodes published since the last look, each to
// tell its podcast's subscribers, and the voice's file made anew. A podcast
// looked at for the first time tells nothing. A feed that does not answer
// waits for the next look.
func (s *Service) Neue(ctx context.Context) ([]Nachricht, error) {
	s.mu.Lock()
	st, err := s.load()
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	_, _ = s.alle(ctx, st.Abos, 0) // said there
	s.mu.Lock()
	defer s.mu.Unlock()
	if st, err = s.load(); err != nil { // somebody may have subscribed meanwhile
		return nil, err
	}
	jetzt := time.Now()
	var out []Nachricht
	for i, a := range st.Abos {
		k := s.letzter(a.Feed)
		var neu []Folge
		bis := a.Bis
		for _, f := range k.folgen {
			if f.Am.After(jetzt) || !f.Am.After(a.Bis) { // announced ahead, or known
				continue
			}
			neu = append(neu, f)
			if f.Am.After(bis) {
				bis = f.Am
			}
		}
		st.Abos[i].Bis = bis
		if a.Bis.IsZero() {
			if len(k.folgen) > 0 && bis.IsZero() {
				st.Abos[i].Bis = jetzt // a feed without dates
			}
			continue
		}
		neu = neu[:min(hoechstens, len(neu))]
		slices.Reverse(neu) // the oldest first, as they came
		for _, f := range neu {
			for _, p := range a.Personen {
				out = append(out, Nachricht{Person: p, Text: told(f)})
			}
		}
	}
	if err := s.sagen(ctx, st.Abos); err != nil {
		protokoll.Printf("homes: podcasts: the voice's list: %v", err)
	}
	return out, s.save(st)
}

// letzter is the podcast as it was read last.
func (s *Service) letzter(feed string) kanal {
	s.feedsMu.Lock()
	defer s.feedsMu.Unlock()
	return s.feeds[feed].k
}

type gesprochen struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// sagen writes the voice's file when it differs; s.mu is held. A podcast
// whose feed was not read keeps its line, one nobody has any more goes.
func (s *Service) sagen(ctx context.Context, abos []Abo) error {
	if s.Stimme == "" {
		return nil
	}
	alt, _ := os.ReadFile(s.Stimme)
	var war []gesprochen
	_ = json.Unmarshal(alt, &war)
	liste := []gesprochen{}
	for _, a := range abos {
		z := gesprochen{Name: a.Title}
		if i := slices.IndexFunc(war, func(w gesprochen) bool { return w.Name == a.Title }); i >= 0 {
			z = war[i]
		}
		for _, f := range s.letzter(a.Feed).folgen {
			if !f.Am.After(time.Now()) {
				if f.Klang != z.URL && s.Fetch.Oeffentlich(ctx, f.Klang) == nil { // a speaker fetches it: never an address of the house
					z.URL = f.Klang
				}
				break
			}
		}
		if z.URL != "" {
			liste = append(liste, z)
		}
	}
	slices.SortFunc(liste, func(a, b gesprochen) int { return strings.Compare(a.Name, b.Name) })
	neu, err := json.MarshalIndent(liste, "", " ")
	if err != nil || bytes.Equal(neu, alt) {
		return err
	}
	if err := os.WriteFile(s.Stimme+".neu", neu, 0o664); err != nil {
		return err
	}
	return os.Rename(s.Stimme+".neu", s.Stimme)
}

// told is a new episode in a line or two: the podcast, the title, the
// first sentence of what it is about.
func told(f Folge) string {
	t := "Neue Folge von „" + f.Podcast + "“: " + f.Titel
	if d := firstSentence(plain(f.Text)); d != "" {
		t += "\n" + d
	}
	return t
}
