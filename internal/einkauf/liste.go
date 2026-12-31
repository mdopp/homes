package einkauf

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/protokoll"
)

// Name is the list's name on the phones.
const Name = "Einkauf"

// Ablage is where the lists are: Radicale, or Home Assistant (homeassistant.go).
type Ablage interface {
	EnsureList(ctx context.Context, r caldav.ListRef, name string) error
	MakeList(ctx context.Context, person, slug, name string) (caldav.ListRef, error)
	DeleteList(ctx context.Context, r caldav.ListRef) error
	ListAbzug(ctx context.Context, r caldav.ListRef) (caldav.Abzug, error)
	ListZurueck(ctx context.Context, r caldav.ListRef, a caldav.Abzug) error
	Lists(ctx context.Context, person string) ([]caldav.List, error)
	ListItems(ctx context.Context, r caldav.ListRef) ([]caldav.Item, error)
	AddItem(ctx context.Context, r caldav.ListRef, summary, herkunft string) (string, error)
	AddItemAs(ctx context.Context, r caldav.ListRef, uid, summary, herkunft string) error
	UpdateItem(ctx context.Context, it caldav.Item) error
	DeleteItem(ctx context.Context, it caldav.Item) error
}

// Liste is one list in Radicale: the household's shopping list, or
// another (haus#119) through Andere.
type Liste struct {
	DAV Ablage
	Ref caldav.ListRef
	// Changed is told after every change Homes makes, with the list (the
	// pages' live stream); nil: nobody listens.
	Changed func(caldav.ListRef)

	mu    *sync.Mutex
	getan *getan // the app's changes done already (nachtrag.go)
	// what was ticked off before (gesprochen.go)
	frueher *frueher
}

// Open is the household's shopping list on c.
func Open(c Ablage) *Liste {
	return &Liste{DAV: c, Ref: caldav.Einkauf, mu: &sync.Mutex{}, getan: &getan{}, frueher: &frueher{}}
}

// Andere is another list on the same Radicale, told the same way.
func (l *Liste) Andere(r caldav.ListRef) *Liste {
	return &Liste{DAV: l.DAV, Ref: r, Changed: l.Changed, mu: l.mu, getan: l.getan, frueher: l.frueher}
}

// Ensure makes the list when it is not there yet (at start, so a phone
// can take it before the first line).
func (l *Liste) Ensure(ctx context.Context) error {
	return l.DAV.EnsureList(ctx, l.Ref, Name)
}

// Lesen is the list: the open lines first, the ticked-off ones after.
func (l *Liste) Lesen(ctx context.Context) ([]caldav.Item, error) {
	return l.DAV.ListItems(ctx, l.Ref)
}

// Ergebnis is what adding did: lines new, lines added to.
type Ergebnis struct {
	Neu, Addiert int
}

// tries is how often a write is tried again after a phone changed the list
// in between.
const tries = 3

// retry runs fn on a fresh read until it does not meet a line changed in
// between, at most tries times.
func (l *Liste) retry(ctx context.Context, fn func([]caldav.Item) error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	var err error
	for range tries {
		var items []caldav.Item
		if items, err = l.Lesen(ctx); err != nil {
			return err
		}
		if err = fn(items); !errors.Is(err, caldav.ErrChanged) {
			break
		}
	}
	if l.Changed != nil {
		l.Changed(l.Ref)
	}
	return err
}

// Dazu puts lines on the list: one the same as an open line (same thing,
// same kind of unit) is added to it, its origin with it; any other is a
// new line. Lines among themselves are added up first.
func (l *Liste) Dazu(ctx context.Context, zeilen []Zeile) (Ergebnis, error) {
	zeilen = Merge(zeilen)
	var res Ergebnis
	done := 0 // the lines written already, when a retry reads again
	err := l.retry(ctx, func(items []caldav.Item) error {
		for ; done < len(zeilen); done++ {
			z := zeilen[done]
			merged := false
			for _, it := range items {
				if it.Done {
					continue
				}
				sum, ok := Add(Parse(it.Summary), z.Posten)
				if !ok {
					continue
				}
				it.Summary = sum.String()
				it.Herkunft = herkunft(union(herkunftOf(it.Herkunft), z.Herkunft))
				if err := l.DAV.UpdateItem(ctx, it); err != nil {
					return err
				}
				res.Addiert++
				merged = true
				break
			}
			if !merged {
				if _, err := l.DAV.AddItem(ctx, l.Ref, z.Text(), herkunft(z.Herkunft)); err != nil {
					return err
				}
				res.Neu++
			}
		}
		return nil
	})
	return res, err
}

// ErrNoLine is a line that is not on the list (any more).
var ErrNoLine = protokoll.Errorf("Diese Zeile steht nicht mehr auf der Liste.")

// Haken ticks the line off, or back on.
func (l *Liste) Haken(ctx context.Context, uid string, done bool) error {
	return l.retry(ctx, func(items []caldav.Item) error {
		for _, it := range items {
			if it.UID != uid {
				continue
			}
			if it.Done == done {
				return nil
			}
			it.Done = done
			if err := l.DAV.UpdateItem(ctx, it); err != nil {
				return err
			}
			if done {
				l.frueher.merken(l.Ref, it.Summary, time.Now())
			}
			return nil
		}
		return ErrNoLine
	})
}

// Aufraeumen removes the ticked-off lines; it says how many.
func (l *Liste) Aufraeumen(ctx context.Context) (int, error) {
	return l.weg(ctx, func(it caldav.Item) bool { return it.Done })
}

// weg removes the lines that go; it says how many.
func (l *Liste) weg(ctx context.Context, geht func(caldav.Item) bool) (int, error) {
	n := 0
	err := l.retry(ctx, func(items []caldav.Item) error {
		for _, it := range items {
			if !geht(it) {
				continue
			}
			if err := l.DAV.DeleteItem(ctx, it); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}
