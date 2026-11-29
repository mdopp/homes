package familie

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/mdopp/homes/internal/jsonfile"
)

// spaeterFuer is how long „Später“ puts a question away.
const spaeterFuer = 7 * 24 * time.Hour

// merk is what person decided that is no card (HOMES_DATA/familie/<person>.json,
// ADR 0005 §5): the pairs she said are two people, by her familie card's
// UID (FrageIch for her own) and the other card's key, and the questions
// put off, until when.
type merk struct {
	Nein       [][2]string          `json:"nein,omitempty"`
	Spaeter    map[string]time.Time `json:"spaeter,omitempty"`
	WeissNicht [][2]string          `json:"weissnicht,omitempty"` // pairs of keys she does not know the relation of (the sheet)
}

// paarSchluessel is a pair of keys in one order.
func paarSchluessel(a, b string) [2]string { return [2]string{min(a, b), max(a, b)} }

// WeissNicht keeps that person does not know how x and y stand (the
// sheet's „Weiß ich nicht“; y "" is she): never asked about again.
func (f *Familie) WeissNicht(ctx context.Context, person, email, x, y string) error {
	y, err := f.oderIch(ctx, person, email, y)
	if err != nil {
		return err
	}
	return f.merken(person, func(m *merk) {
		if p := paarSchluessel(x, y); !slices.Contains(m.WeissNicht, p) {
			m.WeissNicht = append(m.WeissNicht, p)
		}
	})
}

// PaarSpaeter puts the pair x, y off for a week (the sheet's „Später“; y "" is she).
func (f *Familie) PaarSpaeter(ctx context.Context, person, email, x, y string) error {
	y, err := f.oderIch(ctx, person, email, y)
	if err != nil {
		return err
	}
	p := paarSchluessel(x, y)
	return f.merken(person, func(m *merk) { m.spaeterSetzen("paar:"+p[0]+"|"+p[1], f.now()) })
}

// Gesagt is what person said about the pair x, y that is no relation:
// „weissnicht“, „spaeter“ (while it holds), or "".
func (f *Familie) Gesagt(person, x, y string) string {
	m, p := f.merk(person), paarSchluessel(x, y)
	switch {
	case slices.Contains(m.WeissNicht, p):
		return "weissnicht"
	case m.spaeter("paar:"+p[0]+"|"+p[1], f.now()):
		return "spaeter"
	}
	return ""
}

// nein: she said uid and key are two people.
func (m merk) nein(uid, key string) bool { return slices.Contains(m.Nein, [2]string{uid, key}) }

// spaeter: the question id is put off at now.
func (m merk) spaeter(id string, now time.Time) bool { return now.Before(m.Spaeter[id]) }

// spaeterSetzen puts the question id off from now, and forgets the ones due.
func (m *merk) spaeterSetzen(id string, now time.Time) {
	for k, bis := range m.Spaeter {
		if !now.Before(bis) {
			delete(m.Spaeter, k)
		}
	}
	if m.Spaeter == nil {
		m.Spaeter = map[string]time.Time{}
	}
	m.Spaeter[id] = now.Add(spaeterFuer)
}

// merk is person's decisions; none for a file not there or unreadable.
func (f *Familie) merk(person string) merk {
	dateiMu.Lock()
	defer dateiMu.Unlock()
	return f.merkLesen(person)
}

func (f *Familie) merkLesen(person string) merk {
	var m merk
	if b, err := os.ReadFile(f.datei(person)); err == nil {
		json.Unmarshal(b, &m)
	}
	return m
}

// merken changes person's decisions with fn and keeps them.
func (f *Familie) merken(person string, fn func(*merk)) error {
	if _, err := f.home(person); err != nil {
		return err
	}
	dateiMu.Lock()
	defer dateiMu.Unlock()
	m := f.merkLesen(person)
	fn(&m)
	if err := os.MkdirAll(filepath.Dir(f.datei(person)), 0o700); err != nil {
		return err
	}
	return jsonfile.Save(f.datei(person), m)
}

// oderIch is y, or for "" her own node.
func (f *Familie) oderIch(ctx context.Context, person, email, y string) (string, error) {
	if y != "" {
		return y, nil
	}
	bm, err := f.Lesen(ctx, person, email)
	if err == nil && bm.Ich == "" {
		err = ErrWer
	}
	return bm.Ich, err
}
