package haapp

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
)

// Who is who outlives a start; the link itself is nowhere in the file, and a
// file that cannot be read lets nobody in.
func TestThePersonsAreKeptAndAFileUnreadableLetsNobodyIn(t *testing.T) {
	dir := t.TempDir()
	s := MenschenIn(dir)
	token, err := s.Neu("  Mia  M. ", Kind, []string{"Bad"})
	if err != nil || s.Setzen("", "ben", "Ben", Familie, []string{"Bad"}) != nil {
		t.Fatal(err)
	}
	s = MenschenIn(dir)
	m, err := s.Zum(token)
	if err != nil || m.Name != "Mia M." || m.Art != Kind {
		t.Fatal(m, err)
	}
	if w, err := s.Wer(m.Login()); err != nil || w.ID != m.ID {
		t.Error(w, err)
	}
	if b, _ := os.ReadFile(dir + "/ha-menschen.json"); strings.Contains(string(b), token) {
		t.Error("the link is in the file")
	}
	if w, err := s.Wer("neu"); err != nil || w.Art != Familie {
		t.Error("an account nobody said anything about", w, err)
	}
	if w, _ := s.Wer("ben"); w.Raeume != nil {
		t.Error("the family is held to rooms", w)
	}
	if _, err := s.Wer(linkLogin + "fort"); !errors.Is(err, ErrMensch) {
		t.Error("a removed person is the family's", err)
	}
	if _, err := s.Zum(""); !errors.Is(err, ErrMensch) {
		t.Error("no token, and somebody", err)
	}
	os.WriteFile(dir+"/ha-menschen.json", []byte("{"), 0o600)
	s = MenschenIn(dir)
	if _, err := s.Wer("ben"); err == nil {
		t.Error("the limits are unknown, and ben is in")
	}
	if s.Setzen("", "ben", "Ben", Familie, nil) == nil {
		t.Error("written over what could not be read")
	}
}

// Home Assistant's account cannot take the name of somebody with a link.
func TestNoAccountPassesForSomebodyWithALink(t *testing.T) {
	var r *http.Request
	c, _ := frage(Tuer("g", http.HandlerFunc(func(_ http.ResponseWriter, q *http.Request) { r = q })), supervisor, "/", map[string]string{"X-Remote-User-Name": linkLogin + "x"})
	if r == nil || r.Header.Get("Remote-User") != "" || r.Header.Get("X-Homes-Proxy") != "" {
		t.Error(c, r)
	}
}
