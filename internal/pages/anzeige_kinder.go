package pages

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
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
	kinderTreffer  = 12
	kinderCover    = 400 // pixels a cover is kept with
	kinderPixel    = 40_000_000
	kinderStart    = 45 * time.Second

	// schlafKopf says after how many seconds without a finger a reader may turn
	// its radio off; a room's page has none, its clock has to go on.
	schlafKopf   = "X-Homes-Schlaf"
	kinderSchlaf = "600"
	// weckKopf says in how many milliseconds an alarm goes: a reader whose radio is off turns it on then.
	weckKopf    = "X-Homes-Wecken"
	kinderSchau = 30 * time.Second // how far it is, while it plays

	saysKinderNicht = "Das geht gerade nicht."
)

// kinderStand is where one display is, in memory: after a restart it shows the covers.
type kinderStand struct {
	reiter  string // kinderbild.KindRaum, KindUhr, WeckSeite; "": what there is to hear
	raum    int    // the page of the room's things
	seite   int
	reihe   string // the series that is open
	darin   int    // and the page in it
	spieler bool   // it shows what plays, not the covers
	ding    anzeige.Ding
	folge   int // of the podcast's episodes, 0 the newest
	adresse string
	worte   player.Worte
	seit    time.Time // started just now: the speaker needs a moment
	ab      float64   // where it began, until the speaker says where it is
	fehler  bool
	mehr    bool // there is an older episode
	liste   bool // the chapters or episodes are open
	zeilen  int  // their page; -1: where it plays
}

// KinderSpieler is what the displays of children show and play.
type KinderSpieler struct {
	Boxen *player.Lautsprecher
	Pods  *podcasts.Service // nil: no podcasts
	Regal *buecher.Regal    // nil: no audiobooks
	Mit   *player.Mitschrift
	Ruf   time.Duration // from one call of an alarm to the next; 0: weckRuf

	mu     sync.Mutex
	stand  map[string]kinderStand // by display
	covers map[string]image.Image // by kind and id; nil: it has none
	weckt  map[string]*weckruf    // by display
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
func (k *KinderSpieler) kinder(w http.ResponseWriter, r *http.Request, cfg StartConfig, a anzeige.Anzeige) {
	ctx := r.Context()
	if r.URL.Path == kinderTippPfad {
		t, ok := kinderFinger(w, r)
		if !ok {
			return
		}
		_, felder := k.malen(ctx, cfg, a)
		if t.Taste != "" {
			k.taste(ctx, cfg, a, t.Taste)
		} else if f, ok := kinderbild.Wo(felder, t.X, t.Y); ok {
			k.tun(ctx, cfg, a, f)
		}
		if neu := cfg.Anzeigen.Alle(); slices.ContainsFunc(neu, func(x anzeige.Anzeige) bool { return x.ID == a.ID }) {
			a = neu[slices.IndexFunc(neu, func(x anzeige.Anzeige) bool { return x.ID == a.ID })]
		}
	}
	bild, _ := k.malen(ctx, cfg, a)
	k.weiter(w.Header(), cfg, a)
	bildSagen(w, r, bild)
}

// weiter says when the picture is another one, and when the radio may rest.
func (k *KinderSpieler) weiter(kopf http.Header, cfg StartConfig, a anzeige.Anzeige) {
	now, _ := cfg.clock()
	s, um := k.lesen(a.ID), k.naechster(a, now)
	wieder := kinderSchau
	if s.reiter == kinderbild.KindUhr || k.klingelt(a.ID) {
		wieder = now.Truncate(time.Minute).Add(time.Minute).Sub(now)
	} else {
		kopf.Set(schlafKopf, kinderSchlaf) // no clock is seen that would stand still
	}
	if !um.IsZero() {
		wieder = min(wieder, max(time.Second, um.Sub(now)))
		kopf.Set(weckKopf, strconv.FormatInt(max(1000, um.Sub(now).Milliseconds()), 10))
	}
	kopf.Set(wiederKopf, strconv.FormatInt(wieder.Milliseconds(), 10))
}

// taste is the reader's key for who cannot read yet: pause and on, held the
// first page; an alarm it ends.
func (k *KinderSpieler) taste(ctx context.Context, cfg StartConfig, a anzeige.Anzeige, wie string) {
	st := k.jetzt(ctx, a, k.lesen(a.ID))
	was := ""
	switch {
	case k.klingelt(a.ID):
		was = kinderbild.Wach
	case wie == tasteLang:
		was = kinderbild.Regal
	case st != nil && st.Spielt:
		was = kinderbild.Pause
	case st != nil:
		was = kinderbild.Weiter
	}
	k.tun(ctx, cfg, a, kinderbild.Feld{Tun: was})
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
func (k *KinderSpieler) malen(ctx context.Context, cfg StartConfig, a anzeige.Anzeige) (*image.Gray, []kinderbild.Feld) {
	now, _ := cfg.clock()
	if k.klingelt(a.ID) {
		return kinderbild.Klingelt(weckGruss(now), now.Hour(), now.Minute())
	}
	if len(a.Kinder.Dinge) == 0 {
		return kinderbild.Satz("Fast fertig", "Wähle in Homes am Handy, was hier zu hören ist und auf welchem Lautsprecher."), nil
	}
	s := k.lesen(a.ID)
	switch s.reiter {
	case kinderbild.KindUhr:
		return kinderbild.Uhr(now.Hour(), now.Minute(), k.weckBild(a, now))
	case kinderbild.WeckSeite:
		return kinderbild.WeckStellen(k.weckBild(a, now))
	}
	jetzt := k.jetzt(ctx, a, s)
	switch {
	case s.reiter == kinderbild.KindRaum:
		return k.raum(ctx, cfg, a, s, jetzt)
	case s.spieler && s.liste && jetzt != nil && jetzt.Liste:
		zs, an := k.zeilen(ctx, a, s, jetzt)
		return kinderbild.Liste(*jetzt, zs, an, s.zeilen)
	case s.spieler && jetzt != nil:
		return kinderbild.Spielt(*jetzt)
	}
	ds, seite, reihe := k.offen(a, s)
	gehoert := k.gehoert(a)
	dinge := make([]kinderbild.Ding, len(ds))
	var wg sync.WaitGroup
	for i, d := range ds {
		dinge[i] = kinderbild.Ding{ID: kinderID(d), Titel: d.Titel, Mehrere: d.Art == anzeige.Reihe}
		if d.Art == anzeige.Buch {
			dinge[i].Weit = gehoert[d.ID]
		}
		if i/kinderbild.JeSeite == seite { // only what is seen
			wg.Go(func() { dinge[i].Bild = k.cover(ctx, a.Kinder.Von, d) })
		}
	}
	wg.Wait()
	return kinderbild.Covers(dinge, seite, jetzt, reihe)
}

// gehoert says how much of each audiobook the display's person heard, 0 to 1.
func (k *KinderSpieler) gehoert(a anzeige.Anzeige) map[string]float64 {
	if k.Mit == nil || k.Regal == nil {
		return nil
	}
	bs, err := k.Mit.Stellen.Buecher(a.Person())
	if err != nil {
		protokoll.Printf("homes: anzeige: the places: %v", err)
	}
	out := map[string]float64{}
	for _, b := range bs {
		switch {
		case b.Stelle == nil:
		case b.Stelle.Fertig:
			out[b.ID] = 1
		case b.Dauer > 0:
			out[b.ID] = min(0.99, b.Stelle.Sekunden/b.Dauer)
		}
	}
	return out
}

// raum is the page of the room's lamps, blinds and plugs.
func (k *KinderSpieler) raum(ctx context.Context, cfg StartConfig, a anzeige.Anzeige, s kinderStand, jetzt *kinderbild.Stueck) (*image.Gray, []kinderbild.Feld) {
	satz := "Hier gibt es nichts zu schalten."
	if a.Raum == "" {
		satz = "Sag in Homes am Handy, in welchem Raum dieses Display steht."
	}
	gs, err := anzeigeDa(ctx, cfg, a)
	if err != nil {
		protokoll.Printf("homes: anzeige: the room's things: %v", err)
		satz = saysAnzeigeHaus
	}
	var ds []kinderbild.RaumDing
	for _, g := range gs {
		ds = append(ds, kinderbild.RaumDing{ID: g.ID, Name: g.Name, Wort: g.Wort, An: g.An, Art: kinderArt(g)})
	}
	return kinderbild.KinderRaum(ds, satz, s.raum, jetzt)
}

// kinderArt is the sign a thing gets: by its name where that says more than its kind.
func kinderArt(g azGeraet) string {
	name := strings.ToLower(g.Name)
	switch {
	case g.Art == "cover":
		return kinderbild.Rollo
	case strings.Contains(name, "nacht"):
		return kinderbild.Nachtlicht
	case strings.Contains(name, "stern"), strings.Contains(name, "lichterkette"):
		return kinderbild.Sterne
	case g.Art == "switch":
		return kinderbild.Dose
	}
	return kinderbild.Deckenlicht
}

// zeilen are the chapters of the book that plays, or the podcast's episodes, and which it is.
func (k *KinderSpieler) zeilen(ctx context.Context, a anzeige.Anzeige, s kinderStand, jetzt *kinderbild.Stueck) (zs []kinderbild.Zeile, an int) {
	if s.ding.Art == anzeige.Buch {
		b, err := k.Regal.Eines(s.ding.ID)
		if err != nil {
			return nil, 0
		}
		an = kapitelBei(b.Kapitel, jetzt.Stelle)
		for i, x := range b.Kapitel {
			zs = append(zs, kinderbild.Zeile{ID: strconv.Itoa(i), Text: x.Titel, Gehoert: i < an})
		}
		return zs, an
	}
	fs, _, err := k.Pods.Podcast(ctx, s.ding.ID)
	if err != nil {
		return nil, 0
	}
	alle, _ := k.Mit.Stellen.Folgen(a.Person())
	fertig := map[string]bool{}
	for _, x := range alle {
		fertig[x.Folge] = x.Fertig && x.Feed == s.ding.ID
	}
	for i, f := range fs {
		zs = append(zs, kinderbild.Zeile{ID: strconv.Itoa(i), Text: f.Titel, Gehoert: fertig[f.ID]})
	}
	return zs, s.folge
}

// offen is what the covers show: the open series' books, else what was chosen.
func (k *KinderSpieler) offen(a anzeige.Anzeige, s kinderStand) (ds []anzeige.Ding, seite int, reihe bool) {
	if s.reihe != "" && slices.ContainsFunc(a.Kinder.Dinge, func(d anzeige.Ding) bool { return d.Art == anzeige.Reihe && d.ID == s.reihe }) {
		if ds = k.baende(s.reihe); len(ds) > 0 {
			return ds, kinderSeite(ds, s.darin), true
		}
	}
	return a.Kinder.Dinge, kinderSeite(a.Kinder.Dinge, s.seite), false
}

// baende are a series' books as the shelf has them now: a new one is there by itself.
func (k *KinderSpieler) baende(id string) (ds []anzeige.Ding) {
	if k.Regal == nil {
		return nil
	}
	r, err := k.Regal.Reihe(id)
	if err != nil {
		protokoll.Printf("homes: anzeige: a series: %v", err)
	}
	for _, b := range r.Buecher {
		ds = append(ds, anzeige.Ding{Art: anzeige.Buch, ID: b.ID, Titel: b.Titel})
	}
	return ds
}

// darf says whether d is what a parent chose, or a book of a series they chose.
func (k *KinderSpieler) darf(a anzeige.Anzeige, d anzeige.Ding) bool {
	return slices.Contains(a.Kinder.Dinge, d) || d.Art == anzeige.Buch && slices.ContainsFunc(a.Kinder.Dinge, func(x anzeige.Ding) bool {
		return x.Art == anzeige.Reihe && slices.Contains(k.baende(x.ID), d)
	})
}

func kinderSeite(ds []anzeige.Ding, seite int) int {
	return min(max(seite, 0), (len(ds)-1)/kinderbild.JeSeite)
}

func kinderID(d anzeige.Ding) string { return d.Art + ":" + d.ID }

// jetzt is what this display started and its speaker still has; nil when it
// is over, or somebody plays something else there by now.
func (k *KinderSpieler) jetzt(ctx context.Context, a anzeige.Anzeige, s kinderStand) *kinderbild.Stueck {
	if s.adresse == "" || !k.darf(a, s.ding) {
		return nil
	}
	st := &kinderbild.Stueck{Ding: kinderbild.Ding{ID: kinderID(s.ding), Titel: s.ding.Titel, Bild: k.cover(ctx, a.Kinder.Von, s.ding)},
		Spielt: true, Zurueck: s.folge > 0, Vor: s.mehr, Stelle: s.ab}
	var ks []buecher.Kapitel
	if s.ding.Art == anzeige.Podcast {
		st.Folge, st.Liste = s.worte.Titel, s.folge > 0 || s.mehr
	} else if b, err := k.Regal.Eines(s.ding.ID); err == nil {
		st.Dauer = b.Dauer
		if len(b.Kapitel) > 1 {
			ks = b.Kapitel
		}
	}
	defer func() { kapitelSagen(st, ks, s.fehler) }()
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
		if d.Sekunden != nil {
			st.Stelle = *d.Sekunden
		}
		st.Dauer = cmp.Or(st.Dauer, d.Lang())
	case time.Since(s.seit) < kinderStart: // it is on its way
	default:
		return nil
	}
	return st
}

// kapitelSagen adds the book's chapters to what plays: the arrows go from one to the next.
func kapitelSagen(st *kinderbild.Stueck, ks []buecher.Kapitel, fehler bool) {
	if len(ks) == 0 || fehler {
		return
	}
	for _, x := range ks {
		st.Kapitel = append(st.Kapitel, x.Start)
	}
	an := kapitelBei(ks, st.Stelle)
	st.Folge, st.Liste, st.Zurueck, st.Vor = ks[an].Titel, true, true, an+1 < len(ks)
}

// kapitelBei is the chapter second sek is in.
func kapitelBei(ks []buecher.Kapitel, sek float64) int {
	return kapitelJetzt(ks, player.Raum{Sekunden: &sek})
}

// kinderStufe is the step loudness laut (0 to 1) is, of what hoechstens % allows.
func kinderStufe(laut float64, hoechstens int) int {
	if hoechstens <= 0 {
		return 0
	}
	return min(kinderbild.Stufen, int(laut*100*kinderbild.Stufen/float64(hoechstens)+0.5))
}

// tun does what the finger is on.
func (k *KinderSpieler) tun(ctx context.Context, cfg StartConfig, a anzeige.Anzeige, f kinderbild.Feld) {
	if k.weckTun(cfg, a, f) || k.gehen(a, f) {
		return
	}
	s := k.lesen(a.ID)
	switch f.Tun {
	case kinderbild.Wach, kinderbild.Schlummer:
		k.stillen(cfg, a.ID, f.Tun == kinderbild.Schlummer)
	case kinderbild.Schalten:
		if err := anzeigeSchalten(ctx, cfg, a, f.ID); err != nil {
			protokoll.Printf("homes: anzeige %s: switching: %v", protokoll.Wort(a.ID), err)
		}
	case kinderbild.Springen:
		n, _ := strconv.Atoi(f.ID)
		k.springen(ctx, a, s, n)
	case kinderbild.Oeffnen:
		ds, _, _ := k.offen(a, s)
		i := slices.IndexFunc(ds, func(d anzeige.Ding) bool { return kinderID(d) == f.ID })
		if i < 0 {
			return
		}
		if d := ds[i]; d.Art == anzeige.Reihe {
			hier := max(0, slices.Index(k.baende(d.ID), s.ding)) // where the book is that was heard last
			k.setzen(a.ID, func(s *kinderStand) { s.reihe, s.darin = d.ID, hier/kinderbild.JeSeite })
		} else if d == s.ding && !s.fehler && k.jetzt(ctx, a, s) != nil { // it is on: only look at it
			k.setzen(a.ID, func(s *kinderStand) { s.spieler = true })
		} else {
			k.spielen(ctx, a, d, folgeWeiter)
		}
	case kinderbild.Vorige:
		k.springen(ctx, a, s, k.nachbar(ctx, a, s, -1))
	case kinderbild.Naechste:
		k.springen(ctx, a, s, k.nachbar(ctx, a, s, 1))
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

// gehen is what only turns to another page; true: it was that.
func (k *KinderSpieler) gehen(a anzeige.Anzeige, f kinderbild.Feld) bool {
	n, _ := strconv.Atoi(f.ID)
	_, _, reihe := k.offen(a, k.lesen(a.ID))
	wohin := map[string]func(*kinderStand){
		kinderbild.Reiter: func(s *kinderStand) {
			s.reiter, s.spieler = f.ID, false
			if f.ID == kinderbild.KindMedien {
				s.reiter = ""
			}
		},
		kinderbild.WeckSeite: func(s *kinderStand) { s.reiter = kinderbild.WeckSeite },
		// the house: the first page of all, from wherever
		kinderbild.Regal:   func(s *kinderStand) { s.reiter, s.spieler, s.reihe, s.seite = "", false, "", 0 },
		kinderbild.Spieler: func(s *kinderStand) { s.reiter, s.spieler, s.liste = "", true, false },
		kinderbild.Folgen:  func(s *kinderStand) { s.liste, s.zeilen = true, -1 },
		kinderbild.Seite: func(s *kinderStand) {
			switch {
			case s.reiter == kinderbild.KindRaum:
				s.raum = n
			case s.spieler:
				s.zeilen = n
			case reihe:
				s.darin = n
			default:
				s.seite = n
			}
		},
	}[f.Tun]
	if wohin != nil {
		k.setzen(a.ID, wohin)
	}
	return wohin != nil
}

// nachbar is the chapter or episode beside the one that plays; a chapter that
// is well on its way begins anew first.
func (k *KinderSpieler) nachbar(ctx context.Context, a anzeige.Anzeige, s kinderStand, d int) int {
	if s.ding.Art == anzeige.Podcast {
		return s.folge + d
	}
	st := k.jetzt(ctx, a, s)
	if st == nil || len(st.Kapitel) == 0 {
		return -1
	}
	n := 0
	for i, ab := range st.Kapitel {
		if ab <= st.Stelle+0.5 {
			n = i
		}
	}
	if d < 0 && st.Stelle-st.Kapitel[n] > kapitelVorn {
		return n
	}
	return max(0, n+d)
}

// springen goes to chapter n of the book, or plays the podcast's episode n.
func (k *KinderSpieler) springen(ctx context.Context, a anzeige.Anzeige, s kinderStand, n int) {
	if s.ding.Art == anzeige.Podcast {
		k.spielen(ctx, a, s.ding, n)
		return
	}
	b, err := k.Regal.Eines(s.ding.ID)
	if err != nil || n < 0 || n >= len(b.Kapitel) {
		return
	}
	k.setzen(a.ID, func(s *kinderStand) { s.ab = b.Kapitel[n].Start })
	k.steuern(ctx, a, s, "springen", b.Kapitel[n].Start)
}

func (k *KinderSpieler) steuern(ctx context.Context, a anzeige.Anzeige, s kinderStand, was string, wert float64) {
	if _, _, err := k.Boxen.Steuern(ctx, a.Kinder.Box, s.adresse, was, wert); err != nil {
		protokoll.Printf("homes: anzeige %s: %s: %v", protokoll.Wort(a.ID), protokoll.Wort(was), err)
	}
}

// spielen starts d, of a podcast its episode n; the picture does not wait for the speaker.
func (k *KinderSpieler) spielen(ctx context.Context, a anzeige.Anzeige, d anzeige.Ding, n int) {
	seit := time.Now()
	alt := k.lesen(a.ID)
	neu := kinderStand{seite: alt.seite, reihe: alt.reihe, darin: alt.darin, spieler: true, ding: d, seit: seit}
	st, err := k.stueck(ctx, a.Person(), d, n)
	neu.adresse, neu.worte, neu.folge, neu.mehr = st.adresse, st.worte, st.folge, st.mehr
	if err == nil {
		neu.ab = k.Mit.Ab(a.Person(), st.stelle)
	}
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
	raw, sicher, err := k.coverRoh(ctx, von, d)
	if err != nil {
		if !errors.Is(err, buecher.ErrKeinBild) {
			protokoll.Printf("homes: anzeige: a cover: %v", err)
		}
		return nil // asked again next time
	}
	m = kinderKlein(raw)
	if !sicher {
		return m
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.covers == nil || len(k.covers) > 200 {
		k.covers = map[string]image.Image{}
	}
	k.covers[id] = m
	return m
}

// coverRoh is its picture as it comes; sicher: there will be no better one.
func (k *KinderSpieler) coverRoh(ctx context.Context, von string, d anzeige.Ding) (raw []byte, sicher bool, err error) {
	sicher = true
	switch {
	case d.Art == anzeige.Reihe && k.Regal != nil:
		return k.Regal.Reihenbild(ctx, d.ID)
	case d.Art == anzeige.Buch && k.Regal != nil:
		raw, err = k.Regal.Titelbild(d.ID)
	case d.Art == anzeige.Podcast && k.Pods != nil:
		var adresse string
		if _, adresse, err = k.Pods.Podcast(ctx, d.ID); err != nil || adresse == "" {
			return nil, true, err
		}
		u, err := url.Parse(adresse)
		if err != nil {
			return nil, true, err
		}
		f := k.Pods.Fetch
		f.Max = 12 << 20
		_, _, raw, _, err = f.Get(ctx, u)
		return raw, true, err
	}
	return raw, sicher, err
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
		Dinge []azWahl `json:"dinge"`
		Boxen []azDose `json:"boxen"`
		Stumm []string `json:"stumm,omitempty"` // podcasts, buecher, boxen, suche: not reached, never shown as empty
	}
	// azWahl is one of them: Unter says more, Gruppe is vorschlag or suche, Reihe the series a book is of.
	azWahl struct {
		anzeige.Ding
		Unter  string `json:"unter,omitempty"`
		Gruppe string `json:"gruppe,omitempty"`
		Reihe  string `json:"reihe,omitempty"`
	}
	azKinder struct {
		Box   string         `json:"box"`
		Laut  int            `json:"laut"`
		Dinge []anzeige.Ding `json:"dinge"`
	}
)

// auswahl is what person may choose from, and what the directories have for suche.
func (k *KinderSpieler) auswahl(ctx context.Context, person, suche string) *azAuswahl {
	out := &azAuswahl{Dinge: []azWahl{}, Boxen: []azDose{}}
	stumm := func(was string, err error) {
		if err != nil {
			protokoll.Printf("homes: anzeigen: %s: %v", protokoll.Wort(was), err)
			out.Stumm = append(out.Stumm, was)
		}
	}
	if k.Pods != nil {
		out.podcasts(ctx, k.Pods, person, suche, stumm)
	}
	if k.Regal != nil {
		bs, err := k.Regal.Alle()
		stumm("buecher", err)
		out.buecher(bs)
	}
	boxen, err := k.Boxen.Alle(ctx)
	stumm("boxen", err)
	for _, b := range boxen {
		out.Boxen = append(out.Boxen, azDose{ID: b.ID, Name: strings.TrimSpace(b.Name), Raum: b.Raum})
	}
	return out
}

// podcasts are person's own, then the free series for children, then what was found.
func (w *azAuswahl) podcasts(ctx context.Context, s *podcasts.Service, person, suche string, stumm func(string, error)) {
	dazu := func(gruppe, feed, titel string, unter ...string) {
		if !slices.ContainsFunc(w.Dinge, func(w azWahl) bool { return podcasts.Derselbe(w.ID, feed) }) {
			w.Dinge = append(w.Dinge, azWahl{Ding: anzeige.Ding{Art: anzeige.Podcast, ID: feed, Titel: titel}, Gruppe: gruppe, Unter: strings.Join(unter, " · ")})
		}
	}
	abos, err := s.Meine(person)
	stumm("podcasts", err)
	for _, a := range abos {
		dazu("", a.Feed, a.Title)
	}
	for _, v := range podcasts.FuerKinder() {
		dazu("vorschlag", v.Feed, v.Titel, v.Von, v.Was)
	}
	if suche == "" {
		return
	}
	gefunden, err := s.Suchen(ctx, person, suche)
	stumm("suche", err)
	for i, d := range w.Dinge { // what one has already is an answer, too
		if slices.ContainsFunc(gefunden, func(g podcasts.Gefunden) bool { return podcasts.Derselbe(g.Feed, d.ID) }) {
			w.Dinge[i].Gruppe = "suche"
		}
	}
	for _, g := range gefunden[:min(len(gefunden), kinderTreffer)] {
		var unter []string
		if g.Von != "" {
			unter = append(unter, g.Von)
		}
		if g.Folgen > 0 {
			unter = append(unter, strconv.Itoa(g.Folgen)+" Folgen")
		}
		dazu("suche", g.Feed, g.Titel, unter...)
	}
}

// buecher are the series, then every book.
func (w *azAuswahl) buecher(bs []buecher.Buch) {
	in := map[string]string{}
	for _, r := range buecher.Reihen(bs) {
		w.Dinge = append(w.Dinge, azWahl{Ding: anzeige.Ding{Art: anzeige.Reihe, ID: r.ID, Titel: r.Name}, Unter: strconv.Itoa(len(r.Buecher)) + " Hörbücher, neue kommen von selbst dazu"})
		for _, b := range r.Buecher {
			in[b.ID] = r.ID
		}
	}
	for _, b := range bs {
		w.Dinge = append(w.Dinge, azWahl{Ding: anzeige.Ding{Art: anzeige.Buch, ID: b.ID, Titel: b.Titel}, Reihe: in[b.ID]})
	}
}

// waehlen makes the display id a child's player as person asks: of the
// shelf, and of any podcast there is.
func (k *KinderSpieler) waehlen(ctx context.Context, st *anzeige.Store, person, id string, will *azKinder) error {
	if will == nil {
		return st.FuerKinder(id, nil)
	}
	da := k.auswahl(ctx, person, "")
	for _, a := range st.Alle() {
		if a.ID != id || a.Kinder == nil {
			continue
		}
		for _, d := range a.Kinder.Dinge {
			da.Dinge = append(da.Dinge, azWahl{Ding: d})
		}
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
		i := slices.IndexFunc(da.Dinge, func(x azWahl) bool { return x.Art == d.Art && x.ID == d.ID })
		switch {
		case i >= 0:
			d = da.Dinge[i].Ding // its title as the shelf has it
		case d.Art == anzeige.Podcast && k.Pods != nil: // one that was found
			titel, err := k.Pods.Titel(ctx, d.ID)
			if err != nil {
				protokoll.Printf("homes: anzeigen: a podcast that was found: %v", err)
				return anzeige.ErrWeg
			}
			d.Titel = titel
		default:
			return anzeige.ErrWeg
		}
		neu.Dinge = append(neu.Dinge, d)
	}
	return st.FuerKinder(id, neu)
}
