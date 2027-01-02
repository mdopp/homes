package haapp

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAPersonSaysOnceWhoTheyAre(t *testing.T) {
	dir := t.TempDir()
	v, err := VerbundenIn(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	jetzt := time.Now()
	v.jetzt = func() time.Time { return jetzt }
	c := v.Code("id-a", "Anna in HA")
	if c != v.Code("id-a", "Anna in HA") || c == v.Code("id-b", "Ben") {
		t.Error("one code for one user")
	}
	if n, err := v.Zeig(c); n != "Anna in HA" || err != nil || v.Login("id-a", "") != "" {
		t.Error("before the yes:", n, err)
	}
	if err := v.Ja(c, ""); !errors.Is(err, ErrCode) {
		t.Error("nobody said yes:", err)
	}
	if err := v.Ja(c, "anna"); err != nil {
		t.Fatal(err)
	}
	if err := v.Ja(c, "ben"); !errors.Is(err, ErrCode) || v.Login("id-a", "") != "anna" {
		t.Error("a code twice:", err)
	}
	alt := v.Code("id-c", "Cleo")
	jetzt = jetzt.Add(codeGilt)
	if _, err := v.Zeig(alt); !errors.Is(err, ErrCode) || !errors.Is(v.Ja(alt, "cleo"), ErrCode) {
		t.Error("too late:", err)
	}
	if v, err = VerbundenIn(dir, ""); err != nil || v.Login("id-a", "") != "anna" || !v.Hat("anna") || v.Hat("ben") {
		t.Error("after a restart:", err)
	}
	if err := v.Weg("anna"); err != nil || v.Login("id-a", "") != "" || v.Hat("anna") {
		t.Error("ended:", err)
	}
}

// The household's own sign-in knows who a number is: nobody confirms anything.
func TestTheSignInSaysWhoSomebodyIs(t *testing.T) {
	dir := t.TempDir()
	liste := filepath.Join(dir, "kennungen.json")
	v, err := VerbundenIn(dir, liste)
	if err != nil {
		t.Fatal(err)
	}
	if l := v.Login("id-a", "nr-1"); l != "" {
		t.Error("no list yet:", l)
	}
	schreib := func(s string) {
		if err := os.WriteFile(liste, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	schreib(`{"nr-1":"anna","nr-2":"ben","":"cleo"}`)
	if v.Login("id-a", "nr-1") != "anna" || v.Login("id-b", "nr-2") != "ben" || !v.Hat("anna") {
		t.Error("the list is there and nobody is known")
	}
	if v.Login("id-c", "") != "" || v.Login("id-c", "nr-3") != "" || v.Login("nr-1", "") != "" {
		t.Error("known without a number of their own")
	}
	// who ends it stays away, also after a restart, until they say yes themselves
	if err := v.Weg("anna"); err != nil || v.Login("id-a", "nr-1") != "" || v.Hat("anna") || v.Login("id-b", "nr-2") != "ben" {
		t.Error("ended:", err)
	}
	if v, err = VerbundenIn(dir, liste); err != nil || v.Login("id-a", "nr-1") != "" || v.Login(getrennt+"anna", "") != "" {
		t.Error("back after a restart:", err)
	}
	if err := v.Ja(v.Code("id-a", "Anna"), "anna"); err != nil || v.Login("id-a", "nr-1") != "anna" {
		t.Error("the yes:", err)
	}
	schreib(`kaputt`)
	if v.Login("id-b", "nr-2") != "" || v.Login("id-a", "nr-1") != "anna" {
		t.Error("an unreadable list")
	}
}
