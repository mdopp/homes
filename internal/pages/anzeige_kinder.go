package pages

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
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
	weckKopf = "X-Homes-Wecken"
	// ruhtKopf says that the picture is the one of a reader asleep, and where it
	// may write that it wakes up; without it the radio stays on.
	ruhtKopf    = "X-Homes-Ruht"
	kinderSchau = 30 * time.Second // how far it is, while it plays

	saysKinderNicht = "Das geht gerade nicht."
)

// kinderStand is where one display is, in memory: after a restart it shows the covers.
type kinderStand struct {
	reiter  string // kinderbild.KindRaum, KindUhr, WeckSeite; "": what there is to hear
	raum    int    // the page of the room's things
	seite   int
	reihe   string // the series that is open, or the podcast
	darin   int    // and the page in it
	spieler bool   // it shows what plays, not the covers
	ding    anzeige.Ding
	folge   int // of the podcast's episodes, 0 the newest
	adresse string
	worte   player.Worte
	seit    time.Time // started just now: the speaker needs a moment
	ab      float64   // where it began, until the speaker says where it is
	fehler  bool
	mehr    bool              // there is an older episode
	liste   bool              // the chapters are open
	folgt   *podcasts.Folge   // the episode that plays; nil: a book
	kapitel []buecher.Kapitel // of the episode that plays, once they are known
	weck    *anzeige.Wecker   // as it is being set; it holds with „Fertig“
	zeilen  int               // their page; -1: where it plays
	ruhte   []kinderbild.Feld // of the picture it fell asleep with
}

// KinderSpieler is what the displays of children show and play.
type KinderSpieler struct {
	Boxen *player.Lautsprecher
	Pods  *podcasts.Service // nil: no podcasts
	Regal *buecher.Regal    // nil: no audiobooks
	Mit   *player.Mitschrift
	Ruf   time.Duration // from one call of an alarm to the next; 0: weckRuf

	holt   sync.Map // what is being fetched ahead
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
		if t.Taste == tasteRuht {
			k.ruhen(w, r, cfg, a)
			return
		}
		_, felder := k.malen(ctx, cfg, a)
		if t.Taste != "" {
			k.taste(ctx, cfg, a, t.Taste)
		} else if f, ok := k.gemeint(a.ID, t, felder); ok {
			k.tun(ctx, cfg, a, f.Bei(t.X))
		}
		if neu := cfg.Anzeigen.Alle(); slices.ContainsFunc(neu, func(x anzeige.Anzeige) bool { return x.ID == a.ID }) {
			a = neu[slices.IndexFunc(neu, func(x anzeige.Anzeige) bool { return x.ID == a.ID })]
		}
	}
	bild, _ := k.malen(ctx, cfg, a)
	k.weiter(ctx, w.Header(), cfg, a)
	bildSagen(w, r, bild)
}

// ruhen answers a reader that wants to turn its radio off (owner 2026-12-30:
// „Kann es sein dass der Kobo irgendwann einschläft und wir das nicht
// zeigen?“): the first page with a moon, where nothing is that gets old. While
// something plays, an alarm rings or the clock is seen it gets no leave.
func (k *KinderSpieler) ruhen(w http.ResponseWriter, r *http.Request, cfg StartConfig, a anzeige.Anzeige) {
	ctx := r.Context()
	if k.weiter(ctx, w.Header(), cfg, a); w.Header().Get(schlafKopf) == "" {
		bild, _ := k.malen(ctx, cfg, a)
		bildSagen(w, r, bild)
		return
	}
	k.setzen(a.ID, func(s *kinderStand) {
		s.reiter, s.reihe, s.seite, s.spieler, s.liste, s.weck = "", "", 0, false, false, nil
	})
	bild, felder := k.malen(ctx, cfg, a)
	k.setzen(a.ID, func(s *kinderStand) { s.ruhte = felder })
	wo := kinderbild.Ruht(bild)
	w.Header().Set(ruhtKopf, fmt.Sprint(wo.Min.X, wo.Min.Y, wo.Max.X, wo.Max.Y))
	bildSagen(w, r, bild)
}

// gemeint is the field a finger meant. One that woke the reader saw the old
// picture: it counts if the page still offers the same.
func (k *KinderSpieler) gemeint(id string, t tipp, felder []kinderbild.Feld) (kinderbild.Feld, bool) {
	if !t.Ruhte {
		return kinderbild.Wo(felder, t.X, t.Y)
	}
	f, ok := kinderbild.Wo(k.lesen(id).ruhte, t.X, t.Y)
	return f, ok && slices.ContainsFunc(felder, func(g kinderbild.Feld) bool { return g.Tun == f.Tun && g.ID == f.ID })
}

// weiter says when the picture is another one, and when the radio may rest.
func (k *KinderSpieler) weiter(ctx context.Context, kopf http.Header, cfg StartConfig, a anzeige.Anzeige) {
	now, _ := cfg.clock()
	s, um := k.lesen(a.ID), k.naechster(a, now)
	wieder := kinderSchau
	if s.reiter == kinderbild.KindUhr || k.klingelt(a.ID) {
		wieder = now.Truncate(time.Minute).Add(time.Minute).Sub(now)
	} else if st := k.jetzt(ctx, a, s); st == nil || !st.Spielt {
		kopf.Set(schlafKopf, kinderSchlaf) // no clock and no bar is seen that would stand still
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
	Ruhte bool // it woke the reader: the finger saw the picture with the moon
}

const tasteKurz, tasteLang, tasteRuht = "kurz", "lang", "ruht"

func kinderFinger(w http.ResponseWriter, r *http.Request) (t tipp, ok bool) {
	if r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&t) != nil || t.Taste != "" && !slices.Contains([]string{tasteKurz, tasteLang, tasteRuht}, t.Taste) {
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
		return kinderbild.WeckStellen(k.weckEntwurf(a, s, now))
	}
	jetzt := k.jetzt(ctx, a, s)
	switch {
	case s.reiter == kinderbild.KindRaum:
		return k.raum(ctx, cfg, a, s, jetzt)
	case s.spieler && s.liste && jetzt != nil && len(jetzt.Kapitel) > 0:
		zs, an := k.zeilen(s, jetzt)
		return kinderbild.Liste(*jetzt, zs, an, s.zeilen)
	case s.spieler && jetzt != nil:
		return kinderbild.Spielt(*jetzt)
	}
	ds, seite, kopf := k.offen(ctx, a, s)
	gehoert := k.gehoert(a)
	dinge := make([]kinderbild.Ding, len(ds))
	var wg sync.WaitGroup
	for i, d := range ds {
		dinge[i] = kinderbild.Ding{ID: kinderID(d.Ding), Titel: d.Titel, Mehrere: d.Art == anzeige.Reihe}
		if kopf == "" && d.Art == anzeige.Podcast {
			dinge[i].Mehrere = true
			if i/kinderbild.JeSeite == seite {
				k.vorholen(ctx, d.ID, func(ctx context.Context) {
					fs := k.folgen(ctx, d.Ding)
					for _, f := range fs[:min(len(fs), kinderbild.JeSeite)] {
						k.cover(ctx, f)
					}
				})
			}
		}
		if d.Art == anzeige.Buch || d.Art == folgeArt {
			dinge[i].Weit = gehoert[d.ID]
		}
		switch i / kinderbild.JeSeite {
		case seite: // only what is seen
			wg.Go(func() { dinge[i].Bild = k.cover(ctx, d) })
		case seite + 1: // and what is likely next, for nobody to wait for
			k.vorholen(ctx, kinderID(d.Ding), func(ctx context.Context) { k.cover(ctx, d) })
		}
	}
	wg.Wait()
	return kinderbild.Covers(dinge, seite, jetzt, kopf)
}

// gehoert is how much of each book and each episode the person has heard, by its id.
func (k *KinderSpieler) gehoert(a anzeige.Anzeige) map[string]float64 {
	out := map[string]float64{}
	if k.Mit == nil {
		return out
	}
	weit := func(id string, st player.Stelle, dauer float64) {
		if st.Fertig {
			out[id] = 1
		} else if dauer = cmp.Or(dauer, st.Dauer); dauer > 0 {
			out[id] = min(0.99, st.Sekunden/dauer)
		}
	}
	if k.Regal != nil {
		bs, err := k.Mit.Stellen.Buecher(a.Person())
		if err != nil {
			protokoll.Printf("homes: anzeige: the places: %v", err)
		}
		for _, b := range bs {
			if b.Stelle != nil {
				weit(b.ID, *b.Stelle, b.Dauer)
			}
		}
	}
	fs, err := k.Mit.Stellen.Folgen(a.Person())
	if err != nil {
		protokoll.Printf("homes: anzeige: the places: %v", err)
	}
	for _, f := range fs {
		weit(f.Folge, f, 0)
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

// kapitel are those of what plays; nil: it has none, or nobody knows yet.
func (k *KinderSpieler) kapitel(s kinderStand) []buecher.Kapitel {
	if s.ding.Art == anzeige.Podcast {
		return s.kapitel
	}
	if b, err := k.Regal.Eines(s.ding.ID); err == nil && len(b.Kapitel) > 1 {
		return b.Kapitel
	}
	return nil
}

// zeilen are the chapters of what plays, and which one is on.
func (k *KinderSpieler) zeilen(s kinderStand, jetzt *kinderbild.Stueck) (zs []kinderbild.Zeile, an int) {
	ks := k.kapitel(s)
	an = kapitelBei(ks, jetzt.Stelle)
	for i, x := range ks {
		zs = append(zs, kinderbild.Zeile{ID: strconv.Itoa(i), Text: x.Titel, Gehoert: i < an})
	}
	return zs, an
}

// kapitelHolen asks for the chapters of the episode f that was started at seit;
// it plays meanwhile.
func (k *KinderSpieler) kapitelHolen(ctx context.Context, id string, seit time.Time, f podcasts.Folge) {
	ctx, ende := context.WithTimeout(ctx, kinderStart)
	defer ende()
	var ks []buecher.Kapitel
	for _, x := range k.Pods.Kapitel(ctx, f) {
		ks = append(ks, buecher.Kapitel{Start: x.Start, Titel: x.Titel})
	}
	k.setzen(id, func(s *kinderStand) {
		if s.seit.Equal(seit) {
			s.kapitel = ks
		}
	})
}

// folgeArt is an episode among the things on the screen; no parent chooses one.
const folgeArt = "folge"

// kinderDing is a thing with a cover: chosen by a parent, or in a series.
type kinderDing struct {
	anzeige.Ding
	feed string // an episode's podcast
	bild string // and its own picture's address
}

// offen are the covers that are seen: everything, or what is in the series or
// the podcast kopf (owner 2026-12-30: „podcasts scheinen immer nur die neueste
// folge dazustellen, nicht etwas aus der reihe“).
func (k *KinderSpieler) offen(ctx context.Context, a anzeige.Anzeige, s kinderStand) (ds []kinderDing, seite int, kopf string) {
	seiteVon := func(n int) int { return min(max(n, 0), (len(ds)-1)/kinderbild.JeSeite) }
	if i := slices.IndexFunc(a.Kinder.Dinge, func(d anzeige.Ding) bool { return s.reihe != "" && kinderID(d) == s.reihe }); i >= 0 {
		switch d := a.Kinder.Dinge[i]; d.Art {
		case anzeige.Reihe:
			for _, b := range k.baende(d.ID) {
				ds = append(ds, kinderDing{Ding: b})
			}
		case anzeige.Podcast:
			ds = k.folgen(ctx, d)
		}
		if len(ds) > 0 {
			return ds, seiteVon(s.darin), a.Kinder.Dinge[i].Titel
		}
	}
	for _, d := range a.Kinder.Dinge {
		ds = append(ds, kinderDing{Ding: d})
	}
	return ds, seiteVon(s.seite), ""
}

// vorholen does f beside what is asked, for nobody to wait for it later; what
// is fetched already is not fetched twice.
func (k *KinderSpieler) vorholen(ctx context.Context, was string, f func(context.Context)) {
	if _, laeuft := k.holt.LoadOrStore(was, true); laeuft {
		return
	}
	go func() {
		defer k.holt.Delete(was)
		ctx, ende := context.WithTimeout(context.WithoutCancel(ctx), kinderStart)
		defer ende()
		f(ctx)
	}()
}

// folgen are the podcast's episodes, the newest first.
func (k *KinderSpieler) folgen(ctx context.Context, d anzeige.Ding) (ds []kinderDing) {
	if k.Pods == nil {
		return nil
	}
	fs, _, err := k.Pods.Podcast(ctx, d.ID)
	if err != nil {
		protokoll.Printf("homes: anzeige: a podcast's episodes: %v", err)
	}
	for _, f := range fs {
		ds = append(ds, kinderDing{anzeige.Ding{Art: folgeArt, ID: f.ID, Titel: f.Titel}, d.ID, f.Bild})
	}
	return ds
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

func kinderID(d anzeige.Ding) string { return d.Art + ":" + d.ID }

// jetzt is what this display started and its speaker still has; nil when it
// is over, or somebody plays something else there by now.
func (k *KinderSpieler) jetzt(ctx context.Context, a anzeige.Anzeige, s kinderStand) *kinderbild.Stueck {
	if s.adresse == "" || !k.darf(a, s.ding) {
		return nil
	}
	d := kinderDing{Ding: s.ding}
	if s.folgt != nil {
		d = kinderDing{anzeige.Ding{Art: folgeArt, ID: s.folgt.ID}, s.ding.ID, s.folgt.Bild}
	}
	st := &kinderbild.Stueck{Ding: kinderbild.Ding{ID: kinderID(s.ding), Titel: s.ding.Titel, Bild: k.cover(ctx, d)},
		Spielt: true, Zurueck: s.folge > 0, Vor: s.mehr, Stelle: s.ab}
	_, st.Liste = k.reiheVon(a, s.ding)
	ks := k.kapitel(s)
	if s.ding.Art == anzeige.Podcast {
		st.Titel, st.Folge = cmp.Or(s.worte.Titel, st.Titel), s.ding.Titel // a chapter takes the second line
		if s.folgt != nil {
			st.Dauer = s.folgt.Dauer
		}
	} else if b, err := k.Regal.Eines(s.ding.ID); err == nil {
		st.Dauer = b.Dauer
	}
	defer func() { kapitelSagen(st, ks, s.fehler) }()
	if s.fehler {
		st.Folge, st.Spielt = saysKinderNicht, false
		return st
	}
	dort, _, err := k.Boxen.Steuern(ctx, a.Kinder.Box, s.adresse, "stand", 0)
	switch {
	case err == nil && dort.Da:
		st.Spielt = dort.Spielt
		if dort.Laut != nil {
			st.Laut = kinderStufe(*dort.Laut, a.Kinder.Laut)
		}
		if dort.Sekunden != nil {
			st.Stelle = *dort.Sekunden
		}
		st.Dauer = cmp.Or(st.Dauer, dort.Lang())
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
		k.zuKapitel(ctx, a, s, n)
	case kinderbild.Zeit:
		weit, _ := strconv.ParseFloat(f.ID, 64)
		if st := k.jetzt(ctx, a, s); st != nil && st.Dauer > zeitEnde {
			k.zuStelle(ctx, a, s, min(weit*st.Dauer, st.Dauer-zeitEnde)) // the very end would only be over
		}
	case kinderbild.Folgen:
		if d, ok := k.reiheVon(a, s.ding); ok && len(k.kapitel(s)) == 0 {
			k.oeffnen(ctx, a, s, kinderDing{Ding: d}, 0)
			return
		}
		k.setzen(a.ID, func(s *kinderStand) { s.liste, s.zeilen = true, -1 })
	case kinderbild.Oeffnen:
		ds, _, _ := k.offen(ctx, a, s)
		i := slices.IndexFunc(ds, func(d kinderDing) bool { return kinderID(d.Ding) == f.ID })
		if i < 0 {
			return
		}
		k.oeffnen(ctx, a, s, ds[i], i)
	case kinderbild.Vorige:
		k.springen(ctx, a, s, -1)
	case kinderbild.Naechste:
		k.springen(ctx, a, s, 1)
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
	wohin := map[string]func(*kinderStand){
		kinderbild.Reiter: func(s *kinderStand) {
			s.reiter, s.spieler, s.weck = f.ID, false, nil
			if f.ID == kinderbild.KindMedien {
				s.reiter = ""
			}
		},
		// the house: the first page of all, from wherever
		kinderbild.Regal:   func(s *kinderStand) { s.reiter, s.spieler, s.reihe, s.seite, s.weck = "", false, "", 0, nil },
		kinderbild.Spieler: func(s *kinderStand) { s.reiter, s.spieler, s.liste = "", true, false },
		kinderbild.Seite: func(s *kinderStand) {
			switch {
			case s.reiter == kinderbild.KindRaum:
				s.raum = n
			case s.spieler:
				s.zeilen = n
			case s.reihe != "":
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

// springen goes d chapters on, or episodes where there are none; a chapter that
// is well on its way begins anew first.
func (k *KinderSpieler) springen(ctx context.Context, a anzeige.Anzeige, s kinderStand, d int) {
	ks := k.kapitel(s)
	if len(ks) == 0 {
		if s.ding.Art == anzeige.Podcast {
			k.spielen(ctx, a, s.ding, max(0, s.folge+d))
		}
		return
	}
	st := k.jetzt(ctx, a, s)
	if st == nil {
		return
	}
	n := kapitelBei(ks, st.Stelle)
	if d > 0 || st.Stelle-ks[n].Start <= kapitelVorn {
		n = max(0, n+d)
	}
	k.zuKapitel(ctx, a, s, n)
}

func (k *KinderSpieler) zuKapitel(ctx context.Context, a anzeige.Anzeige, s kinderStand, n int) {
	ks := k.kapitel(s)
	if n < 0 || n >= len(ks) {
		return
	}
	k.zuStelle(ctx, a, s, ks[n].Start)
}

const zeitEnde = 10 // seconds that are left at least after a finger on the bar

func (k *KinderSpieler) zuStelle(ctx context.Context, a anzeige.Anzeige, s kinderStand, sek float64) {
	k.setzen(a.ID, func(s *kinderStand) { s.ab = sek })
	k.steuern(ctx, a, s, "springen", sek)
}

// reiheVon is the podcast or the series that what plays is of.
func (k *KinderSpieler) reiheVon(a anzeige.Anzeige, das anzeige.Ding) (anzeige.Ding, bool) {
	i := slices.IndexFunc(a.Kinder.Dinge, func(d anzeige.Ding) bool {
		return d.Art == anzeige.Podcast && d == das || d.Art == anzeige.Reihe && slices.Contains(k.baende(d.ID), das)
	})
	if i < 0 {
		return anzeige.Ding{}, false
	}
	return a.Kinder.Dinge[i], true
}

func (k *KinderSpieler) steuern(ctx context.Context, a anzeige.Anzeige, s kinderStand, was string, wert float64) {
	if _, _, err := k.Boxen.Steuern(ctx, a.Kinder.Box, s.adresse, was, wert); err != nil {
		protokoll.Printf("homes: anzeige %s: %s: %v", protokoll.Wort(a.ID), protokoll.Wort(was), err)
	}
}

// oeffnen is a finger on the cover d, the i-th that is seen: a series and a
// podcast show what is in them, where it was heard last; the rest plays.
func (k *KinderSpieler) oeffnen(ctx context.Context, a anzeige.Anzeige, s kinderStand, d kinderDing, i int) {
	hier := -1
	switch d.Art {
	case anzeige.Reihe:
		hier = max(0, slices.Index(k.baende(d.ID), s.ding))
	case anzeige.Podcast:
		if fs := k.folgen(ctx, d.Ding); len(fs) > 0 {
			mitten := k.Mit.Zuletzt(a.Person(), d.ID)
			if d.Ding == s.ding && s.folgt != nil { // what plays now
				mitten = s.folgt.ID
			}
			hier = max(0, slices.IndexFunc(fs, func(x kinderDing) bool { return x.ID == mitten }))
		}
	}
	das, n := d.Ding, folgeWeiter
	if d.Art == folgeArt {
		das, n = anzeige.Ding{Art: anzeige.Podcast, ID: d.feed}, i
		if j := slices.IndexFunc(a.Kinder.Dinge, func(x anzeige.Ding) bool { return x.Art == das.Art && x.ID == das.ID }); j >= 0 {
			das = a.Kinder.Dinge[j]
		}
	}
	switch {
	case hier >= 0:
		k.setzen(a.ID, func(s *kinderStand) { s.reihe, s.darin, s.spieler = kinderID(d.Ding), hier/kinderbild.JeSeite, false })
	case das == s.ding && (n == folgeWeiter || n == s.folge) && !s.fehler && k.jetzt(ctx, a, s) != nil: // it is on: only look at it
		k.setzen(a.ID, func(s *kinderStand) { s.spieler, s.liste = true, false })
	default:
		k.spielen(ctx, a, das, n)
	}
}

// spielen starts d, of a podcast its episode n; the picture does not wait for the speaker.
func (k *KinderSpieler) spielen(ctx context.Context, a anzeige.Anzeige, d anzeige.Ding, n int) {
	seit := time.Now()
	alt := k.lesen(a.ID)
	neu := kinderStand{seite: alt.seite, reihe: alt.reihe, darin: alt.darin, spieler: true, ding: d, seit: seit}
	st, err := k.stueck(ctx, a.Person(), d, n)
	neu.adresse, neu.worte, neu.folge, neu.mehr, neu.folgt = st.adresse, st.worte, st.folge, st.mehr, st.folgt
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
	if st.folgt != nil {
		go k.kapitelHolen(context.WithoutCancel(ctx), a.ID, seit, *st.folgt)
	}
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
	folgt   *podcasts.Folge // the episode; nil: a book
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
		player.Stelle{Feed: d.ID, Folge: fs[n].ID, Titel: fs[n].Titel, Dauer: fs[n].Dauer}, n, n < len(fs)-1, &fs[n]}, nil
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
func (k *KinderSpieler) cover(ctx context.Context, d kinderDing) image.Image {
	if d.Art == folgeArt && d.bild == "" {
		d = kinderDing{Ding: anzeige.Ding{Art: anzeige.Podcast, ID: d.feed}}
	}
	id := kinderID(d.Ding)
	k.mu.Lock()
	m, da := k.covers[id]
	k.mu.Unlock()
	if da {
		return m
	}
	ctx, ende := context.WithTimeout(ctx, 8*time.Second)
	defer ende()
	raw, sicher, err := k.coverRoh(ctx, d)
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
func (k *KinderSpieler) coverRoh(ctx context.Context, d kinderDing) (raw []byte, sicher bool, err error) {
	sicher = true
	switch {
	case d.Art == anzeige.Reihe && k.Regal != nil:
		return k.Regal.Reihenbild(ctx, d.ID)
	case d.Art == anzeige.Buch && k.Regal != nil:
		raw, err = k.Regal.Titelbild(d.ID)
	case (d.Art == anzeige.Podcast || d.Art == folgeArt) && k.Pods != nil:
		adresse := d.bild
		if adresse != "" {
		} else if _, adresse, err = k.Pods.Podcast(ctx, d.ID); err != nil || adresse == "" {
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
