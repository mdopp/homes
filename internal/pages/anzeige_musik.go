package pages

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"math"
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

// eher puts what is so before what is not.
func eher(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	}
	return 1
}

func anzeigeLaeuft(ctx context.Context, cfg StartConfig, raum string) (*azLaeuft, error) {
	if cfg.GastMusik == nil || cfg.GastMusik.Boxen == nil {
		return nil, nil
	}
	if s, da := cfg.GastMusik.begonnen(raum); da {
		l := &azLaeuft{Raum: raum, Titel: s.titel, Von: cmp.Or(s.wort, "Startet …"), Spielt: true, Hier: true, Wartet: true}
		if s.nein {
			l.Von, l.Spielt = cmp.Or(s.wort, "Das geht gerade nicht. Versuch es noch einmal."), false
		}
		return l, nil
	}
	alle, err := cfg.GastMusik.Boxen.Raeume(ctx)
	if err != nil || len(alle) == 0 {
		return nil, err
	}
	reg, _ := cfg.HA.CachedRegistry(ctx)
	hier := func(b player.Raum) bool { return raum != "" && reg.Rooms[b.ID] == raum }
	// what plays, of that what was last begun here, of that the room's standard
	slices.SortStableFunc(alle, func(a, b player.Raum) int {
		return cmp.Or(eher(a.Spielt, b.Spielt), cmp.Compare(b.Seit, a.Seit), eher(a.Standard, b.Standard))
	})
	i := slices.IndexFunc(alle, hier)
	b := alle[max(0, i)]
	out := &azLaeuft{Raum: cmp.Or(reg.Rooms[b.ID], b.Name), Titel: b.Titel, Von: b.Von, Spielt: b.Spielt, Hier: i >= 0, dort: b, Film: b.Art == player.ArtAndere && b.Inhalt != "music"}
	if out.Hier {
		h := sha256.Sum256([]byte(b.Spieler + "\n" + b.Titel + "\n" + b.Von))
		if ks := kapitel(cfg, b); len(ks) > 0 {
			out.Von, out.Vor, out.Folge = ks[kapitelJetzt(ks, b)].Titel, b.Springt, true
		}
		out.Folge = out.Folge || b.Liste
		out.Vor, out.Laut, out.Bild = out.Vor || b.Liste, b.Laut != nil, hex.EncodeToString(h[:6])
		out.Sender = b.Sender
		if out.Film { // else the choice of speakers below it names the one that plays (owner 2026-12-29)
			if boxen, _ := raumBoxen(ctx, cfg, raum); len(boxen) > 1 {
				out.Box = b.Name
			}
		}
		if b.Laut != nil {
			n := int(math.Round(*b.Laut * 100))
			out.Stufe = &n
		}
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
	case "pause", "weiter":
	case "vor", "zurueck":
		if ks := kapitel(cfg, l.dort); len(ks) > 0 {
			i := kapitelJetzt(ks, l.dort)
			if was == "vor" {
				if i++; i == len(ks) {
					return player.ErrNichts
				}
			} else if l.dort.Sekunden != nil && *l.dort.Sekunden-ks[i].Start < kapitelVorn {
				i = max(0, i-1)
			}
			was, wert = "springen", ks[i].Start
		}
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
	holt string    // the one being fetched
	erst time.Time // it did not come: not asked before then
}

const (
	coverWart  = 300 * time.Millisecond // so long a page waits for its cover
	coverKommt = 1500 * time.Millisecond
	coverRuht  = 30 * time.Second
)

// gleich is the cover, if it comes at once; kommt says that it is still being
// fetched: the page stands without it, and the next one has it.
func (c *raumCovers) gleich(ctx context.Context, cfg StartConfig, l *azLaeuft) (m image.Image, kommt bool) {
	c.mu.Lock()
	_, da := c.roh[l.Bild]
	m = c.bild[l.Bild]
	holt, ruht := c.holt == l.Bild, time.Now().Before(c.erst)
	if !da && !holt && !ruht {
		c.holt = l.Bild
	}
	c.mu.Unlock()
	if da || holt || ruht {
		return m, holt && !da
	}
	fertig := make(chan image.Image, 1)
	go func() {
		_, m := c.holen(context.WithoutCancel(ctx), cfg, l)
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.holt == l.Bild {
			c.holt = ""
		}
		if _, da := c.roh[l.Bild]; !da {
			c.erst = time.Now().Add(coverRuht)
		}
		fertig <- m
	}()
	select {
	case m = <-fertig:
		return m, false
	case <-time.After(coverWart):
		return nil, true
	}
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
func (c *raumCovers) musik(ctx context.Context, cfg StartConfig, l *azLaeuft) (out *kinderbild.RaumMusik, kommt bool) {
	if l == nil || !l.Hier {
		return nil, false
	}
	if l.Wartet {
		return &kinderbild.RaumMusik{Titel: l.Titel, Von: l.Von, Spielt: l.Spielt, Wartet: true}, false
	}
	m, kommt := c.gleich(ctx, cfg, l)
	out = &kinderbild.RaumMusik{Titel: l.Titel, Von: l.Von, Sender: l.Sender, Box: l.Box, Bild: m, Spielt: l.Spielt, Vor: l.Vor, Laut: l.Laut, Film: l.Film}
	if l.Stufe != nil {
		out.Stufe = *l.Stufe
	}
	return out, kommt
}

// musikWort is the order behind a sign of the picture.
var musikWort = map[string]string{kinderbild.Pause: "pause", kinderbild.Weiter: "weiter", kinderbild.Vorige: "zurueck", kinderbild.Naechste: "vor",
	kinderbild.Lauter: "lauter", kinderbild.Leiser: "leiser"}

// --- what there is to hear ---

// azHoeren is what the room's speaker can be given: the household's stations. A
// display in a shared room is nobody's (owner 2026-12-29): nobody's playlists,
// and no audiobook, whose place would be somebody's. One that belongs to a
// person has theirs in Listen, each with something in it, the stations last.
type azHoeren struct {
	Boxen  []azDing `json:"boxen,omitempty"` // where there is a choice: the room's speakers, Box first
	Box    string   `json:"box"`             // the speaker's name; "": the room has none
	Sender []azDing `json:"sender"`
	Listen []azArt  `json:"listen,omitempty"`
	Stumm  []string `json:"stumm,omitempty"` // boxen, sender, playlists, buecher, podcasts: not reached, never shown as none
}

// azArt is one kind of it.
type azArt struct {
	ID    string   `json:"id"`
	Text  string   `json:"text"`
	Dinge []azDing `json:"dinge"`
}

// eigenes is one person's, with the playlists' songs.
type eigenes struct {
	listen []azArt
	stumm  []string
	lieder map[string][]string
	bis    time.Time
}

const eigenesGilt = time.Minute

type raumBeginn struct {
	titel string
	wort  string // "": it starts, or it did not
	seit  time.Time
	nein  bool
}

func (m *GastMusik) begonnen(raum string) (raumBeginn, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, da := m.beginnt[raum]
	return s, da && (!s.nein || time.Since(s.seit) < spielenNein)
}

// raumBoxen are the speakers a room's display plays on, the one it takes by
// itself first: the one that plays, so the page names one speaker and no
// second; else the room's standard (owner 2026-12-29), without one the one
// named like the room, else a Google one. Never none without an error.
func raumBoxen(ctx context.Context, cfg StartConfig, raum string) ([]player.Box, error) {
	alle, err := cfg.GastMusik.Boxen.MusikAlle(ctx)
	alle = slices.DeleteFunc(alle, func(b player.Box) bool { return raum == "" || b.Raum != raum })
	if len(alle) == 0 {
		return nil, cmp.Or(err, player.ErrKeinLautsprecher)
	}
	spielt := map[string]bool{}
	if rs, err := cfg.GastMusik.Boxen.Raeume(ctx); err == nil {
		for _, r := range rs {
			spielt[r.ID] = r.Spielt
		}
	}
	rang := func(b player.Box) int {
		switch {
		case spielt[b.ID]:
			return -2
		case b.Standard:
			return -1
		case strings.EqualFold(strings.TrimSpace(b.Name), strings.TrimSpace(raum)):
			return 0
		case b.Google:
			return 1
		}
		return 2
	}
	slices.SortStableFunc(alle, func(a, b player.Box) int { return cmp.Compare(rang(a), rang(b)) })
	return alle, nil
}

// konto is the login a display belongs to, while that account is there.
func konto(cfg StartConfig, a anzeige.Anzeige) string {
	if k := a.Konto(); k != "" && !cfg.Samba.Fort(k) {
		return k
	}
	return ""
}

// eigenesVon is what person has to hear, what they are in the middle of first.
func (m *GastMusik) eigenesVon(ctx context.Context, cfg StartConfig, person string) eigenes {
	m.mu.Lock()
	e, da := m.eigenes[person]
	m.mu.Unlock()
	if da && time.Now().Before(e.bis) {
		return e
	}
	e = eigenes{lieder: map[string][]string{}, bis: time.Now().Add(eigenesGilt)}
	dazu := func(art, text string, ds []azDing, err error) {
		if err != nil {
			protokoll.Printf("homes: anzeige: %s: %v", protokoll.Wort(art), err)
			e.stumm, e.bis = append(e.stumm, art), time.Time{}
		}
		if len(ds) > 0 {
			e.listen = append(e.listen, azArt{art, text, ds})
		}
	}
	var ds []azDing
	if m.Listen != nil {
		ps, err := m.Listen(ctx, person)
		for _, p := range ps {
			if len(p.Lieder) > 0 {
				ds = append(ds, azDing{ID: kinderbild.Playlists + ":" + p.ID, Text: p.Name})
				e.lieder[p.ID] = p.Lieder[:min(len(p.Lieder), gastLieder)]
			}
		}
		dazu(kinderbild.Playlists, "Playlists", ds, err)
	}
	if k := cfg.Kinder; k != nil {
		bs, err := k.Mit.Stellen.Buecher(person)
		mitten := func(b player.Buch) int64 {
			if b.Stelle == nil || b.Stelle.Fertig {
				return 0
			}
			return b.Stelle.Am
		}
		slices.SortStableFunc(bs, func(a, b player.Buch) int { return cmp.Compare(mitten(b), mitten(a)) })
		ds = nil
		for _, b := range bs {
			ds = append(ds, azDing{ID: kinderbild.Buecher + ":" + b.ID, Text: b.Titel})
		}
		dazu(kinderbild.Buecher, "Hörbücher", ds, err)
		if ds = nil; k.Pods != nil {
			abos, err := k.Pods.Meine(person)
			for _, a := range abos {
				ds = append(ds, azDing{ID: kinderbild.Podcasts + ":" + a.Feed, Text: a.Title})
			}
			dazu(kinderbild.Podcasts, "Podcasts", ds, err)
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.eigenes == nil {
		m.eigenes = map[string]eigenes{}
	}
	m.eigenes[person] = e
	return e
}

func hoerenLesen(ctx context.Context, cfg StartConfig, a anzeige.Anzeige) azHoeren {
	h := azHoeren{Sender: []azDing{}}
	if cfg.GastMusik == nil || cfg.GastMusik.Boxen == nil {
		return h
	}
	if cfg.GastMusik.Radio != nil {
		ss, err := cfg.GastMusik.Radio.Namen()
		if err != nil {
			protokoll.Printf("homes: anzeige: the stations: %v", err)
			h.Stumm = append(h.Stumm, kinderbild.Sender)
		}
		for _, s := range ss {
			h.Sender = append(h.Sender, azDing{ID: kinderbild.Sender + ":" + s.URL, Text: s.Name})
		}
	}
	if k := konto(cfg, a); k != "" {
		e := cfg.GastMusik.eigenesVon(ctx, cfg, k)
		h.Listen, h.Stumm = slices.Clone(e.listen), append(h.Stumm, e.stumm...)
		if len(h.Sender) > 0 {
			h.Listen = append(h.Listen, azArt{kinderbild.Sender, "Radio", h.Sender})
		}
	}
	bs, err := raumBoxen(ctx, cfg, a.Raum)
	if err != nil && !errors.Is(err, player.ErrKeinLautsprecher) {
		h.Stumm = append(h.Stumm, "boxen")
	}
	for _, b := range bs {
		h.Boxen = append(h.Boxen, azDing{ID: b.ID, Text: strings.TrimSpace(b.Name)})
	}
	if len(bs) > 0 {
		h.Box = h.Boxen[0].Text
	}
	if len(bs) < 2 {
		h.Boxen = nil
	}
	return h
}

// raumSpielen starts what the display offered on its room's speaker, or on auf,
// another one of that room. A speaker
// takes seconds: the page says „Startet …“ meanwhile, and why not if it does not.
func raumSpielen(ctx context.Context, cfg StartConfig, a anzeige.Anzeige, id, auf string) error {
	m := cfg.GastMusik
	if m == nil || m.Boxen == nil {
		return player.ErrKeinLautsprecher
	}
	titel, beginnen := m.zuBeginnen(ctx, cfg, a, id)
	if beginnen == nil {
		return anzeige.ErrWeg
	}
	boxen, err := raumBoxen(ctx, cfg, a.Raum)
	if err != nil {
		return err
	}
	box := boxen[0]
	if auf != "" {
		i := slices.IndexFunc(boxen, func(b player.Box) bool { return b.ID == auf })
		if i < 0 {
			return player.ErrKeinLautsprecher
		}
		box = boxen[i]
	}
	m.beginne(ctx, a, raumBeginn{titel: titel}, func(ctx context.Context) error {
		err := beginnen(ctx, box.ID)
		if err == nil {
			m.Boxen.Gestartet(ctx, box.ID, "Display "+a.Raum)
		}
		return err
	})
	return nil
}

// beginne does what takes a speaker seconds; the room's page says neu
// meanwhile, and that it failed if it did.
func (m *GastMusik) beginne(ctx context.Context, a anzeige.Anzeige, neu raumBeginn, tun func(context.Context) error) {
	neu.seit = time.Now()
	setzen := func(s raumBeginn) { // under the lock
		if m.beginnt == nil {
			m.beginnt = map[string]raumBeginn{}
		}
		m.beginnt[a.Raum] = s
	}
	m.mu.Lock()
	setzen(neu)
	m.mu.Unlock()
	if neu.nein {
		return
	}
	ctx, ende := context.WithTimeout(context.WithoutCancel(ctx), kinderStart)
	go func() {
		defer ende()
		err := tun(ctx)
		if err != nil {
			protokoll.Printf("homes: anzeige %s: playing: %v", protokoll.Wort(a.ID), err)
		}
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.beginnt[a.Raum] != neu { // something else was chosen meanwhile
			return
		}
		delete(m.beginnt, a.Raum)
		if err != nil {
			setzen(raumBeginn{titel: neu.titel, seit: time.Now(), nein: true})
		}
	}()
}

// raumUmziehen takes what plays in the room along to auf, another speaker of
// it (owner 2026-12-30: „das "spielt auf" sollte dann auch die wiedergabe
// dorthin verschieben“); false when there is nothing to take along.
func raumUmziehen(ctx context.Context, cfg StartConfig, a anzeige.Anzeige, auf string) (bool, error) {
	l, err := anzeigeLaeuft(ctx, cfg, a.Raum)
	if err != nil || l == nil || !l.Hier || l.Wartet || l.Film || l.dort.ID == auf {
		return false, err
	}
	boxen, err := raumBoxen(ctx, cfg, a.Raum)
	if err != nil {
		return false, err
	}
	i := slices.IndexFunc(boxen, func(b player.Box) bool { return b.ID == auf })
	if i < 0 {
		return false, player.ErrKeinLautsprecher
	}
	if !l.dort.Umzug { // begun by another app, which alone could
		cfg.GastMusik.beginne(ctx, a, raumBeginn{titel: l.Titel, wort: "Das kommt aus einer anderen App und lässt sich von hier nicht verschieben.", nein: true}, nil)
		return false, nil
	}
	cfg.GastMusik.beginne(ctx, a, raumBeginn{titel: l.Titel, wort: "Zieht um auf " + strings.TrimSpace(boxen[i].Name) + " …"}, func(ctx context.Context) error {
		_, err := cfg.GastMusik.Boxen.Umziehen(ctx, l.dort.ID, auf)
		return err
	})
	return true, nil
}

// zuBeginnen is what the display offered under id, by its title, and how it is started; nil when it offered none.
func (m *GastMusik) zuBeginnen(ctx context.Context, cfg StartConfig, a anzeige.Anzeige, id string) (titel string, f func(ctx context.Context, box string) error) {
	art, was, _ := strings.Cut(id, ":")
	if art == kinderbild.Sender {
		if m.Radio == nil {
			return "", nil
		}
		alle, err := m.Radio.Namen()
		logErrs("anzeige", map[string]error{"radio": err})
		i := slices.IndexFunc(alle, func(s radio.Sender) bool { return s.URL == was })
		if i < 0 {
			return "", nil
		}
		return alle[i].Name, func(ctx context.Context, box string) error {
			_, _, err := m.Boxen.Spielen(ctx, box, was, 0, player.Worte{})
			return err
		}
	}
	person := konto(cfg, a)
	if person == "" {
		return "", nil
	}
	e := m.eigenesVon(ctx, cfg, person)
	for _, l := range e.listen {
		if i := slices.IndexFunc(l.Dinge, func(d azDing) bool { return d.ID == id }); i >= 0 {
			titel = l.Dinge[i].Text
		}
	}
	if titel == "" {
		return "", nil
	}
	if art == kinderbild.Playlists {
		return titel, func(ctx context.Context, box string) error {
			_, _, err := m.Boxen.MusikSpielen(ctx, box, e.lieder[was], 0)
			return err
		}
	}
	d := anzeige.Ding{Art: map[string]string{kinderbild.Buecher: anzeige.Buch, kinderbild.Podcasts: anzeige.Podcast}[art], ID: was, Titel: titel}
	return titel, func(ctx context.Context, box string) error {
		st, err := cfg.Kinder.stueck(ctx, person, d, folgeWeiter)
		if err != nil {
			return err
		}
		return cfg.Kinder.Mit.Spielen(ctx, box, st.adresse, st.worte, person, st.stelle)
	}
}

// hoerenBild is the list for the picture: wo, or the first there is; auf is the speaker chosen, "": the room's own.
func hoerenBild(h azHoeren, wo, auf string) kinderbild.RaumAuswahl {
	out := kinderbild.RaumAuswahl{Leer: "Noch kein Sender da. Füge einen in Homes am Handy hinzu.", Box: h.Box, Mehrere: len(h.Boxen) > 0}
	if i := slices.IndexFunc(h.Boxen, func(b azDing) bool { return b.ID == auf }); i >= 0 {
		out.Box = h.Boxen[i].Text
	}
	dinge := h.Sender
	for i, l := range h.Listen {
		out.Listen = append(out.Listen, kinderbild.RaumZeile{ID: l.ID, Text: l.Text})
		if i == 0 || l.ID == wo {
			out.An, dinge = l.ID, l.Dinge
		}
	}
	switch {
	case slices.Contains(h.Stumm, "boxen"):
		out.Leer = saysAnzeigeHaus
	case len(h.Listen) == 0 && slices.Contains(h.Stumm, kinderbild.Sender):
		out.Leer = "Die Radiosender antworten gerade nicht."
	case h.Box == "":
		out.Leer = "In diesem Raum steht kein Lautsprecher."
	default:
		for _, d := range dinge {
			out.Zeilen = append(out.Zeilen, kinderbild.RaumZeile{ID: d.ID, Text: d.Text})
		}
	}
	return out
}
