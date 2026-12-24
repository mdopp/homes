package laib

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// Laib takes two seconds for a status: only the first page waits, the next
// has the last answer at once while a newer one is read behind it;
// EigenesFrisch, for what decides who may delete, always asks.
func TestEigenesAnswersAtOnce(t *testing.T) {
	var n atomic.Int32
	warte := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i := n.Add(1)
		if i == 2 {
			<-warte // the read behind the page
		}
		text := fmt.Sprintf(`{"services":[{"name":"beets","eigenes":{"n":%d}}]}`, i)
		json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{"content": []map[string]any{{"type": "text", "text": text}}}})
	}))
	defer srv.Close()
	c := &Client{URL: srv.URL, Token: "t"}
	soll := func(f func(context.Context, string) (json.RawMessage, error), want string) {
		t.Helper()
		if own, err := f(context.Background(), "beets"); err != nil || string(own) != want {
			t.Fatalf("%s %v, want %s", own, err, want)
		}
	}
	soll(c.Eigenes, `{"n":1}`)
	soll(c.Eigenes, `{"n":1}`)
	if n.Load() != 1 {
		t.Fatalf("asked %d times within %s", n.Load(), eigenesFresh)
	}
	k := c.eigenesVon("beets")
	k.mu.Lock()
	k.at = time.Now().Add(-time.Hour)
	k.mu.Unlock()
	soll(c.Eigenes, `{"n":1}`) // old, but at once
	soll(c.Eigenes, `{"n":1}`) // and one read behind it, not two
	close(warte)
	for !k.frei.TryLock() { // until the read is done
		time.Sleep(time.Millisecond)
	}
	k.frei.Unlock()
	soll(c.Eigenes, `{"n":2}`)
	soll(c.EigenesFrisch, `{"n":3}`)
}
