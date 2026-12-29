package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// A newer program comes over the air (owner 2026-12-30: „kann das nicht als
// over the air update in die software selbst?“). Homes names its own with every
// picture, so nothing extra is asked; it is fetched once, when nobody touches
// the display, and must have the sum Homes named. The old one stays beside it
// until the new one has shown a picture: without that the start script (lauf)
// puts it back, and that new one is not tried again.
const (
	programmKopf = "X-Homes-Programm" // asked with one's own sum, answered with Homes'
	programmMax  = 64 << 20
	akkuGenug    = 20 // percent

	ausgangNeu = 7 // what lauf reads: start again, it is another program now
)

// programm is where this one lies, and what is known of others.
type programm struct {
	pfad, eigen string // eigen: /etc/homes
	summe       string // of the one that runs; "": not known, nothing is fetched
}

func programmHier(pfad, eigen string) programm {
	b, err := os.ReadFile(pfad)
	if err != nil {
		return programm{}
	}
	return programm{pfad, eigen, summe(b)}
}

func summe(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// fassung is the sum as a person reads it, as Homes writes it in the menu.
func (p programm) fassung() string {
	if p.summe == "" {
		return ""
	}
	vom := ""
	if t, err := time.Parse(time.DateOnly, gebaut); err == nil {
		vom = " vom " + t.Format("02.01.2006")
	}
	return "Software " + p.summe[:6] + vom
}

// will says whether the one Homes has is to be fetched.
func (p programm) will(s string) bool {
	if p.summe == "" || len(s) != 2*sha256.Size || s == p.summe {
		return false
	}
	schlecht, _ := os.ReadFile(filepath.Join(p.eigen, "schlecht"))
	return strings.TrimSpace(string(schlecht)) != s
}

// legen puts the program gz unpacks to in the place of this one.
func (p programm) legen(gz []byte, soll string) error {
	z, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return err
	}
	b, err := io.ReadAll(io.LimitReader(z, programmMax))
	if err != nil {
		return err
	}
	if summe(b) != soll {
		return fmt.Errorf("the new program is not the one Homes named")
	}
	f, err := os.OpenFile(p.pfad+".neu", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if e := f.Sync(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(p.pfad + ".neu")
		return err
	}
	if err := os.WriteFile(filepath.Join(p.eigen, "neu"), []byte(soll), 0o600); err != nil {
		return err
	}
	os.Remove(p.pfad + ".alt")
	if err := os.Link(p.pfad, p.pfad+".alt"); err != nil { // at no moment there is none
		return err
	}
	defer syscall.Sync()
	return os.Rename(p.pfad+".neu", p.pfad)
}

// gut: this one shows a picture, the one before is not needed any more.
func (p programm) gut() {
	if p.summe != "" {
		os.Remove(p.pfad + ".alt")
		os.Remove(filepath.Join(p.eigen, "neu"))
	}
}

// programm is Homes' own program for this Kobo, packed.
func (h *homes) programmHolen() ([]byte, error) {
	code, _, raw, err := h.fragen(http.MethodGet, "/napi/anzeige/programm", nil, "")
	if err != nil {
		return nil, err
	}
	if code != http.StatusOK {
		return nil, fmt.Errorf("Homes answers %d", code)
	}
	return raw, nil
}

// erneuern fetches Homes' program if it is another one: true when it lies there.
func (s *spieler) erneuern() bool {
	soll := s.h.programm
	if !s.an || !s.p.will(soll) || soll == s.versucht {
		return false
	}
	if n, ok := s.g.akku(); ok && n < akkuGenug {
		return false
	}
	s.versucht = soll // once; the next start tries again
	gz, err := s.h.programmHolen()
	if err == nil {
		err = s.p.legen(gz, soll)
	}
	if err != nil {
		s.g.sagt("new program: %v", err)
		return false
	}
	s.g.sagt("new program: %s", soll[:6])
	return true
}
