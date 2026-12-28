package pages

import (
	"context"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/drucker"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/texte"
)

// printer is one of the household's printers (internal/drucker) as the
// pages draw it: its row on Geräte, its colours and check on its own page.
type printer struct{ drucker.Drucker }

// findPrinters are the house's printers (drucker.Find).
func findPrinters(states []ha.State, reg ha.Registry) []printer {
	var out []printer
	for _, p := range drucker.Find(states, reg) {
		out = append(out, printer{p})
	}
	return out
}

// thingDetail is a thing page's state in the family's words: a printer's
// in its own (bereit, druckt, angehalten; any of its sensors „schläft“
// while it sleeps), anything else as Räume says it.
func thingDetail(sp texte.Sprache, s ha.State, reg ha.Registry, now time.Time) string {
	if reg.Platforms[s.EntityID] == "ipp" {
		if w := drucker.Words[s.State]; w != "" {
			return w
		}
		if (drucker.Drucker{Status: s}).Schlaeft(now) {
			return sp.T(texte.ZustandSchlaeft)
		}
	}
	return geraetewort.Text(sp, s, reg.TempUnit)
}

// thisPrinter is the IPP printer id is one of the sensors of, as HA's
// states say it now; !ok for anything else, or while HA does not answer.
func thisPrinter(ctx context.Context, cfg StartConfig, id string, reg ha.Registry) (printer, bool) {
	if reg.Platforms[id] != "ipp" {
		return printer{}, false
	}
	ctx, cancel := context.WithTimeout(ctx, backendWait)
	defer cancel()
	states, err := cfg.HA.States(ctx)
	if err != nil {
		return printer{}, false
	}
	p, ok := drucker.Of(states, reg, id)
	return printer{p}, ok
}

// inksLine is all its colours on one line („Farben: Schwarz 12 % · Cyan
// 40 % · …“), "" while HA reaches none of its inks.
func (p printer) inksLine() string {
	var parts []string
	for _, s := range p.Inks {
		if v, ok := drucker.Level(s); ok {
			parts = append(parts, drucker.InkName(s, p.Status)+" "+drucker.Percent(v))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "<p class=k>Farben: " + html.EscapeString(strings.Join(parts, " · ")) + "</p>"
}

// printerPage is what a printer's own page adds under its state: its
// colours, and on its state sensor's page the connection's check.
func printerPage(r *http.Request, cfg StartConfig, id string, reg ha.Registry) string {
	p, ok := thisPrinter(r.Context(), cfg, id, reg)
	if !ok {
		return ""
	}
	if p.Status.EntityID == id {
		return p.inksLine() + printerCheck(r, cfg, id)
	}
	return p.inksLine()
}
