package pages

import (
	"cmp"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/kinderbild"
	"github.com/mdopp/homes/internal/protokoll"
)

// The alarm clock of a child's display (owner 2026-12-30). The e-reader has no
// loudspeaker, so the box's voice says good morning on the child's speaker,
// again and again and a little louder, until somebody says „Ich bin wach“.
const (
	weckBlick   = 2 * time.Second
	weckRuf     = 12 * time.Second // from one call to the next
	weckLaenger = 15 * time.Minute // nobody is there: it gives up
	weckSpaeter = 5 * time.Minute
	weckLeise   = 0.5 // of what the parents allow, at first
	weckStufen  = 8.0 // calls until it is as loud as they allow
)

// weckruf is an alarm that goes, or waits its five minutes.
type weckruf struct {
	halt   context.CancelFunc // nil: it waits
	wieder time.Time
}

// Wecken rings the displays' alarms until ctx ends.
func (k *KinderSpieler) Wecken(ctx context.Context, cfg StartConfig) {
	if k == nil || cfg.Anzeigen == nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(weckBlick):
			k.weckSchauen(ctx, cfg)
		}
	}
}

func (k *KinderSpieler) weckSchauen(ctx context.Context, cfg StartConfig) {
	now, _ := cfg.clock()
	faellig, err := cfg.Anzeigen.Klingeln(now)
	if err != nil {
		protokoll.Printf("homes: anzeige: the alarms: %v", err)
	}
	k.mu.Lock()
	for _, a := range cfg.Anzeigen.Alle() {
		if w := k.weckt[a.ID]; w != nil && w.halt == nil && !now.Before(w.wieder) {
			faellig = append(faellig, a)
		}
	}
	k.mu.Unlock()
	for _, a := range faellig {
		if a.Kinder != nil {
			k.klingeln(ctx, cfg, a)
		}
	}
}

func (k *KinderSpieler) klingeln(ctx context.Context, cfg StartConfig, a anzeige.Anzeige) {
	ctx, halt := context.WithTimeout(daheim.Erlaubt(ctx), weckLaenger) // it was set at home, on the display itself
	w := &weckruf{halt: halt}
	k.mu.Lock()
	if k.weckt == nil {
		k.weckt = map[string]*weckruf{}
	}
	if da := k.weckt[a.ID]; da != nil && da.halt != nil {
		k.mu.Unlock()
		halt()
		return
	}
	k.weckt[a.ID] = w
	k.mu.Unlock()
	protokoll.Printf("homes: anzeige %s: its alarm rings", protokoll.Wort(a.ID))
	cfg.Anzeigen.Geaendert()
	go func() {
		k.rufen(ctx, cfg, a, w)
		halt()
		k.mu.Lock()
		von := k.weckt[a.ID] == w && w.halt != nil // nobody came
		if von {
			delete(k.weckt, a.ID)
		}
		k.mu.Unlock()
		if von {
			cfg.Anzeigen.Geaendert()
		}
	}()
}

// rufen says good morning on the child's speaker until ctx ends, then leaves it as it was.
func (k *KinderSpieler) rufen(ctx context.Context, cfg StartConfig, a anzeige.Anzeige, w *weckruf) {
	h, box := k.Boxen.HA, a.Kinder.Box
	tun := func(ctx context.Context, wo, was string, daten map[string]any) {
		if _, err := h.Call(ctx, wo, was, daten); err != nil && ctx.Err() == nil {
			protokoll.Printf("homes: anzeige %s: its alarm: %s: %v", protokoll.Wort(a.ID), was, err)
		}
	}
	laut := func(ctx context.Context, v any) {
		tun(ctx, "media_player", "volume_set", map[string]any{"entity_id": box, "volume_level": v})
	}
	vorher, err := h.State(ctx, box)
	if err != nil {
		protokoll.Printf("homes: anzeige %s: its alarm: the speaker: %v", protokoll.Wort(a.ID), err)
	}
	states, err := h.States(ctx)
	stimme := weckStimme(states)
	if stimme == "" {
		protokoll.Printf("homes: anzeige %s: its alarm is only to be seen, no voice: %v", protokoll.Wort(a.ID), err)
		<-ctx.Done()
		return
	}
	for n := 0; ctx.Err() == nil; n++ {
		laut(ctx, float64(a.Kinder.Laut)/100*min(1, weckLeise+(1-weckLeise)*float64(n)/weckStufen))
		now, _ := cfg.clock()
		tun(ctx, "tts", "speak", map[string]any{"entity_id": stimme, "media_player_entity_id": box, "message": weckGruss(now) + " " + weckSatz(now)})
		select {
		case <-ctx.Done():
		case <-time.After(cmp.Or(k.Ruf, weckRuf)):
		}
	}
	danach, ende := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer ende()
	tun(danach, "media_player", "media_stop", map[string]any{"entity_id": box})
	if v, da := vorher.Attributes["volume_level"].(float64); da {
		laut(danach, v)
	}
}

// weckStimme is the box's own voice, never one that asks the internet; "": there is none.
func weckStimme(states []ha.State) string {
	for _, s := range states {
		if strings.HasPrefix(s.EntityID, "tts.") && s.State != "unavailable" && !strings.Contains(s.EntityID, "google") && !strings.Contains(s.EntityID, "cloud") {
			return s.EntityID
		}
	}
	return ""
}

func weckGruss(now time.Time) string {
	if now.Hour() < 11 {
		return "Guten Morgen!"
	}
	return "Hallo!"
}

func weckSatz(now time.Time) string {
	if now.Minute() == 0 {
		return fmt.Sprintf("Es ist %d Uhr.", now.Hour())
	}
	return fmt.Sprintf("Es ist %d Uhr %d.", now.Hour(), now.Minute())
}

// klingelt says whether the display's alarm goes just now.
func (k *KinderSpieler) klingelt(id string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	w := k.weckt[id]
	return w != nil && w.halt != nil
}

// stillen ends the alarm, spaeter: for five minutes.
func (k *KinderSpieler) stillen(cfg StartConfig, id string, spaeter bool) {
	now, _ := cfg.clock()
	k.mu.Lock()
	defer k.mu.Unlock()
	w := k.weckt[id]
	if w == nil {
		return
	}
	if w.halt != nil {
		w.halt()
	}
	delete(k.weckt, id)
	if spaeter {
		k.weckt[id] = &weckruf{wieder: now.Add(weckSpaeter)}
	}
}

// naechster is when the display rings next, the five minutes among it; zero: never.
func (k *KinderSpieler) naechster(a anzeige.Anzeige, now time.Time) time.Time {
	k.mu.Lock()
	defer k.mu.Unlock()
	if w := k.weckt[a.ID]; w != nil && w.halt == nil {
		return w.wieder
	}
	um, _ := a.Uhr().Naechstes(now)
	return um
}

// weckBild is the alarm that holds, as the page of the clock shows it.
func (k *KinderSpieler) weckBild(a anzeige.Anzeige, now time.Time) kinderbild.Weck {
	return weckSeite(a.Uhr(), k.naechster(a, now), now)
}

// weckEntwurf is the alarm as it is being set.
func (k *KinderSpieler) weckEntwurf(a anzeige.Anzeige, s kinderStand, now time.Time) kinderbild.Weck {
	w := a.Uhr()
	if s.weck != nil {
		w = *s.weck
	}
	um, _ := w.Naechstes(now)
	return weckSeite(w, um, now)
}

func weckSeite(w anzeige.Wecker, um, now time.Time) kinderbild.Weck {
	out := kinderbild.Weck{An: w.An, Stunde: w.Stunde, Minute: w.Minute, Tage: w.Tage}
	if um.IsZero() {
		return out
	}
	out.An, out.Stunde, out.Minute = true, um.Hour(), um.Minute() // after „Noch 5 Minuten“ that one
	heute := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, now.Location())
	tag := time.Date(um.Year(), um.Month(), um.Day(), 12, 0, 0, 0, now.Location())
	switch n := int(tag.Sub(heute).Hours()+1) / 24; n {
	case 0:
		out.Wann = "heute"
	case 1:
		out.Wann = "morgen, " + wochentage[um.Weekday()]
	default:
		out.Wann = "am " + wochentage[um.Weekday()]
	}
	return out
}

// weckTun is a finger where the alarm is set. What it changes holds only with
// „Fertig“ (owner 2026-12-30: „etwas wo ich schnell aus versehen drauf clicken
// kann!“); the house leaves it as it was.
func (k *KinderSpieler) weckTun(cfg StartConfig, a anzeige.Anzeige, f kinderbild.Feld) bool {
	if f.Tun == kinderbild.WeckSeite {
		w := a.Uhr()
		w.An = true // who comes here wants one
		k.setzen(a.ID, func(s *kinderStand) { s.reiter, s.weck = kinderbild.WeckSeite, &w })
		return true
	}
	s := k.lesen(a.ID)
	if s.weck == nil {
		return false
	}
	w := *s.weck
	n, _ := strconv.Atoi(f.ID)
	switch f.Tun {
	case kinderbild.WeckAn:
		w.An = !w.An
	case kinderbild.WeckZeit:
		w.Schieben(n)
	case kinderbild.WeckTag:
		n = min(max(n, 0), 6)
		w.Tage[n] = !w.Tage[n]
	case kinderbild.WeckGilt:
		if err := cfg.Anzeigen.Weckt(a.ID, func(x *anzeige.Wecker) { *x = w }); err != nil {
			protokoll.Printf("homes: anzeige %s: its alarm was not kept: %v", protokoll.Wort(a.ID), err)
			return true // the page stays, with what was set
		}
		k.stillen(cfg, a.ID, false) // the five minutes are over, too
		k.setzen(a.ID, func(s *kinderStand) { s.reiter, s.weck = kinderbild.KindUhr, nil })
		return true
	default:
		return false
	}
	k.setzen(a.ID, func(s *kinderStand) { s.weck = &w })
	return true
}
