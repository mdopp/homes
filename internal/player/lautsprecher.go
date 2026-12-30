package player

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
)

// An episode on a speaker at home (owner 2026-12-24): Home Assistant tells
// the speaker to play the publisher's address, then to go to the position.
// Whether it went there is read back, never assumed: many speakers say they
// can and do not. A radio station and an audiobook go through Music Assistant
// (owner 2026-12-25: „Radio hat einen, aber es kommt nichts an“, „Hörbücher
// haben keinen cast Button“): it converts a stream no speaker takes, and reads
// the audiobooks' folder itself, so no address without a login is opened.
// Acting is the house's (package daheim): the ha client refuses it from
// outside.

// What a media player says it can (HA's MediaPlayerEntityFeature).
const (
	kannPause = 1
	kannSeek  = 2
	kannLaut  = 4
	kannPlay  = 512
	kannStop  = 4096
)

// ErrKeinLautsprecher is an entity that is no speaker to play on now.
var ErrKeinLautsprecher = protokoll.Errorf("Diesen Lautsprecher erreicht Homes gerade nicht.")

// ErrKeinBuch is a speaker Music Assistant does not know.
var ErrKeinBuch = protokoll.Errorf("Dieser Lautsprecher kann keine Hörbücher spielen. Nimm einen anderen.")

// ErrStumm is a speaker that took the order and does not play.
var ErrStumm = protokoll.Errorf("Der Lautsprecher spielt das nicht. Versuch es noch einmal oder nimm einen anderen.")

// ErrBefehl is an order there is none of.
var ErrBefehl = protokoll.Errorf("Das kann Homes am Lautsprecher nicht.")

// ohneAdresse are integrations whose players take only their own service's titles.
var ohneAdresse = []string{"jellyfin", "plex", "emby", "spotify"}

// Box is one speaker to play on.
type Box struct {
	ID, Name, Raum string
	Spielt         bool
	Weg            bool // it was there seconds ago (kurzWeg)
	Google         bool // a Cast device: Google shows on the phones itself what plays there
	Standard       bool // its room's, as an admin set it (ha.StandardLabel)
}

// Worte are what a Google speaker shows on the phones of what it plays; without
// them Google writes its player's name there (field report 2026-12-28).
type Worte struct {
	Titel string `json:"titel"`
	Von   string `json:"von"`
	Bild  string `json:"bild"` // a picture's address on the internet
}

func (w Worte) fuerCast() map[string]any {
	m := map[string]any{"metadataType": 3, "title": w.Titel, "artist": w.Von} // 3: a piece of music
	if strings.HasPrefix(w.Bild, "https://") {
		m["images"] = []map[string]any{{"url": w.Bild}}
	}
	return map[string]any{"metadata": m}
}

// Did it go to the position? What the app says of it.
const (
	SprungJa        = "ja"
	SprungNein      = "nein"
	SprungUnbekannt = "unbekannt" // it says no position
)

// Lautsprecher plays episodes on the house's speakers.
type Lautsprecher struct {
	HA      *ha.Client
	Fetch   abruf.Fetcher                                  // whether an address is the internet's
	Now     func() time.Time                               // nil: time.Now
	Schritt time.Duration                                  // between two looks at a speaker; 0: 500 ms
	Sender  func(ctx context.Context, adresse string) bool // whether it is a station of the house; nil: none is
	Buch    func(id string) (buecher.Buch, error)          // a book of the shelf; nil: there is none

	mu     sync.Mutex
	laeuft map[string]lauf                // by entity: what Homes started there last
	wartet map[string]*context.CancelFunc // by speaker: the order still waited for
	seit   map[string]int64               // by speaker: when somebody last laid something on, in ms
	wer    map[string]string              // by title in Music Assistant's queues: who laid it on
	sender map[string]sender              // by speaker: the station it plays or should (wieder.go)

	aendert sync.Mutex // held while a room's list is changed
}

// lauf is an episode's address and what the speaker calls it (Music
// Assistant gives it an id of its own).
type lauf struct {
	adresse, inhalt string
	art, wer        string // what it is (ArtFolge ...), and who laid it on
	worte           Worte
}

// Alle are the speakers that take an address, by name; of one device reached
// in two ways only one, not Music Assistant's.
func (l *Lautsprecher) Alle(ctx context.Context) ([]Box, error) {
	states, err := l.HA.States(ctx)
	if err != nil {
		return nil, err
	}
	reg, _ := l.HA.CachedRegistry(ctx)
	return l.boxenAus(states, reg), nil
}

func (l *Lautsprecher) boxenAus(states []ha.State, reg ha.Registry) []Box {
	states = slices.Clone(states)
	ma := func(id string) bool { return reg.Platforms[id] == "music_assistant" }
	slices.SortStableFunc(states, func(a, b ha.State) int { // the way that answers first
		return cmp.Or(cmp.Compare(btoi(l.kurzWeg(a)), btoi(l.kurzWeg(b))), cmp.Compare(btoi(ma(a.EntityID)), btoi(ma(b.EntityID))))
	})
	boxen, schon := []Box{}, map[string]bool{}
	for _, s := range states {
		weg := l.kurzWeg(s)
		if !nimmtAdresse(s) && !weg || reg.Hidden[s.EntityID] || nurAnsage(reg, s.EntityID) || slices.Contains(ohneAdresse, reg.Platforms[s.EntityID]) {
			continue
		}
		if t := reg.Twins[s.EntityID]; t != "" {
			if schon[t] {
				continue
			}
			schon[t] = true
		}
		boxen = append(boxen, Box{ID: s.EntityID, Name: reg.Name(s), Raum: reg.Rooms[s.EntityID], Spielt: s.State == "playing", Weg: weg, Google: bei(reg, s.EntityID, "cast") != "",
			Standard: reg.Standard(cmp.Or(beiMA(reg, s.EntityID), s.EntityID))})
	}
	slices.SortStableFunc(boxen, func(a, b Box) int { return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return boxen
}

// nurAnsage: a voice satellite's own player, which Music Assistant plays on
// under the satellite's name; one speaker stands in the list once.
func nurAnsage(reg ha.Registry, id string) bool {
	if reg.Platforms[id] != "esphome" || reg.DeviceNames[id] == "" {
		return false
	}
	for e, p := range reg.Platforms {
		if p == musicAssistant && strings.HasPrefix(e, "media_player.") && reg.DeviceNames[e] == reg.DeviceNames[id] {
			return true
		}
	}
	return false
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func kann(s ha.State, was int) bool {
	f, _ := s.Attributes["supported_features"].(float64)
	return int(f)&was != 0
}

func nimmtAdresse(s ha.State) bool {
	return istBox(s) && s.State != "unavailable" && s.State != "unknown"
}

func istBox(s ha.State) bool {
	return strings.HasPrefix(s.EntityID, "media_player.") && kann(s, kannPlay) && s.Attributes["device_class"] != "tv"
}

// nochDa is how long a speaker that left the network still counts as there:
// some start their network anew when they renew their address and are back in
// seconds (owner 2026-12-28, after Music Assistant 2.11.3).
const nochDa = 10 * time.Second

func (l *Lautsprecher) kurzWeg(s ha.State) bool {
	jetzt := time.Now
	if l.Now != nil {
		jetzt = l.Now
	}
	am, err := time.Parse(time.RFC3339Nano, s.LastChanged)
	return err == nil && s.State == "unavailable" && istBox(s) && jetzt().Sub(am) < nochDa
}

// buchVorn begins an audiobook's address: buch:<its id on the shelf>.
const buchVorn = "buch:"

// maDatei begins what Music Assistant calls a file of the audiobooks' folder.
const maDatei = "filesystem_local://"

// BuchAdresse is the audiobook id's address for Spielen.
func BuchAdresse(id string) string { return buchVorn + id }

// beiMA is Music Assistant's player of the speaker id.
func beiMA(reg ha.Registry, id string) string { return bei(reg, id, musicAssistant) }

// bei is the integration's player of the speaker id: itself, or the same
// device's other way ("": it has none).
func bei(reg ha.Registry, id, platform string) string {
	if reg.Platforms[id] == platform {
		return id
	}
	if t := reg.Twins[id]; t != "" {
		for e, z := range reg.Twins {
			if z == t && reg.Platforms[e] == platform && strings.HasPrefix(e, "media_player.") && !reg.Hidden[e] {
				return e
			}
		}
	}
	return ""
}

// ziel is the player adresse is played by on the speaker id, and how Music
// Assistant is told ("": the speaker is told the address itself).
func (l *Lautsprecher) ziel(ctx context.Context, id, adresse string) (player, uri, art string, err error) {
	buch, istBuch := strings.CutPrefix(adresse, buchVorn)
	if istBuch {
		if l.Buch == nil {
			return "", "", "", buecher.ErrKeinBuch
		}
		b, err := l.Buch(buch)
		if err != nil {
			return "", "", "", err
		}
		uri, art = maDatei+"audiobook/"+b.Erste(), "audiobook" // Music Assistant calls a book by its first file
	} else if l.Sender != nil && l.Sender(ctx, adresse) {
		uri, art = adresse, "radio"
	} else {
		return id, "", "", nil
	}
	reg, _ := l.HA.CachedRegistry(ctx)
	if e := beiMA(reg, id); e != "" {
		return e, uri, art, nil
	}
	if istBuch {
		return "", "", "", ErrKeinBuch
	}
	return id, "", "radio", nil
}

// buchWege are the other names Music Assistant may know a book by, each its
// uri and kind: it refuses a file whose number is above 1 as a later chapter
// of another, though a volume of a series often has its own number there. The
// next files then, and a book of one file as a single piece.
func (l *Lautsprecher) buchWege(adresse string) (out [][2]string) {
	b, err := l.Buch(strings.TrimPrefix(adresse, buchVorn))
	if err != nil {
		return nil
	}
	if len(b.Dateien) == 1 {
		return [][2]string{{maDatei + "track/" + b.Erste(), "track"}}
	}
	for _, d := range b.Dateien[1:min(len(b.Dateien), 4)] {
		out = append(out, [2]string{maDatei + "audiobook/" + path.Join(b.Ordner, d.Name), "audiobook"})
	}
	return out
}

// beiMALegen has Music Assistant play adresse, a book by the first of its names that is taken.
func (l *Lautsprecher) beiMALegen(ctx context.Context, id, adresse, uri, art string) (kontext string, err error) {
	wege := [][2]string{{uri, art}}
	var nein *ha.Error
	for i := 0; i < len(wege); i++ {
		kontext, err = l.HA.Call(ctx, musicAssistant, "play_media", map[string]any{"entity_id": id, "media_id": []string{wege[i][0]}, "media_type": wege[i][1], "enqueue": "replace"})
		if err == nil || !errors.As(err, &nein) {
			break
		}
		if i == 0 && art == "audiobook" {
			wege = append(wege, l.buchWege(adresse)...)
		}
	}
	return kontext, err
}

// Spielen plays adresse on the speaker from ab seconds on, and says whether
// it went there and HA's context id for the act.
func (l *Lautsprecher) Spielen(ctx context.Context, id, adresse string, ab float64, worte Worte) (sprung, kontext string, err error) {
	id, uri, art, err := l.ziel(ctx, id, adresse)
	if err != nil {
		return "", "", err
	}
	s, err := l.bereit(ctx, id)
	if err != nil {
		return "", "", err
	}
	if art != "audiobook" {
		if err := l.Fetch.Oeffentlich(ctx, adresse); err != nil {
			return "", "", err
		}
	}
	vorher := inhalt(s)
	lief := s.State == "playing" && !(l.war(id).adresse == adresse && l.war(id).inhalt == vorher) // the same again keeps its name
	if uri != "" {
		kontext, err = l.beiMALegen(ctx, id, adresse, uri, art)
	} else {
		daten := map[string]any{"entity_id": id, "media_content_id": adresse, "media_content_type": "music"}
		if reg, _ := l.HA.CachedRegistry(ctx); worte.Titel != "" && reg.Platforms[id] == "cast" {
			daten["extra"] = worte.fuerCast()
		}
		kontext, err = l.HA.Call(ctx, "media_player", "play_media", daten)
	}
	if err != nil {
		return "", "", err
	}
	jetzt, ende := l.neuester(ctx, id)
	defer ende()
	s, da := l.warten(jetzt, id, 12*time.Second, func(s ha.State) bool {
		return s.State == "playing" && (!lief || inhalt(s) == adresse || inhalt(s) != vorher)
	})
	if !da {
		return "", "", ErrStumm
	}
	l.mu.Lock()
	if l.laeuft == nil {
		l.laeuft = map[string]lauf{}
	}
	l.laeuft[id] = lauf{adresse: adresse, inhalt: inhalt(s), art: map[string]string{"radio": ArtRadio, "audiobook": ArtBuch, "": ArtFolge}[art], worte: worte}
	l.mu.Unlock()
	switch {
	case art == "radio", ab < 5 && art == "": // live there is no place to go to, and a seek ends the stream; Music Assistant begins a book where it was itself
		return SprungJa, kontext, nil
	case !kann(s, kannSeek):
		return SprungNein, kontext, nil
	}
	if _, err := l.HA.Call(ctx, "media_player", "media_seek", map[string]any{"entity_id": id, "seek_position": ab}); err != nil {
		protokoll.Printf("homes: hoeren: a speaker's seek: %v", err)
		return SprungNein, kontext, nil // it plays, from the start
	}
	s, da = l.warten(ctx, id, 6*time.Second, func(s ha.State) bool {
		p, ok := position(s, time.Now())
		return ok && p > ab-15 && p < ab+45
	})
	if _, sagt := position(s, time.Now()); !da && !sagt {
		return SprungUnbekannt, kontext, nil
	}
	return map[bool]string{true: SprungJa, false: SprungNein}[da], kontext, nil
}

// Holen stops the episode Homes started on the speaker and says how far it
// is; da false when the speaker plays something else by now, which stays.
func (l *Lautsprecher) Holen(ctx context.Context, id, adresse string) (sekunden float64, da bool, kontext string, err error) {
	l.senderBefehl(ctx, id, "aus")
	id, _, _, err = l.ziel(ctx, id, adresse)
	if err != nil {
		return 0, false, "", err
	}
	s, err := l.stand(ctx, id)
	if err != nil {
		return 0, false, "", err
	}
	war := l.war(id)
	if !spieltNoch(s, adresse, war) {
		return 0, false, "", nil
	}
	sekunden, da = position(s, time.Now())
	dienst := "media_pause"
	if kann(s, kannStop) || !kann(s, kannPause) {
		dienst = "media_stop"
	}
	kontext, err = l.HA.Call(ctx, "media_player", dienst, map[string]any{"entity_id": id})
	return sekunden, da, kontext, err
}

func (l *Lautsprecher) war(id string) lauf {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.laeuft[id]
}

// spieltNoch: the speaker still has the episode, playing or paused.
func spieltNoch(s ha.State, adresse string, war lauf) bool {
	return (s.State == "playing" || s.State == "paused" || s.State == "buffering") &&
		(inhalt(s) == adresse || war.adresse == adresse && inhalt(s) == war.inhalt)
}

// Dort is how an episode stands on a speaker: Da false when it plays something
// else or nothing by now. What the speaker does not say or cannot is absent.
type Dort struct {
	Da       bool     `json:"da"`
	Spielt   bool     `json:"spielt"`
	Springt  bool     `json:"springt"`
	Sekunden *float64 `json:"sekunden,omitempty"`
	Laut     *float64 `json:"laut,omitempty"`   // 0 to 1
	Schlaf   *int     `json:"schlaf,omitempty"` // seconds until its sleep timer stops it, or AmEnde
	dauer    float64
}

// Lang is how many seconds the speaker says it has; 0: it does not say.
func (d Dort) Lang() float64 { return d.dauer }

func dort(s ha.State, adresse string, war lauf) Dort {
	if !spieltNoch(s, adresse, war) {
		return Dort{}
	}
	d := Dort{Da: true, Spielt: s.State != "paused", Springt: kann(s, kannSeek)}
	if p, ok := position(s, time.Now()); ok {
		d.Sekunden = &p
	}
	d.dauer, _ = s.Attributes["media_duration"].(float64)
	if v, ok := s.Attributes["volume_level"].(float64); ok && kann(s, kannLaut) {
		d.Laut = &v
	}
	return d
}

// Steuern does was to the episode on the speaker (stand looks only; pause,
// weiter, springen to wert seconds, laut to wert of 0 to 1; schlaf in wert
// minutes, schlafbis when it is at wert seconds) and says how it
// stands then. Something else that plays there by now is left alone.
func (l *Lautsprecher) Steuern(ctx context.Context, id, adresse, was string, wert float64) (Dort, string, error) {
	l.senderBefehl(ctx, id, was)
	id, _, _, err := l.ziel(ctx, id, adresse)
	if err != nil {
		return Dort{}, "", err
	}
	return l.steuern(ctx, id, adresse, was, wert)
}

// steuern is Steuern for the player that has the address.
func (l *Lautsprecher) steuern(ctx context.Context, id, adresse, was string, wert float64) (Dort, string, error) {
	s, err := l.stand(ctx, id)
	if err != nil {
		return Dort{}, "", err
	}
	war := l.war(id)
	d := dort(s, adresse, war)
	if strings.HasPrefix(was, "schlaf") && d.Da {
		l.schlafen(ctx, id, was, wert, func(s ha.State) (Dort, string) { return dort(s, adresse, war), "" })
	}
	if d.Da {
		d.Schlaf = l.schlaf(ctx, id)
	}
	if was == "stand" || !d.Da || strings.HasPrefix(was, "schlaf") {
		return d, "", nil
	}
	in, dienst, daten := func(Dort) bool { return true }, "", map[string]any{"entity_id": id}
	switch was {
	case "pause":
		dienst, in = "media_pause", func(d Dort) bool { return !d.Spielt }
	case "weiter":
		dienst, in = "media_play", func(d Dort) bool { return d.Spielt }
	case "springen":
		wert = max(wert, 0)
		dienst, daten["seek_position"] = "media_seek", wert
		in = func(d Dort) bool { return d.Sekunden != nil && *d.Sekunden > wert-5 && *d.Sekunden < wert+15 }
	case "laut":
		wert = min(max(wert, 0), 1)
		dienst, daten["volume_level"] = "volume_set", wert
		in = func(d Dort) bool { return d.Laut != nil && *d.Laut > wert-0.03 && *d.Laut < wert+0.03 }
	default:
		return Dort{}, "", ErrBefehl
	}
	kontext, err := l.HA.Call(ctx, "media_player", dienst, daten)
	if err != nil {
		return Dort{}, "", err
	}
	// read back: a speaker takes a moment, and some do not do it
	s, _ = l.warten(ctx, id, 3*time.Second, func(s ha.State) bool { return in(dort(s, adresse, war)) })
	schlaf := d.Schlaf
	d = dort(s, adresse, war)
	d.Schlaf = schlaf
	return d, kontext, nil
}

// stand is a speaker's state now; ErrKeinLautsprecher for anything else.
func (l *Lautsprecher) stand(ctx context.Context, id string) (ha.State, error) {
	if !ha.EntityRE.MatchString(id) {
		return ha.State{}, ErrKeinLautsprecher
	}
	s, err := l.HA.State(ctx, id)
	if err == ha.ErrNotFound || err == nil && !nimmtAdresse(s) {
		return s, ErrKeinLautsprecher
	}
	return s, err
}

// bereit is stand for playing: one that is away for a moment is waited for.
func (l *Lautsprecher) bereit(ctx context.Context, id string) (ha.State, error) {
	s, err := l.stand(ctx, id)
	if err == ErrKeinLautsprecher && l.kurzWeg(s) {
		if s, da := l.warten(ctx, id, nochDa, nimmtAdresse); da {
			return s, nil
		}
	}
	return s, err
}

// neuester is ctx for waiting until the speaker plays: a newer order to it
// ends the wait of the one before, which would hold up the phone for
// something nobody wants any more (field report 2026-12-27).
func (l *Lautsprecher) neuester(ctx context.Context, id string) (context.Context, func()) {
	reg, _ := l.HA.CachedRegistry(ctx)
	id = cmp.Or(beiMA(reg, id), id)
	ctx, ende := context.WithCancel(ctx)
	l.mu.Lock()
	defer l.mu.Unlock()
	if alt := l.wartet[id]; alt != nil {
		(*alt)()
	}
	if l.wartet == nil {
		l.wartet = map[string]*context.CancelFunc{}
	}
	ich := &ende
	l.wartet[id] = ich
	return ctx, func() {
		ende()
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.wartet[id] == ich {
			delete(l.wartet, id)
		}
	}
}

// warten looks at the speaker until ok, for at most frist: its last state.
func (l *Lautsprecher) warten(ctx context.Context, id string, frist time.Duration, ok func(ha.State) bool) (ha.State, bool) {
	schritt := cmp.Or(l.Schritt, 500*time.Millisecond)
	var s ha.State
	for bis := time.Now().Add(min(frist, 24*schritt)); ; {
		if neu, err := l.HA.State(ctx, id); err == nil {
			if s = neu; ok(s) {
				return s, true
			}
		}
		if time.Now().After(bis) {
			return s, false
		}
		select {
		case <-ctx.Done():
			return s, false
		case <-time.After(schritt):
		}
	}
}

func inhalt(s ha.State) string {
	i, _ := s.Attributes["media_content_id"].(string)
	return i
}

// position is where the speaker is now: HA keeps it as it was at
// media_position_updated_at. False when it says none.
func position(s ha.State, now time.Time) (float64, bool) {
	p, ok := s.Attributes["media_position"].(float64)
	if !ok {
		return 0, false
	}
	am, _ := s.Attributes["media_position_updated_at"].(string)
	if t, err := time.Parse(time.RFC3339Nano, am); err == nil && s.State == "playing" && now.After(t) {
		p += now.Sub(t).Seconds()
	}
	return p, true
}

// Bekannt is a refusal said in the family's words already, with the status
// it is answered with; any other error is the box's trouble (0).
func Bekannt(err error) int {
	switch err {
	case ErrStelle, ErrBefehl, abruf.ErrNoAddress, abruf.ErrPrivate:
		return http.StatusBadRequest
	case ErrKeinLautsprecher, ErrKeinBuch:
		return http.StatusNotFound
	case ErrGleich, ErrVeraendert, ErrNichts, ErrBleibt, ErrLetztes:
		return http.StatusConflict
	case ErrStumm:
		return http.StatusBadGateway
	}
	return 0
}
