package gast

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// The playlists a guest makes (owner 2026-12-26, homes ADR 0007 §12): each
// guest's own, in a file of their own beside the invitations, so that a tap
// does not rewrite them. They go with the guest: refused or sent out, or the
// invitation over.

// ListenDatei is their file in HOMES_DATA, by the guest's id.
const ListenDatei = "gaeste-listen.json"

const (
	// EigeneZahl is how many playlists one guest may keep, EigeneLieder how
	// many songs one of them.
	EigeneZahl   = 20
	EigeneLieder = 500
)

// ErrListe is a list or a song too many.
var ErrListe = protokoll.Errorf("gast: too many playlists or songs")

// EigeneListe is one of a guest's playlists: songs by Jellyfin's id.
type EigeneListe struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Lieder []string `json:"lieder"`
}

func (b *Buch) listenPfad() string { return filepath.Join(filepath.Dir(b.Pfad), ListenDatei) }

func (b *Buch) alleListen() (map[string][]EigeneListe, error) {
	return jeGast[EigeneListe](b.listenPfad())
}

// jeGast reads a file of what each guest keeps, by the guest's id.
func jeGast[T any](pfad string) (map[string][]T, error) {
	out := map[string][]T{}
	data, err := os.ReadFile(pfad)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	return out, json.Unmarshal(data, &out)
}

// Listen are the playlists of the guest person.
func (b *Buch) Listen(person string) ([]EigeneListe, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	alle, err := b.alleListen()
	return alle[person], err
}

// ListenAendern lets f change the playlists of person, who must be in on the
// invitation id.
func (b *Buch) ListenAendern(id, person string, f func([]EigeneListe) ([]EigeneListe, error)) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	all, err := b.lesen()
	if err != nil {
		return err
	}
	da := drin(all, b.now())
	if da[person] != id || id == "" {
		return ErrWeg
	}
	alle, err := b.alleListen()
	if err != nil {
		return err
	}
	ls, err := f(alle[person])
	if err != nil {
		return err
	}
	if len(ls) > EigeneZahl || slices.ContainsFunc(ls, func(l EigeneListe) bool { return len(l.Lieder) > EigeneLieder }) {
		return ErrListe
	}
	if alle[person] = ls; len(ls) == 0 {
		delete(alle, person)
	}
	raeumen(alle, da)
	return jsonfile.Save(b.listenPfad(), alle)
}

// listenRaeumen drops what everybody kept who is no longer in. With b.mu held.
func (b *Buch) listenRaeumen(all []Einladung) error {
	da := drin(all, b.now())
	return errors.Join(raeumeDatei[EigeneListe](b.listenPfad(), da), raeumeDatei[string](b.favoritenPfad(), da))
}

func raeumeDatei[T any](pfad string, da map[string]string) error {
	alle, err := jeGast[T](pfad)
	if err != nil || !raeumen(alle, da) {
		return err
	}
	return jsonfile.Save(pfad, alle)
}

// Aufraeumen drops what outlived its guest while nobody changed anything.
func (b *Buch) Aufraeumen() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	all, err := b.lesen()
	if err != nil {
		return err
	}
	return b.listenRaeumen(all)
}

// Pflegen does it now and every so often: an invitation ends by itself too.
func (b *Buch) Pflegen(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if err := b.Aufraeumen(); err != nil {
			protokoll.Printf("homes: gast: what guests kept: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// drin is who is in, and on which invitation.
func drin(all []Einladung, now time.Time) map[string]string {
	da := map[string]string{}
	for _, e := range all {
		for _, p := range e.Leute {
			if e.Gilt(now) && !p.Ja.IsZero() && p.Raus.IsZero() {
				da[p.ID] = e.ID
			}
		}
	}
	return da
}

func raeumen[T any](alle map[string][]T, da map[string]string) (weg bool) {
	for p := range alle {
		if da[p] == "" {
			delete(alle, p)
			weg = true
		}
	}
	return weg
}
