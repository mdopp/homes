package pages

import (
	"testing"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
	"github.com/mdopp/homes/internal/warten"
)

// fuerDichCfg is a box with Laib's tasks of three kinds, one failed card,
// the network drive's password open for anna, and a clock to turn.
func fuerDichCfg(t *testing.T) (StartConfig, *laibfake.Laib, *brettfake.Brett, *time.Time) {
	t.Helper()
	lf := laibfake.New()
	lf.Offen = []map[string]any{}
	lf.Aufgaben([]map[string]any{{"id": 1, "titel": "Zweite Festplatte einbauen", "fuer": "admins"}, {"id": 5, "titel": "Für alle", "fuer": "alle"},
		{"id": 6, "titel": "Annas Signal", "fuer": "person:anna"}, {"id": 7, "titel": "Bens Lautsprecher", "fuer": "person:ben"}}, nil)
	lsrv := lf.Server()
	t.Cleanup(lsrv.Close)
	bf := brettfake.New()
	bf.Leeren()
	bsrv := bf.Server()
	t.Cleanup(bsrv.Close)
	now := time.Now()
	_, cfg := netzlaufwerk(t, true) // anna has no password yet
	cfg.Laib = &laib.Client{URL: lsrv.URL, Token: "t"}
	cfg.Wartet = &warten.Quellen{Laib: cfg.Laib, Brett: &brett.Client{URL: bsrv.URL, Key: brettfake.Key}, LaibURL: "https://laib.box.test", HomesURL: "https://www.box.test"}
	cfg.Weg, cfg.Loc, cfg.Now = warten.OpenWeg(t.TempDir()), time.UTC, func() time.Time { return now }
	return cfg, lf, bf, &now
}
