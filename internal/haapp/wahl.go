package haapp

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path"
	"slices"
	"sync"
)

// Wahl is what the household lets every display show, chosen in the panel.
type Wahl struct {
	Einkaufsliste string   `json:"einkaufsliste"` // a list of Home Assistant, todo.…; "": the first
	Kalender      []string `json:"kalender"`      // calendars, calendar.…; none: no dates
}

// Speicher keeps the choice; the nil one holds the empty choice.
type Speicher struct {
	datei string
	mu    sync.Mutex
	w     Wahl
}

// Oeffnen reads the choice from dir; none made yet is the empty one.
func Oeffnen(dir string) (*Speicher, error) {
	s := &Speicher{datei: path.Join(dir, "ha-wahl.json")}
	b, err := os.ReadFile(s.datei)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &s.w)
	}
	return s, err
}

// Wahl is the choice now.
func (s *Speicher) Wahl() Wahl {
	if s == nil {
		return Wahl{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return Wahl{s.w.Einkaufsliste, slices.Clone(s.w.Kalender)}
}

// Setzen makes w the choice, on the disk before in here.
func (s *Speicher) Setzen(w Wahl) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := json.Marshal(w)
	if err != nil {
		return err
	}
	if err = os.WriteFile(s.datei+".neu", b, 0o600); err != nil {
		return err
	}
	if err = os.Rename(s.datei+".neu", s.datei); err == nil {
		s.w = w
	}
	return err
}
