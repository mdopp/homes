package pages

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	_ "image/gif" // covers come as any of these
	_ "image/jpeg"
	"image/png"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/kinderbild"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/protokoll"
)

// A child's player on a display (owner 2026-12-28, homes#647): the e-reader
// shows the picture Homes draws and says where it was touched. It plays only
// what a parent chose, on the one speaker they named, never louder than they
// allowed; the display's key opens nothing else.
const (
	kinderBildPfad = AnzeigePfad + "/bild.png" // GET, with If-None-Match
	kinderTippPfad = AnzeigePfad + "/tipp"     // POST {x, y} or {taste} → the next picture
	kinderDinge    = 40
	kinderCover    = 400 // pixels a cover is kept with
	kinderPixel    = 40_000_000
	kinderStart    = 45 * time.Second

	// schlafKopf says after how many seconds without a finger a reader may turn
	// its radio off; a room's page has none, its clock has to go on.
	schlafKopf   = "X-Homes-Schlaf"
	kinderSchlaf = "600"

	saysKinderNicht = "Das geht gerade nicht."
)

// kinderStand is where one display is, in memory: after a restart it shows the covers.
type kinderStand struct {
	seite   int
	spieler bool // it shows what plays, not the covers
	ding    anzeige.Ding
	folge   int // of the podcast's episodes, 0 the newest
	adresse string
	worte   player.Worte
	seit    time.Time // started just now: the speaker needs a moment
	fehler  bool
	mehr    bool // there is an older episode
}

// KinderSpieler is what the displays of children show and play.
type KinderSpieler struct {
	Boxen *player.Lautsprecher
	Pods  *podcasts.Service // nil: no podcasts
	Regal *buecher.Regal    // nil: no audiobooks
	Mit   *player.Mitschrift

	mu     sync.Mutex
	stand  map[string]kinderStand // by display
	covers map[string]image.Image // by kind and id; nil: it has none
}

func (k *KinderSpieler) lesen(id string) kinderStand {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.stand[id]
}

func (k *KinderSpieler) setzen(id string, f func(*kinderStand)) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.stand == nil {
		k.stand = map[string]kinderStand{}
	}
	s := k.stand[id]
	f(&s)
	k.stand[id] = s
}

// kinder answers a child's display: its picture, or a touch and the picture after it.
func (k *KinderSpieler) kinder(w http.ResponseWriter, r *http.Request, a anzeige.Anzeige) {
	ctx := r.Context()
	if r.URL.Path == kinderTippPfad {
		t, ok := kinderFinger(w, r)
		if !ok {
			return
		}
		_, felder := k.malen(ctx, a)
		if t.Taste != "" {
			k.taste(ctx, a, t.Taste)
		} else if f, ok := kinderbild.Wo(felder, t.X, t.Y); ok {
			k.tun(ctx, a, f)
		}
	}
	bild, _ := k.malen(ctx, a)
	w.Header().Set(schlafKopf, kinderSchlaf)
	bildSagen(w, r, bild)
}

// taste is the reader's key for who cannot read yet: pause and on, held the covers.
func (k *KinderSpieler) taste(ctx context.Context, a anzeige.Anzeige, wie string) {
	st := k.jetzt(ctx, a, k.lesen(a.ID))
	switch {
	case wie == tasteLang:
		k.tun(ctx, a, kinderbild.Feld{Tun: kinderbild.Regal})
	case st != nil && st.Spielt:
		k.tun(ctx, a, kinderbild.Feld{Tun: kinderbild.Pause})
	case st != nil:
		k.tun(ctx, a, kinderbild.Feld{Tun: kinderbild.Weiter})
	}
}

// tipp is where the display was touched, or how long its key was held.
type tipp struct {
	X, Y  int
	Taste string
}

const tasteKurz, tasteLang = "kurz", "lang"

func kinderFinger(w http.ResponseWriter, r *http.Request) (t tipp, ok bool) {
	if r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&t) != nil || t.Taste != "" && t.Taste != tasteKurz && t.Taste != tasteLang {
		azFehler(w, http.StatusBadRequest, saysAnzeigeNein)
		return t, false
	}
	return t, true
}

// bildSagen sends a picture, unless the display shows this one already.
func bildSagen(w http.ResponseWriter, r *http.Request, bild *image.Gray) {
	var b bytes.Buffer
	if err := png.Encode(&b, bild); err != nil {
		azNein(w, err)
		return
	}
	h := sha256.Sum256(b.Bytes())
	marke := `"` + hex.EncodeToString(h[:8]) + `"`
	w.Header().Set("ETag", marke)
	w.Header().Set("Cache-Control", "private, no-cache")
	if r.Header.Get("If-None-Match") == marke {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Length", strconv.Itoa(b.Len()))
	w.Write(b.Bytes())
}

// malen is the picture as it stands now, and what a finger does on it.
func (k *KinderSpieler) malen(ctx context.Context, a anzeige.Anzeige) (*image.Gray, []kinderbild.Feld) {
	if len(a.Kinder.Dinge) == 0 {
		return kinderbild.Satz("Fast fertig", "Wähle in Homes am Handy, was hier zu hören ist und auf welchem Lautsprecher."), nil
	}
	s := k.lesen(a.ID)
	jetzt := k.jetzt(ctx, a, s)
	if s.spieler && jetzt != nil {
		return kinderbild.Spielt(*jetzt)
	}
	seite := kinderSeite(a.Kinder.Dinge, s.seite)
	dinge := make([]kinderbild.Ding, len(a.Kinder.Dinge))
	var wg sync.WaitGroup
	for i, d := range a.Kinder.Dinge {
		dinge[i] = kinderbild.Ding{ID: kinderID(d), Titel: d.Titel}
		if i/kinderbild.JeSeite == seite { // only what is seen
			wg.Go(func() { dinge[i].Bild = k.cover(ctx, a.Kinder.Von, d) })
		}
	}
	wg.Wait()
	return kinderbild.Covers(dinge, seite, jetzt)
}

func kinderSeite(ds []anzeige.Ding, seite int) int {
	return min(max(seite, 0), (len(ds)-1)/kinderbild.JeSeite)
}

func kinderID(d anzeige.Ding) string { return d.Art + ":" + d.ID }

// jetzt is what this display started and its speaker still has; nil when it
// is over, or somebody plays something else there by now.
func (k *KinderSpieler) jetzt(ctx context.Context, a anzeige.Anzeige, s kinderStand) *kinderbild.Stueck {
	if s.adresse == "" || !slices.Contains(a.Kinder.Dinge, s.ding) {
		return nil
	}
	st := &kinderbild.Stueck{Ding: kinderbild.Ding{ID: kinderID(s.ding), Titel: s.ding.Titel, Bild: k.cover(ctx, a.Kinder.Von, s.ding)},
		Spielt: true, Zurueck: s.folge > 0, Vor: s.mehr}
	if s.ding.Art == anzeige.Podcast {
		st.Folge = s.worte.Titel
	}
	if s.fehler {
		st.Folge, st.Spielt = saysKinderNicht, false
		return st
	}
	d, _, err := k.Boxen.Steuern(ctx, a.Kinder.Box, s.adresse, "stand", 0)
	switch {
	case err == nil && d.Da:
		st.Spielt = d.Spielt
		if d.Laut != nil {
			st.Laut = kinderStufe(*d.Laut, a.Kinder.Laut)
		}
	case time.Since(s.seit) < kinderStart: // it is on its way
	default:
		return nil
	}
	return st
}

// kinderStufe is the step loudness laut (0 to 1) is, of what hoechstens % allows.
func kinderStufe(laut float64, hoechstens int) int {
	if hoechstens <= 0 {
		return 0
	}
	return min(kinderbild.Stufen, int(laut*100*kinderbild.Stufen/float64(hoechstens)+0.5))
}

// tun does what the finger is on.
func (k *KinderSpieler) tun(ctx context.Context, a anzeige.Anzeige, f kinderbild.Feld) {
	s := k.lesen(a.ID)
	switch f.Tun {
	case kinderbild.Seite:
		n, _ := strconv.Atoi(f.ID)
		k.setzen(a.ID, func(s *kinderStand) { s.seite = n })
	case kinderbild.Regal:
		k.setzen(a.ID, func(s *kinderStand) { s.spieler = false })
	case kinderbild.Spieler:
		k.setzen(a.ID, func(s *kinderStand) { s.spieler = true })
	case kinderbild.Oeffnen:
		i := slices.IndexFunc(a.Kinder.Dinge, func(d anzeige.Ding) bool { return kinderID(d) == f.ID })
		if i < 0 {
			return
		}
		if d := a.Kinder.Dinge[i]; d == s.ding && !s.fehler && k.jetzt(ctx, a, s) != nil { // it is on: only look at it
			k.setzen(a.ID, func(s *kinderStand) { s.spieler = true })
		} else {
			k.spielen(ctx, a, d, folgeWeiter)
		}
	case kinderbild.Vorige:
		k.spielen(ctx, a, s.ding, s.folge-1)
	case kinderbild.Naechste:
		k.spielen(ctx, a, s.ding, s.folge+1)
	case kinderbild.Weiter:
		if s.fehler {
			k.spielen(ctx, a, s.ding, s.folge)
			return
		}
		k.steuern(ctx, a, s, "weiter", 0)
	case kinderbild.Pause:
		k.steuern(ctx, a, s, "pause", 0)
	case kinderbild.Lauter, kinderbild.Leiser:
		d, _, err := k.Boxen.Steuern(ctx, a.Kinder.Box, s.adresse, "stand", 0)
		if err != nil || d.Laut == nil {
			return
		}
		n := kinderStufe(*d.Laut, a.Kinder.Laut) + map[string]int{kinderbild.Lauter: 1, kinderbild.Leiser: -1}[f.Tun]
		n = min(max(n, 1), kinderbild.Stufen) // silent is what pause is for
		k.steuern(ctx, a, s, "laut", float64(n*a.Kinder.Laut)/100/kinderbild.Stufen)
	}
}

func (k *KinderSpieler) steuern(ctx context.Context, a anzeige.Anzeige, s kinderStand, was string, wert float64) {
	if _, _, err := k.Boxen.Steuern(ctx, a.Kinder.Box, s.adresse, was, wert); err != nil {
		protokoll.Printf("homes: anzeige %s: %s: %v", protokoll.Wort(a.ID), protokoll.Wort(was), err)
	}
}

// spielen starts d, of a podcast its episode n; the picture does not wait for the speaker.
func (k *KinderSpieler) spielen(ctx context.Context, a anzeige.Anzeige, d anzeige.Ding, n int) {
	seit := time.Now()
	neu := kinderStand{seite: k.lesen(a.ID).seite, spieler: true, ding: d, seit: seit}
	st, err := k.stueck(ctx, a.Person(), d, n)
	neu.adresse, neu.worte, neu.folge, neu.mehr = st.adresse, st.worte, st.folge, st.mehr
	if err != nil {
		protokoll.Printf("homes: anzeige %s: nothing to play: %v", protokoll.Wort(a.ID), err)
		neu.adresse, neu.fehler = "-", true
		k.setzen(a.ID, func(s *kinderStand) { *s = neu })
		return
	}
	k.setzen(a.ID, func(s *kinderStand) { *s = neu })
	ctx, ende := context.WithTimeout(context.WithoutCancel(ctx), kinderStart)
	go func() {
		defer ende()
		k.leise(ctx, a)
		err := k.Mit.Spielen(ctx, a.Kinder.Box, st.adresse, st.worte, a.Person(), st.stelle)
		if err == nil {
			return
		}
		protokoll.Printf("homes: anzeige %s: playing: %v", protokoll.Wort(a.ID), err)
		k.setzen(a.ID, func(s *kinderStand) {
			if s.seit.Equal(seit) { // nothing else was chosen meanwhile
				s.fehler = true
			}
		})
	}()
}

// folgeWeiter is the episode person is in the middle of, else the newest.
const folgeWeiter = -1

// kinderStueck is what the speaker is told, and what a place in it is kept under.
type kinderStueck struct {
	adresse string
	worte   player.Worte
	stelle  player.Stelle
	folge   int
	mehr    bool
}

// stueck is d for person, of a podcast its episode n or folgeWeiter.
func (k *KinderSpieler) stueck(ctx context.Context, person string, d anzeige.Ding, n int) (kinderStueck, error) {
	if d.Art == anzeige.Buch {
		st := player.Stelle{Buch: d.ID, Titel: d.Titel}
		if b, err := k.Regal.Eines(d.ID); err == nil {
			st.Dauer = b.Dauer
		}
		return kinderStueck{adresse: player.BuchAdresse(d.ID), worte: player.Worte{Titel: d.Titel}, stelle: st}, nil
	}
	if k.Pods == nil {
		return kinderStueck{}, podcasts.ErrNoFeed
	}
	fs, bild, err := k.Pods.Podcast(ctx, d.ID)
	if err != nil || len(fs) == 0 {
		return kinderStueck{}, cmp.Or(err, podcasts.ErrNoFeed)
	}
	if n == folgeWeiter {
		mitten := k.Mit.Zuletzt(person, d.ID)
		n = slices.IndexFunc(fs, func(f podcasts.Folge) bool { return f.ID == mitten })
	}
	n = min(max(n, 0), len(fs)-1)
	return kinderStueck{fs[n].Klang, player.Worte{Titel: fs[n].Titel, Von: d.Titel, Bild: bild},
		player.Stelle{Feed: d.ID, Folge: fs[n].ID, Titel: fs[n].Titel}, n, n < len(fs)-1}, nil
}

// leise brings a speaker somebody left louder than the parents allow down, before it plays.
func (k *KinderSpieler) leise(ctx context.Context, a anzeige.Anzeige) {
	hoechstens := float64(a.Kinder.Laut) / 100
	s, err := k.Boxen.HA.State(ctx, a.Kinder.Box)
	if v, ok := s.Attributes["volume_level"].(float64); err == nil && ok && v <= hoechstens {
		return
	}
	if _, err := k.Boxen.HA.Call(ctx, "media_player", "volume_set", map[string]any{"entity_id": a.Kinder.Box, "volume_level": hoechstens}); err != nil {
		protokoll.Printf("homes: anzeige %s: the loudness: %v", protokoll.Wort(a.ID), err)
	}
}

// --- the covers ---

// cover is d's, small and kept; nil without one, then its name is drawn.
func (k *KinderSpieler) cover(ctx context.Context, von string, d anzeige.Ding) image.Image {
	id := kinderID(d)
	k.mu.Lock()
	m, da := k.covers[id]
	k.mu.Unlock()
	if da {
		return m
	}
	ctx, ende := context.WithTimeout(ctx, 8*time.Second)
	defer ende()
	raw, err := k.coverRoh(ctx, von, d)
	if err != nil {
		protokoll.Printf("homes: anzeige: a cover: %v", err)
		return nil // asked again next time
	}
	m = kinderKlein(raw)
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.covers == nil || len(k.covers) > 200 {
		k.covers = map[string]image.Image{}
	}
	k.covers[id] = m
	return m
}

func (k *KinderSpieler) coverRoh(ctx context.Context, von string, d anzeige.Ding) (raw []byte, err error) {
	switch {
	case d.Art == anzeige.Buch && k.Regal != nil:
		return k.Regal.Titelbild(d.ID)
	case d.Art == anzeige.Podcast && k.Pods != nil:
		var adresse string
		if _, adresse, err = k.Pods.Podcast(ctx, d.ID); err != nil || adresse == "" {
			return nil, err
		}
		u, err := url.Parse(adresse)
		if err != nil {
			return nil, err
		}
		f := k.Pods.Fetch
		f.Max = 12 << 20
		_, _, raw, _, err = f.Get(ctx, u)
		return raw, err
	}
	return raw, err
}

// kinderKlein is the picture in raw at the size it is drawn; nil when it is
// none, or so large that reading it would cost the box its memory.
func kinderKlein(raw []byte) image.Image {
	c, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || c.Width < 1 || c.Height < 1 || c.Width > kinderPixel/c.Height {
		return nil
	}
	m, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	b := m.Bounds()
	teil := max(1, float64(min(b.Dx(), b.Dy()))/kinderCover)
	klein := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(b.Dx())/teil)), max(1, int(float64(b.Dy())/teil))))
	xdraw.ApproxBiLinear.Scale(klein, klein.Bounds(), m, b, xdraw.Src, nil)
	return klein
}

// --- a parent's phone ---

type (
	// azAuswahl is what a parent may choose from: their own podcasts and books, the speakers.
	azAuswahl struct {
		Dinge []anzeige.Ding `json:"dinge"`
		Boxen []azDose       `json:"boxen"`
		Stumm []string       `json:"stumm,omitempty"` // podcasts, buecher, boxen: not reached, never shown as empty
	}
	azKinder struct {
		Box   string         `json:"box"`
		Laut  int            `json:"laut"`
		Dinge []anzeige.Ding `json:"dinge"`
	}
)

func (k *KinderSpieler) auswahl(ctx context.Context, person string) *azAuswahl {
	out := &azAuswahl{Dinge: []anzeige.Ding{}, Boxen: []azDose{}}
	stumm := func(was string, err error) {
		if err != nil {
			protokoll.Printf("homes: anzeigen: %s: %v", protokoll.Wort(was), err)
			out.Stumm = append(out.Stumm, was)
		}
	}
	if k.Pods != nil {
		abos, err := k.Pods.Meine(person)
		stumm("podcasts", err)
		for _, a := range abos {
			out.Dinge = append(out.Dinge, anzeige.Ding{Art: anzeige.Podcast, ID: a.Feed, Titel: a.Title})
		}
	}
	if k.Regal != nil {
		bs, err := k.Regal.Alle()
		stumm("buecher", err)
		for _, b := range bs {
			out.Dinge = append(out.Dinge, anzeige.Ding{Art: anzeige.Buch, ID: b.ID, Titel: b.Titel})
		}
	}
	boxen, err := k.Boxen.Alle(ctx)
	stumm("boxen", err)
	for _, b := range boxen {
		out.Boxen = append(out.Boxen, azDose{ID: b.ID, Name: strings.TrimSpace(b.Name), Raum: b.Raum})
	}
	return out
}

// waehlen makes the display id a child's player as person asks: only of
// what is person's own, or what it plays already.
func (k *KinderSpieler) waehlen(ctx context.Context, st *anzeige.Store, person, id string, will *azKinder) error {
	if will == nil {
		return st.FuerKinder(id, nil)
	}
	da := k.auswahl(ctx, person)
	for _, a := range st.Alle() {
		if a.ID != id || a.Kinder == nil {
			continue
		}
		da.Dinge = append(da.Dinge, a.Kinder.Dinge...)
		da.Boxen = append(da.Boxen, azDose{ID: a.Kinder.Box})
	}
	neu := &anzeige.Kinder{Von: person, Box: will.Box, Laut: min(max(will.Laut, 5), 100)}
	if len(will.Dinge) > kinderDinge {
		return anzeige.ErrVoll
	}
	if !slices.ContainsFunc(da.Boxen, func(b azDose) bool { return b.ID == will.Box }) {
		return anzeige.ErrWeg
	}
	for _, d := range will.Dinge {
		i := slices.IndexFunc(da.Dinge, func(x anzeige.Ding) bool { return x.Art == d.Art && x.ID == d.ID })
		if i < 0 {
			return anzeige.ErrWeg
		}
		neu.Dinge = append(neu.Dinge, da.Dinge[i]) // its title as the shelf has it
	}
	return st.FuerKinder(id, neu)
}
