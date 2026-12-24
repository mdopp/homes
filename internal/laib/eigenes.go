package laib

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// eigenesFresh is how old a kept status file may be before it is read again.
const eigenesFresh = 10 * time.Second

// eigenesKept is one service's last answer; frei holds the one read at a time.
type eigenesKept struct {
	mu   sync.Mutex
	own  json.RawMessage
	at   time.Time
	frei sync.Mutex
}

// Eigenes is what a service's status file says, at once: Laib measures for
// two seconds before it answers a status (2026-12-24), so a page shows the
// last answer and a newer one is read behind it. Only the first one waits.
func (c *Client) Eigenes(ctx context.Context, service string) (json.RawMessage, error) {
	k := c.eigenesVon(service)
	k.mu.Lock()
	own, at := k.own, k.at
	k.mu.Unlock()
	if at.IsZero() {
		return c.eigenesLesen(ctx, service, k)
	}
	if time.Since(at) > eigenesFresh && k.frei.TryLock() {
		go func() {
			defer k.frei.Unlock()
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 20*time.Second)
			defer cancel()
			if _, err := c.eigenesLesen(ctx, service, k); err != nil {
				protokoll.Printf("homes: laib status %s: %v", protokoll.Wort(service), err)
			}
		}()
	}
	return own, nil
}

// EigenesFrisch asks Laib now, for what decides who may do something.
func (c *Client) EigenesFrisch(ctx context.Context, service string) (json.RawMessage, error) {
	return c.eigenesLesen(ctx, service, c.eigenesVon(service))
}

func (c *Client) eigenesVon(service string) *eigenesKept {
	v, _ := c.eigenes.LoadOrStore(service, &eigenesKept{})
	return v.(*eigenesKept)
}

func (c *Client) eigenesLesen(ctx context.Context, service string, k *eigenesKept) (json.RawMessage, error) {
	_, own, err := c.ServiceStatus(ctx, service)
	if err != nil {
		return nil, err
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	k.own, k.at = own, time.Now()
	return own, nil
}
