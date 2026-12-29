package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"syscall"
	"time"
)

// netz is the network somebody wrote into wlan.txt on the Kobo's drive: its
// name on the first line, its password on the second. The file goes once it is read.
type netz struct{ Name, Wort string }

// netzeLesen takes several, one after the other: name, password, name, password.
func netzeLesen(text string) (out []netz) {
	text = strings.TrimPrefix(strings.ReplaceAll(text, "\r", ""), "\ufeff")
	var z []string
	for _, l := range strings.Split(text, "\n") {
		if strings.TrimSpace(l) != "" {
			z = append(z, l)
		}
	}
	for i := 0; i+1 < len(z) && len(out) < 3; i += 2 {
		if n, ok := netzLesen(z[i] + "\n" + z[i+1]); ok {
			out = append(out, n)
		}
	}
	return out
}

func netzLesen(text string) (netz, bool) {
	text = strings.TrimPrefix(strings.ReplaceAll(text, "\r", ""), "\ufeff")
	z := strings.Split(text, "\n")
	if len(z) < 2 || strings.TrimSpace(z[0]) == "" || len(strings.TrimSpace(z[1])) < 8 {
		return netz{}, false
	}
	return netz{strings.TrimSpace(z[0]), strings.TrimSpace(z[1])}, true
}

// psk is the key WPA2 makes of the password (PBKDF2, 4096 rounds): hex needs no quoting.
func (n netz) psk() string {
	var out []byte
	for block := byte(1); len(out) < 32; block++ {
		m := hmac.New(sha1.New, []byte(n.Wort))
		m.Write([]byte(n.Name))
		m.Write([]byte{0, 0, 0, block})
		u := m.Sum(nil)
		t := append([]byte{}, u...)
		for range 4095 {
			m.Reset()
			m.Write(u)
			u = m.Sum(nil)
			for i := range t {
				t[i] ^= u[i]
			}
		}
		out = append(out, t...)
	}
	return hex.EncodeToString(out[:32])
}

// The ways to join, tried in this order. The Kobo Touch's radio is asked to
// look for a network of no name when wpa_supplicant starts, and is then too
// busy to scan (seen 2026-12-29: „scan complete: 13“); with ap_scan=2 it is
// told the network and looks for it itself.
var wege = []struct{ Name, Kopf, Netz string }{
	{"der Funk sucht selbst, WPA2", "ap_scan=2", "proto=RSN\n\tpairwise=CCMP\n\tgroup=CCMP"},
	{"der Funk sucht selbst, WPA2 gemischt", "ap_scan=2", "proto=RSN\n\tpairwise=CCMP\n\tgroup=TKIP"},
	{"erst suchen, dann anmelden", "ap_scan=1", "proto=RSN WPA"},
}

func (n netz) konf(kopf, art string) string {
	return fmt.Sprintf("ctrl_interface=/var/run/wpa_supplicant\n%s\nnetwork={\n\tssid=%s\n\tkey_mgmt=WPA-PSK\n\t%s\n\tpsk=%s\n}\n",
		kopf, hex.EncodeToString([]byte(n.Name)), art, n.psk())
}

var (
	macs    = regexp.MustCompile(`(?i)\b([0-9a-f]{2}:){5}[0-9a-f]{2}\b`)
	worte   = regexp.MustCompile(`(?i)CTRL-EVENT|reason|4-Way|handshake|associat|authenticat|reject|timeout|timed out|State:|WPA: |failed|mismatch|ioctl|EAPOL|group`)
	inGaens = regexp.MustCompile(`'[^']*'|"[^"]*"`)
)

// still takes names, addresses and keys out of what wpa_supplicant says, and
// keeps only the lines that tell why.
func still(log string, geheim ...string) string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		if !worte.MatchString(l) || strings.Contains(l, "hexdump") || strings.Contains(l, "perstate") {
			continue
		}
		l = inGaens.ReplaceAllString(macs.ReplaceAllString(l, "<mac>"), "<name>")
		for _, g := range geheim {
			if g != "" {
				l = strings.ReplaceAll(l, g, "<geheim>")
			}
		}
		if len(out) == 0 || out[len(out)-1] != l {
			out = append(out, l)
		}
	}
	if len(out) > 60 {
		out = append(out[:35], out[len(out)-25:]...)
	}
	return strings.Join(out, "\n")
}

// kern keeps what the kernel said last about the radio.
func kern(dmesg string) string {
	var out []string
	for _, l := range strings.Split(dmesg, "\n") {
		if s := strings.ToLower(l); strings.Contains(s, "ar6") || strings.Contains(s, "wlan") || strings.Contains(s, "sdio") || strings.Contains(s, "mmc1") || strings.Contains(s, "wmi") {
			out = append(out, inGaens.ReplaceAllString(macs.ReplaceAllString(l, "<mac>"), "<name>"))
		}
	}
	return strings.Join(out[max(0, len(out)-30):], "\n")
}

// funkAn gives the radio its power where no kernel module does (the Kobo
// Touch of 2011, KOReader's ntx_io 208).
func funkAn() error {
	f, err := os.Open("/dev/ntx_io")
	if err != nil {
		return err
	}
	defer f.Close()
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), 208, 1); e != 0 {
		return e
	}
	return nil
}

// gesehen says of every access point with that name how it wants to be spoken to.
func gesehen(scan, name string) (out []string) {
	for _, l := range strings.Split(scan, "\n") { // bssid, frequency, signal, flags, ssid
		if f := strings.Split(l, "\t"); len(f) == 5 && f[4] == name {
			out = append(out, f[1]+" MHz "+f[2]+" "+f[3])
		}
	}
	return out
}

func lauf(name string, a ...string) string {
	out, err := exec.Command(name, a...).CombinedOutput()
	if err != nil {
		return strings.TrimSpace(string(out)) + " (" + err.Error() + ")"
	}
	return strings.TrimSpace(string(out))
}

const konf, wpaLog = "/tmp/homes-wpa.conf", "/tmp/homes-wpa.log"

func schnittstelle() string {
	if s := os.Getenv("INTERFACE"); s != "" {
		return s
	}
	return "wlan0"
}

// starten runs wpa_supplicant anew with this configuration.
func starten(text string) error {
	exec.Command("wpa_cli", "-i", schnittstelle(), "terminate").Run()
	exec.Command("killall", "wpa_supplicant").Run()
	time.Sleep(2 * time.Second)
	if err := os.WriteFile(konf, []byte(text), 0o600); err != nil {
		return err
	}
	f, err := os.Create(wpaLog)
	if err != nil {
		return err
	}
	defer f.Close()
	c := exec.Command("wpa_supplicant", "-D", "wext", "-d", "-s", "-i", schnittstelle(), "-C", "/var/run/wpa_supplicant", "-c", konf)
	c.Stdout, c.Stderr = f, f
	return c.Start()
}

// umsehen says how many networks the radio hears and how those of wlan.txt
// want to be spoken to; no other is described, and none named.
func umsehen(netze []netz, b *bericht) {
	defer os.Remove(konf)
	if err := starten("ctrl_interface=/var/run/wpa_supplicant\nap_scan=1\n"); err != nil {
		b.sagt("umsehen: %v", err)
		return
	}
	scan := ""
	for i := range 6 {
		time.Sleep(3 * time.Second)
		if i%2 == 0 {
			b.sagt("suchen: %.60s", lauf("wpa_cli", "-i", schnittstelle(), "scan"))
			continue
		}
		if scan = lauf("wpa_cli", "-i", schnittstelle(), "scan_results"); strings.Count(scan, "\n") > 0 {
			break
		}
	}
	b.sagt("gehört: %d Netze", strings.Count(scan, "\n"))
	for i, n := range netze {
		b.sagt("Netz %d: %s", i+1, strings.Join(gesehen(scan, n.Name), "; "))
	}
}

// anmelden joins n, one way after the other, and writes down every step,
// never the name nor the password.
func anmelden(n netz, b *bericht) bool {
	defer os.Remove(konf)
	for _, w := range wege {
		b.sagt("-- %s", w.Name)
		if err := starten(n.konf(w.Kopf, w.Netz)); err != nil {
			b.sagt("wpa_supplicant: %v", err)
			return false
		}
		if verbunden(b) {
			return true
		}
		raw, _ := os.ReadFile(wpaLog)
		b.sagt("--- wpa_supplicant\n%s\n---", still(string(raw), n.Name, n.Wort, n.psk(), hex.EncodeToString([]byte(n.Name))))
	}
	return false
}

func verbunden(b *bericht) bool {
	stand := ""
	for i := range 60 {
		time.Sleep(500 * time.Millisecond)
		for _, l := range strings.Split(lauf("wpa_cli", "-i", schnittstelle(), "status"), "\n") {
			if s, ok := strings.CutPrefix(l, "wpa_state="); ok && s != stand {
				stand = s
				b.sagt("%4.1f s: %s", float64(i)/2, s)
			}
		}
		if stand == "COMPLETED" {
			return true
		}
	}
	return false
}
