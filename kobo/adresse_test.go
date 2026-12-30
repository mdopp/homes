package main

import (
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestAnAddressIsKeptForHalfItsTime(t *testing.T) {
	ab := time.Now()
	l := leiheLesen("192.0.2.7 255.255.255.0 192.0.2.1 864000\n", "heim", ab)
	for was, c := range map[string]struct {
		netz string
		wann time.Duration
		will bool
	}{
		"after a nap":         {"heim", 20 * time.Minute, true},
		"before half":         {"heim", 119 * time.Hour, true},
		"after half":          {"heim", 121 * time.Hour, false},
		"in another network":  {"anders", time.Minute, false},
		"the clock went back": {"heim", -time.Hour, false},
	} {
		if l.gilt(c.netz, ab.Add(c.wann)) != c.will {
			t.Errorf("%s: not %v", was, c.will)
		}
	}
	if l := leiheLesen("192.0.2.7 255.255.255.0 192.0.2.1 192.0.2.2 7200", "heim", ab); l.router != "192.0.2.1" || l.lang != 2*time.Hour {
		t.Errorf("two routers: %+v", l)
	}
	for _, s := range []string{"", "192.0.2.7 255.255.255.0 864000", "192.0.2.7 255.255.255.0 192.0.2.1 60", "a b c 864000", "192.0.2.7 255.255.255.0 192.0.2.1 x"} {
		if leiheLesen(s, "heim", ab).gilt("heim", ab) {
			t.Errorf("%q holds", s)
		}
	}
	if (leihe{}).gilt("", ab) {
		t.Error("none holds")
	}
}

// The script keeps what udhcpc says and hands everything on to the Kobo's own.
func TestTheLeaseScript(t *testing.T) {
	d := t.TempDir()
	s := strings.NewReplacer(leiheDatei, d+"/leihe", kobosSkript, "echo weiter").Replace(leiheInhalt)
	c := exec.Command("sh", "-c", s, "leihe", "bound")
	c.Env = []string{"PATH=/bin:/usr/bin", "ip=192.0.2.7", "subnet=255.255.255.0", "router=192.0.2.1", "lease=864000"}
	if out, err := c.CombinedOutput(); err != nil || string(out) != "weiter bound\n" {
		t.Fatalf("%q %v", out, err)
	}
	if out, _ := exec.Command("cat", d+"/leihe").Output(); string(out) != "192.0.2.7 255.255.255.0 192.0.2.1 864000\n" {
		t.Errorf("%q", out)
	}
}

func TestOnlyAnOpenDoorIsReached(t *testing.T) {
	s := httptest.NewServer(nil)
	if !erreicht(s.URL) {
		t.Error("open, and not reached")
	}
	s.Close()
	if erreicht(s.URL) || erreicht("") {
		t.Error("shut, and reached")
	}
}
