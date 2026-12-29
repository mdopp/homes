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
)

// What plays in a display's room, and the buttons for it (owner 2026-12-29).
// Another room's music is only told: nobody in the kitchen switches the living
// room's off.

const (
	anzeigeCoverPfad  = AnzeigePfad + "/cover"
	anzeigeHoerenPfad = AnzeigePfad + "/hoeren"
	hoerenGilt        = time.Minute      // what there is to hear, read again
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

// azHoeren is what the room's speaker can be given: the playlists of the admin
// who let the display in, the household's audiobooks and stations.
type azHoeren struct {
	Box       string   `json:"box"` // the speaker's name; "": the room has none
	Playlists []azDing `json:"playlists"`
	Buecher   []azDing `json:"buecher"`
	Sender    []azDing `json:"sender"`
	Stumm     []string `json:"stumm,omitempty"` // boxen, playlists, buecher: not reached, never shown as empty
}

// hoerenVon is one admin's, with the playlists' songs.
type hoerenVon struct {
	azHoeren
	lieder map[string][]string
	bis    time.Time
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

func (m *GastMusik) hoerenVon(ctx context.Context, cfg StartConfig, von string) hoerenVon {
	m.mu.Lock()
	h, da := m.zuHoeren[von]
	m.mu.Unlock()
	if da && time.Now().Before(h.bis) {
		return h
	}
	h = hoerenVon{azHoeren: azHoeren{Playlists: []azDing{}, Buecher: []azDing{}, Sender: []azDing{}}, lieder: map[string][]string{}, bis: time.Now().Add(hoerenGilt)}
	stumm := func(was string, err error) {
		if err != nil {
			protokoll.Printf("homes: anzeige: %s: %v", protokoll.Wort(was), err)
			h.Stumm = append(h.Stumm, was)
			h.bis = time.Time{}
		}
	}
	if m.Listen != nil {
		ps, err := m.Listen(ctx, von)
		stumm(kinderbild.Playlists, err)
		for _, p := range ps {
			if len(p.Lieder) > 0 {
				h.Playlists = append(h.Playlists, azDing{ID: kinderbild.Playlists + ":" + p.ID, Text: p.Name})
				h.lieder[p.ID] = p.Lieder[:min(len(p.Lieder), gastLieder)]
			}
		}
	}
	if cfg.Kinder != nil && cfg.Kinder.Regal != nil {
		bs, err := cfg.Kinder.Regal.Alle()
		stumm(kinderbild.Buecher, err)
		for _, b := range bs {
			h.Buecher = append(h.Buecher, azDing{ID: kinderbild.Buecher + ":" + b.ID, Text: b.Titel})
		}
	}
	for _, s := range m.sender(ctx) {
		h.Sender = append(h.Sender, azDing{ID: kinderbild.Sender + ":" + s.URL, Text: s.Name})
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.zuHoeren == nil {
		m.zuHoeren = map[string]hoerenVon{}
	}
	m.zuHoeren[von] = h
	return h
}

func hoerenLesen(ctx context.Context, cfg StartConfig, a anzeige.Anzeige) azHoeren {
	if cfg.GastMusik == nil || cfg.GastMusik.Boxen == nil {
		return azHoeren{Playlists: []azDing{}, Buecher: []azDing{}, Sender: []azDing{}}
	}
	h := cfg.GastMusik.hoerenVon(ctx, cfg, a.Von).azHoeren
	b, err := raumBox(ctx, cfg, a.Raum)
	if err != nil && !errors.Is(err, player.ErrKeinLautsprecher) {
		h.Stumm = append(slices.Clone(h.Stumm), "boxen")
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
	h := m.hoerenVon(ctx, cfg, a.Von)
	alle := slices.Concat(h.Playlists, h.Buecher, h.Sender)
	i := slices.IndexFunc(alle, func(d azDing) bool { return d.ID == id })
	if i < 0 {
		return anzeige.ErrWeg
	}
	box, err := raumBox(ctx, cfg, a.Raum)
	if err != nil {
		return err
	}
	neu := raumBeginn{titel: alle[i].Text, seit: time.Now()}
	m.mu.Lock()
	if m.beginnt == nil {
		m.beginnt = map[string]raumBeginn{}
	}
	m.beginnt[a.Raum] = neu
	m.mu.Unlock()
	ctx, ende := context.WithTimeout(context.WithoutCancel(ctx), kinderStart)
	go func() {
		defer ende()
		err := m.raumBeginnt(ctx, box.ID, id, neu.titel, h.lieder)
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

func (m *GastMusik) raumBeginnt(ctx context.Context, box, id, titel string, lieder map[string][]string) (err error) {
	switch art, was, _ := strings.Cut(id, ":"); art {
	case kinderbild.Playlists:
		_, _, err = m.Boxen.MusikSpielen(ctx, box, lieder[was], 0)
	case kinderbild.Buecher:
		_, _, err = m.Boxen.Spielen(ctx, box, player.BuchAdresse(was), 0, player.Worte{Titel: titel})
	default:
		_, _, err = m.Boxen.Spielen(ctx, box, was, 0, player.Worte{})
	}
	return err
}

// hoerenBild is the list art of it for the picture.
func hoerenBild(h azHoeren, art string) kinderbild.RaumAuswahl {
	if art == kinderbild.Hoeren || art == "" {
		art = kinderbild.Playlists
	}
	x := map[string]struct {
		ds         []azDing
		leer, nein string
	}{
		kinderbild.Playlists: {h.Playlists, "Noch keine Playlist da. Lege eine in Homes am Handy an.", "Die Playlists antworten gerade nicht."},
		kinderbild.Buecher:   {h.Buecher, "Noch kein Hörbuch da.", "Die Hörbücher antworten gerade nicht."},
		kinderbild.Sender:    {h.Sender, "Noch kein Sender da. Füge einen in Homes am Handy hinzu.", ""},
	}[art]
	out := kinderbild.RaumAuswahl{Art: art, Leer: x.leer, Box: h.Box}
	switch {
	case slices.Contains(h.Stumm, art):
		out.Leer = x.nein
	case slices.Contains(h.Stumm, "boxen"):
		out.Leer = saysAnzeigeHaus
	case h.Box == "":
		out.Leer = "In diesem Raum steht kein Lautsprecher."
	default:
		for _, d := range x.ds {
			out.Zeilen = append(out.Zeilen, kinderbild.RaumZeile{ID: d.ID, Text: d.Text})
		}
	}
	return out
}
