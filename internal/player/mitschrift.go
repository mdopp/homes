package player

import (
	"context"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// Mitschrift keeps a person's place while a speaker plays for them (owner
// 2026-12-29: the children's room belongs to a person „die überall diesen
// Stand hat“): the speaker begins where they stopped, on whatever they heard
// it, and says every few seconds how far it is. It runs here, because a display
// is nobody's phone and a phone sleeps. In memory: when Homes starts anew, what
// was heard until then is kept, and the rest of that evening is not.
type Mitschrift struct {
	Boxen   *Lautsprecher
	Stellen *Service
	Takt    time.Duration // the tests'; 0: mitschriftTakt

	mu   sync.Mutex
	halt map[string]context.CancelFunc // by speaker
}

// NeueMitschrift is nil without speakers or without places to keep.
func NeueMitschrift(boxen *Lautsprecher, stellen *Service) *Mitschrift {
	if boxen == nil || stellen == nil {
		return nil
	}
	return &Mitschrift{Boxen: boxen, Stellen: stellen}
}

const (
	mitschriftTakt = 15 * time.Second
	mitschriftRest = 20.0 // seconds: this near its end it was heard, as the app has it
	mitschriftFehl = 20   // so many times without an answer, and it is given up
)

// Ab is where person goes on in what st names: 0 when it is new or was heard to its end.
func (m *Mitschrift) Ab(person string, st Stelle) float64 {
	alle, err := m.Stellen.stellen(person)
	if err != nil {
		protokoll.Printf("homes: hoeren: the places: %v", err)
	}
	for _, x := range alle {
		if x.gleiche(st) && !x.Fertig {
			return x.Sekunden
		}
	}
	return 0
}

// Zuletzt is the episode of feed person is in the middle of; "": none.
func (m *Mitschrift) Zuletzt(person, feed string) string {
	alle, _ := m.Stellen.Folgen(person)
	for _, x := range alle { // the last heard first
		if x.Feed == feed {
			if x.Fertig {
				return ""
			}
			return x.Folge
		}
	}
	return ""
}

// Spielen plays adresse for person from their place in it, and keeps it.
func (m *Mitschrift) Spielen(ctx context.Context, box, adresse string, worte Worte, person string, st Stelle) error {
	sprung, _, err := m.Boxen.Spielen(ctx, box, adresse, m.Ab(person, st), worte)
	if err == nil && sprung != SprungNein { // from the start though it should not: their place stays
		m.Folgen(ctx, box, adresse, person, st)
	}
	return err
}

// Folgen keeps person's place from now on, until the speaker plays something else.
func (m *Mitschrift) Folgen(ctx context.Context, box, adresse, person string, st Stelle) {
	ctx, ende := context.WithCancel(context.WithoutCancel(ctx))
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.halt == nil {
		m.halt = map[string]context.CancelFunc{}
	}
	if vorher := m.halt[box]; vorher != nil {
		vorher()
	}
	m.halt[box] = ende
	go func() {
		defer ende()
		m.folgen(ctx, box, adresse, person, st)
	}()
}

func (m *Mitschrift) folgen(ctx context.Context, box, adresse, person string, st Stelle) {
	takt, fehlt, ruht := m.Takt, 0, time.Time{}
	if takt == 0 {
		takt = mitschriftTakt
	}
	st.Am = 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(takt):
		}
		d, _, err := m.Boxen.Steuern(ctx, box, adresse, "stand", 0)
		if err != nil {
			if fehlt++; fehlt >= mitschriftFehl {
				return
			}
			continue
		}
		fehlt = 0
		if !d.Da {
			if st.Am > 0 && st.Dauer > 0 && st.Dauer-st.Sekunden < mitschriftRest+takt.Seconds() {
				st.Sekunden, st.Fertig = st.Dauer, true
				m.merken(person, st)
			}
			return
		}
		if d.Spielt {
			ruht = time.Time{}
		} else if ruht.IsZero() {
			ruht = time.Now()
		} else if time.Since(ruht) > pausiertBis {
			return
		}
		if d.Sekunden == nil || *d.Sekunden == st.Sekunden {
			continue
		}
		st.Sekunden = *d.Sekunden
		if st.Dauer == 0 {
			st.Dauer = d.dauer
		}
		m.merken(person, st)
		st.Am = 1 // it was kept once
	}
}

func (m *Mitschrift) merken(person string, st Stelle) {
	st.Am = time.Now().UnixMilli()
	if _, err := m.Stellen.Merken(person, st); err != nil {
		protokoll.Printf("homes: hoeren: a speaker's place: %v", err)
	}
}
