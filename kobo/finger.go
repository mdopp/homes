package main

import (
	"encoding/binary"
	"io"
	"path/filepath"
	"syscall"
	"time"
)

// punkt is a place on the panel or, turned (aufSchirm), on the picture.
type punkt struct{ X, Y int }

const (
	evKey, evAbs   = 1, 3
	absX, absY     = 0, 1
	absMX, absMY   = 0x35, 0x36
	absDruck       = 24
	btnTouch       = 0x14a
	tasteAn        = 116
	tasteHaus      = 102 // below the screen
	lange          = 600 * time.Millisecond
	ereignisLaenge = 16 // struct input_event on 32 bit
)

type ereignis struct {
	Art, Was uint16
	Wert     int32
}

func lesen(r io.Reader) (ereignis, error) {
	var b [ereignisLaenge]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return ereignis{}, err
	}
	le := binary.LittleEndian
	return ereignis{le.Uint16(b[8:]), le.Uint16(b[10:]), int32(le.Uint32(b[12:]))}, nil
}

// tipper turns events into taps: a tap is said when the finger leaves.
type tipper struct {
	p     punkt
	unten bool
}

func (t *tipper) nimm(e ereignis) (punkt, bool) {
	switch {
	case e.Art == evAbs && (e.Was == absX || e.Was == absMX):
		t.p.X = int(e.Wert)
	case e.Art == evAbs && (e.Was == absY || e.Was == absMY):
		t.p.Y = int(e.Wert)
	case e.Art == evAbs && e.Was == absDruck, e.Art == evKey && e.Was == btnTouch:
		war := t.unten
		t.unten = e.Wert > 0
		return t.p, war && !t.unten
	}
	return punkt{}, false
}

// aufSchirm is where on the picture a touch was: this make's panel reports
// down as X and, from the right, across as Y (Kobo's neonode.c).
func aufSchirm(p punkt) punkt { return punkt{Breite - 1 - p.Y, p.X} }

// horchen passes the finger and the switch on. The panel wakes by being opened.
func horchen(k *kobo) ereignisse {
	tipps, tasten, haus := make(chan punkt, 1), make(chan struct{}, 1), make(chan string, 1)
	namen, _ := filepath.Glob("/dev/input/event*")
	for _, n := range namen {
		fd, err := syscall.Open(n, syscall.O_RDONLY, 0) // read as it blocks: this kernel is of 2010
		if err != nil {
			k.sagt("%s: %v", n, err)
			continue
		}
		go hoeren(leser(fd), tipps, tasten, haus)
	}
	return ereignisse{tipps, tasten, haus}
}

// halter turns the key below the screen into kurz, when it is let go, or lang,
// while it is still held.
type halter struct{ uhr *time.Timer }

func (h *halter) nimm(wert int32, sagen func(string)) {
	switch {
	case wert == 1:
		h.uhr = time.AfterFunc(lange, func() { sagen(tasteLang) })
	case wert == 0 && h.uhr != nil && h.uhr.Stop():
		sagen(tasteKurz)
	}
}

func hoeren(r io.Reader, tipps chan<- punkt, tasten chan<- struct{}, haus chan<- string) {
	var t tipper
	var h halter
	var zuletzt time.Time
	for {
		e, err := lesen(r)
		if err != nil {
			return
		}
		if p, ok := t.nimm(e); ok && time.Since(zuletzt) > 300*time.Millisecond { // a finger that bounced counts once
			zuletzt = time.Now()
			select {
			case tipps <- aufSchirm(p):
			default: // one waits already
			}
		}
		if e.Art == evKey && e.Was == tasteHaus {
			h.nimm(e.Wert, func(wie string) {
				select {
				case haus <- wie:
				default:
				}
			})
		}
		if e.Art == evKey && e.Was == tasteAn && e.Wert == 0 {
			select {
			case tasten <- struct{}{}:
			default:
			}
		}
	}
}

// leser reads a file descriptor without Go's poller in between.
type leser int

func (l leser) Read(p []byte) (int, error) {
	n, err := syscall.Read(int(l), p)
	if n <= 0 && err == nil {
		err = io.EOF
	}
	return max(n, 0), err
}
