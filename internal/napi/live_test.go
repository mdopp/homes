package napi

import (
	"context"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// A resync reads HA's states while events keep coming: a snapshot older
// than an event already taken does not undo it (haus#28).
func TestAnOlderSnapshotDoesNotFlipTheActiveSetBack(t *testing.T) {
	fake := hafake.New("t")
	defer fake.Close()
	fake.Set("light.flur", "off", map[string]any{"friendly_name": "Flur"}) // last_updated 2026-10-14T10:00:00.123
	l := newLive(&ha.Client{URL: fake.URL, Token: "t"}, time.Minute, time.Second)
	l.changed(ha.State{EntityID: "light.flur", State: "on", LastUpdated: "2026-10-14T10:00:05Z"})
	l.resync(context.Background())
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.on["light.flur"] {
		t.Fatal("the older snapshot switched the light off again")
	}
}

// The active set goes only to a device whose watch says active and has
// not expired (haus#28).
func TestActiveSetNotToAnExpiredWatch(t *testing.T) {
	l := newLive(nil, time.Minute, time.Second)
	now := time.Now()
	gone := &listener{device: "gone", ch: make(chan []byte, 4), kick: make(chan struct{})}
	quiet := &listener{device: "quiet", ch: make(chan []byte, 4), kick: make(chan struct{})}
	here := &listener{device: "here", ch: make(chan []byte, 4), kick: make(chan struct{})}
	l.mu.Lock()
	l.watches["gone"] = watchSet{active: true, until: now.Add(-time.Second)}
	l.watches["quiet"] = watchSet{until: now.Add(time.Hour)}
	l.watches["here"] = watchSet{active: true, until: now.Add(time.Hour)}
	l.subs[gone], l.subs[quiet], l.subs[here] = true, true, true
	l.on["light.flur"], l.onKnown = true, true // as after a resync
	l.activeOut()
	l.mu.Unlock()
	if len(gone.ch) != 0 || len(quiet.ch) != 0 {
		t.Fatalf("an expired or inactive watch got the set: %d %d", len(gone.ch), len(quiet.ch))
	}
	if len(here.ch) != 1 {
		t.Fatalf("the active watch got %d frames", len(here.ch))
	}
}

// A frame that reaches nobody records nothing: a stream too slow to take
// the set keeps the one it had, and the interval does not start, so the
// set goes out as soon as the stream can take it (haus#28).
func TestASetNobodyTookIsNotSent(t *testing.T) {
	l := newLive(nil, time.Minute, time.Hour)
	slow := &listener{device: "slow", ch: make(chan []byte, 1), kick: make(chan struct{})}
	slow.ch <- []byte("full")
	l.mu.Lock()
	l.watches["slow"] = watchSet{active: true, until: time.Now().Add(time.Hour)}
	l.subs[slow] = true
	l.on["light.flur"], l.onKnown = true, true
	l.activeOut()
	l.mu.Unlock()
	<-slow.ch // the stream catches up
	l.mu.Lock()
	l.activeOut()
	l.mu.Unlock()
	select {
	case f := <-slow.ch:
		if string(f) != "event: active_set\ndata: {\"entity_ids\":[\"light.flur\"]}\n\n" {
			t.Fatalf("frame: %q", f)
		}
	default:
		t.Fatal("the set that never arrived was taken as sent")
	}
}

// A change that may change /napi/jetzt's lines (a window opens, a lamp goes
// on, a device goes away) is a jetzt frame to every stream whose watch asked (jetzt: true), {}; a sensor's
// new value or the same state again is none; a second within l.every
// waits and then goes once (owner 2026-12-10, the permanent notification).
func TestJetztFrame(t *testing.T) {
	l := newLive(nil, time.Minute, 50*time.Millisecond)
	a := &listener{device: "a", ch: make(chan []byte, 8), kick: make(chan struct{})}
	b := &listener{device: "b", ch: make(chan []byte, 8), kick: make(chan struct{})}
	alt := &listener{device: "alt", ch: make(chan []byte, 8), kick: make(chan struct{})}
	l.mu.Lock()
	l.subs[a], l.subs[b], l.subs[alt], l.onKnown = true, true, true, true
	for _, d := range []string{"a", "b"} {
		l.watches[d] = watchSet{jetzt: true, until: time.Now().Add(time.Hour)}
	}
	l.watches["alt"] = watchSet{until: time.Now().Add(time.Hour)} // an app that does not ask
	l.mu.Unlock()
	fenster := map[string]any{"device_class": "window"}
	l.changed(ha.State{EntityID: "binary_sensor.fenster_bad", State: "on", Attributes: fenster})
	for _, me := range []*listener{a, b} {
		if f := <-me.ch; string(f) != "event: jetzt\ndata: {}\n\n" {
			t.Fatalf("frame: %q", f)
		}
	}
	l.changed(ha.State{EntityID: "binary_sensor.fenster_bad", State: "on", Attributes: fenster})
	l.changed(ha.State{EntityID: "sensor.temp", State: "21.5", Attributes: map[string]any{"device_class": "temperature"}})
	if len(a.ch) != 0 {
		t.Fatalf("no change, yet %d frames", len(a.ch))
	}
	l.changed(ha.State{EntityID: "light.kueche", State: "on"})
	l.changed(ha.State{EntityID: "sensor.drucker", State: "unavailable"})
	if len(a.ch) != 0 {
		t.Fatalf("within the interval: %d frames at once", len(a.ch))
	}
	time.Sleep(150 * time.Millisecond)
	if len(a.ch) != 1 {
		t.Fatalf("after the interval: %d frames, want the one that waited", len(a.ch))
	}
	if len(alt.ch) != 0 {
		t.Errorf("a device whose watch did not ask got %d jetzt frames", len(alt.ch))
	}
	if got := zaehlt("de", ha.State{EntityID: "cover.rollo", State: "open", Attributes: map[string]any{"device_class": "shutter"}}); got != "" {
		t.Errorf("a shutter open is the day's: %q", got)
	}
}
