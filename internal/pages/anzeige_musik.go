package pages

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/kinderbild"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/protokoll"
)

// What plays in a display's room, and the buttons for it (owner 2026-12-29).
// Another room's music is only told: nobody in the kitchen switches the living
// room's off.

const (
	anzeigeCoverPfad = AnzeigePfad + "/cover"
	musikStufe       = 0.05
)

// laeuft is what plays in this room, else the first that plays anywhere.
func (out *azAntwort) laeuft(ctx context.Context, cfg StartConfig, raum string) (err error) {
	out.Laeuft, err = anzeigeLaeuft(ctx, cfg, raum)
	return err
}

func anzeigeLaeuft(ctx context.Context, cfg StartConfig, raum string) (*azLaeuft, error) {
	if cfg.GastMusik == nil || cfg.GastMusik.Boxen == nil {
		return nil, nil
	}
	alle, err := cfg.GastMusik.Boxen.Raeume(ctx)
	if err != nil || len(alle) == 0 {
		return nil, err
	}
	reg, _ := cfg.HA.CachedRegistry(ctx)
	i := slices.IndexFunc(alle, func(b player.Raum) bool { return raum != "" && reg.Rooms[b.ID] == raum })
	b := alle[max(0, i)]
	out := &azLaeuft{Raum: cmp.Or(reg.Rooms[b.ID], b.Name), Titel: b.Titel, Von: b.Von, Spielt: b.Spielt, Hier: i >= 0, dort: b}
	if out.Hier {
		h := sha256.Sum256([]byte(b.Spieler + "\n" + b.Titel + "\n" + b.Von))
		out.Vor, out.Laut, out.Bild = b.Liste, b.Laut != nil, hex.EncodeToString(h[:6])
	}
	return out, nil
}

// musikTat does was to what plays in the display's own room.
func musikTat(ctx context.Context, cfg StartConfig, raum, was string) error {
	l, err := anzeigeLaeuft(ctx, cfg, raum)
	if err != nil {
		return err
	}
	if l == nil || !l.Hier {
		return player.ErrNichts
	}
	wert := 0.0
	switch was {
	case "pause", "weiter", "vor", "zurueck":
	case "lauter", "leiser":
		if l.dort.Laut == nil {
			return player.ErrBefehl
		}
		wert = *l.dort.Laut + map[string]float64{"lauter": musikStufe, "leiser": -musikStufe}[was]
		was, wert = "laut", min(max(wert, 0), 1)
	default:
		return anzeige.ErrWeg
	}
	_, err = cfg.GastMusik.Boxen.RaumSteuern(ctx, l.dort.ID, was, wert)
	return err
}

// raumCovers keeps the last covers, each by what plays.
type raumCovers struct {
	mu   sync.Mutex
	roh  map[string][]byte // empty: it has none
	bild map[string]image.Image
}

func (c *raumCovers) holen(ctx context.Context, cfg StartConfig, l *azLaeuft) ([]byte, image.Image) {
	c.mu.Lock()
	raw, da := c.roh[l.Bild]
	m := c.bild[l.Bild]
	c.mu.Unlock()
	if da {
		return raw, m
	}
	ctx, ende := context.WithTimeout(ctx, 4*time.Second)
	defer ende()
	raw, _, err := cfg.HA.Cover(ctx, l.dort.Spieler)
	if err != nil {
		if !errors.Is(err, ha.ErrNotFound) { // asked again next time
			protokoll.Printf("homes: anzeige: a cover: %v", err)
			return nil, nil
		}
		raw = nil
	}
	if m = kinderKlein(raw); m == nil {
		raw = nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.roh) >= 12 || c.roh == nil {
		c.roh, c.bild = map[string][]byte{}, map[string]image.Image{}
	}
	c.roh[l.Bild], c.bild[l.Bild] = raw, m
	return raw, m
}

// sagen answers with the cover of what plays in the room.
func (c *raumCovers) sagen(w http.ResponseWriter, r *http.Request, cfg StartConfig, raum string) {
	l, err := anzeigeLaeuft(r.Context(), cfg, raum)
	if err != nil {
		azNein(w, err)
		return
	}
	var raw []byte
	if l != nil && l.Hier {
		raw, _ = c.holen(r.Context(), cfg, l)
	}
	if len(raw) == 0 {
		azFehler(w, http.StatusNotFound, saysAnzeigeNein)
		return
	}
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(raw))
}

// musik is what the picture shows of it; nil where nothing plays in the room.
func (c *raumCovers) musik(ctx context.Context, cfg StartConfig, l *azLaeuft) *kinderbild.RaumMusik {
	if l == nil || !l.Hier {
		return nil
	}
	_, m := c.holen(ctx, cfg, l)
	return &kinderbild.RaumMusik{Titel: l.Titel, Von: l.Von, Bild: m, Spielt: l.Spielt, Vor: l.Vor, Laut: l.Laut}
}

// musikWort is the order behind a sign of the picture.
var musikWort = map[string]string{kinderbild.Pause: "pause", kinderbild.Weiter: "weiter", kinderbild.Vorige: "zurueck", kinderbild.Naechste: "vor",
	kinderbild.Lauter: "lauter", kinderbild.Leiser: "leiser"}
