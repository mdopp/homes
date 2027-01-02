// Package daheim is the one rule for acting on the house (ADR 0009): a
// device, whatever kind, is switched only from the house's own network, the
// router's WireGuard included, or by a person signed in on a page, who from
// outside gave a second factor. A phone's token alone switches nothing from
// outside; a phone that signs the request with a key only its owner's finger
// opens (Unterwegs) does.
//
// The permission travels in the request's context. Whoever knows it gives it
// (Erlaubt, NachAdresse: the guards before the routes); what acts asks for it
// (Pruefen: the one place each client writes to Home Assistant, asks the
// Bote, or starts the scanner). A context nobody gave one refuses, so a new
// path that forgets it switches nothing.
package daheim

import (
	"context"
	"net/http"
	"net/netip"
	"strings"
	"sync/atomic"

	"github.com/mdopp/homes/internal/protokoll"
)

// ErrDraussen is an act on the house without the permission: from outside
// with a device's token, or by a path that has none. The house was not asked.
var ErrDraussen = protokoll.Errorf("daheim: the house is switched only from home or signed in with a second factor")

type schluessel struct{}

type erlaubnis struct {
	ja       bool
	stufe    Stufe
	verlangt atomic.Bool // something wanted to act
	alltag   atomic.Bool // and it was nothing more than everyday
}

// Stufe is what a phone outside the house proved for one request.
type Stufe int

const (
	// Kann: it has keys, and did not sign: it reads, and hears how to go on.
	Kann Stufe = iota + 1
	// Alltaeglich: signed with the key that a finger opens for five minutes:
	// what is marked Alltag, a lamp or a speaker.
	Alltaeglich
	// Jedes: signed with the key that wants the finger each time: everything,
	// a door too.
	Jedes
)

// Unterwegs is ctx for a request from outside whose phone has keys.
func Unterwegs(ctx context.Context, s Stufe) context.Context {
	return context.WithValue(ctx, schluessel{}, &erlaubnis{ja: s == Jedes, stufe: s})
}

// HatSchluessel says whether ctx is a request from outside whose phone has
// keys: a refusal tells it how to go on, so what is asked first („wirklich
// öffnen?“) is not asked for nothing.
func HatSchluessel(ctx context.Context) bool {
	e, _ := ctx.Value(schluessel{}).(*erlaubnis)
	return e != nil && e.stufe != 0
}

// Alltag marks what runs under ctx as everyday, no door and nothing that may
// open one: a phone's five-minute key is enough. Only the caller that checked
// may say it (TestWerSchaltenDarf); unmarked, an act wants the finger.
func Alltag(ctx context.Context) context.Context {
	e, _ := ctx.Value(schluessel{}).(*erlaubnis)
	if e == nil || e.stufe == 0 || e.ja {
		return ctx
	}
	if e.stufe == Alltaeglich {
		return mit(ctx, true)
	}
	e.alltag.Store(true)
	return ctx
}

// NurAlltag says that what was refused under ctx was everyday.
func NurAlltag(ctx context.Context) bool {
	e, _ := ctx.Value(schluessel{}).(*erlaubnis)
	return e != nil && e.alltag.Load()
}

func mit(ctx context.Context, ja bool) context.Context {
	return context.WithValue(ctx, schluessel{}, &erlaubnis{ja: ja})
}

// Erlaubt lets what runs under ctx act on the house. Only for a caller that
// knows why (TestWerSchaltenDarf lists them all): a signed-in person's page,
// a guest or a program of the box at home, Homes' own bookkeeping.
func Erlaubt(ctx context.Context) context.Context { return mit(ctx, true) }

// NachAdresse is ctx for a request that has nothing but a device's token:
// it may act when it comes from home (Zuhause).
func NachAdresse(r *http.Request) context.Context { return mit(r.Context(), Zuhause(r)) }

// Darf says whether ctx may act on the whole house, for a caller that has
// another way for one that may not; it refuses nothing.
func Darf(ctx context.Context) bool {
	e, _ := ctx.Value(schluessel{}).(*erlaubnis)
	return e != nil && e.ja && !Begrenzt(ctx)
}

// Pruefen is ErrDraussen when ctx may not act on the house, and ErrGrenze for
// a person with a limit: what acts without naming a thing may do anything.
func Pruefen(ctx context.Context) error {
	if Begrenzt(ctx) {
		return ErrGrenze
	}
	return Hier(ctx)
}

// Hier is Pruefen without the person's limit, for what only looks, or names
// its thing to Home Assistant's client, which asks Ziel.
func Hier(ctx context.Context) error {
	if zuhause, kind := ctx.Value(kindKey{}).(bool); kind && !zuhause {
		return ErrGrenze
	}
	e, _ := ctx.Value(schluessel{}).(*erlaubnis)
	if e == nil {
		return ErrDraussen
	}
	if !e.ja {
		e.verlangt.Store(true)
		return ErrDraussen
	}
	return nil
}

// Abgewiesen says whether something under ctx was refused.
func Abgewiesen(ctx context.Context) bool {
	e, _ := ctx.Value(schluessel{}).(*erlaubnis)
	return e != nil && e.verlangt.Load()
}

// netze is the house's network as Caddy's LAN rule means it (private_ranges;
// laib internal/render lanNetworks): the router's WireGuard hands out
// addresses in it. A device's public IPv6 address is not in it, nor is the
// router's own when a phone at home takes the public way: both are outside.
var netze = func() (ps []netip.Prefix) {
	for _, s := range strings.Fields("192.168.0.0/16 172.16.0.0/12 10.0.0.0/8 127.0.0.0/8 fd00::/8 ::1/128") {
		ps = append(ps, netip.MustParsePrefix(s))
	}
	return ps
}()

// Zuhause says whether Caddy saw the request come from the house's network.
// Caddy sets X-Forwarded-For to the address it sees and drops the client's
// own (it trusts no proxy); its last entry is Caddy's word. Without one, more
// than one header, or one that is no address, the request is from outside.
func Zuhause(r *http.Request) bool {
	h := r.Header.Values("X-Forwarded-For")
	if len(h) != 1 {
		return false
	}
	a, err := netip.ParseAddr(strings.TrimSpace(h[0][strings.LastIndexByte(h[0], ',')+1:]))
	if err != nil {
		return false
	}
	a = a.Unmap().WithZone("")
	for _, p := range netze {
		if p.Contains(a) {
			return true
		}
	}
	return false
}
