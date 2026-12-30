package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
)

// netz is a network the way wpa_supplicant wants it: its name in hex, and the
// key WPA2 makes of name and password; the password itself is not kept.
type netz struct {
	Name   string `json:"name"`
	PSK    string `json:"psk"`
	Gruppe string `json:"gruppe,omitempty"` // which of gruppen let it in last
}

// netzeLesen takes what somebody wrote into wlan.txt: name, password, and
// maybe a second and a third such pair.
func netzeLesen(text string) (out []netz) {
	text = strings.TrimPrefix(strings.ReplaceAll(text, "\r", ""), "\ufeff")
	var z []string
	for _, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			z = append(z, l)
		}
	}
	for i := 0; i+1 < len(z) && len(out) < 3; i += 2 {
		if len(z[i+1]) >= 8 {
			out = append(out, netz{Name: hex.EncodeToString([]byte(z[i])), PSK: psk(z[i], z[i+1])})
		}
	}
	return out
}

// psk is PBKDF2 with 4096 rounds, IEEE 802.11i.
func psk(name, wort string) string {
	var out []byte
	for block := byte(1); len(out) < 32; block++ {
		m := hmac.New(sha1.New, []byte(wort))
		m.Write([]byte(name))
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

// netzeHolen moves wlan.txt from the drive a computer sees to the Kobo's own
// part, and gives the networks known.
func netzeHolen(k *kobo) (out []netz) {
	const datei = laufwerk + "/wlan.txt"
	if raw, err := os.ReadFile(datei); err == nil {
		out = netzeLesen(string(raw))
		k.sagt("wlan.txt: %d networks", len(out))
		if len(out) > 0 {
			k.netzeMerken(out)
		}
		os.Remove(datei) // a password does not lie about
		if len(out) > 0 {
			return out
		}
	}
	raw, _ := os.ReadFile(eigenes + "/netze.json")
	json.Unmarshal(raw, &out)
	return out
}

func (k *kobo) netzeMerken(ns []netz) {
	j, _ := json.Marshal(ns)
	if err := ablegen("netze.json", string(j)); err != nil {
		k.sagt("the networks are not kept: %v", err)
	}
}

// versuch is one way in, and how long it may take.
type versuch struct {
	i      int
	gruppe string
	lang   time.Duration
}

// versuche are the ways in: the one that worked last twice and briefly, for
// where it works it takes less than a second; then every one with patience
// (owner 2026-12-30: waking took up to 60 s).
func versuche(ns []netz) (out []versuch) {
	if len(ns) > 0 && ns[0].Gruppe != "" {
		v := versuch{0, ns[0].Gruppe, 5 * time.Second}
		out = append(out, v, v)
	}
	for i := range ns {
		for _, g := range gruppen {
			out = append(out, versuch{i, g, 15 * time.Second})
		}
	}
	return out
}

// gruppen are the two ways a WPA2 network speaks to everybody. The radio is
// told the network and looks for it itself (ap_scan=2): asked to scan first,
// as is usual, this one never finds the time (2026-12-29).
var gruppen = []string{"CCMP", "TKIP"}

func (n netz) konf(gruppe string) string {
	return fmt.Sprintf("ctrl_interface=/var/run/wpa_supplicant\nap_scan=2\nnetwork={\n\tssid=%s\n\tkey_mgmt=WPA-PSK\n\tproto=RSN\n\tpairwise=CCMP\n\tgroup=%s\n\tpsk=%s\n}\n", n.Name, gruppe, n.PSK)
}

func schnittstelle() string {
	if s := os.Getenv("INTERFACE"); s != "" {
		return s
	}
	return "wlan0"
}

const skript = "/usr/local/homes/wlan"

// verbinden joins the network, and says how long that took: the radio, the
// network and the address in ms, and how many ways it tried.
func (k *kobo) verbinden() (string, error) {
	if len(k.netze) == 0 {
		return "", errKeinNetz
	}
	ab := time.Now()
	if out, err := exec.Command("/bin/sh", skript, "an").CombinedOutput(); err != nil {
		k.sagt("radio: %v %.200s", err, out)
	}
	funk := time.Since(ab)
	for n, v := range versuche(k.netze) {
		if !k.anmelden(k.netze[v.i], v.gruppe, v.lang) {
			continue
		}
		drin := time.Since(ab)
		// here and not in the script: a new program comes over the air, the script does not
		exec.Command("udhcpc", "-S", "-i", schnittstelle(), "-s", "/etc/udhcpc.d/default.script", "-t", "15", "-T", "1", "-A", "1", "-b", "-q").Run()
		if adresse() {
			if v.i > 0 || k.netze[0].Gruppe != v.gruppe { // the one that works comes first from now on
				k.netze[0], k.netze[v.i] = k.netze[v.i], k.netze[0]
				k.netze[0].Gruppe = v.gruppe
				k.netzeMerken(k.netze)
			}
			wie := fmt.Sprintf("%d %d %d %d", funk.Milliseconds(), (drin - funk).Milliseconds(), (time.Since(ab) - drin).Milliseconds(), n+1)
			k.sagt("joined, radio, network, address in ms, tries: %s", wie)
			return wie, nil
		}
		k.sagt("network %d gives no address", v.i+1)
	}
	return "", errors.New("none of the known networks lets it in")
}

func (k *kobo) trennen() {
	exec.Command("/bin/sh", skript, "aus").Run()
}

func (k *kobo) anmelden(n netz, gruppe string, lang time.Duration) bool {
	const konf = "/tmp/homes-wpa.conf"
	exec.Command("wpa_cli", "-i", schnittstelle(), "terminate").Run()
	if exec.Command("killall", "wpa_supplicant").Run() == nil { // after a sleep there is none to wait for
		time.Sleep(time.Second)
	}
	if err := os.WriteFile(konf, []byte(n.konf(gruppe)), 0o600); err != nil {
		k.sagt("wpa: %v", err)
		return false
	}
	defer os.Remove(konf)
	if out, err := exec.Command("wpa_supplicant", "-D", "wext", "-s", "-B", "-i", schnittstelle(), "-C", "/var/run/wpa_supplicant", "-c", konf).CombinedOutput(); err != nil {
		k.sagt("wpa: %v %.200s", err, out)
		return false
	}
	for ab := time.Now(); time.Since(ab) < lang; time.Sleep(schau) {
		out, _ := exec.Command("wpa_cli", "-i", schnittstelle(), "status").Output()
		if strings.Contains(string(out), "wpa_state=COMPLETED") {
			return true
		}
	}
	return false
}

const schau = 100 * time.Millisecond

func adresse() bool {
	for ab := time.Now(); time.Since(ab) < 10*time.Second; time.Sleep(schau) {
		as, _ := net.InterfaceAddrs()
		for _, a := range as {
			if ip, ok := a.(*net.IPNet); ok && !ip.IP.IsLoopback() && ip.IP.To4() != nil {
				return true
			}
		}
	}
	return false
}
