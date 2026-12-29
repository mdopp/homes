package pages

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/notify"
	"github.com/mdopp/homes/internal/notify/notifyfake"
	"github.com/mdopp/homes/internal/warten"
	"github.com/mdopp/homes/internal/zugang"
)

// teaserCfg is the public listener on box.example.org: the teaser and,
// behind a link's form, Kontakt prüfen lassen;
// bote-notify's messages recorded (laib#1360), the clock held.
func teaserCfg(t *testing.T) (StartConfig, func() []string) {
	t.Helper()
	cfg, _ := pruefenCfg(t)
	sagt := notifyfake.New("n")
	t.Cleanup(sagt.Close)
	cfg.Notify = &notify.Client{URL: sagt.URL(), Key: "n"}
	cfg.TeaserHost, cfg.TeaserPerson, cfg.PublicURL = "box.example.org", "mama", "https://www.example.org"
	cfg.KontaktURL = "https://box.example.org"
	cfg.Zugang = &zugang.Store{Path: filepath.Join(t.TempDir(), zugang.Datei), Now: cfg.Now}
	return cfg, sagt.Sent
}

// zugang posts the form from ip as a browser on the teaser host does.
func zugangPost(h http.Handler, ip string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "https://box.example.org/zugang", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("X-Forwarded-For", ip)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func hol(h http.Handler, target string) *httptest.ResponseRecorder {
	return holVon(h, target, "")
}

// holVon is a GET as Caddy passes it on for a client at ip ("" none).
func holVon(h http.Handler, target, ip string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", target, nil)
	if ip != "" {
		req.Header.Set("X-Forwarded-For", ip)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func anfrage(name, kontakt, nachricht string) url.Values {
	return url.Values{"name": {name}, "kontakt": {kontakt}, "nachricht": {nachricht}}
}

// Owner 2026-11-08, 2026-12-29: the domain itself shows the teaser and, behind
// an address with a link's form, the contact's page; any other host nothing;
// the teaser may be indexed, the form and the links not.
func TestTeaserAndLinksShareTheDomain(t *testing.T) {
	cfg, _ := teaserCfg(t)
	pub := KontaktServer(cfg)
	rec := holVon(pub, "https://box.example.org/", "192.168.178.20")
	if rec.Code != 200 {
		t.Fatalf("the teaser: %d\n%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	mustContain(t, body, `<!doctype html><html lang="de"><head><meta charset="utf-8">`, "<title>Die Box</title>", "<h1>Die Box</h1>", `<form method="post" action="/zugang">`,
		`name="name"`, `name="kontakt"`, `name="nachricht"`, `name="website"`, `href="https://www.example.org/"`, "Zugang anfragen", "</body></html>", "--accent:#f97316")
	mustNotContain(t, body, `<template id="zugang-danke">`, `<template id="zugang-draussen">`, "{{ANMELDEN}}", "{{GESTALTUNG}}", "claude:", "dopp.cloud", "https://fonts.", "<script")
	h := rec.Header()
	if h.Get("X-Robots-Tag") != "" || !strings.Contains(h.Get("Content-Security-Policy"), "default-src 'none'; style-src 'unsafe-inline'; img-src") || h.Get("Cache-Control") != "private, no-cache" ||
		!strings.Contains(h.Get("Content-Security-Policy"), "form-action 'self'; frame-ancestors 'none'") || h.Get("X-Frame-Options") != "DENY" {
		t.Errorf("headers %v", h)
	}
	if rec := hol(pub, "https://box.example.org:443/"); rec.Code != 200 {
		t.Errorf("the host with its port: %d", rec.Code)
	}
	if rec := hol(pub, "https://BOX.example.org/robots.txt"); rec.Code != 200 || rec.Body.String() != "User-agent: *\nAllow: /\nDisallow: /zugang\n" {
		t.Errorf("robots.txt: %d %q", rec.Code, rec.Body.String())
	}
	if rec := hol(pub, "https://box.example.org/zugang"); rec.Code != 303 || rec.Header().Get("Location") != "/" {
		t.Errorf("GET /zugang: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	for _, p := range []string{"/start", "/napi/box", "/abc", "/.env"} {
		if rec := hol(pub, "https://box.example.org"+p); rec.Code != 404 || !strings.Contains(rec.Body.String(), "Diese Seite gibt es nicht.") || rec.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
			t.Errorf("%s: %d %q", p, rec.Code, rec.Header().Get("X-Robots-Tag"))
		}
	}
	// a link opens on the same address, never indexed; one that is none says so, for both kinds of link
	token := startLink(t, cfg, "haushalt", "h1", "family,admins")
	if rec := hol(pub, "https://box.example.org/"+token); rec.Code != 200 || !strings.Contains(rec.Body.String(), "<form") || rec.Header().Get("X-Robots-Tag") != "noindex, nofollow" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("a link on the domain: %d %v", rec.Code, rec.Header())
	}
	for _, p := range []string{"/" + strings.Repeat("C", 43), "/t/" + strings.Repeat("C", 43), "/t/x"} {
		if rec := hol(pub, "https://box.example.org"+p); rec.Code != 404 || !strings.Contains(rec.Body.String(), "Link ungültig") {
			t.Errorf("%s, no link: %d", p, rec.Code)
		}
	}
	// any other host, nothing
	for _, h := range []string{"https://www.example.org/", "https://example.org/", "https://198.51.100.4/", "https://kontakt.example.org/", "https://box.example.org.evil.net/"} {
		if rec := hol(pub, h); rec.Code != 404 || strings.Contains(rec.Body.String(), "<form") {
			t.Errorf("%s: %d", h, rec.Code)
		}
	}
	// without a teaser host (HOMES_TEASER_HOST unset) the listener is kontakt's alone, on any Host
	cfg.TeaserHost = ""
	if rec := hol(KontaktServer(cfg), "https://box.example.org/"); rec.Code != 404 || !strings.Contains(rec.Body.String(), "Link ungültig") {
		t.Errorf("teaser off: %d", rec.Code)
	}
}

// A request: checked field by field with the words kept, a bot's dropped
// with thanks, kept in HOMES_DATA with a hash of the address, told to the
// notify person, thanked in the form's place; the admins see it on Start
// and tick it off on /zugang.
func TestZugangAnfragen(t *testing.T) {
	cfg, told := teaserCfg(t)
	pub := KontaktServer(cfg)
	// validation, each with the words kept and the one line before the button
	for _, c := range []struct {
		form url.Values
		says string
	}{
		{anfrage("", "0711 1", ""), "Sag uns bitte, wie du heißt"},
		{anfrage(strings.Repeat("a", 81), "0711 1", ""), "Sag uns bitte, wie du heißt"},
		{anfrage("Oma", "  ", ""), "Wie erreichen wir dich?"},
		{anfrage("Oma", "0711 1", strings.Repeat("n", 301)), "höchstens 300 Zeichen"},
	} {
		rec := zugangPost(pub, "192.168.178.21", c.form)
		if rec.Code != 422 || !strings.Contains(rec.Body.String(), `<p class="fehler" role="alert">`) || !strings.Contains(rec.Body.String(), c.says) || rec.Header().Get("X-Robots-Tag") != "noindex, nofollow" {
			t.Errorf("%v: %d, no %q", c.form, rec.Code, c.says)
		}
		if n := c.form.Get("name"); n != "" && len(n) < 80 && !strings.Contains(rec.Body.String(), `name="name" value="`+n+`"`) {
			t.Errorf("%v: the name is not kept", c.form)
		}
	}
	if offen, _ := cfg.Zugang.Offen(); len(offen) != 0 {
		t.Fatalf("a refused form was kept: %+v", offen)
	}
	// a POST from elsewhere
	req := httptest.NewRequest("POST", "https://box.example.org/zugang", strings.NewReader(anfrage("Oma", "0711 1", "").Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.Header.Set("X-Forwarded-For", "192.168.178.21")
	rec := httptest.NewRecorder()
	pub.ServeHTTP(rec, req)
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), "von dieser Seite aus") {
		t.Errorf("cross-site: %d", rec.Code)
	}
	// the honeypot: thanked, dropped
	f := anfrage("Bot", "bot@example.org", "")
	f.Set("website", "https://spam.example")
	if rec := zugangPost(pub, "10.0.0.2", f); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Danke, deine Anfrage ist angekommen.") {
		t.Errorf("honeypot: %d", rec.Code)
	}
	if offen, _ := cfg.Zugang.Offen(); len(offen) != 0 {
		t.Fatalf("the bot's request was kept: %+v", offen)
	}
	// a real one
	rec = zugangPost(pub, "192.168.178.21", anfrage(" Oma  Hilde ", "0711 445566", "Ich bin die Oma.\nRuft an."))
	if rec.Code != 200 || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("%d %v\n%s", rec.Code, rec.Header(), rec.Body.String())
	}
	mustContain(t, rec.Body.String(), `<p class="danke" role="status">`, "Danke, deine Anfrage ist angekommen.", "<h1>Die Box</h1>")
	mustNotContain(t, rec.Body.String(), `<form method="post" action="/zugang">`, "<template")
	offen, err := cfg.Zugang.Offen()
	if err != nil || len(offen) != 1 || offen[0].Name != "Oma Hilde" || offen[0].Kontakt != "0711 445566" || offen[0].Nachricht != "Ich bin die Oma.\nRuft an." || !offen[0].Zeit.Equal(cfg.Now()) {
		t.Fatalf("%v %+v", err, offen)
	}
	b, _ := os.ReadFile(cfg.Zugang.Path)
	if strings.Contains(string(b), "192.168.178") || !strings.Contains(string(b), `"adresse"`) {
		t.Errorf("the file:\n%s", b)
	}
	// told to the notify person, in the background
	deadline := time.Now().Add(3 * time.Second)
	for len(told()) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if want := "mama: Zugangsanfrage von Oma Hilde (0711 445566): Ich bin die Oma.\nRuft an."; len(told()) != 1 || told()[0] != want {
		t.Errorf("told %q, want %q", told(), want)
	}
	// what waits for an admin: the request; for the family nothing
	req = httptest.NewRequest("GET", "/wartet", nil)
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Remote-Groups", "family,admins")
	start := offeneAufgaben(req, cfg)
	mustContain(t, start, "Zugangsanfrage von Oma Hilde", "0711 445566", ZugangPath)
	req.Header.Set("Remote-Groups", "family")
	mustNotContain(t, offeneAufgaben(req, cfg), "Zugangsanfrage")
	// the admins' page, and Erledigt
	page := bewachtAdmin(Zugang(cfg))
	if rec := frag(page, "GET", ZugangPath, "anna", "family", nil); rec.Code != 303 {
		t.Errorf("the family on /zugang: %d", rec.Code)
	}
	rec = frag(page, "GET", ZugangPath, "anna", "family,admins", nil)
	mustContain(t, rec.Body.String(), "<h1>Zugangsanfragen</h1>", "<b>Oma Hilde</b> · 0711 445566", "Ich bin die Oma.<br>Ruft an.", "14.10.2026 10:00", `name=id value="`+offen[0].ID+`"`, ">Erledigt</button>")
	rec = frag(page, "POST", ZugangPath, "anna", "family,admins", url.Values{"id": {offen[0].ID}})
	if rec.Code != 303 || rec.Header().Get("Location") != ZugangPath+"?getan=erledigt" {
		t.Fatalf("Erledigt: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if offen, _ := cfg.Zugang.Offen(); len(offen) != 0 {
		t.Errorf("still open: %+v", offen)
	}
	mustContain(t, frag(page, "GET", ZugangPath+"?getan=erledigt", "anna", "family,admins", nil).Body.String(), "Gerade fragt niemand nach Zugang.", `<p class=getan role=status>Erledigt. Die Anfrage ist von der Startseite.</p>`)
	mustNotContain(t, offeneAufgaben(req, cfg), "Zugangsanfrage")
}

// One accepted request per address an hour, twenty a day for everyone:
// over it the same page with the calm line, 429, and nothing kept or told.
func TestZugangThrottles(t *testing.T) {
	cfg, told := teaserCfg(t)
	now := cfg.Now()
	cfg.Now = func() time.Time { return now }
	cfg.Zugang.Now = cfg.Now
	pub := KontaktServer(cfg)
	if rec := zugangPost(pub, "192.168.178.21", anfrage("Oma", "0711 1", "")); rec.Code != 200 {
		t.Fatalf("the first: %d", rec.Code)
	}
	rec := zugangPost(pub, "192.168.178.21", anfrage("Oma", "0711 1", "noch einmal"))
	if rec.Code != 429 || !strings.Contains(rec.Body.String(), `<p class="fehler" role="alert">Gerade geht es nicht, versuch es später noch einmal.</p>`) || rec.Header().Get("Retry-After") != "3600" {
		t.Errorf("the second from one address: %d %v\n%s", rec.Code, rec.Header(), rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `>noch einmal</textarea>`) {
		t.Error("the words are not kept")
	}
	for i := 2; i <= zugang.ProTag; i++ {
		now = now.Add(time.Second)
		if rec := zugangPost(pub, "10.0.1."+strconv.Itoa(i), anfrage("N", "k", "")); rec.Code != 200 {
			t.Fatalf("request %d: %d", i, rec.Code)
		}
	}
	if rec := zugangPost(pub, "fd00::9", anfrage("N", "k", "")); rec.Code != 429 {
		t.Errorf("the 21st of the day: %d", rec.Code)
	}
	offen, _ := cfg.Zugang.Offen()
	if len(offen) != zugang.ProTag {
		t.Errorf("%d kept, want %d", len(offen), zugang.ProTag)
	}
	deadline := time.Now().Add(3 * time.Second)
	for len(told()) < zugang.ProTag && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := len(told()); n != zugang.ProTag {
		t.Errorf("told %d times, want %d", n, zugang.ProTag)
	}
}

// Owner 2026-11-12, after spam: the form is shown and taken only at home,
// as Caddy saw the client (X-Forwarded-For's last entry, which Caddy sets);
// outside the one sentence instead, a POST refused with it, nothing kept or
// told, and no header a client sends makes it home.
func TestZugangNurZuhause(t *testing.T) {
	cfg, told := teaserCfg(t)
	pub := KontaktServer(cfg)
	const draussen = "Zugang fragst du bei uns persönlich an, oder auf dieser Seite, wenn du bei uns zuhause bist."
	for _, ip := range []string{"192.168.178.20", "10.1.2.3", "172.16.0.9", "fd12:3456::1", "127.0.0.1", "::ffff:192.168.1.5"} {
		body := holVon(pub, "https://box.example.org/", ip).Body.String()
		if !strings.Contains(body, `<form method="post" action="/zugang">`) || strings.Contains(body, draussen) {
			t.Errorf("at home from %s: no form", ip)
		}
	}
	for _, ip := range []string{"", "203.0.113.7", "2001:db8::1", "100.64.0.1", "unknown", "192.168.1.5, 203.0.113.7"} {
		rec := holVon(pub, "https://box.example.org/", ip)
		mustContain(t, rec.Body.String(), "<h1>Die Box</h1>", "Welche Daten wir annehmen", "Keine Cookies, nichts von fremden Servern", "Was die Box von euch annimmt", "nur in deinem Archiv", `<p class="draussen">`+draussen+"</p>", "Anmelden")
		mustNotContain(t, rec.Body.String(), "<form", `name="kontakt"`, "Anfrage schicken", "Ein Mensch aus der Familie", "<template")
		if rec.Code != 200 {
			t.Errorf("outside from %q: %d", ip, rec.Code)
		}
	}
	// a POST from outside, with what a client might send to look at home
	for _, spoof := range []map[string]string{
		{"X-Forwarded-For": "203.0.113.7"},
		{"X-Forwarded-For": "192.168.1.5, 203.0.113.7"},
		{"X-Forwarded-For": "203.0.113.7", "X-Real-IP": "192.168.1.5", "Forwarded": "for=192.168.1.5"},
	} {
		req := httptest.NewRequest("POST", "https://box.example.org/zugang", strings.NewReader(anfrage("Spam", "spam@example.org", "Hallo").Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		for k, v := range spoof {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		pub.ServeHTTP(rec, req)
		if rec.Code != 403 || !strings.Contains(rec.Body.String(), draussen) || strings.Contains(rec.Body.String(), "<form") || strings.Contains(rec.Body.String(), "Danke") {
			t.Errorf("POST from outside %v: %d\n%s", spoof, rec.Code, rec.Body.String())
		}
	}
	if _, err := os.Stat(cfg.Zugang.Path); err == nil || len(told()) != 0 {
		t.Fatalf("a request from outside was kept (%v) or told %q", err, told())
	}
	// the same request from home is taken
	if rec := zugangPost(pub, "192.168.178.20", anfrage("Oma", "0711 1", "")); rec.Code != 200 || !strings.Contains(rec.Body.String(), "Danke, deine Anfrage ist angekommen.") {
		t.Errorf("from home: %d", rec.Code)
	}
	if offen, _ := cfg.Zugang.Offen(); len(offen) != 1 || offen[0].Name != "Oma" {
		t.Errorf("kept %+v", offen)
	}
}

// Owner 2026-11-28, after spam („So etwas muss ich ablehnen können.“):
// Ablehnen goes like Erledigt and remembers the sender (normalised, when,
// by whom); the sender's next request is thanked exactly as any other and
// is neither kept nor told nor a task; Wieder zulassen lets it in again.
// Per viewer: the owner and an admin who is not the owner may, a person
// without admins gets 403 on every button and no page.
func TestZugangAblehnen(t *testing.T) {
	cfg, told := teaserCfg(t)
	pub, page := KontaktServer(cfg), bewachtAdmin(Zugang(cfg))
	waitTold := func(n int) {
		deadline := time.Now().Add(3 * time.Second)
		for len(told()) < n && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
	}
	spam := anfrage("Robertcox", "Ave.Ye.Koha655+x@GoogleMail.com", "Xin chào, tôi muốn biết giá của bạn.")
	if rec := zugangPost(pub, "192.168.178.30", spam); rec.Code != 200 {
		t.Fatalf("the spam: %d", rec.Code)
	}
	if rec := zugangPost(pub, "192.168.178.31", anfrage("Oma", "0711 445566", "")); rec.Code != 200 {
		t.Fatalf("Oma: %d", rec.Code)
	}
	waitTold(2)
	offen, _ := cfg.Zugang.Offen()
	if len(offen) != 2 {
		t.Fatalf("%+v", offen)
	}
	body := frag(page, "GET", ZugangPath, "anna", "family,admins", nil).Body.String()
	mustContain(t, body, `<form method=post action="/zugang" class=tun><input type=hidden name=id value="`+offen[0].ID+`"><button name=tun value=erledigt data-laeuft="Erledigt …">Erledigt</button><button name=tun value=ablehnen class=leise data-laeuft="Lehnt ab …">Ablehnen</button>`)
	mustNotContain(t, body, "Abgelehnt:", "role=status") // no data-ganz: homesScript swaps the answer in place

	// a person without admins: 403 on each button, nothing changed; the page is not theirs
	for _, f := range []url.Values{{"tun": {"ablehnen"}, "id": {offen[0].ID}}, {"tun": {"erledigt"}, "id": {offen[0].ID}}, {"id": {offen[0].ID}}, {"tun": {"zulassen"}, "kontakt": {"x@example.org"}}} {
		if rec := frag(page, "POST", ZugangPath, "ben", "family", f); rec.Code != 403 || !strings.Contains(rec.Body.String(), "Das dürfen nur Admins.") {
			t.Errorf("ben %v: %d %q", f, rec.Code, rec.Body.String())
		}
	}
	if rec := frag(page, "GET", ZugangPath, "ben", "family", nil); rec.Code != 303 || strings.Contains(rec.Body.String(), "Robertcox") {
		t.Errorf("ben's GET: %d", rec.Code)
	}
	if o, _ := cfg.Zugang.Offen(); len(o) != 2 {
		t.Fatalf("ben changed something: %+v", o)
	}

	// clara, an admin who is not the owner, refuses the spam
	rec := frag(page, "POST", ZugangPath, "clara", "family,admins", url.Values{"tun": {"ablehnen"}, "id": {offen[0].ID}})
	if rec.Code != 303 || rec.Header().Get("Location") != ZugangPath+"?getan=abgelehnt" {
		t.Fatalf("Ablehnen: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if o, _ := cfg.Zugang.Offen(); len(o) != 1 || o[0].Name != "Oma" {
		t.Fatalf("after Ablehnen: %+v", o)
	}
	b, _ := os.ReadFile(cfg.Zugang.Path)
	if strings.Contains(string(b), "Xin chào") || strings.Contains(string(b), "Robertcox") {
		t.Errorf("the refused request's words stay in the file:\n%s", b)
	}
	for _, viewer := range []string{"anna", "clara"} {
		body = frag(page, "GET", ZugangPath+"?getan=abgelehnt", viewer, "family,admins", nil).Body.String()
		mustContain(t, body, `<p class=getan role=status>Abgelehnt. Neue Anfragen von diesem Absender kommen nicht mehr an; er erfährt davon nichts.</p>`,
			`<details id=abgelehnt><summary>Abgelehnt: 1</summary>`, "<b>aveyekoha655@gmail.com</b>", "14.10.2026 10:00 · von clara",
			`<input type=hidden name=kontakt value="aveyekoha655@gmail.com"><button name=tun value=zulassen class=leise data-laeuft="Lässt zu …">Wieder zulassen</button>`, "<b>Oma</b>")
		mustNotContain(t, body, "Robertcox", "Xin chào")
	}
	req := httptest.NewRequest("GET", "/start", nil)
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Remote-Groups", "family,admins")
	mustNotContain(t, offeneAufgaben(req, cfg), "Robertcox")

	// the sender again, from another address and spelled otherwise: the same answer as anyone's, nothing kept or told
	want := zugangPost(pub, "192.168.178.40", anfrage("Neu", "neu@example.org", "Hallo")) // a fresh sender, for the answer to compare
	waitTold(3)
	n := len(told())
	var logged bytes.Buffer
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	for _, k := range []string{"aveyekoha655@gmail.com", " AVE.YE.KOHA655@gmail.com ", "aveyekoha655+preis@googlemail.com"} {
		got := zugangPost(pub, "192.168.178."+strconv.Itoa(50+len(k)), anfrage("Robertcox", k, "Xin chào"))
		if got.Code != want.Code || got.Body.String() != want.Body.String() || got.Header().Get("Retry-After") != want.Header().Get("Retry-After") {
			t.Errorf("%q: answered otherwise: %d\n%s", k, got.Code, got.Body.String())
		}
	}
	log.SetOutput(os.Stderr)
	if l := logged.String(); strings.Count(l, "homes: zugang: dropped a request: abgelehnter Absender (") != 3 || strings.Contains(strings.ToLower(l), "koha") || strings.Contains(l, "192.168") {
		t.Errorf("the log:\n%s", l)
	}
	time.Sleep(50 * time.Millisecond)
	if len(told()) != n {
		t.Errorf("a refused sender was told: %q", told()[n:])
	}
	if o, _ := cfg.Zugang.Offen(); len(o) != 2 || o[0].Name != "Oma" || o[1].Name != "Neu" {
		t.Errorf("a refused sender was kept: %+v", o)
	}
	mustNotContain(t, offeneAufgaben(req, cfg), "Robertcox")
	// the throttle holds for a refused sender as for anyone: the second within the hour from one address is 429
	if rec := zugangPost(pub, "192.168.178.40", anfrage("Neu", "neu@example.org", "")); rec.Code != 429 {
		t.Errorf("the fresh sender again: %d", rec.Code)
	}
	if rec := zugangPost(pub, "192.168.178.72", anfrage("Robertcox", "aveyekoha655@gmail.com", "")); rec.Code != 429 {
		t.Errorf("the refused sender again from one address: %d", rec.Code)
	}

	// the owner lets the sender in again: the fold open, and the next request kept
	rec = frag(page, "POST", ZugangPath, "anna", "family,admins", url.Values{"tun": {"zulassen"}, "kontakt": {"aveyekoha655@gmail.com"}})
	if rec.Code != 303 || rec.Header().Get("Location") != ZugangPath+"?getan=zugelassen" {
		t.Fatalf("Wieder zulassen: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	body = frag(page, "GET", ZugangPath+"?getan=zugelassen", "anna", "family,admins", nil).Body.String()
	mustContain(t, body, "Wieder zugelassen. Neue Anfragen von diesem Absender kommen wieder an.")
	mustNotContain(t, body, "Abgelehnt:", "aveyekoha655")
	if rec := zugangPost(pub, "192.168.178.80", anfrage("Robert", "aveyekoha655@gmail.com", "")); rec.Code != 200 {
		t.Fatalf("after Wieder zulassen: %d", rec.Code)
	}
	if o, _ := cfg.Zugang.Offen(); len(o) != 3 || o[2].Name != "Robert" {
		t.Errorf("not kept after Wieder zulassen: %+v", o)
	}
	// an unknown tun, and a POST from another site
	if rec := frag(page, "POST", ZugangPath, "anna", "family,admins", url.Values{"tun": {"weg"}}); rec.Code != 400 || rec.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
		t.Errorf("tun=weg: %d", rec.Code)
	}
}

// A store that cannot write says so in a sentence (homesScript shows it at
// the bottom, the page stays).
func TestZugangAblehnenFails(t *testing.T) {
	cfg, _ := teaserCfg(t)
	if err := os.WriteFile(cfg.Zugang.Path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	rec := frag(Zugang(cfg), "POST", ZugangPath, "anna", "family,admins", url.Values{"tun": {"ablehnen"}, "id": {"x"}})
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), "Das ließ sich gerade nicht speichern.") || strings.Contains(rec.Body.String(), "json") {
		t.Errorf("%d %q", rec.Code, rec.Body.String())
	}
}

// laib#1360 (the 2026-12-04 audit, owner yes): every public form that ends in a message (bote-notify since the move out of Laib), as an
// anonymous caller sends it. The recipient is the server's alone (the teaser's notify person, a
// link's owner): no field a caller adds names another; one message per request the throttle let
// through, none for a used link; what reaches tell is cut to its size and holds nothing invisible
// (a bidi override, a zero-width space, a terminal escape), so the text the owner reads on Signal is
// the text that was typed.
func TestOeffentlichesTellAnonym(t *testing.T) {
	cfg, told := teaserCfg(t)
	warte := func(n int) []string {
		t.Helper()
		for range 150 {
			if got := told(); len(got) >= n {
				return got
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("told %q, want %d", told(), n)
		return nil
	}
	pub := KontaktServer(cfg)
	// the teaser: a target in the form changes nothing; what is invisible goes
	f := anfrage("Oma\u202eadmin\u200b Hilde", "0711\x1b[2J 1", "Hallo\u202e\x00 du\u2066")
	for _, k := range []string{"person", "an", "wer", "to", "empfaenger"} {
		f.Set(k, "ben")
	}
	if rec := zugangPost(pub, "192.168.178.30", f); rec.Code != 200 {
		t.Fatalf("teaser: %d", rec.Code)
	}
	if got := warte(1)[0]; got != "mama: Zugangsanfrage von Omaadmin Hilde (0711[2J 1): Hallo du" {
		t.Errorf("teaser told %q", got)
	}
	if rec := zugangPost(pub, "192.168.178.30", anfrage("Oma", "0711 1", "")); rec.Code != 429 {
		t.Errorf("a second within the hour: %d", rec.Code)
	}
	// a contact link: its owner alone, once, the name cut
	cfg.TeaserHost = ""
	pub = KontaktServer(cfg)
	token := einladenLink(t, cfg)
	answer := url.Values{"vorname": {strings.Repeat("E", 200)}, "nachname": {"\u202e" + strings.Repeat("M", 200)}, "aktion": {"senden"}, "wer": {"ben"}, "person": {"ben"}}
	if rec := frag(pub, "POST", "/"+token, "", "", answer); !strings.Contains(rec.Body.String(), "Danke") {
		t.Fatalf("not answered:\n%s", rec.Body.String())
	}
	got := warte(2)[1]
	if !strings.HasPrefix(got, "anna: "+strings.Repeat("E", 80)+"… hat sich eingetragen. https://www.example.org/kontakte/antworten/") || strings.Contains(got, "\u202e") {
		t.Errorf("link told %q", got)
	}
	if rec := frag(pub, "POST", "/"+token, "", "", answer); rec.Code != 404 {
		t.Errorf("the used link again: %d", rec.Code)
	}
	time.Sleep(100 * time.Millisecond)
	if n := len(told()); n != 2 {
		t.Errorf("told %d times, want 2: %q", n, told())
	}
}

// offeneAufgaben is „Für dich“ for the viewer; a request is nothing for „Wenn du mal Zeit hast“.
func offeneAufgaben(r *http.Request, cfg StartConfig) string {
	var b strings.Builder
	for _, e := range (&warten.Quellen{Zugang: cfg.Zugang}).Fuer(r.Context(), "de", r.Header.Get("Remote-User"), isAdmin(r)).Eintraege {
		fmt.Fprintf(&b, "%s · %s · %s\n", e.Titel, e.Warum, e.Link)
	}
	return b.String()
}
