package napi

import (
	"context"
	"sync"
	"testing"
	"time"
)

// Owner 2026-12-24: „Warum wird aktiv gefragt und nicht gepusht?“ — an
// approval given anywhere is a jetzt frame to the phones that listen; the
// first look, an unchanged one and a source that does not answer send
// nothing, and without an admin listening nobody is asked.
func TestADecisionIsPushed(t *testing.T) {
	l := newLive(nil, time.Minute, time.Millisecond)
	var mu sync.Mutex
	ids, ok, n := "entscheidung 1\n", true, 0
	l.wartet = func(context.Context) (string, bool) {
		mu.Lock()
		defer mu.Unlock()
		n++
		return ids, ok
	}
	l.wartetEvery = 5 * time.Millisecond
	l.admin = func(p string) bool { return p == "petra" }
	looks := func() int { mu.Lock(); defer mu.Unlock(); return n }
	set := func(s string, o bool) { mu.Lock(); ids, ok = s, o; mu.Unlock() }

	hear := func(person string) *listener {
		me := &listener{device: person, person: person, ch: make(chan []byte, 16), kick: make(chan struct{})}
		l.mu.Lock()
		l.watches[person] = watchSet{jetzt: true, until: time.Now().Add(time.Hour)}
		l.mu.Unlock()
		l.join(me)
		return me
	}
	settle := func() {
		t.Helper()
		want := looks() + 3
		for i := 0; i < 400 && looks() < want; i++ {
			time.Sleep(5 * time.Millisecond)
		}
		if looks() < want {
			t.Fatal("nobody looks")
		}
	}
	anna := hear("anna")
	defer l.leave(anna)
	time.Sleep(40 * time.Millisecond)
	if looks() != 0 {
		t.Fatalf("no admin listens, yet %d looks", looks())
	}
	petra := hear("petra")
	settle()
	if len(petra.ch) != 0 {
		t.Fatal("the baseline sent a frame")
	}
	set("", false)
	settle()
	set("entscheidung 1\n", true)
	settle()
	if len(petra.ch) != 0 {
		t.Fatal("a silent source is no decision")
	}
	set("", true)
	settle()
	if len(petra.ch) != 1 || string(<-petra.ch) != "event: jetzt\ndata: {}\n\n" {
		t.Fatal("decided: one jetzt frame")
	}
	l.leave(petra)
	time.Sleep(40 * time.Millisecond)
	was := looks()
	time.Sleep(40 * time.Millisecond)
	if looks() != was {
		t.Error("the last admin left, yet Homes goes on asking")
	}
}
