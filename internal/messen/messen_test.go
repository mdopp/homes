package messen

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func neuerStore(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 3, 14, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	s.Domain = "dopp.cloud"
	return s, &now
}

// ADR 0006 §2, §3: the kinds are a list, one target, one port; never the
// phone itself, no credentials, no scan by list, range or wildcard.
func TestPruefeHoldsTheRules(t *testing.T) {
	gut := []struct {
		art, ziel string
		port      int
		tls, kopf bool
	}{
		{"ping", "drucker.local", 0, false, false}, {"ping", "192.168.1.20", 631, false, false},
		{"tcp", "drucker.local", 631, false, false}, {"tcp", "example.org", 443, true, false},
		{"dns", "dopp.cloud", 0, false, false}, {"mdns", "_ipp._tcp", 0, false, false}, {"mdns", "drucker.local", 0, false, false},
		{"http", "https://example.org/", 0, false, true}, {"http", "http://192.168.1.1:8080/status", 0, false, false},
		{"ipp", "ipp://drucker.local/ipp/print", 0, false, false}, {"ipp", "ipps://10.0.0.5:631/ipp", 0, false, false},
		{"netinfo", "", 0, false, false}, {"ping", "fd00::1", 0, false, false},
	}
	for _, g := range gut {
		if err := Pruefe(g.art, g.ziel, g.port, g.tls, g.kopf); err != nil {
			t.Errorf("%v refused: %v", g, err)
		}
	}
	schlecht := []struct {
		art, ziel string
		port      int
		tls, kopf bool
		sagt      string
	}{
		{"portscan", "drucker.local", 0, false, false, "keine Messung"},
		{"tcp", "drucker.local", 0, false, false, "genau einen Port"},
		{"tcp", "drucker.local", 70000, false, false, "1 bis 65535"},
		{"tcp", "192.168.1.0/24", 80, false, false, "keine Liste"},
		{"tcp", "192.168.1.1-254", 80, false, false, "keine Liste"},
		{"ping", "192.168.1.1/32", 0, false, false, "kein Bereich"}, // laib#1359: a prefix length is a range, even /32
		{"ping", "fd00::/64", 0, false, false, "kein Bereich"},
		{"tcp", "[fd00::1]/128", 80, false, false, "kein Bereich"},
		{"ping", "*.local", 0, false, false, "kein *"},
		{"ping", "a.local,b.local", 0, false, false, "keine Liste"},
		{"ping", "127.0.0.1", 0, false, false, "das Telefon selbst"},
		{"ping", "localhost", 0, false, false, "das Telefon selbst"},
		{"ping", "0.0.0.0", 0, false, false, "niemand"},
		{"ping", "224.0.0.251", 0, false, false, "alle"},
		{"ping", "255.255.255.255", 0, false, false, "alle"},
		{"http", "https://ich:geheim@example.org/", 0, false, false, "Zugangsdaten"},
		{"http", "ftp://example.org/", 0, false, false, "http://"},
		{"http", "file:///etc/passwd", 0, false, false, "http://"},
		{"http", "https://example.org/", 443, false, false, "keinen Port"},
		{"ipp", "http://drucker.local/", 0, false, false, "ipp://"},
		{"mdns", "drucker.fritz.box", 0, false, false, ".local"},
		{"netinfo", "example.org", 0, false, false, "kein Ziel"},
		{"dns", "example.org", 0, true, false, "--tls gilt nur"},
		{"tcp", "example.org", 80, false, true, "--kopf nur"},
	}
	for _, b := range schlecht {
		err := Pruefe(b.art, b.ziel, b.port, b.tls, b.kopf)
		var r Regel
		if !errors.As(err, &r) || !strings.Contains(r.Grund, b.sagt) {
			t.Errorf("%s %s %d: %v, want a rule saying %q", b.art, b.ziel, b.port, err, b.sagt)
		}
	}
}

// §3: a body is kept only from the LAN and the box's own names.
func TestIstLan(t *testing.T) {
	for host, want := range map[string]bool{
		"192.168.1.5": true, "10.1.2.3": true, "fd00::5": true, "169.254.1.1": true, "drucker.local": true, "drucker": true,
		"www.dopp.cloud": true, "dopp.cloud": true, "http://192.168.178.1/": true, "https://www.dopp.cloud/x": true,
		"example.org": false, "8.8.8.8": false, "https://example.org/": false, "notdopp.cloud": false,
	} {
		if got := IstLan(host, "dopp.cloud"); got != want {
			t.Errorf("IstLan(%q) = %v, want %v", host, got, want)
		}
	}
}

// §5: the first phone to answer takes it; another phone of hers hears it is taken; a stranger's 404.
func TestTheFirstPhoneTakesIt(t *testing.T) {
	s, _ := neuerStore(t)
	var gemeldet []Anfrage
	s.Gemeldet = func(a Anfrage) { gemeldet = append(gemeldet, a) }
	a, err := s.Neu("anna", "", "claude:werkstatt", "tcp", "drucker.local", 631, false, false, 5*time.Minute)
	if err != nil || a.Beschreibung != "Ist drucker.local auf Port 631 erreichbar?" || len(gemeldet) != 1 {
		t.Fatalf("Neu: %+v %v, told %d", a, err, len(gemeldet))
	}
	if got := s.Offen("anna", "pixel"); len(got) != 1 || len(s.Offen("ben", "fairphone")) != 0 {
		t.Fatalf("Offen: anna %d, ben %d", len(got), len(s.Offen("ben", "fairphone")))
	}
	if err := s.Antworte(a.ID, "ben", "fairphone", "Fairphone", true); !errors.Is(err, ErrFremd) {
		t.Errorf("ben answered anna's: %v", err)
	}
	if err := s.Antworte(a.ID, "anna", "pixel", "Pixel 9", true); err != nil {
		t.Fatal(err)
	}
	if err := s.Antworte(a.ID, "anna", "tablet", "Tablet", true); !errors.Is(err, ErrWeg) {
		t.Errorf("a second phone took it: %v", err)
	}
	if err := s.Ergebnis(a.ID, "anna", "tablet", Ergebnis{OK: true}); !errors.Is(err, ErrFremd) {
		t.Errorf("a result from the phone that did not say yes: %v", err)
	}
	if len(s.Offen("anna", "tablet")) != 0 {
		t.Error("a taken request still waits for the other phone")
	}
	if err := s.Ergebnis(a.ID, "anna", "pixel", Ergebnis{OK: true, Zusammenfassung: "verbunden in 12 ms", MS: 12}); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Eine(a.ID)
	if got.Status != Gemessen || got.GeraetName != "Pixel 9" || got.Ergebnis.Zusammenfassung != "verbunden in 12 ms" {
		t.Errorf("after the result: %+v", got)
	}
	// kept across a restart, 0600
	again, err := Open(filepath.Dir(s.path))
	if err != nil || len(again.Letzte(5)) != 1 {
		t.Fatalf("reopened: %v", err)
	}
	if fi, _ := os.Stat(s.path); fi.Mode().Perm() != 0o600 {
		t.Errorf("messungen.json is %v", fi.Mode().Perm())
	}
}

// A request for one device waits only for that device.
func TestADeviceRequestWaitsForThatDevice(t *testing.T) {
	s, _ := neuerStore(t)
	a, _ := s.Neu("anna", "pixel", "human:michael", "netinfo", "", 0, false, false, 0)
	if len(s.Offen("anna", "tablet")) != 0 || len(s.Offen("anna", "pixel")) != 1 {
		t.Error("a device's request reached another phone of hers")
	}
	if err := s.Antworte(a.ID, "anna", "tablet", "Tablet", true); !errors.Is(err, ErrFremd) {
		t.Errorf("the other phone answered: %v", err)
	}
	if !a.Bis.Equal(a.Angelegt.Add(MaxWarten)) {
		t.Errorf("no wait given: until %v", a.Bis)
	}
}

// §3: a public site's body is not kept, the LAN's is.
func TestABodyOnlyFromTheLAN(t *testing.T) {
	s, _ := neuerStore(t)
	for ziel, bleibt := range map[string]bool{"https://example.org/": false, "http://192.168.1.1/": true, "https://www.dopp.cloud/": true} {
		a, _ := s.Neu("anna", "", "claude", "http", ziel, 0, false, false, time.Minute)
		s.Antworte(a.ID, "anna", "pixel", "Pixel", true)
		s.Ergebnis(a.ID, "anna", "pixel", Ergebnis{OK: true, Daten: map[string]any{"status": 200, "koerper": "<html>"}})
		got, _ := s.Eine(a.ID)
		if _, ok := got.Ergebnis.Daten["koerper"]; ok != bleibt || got.Ergebnis.Daten["status"] == nil {
			t.Errorf("%s: body kept %v, want %v (%v)", ziel, ok, bleibt, got.Ergebnis.Daten)
		}
	}
}

// §3: 30 per 10 minutes per phone; the 31st waits.
func TestThirtyInTenMinutes(t *testing.T) {
	s, now := neuerStore(t)
	for i := range ProFenster {
		if _, err := s.Neu("anna", "", "claude", "ping", "drucker.local", 0, false, false, time.Minute); err != nil {
			t.Fatalf("%d: %v", i, err)
		}
	}
	if _, err := s.Neu("anna", "pixel", "claude", "ping", "drucker.local", 0, false, false, time.Minute); !errors.Is(err, ErrZuViele) {
		t.Errorf("the 31st: %v", err)
	}
	if _, err := s.Neu("ben", "", "claude", "ping", "drucker.local", 0, false, false, time.Minute); err != nil {
		t.Errorf("ben's phone counted anna's: %v", err)
	}
	*now = now.Add(Fenster + time.Second)
	if _, err := s.Neu("anna", "", "claude", "ping", "drucker.local", 0, false, false, time.Minute); err != nil {
		t.Errorf("after 10 minutes: %v", err)
	}
}

// Nobody answered in time: abgelaufen, and a late answer hears so.
func TestUnansweredExpires(t *testing.T) {
	s, now := neuerStore(t)
	a, _ := s.Neu("anna", "", "claude", "dns", "example.org", 0, false, false, time.Minute)
	*now = now.Add(2 * time.Minute)
	if got, _ := s.Eine(a.ID); got.Status != Abgelaufen || len(s.Offen("anna", "pixel")) != 0 {
		t.Errorf("after its time: %s", got.Status)
	}
	if err := s.Antworte(a.ID, "anna", "pixel", "Pixel", true); !errors.Is(err, ErrWeg) {
		t.Errorf("a late yes: %v", err)
	}
}

// Warte holds until a change makes it final, and no longer than asked.
func TestWarteWakesOnTheAnswer(t *testing.T) {
	s, _ := neuerStore(t)
	s.Now = time.Now
	a, _ := s.Neu("anna", "", "claude", "ping", "drucker.local", 0, false, false, time.Minute)
	go func() {
		time.Sleep(30 * time.Millisecond)
		s.Antworte(a.ID, "anna", "pixel", "Pixel", false)
	}()
	start := time.Now()
	got, ok := s.Warte(context.Background(), a.ID, 5*time.Second)
	if !ok || got.Status != Abgelehnt || time.Since(start) > 2*time.Second {
		t.Errorf("Warte: %s after %v", got.Status, time.Since(start))
	}
	b, _ := s.Neu("anna", "", "claude", "ping", "drucker.local", 0, false, false, time.Minute)
	if got, _ := s.Warte(context.Background(), b.ID, 20*time.Millisecond); got.Status != Wartet {
		t.Errorf("an unanswered one after the wait: %s", got.Status)
	}
}

// /intern/messen: only the Werkstatt's bearer, never through Caddy; the
// answers are the states of §6.
func TestInternFilesAndReadsBack(t *testing.T) {
	s, _ := neuerStore(t)
	s.Now = time.Now
	in := &Intern{Token: "messen-geheim", Store: s, Wer: func(n string) (string, string, bool) {
		return map[string][2]string{"anna": {"anna", ""}, "dev-1": {"anna", "dev-1"}}[n][0], map[string]string{"dev-1": "dev-1"}[n], n == "anna" || n == "dev-1"
	}}
	post := func(body string, h ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", Pfad, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer messen-geheim")
		for i := 0; i+1 < len(h); i += 2 {
			r.Header.Set(h[i], h[i+1])
		}
		w := httptest.NewRecorder()
		in.ServeHTTP(w, r)
		return w
	}
	ok := `{"an":"anna","art":"tcp","ziel":"drucker.local","port":631,"von":"claude:x","sekunden":60}`
	for _, h := range [][]string{{"X-Homes-Proxy", "p"}, {"X-Forwarded-For", "1.2.3.4"}, {"Remote-User", "anna"}, {"Authorization", "Bearer falsch"}} {
		if w := post(ok, h...); w.Code != http.StatusForbidden && w.Code != http.StatusUnauthorized {
			t.Errorf("%v: %d", h, w.Code)
		}
	}
	for body, code := range map[string]int{
		`{"an":"ben","art":"ping","ziel":"drucker.local"}`:    404,
		`{"an":"anna","art":"scan","ziel":"drucker.local"}`:   400,
		`{"an":"dev-1","art":"ping","ziel":"192.168.1.0/24"}`: 400,
		`kein json`: 400,
	} {
		if w := post(body); w.Code != code || !strings.Contains(w.Body.String(), "grund") {
			t.Errorf("%s: %d %s, want %d", body, w.Code, w.Body, code)
		}
	}
	w := post(ok)
	var neu struct{ ID, Beschreibung, An string }
	json.NewDecoder(w.Body).Decode(&neu)
	if w.Code != http.StatusCreated || neu.ID == "" || neu.An != "anna" || !strings.Contains(neu.Beschreibung, "Port 631") {
		t.Fatalf("filed: %d %+v", w.Code, neu)
	}
	go func() {
		time.Sleep(20 * time.Millisecond)
		s.Antworte(neu.ID, "anna", "dev-1", "Pixel", true)
		s.Ergebnis(neu.ID, "anna", "dev-1", Ergebnis{OK: true, Zusammenfassung: "verbunden in 9 ms", MS: 9})
	}()
	r := httptest.NewRequest("GET", Pfad+"/"+neu.ID+"?warten=5", nil)
	r.Header.Set("Authorization", "Bearer messen-geheim")
	g := httptest.NewRecorder()
	in.ServeHTTP(g, r)
	var stand struct {
		Status, Geraet string
		Ergebnis       *Ergebnis
	}
	json.NewDecoder(g.Body).Decode(&stand)
	if stand.Status != Gemessen || stand.Geraet != "Pixel" || stand.Ergebnis == nil || stand.Ergebnis.MS != 9 {
		t.Errorf("read back: %+v", stand)
	}
	for i := 0; i < ProFenster; i++ {
		post(ok)
	}
	if w := post(ok); w.Code != http.StatusTooManyRequests {
		t.Errorf("past 30: %d", w.Code)
	}
}

// laib#1359: the Werkstatt calls /intern/messen itself, with its own key.
// Every refusal says why in one German sentence; Homes alone holds the
// limit and the person's yes, whoever asks.
func TestInternNurDieWerkstatt(t *testing.T) {
	s, _ := neuerStore(t)
	s.Now = time.Now
	wer := func(n string) (string, string, bool) { return "anna", "", n == "anna" }
	ruf := func(in *Intern, method, path, body string, h ...string) (int, string) {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		for i := 0; i+1 < len(h); i += 2 {
			r.Header.Set(h[i], h[i+1])
		}
		w := httptest.NewRecorder()
		in.ServeHTTP(w, r)
		var a struct{ Grund string }
		json.Unmarshal(w.Body.Bytes(), &a)
		return w.Code, a.Grund
	}
	ok := `{"an":"anna","art":"ping","ziel":"drucker.local","von":"werkstatt","sekunden":60}`
	key := []string{"Authorization", "Bearer werkstatt-geheim"}
	for _, c := range []struct {
		name  string
		token string
		h     []string
		code  int
		grund string
	}{
		{"no token configured", "", key, 401, "Nur die Werkstatt fragt hier, mit ihrem Schlüssel."},
		{"no bearer", "werkstatt-geheim", nil, 401, "Nur die Werkstatt fragt hier, mit ihrem Schlüssel."},
		{"wrong bearer", "werkstatt-geheim", []string{"Authorization", "Bearer falsch"}, 401, "Nur die Werkstatt fragt hier, mit ihrem Schlüssel."},
		{"a prefix of the key", "werkstatt-geheim", []string{"Authorization", "Bearer werkstatt"}, 401, "Nur die Werkstatt fragt hier, mit ihrem Schlüssel."},
		{"through Caddy", "werkstatt-geheim", append([]string{"X-Forwarded-For", "203.0.113.9"}, key...), 403, "Nur von der Box, nicht über die öffentliche Route."},
		{"a logged-in person", "werkstatt-geheim", append([]string{"Remote-User", "anna"}, key...), 403, "Nur von der Box, nicht über die öffentliche Route."},
	} {
		in := &Intern{Token: c.token, Store: s, Wer: wer}
		if code, grund := ruf(in, "POST", Pfad, ok, c.h...); code != c.code || grund != c.grund {
			t.Errorf("%s: %d %q, want %d %q", c.name, code, grund, c.code, c.grund)
		}
		if code, _ := ruf(in, "GET", Pfad+"/1", "", c.h...); code != c.code {
			t.Errorf("%s: reading back answered %d", c.name, code)
		}
	}
	if n := len(s.Offen("anna", "")); n != 0 {
		t.Fatalf("a refused request was filed: %d", n)
	}

	in := &Intern{Token: "werkstatt-geheim", Store: s, Wer: wer}
	neu := func() string {
		r := httptest.NewRequest("POST", Pfad, strings.NewReader(ok))
		r.Header.Set(key[0], key[1])
		w := httptest.NewRecorder()
		in.ServeHTTP(w, r)
		var a struct{ ID string }
		json.Unmarshal(w.Body.Bytes(), &a)
		if w.Code != http.StatusCreated {
			t.Fatalf("filed: %d %s", w.Code, w.Body)
		}
		return a.ID
	}
	stand := func(id string) string {
		r := httptest.NewRequest("GET", Pfad+"/"+id, nil)
		r.Header.Set(key[0], key[1])
		w := httptest.NewRecorder()
		in.ServeHTTP(w, r)
		var a struct{ Status string }
		json.Unmarshal(w.Body.Bytes(), &a)
		return a.Status
	}
	// the person's yes is hers: until she answers it waits; a no is final
	id := neu()
	if got := stand(id); got != Wartet {
		t.Errorf("before her answer: %s", got)
	}
	s.Antworte(id, "anna", "dev-1", "Pixel", false)
	if got := stand(id); got != Abgelehnt {
		t.Errorf("after her no: %s", got)
	}
	id = neu()
	s.Antworte(id, "anna", "dev-1", "Pixel", true)
	s.Ergebnis(id, "anna", "dev-1", Ergebnis{OK: true, Zusammenfassung: "erreichbar"})
	if got := stand(id); got != Gemessen {
		t.Errorf("after her yes and the result: %s", got)
	}
	// the limit is Homes': 30 in 10 minutes, then the sentence
	for range ProFenster - 2 {
		neu()
	}
	code, grund := ruf(in, "POST", Pfad, ok, key...)
	if code != http.StatusTooManyRequests || grund != "Höchstens 30 Messungen in 10 Minuten je Telefon; später noch einmal." {
		t.Errorf("the 31st: %d %q", code, grund)
	}
}
