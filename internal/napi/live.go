package napi

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/drucker"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/hausgeraet"
	"github.com/mdopp/homes/internal/messen"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// The realtime stream (haus#10): each paired device tells Homes which
// entities its widgets show (POST /napi/portal/watch) and holds one SSE
// stream (GET /napi/portal/events). While anyone listens, Homes holds one
// state_changed subscription to HA and sends a device a card_state frame
// for the entities it watches, and, when it shows the active devices
// (active: true in its watch), an active_set frame with the set of things
// that are on or open (haus#28): at once when its stream opens or its watch
// turns active, then when the set changes. Nothing else: state changes
// only (laib ADR 0022 §2). Messages to people go through their chat channel,
// not the app (§3).

const (
	watchTTL           = time.Hour        // the app re-posts while widgets exist
	defaultSensorEvery = 10 * time.Second // a sensor card at most this often, the last value always
	defaultPing        = 90 * time.Second // ': ping' keeps proxy and carrier NAT open
	streamsPerDevice   = 3                // a fourth stream pushes out the device's oldest
)

type watchSet struct {
	ids    map[string]bool
	active bool // the device shows the active devices: it wants active_set
	jetzt  bool // the device shows /napi/jetzt: it wants jetzt frames
	laeuft bool // the device shows what plays in the house: it wants laeuft frames
	until  time.Time
}

type listener struct {
	device string
	person string        // the device's person, for their korrektur frames; "" none
	sp     texte.Sprache // the phone's language, for the cards' words
	seq    uint64
	ch     chan []byte
	kick   chan struct{} // closed when a newer stream of the device pushes this one out
	active string        // the active set this stream got last
}

type live struct {
	ha    *ha.Client
	ping  time.Duration
	every time.Duration // sensor interval

	// the household's shared data (haus#223): while anyone listens, its
	// version is read every sharedEvery and a change goes to every stream as
	// a gemeinsam frame; nil: no such frames
	shared      sharedVersions
	sharedEvery time.Duration

	// what waits for an admin (internal/warten): while one listens it is
	// read every wartetEvery, and a change is a jetzt frame; nil: no look
	wartet      func(ctx context.Context) (ids string, ok bool)
	wartetEvery time.Duration
	admin       func(person string) bool

	whoami func(string) (string, bool) // a stream's person, for korrektur frames; nil: none

	mu      sync.Mutex
	watches map[string]watchSet // device → entities
	subs    map[*listener]bool
	stop    context.CancelFunc // the HA subscription, while anyone listens
	seq     uint64
	last    map[string]string    // entity → last card sent (without updated_at_ms)
	lastAt  map[string]int64     // entity → updated_at_ms of that card: nothing older goes out
	ready   map[string]time.Time // sensor entity → earliest next send
	pending map[string]map[string]any
	states  map[string]ha.State // every entity's state as last seen, for a printer's words (withText)

	// the active set: the actuators that are on or open, as /napi/portal/active
	// lists them. A change goes out like a sensor: at most every l.every, the
	// last set always, to each stream that has another.
	on        map[string]bool  // entity → on or open
	onAt      map[string]int64 // entity → updated_at_ms of the state that said so: nothing older counts
	onKnown   bool             // read whole since the last (re)subscribe
	onReady   time.Time        // earliest next send
	onPending bool             // a send waits for onReady

	// what each entity says for /napi/jetzt (zaehlt): a change goes to
	// every stream as a jetzt frame, at most every l.every, and the app
	// asks again (owner 2026-12-10, the permanent notification)
	jetztWas map[string]string
	jetzt    weckruf

	// what each speaker plays (spieltGerade): a change is a laeuft frame
	spieltWas map[string]string
	laeuft    weckruf
}

// weckruf is an empty frame that tells the phones to ask again: at most every
// alle, the last always.
type weckruf struct {
	name    string
	alle    time.Duration
	will    func(watchSet) bool
	ready   time.Time
	pending bool
}

// defaultLaeuftEvery: a song's change is on every phone about at once.
const defaultLaeuftEvery = time.Second

func newLive(c *ha.Client, ping, sensorEvery time.Duration) *live {
	if ping <= 0 {
		ping = defaultPing
	}
	if sensorEvery <= 0 {
		sensorEvery = defaultSensorEvery
	}
	l := &live{ha: c, ping: ping, every: sensorEvery, watches: map[string]watchSet{}, subs: map[*listener]bool{}, states: map[string]ha.State{}}
	l.jetzt = weckruf{name: "jetzt", alle: sensorEvery, will: func(w watchSet) bool { return w.jetzt }}
	l.laeuft = weckruf{name: "laeuft", alle: defaultLaeuftEvery, will: func(w watchSet) bool { return w.laeuft }}
	l.reset()
	return l
}

// reset forgets what was sent: after a (re)connect everything is new.
func (l *live) reset() {
	l.last, l.lastAt, l.ready, l.pending = map[string]string{}, map[string]int64{}, map[string]time.Time{}, map[string]map[string]any{}
	l.on, l.onAt, l.onKnown = map[string]bool{}, map[string]int64{}, false
	l.jetztWas, l.spieltWas = map[string]string{}, map[string]string{}
}

// a device is its token; Homes keeps only a digest of it in memory
func deviceOf(r *http.Request) string {
	b, _ := bearerOf(r)
	sum := sha256.Sum256([]byte(b))
	return hex.EncodeToString(sum[:])
}

// POST /napi/portal/watch {entity_ids:[…], active?} → {ok}: replaces this
// device's set; 503 while HA does not answer.
func (l *live) watch(w http.ResponseWriter, r *http.Request) {
	if err := l.ha.Ping(r.Context()); err != nil {
		protokoll.Printf("homes: watch: HA: %v", err)
		refuse(w, http.StatusServiceUnavailable, "watch_unavailable")
		return
	}
	var body struct {
		EntityIDs []any `json:"entity_ids"`
		Active    bool  `json:"active"`
		Jetzt     bool  `json:"jetzt"`
		Laeuft    bool  `json:"laeuft"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 256<<10)).Decode(&body)
	ids := map[string]bool{}
	for _, e := range body.EntityIDs {
		if s, ok := e.(string); ok && s != "" && daheim.Zeigt(r.Context(), s) {
			ids[s] = true
		}
	}
	body.Active = body.Active && !daheim.Begrenzt(r.Context()) // that set is the whole house's; a child asks /napi/portal/active
	now := time.Now()
	dev := deviceOf(r)
	l.mu.Lock()
	was, ok := l.watches[dev]
	l.watches[dev] = watchSet{ids: ids, active: body.Active, jetzt: body.Jetzt, laeuft: body.Laeuft, until: now.Add(watchTTL)}
	if body.Active && !(ok && was.active && now.Before(was.until)) {
		for me := range l.subs { // turned active: the set at once
			if me.device == dev {
				me.active = ""
				l.activeTo(me)
			}
		}
	}
	for d, ws := range l.watches {
		if now.After(ws.until) {
			delete(l.watches, d)
		}
	}
	l.mu.Unlock()
	answer(w, http.StatusOK, map[string]any{"ok": true})
}

// GET /napi/portal/events: text/event-stream, card_state frames, gemeinsam
// frames when the household's shared data changed (haus#223), korrektur
// frames for the device's person (korrekturOut) and ': ping'.
// The stream joins before it answers: a device that has the 200 listens, and
// the resync of a subscription it started or raced into reaches it (haus#39).
func (l *live) events(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", http.StatusInternalServerError)
		return
	}
	me := &listener{device: deviceOf(r), person: personOf(r, l.whoami), sp: texte.Von(r), ch: make(chan []byte, 64), kick: make(chan struct{})}
	l.join(me)
	defer l.leave(me)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	fl.Flush()
	tick := time.NewTicker(l.ping)
	defer tick.Stop()
	for {
		var b []byte
		select {
		case <-r.Context().Done():
			return
		case <-me.kick:
			return
		case b = <-me.ch:
		case <-tick.C:
			b = []byte(": ping\n\n")
		}
		if _, err := w.Write(b); err != nil {
			return
		}
		fl.Flush()
	}
}

func (l *live) join(me *listener) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.seq++
	me.seq = l.seq
	var mine []*listener
	for o := range l.subs {
		if o.device == me.device {
			mine = append(mine, o)
		}
	}
	if len(mine) >= streamsPerDevice {
		oldest := mine[0]
		for _, o := range mine {
			if o.seq < oldest.seq {
				oldest = o
			}
		}
		delete(l.subs, oldest)
		close(oldest.kick)
	}
	l.subs[me] = true
	l.activeTo(me)
	if l.stop == nil {
		ctx, cancel := context.WithCancel(context.Background())
		l.stop = cancel
		if l.ha != nil {
			go l.run(ctx)
		}
		if l.shared != nil {
			go l.watchShared(ctx)
		}
		if l.wartet != nil {
			go l.watchWartet(ctx)
		}
	}
}

func (l *live) leave(me *listener) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.subs, me) // a kicked stream is gone already
	if len(l.subs) == 0 && l.stop != nil {
		l.stop()
		l.stop = nil
	}
}

// run holds the HA subscription, reconnecting with a capped backoff.
func (l *live) run(ctx context.Context) {
	backoff := 2 * time.Second
	for ctx.Err() == nil {
		l.mu.Lock()
		l.reset()
		l.mu.Unlock()
		began := time.Now()
		err := l.ha.SubscribeSynced(ctx, func() { l.resync(ctx) }, l.changed)
		if ctx.Err() != nil {
			return
		}
		protokoll.Printf("homes: HA state_changed: %v", err)
		if time.Since(began) > time.Minute {
			backoff = 2 * time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		if backoff *= 2; backoff > time.Minute {
			backoff = time.Minute
		}
	}
}

// resync sends the watched entities' current cards and the active set
// once HA confirmed the subscription: what changed while Homes was not
// listening (first connect, an HA restart) arrives, and the deduplication
// drops the rest. Only from here on is the set known whole.
func (l *live) resync(ctx context.Context) {
	states, err := l.ha.States(ctx)
	if err != nil {
		protokoll.Printf("homes: HA resync: %v", err)
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, s := range states {
		l.cardOf(s)
		l.activity(s)
		l.merk(s)
		merkIn(l.spieltWas, s.EntityID, spieltGerade(s))
	}
	if l.onKnown = true; len(l.spieltWas) > 0 {
		l.rufen(&l.laeuft)
	}
	l.activeOut()
}

// changed is one state_changed: its card, and the active set.
func (l *live) changed(s ha.State) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.cardOf(s)
	if l.activity(s) && l.onKnown {
		l.activeOut()
	}
	if l.merk(s) && l.onKnown {
		l.jetztOut()
	}
	if merkIn(l.spieltWas, s.EntityID, spieltGerade(s)) && l.onKnown {
		l.rufen(&l.laeuft)
	}
}

// merk notes what s says for /napi/jetzt and whether that changed (l.mu held).
func (l *live) merk(s ha.State) bool {
	return merkIn(l.jetztWas, s.EntityID, zaehlt("de", s))
}

// merkIn keeps was of the entity id and says whether it is another than before.
func merkIn(m map[string]string, id, was string) bool {
	if was == m[id] {
		return false
	}
	if was == "" {
		delete(m, id)
	} else {
		m[id] = was
	}
	return true
}

// spieltGerade is what a speaker plays, "" for none: its place in the song
// and its loudness are no news.
func spieltGerade(s ha.State) string {
	if !strings.HasPrefix(s.EntityID, "media_player.") || s.State != "playing" && s.State != "paused" {
		return ""
	}
	return fmt.Sprint(s.State, "\n", s.Attributes["media_title"], "\n", s.Attributes["media_artist"], "\n", s.Attributes["media_content_id"])
}

// jetztOut tells every stream whose watch asked for it that a line of /napi/jetzt may have changed:
// a jetzt frame, {} (each phone asks for its person's lines); within
// l.every of the last one it waits, and then one goes (l.mu held).
func (l *live) jetztOut() { l.rufen(&l.jetzt) }

func (l *live) rufen(r *weckruf) {
	now := time.Now()
	if now.Before(r.ready) {
		if !r.pending {
			r.pending = true
			time.AfterFunc(r.ready.Sub(now), func() {
				l.mu.Lock()
				defer l.mu.Unlock()
				r.pending = false
				l.rufen(r)
			})
		}
		return
	}
	r.ready = now.Add(r.alle)
	for me := range l.subs {
		if ws, ok := l.watches[me.device]; !ok || !r.will(ws) || !now.Before(ws.until) {
			continue
		}
		select {
		case me.ch <- []byte("event: " + r.name + "\ndata: {}\n\n"):
		default: // too slow: its next ask comes with the stream's next open
		}
	}
}

// card is s's card with a printer's words (withText) from the states seen
// and the registry Homes has in hand, never waiting for one; a marker's
// change sends its printer's card again, its words having changed (l.mu held).
func (l *live) card(s ha.State) map[string]any {
	l.states[s.EntityID] = s
	c := card(s)
	if c == nil || c["domain"] != "sensor" && c["domain"] != "vacuum" || l.ha == nil {
		return c
	}
	now, cancel := context.WithCancel(context.Background())
	cancel() // the registry in hand or none: no wait under l.mu
	reg, ok := l.ha.CachedRegistry(now)
	if ok && l.saugerKarte(s, c, reg) {
		return c
	}
	if ok && reg.Platforms[s.EntityID] == hausgeraet.Dienst {
		states := slices.Collect(maps.Values(l.states))
		if g, da := hausgeraet.Of(states, reg, s.EntityID, time.Now()); da && g.Status.EntityID == s.EntityID {
			withText(c, states, reg, "de", time.Now())
		} else if da { // what is left, how hot: its card again
			defer l.cardOf(g.Status)
		}
		return c
	}
	if !ok || reg.Platforms[s.EntityID] != "ipp" {
		return c
	}
	p, found := drucker.Of(slices.Collect(maps.Values(l.states)), reg, s.EntityID)
	switch {
	case !found:
	case p.Status.EntityID == s.EntityID: // in German here, what tells a change; each stream's in its language (send)
		withText(c, slices.Collect(maps.Values(l.states)), reg, "de", time.Now())
	case p.Status.EntityID != "":
		defer l.cardOf(p.Status)
	}
	return c
}

// saugerKarte puts a robot vacuum's device into its card from the states
// seen, and for a sensor of a vacuum's device (its battery, this run's
// area) sends the vacuum's card again; whether s was either (l.mu held).
func (l *live) saugerKarte(s ha.State, c map[string]any, reg ha.Registry) bool {
	if c["domain"] == "vacuum" {
		mitSauger(c, slices.Collect(maps.Values(l.states)), reg, time.Now())
		return true
	}
	d := reg.Devices[s.EntityID]
	if d == "" {
		return false
	}
	for id, v := range l.states {
		if strings.HasPrefix(id, "vacuum.") && reg.Devices[id] == d {
			defer l.cardOf(v)
			return true
		}
	}
	return false
}

// cardOf drops a state unless someone watches the entity and its card
// shows something new; a sensor goes out at most every l.every, its latest
// value always (l.mu held).
func (l *live) cardOf(s ha.State) {
	c := l.card(s)
	if c == nil {
		return
	}
	if len(l.watchers(s.EntityID)) == 0 {
		delete(l.last, s.EntityID)
		return
	}
	sig := map[string]any{}
	for k, v := range c {
		if k != "updated_at_ms" {
			sig[k] = v
		}
	}
	b, _ := json.Marshal(sig)
	if l.last[s.EntityID] == string(b) {
		return
	}
	if at, ok := c["updated_at_ms"].(int64); ok {
		if at < l.lastAt[s.EntityID] {
			return // older than what went out (a resync racing an event)
		}
		l.lastAt[s.EntityID] = at
	}
	l.last[s.EntityID] = string(b)
	if c["domain"] != "sensor" {
		l.send(s.EntityID, c)
		return
	}
	now := time.Now()
	if ready := l.ready[s.EntityID]; !now.Before(ready) {
		l.ready[s.EntityID] = now.Add(l.every)
		l.send(s.EntityID, c)
		return
	}
	if _, waiting := l.pending[s.EntityID]; !waiting {
		time.AfterFunc(l.ready[s.EntityID].Sub(now), func() { l.flush(s.EntityID) })
	}
	l.pending[s.EntityID] = c
}

// activity notes whether s is an actuator that is on or open, as
// /napi/portal/active counts it, and says whether the set moved (l.mu
// held). A state older than the last one read for the entity is dropped.
func (l *live) activity(s ha.State) bool {
	domain, _, _ := strings.Cut(s.EntityID, ".")
	if !actuatorDomains[domain] {
		return false
	}
	if t, err := time.Parse(time.RFC3339Nano, s.LastUpdated); err == nil {
		at := t.UnixMilli()
		if at < l.onAt[s.EntityID] {
			return false
		}
		l.onAt[s.EntityID] = at
	}
	st := strings.ToLower(s.State)
	on := st == "on" || st == "open"
	if on == l.on[s.EntityID] {
		return false
	}
	if on {
		l.on[s.EntityID] = true
	} else {
		delete(l.on, s.EntityID)
	}
	return true
}

// activeOut sends the active set to each stream that asked for it and has
// another; within l.every of the last send it waits, and then the latest
// set goes (l.mu held).
func (l *live) activeOut() {
	now := time.Now()
	if now.Before(l.onReady) {
		if !l.onPending {
			l.onPending = true
			time.AfterFunc(l.onReady.Sub(now), l.activeFlush)
		}
		return
	}
	sent := false
	for me := range l.subs {
		sent = l.activeTo(me) || sent
	}
	if sent {
		l.onReady = now.Add(l.every)
	}
}

// activeTo sends the set to one stream, if its device asked for it, the set
// is known and the stream has another; a stream too slow to take it keeps
// the set it had (l.mu held).
func (l *live) activeTo(me *listener) bool {
	ws, ok := l.watches[me.device]
	if !ok || !ws.active || !time.Now().Before(ws.until) || !l.onKnown {
		return false
	}
	ids := make([]string, 0, len(l.on))
	for id := range l.on {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	data, _ := json.Marshal(map[string]any{"entity_ids": ids})
	if string(data) == me.active {
		return false
	}
	select {
	case me.ch <- []byte("event: active_set\ndata: " + string(data) + "\n\n"):
		me.active = string(data)
		return true
	default:
		return false
	}
}

func (l *live) activeFlush() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.onPending = false
	l.activeOut()
}

func (l *live) flush(entity string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	c, ok := l.pending[entity]
	if !ok {
		return
	}
	delete(l.pending, entity)
	l.ready[entity] = time.Now().Add(l.every)
	l.send(entity, c)
}

// watchers are the open streams whose device watches entity (l.mu held).
func (l *live) watchers(entity string) []*listener {
	now := time.Now()
	var out []*listener
	for me := range l.subs {
		if ws, ok := l.watches[me.device]; ok && now.Before(ws.until) && ws.ids[entity] {
			out = append(out, me)
		}
	}
	return out
}

// send fans one card out (l.mu held). A stream too slow to take it loses
// the frame; the app re-reads its cards when it reconnects.
func (l *live) send(entity string, c map[string]any) {
	unit, reg := "", ha.Registry{}
	if l.ha != nil {
		now, cancel := context.WithCancel(context.Background())
		cancel() // the registry in hand or none: no wait under l.mu
		reg, _ = l.ha.CachedRegistry(now)
		unit = reg.TempUnit
	}
	frames := map[texte.Sprache][]byte{} // the card in each listener's language (worte), once each
	for _, me := range l.watchers(entity) {
		frame, ok := frames[me.sp]
		if !ok {
			card := worte(maps.Clone(c), l.states[entity], me.sp, unit)
			if p := reg.Platforms[entity]; p == "ipp" || p == hausgeraet.Dienst { // a printer's, an oven's words and achtung over worte's, in me.sp
				withText(card, slices.Collect(maps.Values(l.states)), reg, me.sp, time.Now())
			}
			data, _ := json.Marshal(map[string]any{"entity_id": entity, "card": card})
			frame = []byte("event: card_state\ndata: " + string(data) + "\n\n")
			frames[me.sp] = frame
		}
		select {
		case me.ch <- frame:
		default:
		}
	}
}

// sharedVersions is caldav.Client.FamilyVersions: a fingerprint per part.
type sharedVersions func(ctx context.Context) (kontakte, kalender string, err error)

// defaultSharedEvery: how often Homes looks whether the shared data changed
// while a phone listens. One PROPFIND of Homes' Radicale home; a phone's
// sync after the frame is what costs, and it comes once per change.
const defaultSharedEvery = 30 * time.Second

// watchShared reads the shared data's versions while anyone listens
// (haus#223): the first read is the baseline, every later change of a part
// is one gemeinsam frame {"teil": "kontakte"|"kalender"} to every open
// stream. The frame carries no data: the app syncs its Homes account, which
// fetches /napi/gemeinsam/… with its ETag. Radicale not answering keeps the
// baseline; nothing is sent until it answers again.
func (l *live) watchShared(ctx context.Context) {
	every := l.sharedEvery
	if every <= 0 {
		every = defaultSharedEvery
	}
	var kontakte, kalender string
	known := false
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		k, c, err := l.shared(ctx)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			protokoll.Printf("homes: shared versions: %v", err)
		case !known:
			kontakte, kalender, known = k, c, true
		default:
			if k != kontakte {
				l.sharedOut("kontakte")
			}
			if c != kalender {
				l.sharedOut("kalender")
			}
			kontakte, kalender = k, c
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// defaultWartetEvery: how often Homes looks whether something was decided
// or came up while an admin's phone listens; one read of Laib's Inbox and
// one of the Auftragsbrett, both on this box.
const defaultWartetEvery = 5 * time.Second

// watchWartet tells the phones when what waits changed (owner 2026-12-24:
// „Warum wird aktiv gefragt und nicht gepusht?“): Laib tells Homes nothing,
// so Homes looks, once for all phones. A source that did not answer
// (ok false) keeps the baseline.
func (l *live) watchWartet(ctx context.Context) {
	t := time.NewTicker(cmp.Or(l.wartetEvery, defaultWartetEvery))
	defer t.Stop()
	was, known := "", false
	for {
		if l.adminHoert() {
			if ids, ok := l.wartet(ctx); ok && ctx.Err() == nil {
				if known && ids != was {
					l.mu.Lock()
					l.jetztOut()
					l.mu.Unlock()
				}
				was, known = ids, true
			}
		} else {
			known = false // her next stream's app asks for itself when it opens
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// adminHoert says whether an admin's phone has a stream open.
func (l *live) adminHoert() bool {
	l.mu.Lock()
	hoeren := map[string]bool{}
	for me := range l.subs {
		hoeren[me.person] = true
	}
	l.mu.Unlock()
	delete(hoeren, "")
	return slices.ContainsFunc(slices.Collect(maps.Keys(hoeren)), l.admin)
}

// sharedOut sends one gemeinsam frame to every open stream.
func (l *live) sharedOut(teil string) {
	l.out("gemeinsam", map[string]string{"teil": teil}, "")
}

// out sends one frame of event to every open stream, or with person set
// to set to that person's; one too slow to take it loses it. How many streams it went to.
func (l *live) out(event string, payload map[string]string, person string) int {
	data := []byte("{}")
	if payload != nil {
		data, _ = json.Marshal(payload)
	}
	frame := []byte("event: " + event + "\ndata: " + string(data) + "\n\n")
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for me := range l.subs {
		if person != "" && me.person != person {
			continue
		}
		select {
		case me.ch <- frame:
			n++
		default:
		}
	}
	return n
}

// messungOut is one messung frame {"id"} to the streams of the request's
// person (ADR 0006 §5): a running app fetches what waits for it. Lost, the
// app asks again when its stream opens and when it comes to the front.
func (l *live) messungOut(a messen.Anfrage) {
	l.out("messung", map[string]string{"id": a.ID}, a.An)
}

// korrekturOut is one korrektur frame {"id"} to the streams of person's
// devices (field bug 2026-11-29): a correction of their own contacts waits
// for the phone, and a running app writes it at once. Lost, the app asks
// again when its stream opens.
func (l *live) korrekturOut(person, id string) {
	if person != "" {
		l.out("korrektur", map[string]string{"id": id}, person)
	}
}

// karteOut is one karte frame {"uid"} to the streams of person's devices (owner 2026-12-01, frisch
// vor dem Schreiben): their contact's page was opened, and the app sends that one card as the phone
// has it now (POST /napi/kontakte/karte). false: none of their devices listens.
func (l *live) karteOut(person, uid string) bool {
	return person != "" && uid != "" && l.out("karte", map[string]string{"uid": uid}, person) > 0
}
