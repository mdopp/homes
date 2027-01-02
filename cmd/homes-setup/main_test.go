package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// Beside Homes on a NAS: only with Homes' key, only an admin, and the key may
// come after this program.
func TestBesideHomesOnlyWithItsKey(t *testing.T) {
	dir := t.TempDir()
	h := nebenHomes(dir, t.TempDir())
	frag := func(key, gruppen string) int {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("X-Homes-Schluessel", key)
		r.Header.Set("X-Remote-User-Id", "1")
		r.Header.Set("X-Remote-User-Groups", gruppen)
		r.Header.Set("X-Forwarded-For", "192.168.1.7")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if c := frag("", "system-admin"); c != 403 {
		t.Error("before there is a key:", c)
	}
	os.WriteFile(filepath.Join(dir, "ha-integration.key"), []byte("ein-langer-schluessel-fuer-beide\n"), 0o600)
	if c := frag("falsch", "system-admin"); c != 403 {
		t.Error("a wrong key:", c)
	}
	if c := frag("ein-langer-schluessel-fuer-beide", "system-users"); c != 403 {
		t.Error("no admin:", c)
	}
	if c := frag("ein-langer-schluessel-fuer-beide", "system-users,system-admin"); c != 200 {
		t.Error("an admin:", c)
	}
}
