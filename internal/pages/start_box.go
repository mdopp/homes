package pages

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/plugin"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/warten"
)

// Start does not wait for laib (haus#67; owner 2026-11-03: not even
// briefly): laib's status takes a second, the rest of Start a few
// milliseconds. Homes keeps the status statusFresh, and while it is older
// but not past statusKeep uses it at once and reads it anew behind the
// page; Deine Aufgaben comes whole from StartBoxPath once laib has answered.
// Variables for the tests.
var (
	statusFresh = 45 * time.Second
	statusKeep  = 5 * time.Minute
	boxInline   = time.Duration(0)
)

// boxStatuses are the kept statuses, one per Laib: Start and Willkommen
// share one read.
var (
	boxStatusesMu sync.Mutex
	boxStatuses   = map[*laib.Client]*boxStatus{}
)

// boxStatusFor is c's kept status.
func boxStatusFor(c *laib.Client) *boxStatus {
	boxStatusesMu.Lock()
	defer boxStatusesMu.Unlock()
	s := boxStatuses[c]
	if s == nil {
		s = &boxStatus{laib: c}
		boxStatuses[c] = s
	}
	return s
}

// StartBoxPath is where Start fetches Deine Aufgaben with Laib's part.
const StartBoxPath = "/start/box"

// boxStatus is laib's status, kept for Start: one read at a time, which
// every page asking meanwhile shares; a failed read is not kept.
type boxStatus struct {
	laib *laib.Client

	mu       sync.Mutex
	ready    laib.Readiness
	services []laib.Service
	at       time.Time     // when the kept status was read; zero: none
	err      error         // the last read's
	running  chan struct{} // the read under way, closed when it is done
}

// read is the status if one is fresh; else it starts a read (or joins the
// one under way), answers at once with a status kept less than statusKeep,
// and without one waits for the read at most wait. ok is false when it did
// not come within wait; the read goes on and is kept for the next page.
func (s *boxStatus) read(wait time.Duration) (ready laib.Readiness, services []laib.Service, err error, ok bool) {
	s.mu.Lock()
	if !s.at.IsZero() && time.Since(s.at) < statusFresh {
		defer s.mu.Unlock()
		return s.ready, s.services, nil, true
	}
	done := s.running
	if done == nil {
		done = make(chan struct{})
		s.running = done
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), backendWait)
			defer cancel()
			r, sv, err := s.laib.Status(ctx)
			s.mu.Lock()
			if err == nil {
				s.ready, s.services, s.at = r, sv, time.Now()
			}
			s.err, s.running = err, nil
			s.mu.Unlock()
			close(done)
		}()
	}
	if !s.at.IsZero() && time.Since(s.at) < statusKeep {
		defer s.mu.Unlock()
		return s.ready, s.services, nil, true
	}
	s.mu.Unlock()
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-done:
	case <-t.C:
		return laib.Readiness{}, nil, nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return laib.Readiness{}, nil, s.err, true
	}
	return s.ready, s.services, nil, true
}

// boxRead is laib's status as Start read it.
type boxRead struct {
	ready    laib.Readiness
	services []laib.Service
}

// laibTeil is what Laib adds to Deine Aufgaben; nil is not read (yet).
type laibTeil struct {
	aufgaben *laib.Aufgaben // the person's own Box-Aufgaben (laib#878)
	plugins  []plugin.Stand // the viewer's plugins, their handed-over tasks (homes ADR 0003)
	spaeter  spaeter        // a task just put off, its row folded in place
}

// aufgabenSpaeter is Deine Aufgaben's place on Start. Start never waits for
// Laib: with Laib's list kept (laib.PeekAufgaben, a minute) the line is
// whole; without, it is what Homes knows at once (its own tasks, the
// plugins' as kept) and comes whole from StartBoxPath once Laib has
// answered; that failing leaves the first.
func aufgabenSpaeter(r *http.Request, cfg StartConfig) string {
	user := r.Header.Get("Remote-User")
	l := laibTeil{plugins: cfg.Plugins.Gemerkt(user)}
	if cfg.Laib == nil || user == "" {
		return aufgabenZeile(r, aufgabenListe(r, cfg, l))
	}
	if la, ok := cfg.Laib.PeekAufgaben(user); ok && !isAdmin(r) { // what waits for an admin is not kept: always fetched
		l.aufgaben = &la
		return aufgabenZeile(r, aufgabenListe(r, cfg, l))
	}
	own := aufgabenZeile(r, aufgabenListe(r, cfg, l))
	return nachladen(StartBoxPath, own, own)
}

// aufgabenZeile is Deine Aufgaben as the app's one row (owner 2026-11-27,
// 2026-12-06): the title, the next open task as its line, the number open
// — orange while one is urgent (a decision, a key the box waits for) —
// and a tap to the whole list; "" while none is open.
func aufgabenZeile(r *http.Request, as []aufgabe) string {
	open := offen(as)
	if len(open) == 0 {
		return ""
	}
	sp, dringend := texte.Von(r), false
	for _, a := range open {
		dringend = dringend || a.art <= artSchluessel
	}
	zahl := sp.T(texte.StartAufgabeOffen)
	if len(open) > 1 {
		zahl = fmt.Sprintf(sp.T(texte.StartAufgabenOffen), len(open))
	}
	return aufgabenZeileStyle + `<a class="karte aufgaben-zeile" href=` + aufgabenPath + `><span class=was><b>` + html.EscapeString(sp.T(texte.NavAufgaben)) +
		`</b><span class=naechste>` + html.EscapeString(open[0].titel) + `</span></span><span class=` + map[bool]string{true: `"zahl dringend"`, false: "zahl"}[dringend] + `>` +
		html.EscapeString(zahl) + `</span></a>`
}

const aufgabenZeileStyle = `<style>a.aufgaben-zeile{display:flex;align-items:center;gap:12px;margin:20px 0 0;padding:12px 16px;min-height:56px;border-radius:16px;background:var(--card);color:var(--ink);text-decoration:none}
.aufgaben-zeile .was{flex:1;min-width:0}.aufgaben-zeile b{display:block;font-size:.95rem}.aufgaben-zeile .naechste{display:block;font-size:.82rem;color:var(--muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.aufgaben-zeile .zahl{flex:none;padding:2px 10px;border-radius:999px;background:var(--line);color:var(--muted);font-size:.75rem;font-weight:700}.aufgaben-zeile .zahl.dringend{background:var(--accent-soft);color:var(--accent)}</style>`

// startBox answers StartBoxPath: Deine Aufgaben with Laib's part (the
// person's Box-Aufgaben, an admin's waiting decisions, the plugins') once
// Laib has answered or backendWait has passed, and the claim as Laib says
// it now; "" for the line when nothing is open.
func startBox(w http.ResponseWriter, r *http.Request, cfg StartConfig, box *boxStatus) {
	if !showOnly(w, r, "Die Startseite") {
		return
	}
	if box == nil {
		http.NotFound(w, r)
		return
	}
	var l laibTeil
	var status *boxRead
	var statusErr error
	user := r.Header.Get("Remote-User")
	reads := []func(context.Context){func(context.Context) {
		ready, services, err, ok := box.read(backendWait)
		if !ok {
			err = context.DeadlineExceeded // laib not answering in time
		}
		if statusErr = err; err == nil {
			status = &boxRead{ready, services}
		}
	}}
	if user != "" {
		reads = append(reads, func(ctx context.Context) {
			if la, ok, err := cfg.Laib.KeptAufgaben(ctx, user); ok {
				l.aufgaben = &la
			} else if err != nil {
				logLaibAufgaben(err)
			}
		}, func(ctx context.Context) { l.plugins = cfg.Plugins.Lesen(ctx, user) })
	}
	var befunde laib.Befunde
	var derr error
	var st warten.Stand
	if isAdmin(r) {
		reads = append(reads, func(ctx context.Context) { st = cfg.Wartet.Fuer(ctx, user, true) },
			func(ctx context.Context) { befunde, derr = cfg.Laib.Befunde(ctx) })
	}
	fetch(r, reads...)
	logErrs("start", map[string]error{"laib": statusErr, "befunde": derr})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	out := aufgabenZeile(r, aufgabenListe(r, cfg, l))
	if w := wartetZeile(st); w != "" { // one style for both rows
		out = aufgabenZeileStyle + w + strings.TrimPrefix(out, aufgabenZeileStyle)
	}
	out += `<span hidden data-claim="` + html.EscapeString(claimWort(texte.Von(r), status != nil && laib.Gut(status.ready, status.services))) + `"></span>`
	if isAdmin(r) && status != nil && derr == nil {
		z := boxZeile(status.services, befunde)
		out += `<span hidden data-kachel="/box" data-zeile="` + html.EscapeString(z.says) + `"` + map[bool]string{true: " data-warn"}[z.warn] + `></span>`
	}
	w.Write([]byte(out))
}
