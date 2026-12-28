package einkauf

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// The app's changes to the lists (owner 2026-12-24: „Einkaufsliste bitte
// auch!“; in the shop the net is often bad): made on the phone, sent when
// there is a net, in order, and sent again until Homes answered. So each may
// arrive twice, and is done once: the phone names it (ID), Homes keeps the
// names of what is done, and a new line's UID is the phone's too. Two phones
// at one line: what reaches Homes last holds, and a line deleted stays so.

// What a change does.
const (
	Dazu  = "dazu"  // a new line Zeile with Text
	Haken = "haken" // Zeile ticked off
	Offen = "offen" // Zeile open again
	Weg   = "weg"   // Zeile deleted
)

// Aenderung is one change a phone made.
type Aenderung struct {
	ID    string `json:"id"`
	Liste string `json:"liste"`
	Was   string `json:"was"`
	Zeile string `json:"zeile"`
	Text  string `json:"text"`
	// Herkunft is where a line taken back came from (the recipes), as it was.
	Herkunft string `json:"herkunft"`
}

// ErrListeWeg and ErrUnklar are why a change is refused for good; any other
// error is worth another try.
var (
	ErrListeWeg = protokoll.Errorf("Liste: gibt es nicht")
	ErrUnklar   = protokoll.Errorf("Liste: keine Änderung")
)

var (
	reKennung = regexp.MustCompile(`^[A-Za-z0-9-]{8,80}$`)      // a change's name, and a new line's UID (part of its address)
	reZeile   = regexp.MustCompile(`^[^\x00-\x1f\x7f]{1,255}$`) // a line there already: any UID a phone app made
)

// TextMax is the longest line the app may write, herkunftMax its origin.
const (
	TextMax     = 200
	herkunftMax = 2000
)

// Nachtragen does one change of person's, unless it was done before.
func (l *Liste) Nachtragen(ctx context.Context, person string, a Aenderung) error {
	ref, ok := caldav.ParseListRef(a.Liste)
	text := strings.Join(strings.Fields(a.Text), " ")
	switch {
	case !reKennung.MatchString(a.ID), !reZeile.MatchString(a.Zeile),
		a.Was == Dazu && (!reKennung.MatchString(a.Zeile) || text == "" || len([]rune(text)) > TextMax || len(a.Herkunft) > herkunftMax):
		return ErrUnklar
	case !ok || (ref.Personal() && ref.Person != person):
		return ErrListeWeg
	}
	l.getan.mu.Lock() // the same change twice at once: the second waits, and finds it done
	defer l.getan.mu.Unlock()
	if l.getan.schon(a.ID) {
		return nil
	}
	if err := l.Andere(ref).eine(ctx, a, text); err != nil {
		return err
	}
	l.getan.merken(a.ID)
	return nil
}

// eine does the change; a line gone meanwhile stays gone.
func (l *Liste) eine(ctx context.Context, a Aenderung, text string) error {
	var err error
	switch a.Was {
	case Dazu:
		err = l.retry(ctx, func([]caldav.Item) error {
			return l.DAV.AddItemAs(ctx, l.Ref, a.Zeile, text, strings.TrimSpace(a.Herkunft))
		})
		var st *caldav.ErrStatus
		if errors.As(err, &st) && (st.Code == 404 || st.Code == 409) { // Radicale: no such list to put it in
			return ErrListeWeg
		}
		if errors.Is(err, caldav.ErrItemExists) {
			return nil
		}
	case Haken, Offen:
		err = l.Haken(ctx, a.Zeile, a.Was == Haken)
	case Weg:
		_, err = l.weg(ctx, func(it caldav.Item) bool { return it.UID == a.Zeile })
	default:
		return ErrUnklar
	}
	if errors.Is(err, ErrNoLine) {
		return nil
	}
	return err
}

// MitZeilen is a list and its lines.
type MitZeilen struct {
	caldav.List
	Zeilen []caldav.Item
}

// Alle are the household's lists, Einkauf first, and person's own, each with
// its lines: what a phone keeps to have them without a net.
func (l *Liste) Alle(ctx context.Context, person string) ([]MitZeilen, error) {
	lists, err := l.DAV.Lists(ctx, person)
	if err != nil {
		return nil, err
	}
	if len(lists) == 0 || lists[0].Ref != caldav.Einkauf { // not made yet
		lists = append([]caldav.List{{Ref: caldav.Einkauf, Name: Name}}, lists...)
	}
	out, errs := make([]MitZeilen, len(lists)), make([]error, len(lists))
	var wg sync.WaitGroup
	for i, x := range lists {
		wg.Go(func() {
			out[i].List = x
			out[i].Zeilen, errs[i] = l.Andere(x.Ref).Lesen(ctx)
		})
	}
	wg.Wait()
	return out, errors.Join(errs...)
}

// Merken keeps the names of the changes done in dir (HOMES_DATA), so one is
// not done twice over a restart either.
func (l *Liste) Merken(dir string) {
	l.frueher.laden(dir)
	g := l.getan
	g.path = filepath.Join(dir, "einkauf-getan.json")
	if b, err := os.ReadFile(g.path); err == nil {
		json.Unmarshal(b, &g.am)
	}
}

// getanFrist is how long a change's name is kept: longer than a phone lies
// in a drawer with an answer it never got.
const getanFrist = 90 * 24 * time.Hour

// getan are the changes done, by name, each with when (Unix time).
type getan struct {
	mu   sync.Mutex
	path string // "": in memory only
	am   map[string]int64
}

func (g *getan) schon(id string) bool { return g.am[id] != 0 }

func (g *getan) merken(id string) {
	now := time.Now()
	if g.am == nil {
		g.am = map[string]int64{}
	}
	for k, t := range g.am {
		if now.Sub(time.Unix(t, 0)) > getanFrist {
			delete(g.am, k)
		}
	}
	g.am[id] = now.Unix()
	if g.path == "" {
		return
	}
	if err := jsonfile.Save(g.path, g.am); err != nil {
		protokoll.Printf("homes: einkauf: keeping what is done: %v", err)
	}
}
