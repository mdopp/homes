package napi

import (
	"net/http"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/texte"
)

// GrundDraussen is the reason the app knows a refused switch by.
const GrundDraussen = "draussen"

// draussen is the answer to a request from outside. Once something under it
// wanted to act on the house and was refused (package daheim), the answer is
// the one sentence, whatever the route makes of the refusal: 409, not the
// 403 an app takes for „wirklich öffnen?“, with the words under each name
// the routes use, and Homes' page where it goes with a second factor.
type draussen struct {
	http.ResponseWriter
	r                    *http.Request
	begonnen, abgewiesen bool
}

// Unwrap lets the stream flush through (http.ResponseController).
func (d *draussen) Unwrap() http.ResponseWriter { return d.ResponseWriter }

func (d *draussen) WriteHeader(code int) {
	if d.begonnen {
		return
	}
	d.begonnen = true
	if d.abgewiesen = daheim.Abgewiesen(d.r.Context()); !d.abgewiesen {
		d.ResponseWriter.WriteHeader(code)
		return
	}
	d.Header().Set("Cache-Control", "no-store")
	satz := texte.Von(d.r).T("draussen")
	answer(d.ResponseWriter, http.StatusConflict, map[string]any{"ok": false, "grund": GrundDraussen, "error": satz, "fehler": satz, "seite": "/raeume"})
}

// Flush is the event stream's; it says so itself (http.Flusher).
func (d *draussen) Flush() {
	if !d.abgewiesen {
		http.NewResponseController(d.ResponseWriter).Flush()
	}
}

func (d *draussen) Write(b []byte) (int, error) {
	d.WriteHeader(http.StatusOK)
	if d.abgewiesen {
		return len(b), nil
	}
	return d.ResponseWriter.Write(b)
}

// schluss answers a route that was refused and said nothing.
func (d *draussen) schluss() {
	if !d.begonnen && daheim.Abgewiesen(d.r.Context()) {
		d.WriteHeader(http.StatusConflict)
	}
}
