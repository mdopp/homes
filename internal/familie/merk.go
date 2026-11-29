package familie

import (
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
	Nein    [][2]string          `json:"nein,omitempty"`
	Spaeter map[string]time.Time `json:"spaeter,omitempty"`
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
	f.mu.Lock()
	defer f.mu.Unlock()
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
	f.mu.Lock()
	defer f.mu.Unlock()
	m := f.merkLesen(person)
	fn(&m)
	if err := os.MkdirAll(filepath.Dir(f.datei(person)), 0o700); err != nil {
		return err
	}
	return jsonfile.Save(f.datei(person), m)
}
