package pages

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/sammlung"
)

// A guest's own playlists in the app's screens (homes ADR 0007 §12): the
// family's change (sammlung.Aenderung), kept with the guest and never in
// anybody's Jellyfin account.

// gastListePro is how many changes of their playlists one guest makes in a burst.
const gastListePro = 60

// eigene are the guest's playlists with the songs they may hear now.
func (g gastFrage) eigene(c gastCover) ([]jellyfin.Playlist, error) {
	ls, err := g.cfg.Gaeste.Listen(g.p.ID)
	out := []jellyfin.Playlist{}
	for _, l := range ls {
		out = append(out, jellyfin.Playlist{ID: l.ID, Name: l.Name, Eigen: true,
			Lieder: slices.DeleteFunc(slices.Clone(l.Lieder), func(id string) bool { return !c.lieder[id] })})
	}
	return out, err
}

func (g gastFrage) playlist(w http.ResponseWriter, r *http.Request) error {
	var in sammlung.Aenderung
	if json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in) != nil {
		return sammlung.ErrWas
	}
	if !g.takt(w, "l "+g.p.ID, gastListePro) {
		return nil
	}
	if err := g.hatLied(r, in.Lieder...); err != nil {
		return err
	}
	if g.cfg.GastMusik == nil || !g.e.Musik.Lieder() {
		return errNichtGast
	}
	id := in.ID
	err := g.cfg.Gaeste.ListenAendern(g.e.ID, g.p.ID, func(ls []gast.EigeneListe) (neu []gast.EigeneListe, err error) {
		neu, id, err = gastListeAendern(ls, in)
		return neu, err
	})
	if errors.Is(err, gast.ErrListe) {
		napi.Fehler(w, http.StatusConflict, g.sp.T("gast.liste.voll"))
		return nil
	}
	if err == nil {
		napi.Sag(w, map[string]any{"id": id})
	}
	return err
}

// gastListeAendern does the change, and says the playlist's id then ("" once it is gone).
func gastListeAendern(ls []gast.EigeneListe, a sammlung.Aenderung) ([]gast.EigeneListe, string, error) {
	name := strings.Join(strings.Fields(a.Name), " ")
	if (a.Was == "neu" || a.Was == "nennen") && !sammlung.GuterName(name) {
		return nil, "", sammlung.ErrName
	}
	if a.Was == "neu" {
		raw := make([]byte, 8)
		rand.Read(raw) // never fails (crypto/rand, Go 1.24)
		l := gast.EigeneListe{ID: "gast-" + hex.EncodeToString(raw), Name: name, Lieder: dazu(nil, a.Lieder)}
		return append(ls, l), l.ID, nil
	}
	i := slices.IndexFunc(ls, func(l gast.EigeneListe) bool { return l.ID == a.ID })
	if i < 0 {
		return nil, "", errNichtGast
	}
	l := &ls[i]
	switch a.Was {
	case "dazu":
		l.Lieder = dazu(l.Lieder, a.Lieder)
	case "raus":
		l.Lieder = slices.DeleteFunc(l.Lieder, func(id string) bool { return id == a.Lied })
	case "schieben":
		von := slices.Index(l.Lieder, a.Lied)
		if von < 0 {
			return nil, "", sammlung.ErrUnbekannt
		}
		l.Lieder = slices.Delete(l.Lieder, von, von+1)
		l.Lieder = slices.Insert(l.Lieder, min(max(a.Nach, 0), len(l.Lieder)), a.Lied)
	case "nennen":
		l.Name = name
	case "weg":
		return slices.Delete(ls, i, i+1), "", nil
	default:
		return nil, "", sammlung.ErrWas
	}
	return ls, l.ID, nil
}

// dazu is ls with each of neu that is not in it yet.
func dazu(ls, neu []string) []string {
	out := slices.Clone(ls)
	if out == nil {
		out = []string{}
	}
	for _, id := range neu {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}
