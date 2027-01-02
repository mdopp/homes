package haapp

import (
	"errors"
	"testing"
	"time"
)

func TestAPersonSaysOnceWhoTheyAre(t *testing.T) {
	dir := t.TempDir()
	v, err := VerbundenIn(dir)
	if err != nil {
		t.Fatal(err)
	}
	jetzt := time.Now()
	v.jetzt = func() time.Time { return jetzt }
	c := v.Code("id-a", "Anna in HA")
	if c != v.Code("id-a", "Anna in HA") || c == v.Code("id-b", "Ben") {
		t.Error("one code for one user")
	}
	if n, err := v.Zeig(c); n != "Anna in HA" || err != nil || v.Login("id-a") != "" {
		t.Error("before the yes:", n, err)
	}
	if err := v.Ja(c, ""); !errors.Is(err, ErrCode) {
		t.Error("nobody said yes:", err)
	}
	if err := v.Ja(c, "anna"); err != nil {
		t.Fatal(err)
	}
	if err := v.Ja(c, "ben"); !errors.Is(err, ErrCode) || v.Login("id-a") != "anna" {
		t.Error("a code twice:", err)
	}
	alt := v.Code("id-c", "Cleo")
	jetzt = jetzt.Add(codeGilt)
	if _, err := v.Zeig(alt); !errors.Is(err, ErrCode) || !errors.Is(v.Ja(alt, "cleo"), ErrCode) {
		t.Error("too late:", err)
	}
	if v, err = VerbundenIn(dir); err != nil || v.Login("id-a") != "anna" || !v.Hat("anna") || v.Hat("ben") {
		t.Error("after a restart:", err)
	}
	if err := v.Weg("anna"); err != nil || v.Login("id-a") != "" || v.Hat("anna") {
		t.Error("ended:", err)
	}
}
