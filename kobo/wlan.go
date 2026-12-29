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

func (n netz) konf() string {
	return fmt.Sprintf("ctrl_interface=/var/run/wpa_supplicant\nap_scan=1\nnetwork={\n\tssid=%s\n\tscan_ssid=1\n\tproto=RSN WPA\n\tkey_mgmt=WPA-PSK\n\tpsk=%s\n}\n",
		hex.EncodeToString([]byte(n.Name)), n.psk())
}

var (
	macs    = regexp.MustCompile(`(?i)\b([0-9a-f]{2}:){5}[0-9a-f]{2}\b`)
	worte   = regexp.MustCompile(`(?i)CTRL-EVENT|reason|4-Way|handshake|associat|authenticat|reject|timeout|timed out|State:|WPA: |failed|mismatch|ioctl`)
	inGaens = regexp.MustCompile(`'[^']*'|"[^"]*"`)
)

// still takes names, addresses and keys out of what wpa_supplicant says, and
// keeps only the lines that tell why.
func still(log string, geheim ...string) string {
	var out []string
	for _, l := range strings.Split(log, "\n") {
		if !worte.MatchString(l) || strings.Contains(l, "hexdump") {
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
	if len(out) > 120 {
		out = append(out[:80], out[len(out)-40:]...)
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

// anmelden joins n and writes down every step, never the name nor the password.
func anmelden(n netz, b *bericht) bool {
	schnittstelle := os.Getenv("INTERFACE")
	if schnittstelle == "" {
		schnittstelle = "wlan0"
	}
	const konf, log = "/tmp/homes-wpa.conf", "/tmp/homes-wpa.log"
	if err := os.WriteFile(konf, []byte(n.konf()), 0o600); err != nil {
		b.sagt("wlan: %v", err)
		return false
	}
	defer os.Remove(konf)
	exec.Command("killall", "wpa_supplicant").Run()
	time.Sleep(time.Second)
	f, err := os.Create(log)
	if err != nil {
		b.sagt("wlan: %v", err)
		return false
	}
	defer f.Close()
	c := exec.Command("wpa_supplicant", "-D", "wext", "-d", "-i", schnittstelle, "-O", "/var/run/wpa_supplicant", "-c", konf)
	c.Stdout, c.Stderr = f, f
	if err := c.Start(); err != nil {
		b.sagt("wpa_supplicant: %v", err)
		return false
	}
	stand, drin := "", false
	for i := range 100 {
		time.Sleep(500 * time.Millisecond)
		for _, l := range strings.Split(lauf("wpa_cli", "-i", schnittstelle, "status"), "\n") {
			if s, ok := strings.CutPrefix(l, "wpa_state="); ok && s != stand {
				stand = s
				b.sagt("%4.1f s: %s", float64(i)/2, s)
			}
		}
		if drin = stand == "COMPLETED"; drin {
			break
		}
	}
	for _, l := range gesehen(lauf("wpa_cli", "-i", schnittstelle, "scan_results"), n.Name) {
		b.sagt("Netz: %s", l)
	}
	if !drin {
		raw, _ := os.ReadFile(log)
		b.sagt("--- wpa_supplicant\n%s\n---", still(string(raw), n.Name, n.Wort, n.psk(), hex.EncodeToString([]byte(n.Name))))
	}
	return drin
}
