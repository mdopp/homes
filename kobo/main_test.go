package main

import (
	"bytes"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"unsafe"
)

func TestTheKernelsStructsHaveTheirSizes(t *testing.T) {
	if n := unsafe.Sizeof(mxcUpdate{}); n != 68 {
		t.Fatalf("update %d", n)
	}
	if n := uintptr(mxcSend) >> 16 & 0x3fff; n != 68 {
		t.Fatalf("update %d", n)
	}
	if n := unsafe.Sizeof(fbVar{}); n != 160 {
		t.Fatalf("var %d", n)
	}
	if n := unsafe.Sizeof(fbFix{}); n != 68 {
		t.Fatalf("fix %d", n)
	}
}

func TestThreeTapsTeachHowThePanelLies(t *testing.T) {
	for i := range 8 {
		l := lage{i&1 != 0, i&2 != 0, i&4 != 0}
		var roh []punkt
		for k, p := range ziele { // the way back, a finger's width off
			p.X, p.Y = p.X+9*k-9, p.Y+14-7*k
			if l.SpiegelX {
				p.X = Breite - 1 - p.X
			}
			if l.SpiegelY {
				p.Y = Hoehe - 1 - p.Y
			}
			if l.Tausch {
				p.X, p.Y = p.Y, p.X
			}
			roh = append(roh, p)
		}
		if got, ok := lernen(ziele, roh); !ok || got != l {
			t.Errorf("%+v read as %+v %v", l, got, ok)
		}
	}
	if _, ok := lernen(ziele, []punkt{{1, 1}, {1, 1}, {1, 1}}); ok {
		t.Error("three taps on one spot teach nothing")
	}
}

func TestATapIsSaidWhenTheFingerLeaves(t *testing.T) {
	var b bytes.Buffer
	for _, e := range []ereignis{{evAbs, absX, 40}, {evAbs, absY, 70}, {evAbs, absDruck, 100}, {}, {evAbs, absX, 44}, {evAbs, absDruck, 0}, {}} {
		binary.Write(&b, binary.LittleEndian, [2]uint32{})
		binary.Write(&b, binary.LittleEndian, e)
	}
	var tp tipper
	var got []punkt
	for {
		e, err := lesen(&b)
		if err != nil {
			break
		}
		if p, ok := tp.nimm(e); ok {
			got = append(got, p)
		}
	}
	if len(got) != 1 || got[0] != (punkt{44, 70}) {
		t.Fatal(got)
	}
}

func TestAPixelLandsUprightAndOnTheSide(t *testing.T) {
	mem := make([]byte, 608*2*800)
	setzen(mem, fbVar{Xres: 600, Yres: 800, Bits: 16}, 1216, 599, 799, 255)
	if mem[799*1216+599*2] != 0xff {
		t.Error("upright")
	}
	mem = make([]byte, 800*600)
	setzen(mem, fbVar{Xres: 800, Yres: 600, Bits: 8}, 800, 0, 0, 7)
	if mem[599*800] != 7 {
		t.Error("on its side")
	}
	setzen(mem, fbVar{Xres: 600, Yres: 800, Bits: 32}, 2400, 599, 799, 1) // too small: no crash
}

func TestAClockOf1970IsNotBelieved(t *testing.T) {
	if zeit(time.Unix(0, 0)).Year() != 2026 || zeit(time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)).Year() != 2030 {
		t.Error(zeit(time.Unix(0, 0)))
	}
}

func TestHomesIsThereWhenItRefuses(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) }))
	defer s.Close()
	if c, err := antwortet(klient(), s.URL); c != 401 || err != nil {
		t.Fatal(c, err)
	}
}

func TestEveryPictureIsThereAndFits(t *testing.T) {
	for _, n := range []string{"punkt0", "punkt1", "punkt2", "wlan", "fertig"} {
		if b := bild(n); b.Bounds().Dx() != Breite || b.Bounds().Dy() != Hoehe {
			t.Errorf("%s %v", n, b.Bounds())
		}
	}
	for _, z := range zeilen {
		for _, a := range []string{"ja", "nein"} {
			if b := bild(z + "-" + a); b.Bounds().Dx() != Breite {
				t.Errorf("%s %v", z, b.Bounds())
			}
		}
	}
}

// The panel as its driver reports it (neonode.c): across, down, pressure,
// then the button; one touch is one tap, and three teach how it lies.
func TestTheTouchOfTheMakeOf2011(t *testing.T) {
	var ti tipper
	var roh []punkt
	for _, z := range ziele {
		for _, druck := range []int32{101, 0} {
			for _, e := range []ereignis{{evAbs, absY, int32(Breite - z.X)}, {evAbs, absX, int32(z.Y)}, {evAbs, absDruck, druck}, {evKey, btnTouch, min(druck, 1)}} {
				if p, ok := ti.nimm(e); ok {
					roh = append(roh, p)
				}
			}
		}
	}
	if len(roh) != len(ziele) {
		t.Fatalf("%d taps: %v", len(roh), roh)
	}
	l, ok := lernen(ziele, roh)
	if !ok || !l.Tausch {
		t.Fatalf("%+v %v", l, ok)
	}
	for i, p := range roh {
		if q := l.auf(p); abs(q.X-ziele[i].X) > 2 || abs(q.Y-ziele[i].Y) > 2 {
			t.Errorf("%v is %v", ziele[i], q)
		}
	}
}
