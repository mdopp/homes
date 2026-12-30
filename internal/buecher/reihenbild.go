package buecher

import (
	"context"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// keinBildLang is how long it is remembered that nobody has a picture of a series.
const keinBildLang = 30 * 24 * time.Hour

// nochmal is how long after a failure it is asked for again.
const nochmal = 10 * time.Minute

// ErrKeinBild is a book or a series that is there, but has no picture; who
// only asks for one hears it as ErrKeinBuch.
var ErrKeinBild error = keinBild{}

type keinBild struct{}

func (keinBild) Error() string        { return "Dazu gibt es kein Bild." }
func (keinBild) Is(target error) bool { return target == ErrKeinBuch }

// Reihenbild is a series' own picture: the one that lies in its folder, else
// the one Aussen has under its name, kept on the box; else its first volume
// with a cover. sicher: it stays so, nothing failed on the way.
func (r *Regal) Reihenbild(ctx context.Context, id string) (raw []byte, sicher bool, err error) {
	x, err := r.Reihe(id)
	if err != nil {
		return nil, false, err
	}
	if raw := r.bildImOrdner(x); raw != nil {
		return raw, true, nil
	}
	raw, sicher = r.bildVonAussen(ctx, x)
	if raw != nil {
		return raw, sicher, nil
	}
	for _, b := range x.Buecher {
		if raw, err := r.Titelbild(b.ID); err == nil {
			return raw, sicher, nil
		}
	}
	return nil, sicher, ErrKeinBild
}

// bildImOrdner is a picture somebody laid beside the volumes: it goes before all others.
func (r *Regal) bildImOrdner(x Reihe) []byte {
	o := path.Dir(x.Buecher[0].Ordner)
	for _, b := range x.Buecher {
		if path.Dir(b.Ordner) != o || o == "." { // the shelf itself is no series' folder
			return nil
		}
	}
	root, err := os.OpenRoot(r.Ordner)
	if err != nil {
		return nil
	}
	defer root.Close()
	for _, name := range []string{"cover", "folder", "reihe"} {
		for _, e := range []string{".jpg", ".jpeg", ".png"} {
			if f, err := root.Open(path.Join(o, name+e)); err == nil {
				defer f.Close()
				raw, _ := io.ReadAll(io.LimitReader(f, hoechstBild))
				return raw
			}
		}
	}
	return nil
}

func (r *Regal) bildVonAussen(ctx context.Context, x Reihe) (raw []byte, sicher bool) {
	if r.Aussen == nil {
		return nil, true
	}
	datei := filepath.Join(filepath.Dir(r.ablage), "reihenbilder", strings.Map(nurKennung, x.ID))
	if i, err := os.Stat(datei); err == nil && (i.Size() > 0 || r.now().Sub(i.ModTime()) < keinBildLang) {
		raw, err := os.ReadFile(datei)
		if err == nil && len(raw) == 0 {
			raw = nil
		}
		return raw, err == nil
	}
	r.mu.Lock()
	warten := r.now().Before(r.spaeter[x.ID])
	r.mu.Unlock()
	if warten {
		return nil, false
	}
	raw, err := r.Aussen(ctx, x.Name)
	if err != nil && !errors.Is(err, ErrKeinBild) {
		protokoll.Printf("homes: buecher: a series' picture: %v", err)
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.spaeter == nil {
			r.spaeter = map[string]time.Time{}
		}
		r.spaeter[x.ID] = r.now().Add(nochmal)
		return nil, false
	}
	if os.MkdirAll(filepath.Dir(datei), 0o700) == nil {
		os.WriteFile(datei, raw, 0o600) // empty: there is none; not kept: asked again
	}
	return raw, true
}

func nurKennung(r rune) rune {
	if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
		return r
	}
	return -1
}
