// Command kobo is the test of an old Kobo Touch as a display for Homes
// (homes#647): can it draw, does it know where the finger is, does it reach
// Homes. It runs once, writes what it saw to homes-test.txt on the drive the
// computer sees, and starts the Kobo anew, as it was.
package main

import (
	"embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

//go:embed bilder/*.png
var bilder embed.FS

var (
	ziele  = []punkt{{90, 110}, {510, 110}, {90, 690}}
	zeilen = []string{"schirm", "finger", "wlan", "homes"}
)

const ordner = "/mnt/onboard/.adds/homes"

func bild(name string) *image.Gray {
	f, err := bilder.Open("bilder/" + name + ".png")
	if err != nil {
		return image.NewGray(image.Rect(0, 0, 1, 1))
	}
	defer f.Close()
	m, err := png.Decode(f)
	if err != nil {
		return image.NewGray(image.Rect(0, 0, 1, 1))
	}
	g := image.NewGray(m.Bounds())
	draw.Draw(g, g.Bounds(), m, m.Bounds().Min, draw.Src)
	return g
}

type bericht struct{ b strings.Builder }

func (b *bericht) sagt(f string, a ...any) {
	fmt.Fprintf(&b.b, f+"\n", a...)
	os.WriteFile("/mnt/onboard/homes-test.txt", []byte(b.b.String()), 0o644)
}

func main() {
	b := &bericht{}
	kern, _ := os.ReadFile("/proc/version")
	b.sagt("Test vom %s\n%.60s", time.Now().Format(time.DateTime), kern)
	geht := map[string]bool{}
	s, err := schirmAuf()
	if err != nil {
		b.sagt("Bildschirm: %v", err)
		return
	}
	b.sagt("Bildschirm: %dx%d, %d Bit, Zeile %d, Versatz %d/%d", s.v.Xres, s.v.Yres, s.v.Bits, s.zeile, s.v.Xoff, s.v.Yoff)
	err = s.zeigen(bild("punkt0"), ganz)
	geht["schirm"] = err == nil
	b.sagt("Zeigen: %v", err)
	geht["finger"] = finger(s, b)
	s.zeigen(bild("wlan"), ganz)
	geht["wlan"] = wlan(b)
	if geht["wlan"] {
		server, _ := os.ReadFile(ordner + "/server.txt")
		for range 3 {
			code, err := antwortet(klient(), strings.TrimSpace(string(server)))
			b.sagt("Homes: %d %v", code, err)
			if geht["homes"] = code == 401; geht["homes"] {
				break
			}
			time.Sleep(5 * time.Second)
		}
	}
	m := bild("fertig")
	for i, z := range zeilen {
		w := map[bool]string{true: "-ja", false: "-nein"}[geht[z]]
		b.sagt("%s%s", z, w)
		draw.Draw(m, image.Rect(0, 210+i*90, Breite, 300+i*90), bild(z+w), image.Point{}, draw.Src)
	}
	s.zeigen(m, ganz)
	time.Sleep(40 * time.Second)
}

// finger asks for three taps and learns from them; it does not wait for ever.
func finger(s *schirm, b *bericht) bool {
	tipps := make(chan punkt, 8)
	b.sagt("Fingerfeld geweckt: %s", wecken())
	namen, _ := filepath.Glob("/dev/input/event*")
	anzahl, arten := make([]atomic.Int32, len(namen)), make([]atomic.Value, len(namen))
	for i, n := range namen {
		arten[i].Store("")
		fd, err := syscall.Open(n, syscall.O_RDONLY, 0) // read as it blocks: this kernel is of 2010
		if err != nil {
			b.sagt("Eingabe %s: %v", n, err)
			continue
		}
		go func() {
			var t tipper
			for {
				e, err := lesen(leser(fd))
				if err != nil {
					return
				}
				if n := anzahl[i].Add(1); n <= 24 {
					arten[i].Store(fmt.Sprintf("%s %d/%d=%d", arten[i].Load(), e.Art, e.Was, e.Wert))
				}
				if p, ok := t.nimm(e); ok {
					tipps <- p
				}
			}
		}()
	}
	b.sagt("Eingaben: %d", len(namen))
	b.sagt("%s", geraete())
	vorher := stoerung()
	defer func() {
		b.sagt("Fingerfeld vorher: %s\nFingerfeld nachher: %s", vorher, stoerung())
		for i := range namen {
			b.sagt("%s: %d Meldungen %s", namen[i], anzahl[i].Load(), arten[i].Load())
		}
	}()
	var roh []punkt
	for i := range ziele {
		if i > 0 {
			s.zeigen(bild(fmt.Sprintf("punkt%d", i)), ganz)
			wecken()
		}
		select {
		case p := <-tipps:
			roh = append(roh, p)
			b.sagt("Tipp %d: %d/%d", i, p.X, p.Y)
		case <-time.After(60 * time.Second):
			b.sagt("Tipp %d: keiner", i)
			return false
		}
		time.Sleep(700 * time.Millisecond)
		for len(tipps) > 0 { // a finger that bounced
			<-tipps
		}
	}
	l, ok := lernen(ziele, roh)
	b.sagt("Lage: %+v %v", l, ok)
	return ok
}

// wecken starts the infrared touch panel of the older makes, which sleeps
// when the Kobo's own program goes; "nein" where there is no such switch.
func wecken() string {
	for _, p := range []string{"/sys/devices/virtual/input/input1/neocmd", "/sys/devices/platform/imx-i2c.1/i2c-1/1-0050/neocmd"} {
		if _, err := os.Stat(p); err == nil {
			return fmt.Sprint("ja, Fehler: ", os.WriteFile(p, []byte("a"), 0))
		}
	}
	return "nein"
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

// stoerung is how often the touch panel called the processor: does it see a
// finger at all?
func stoerung() string {
	raw, _ := os.ReadFile("/proc/interrupts")
	var out []string
	for _, l := range strings.Split(string(raw), "\n") {
		if s := strings.ToLower(l); strings.Contains(s, "neo") || strings.Contains(s, "touch") || strings.Contains(s, "zforce") || strings.Contains(s, "-ts") || strings.Contains(s, "_ts") {
			out = append(out, strings.Join(strings.Fields(l), " "))
		}
	}
	if out == nil {
		return "nicht genannt: " + strings.Join(strings.Fields(string(raw)), " ")
	}
	return strings.Join(out, "; ")
}

// geraete are the input devices' names, as the kernel lists them.
func geraete() string {
	raw, _ := os.ReadFile("/proc/bus/input/devices")
	var out []string
	for _, l := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(l, "N:") || strings.HasPrefix(l, "H:") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// wlan joins the network of wlan.txt, or else the one the Kobo's settings kept.
func wlan(b *bericht) bool {
	const datei = "/mnt/onboard/wlan.txt"
	raw, _ := os.ReadFile(datei)
	netze := netzeLesen(string(raw))
	eigenes := len(netze) > 0
	os.Remove(datei) // a password does not lie about
	b.sagt("wlan.txt: %d Bytes, %d Netze", len(raw), len(netze))
	b.sagt("Funk an: %v", funkAn())
	b.sagt("WLAN: %.900s", lauf("/bin/sh", "/usr/local/homes/wlan", map[bool]string{true: "an", false: "alles"}[eigenes]))
	if eigenes {
		umsehen(netze, b)
		drin := false
		for i, n := range netze {
			b.sagt("== Netz %d", i+1)
			if drin = anmelden(n, b); drin {
				break
			}
		}
		if !drin {
			b.sagt("--- Kernel\n%s\n---", kern(lauf("dmesg")))
			return false
		}
		b.sagt("%.300s", lauf("/bin/sh", "/usr/local/homes/wlan", "adresse"))
	}
	for range 30 {
		as, _ := net.InterfaceAddrs()
		for _, a := range as {
			if ip, ok := a.(*net.IPNet); ok && !ip.IP.IsLoopback() && ip.IP.To4() != nil {
				b.sagt("Adresse: da")
				return true
			}
		}
		time.Sleep(time.Second)
	}
	b.sagt("Adresse: keine")
	return false
}
