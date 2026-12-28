package pages

import (
	"path/filepath"
	"testing"

	"github.com/mdopp/homes/internal/kontaktantwort"
)

// familieConfig is werIstWerConfig with the phone's corrections.
func familieConfig(t *testing.T) StartConfig {
	t.Helper()
	cfg, _ := werIstWerConfig(t)
	cfg.Familie.Handy = &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	return cfg
}
