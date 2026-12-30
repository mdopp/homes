package main

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// An address asked anew at every waking took more than half of it: 2.2 of 4 s
// (measured 2026-12-30). The router lends one for hours, so the Kobo goes on
// with the one it has while less than half of that time is over, the moment
// at which any other device would ask to keep it.
type leihe struct {
	netz, ip, maske, router string
	lang                    time.Duration
	seit                    time.Time
}

const (
	leiheDatei   = "/tmp/homes-leihe"
	leiheSkript  = eigenes + "/leihe.sh"
	kobosSkript  = "/etc/udhcpc.d/default.script"
	leiheInhalt  = "#!/bin/sh\ncase \"$1\" in bound|renew) echo \"$ip $subnet $router $lease\" > " + leiheDatei + " ;; esac\nexec " + kobosSkript + " \"$@\"\n"
	leiheProbe   = 2500 * time.Millisecond // so long Homes is asked for over it,
	leiheFrage   = 250 * time.Millisecond  // each time so long: what is sent first after joining gets lost
	leiheMindest = 10 * time.Minute        // a shorter one is not worth keeping
)

// leiheLesen reads what the script wrote: address, mask, router (the first of
// several) and seconds. Nothing usable: an empty one, which never holds.
func leiheLesen(text, netz string, jetzt time.Time) leihe {
	f := strings.Fields(text)
	if len(f) < 4 {
		return leihe{}
	}
	s, err := strconv.Atoi(f[len(f)-1])
	for _, a := range f[:3] {
		if ip := net.ParseIP(a); ip == nil || ip.To4() == nil {
			return leihe{}
		}
	}
	if l := time.Duration(s) * time.Second; err == nil && l >= leiheMindest {
		return leihe{netz, f[0], f[1], f[2], l, jetzt}
	}
	return leihe{}
}

// gilt: lent in this network, and less than half over by both of the Kobo's
// clocks: one stands while it sleeps, the other may be set.
func (l leihe) gilt(netz string, jetzt time.Time) bool {
	wand := jetzt.Round(0).Sub(l.seit.Round(0))
	return l.ip != "" && l.netz == netz && wand >= 0 && max(wand, jetzt.Sub(l.seit)) < l.lang/2
}

// adresseHolen gives the radio an address in n: the one it had, if Homes
// answers over it (behalten), else one from the router.
func (k *kobo) adresseHolen(n netz) (da, behalten bool) {
	if k.leihe.gilt(n.Name, time.Now()) {
		exec.Command("ifconfig", schnittstelle(), k.leihe.ip, "netmask", k.leihe.maske, "up").Run()
		exec.Command("route", "add", "default", "gw", k.leihe.router, schnittstelle()).Run()
		if erreicht(k.server) {
			return true, true
		}
		k.sagt("the address from before leads nowhere")
		exec.Command("ifconfig", schnittstelle(), "0.0.0.0").Run()
	}
	k.leihe = leihe{}
	os.Remove(leiheDatei)
	skript := leiheSkript
	if err := os.WriteFile(skript, []byte(leiheInhalt), 0o700); err != nil {
		k.sagt("lease: %v", err)
		skript = kobosSkript
	}
	// here and not in the script beside: a new program comes over the air, that script does not
	exec.Command("udhcpc", "-S", "-i", schnittstelle(), "-s", skript, "-t", "15", "-T", "1", "-A", "1", "-b", "-q").Run()
	if !adresse() {
		return false, false
	}
	raw, _ := os.ReadFile(leiheDatei)
	k.leihe = leiheLesen(string(raw), n.Name, time.Now())
	return true, false
}

// erreicht: somebody listens at the server's door. It knocks often and briefly:
// one question that got lost, for the name or at the door, would cost seconds.
func erreicht(server string) bool {
	u, err := url.Parse(server)
	if err != nil || u.Host == "" {
		return false
	}
	tor := u.Host
	if u.Port() == "" {
		tor = fmt.Sprintf("%s:%s", u.Hostname(), map[bool]string{true: "443", false: "80"}[u.Scheme == "https"])
	}
	for ab := time.Now(); time.Since(ab) < leiheProbe; time.Sleep(schau / 2) {
		if c, err := net.DialTimeout("tcp", tor, leiheFrage); err == nil {
			c.Close()
			return true
		}
	}
	return false
}
