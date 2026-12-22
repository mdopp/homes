package samba

import (
	"os"
	"path/filepath"
	"testing"
)

// Who is gone, and who is an admin, as file-share's lists say; without them,
// with an empty one, or for a name they cannot hold, nobody is gone.
func TestMitglieder(t *testing.T) {
	d := &Dir{Path: t.TempDir()}
	schreib := func(file, text string) {
		if err := os.WriteFile(filepath.Join(d.Path, file), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	unbekannt := func(when string, d *Dir) {
		if _, ok := d.Admins(); ok || d.Fort("ben") {
			t.Errorf("%s: Homes claims to know", when)
		}
	}
	unbekannt("no file-share", nil)
	unbekannt("no lists", d)
	schreib("members", "")
	schreib("admins", "")
	unbekannt("empty lists", d)
	schreib("members", "anna\ncarola\n")
	schreib("admins", "anna\n")
	if a, ok := d.Admins(); !ok || len(a) != 1 || a[0] != "anna" {
		t.Errorf("admins %v %v", a, ok)
	}
	for login, want := range map[string]bool{"anna": false, "Carola": false, "ben": true, "anna@example.org": false} {
		if d.Fort(login) != want {
			t.Errorf("%s gone: %v", login, !want)
		}
	}
}
