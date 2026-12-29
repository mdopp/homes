package main

import (
	"encoding/binary"
	"io"
)

// The touch panel tells where in its own directions; which way they run
// differs between the Kobo Touch's makes, so three taps teach it.
type punkt struct{ X, Y int }

const (
	evKey, evAbs   = 1, 3
	absX, absY     = 0, 1
	absMX, absMY   = 0x35, 0x36
	absDruck       = 24
	btnTouch       = 0x14a
	tasteHome      = 102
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

// lage is how the panel lies: swapped axes, then each maybe from the other end.
type lage struct{ Tausch, SpiegelX, SpiegelY bool }

func (l lage) auf(p punkt) punkt {
	if l.Tausch {
		p.X, p.Y = p.Y, p.X
	}
	if l.SpiegelX {
		p.X = Breite - 1 - p.X
	}
	if l.SpiegelY {
		p.Y = Hoehe - 1 - p.Y
	}
	return p
}

// lernen finds the way the panel lies that brings every tap nearest to the
// dot it was meant for; ok when none is further off than a finger.
func lernen(punkte, getippt []punkt) (best lage, ok bool) {
	weit := 1 << 30
	for i := range 8 {
		l := lage{i&1 != 0, i&2 != 0, i&4 != 0}
		m := 0
		for j, p := range punkte {
			q := l.auf(getippt[j])
			m = max(m, abs(p.X-q.X), abs(p.Y-q.Y))
		}
		if m < weit {
			best, weit = l, m
		}
	}
	return best, weit < 90
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
