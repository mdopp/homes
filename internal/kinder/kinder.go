// Package kinder keeps who of the household is a child in Homes, and which
// rooms the child switches (homes ADR 0015, owner 2027-01-02: „Kind passt
// erst einmal so“).
package kinder

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// Buch is the list in its file, by login. A file that cannot be read says so
// for everybody: a limit forgotten would be a door open.
type Buch struct {
	datei  string
	mu     sync.Mutex
	l      map[string][]string // login → the rooms, by Home Assistant's names
	kaputt error
}

// In reads the list from dir.
func In(dir string) *Buch {
	b := &Buch{datei: path.Join(dir, "kinder.json"), l: map[string][]string{}}
	roh, err := os.ReadFile(b.datei)
	if err == nil {
		err = json.Unmarshal(roh, &b.l)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		b.kaputt = protokoll.Errorf("kinder: reading the list: %w", err)
	}
	if b.l == nil {
		b.l = map[string][]string{}
	}
	return b
}

// Wer says whether login is a child, and its rooms.
func (b *Buch) Wer(login string) (raeume []string, kind bool, err error) {
	if b == nil {
		return nil, false, nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.kaputt != nil {
		return nil, false, b.kaputt
	}
	raeume, kind = b.l[strings.ToLower(login)]
	return slices.Clone(raeume), kind, nil
}

// Ist says whether login is a child, as far as the list can be read.
func (b *Buch) Ist(login string) bool {
	_, kind, _ := b.Wer(login)
	return kind
}

// Setzen makes login a child with these rooms, or the family's again.
func (b *Buch) Setzen(login string, kind bool, raeume []string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.kaputt != nil {
		return b.kaputt
	}
	neu := map[string][]string{}
	for k, v := range b.l {
		neu[k] = v
	}
	delete(neu, strings.ToLower(login))
	if kind {
		r := append([]string{}, raeume...)
		slices.Sort(r)
		neu[strings.ToLower(login)] = slices.Compact(r)
	}
	err := jsonfile.Save(b.datei, neu)
	if err == nil {
		b.l = neu
	}
	return err
}
