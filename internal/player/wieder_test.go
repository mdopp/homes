package player

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/daheim"
)

// Ein Sender, der verstummt, spielt von selbst weiter, sobald er wieder
// liefert; was ein Mensch ausmacht, bleibt aus.
func TestEinSenderKommtWieder(t *testing.T) {
	var stumm atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if stumm.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.Write(make([]byte, 20<<10))
	}))
	defer srv.Close()
	const kueche = "media_player.kueche"
	jetzt := time.Now()
	for _, c := range []struct {
		name   string
		danach func(*Lautsprecher) // while it is silent
		tot    bool                // the station delivers nothing when it stops
		nach   time.Duration       // until it delivers again
		wieder bool
	}{
		{"the station failed", nil, true, time.Minute, true},
		{"a person switched it off", nil, false, time.Minute, false},
		{"too late", nil, true, 16 * time.Minute, false},
		{"pause and play meanwhile", func(l *Lautsprecher) {
			l.RaumSteuern(daheim.Erlaubt(t.Context()), kueche, "pause", 0)
			l.RaumSteuern(daheim.Erlaubt(t.Context()), kueche, "weiter", 0)
		}, true, time.Minute, true},
		{"pause meanwhile", func(l *Lautsprecher) { l.RaumSteuern(daheim.Erlaubt(t.Context()), kueche, "pause", 0) }, true, time.Minute, false},
		{"off meanwhile, by Music Assistant's name", func(l *Lautsprecher) { l.MusikSteuern(daheim.Erlaubt(t.Context()), kueche+"_ma", "aus", 0) }, true, time.Minute, false},
	} {
		l, f := haus(t)
		l.Fetch = abruf.Fetcher{AllowPrivate: true, Wait: time.Second}
		l.Sender = func(_ context.Context, a string) bool { return strings.HasPrefix(a, srv.URL) }
		stumm.Store(false)
		f.Set(kueche+"_ma", "playing", spielt("Nachrichten", "builtin://radio/"+srv.URL+"/a.mp3"))
		l.senderBlick(t.Context(), jetzt)
		stumm.Store(c.tot)
		f.Set(kueche+"_ma", "idle", spielt("", ""))
		vorher := len(f.Calls())
		l.senderBlick(t.Context(), jetzt)
		if c.danach != nil {
			c.danach(l)
		}
		l.senderBlick(t.Context(), jetzt.Add(10*time.Second))
		if n := len(f.Calls()); n != vorher {
			t.Errorf("%s: something was ordered while it was silent: %v", c.name, f.Calls()[vorher:])
		}
		stumm.Store(false)
		l.senderBlick(t.Context(), jetzt.Add(c.nach))
		kam := false
		for _, r := range f.Calls()[vorher:] {
			kam = kam || strings.Contains(fmt.Sprint(r), "play_media") && strings.Contains(fmt.Sprint(r), srv.URL)
		}
		if kam != c.wieder {
			t.Errorf("%s: plays again %v, want %v: %v", c.name, kam, c.wieder, f.Calls()[vorher:])
		}
	}
}
