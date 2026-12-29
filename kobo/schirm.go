package main

import (
	"errors"
	"image"
	"os"
	"syscall"
	"unsafe"
)

// The e-ink screen: the kernel's framebuffer, and one ioctl that tells the
// panel to show what was written (i.MX50, the Kobo Touch's kernel 2.6.35).
const (
	fbioVar  = 0x4600
	fbioFix  = 0x4602
	mxcSend  = 0x4044462e // MXCFB_SEND_UPDATE with the 68 bytes below
	mxcAuto  = 257
	ambient  = 0x1000
	Breite   = 600
	Hoehe    = 800
	ganz     = 1
	teilweis = 0
)

type fbVar struct {
	Xres, Yres, XresV, YresV, Xoff, Yoff, Bits, Grau uint32
	Rest                                             [32]uint32
}

type fbFix struct {
	ID                   [16]byte
	Start                uint32
	Laenge               uint32
	Typ, TypAux, Visual  uint32
	Xpan, Ypan, Ywrap, _ uint16
	Zeile                uint32
	MMIO, MMIOLen, Accel uint32
	_                    [3]uint16
}

type mxcUpdate struct {
	Oben, Links, Breite, Hoehe uint32
	Welle, Art, Marke          uint32
	Waerme                     int32
	Flags                      uint32
	Alt                        [8]uint32
}

type schirm struct {
	f     *os.File
	mem   []byte
	v     fbVar
	zeile int
	marke uint32
}

func ioctl(f *os.File, req uintptr, p unsafe.Pointer) error {
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), req, uintptr(p)); e != 0 {
		return e
	}
	return nil
}

func schirmAuf() (*schirm, error) {
	f, err := os.OpenFile("/dev/fb0", os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	s := &schirm{f: f}
	var fix fbFix
	if err := errors.Join(ioctl(f, fbioVar, unsafe.Pointer(&s.v)), ioctl(f, fbioFix, unsafe.Pointer(&fix))); err != nil {
		return nil, err
	}
	s.zeile = int(fix.Zeile)
	s.mem, err = syscall.Mmap(int(f.Fd()), 0, int(fix.Laenge), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	return s, err
}

// setzen writes grey g at x, y of a buffer that is w wide and lies upright,
// or on its side when the kernel says so.
func setzen(mem []byte, v fbVar, zeile, x, y int, g byte) {
	if v.Xres > v.Yres { // on its side: a quarter turn
		x, y = y, int(v.Yres)-1-x
	}
	x, y = x+int(v.Xoff), y+int(v.Yoff)
	if x < 0 || y < 0 {
		return
	}
	i := y*zeile + x*int(v.Bits)/8
	if i+int(v.Bits)/8 > len(mem) {
		return
	}
	switch v.Bits {
	case 8:
		mem[i] = g
	case 16: // RGB565
		p := uint16(g>>3)<<11 | uint16(g>>2)<<5 | uint16(g>>3)
		mem[i], mem[i+1] = byte(p), byte(p>>8)
	case 32:
		mem[i], mem[i+1], mem[i+2], mem[i+3] = g, g, g, 255
	}
}

// zeigen puts the picture on the panel; art ganz flashes and leaves no ghosts.
func (s *schirm) zeigen(b *image.Gray, art uint32) error {
	for y := range Hoehe {
		for x := range Breite {
			setzen(s.mem, s.v, s.zeile, x, y, b.GrayAt(x, y).Y)
		}
	}
	s.marke++
	u := mxcUpdate{Breite: s.v.Xres, Hoehe: s.v.Yres, Welle: mxcAuto, Art: art, Marke: s.marke, Waerme: ambient}
	return ioctl(s.f, mxcSend, unsafe.Pointer(&u))
}
