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
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/kinderbild"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/radio"
)

// What plays in a display's room, and the buttons for it (owner 2026-12-29).
// Another room's music is only told: nobody in the kitchen switches the living
// room's off.

const (
	anzeigeCoverPfad  = AnzeigePfad + "/cover"
	anzeigeHoerenPfad = AnzeigePfad + "/hoeren"
	spielenNein       = 30 * time.Second // that it did not begin stays to be read
	musikStufe        = 0.05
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
	if s, da := cfg.GastMusik.begonnen(raum); da {
		l := &azLaeuft{Raum: raum, Titel: s.titel, Von: "Startet …", Spielt: true, Hier: true, Wartet: true}
		if s.nein {
			l.Von, l.Spielt = "Das geht gerade nicht. Versuch es noch einmal.", false
		}
		return l, nil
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
	if l == nil || !l.Hier || l.Wartet {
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
	if l != nil && l.Hier && !l.Wartet {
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
	if l.Wartet {
		return &kinderbild.RaumMusik{Titel: l.Titel, Von: l.Von, Spielt: l.Spielt, Wartet: true}
	}
	_, m := c.holen(ctx, cfg, l)
	return &kinderbild.RaumMusik{Titel: l.Titel, Von: l.Von, Bild: m, Spielt: l.Spielt, Vor: l.Vor, Laut: l.Laut}
}

// musikWort is the order behind a sign of the picture.
var musikWort = map[string]string{kinderbild.Pause: "pause", kinderbild.Weiter: "weiter", kinderbild.Vorige: "zurueck", kinderbild.Naechste: "vor",
	kinderbild.Lauter: "lauter", kinderbild.Leiser: "leiser"}

// --- what there is to hear ---

// azHoeren is what the room's speaker can be given: the household's stations. A
// display in a shared room is nobody's (owner 2026-12-29): nobody's playlists,
// and no audiobook, whose place would be somebody's. A child's player has its own.
type azHoeren struct {
	Box    string   `json:"box"` // the speaker's name; "": the room has none
	Sender []azDing `json:"sender"`
	Stumm  []string `json:"stumm,omitempty"` // boxen, sender: not reached, never shown as none
}

type raumBeginn struct {
	titel string
	seit  time.Time
	nein  bool
}

func (m *GastMusik) begonnen(raum string) (raumBeginn, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, da := m.beginnt[raum]
	return s, da && (!s.nein || time.Since(s.seit) < spielenNein)
}

// raumBox is the speaker a room's display plays on: the one named like the room, else a Google one.
func raumBox(ctx context.Context, cfg StartConfig, raum string) (player.Box, error) {
	alle, err := cfg.GastMusik.Boxen.MusikAlle(ctx)
	alle = slices.DeleteFunc(alle, func(b player.Box) bool { return raum == "" || b.Raum != raum })
	if len(alle) == 0 {
		return player.Box{}, cmp.Or(err, player.ErrKeinLautsprecher)
	}
	rang := func(b player.Box) int {
		switch {
		case strings.EqualFold(strings.TrimSpace(b.Name), strings.TrimSpace(raum)):
			return 0
		case b.Google:
			return 1
		}
		return 2
	}
	return slices.MinFunc(alle, func(a, b player.Box) int { return cmp.Compare(rang(a), rang(b)) }), nil
}

func hoerenLesen(ctx context.Context, cfg StartConfig, raum string) azHoeren {
	h := azHoeren{Sender: []azDing{}}
	if cfg.GastMusik == nil || cfg.GastMusik.Boxen == nil {
		return h
	}
	if cfg.GastMusik.Radio != nil {
		ss, err := cfg.GastMusik.Radio.Alle(ctx)
		if err != nil {
			protokoll.Printf("homes: anzeige: the stations: %v", err)
			h.Stumm = append(h.Stumm, kinderbild.Sender)
		}
		for _, s := range ss {
			h.Sender = append(h.Sender, azDing{ID: kinderbild.Sender + ":" + s.URL, Text: s.Name})
		}
	}
	b, err := raumBox(ctx, cfg, raum)
	if err != nil && !errors.Is(err, player.ErrKeinLautsprecher) {
		h.Stumm = append(h.Stumm, "boxen")
	}
	h.Box = strings.TrimSpace(b.Name)
	return h
}

// raumSpielen starts what the display offered on its room's speaker. A speaker
// takes seconds: the page says „Startet …“ meanwhile, and why not if it does not.
func raumSpielen(ctx context.Context, cfg StartConfig, a anzeige.Anzeige, id string) error {
	m := cfg.GastMusik
	if m == nil || m.Boxen == nil {
		return player.ErrKeinLautsprecher
	}
	alle := m.sender(ctx)
	i := slices.IndexFunc(alle, func(s radio.Sender) bool { return kinderbild.Sender+":"+s.URL == id })
	if i < 0 {
		return anzeige.ErrWeg
	}
	box, err := raumBox(ctx, cfg, a.Raum)
	if err != nil {
		return err
	}
	neu := raumBeginn{titel: alle[i].Name, seit: time.Now()}
	m.mu.Lock()
	if m.beginnt == nil {
		m.beginnt = map[string]raumBeginn{}
	}
	m.beginnt[a.Raum] = neu
	m.mu.Unlock()
	ctx, ende := context.WithTimeout(context.WithoutCancel(ctx), kinderStart)
	go func() {
		defer ende()
		_, _, err := m.Boxen.Spielen(ctx, box.ID, alle[i].URL, 0, player.Worte{})
		if err != nil {
			protokoll.Printf("homes: anzeige %s: playing: %v", protokoll.Wort(a.ID), err)
		} else {
			m.Boxen.Gestartet(ctx, box.ID, "Display "+a.Raum)
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.beginnt[a.Raum] != neu { // something else was chosen meanwhile
			return
		}
		delete(m.beginnt, a.Raum)
		if err != nil {
			m.beginnt[a.Raum] = raumBeginn{titel: neu.titel, seit: time.Now(), nein: true}
		}
	}()
	return nil
}

// hoerenBild is the list for the picture.
func hoerenBild(h azHoeren) kinderbild.RaumAuswahl {
	out := kinderbild.RaumAuswahl{Leer: "Noch kein Sender da. Füge einen in Homes am Handy hinzu.", Box: h.Box}
	switch {
	case slices.Contains(h.Stumm, "boxen"):
		out.Leer = saysAnzeigeHaus
	case slices.Contains(h.Stumm, kinderbild.Sender):
		out.Leer = "Die Radiosender antworten gerade nicht."
	case h.Box == "":
		out.Leer = "In diesem Raum steht kein Lautsprecher."
	default:
		for _, d := range h.Sender {
			out.Zeilen = append(out.Zeilen, kinderbild.RaumZeile{ID: d.ID, Text: d.Text})
		}
	}
	return out
}
