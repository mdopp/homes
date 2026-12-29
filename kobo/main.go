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
	"strings"
	"syscall"
	"time"
)

//go:embed bilder/*.png
var bilder embed.FS

var (
	ziele  = []punkt{{90, 110}, {510, 110}, {90, 690}}
	zeilen = []string{"schirm", "finger", "wlan", "homes"}
)

const wlanDatei = "/mnt/onboard/wlan.txt"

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
	zeilen := zeilen
	if _, err := os.Stat(wlanDatei); err != nil { // nobody asks for the network this time
		zeilen = zeilen[:2]
	} else {
		s.zeigen(bild("wlan"), ganz)
		geht["wlan"] = wlan(b)
	}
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
	raw, _ := os.ReadFile(wlanDatei)
	netze := netzeLesen(string(raw))
	eigenes := len(netze) > 0
	os.Remove(wlanDatei) // a password does not lie about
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
