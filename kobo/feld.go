package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"
)

// eingabe listens to one input device until halt is closed. It polls, so
// that the device is truly closed again when it is told to stop.
type eingabe struct {
	name   string
	anzahl atomic.Int32
	erste  atomic.Value // the first events, for the report
	fertig chan struct{}
}

func horchen(name string, tipps chan<- punkt, halt <-chan struct{}) (*eingabe, error) {
	e := &eingabe{name: name, fertig: make(chan struct{})}
	e.erste.Store("")
	fd, err := syscall.Open(name, syscall.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return e, err
	}
	go func() {
		defer close(e.fertig)
		defer syscall.Close(fd)
		var t tipper
		for {
			select {
			case <-halt:
				return
			default:
			}
			m, err := lesen(leser(fd))
			if err != nil {
				time.Sleep(15 * time.Millisecond)
				continue
			}
			if n := e.anzahl.Add(1); n <= 24 {
				e.erste.Store(fmt.Sprintf("%s %d/%d=%d", e.erste.Load(), m.Art, m.Was, m.Wert))
			}
			if p, ok := t.nimm(m); ok {
				select {
				case tipps <- p:
				default:
				}
			}
		}
	}()
	return e, nil
}

// alle listens to every input device; the returned function stops, waits
// until they are closed and writes down what came.
func alle(tipps chan<- punkt, b *bericht) func() {
	halt := make(chan struct{})
	var offen []*eingabe
	namen, _ := filepath.Glob("/dev/input/event*")
	for _, n := range namen {
		e, err := horchen(n, tipps, halt)
		if err != nil {
			b.sagt("Eingabe %s: %v", n, err)
			continue
		}
		offen = append(offen, e)
	}
	return func() {
		close(halt)
		for _, e := range offen {
			<-e.fertig
			b.sagt("%s: %d Meldungen %s", e.name, e.anzahl.Load(), e.erste.Load())
		}
	}
}

// finger asks for three taps and learns from them; it does not wait for
// ever. The panel wakes when it is opened (the kernel's neonode.c); a word to
// it before that can leave it silent, so waking it by hand comes second, and
// opening it anew third.
func finger(s *schirm, b *bericht) bool {
	b.sagt("%s", geraete())
	tipps := make(chan punkt, 8)
	var roh []punkt
	for _, wie := range []string{"geöffnet", "geweckt", "neu geöffnet"} {
		b.sagt("Fingerfeld %s: %s", wie, stoerung())
		zu := alle(tipps, b)
		if wie == "geweckt" {
			time.Sleep(time.Second)
			b.sagt("wecken: %s", wecken())
		}
		for len(roh) < len(ziele) {
			p, ok := warten(tipps, 40*time.Second)
			if !ok {
				break
			}
			b.sagt("Tipp %d: %d/%d", len(roh), p.X, p.Y)
			if roh = append(roh, p); len(roh) < len(ziele) {
				s.zeigen(bild(fmt.Sprintf("punkt%d", len(roh))), ganz)
			}
		}
		zu()
		b.sagt("danach: %s", stoerung())
		if len(roh) == len(ziele) {
			l, ok := lernen(ziele, roh)
			b.sagt("Lage: %+v %v", l, ok)
			return ok
		}
	}
	return false
}

// warten is the next tap; a finger that bounced counts once.
func warten(tipps <-chan punkt, lang time.Duration) (punkt, bool) {
	select {
	case p := <-tipps:
		time.Sleep(700 * time.Millisecond)
		for len(tipps) > 0 {
			<-tipps
		}
		return p, true
	case <-time.After(lang):
		return punkt{}, false
	}
}

// wecken says to the infrared panel what its driver says when it is opened:
// active, resolution, touches please.
func wecken() string {
	for _, p := range []string{"/sys/devices/virtual/input/input1/neocmd", "/sys/devices/platform/imx-i2c.1/i2c-1/1-0050/neocmd"} {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		for _, w := range []string{"a", "s", "r"} {
			if err := os.WriteFile(p, []byte(w), 0); err != nil {
				return err.Error()
			}
			time.Sleep(300 * time.Millisecond)
		}
		return "ja"
	}
	return "nein"
}
