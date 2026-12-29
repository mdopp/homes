package anzeige

import (
	"context"
	"testing"
	"time"
)

// Wer wartet, erfährt es sofort; was gezeigt werden soll, gilt nur für den Raum und nur so lange.
func TestWinke(t *testing.T) {
	var w Winke
	ctx, ende := context.WithTimeout(t.Context(), 5*time.Second)
	defer ende()
	da := make(chan uint64)
	go func() { da <- w.Warten(ctx, 0) }()
	select {
	case n := <-da:
		t.Fatalf("nothing happened, and it said %d", n)
	case <-time.After(30 * time.Millisecond):
	}
	now := time.Now()
	w.Zeigen("Küche", Wetter, now, 15*time.Second)
	if n := <-da; n != 1 {
		t.Errorf("stand %d", n)
	}
	if n := w.Warten(ctx, 0); n != 1 { // it happened between two questions
		t.Errorf("missed: %d", n)
	}
	if was, seit, rest := w.Zeigt("Küche", now.Add(5*time.Second)); was != Wetter || !seit.Equal(now) || rest != 10*time.Second {
		t.Errorf("%q %v", was, rest)
	}
	if was, _, _ := w.Zeigt("Küche", now.Add(15*time.Second)); was != "" {
		t.Error("it stays")
	}
	if was, _, _ := w.Zeigt("Bad", now); was != "" {
		t.Error("another room's")
	}
	kurz, aus := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer aus()
	if n := w.Warten(kurz, 1); n != 1 {
		t.Errorf("nothing new: %d", n)
	}
}
