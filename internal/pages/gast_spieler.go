package pages

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/sammlung"
	"github.com/mdopp/homes/internal/texte"
)

// The guest's player (owner 2026-12-26: „Auf jeden Fall soll der Player 1:1
// sein“, homes ADR 0007 §9): how the music stands that this invitation
// started, and steering that. What anybody else plays is not said and not
// steered: Homes remembers what it started for whom, and asks the speaker
// whether it still plays that.

const (
	gastSteuern   = "musik.steuern" // wert: a word, with a number behind a colon where it takes one
	gastBildWeg   = "bild/"         // below a guest's address: a cover
	gastLiedWeg   = "lied/"         // and a song's wave and words
	gastCoverFrei = 10 * time.Minute
	gastCoverZahl = 8 // the app makes one of four
)

// gastBefehle are the words, and whether each takes a number.
var gastBefehle = map[string]bool{"pause": false, "weiter": false, "vor": false, "zurueck": false, "springen": true, "laut": true}

// gastLauf is what an invitation started on a speaker.
type gastLauf struct {
	einladung, tun, wert string
	lieder               []jellyfin.Stueck // a playlist's
}

// gastCover is an invitation's music, and its playlists' albums.
type gastCover struct {
	am    time.Time
	alles sammlung.Alles
	alben map[string][]string // of its playlists

	lieder, bilder map[string]bool // every song, every album with a cover
}

// gastSpielt is what plays, for the player's screen and its bar.
type gastSpielt struct {
	Box   string   `json:"box"`
	Name  string   `json:"name"` // the speaker's
	Tun   string   `json:"tun"`
	Wert  string   `json:"wert"`
	Lied  string   `json:"lied,omitempty"`
	Titel string   `json:"titel"`
	Von   string   `json:"von,omitempty"`
	Bild  []string `json:"bilder,omitempty"`
	Dauer float64  `json:"dauer,omitempty"`
	player.Dort
}

func (m *GastMusik) merken(box string, l gastLauf) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.laeuft == nil {
		m.laeuft = map[string]gastLauf{}
	}
	m.laeuft[box] = l
}

// lauf is what e started on box; false: nothing, or somebody else did.
func (m *GastMusik) lauf(e gast.Einladung, box string) (gastLauf, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	l, ok := m.laeuft[box]
	return l, ok && l.einladung == e.ID
}

// tun does was to l on box, or only looks; da false: something else plays there.
func (m *GastMusik) tun(ctx context.Context, l gastLauf, box, was string, wert float64) (d player.MusikDort, lied jellyfin.Stueck, kontext string, err error) {
	if l.tun != gastListe {
		if l.tun == gastSender && was == "springen" || was == "vor" || was == "zurueck" {
			return d, lied, "", player.ErrBefehl
		}
		d.Dort, kontext, err = m.Boxen.Steuern(ctx, box, l.wert, was, wert)
		return d, lied, kontext, err
	}
	eins := func(d player.MusikDort) bool {
		i := slices.IndexFunc(l.lieder, func(s jellyfin.Stueck) bool {
			return strings.EqualFold(s.Titel, d.Titel) && (d.Von == "" || s.Von == "" || strings.EqualFold(s.Von, d.Von))
		})
		if i >= 0 {
			lied = l.lieder[i]
		}
		return i >= 0
	}
	if d, _, err = m.Boxen.MusikSteuern(ctx, box, "stand", 0); err != nil || !d.Da || !eins(d) || was == "stand" {
		d.Da = d.Da && lied.ID != ""
		return d, lied, "", err
	}
	d, kontext, err = m.Boxen.MusikSteuern(ctx, box, was, wert)
	d.Da = d.Da && eins(d)
	return d, lied, kontext, err
}

// spielt is e's music on one of boxen; nil: none of it plays.
func (m *GastMusik) spielt(ctx context.Context, e gast.Einladung, boxen []player.Box) *gastSpielt {
	var ruht *gastSpielt
	for _, b := range boxen {
		l, ok := m.lauf(e, b.ID)
		if !ok || l.tun == gastFolge { // the app shows an episode itself
			continue
		}
		d, lied, _, err := m.tun(ctx, l, b.ID, "stand", 0)
		if err != nil || !d.Da {
			logErrs("gast", map[string]error{"the player": err})
			continue
		}
		s := &gastSpielt{Box: b.ID, Name: b.Name, Tun: l.tun, Wert: l.wert, Lied: lied.ID, Titel: lied.Titel, Von: lied.Von, Dauer: lied.Dauer, Dort: d.Dort}
		if lied.AlbumID != "" {
			s.Bild = []string{gastBildWeg + lied.AlbumID}
		}
		if l.tun == gastSender {
			for _, x := range m.sender(ctx) {
				if x.URL == l.wert {
					s.Titel, s.Von = x.Name, x.Text
					if x.Bild != "" {
						s.Bild = []string{x.Bild}
					}
				}
			}
		}
		if s.Spielt {
			return s
		}
		ruht = s
	}
	return ruht
}

// gastBefehl steers what e started on box; the sentence why not ("": done).
func gastBefehl(r *http.Request, cfg StartConfig, e gast.Einladung, box, wert string) (int, texte.ID) {
	m, ctx := cfg.GastMusik, r.Context()
	was, zahl, _ := strings.Cut(wert, ":")
	mitZahl, kennt := gastBefehle[was]
	n, err := strconv.ParseFloat(zahl, 64)
	if m == nil || !kennt || mitZahl != (err == nil && n >= 0 && n < 1e6) {
		return http.StatusBadRequest, "gast.nicht"
	}
	reg, ok := cfg.HA.CachedRegistry(ctx)
	if !ok {
		return http.StatusBadGateway, "gast.fehler"
	}
	boxen, err := m.boxen(ctx, reg, e) // as the invitation is now
	l, meins := m.lauf(e, box)
	if err == nil && (!meins || !slices.ContainsFunc(boxen, func(b player.Box) bool { return b.ID == box })) {
		return http.StatusForbidden, "gast.nicht"
	}
	var kontext string
	if err == nil {
		_, _, kontext, err = m.tun(ctx, l, box, was, n)
	}
	if err != nil {
		protokoll.Printf("homes: gast %s: %s on %s: %v", protokoll.Wort(e.ID), was, protokoll.Wort(box), err)
		return http.StatusBadGateway, "gast.musik.nicht"
	}
	if kontext != "" {
		cfg.Witness.Saw("gast-"+e.ID, "media_player."+was, box, kontext)
	}
	return 0, ""
}

// musik is the music e lets hear: its playlists', or all the inviter's account
// sees; read anew every ten minutes. Nobody's hearts, plays or mix are in it,
// and none of these playlists is the guest's to change.
func (m *GastMusik) musik(ctx context.Context, e gast.Einladung) (gastCover, error) {
	c := gastCover{alles: sammlung.Alles{Lieder: []jellyfin.Stueck{}, Alben: []string{}, Playlists: []jellyfin.Playlist{}}, alben: map[string][]string{}, lieder: map[string]bool{}, bilder: map[string]bool{}}
	if m == nil || !e.Musik.Lieder() || m.Listen == nil || m.Lieder == nil {
		return c, nil
	}
	key := fmt.Sprint(e.ID, e.Musik.Alles)
	m.mu.Lock()
	alt, ok := m.covers[key]
	m.mu.Unlock()
	if ok && time.Since(alt.am) < gastCoverFrei {
		return alt, nil
	}
	if e.Musik.Alles && m.Alles != nil {
		ls, err := m.Alles(ctx, e.Von)
		if err != nil {
			return c, err
		}
		for _, s := range ls {
			c.nehmen(s)
		}
	}
	if len(e.Musik.Listen) > 0 {
		ps, err := m.Listen(ctx, e.Von)
		if err != nil {
			return c, err
		}
		for _, p := range ps {
			if !slices.ContainsFunc(e.Musik.Listen, func(l gast.Liste) bool { return l.ID == p.ID }) {
				continue
			}
			liste := jellyfin.Playlist{ID: p.ID, Name: p.Name, Lieder: []string{}}
			for _, s := range m.Lieder(ctx, p.Lieder) {
				liste.Lieder = append(liste.Lieder, s.ID)
				c.nehmen(s)
				c.album(p.ID, s.AlbumID)
			}
			c.alles.Playlists = append(c.alles.Playlists, liste)
		}
	}
	if len(c.alles.Lieder) == 0 { // not read yet: asked again the next time
		return c, nil
	}
	c.am = time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.covers == nil || len(m.covers) > 100 {
		m.covers = map[string]gastCover{}
	}
	m.covers[key] = c
	return c, nil
}

// nehmen adds a song once, as nobody's.
func (c *gastCover) nehmen(s jellyfin.Stueck) {
	if !c.lieder[s.ID] {
		s.Mal, s.Zuletzt, s.Herz = 0, 0, false
		c.lieder[s.ID], c.bilder[s.AlbumID] = true, s.AlbumID != ""
		c.alles.Lieder = append(c.alles.Lieder, s)
	}
}

func (c *gastCover) album(liste, id string) {
	if id != "" && !slices.Contains(c.alben[liste], id) {
		c.alben[liste] = append(c.alben[liste], id)
	}
}

// cover are the albums of e's playlists, by playlist.
func (m *GastMusik) cover(ctx context.Context, e gast.Einladung) map[string][]string {
	e.Musik.Alles = false // the page names only the playlists
	c, err := m.musik(ctx, e)
	logErrs("gast", map[string]error{"playlists": err})
	return c.alben
}

func gastNeben(rest string) bool {
	return strings.HasPrefix(rest, gastBildWeg) || strings.HasPrefix(rest, gastLiedWeg)
}

// gastNebenGeben gives what lies below a guest's address (gastNeben).
func gastNebenGeben(w http.ResponseWriter, r *http.Request, cfg StartConfig, e gast.Einladung, rest string) {
	if lied, ok := strings.CutPrefix(rest, gastLiedWeg); ok {
		gastLied(w, r, cfg.GastMusik, e, lied)
		return
	}
	gastBild(w, r, cfg, e, strings.TrimPrefix(rest, gastBildWeg))
}

// gastLied is the wave and the words of a song e started; of no other.
func gastLied(w http.ResponseWriter, r *http.Request, m *GastMusik, e gast.Einladung, lied string) {
	if m == nil || m.Welle == nil || m.Text == nil || !m.hat(e, lied) {
		http.NotFound(w, r)
		return
	}
	a := struct {
		Welle  []int            `json:"welle"`
		Zeilen []jellyfin.Zeile `json:"zeilen"`
	}{Welle: []int{}, Zeilen: []jellyfin.Zeile{}}
	b, err := m.Welle(r.Context(), lied)
	for _, x := range b {
		a.Welle = append(a.Welle, int(x))
	}
	zs, errText := m.Text(r.Context(), lied)
	a.Zeilen = append(a.Zeilen, zs...)
	logErrs("gast", map[string]error{"a song's wave": err, "its words": errText})
	w.Header().Set("Content-Type", gastJSON)
	json.NewEncoder(w).Encode(a)
}

// hat is whether e started a playlist with lied in it.
func (m *GastMusik) hat(e gast.Einladung, lied string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, l := range m.laeuft {
		if l.einladung == e.ID && slices.ContainsFunc(l.lieder, func(s jellyfin.Stueck) bool { return s.ID == lied }) {
			return true
		}
	}
	return false
}

// gastBild is the cover of an album e lets hear; no other.
func gastBild(w http.ResponseWriter, r *http.Request, cfg StartConfig, e gast.Einladung, album string) {
	m := cfg.GastMusik
	if m != nil && m.Bild != nil {
		c, err := m.musik(r.Context(), e)
		logErrs("gast", map[string]error{"music": err})
		if c.bilder[album] {
			if raw, err := m.Bild(r.Context(), album); err == nil {
				w.Header().Set("Content-Type", "image/jpeg")
				w.Write(raw)
				return
			}
		}
	}
	http.NotFound(w, r)
}
