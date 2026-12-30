// Command kobo makes an old Kobo Touch (N905, the first make of 2011) one of
// Homes' displays: a room's page or a child's player (homes#647). It shows the picture Homes draws and
// says where it was touched. It starts with the Kobo instead of the Kobo's own
// program; the switch at the top leads back to that one.
package main

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	laufwerk = "/mnt/onboard"
	eigenes  = "/etc/homes" // on the Kobo's own part, which no computer sees
)

type kobo struct {
	s      *schirm
	netze  []netz
	log    *os.File
	server string
	leihe  leihe // the address it was lent last

	ohneFunk bool // the radio's driver is out, for a sleep
}

func (k *kobo) sagt(f string, a ...any) {
	fmt.Fprintf(k.log, time.Now().Format("15:04:05 ")+f+"\n", a...)
}

func (k *kobo) zeigen(b *image.Gray, wo []image.Rectangle, alles bool) {
	art := uint32(teilweis)
	if alles {
		art = ganz
	}
	if err := k.s.zeigen(b, wo, art); err != nil {
		k.sagt("screen: %v", err)
	}
}

func (k *kobo) akku() (int, bool) {
	ps, _ := filepath.Glob("/sys/class/power_supply/*/capacity")
	for _, p := range ps {
		raw, _ := os.ReadFile(p)
		if n, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil {
			return n, true
		}
	}
	return 0, false
}

func (k *kobo) laedt() bool {
	ps, _ := filepath.Glob("/sys/class/power_supply/*/status")
	for _, p := range ps {
		raw, _ := os.ReadFile(p)
		if s := strings.TrimSpace(string(raw)); s == "Charging" || s == "Full" {
			return true
		}
	}
	return false
}

func (k *kobo) merken(schluessel string) {
	if err := ablegen("schluessel", schluessel); err != nil {
		k.sagt("the key is not kept: %v", err)
	}
}

func ablegen(name, was string) error {
	p := filepath.Join(eigenes, name)
	if err := os.WriteFile(p+".neu", []byte(was), 0o600); err != nil {
		return err
	}
	defer syscall.Sync()
	return os.Rename(p+".neu", p)
}

func main() {
	os.MkdirAll(eigenes, 0o700)
	k := &kobo{log: os.Stderr}
	if f, err := os.Create(laufwerk + "/homes-log.txt"); err == nil {
		k.log = f
	}
	var err error
	if k.s, err = schirmAuf(); err != nil {
		k.sagt("screen: %v", err)
		os.Exit(1)
	}
	k.netze = netzeHolen(k)
	key, _ := os.ReadFile(eigenes + "/schluessel")
	server, _ := os.ReadFile("/usr/local/homes/server.txt")
	k.server = strings.TrimSpace(string(server))
	p := programmHier("/usr/local/homes/kobo", eigenes)
	s := &spieler{g: k, p: p, h: &homes{c: klient(), server: k.server, schluesel: string(key), ich: p.summe}, e: horchen(k)}
	switch s.laufen() {
	case normal:
		ablegen("einmal-normal", "")
	case erneuert:
		os.Exit(ausgangNeu)
	}
	// the script starts the Kobo anew
}
