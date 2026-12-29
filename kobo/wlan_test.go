package main

import (
	"strings"
	"testing"
)

func TestTheKeyIsTheStandards(t *testing.T) { // IEEE 802.11i, annex H.4
	if k := (netz{"IEEE", "password"}).psk(); k != "f42c6fc52df0ebef9ebb4b90b38a5f902e83fe1b135a70e23aed762e9710a12e" {
		t.Fatal(k)
	}
}

func TestTheFileIsReadAsPeopleWriteIt(t *testing.T) {
	for _, s := range []string{"Netz A\ngeheim123\n", "\ufeffNetz A\r\ngeheim123", " Netz A \n geheim123 \n\n"} {
		if n, ok := netzLesen(s); !ok || n != (netz{"Netz A", "geheim123"}) {
			t.Errorf("%q: %+v %v", s, n, ok)
		}
	}
	for _, s := range []string{"", "Netz A", "Netz A\nkurz"} {
		if _, ok := netzLesen(s); ok {
			t.Errorf("%q is taken", s)
		}
	}
}

func TestSeveralNetworksInOneFile(t *testing.T) {
	got := netzeLesen("Netz A\r\ngeheim123\r\n\r\nNetz B\r\ngeheim456\r\n")
	if len(got) != 2 || got[0] != (netz{"Netz A", "geheim123"}) || got[1] != (netz{"Netz B", "geheim456"}) {
		t.Errorf("%+v", got)
	}
	if got := netzeLesen("nur ein Name"); got != nil {
		t.Errorf("%+v", got)
	}
}

func TestTheReportNamesNoNetworkAndNoPassword(t *testing.T) {
	n := netz{"Netz A", "geheim123"}
	got := still("Trying to associate with 0a:1b:2c:3d:4e:5f (SSID='Netz A' freq=2437 MHz)\nPSK (ASCII passphrase) - hexdump(len=9): geheim123\nCTRL-EVENT-DISCONNECTED - reason=15 Netz A\nsomething else\nWPA: "+n.psk(), n.Name, n.Wort, n.psk())
	for _, s := range []string{"Netz A", "geheim123", "0a:1b", n.psk()} {
		if strings.Contains(got, s) {
			t.Errorf("says %q: %s", s, got)
		}
	}
	if !strings.Contains(got, "reason=15") || strings.Contains(got, "something else") {
		t.Error(got)
	}
	if k := n.konf(wege[0].Kopf, wege[0].Netz); strings.Contains(k, "Netz A") || !strings.Contains(k, "ssid=4e65747a2041") || !strings.Contains(k, "ap_scan=2") {
		t.Error(k)
	}
	if g := gesehen("0a:1b:2c:3d:4e:5f\t2437\t-40\t[WPA2-PSK-CCMP]\tNetz A\nff\t1\t2\t3\tAnderes", "Netz A"); len(g) != 1 || g[0] != "2437 MHz -40 [WPA2-PSK-CCMP]" {
		t.Error(g)
	}
}
