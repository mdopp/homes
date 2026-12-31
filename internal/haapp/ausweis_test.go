package haapp

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestThePanelAsksAsThePersonHomeAssistantSignedIn(t *testing.T) {
	a := NeuerAusweis()
	var wer, pfad string
	h := a.Weiter(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		pfad = r.URL.Path
		wer, _ = a.Wer(r.Header.Get("Authorization")[len("Bearer "):])
	}))
	r := httptest.NewRequest("GET", Pfad+"/napi/einkauf", nil)
	r.Header.Set("Remote-User", "anna b.")
	r.Header.Set("Authorization", "Bearer mine") // what a browser says does not count
	h(httptest.NewRecorder(), r)
	if wer != "anna b." || pfad != "/napi/einkauf" {
		t.Fatal(wer, pfad)
	}
	for _, b := range []string{"", ".YW5uYQ", "x.YW5uYQ", a.geheim, a.geheim + ".", a.geheim + ".%"} {
		if p, ok := a.Wer(b); ok {
			t.Errorf("%q is %q", b, p)
		}
	}
	if _, ok := NeuerAusweis().Wer(a.geheim + ".YW5uYQ"); ok {
		t.Error("another start's bearer still counts")
	}
	if _, ok := (*Ausweis)(nil).Wer("a.YW5uYQ"); ok {
		t.Error("without the app there is one")
	}
}

func TestAtHomeOnlyWhereEveryAddressIsTheHouses(t *testing.T) {
	for kopf, soll := range map[string]string{
		"192.168.1.5, 172.30.32.1":              "192.168.1.5",
		"192.168.1.5, 192.168.1.2, 172.30.32.1": "192.168.1.2",
		"10.0.2.2,172.30.32.1":                  "10.0.2.2",
		"203.0.113.9, 192.168.1.2, 172.30.32.1": "", // through a proxy in the house
		"203.0.113.9, 172.30.32.1":              "",
		"127.0.0.1, 172.30.32.1":                "", // Nabu Casa's tunnel
		"172.30.33.4, 172.30.32.1":              "", // a proxy that is an app
		"172.30.32.1":                           "",
		"quatsch, 172.30.32.1":                  "",
		// over a socket the Supervisor adds nothing (2026.12)
		"192.168.1.5":              "192.168.1.5",
		"203.0.113.9":              "",
		"192.168.1.5, 203.0.113.9": "", // the first said by the device itself
		"127.0.0.1":                "",
		"192.168.1.5, 127.0.0.1":   "",
		"192.168.1.5, 172.30.33.4": "",
		"None, 172.30.32.1":        "",
		"":                         "",
	} {
		if ist := woher([]string{kopf}); ist != soll {
			t.Errorf("%q: %q, want %q", kopf, ist, soll)
		}
	}
}
