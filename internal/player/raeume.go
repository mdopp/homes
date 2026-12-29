package player

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
)

// What plays in the house, for everybody of the household (owner
// 2026-12-28: one list per room, which every phone sees and steers). The
// list is Music Assistant's own, read and changed through Home Assistant;
// Homes keeps none beside it, only who laid what on.

// ErrGleich is a song the speaker already holds as its next.
var ErrGleich = protokoll.Errorf("Das Lied ist gleich dran und lässt sich nicht mehr ändern.")

// ErrVeraendert is a list that is another one by now.
var ErrVeraendert = protokoll.Errorf("Die Liste hat sich gerade geändert. Versuch es noch einmal.")

// ErrNichts is a room where nothing plays that could be changed.
var ErrNichts = protokoll.Errorf("Dort läuft gerade nichts.")

// ErrBleibt is what plays there from another app, which only that app can take elsewhere.
var ErrBleibt = protokoll.Errorf("Das kommt aus einer anderen App und lässt sich nicht mitnehmen.")

// What a room plays, as the app draws it.
const (
	ArtMusik  = "musik"
	ArtFolge  = "folge"
	ArtRadio  = "radio"
	ArtBuch   = "buch"
	ArtAndere = "andere" // from another app
)

// Raum is what one speaker plays.
type Raum struct {
	ID       string   `json:"entity_id"`
	Name     string   `json:"name"`
	Google   bool     `json:"google"`
	Art      string   `json:"art"`
	Titel    string   `json:"titel"`
	Von      string   `json:"von,omitempty"`
	Sender   string   `json:"sender,omitempty"` // the station, where Titel is its song
	Bild     string   `json:"bild,omitempty"`
	Wer      string   `json:"wer,omitempty"` // who laid it on, where Homes knows
	Spielt   bool     `json:"spielt"`
	Springt  bool     `json:"springt"`
	Sekunden *float64 `json:"sekunden,omitempty"`
	Dauer    float64  `json:"dauer,omitempty"`
	Laut     *float64 `json:"laut,omitempty"`
	Schlaf   *int     `json:"schlaf,omitempty"` // as Dort.Schlaf
	Seit     int64    `json:"seit,omitempty"`   // when somebody last laid something on through Homes, in ms
	Liste    bool     `json:"liste"`            // songs one after the other, which everybody may change
	Umzug    bool     `json:"umzug"`            // it can go on in another room

	Spieler  string `json:"-"` // the entity that says it, with its cover
	Standard bool   `json:"-"` // Box.Standard
	Inhalt   string `json:"-"` // what kind it calls it: music, movie; "": it does not say
	ma       string // Music Assistant's player, when it plays there
	strom    string // what that calls it
	lauf
}

// pausiertBis: what has been paused for longer is over.
const pausiertBis = 2 * time.Hour

func aktiv(s ha.State) bool {
	if s.State == "paused" {
		t, err := time.Parse(time.RFC3339Nano, s.LastChanged)
		return err != nil || time.Since(t) < pausiertBis
	}
	return s.State == "playing" || s.State == "buffering"
}

// Raeume are the speakers that play or are paused, the playing ones first.
func (l *Lautsprecher) Raeume(ctx context.Context) ([]Raum, error) {
	states, err := l.HA.States(ctx)
	if err != nil {
		return nil, err
	}
	reg, _ := l.HA.CachedRegistry(ctx)
	raeume := []Raum{}
	for _, b := range l.boxenAus(states, reg) {
		if r, da := l.raum(ctx, b, states, reg); da {
			raeume = append(raeume, r)
		}
	}
	slices.SortStableFunc(raeume, func(a, b Raum) int { return cmp.Compare(btoi(b.Spielt), btoi(a.Spielt)) })
	return raeume, nil
}

// raum is what plays on b; da false when nothing does.
func (l *Lautsprecher) raum(ctx context.Context, b Box, states []ha.State, reg ha.Registry) (r Raum, da bool) {
	stand := func(id string) ha.State {
		i := slices.IndexFunc(states, func(s ha.State) bool { return id != "" && s.EntityID == id })
		if i < 0 {
			return ha.State{}
		}
		return states[i]
	}
	ma := beiMA(reg, b.ID)
	s, eigen := stand(b.ID), stand(ma)
	switch istStrom := strings.Contains(inhalt(s), ":8097/"); {
	case ma == "":
	case ma == b.ID, istStrom, !aktiv(s): // Music Assistant's own, though it may call itself idle
		if aktiv(eigen) {
			s = eigen
		}
		if !istStrom && s.Attributes["app_id"] != musicAssistant {
			ma = "" // something from outside, of which it only tells
		}
	default:
		ma = ""
	}
	if !aktiv(s) {
		return r, false
	}
	d := musikDort(s)
	r = Raum{ID: b.ID, Name: strings.TrimSpace(b.Name), Google: b.Google, Art: ArtAndere, Titel: d.Titel, Von: d.Von, Spielt: d.Spielt, Springt: d.Springt, Sekunden: d.Sekunden, Laut: d.Laut, Spieler: s.EntityID, Standard: b.Standard, ma: ma}
	r.Dauer, _ = s.Attributes["media_duration"].(float64)
	r.Inhalt, _ = s.Attributes["media_content_type"].(string)
	r.Schlaf, r.Seit = l.schlaf(ctx, b.ID), l.seitWann(b.ID)
	if war := l.war(s.EntityID); war.adresse != "" && spieltNoch(s, war.adresse, war) {
		r.lauf, r.Art, r.Wer, r.Umzug = war, war.art, war.wer, true
		r.Titel, r.Von, r.Bild = cmp.Or(war.worte.Titel, r.Titel), cmp.Or(war.worte.Von, r.Von), war.worte.Bild
	} else if ma != "" {
		r.Art, r.Umzug, r.strom = artAus(inhalt(eigen)), true, inhalt(eigen)
		r.Liste = r.Art == ArtMusik
		if q, err := l.schlange(ctx, ma, 0, 0); err == nil && q.Jetzt != nil {
			r.Wer = l.vonWem(q.Jetzt.ID)
			if e := q.Jetzt.eintrag(""); r.Art == ArtRadio && e.Titel != r.Titel && !strings.Contains(e.Titel, "://") {
				r.Sender = e.Titel
			}
		}
	}
	r.Titel = cmp.Or(r.Titel, r.Name)
	return r, true
}

// artAus is what a title of Music Assistant's is, by its address
// (library://track/5).
func artAus(uri string) string {
	_, rest, _ := strings.Cut(uri, "://")
	art, _, _ := strings.Cut(rest, "/")
	switch art {
	case "radio":
		return ArtRadio
	case "audiobook", "chapter":
		return ArtBuch
	case "podcast_episode", "podcast":
		return ArtFolge
	}
	return ArtMusik
}

// suchen is the room id as it stands now.
func (l *Lautsprecher) suchen(ctx context.Context, id string) (Raum, error) {
	alle, err := l.Raeume(ctx)
	if err != nil {
		return Raum{}, err
	}
	i := slices.IndexFunc(alle, func(r Raum) bool { return r.ID == id || r.ma != "" && r.ma == id })
	if i < 0 {
		return Raum{}, ErrNichts
	}
	return alle[i], nil
}

// RaumSteuern does was to whatever plays in the room and says HA's context
// for it; the app asks how it stands then.
func (l *Lautsprecher) RaumSteuern(ctx context.Context, id, was string, wert float64) (kontext string, err error) {
	l.senderBefehl(ctx, id, was)
	r, err := l.suchen(ctx, id)
	if err != nil {
		return "", err
	}
	if r.ma != "" {
		_, kontext, err = l.MusikSteuern(ctx, r.ma, was, wert)
		return kontext, err
	}
	s, err := l.stand(ctx, r.Spieler) // the entity that plays, which need not be the one the room is named by
	if err != nil {
		return "", err
	}
	_, kontext, err = l.steuern(ctx, r.Spieler, inhalt(s), was, wert)
	return kontext, err
}

// Eintrag is one song of a room's list.
type Eintrag struct {
	ID    string  `json:"id"`
	Titel string  `json:"titel"`
	Von   string  `json:"von,omitempty"`
	Dauer float64 `json:"dauer,omitempty"`
	Wer   string  `json:"wer,omitempty"`
	uri   string
}

// Liste is what a room plays now and next: the song at Stelle is on.
type Liste struct {
	Stelle int       `json:"stelle"`
	Lieder []Eintrag `json:"lieder"`
}

// haStueck is a title as Home Assistant answers of Music Assistant's queue.
type haStueck struct {
	ID    string  `json:"queue_item_id"`
	Name  string  `json:"name"`
	Dauer float64 `json:"duration"`
	Lied  *struct {
		URI     string `json:"uri"`
		Name    string `json:"name"`
		Artists []struct {
			Name string `json:"name"`
		} `json:"artists"`
	} `json:"media_item"`
}

func (h haStueck) eintrag(wer string) Eintrag {
	e := Eintrag{ID: h.ID, Titel: h.Name, Dauer: h.Dauer, Wer: wer}
	if h.Lied != nil {
		var von []string
		for _, a := range h.Lied.Artists {
			von = append(von, a.Name)
		}
		e.uri, e.Titel, e.Von = h.Lied.URI, cmp.Or(h.Lied.Name, h.Name), strings.Join(von, ", ")
	}
	return e
}

type schlange struct {
	Stelle *int       `json:"current_index"`
	Anzahl int        `json:"items"`
	Jetzt  *haStueck  `json:"current_item"`
	Teile  []haStueck `json:"queue_items"`
}

// schlange is Music Assistant's queue of its player ma, wieviele of it from
// ab on.
func (l *Lautsprecher) schlange(ctx context.Context, ma string, ab, wieviele int) (schlange, error) {
	daten := map[string]any{"entity_id": ma}
	if wieviele > 0 {
		daten["offset"], daten["limit"] = ab, wieviele
	}
	var a map[string]schlange
	err := l.HA.Frage(ctx, musicAssistant, "get_queue", daten, &a)
	return a[ma], err
}

const (
	davorNoch = 20  // played songs a list still shows
	aufEinmal = 500 // the most Home Assistant answers at once
)

// RaumListe is the room's list.
func (l *Lautsprecher) RaumListe(ctx context.Context, id string) (Liste, error) {
	r, err := l.suchen(ctx, id)
	if err != nil {
		return Liste{}, err
	}
	if !r.Liste {
		return Liste{Lieder: []Eintrag{}}, nil
	}
	return l.liste(ctx, r.ma)
}

func (l *Lautsprecher) liste(ctx context.Context, ma string) (Liste, error) {
	q, err := l.schlange(ctx, ma, 0, 0)
	if err != nil {
		return Liste{}, err
	}
	stelle := 0
	if q.Stelle != nil {
		stelle = *q.Stelle
	}
	ab := max(0, stelle-davorNoch)
	out := Liste{Stelle: stelle - ab, Lieder: []Eintrag{}}
	for n := ab; n < q.Anzahl; n += aufEinmal {
		teil, err := l.schlange(ctx, ma, n, aufEinmal)
		if err != nil {
			return Liste{}, err
		}
		for _, h := range teil.Teile {
			out.Lieder = append(out.Lieder, h.eintrag(l.vonWem(h.ID)))
		}
	}
	return out, nil
}

// Aendern is one change of a room's list by a person. Lieder are Jellyfin's
// ids for dazu (at the end) and danach (next); ID is a song of the list for
// weg and schieben, by Um places.
type Aendern struct {
	Was    string   `json:"was"`
	ID     string   `json:"id"`
	Um     int      `json:"um"`
	Lieder []string `json:"lieder"`
}

// RaumAendern changes the room's list and answers it as it is then. One
// change after the other: two people's would undo each other.
func (l *Lautsprecher) RaumAendern(ctx context.Context, id string, a Aendern, wer string) (out Liste, kontext string, err error) {
	r, err := l.suchen(ctx, id)
	if err != nil {
		return out, "", err
	}
	if !r.Liste {
		return out, "", ErrNichts
	}
	l.aendert.Lock()
	defer l.aendert.Unlock()
	vorher, err := l.liste(ctx, r.ma)
	if err != nil {
		return out, "", err
	}
	switch a.Was {
	case "dazu", "danach":
		kontext, err = l.legen(ctx, r.ma, liedURIs(a.Lieder), map[string]string{"dazu": "add", "danach": "next"}[a.Was])
		if err != nil {
			return out, "", err
		}
		out, err = l.liste(ctx, r.ma)
		if err == nil {
			l.merken(neue(vorher, out), func(int) string { return wer })
			out, err = l.liste(ctx, r.ma)
		}
		return out, kontext, err
	case "weg", "schieben":
		return l.umordnen(ctx, r.ma, vorher, a)
	}
	return out, "", ErrBefehl
}

// RaumAb goes to the song id of what comes next in the room's list; those
// between are left out, as if each had been skipped.
func (l *Lautsprecher) RaumAb(ctx context.Context, raum, id string) error {
	r, err := l.suchen(ctx, raum)
	if err != nil {
		return err
	}
	if !r.Liste {
		return ErrNichts
	}
	l.aendert.Lock()
	defer l.aendert.Unlock()
	alle, err := l.liste(ctx, r.ma)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(alle.Lieder, func(e Eintrag) bool { return e.ID == id })
	if i <= alle.Stelle {
		return ErrVeraendert
	}
	ziel := alle.Lieder[i]
	if i > alle.Stelle+1 {
		if _, _, err = l.restLegen(ctx, r.ma, slices.Clone(alle.Lieder[i:]), alle); err != nil {
			return err
		}
	}
	for range 2 { // the speaker may hold the old next song already
		d, _, err := l.MusikSteuern(ctx, r.ma, "vor", 0)
		if err != nil || d.Titel == ziel.Titel || i == alle.Stelle+1 {
			return err
		}
	}
	return nil
}

// Buch is the audiobook's id, where Homes laid one on; "": it is none.
func (r Raum) Buch() string {
	id, da := strings.CutPrefix(r.adresse, buchVorn)
	if !da {
		return ""
	}
	return id
}

func liedURIs(ids []string) []string {
	uris := make([]string, len(ids))
	for i, x := range ids {
		uris[i] = "jellyfin://track/" + x
	}
	return uris
}

func (l *Lautsprecher) legen(ctx context.Context, ma string, uris []string, wie string) (string, error) {
	return l.HA.Call(ctx, musicAssistant, "play_media", map[string]any{"entity_id": ma, "media_id": uris, "media_type": "track", "enqueue": wie, "shuffle": false})
}

// umordnen lays the songs after the one that plays on anew, without one or
// with it elsewhere: Home Assistant knows no order for a single song yet.
// The next song may be with the speaker already; that one stays, and a
// change of it is ErrGleich.
func (l *Lautsprecher) umordnen(ctx context.Context, ma string, vorher Liste, a Aendern) (Liste, string, error) {
	erste := vorher.Stelle + 1
	i := slices.IndexFunc(vorher.Lieder, func(e Eintrag) bool { return e.ID == a.ID })
	if i < 0 {
		return vorher, "", ErrVeraendert
	}
	if i < erste {
		return vorher, "", ErrGleich
	}
	rest := slices.Clone(vorher.Lieder[erste:])
	lied := rest[i-erste]
	rest = slices.Delete(rest, i-erste, i-erste+1)
	if a.Was == "schieben" {
		rest = slices.Insert(rest, min(max(i-erste+a.Um, 0), len(rest)), lied)
	}
	naechstes := vorher.Lieder[erste]
	out, kontext, err := l.restLegen(ctx, ma, rest, vorher)
	if err != nil || len(out.Lieder) <= out.Stelle+1 || out.Lieder[out.Stelle+1].ID != naechstes.ID {
		return out, kontext, err
	}
	// the speaker keeps its next song: the others go behind it
	fest := slices.IndexFunc(rest, func(e Eintrag) bool { return e.ID == naechstes.ID })
	if fest >= 0 {
		rest = slices.Delete(rest, fest, fest+1)
	}
	out, kontext, err = l.restLegen(ctx, ma, rest, vorher)
	if err == nil && fest != 0 {
		err = ErrGleich
	}
	return out, kontext, err
}

// restLegen puts rest behind what plays, and keeps who laid each on.
func (l *Lautsprecher) restLegen(ctx context.Context, ma string, rest []Eintrag, vorher Liste) (out Liste, kontext string, err error) {
	if len(rest) == 0 { // Home Assistant has no order that empties the rest of a list
		return vorher, "", ErrLetztes
	}
	uris := make([]string, len(rest))
	for i, e := range rest {
		if uris[i] = e.uri; e.uri == "" {
			return vorher, "", ErrVeraendert
		}
	}
	if kontext, err = l.legen(ctx, ma, uris, "replace_next"); err != nil {
		return vorher, "", err
	}
	if out, err = l.liste(ctx, ma); err != nil {
		return out, kontext, err
	}
	l.merken(neue(vorher, out), func(i int) string {
		if i < len(rest) {
			return rest[i].Wer
		}
		return ""
	})
	out, err = l.liste(ctx, ma)
	return out, kontext, err
}

// ErrLetztes is the only song left behind the one that plays.
var ErrLetztes = protokoll.Errorf("Das letzte Lied der Liste lässt sich nicht herausnehmen. Leg erst ein anderes dazu.")

// neue are the ids of nachher that vorher does not have, in their order.
func neue(vorher, nachher Liste) []string {
	war := map[string]bool{}
	for _, e := range vorher.Lieder {
		war[e.ID] = true
	}
	var ids []string
	for _, e := range nachher.Lieder {
		if !war[e.ID] {
			ids = append(ids, e.ID)
		}
	}
	return ids
}

// meisteWer: who laid on what is kept for so many songs, then forgotten.
const meisteWer = 5000

func (l *Lautsprecher) merken(ids []string, wer func(int) string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.wer == nil || len(l.wer) > meisteWer {
		l.wer = map[string]string{}
	}
	for i, id := range ids {
		if w := wer(i); w != "" {
			l.wer[id] = w
		}
	}
}

func (l *Lautsprecher) vonWem(id string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.wer[id]
}

func (l *Lautsprecher) seitWann(id string) int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.seit[id]
}

// Gestartet keeps that wer laid on what plays on the speaker now.
func (l *Lautsprecher) Gestartet(ctx context.Context, id, wer string) {
	reg, _ := l.HA.CachedRegistry(ctx)
	ma := beiMA(reg, id)
	l.mu.Lock()
	if l.seit == nil {
		l.seit = map[string]int64{}
	}
	l.seit[id] = time.Now().UnixMilli()
	for _, e := range []string{id, ma} {
		if w, ok := l.laeuft[e]; ok {
			w.wer = wer
			l.laeuft[e] = w
		}
	}
	l.mu.Unlock()
	if ma == "" {
		return
	}
	if q, err := l.liste(ctx, ma); err == nil {
		l.merken(neue(Liste{}, q), func(int) string { return wer })
	}
}

// Umziehen takes what plays in the room von to the speaker nach, where it
// goes on; what played there gives way.
func (l *Lautsprecher) Umziehen(ctx context.Context, von, nach string) (kontext string, err error) {
	r, err := l.suchen(ctx, von)
	if err != nil {
		return "", err
	}
	if !r.Umzug {
		return "", ErrBleibt
	}
	if nach == r.ID {
		return "", ErrBefehl
	}
	l.senderBefehl(ctx, von, "aus")
	if r.adresse != "" { // Homes laid it on: it lays it on there, then ends it here
		ab := 0.0
		if r.Sekunden != nil {
			ab = *r.Sekunden
		}
		if _, kontext, err = l.Spielen(ctx, nach, r.adresse, ab, r.worte); err != nil {
			return "", err
		}
		l.Gestartet(ctx, nach, r.wer)
		if _, err = l.HA.Call(ctx, "media_player", "media_stop", map[string]any{"entity_id": cmp.Or(r.ma, r.ID)}); err != nil {
			return kontext, fmt.Errorf("the old room plays on: %w", err)
		}
		return kontext, nil
	}
	ziel, err := l.musikBox(ctx, nach)
	if err != nil {
		return "", err
	}
	return l.HA.Call(ctx, musicAssistant, "transfer_queue", map[string]any{"entity_id": ziel, "source_player": r.ma, "auto_play": true})
}
