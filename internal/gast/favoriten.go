package gast

import (
	"path/filepath"
	"slices"

	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/jsonfile"
)

// FavoritenDatei is what each guest put on their start themself (owner
// 2026-12-27: „Warum kann ich keine Favoriten markieren?“, homes ADR 0007
// §14), by the guest's id: entity ids in the guest's order. It goes with the
// guest as the playlists do.
const FavoritenDatei = "gaeste-favoriten.json"

func (b *Buch) favoritenPfad() string { return filepath.Join(filepath.Dir(b.Pfad), FavoritenDatei) }

// Favoriten are person's own; false: never changed any, so the inviter's hold.
func (b *Buch) Favoriten(person string) ([]string, bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	alle, err := jeGast[string](b.favoritenPfad())
	ids, ok := alle[person]
	return ids, ok, err
}

// FavoritSetzen puts thing at the end of person's favourites or takes it off;
// anfang is what the start showed before the first change. person must be in on
// the invitation id.
func (b *Buch) FavoritSetzen(id, person, thing string, an bool, anfang []string) error {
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
	alle, err := jeGast[string](b.favoritenPfad())
	if err != nil {
		return err
	}
	ids, ok := alle[person]
	if !ok {
		ids = slices.Clone(anfang)
	}
	ids = slices.DeleteFunc(ids, func(x string) bool { return !an && x == thing })
	if an && !slices.Contains(ids, thing) {
		if len(ids) >= favoriten.MaxPerPerson {
			return favoriten.ErrFull
		}
		ids = append(ids, thing)
	}
	alle[person] = append([]string{}, ids...) // none is a choice too, never null
	raeumen(alle, da)
	return jsonfile.Save(b.favoritenPfad(), alle)
}
