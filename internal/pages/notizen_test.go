package pages

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/notes"
)

// a notes folder as the share has it: notes at the top and in a folder,
// Syncthing's hidden versions, a file next to the folder
func shelf(t *testing.T) (string, *notes.Dir) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "notes")
	files := map[string]string{
		"einkaufsliste.md":         "# Einkaufsliste\n\nMilch\nBrot\n\nKäse <b>fett</b>\n<script>alert(1)</script>\n",
		"packliste.md":             "# Packliste\n\nZahnbürste\n",
		"rezepte/apfelkuchen.md":   "# Apfelkuchen\n\nÄpfel schälen, dann backen.\n",
		".stversions/geheim.md":    "# Geheim\n\nApfel und Passwort\n",
		"WLAN für Gäste.md":        "# WLAN für Gäste\n\nNetz: Gast\n",
		"schraeg.md":               "# <i>Schräger Titel</i>\n\nText\n",
		"steuer.md":                "# Steuer\n\na\x1bb\x00c\x07\tdef\n",
		"../draussen.md":           "# Draußen\n\nApfel von draußen\n",
		"rezepte/.versteckt.md":    "# Versteckt\n\nApfel\n",
		"rezepte/zwiebelkuchen.md": "Zwiebeln, kein Titel, kein Apfel.\n",
	}
	age := time.Hour
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		age += time.Hour
		at := time.Now().Add(-age)
		if name == "einkaufsliste.md" {
			at = time.Now().Add(-time.Minute) // the newest
		}
		os.Chtimes(p, at, at)
	}
	d, err := notes.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return dir, d
}
