package pages

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/samba"
	"github.com/mdopp/homes/internal/samba/sambafake"
)

// setupBox is a box with Fotos (Immich) and Podcasts (Audiobookshelf), both with an
// app, and Notizen without one; the Homes app is paired by mdopp alone.
func setupBox(t *testing.T, mods ...string) StartConfig {
	t.Helper()
	all := map[string]modul.Modul{
		"fotos":    {Name: "fotos", Titel: "Fotos", Einrichtung: einrichten.App("Immich", "app.alextran.immich", "https://photos.box.test", "https://immich.app/docs", "schritt.fotos", "schritt.fotos-sichern")},
		"podcasts": {Name: "podcasts", Titel: "Podcasts", Einrichtung: einrichten.App("Audiobookshelf", "com.audiobookshelf.app", "https://hoerbuecher.box.test", "https://www.audiobookshelf.org/guides/", "schritt.anmelden")},
		"kalender": {Name: "kalender", Titel: "Kalender"}, // owner 2026-11-04: no setup task (iPhone to be thought anew)
		"notizen":  {Name: "notizen", Titel: "Notizen"},
	}
	if len(mods) == 0 {
		mods = []string{"fotos", "podcasts", "kalender", "notizen"}
	}
	var ms []modul.Modul
	for _, m := range mods {
		ms = append(ms, all[m])
	}
	l, err := modul.Bauen(ms)
	if err != nil {
		t.Fatal(err)
	}
	return StartConfig{Module: l, Einrichtung: &einrichten.Quellen{Module: l, Haken: einrichten.Open(t.TempDir())}}
}

// mitHomesApp is setupBox with the Homes app's task, as cmd/homes wires it:
// the latest release's APK, done for whoever paired a phone.
func mitHomesApp(cfg StartConfig, gekoppelt ...string) StartConfig {
	cfg.Einrichtung.HomesApp = &modul.Einrichtung{Web: "https://homes.box.test", App: "Homes", Paket: "cloud.dopp.homes",
		Store: "https://github.com/mdopp/homes-android/releases/latest/download/app-release.apk", Anleitung: "x"}
	cfg.Einrichtung.Gekoppelt = func(p string) bool {
		for _, g := range gekoppelt {
			if g == p {
				return true
			}
		}
		return false
	}
	return cfg
}

const (
	uaAndroid  = "Mozilla/5.0 (Linux; Android 14; Pixel 7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Mobile Safari/537.36"
	uaIPhone   = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1"
	uaComputer = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"
)

// willkommenAls is /willkommen<query> for user in groups, opened on ua.
func willkommenAls(t *testing.T, cfg StartConfig, query, user, groups, ua string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", "/willkommen"+query, nil)
	req.Header.Set("Remote-User", user)
	req.Header.Set("Remote-Name", strings.ToUpper(user[:1])+user[1:]+" Muster")
	req.Header.Set("Remote-Groups", groups)
	req.Header.Set("User-Agent", ua)
	rec := httptest.NewRecorder()
	Willkommen(cfg).ServeHTTP(rec, req)
	return rec
}

func welcomePage(t *testing.T, cfg StartConfig) *httptest.ResponseRecorder {
	t.Helper()
	return willkommenAls(t, cfg, "?schritt=fertig", "anna", "family", uaAndroid)
}

// Onboarding 2026-11-30 (owner: „so, dass sie keine braucht“): one step at a
// time with how far along, per viewer. A family member without a phone
// starts at the app (the APK, Android's three questions pictured) and pairs
// with one tap that opens the app at Homes' address; never the setup list,
// never Box → Geräte. The owner, an admin with a paired phone, skips both:
// they show as done. An admin who is not the owner, without a phone, is led
// as she is, and the pairing step names Box → Geräte for someone else's phone.
func TestWillkommenGuidesOneStepAtATimePerViewer(t *testing.T) {
	cfg := mitHomesApp(setupBox(t), "mdopp")
	fs := sambafake.New(t, map[string]int64{"cdopp": 0, "mdopp": 0, "ben": 0}, true)
	cfg.Samba = &samba.Dir{Path: fs.Dir}

	rec := willkommenAls(t, cfg, "", "cdopp", "family", uaAndroid)
	page := rec.Body.String()
	mustContain(t, page, "<h1>Hallo Cdopp</h1>", "Dein Benutzername:", "Schritt 1 von 4", `<li class="jetzt"></li><li class=""></li>`, "<h2>Homes aufs Handy</h2>",
		`href="https://github.com/mdopp/homes-android/releases/latest/download/app-release.apk" data-laeuft="Lädt …">App laden</a>`,
		"Tippe danach unten auf „Öffnen“", "Tippe auf „Einstellungen“.", "Schalte „Dieser Quelle vertrauen“ ein", "„Trotzdem installieren“",
		`<span class=tipp>Einstellungen</span>`, `<span class=schalter>`, `<a class="knopf haupt" id=weiter href="/willkommen?schritt=koppeln">Installiert – weiter</a>`)
	mustNotContain(t, page, "Netzlaufwerk-Passwort", "Fotos auf dem Handy", "Als Nächstes", "Zurück", "<svg xmlns", "Box → Geräte", "Schon erledigt")
	if c := rec.Header().Get("Set-Cookie"); !strings.Contains(c, welcomeCookie+"=gesehen") {
		t.Errorf("the device is not marked: %q", c)
	}
	koppeln := willkommenAls(t, cfg, "?schritt=koppeln", "cdopp", "family", uaAndroid).Body.String()
	mustContain(t, koppeln, "Schritt 2 von 4", `<li class="war"></li><li class="jetzt"></li>`, "<h2>Handy koppeln</h2>",
		`href="intent://koppeln?server=https%3A%2F%2Fhomes.box.test#Intent;scheme=cloud.dopp.homes;package=cloud.dopp.homes;S.browser_fallback_url=https%3A%2F%2Fhomes.box.test%2Fwillkommen%3Fschritt%3Dapp;end"`,
		">In der App koppeln</a>", "Auf der Seite „Dieses Telefon koppeln“", "„Gekoppelt ✓“", `<span class=adresse>homes.box.test</span>`,
		`id=gekoppelt role=status hidden>`, `href="/willkommen?schritt=finden">Gekoppelt – weiter</a>`, `href="/willkommen?schritt=app">Zurück</a>`)
	mustNotContain(t, koppeln, "Box → Geräte", "Netzlaufwerk-Passwort")

	owner := willkommenAls(t, cfg, "", "mdopp", "family,admins", uaAndroid).Body.String()
	mustContain(t, owner, "Schritt 3 von 4", `<li class="war"></li><li class="war"></li><li class="jetzt"></li>`, "<h2>Was du hier findest</h2>",
		`href="/willkommen?schritt=koppeln">Zurück</a>`, `href="/willkommen?schritt=fertig">Weiter</a>`)
	mustNotContain(t, owner, "App laden", "In der App koppeln", "Netzlaufwerk-Passwort")
	wieder := willkommenAls(t, cfg, "?schritt=koppeln", "mdopp", "family,admins", uaAndroid).Body.String()
	mustContain(t, wieder, "✓ Schon erledigt: Dein Handy ist gekoppelt.", "Box → Geräte legt einen Zugang an, der dir gehört.", `href="/willkommen?schritt=finden"`)

	ben := willkommenAls(t, cfg, "", "ben", "family,admins", uaAndroid).Body.String()
	mustContain(t, ben, "Schritt 1 von 4", "App laden")
	mustContain(t, willkommenAls(t, cfg, "?schritt=koppeln", "ben", "family,admins", uaAndroid).Body.String(), "In der App koppeln", "Box → Geräte")

	rec = httptest.NewRecorder()
	Willkommen(StartConfig{}).ServeHTTP(rec, httptest.NewRequest("POST", "/willkommen", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: %d", rec.Code)
	}
}

// On a computer the app's step is a QR code of the download for the
// phone's camera, and pairing is the address to type in the app; on an
// iPhone the home-screen link (there is no app).
func TestWillkommenOnAComputerAndAnIPhone(t *testing.T) {
	cfg := mitHomesApp(setupBox(t))
	pc := willkommenAls(t, cfg, "", "cdopp", "family", uaComputer).Body.String()
	mustContain(t, pc, "Scanne den Code mit der Kamera deines Android-Handys", `<div class=qr><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 45 45"`,
		`aria-label="QR-Code: lädt die Homes-App"`, "Installiert – weiter")
	mustNotContain(t, pc, ">App laden</a>", "Tippe auf „Einstellungen“")
	koppeln := willkommenAls(t, cfg, "?schritt=koppeln", "cdopp", "family", uaComputer).Body.String()
	mustContain(t, koppeln, "Öffne die App „Homes“ auf dem Handy, trag <span class=adresse>homes.box.test</span> ein")
	mustNotContain(t, koppeln, "intent://", "Geht die App nicht auf?")
	mustContain(t, willkommenAls(t, cfg, "", "cdopp", "family", uaIPhone).Body.String(), "iPhone: Öffne <span class=adresse>homes.box.test</span> in Safari")
}

// The pairing step asks ?stand=1 every few seconds: true once the
// viewer's own phone is paired, never another's.
func TestWillkommenStandIsTheViewersPhone(t *testing.T) {
	cfg := mitHomesApp(setupBox(t), "mdopp")
	for user, want := range map[string]string{"mdopp": `{"gekoppelt":true}`, "cdopp": `{"gekoppelt":false}`, "ben": `{"gekoppelt":false}`} {
		rec := willkommenAls(t, cfg, "?stand=1", user, "family", uaAndroid)
		if rec.Body.String() != want || rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Set-Cookie") != "" {
			t.Errorf("%s: %q %v", user, rec.Body.String(), rec.Header())
		}
	}
}

// „Was du hier findest“ has at most three tiles, each an area this box has.
func TestWillkommenShowsOnlyTheAreasTheBoxHas(t *testing.T) {
	page := willkommenAls(t, setupBox(t), "", "cdopp", "family", uaAndroid).Body.String()
	mustContain(t, page, "Schritt 1 von 2", `<a href="/kalender"><b>Kalender</b><span>Die Termine der Familie`, "Tippe bei einem Licht auf ☆")
	mustNotContain(t, page, "/raeume", "/energie", "App laden")
}

// The last step: one open task as „Als Nächstes“ (the important first), the
// others under „Mehr“, only the open ones; all done, it says so.
func TestWillkommenFertigShowsOneTaskAndTheRestUnderMehr(t *testing.T) {
	cfg := setupBox(t)
	fs := sambafake.New(t, map[string]int64{"anna": 0}, true)
	cfg.Samba = &samba.Dir{Path: fs.Dir}
	cfg.Einrichtung.Haken.Setzen("anna", "podcasts", einrichten.Hand, time.Now())
	page := welcomePage(t, cfg).Body.String()
	mustContain(t, page, "Schritt 2 von 2", "<h3>Als Nächstes</h3>", `<p class=naechstes><a href="/netzlaufwerk"><b>Netzlaufwerk-Passwort festlegen</b>`,
		`<details class=spaeter><summary>Mehr (1)</summary><ul><li><a href="/einrichten/fotos">Fotos auf dem Handy einrichten</a>`, `href="/start">Weiter zur Startseite</a>`)
	mustNotContain(t, page, "Podcasts auf dem Handy", "Kalender auf dem Handy", "Notizen auf dem Handy", "Alles eingerichtet.")
	cfg.Samba = nil
	cfg.Einrichtung.Haken.Setzen("anna", "fotos", einrichten.Handy, time.Now())
	page = welcomePage(t, cfg).Body.String()
	mustContain(t, page, "Alles eingerichtet.")
	mustNotContain(t, page, "Als Nächstes", "auf dem Handy einrichten", "Mehr (")
}

// Start sends a device's first visit to the welcome page, once.
func TestStartSendsTheFirstVisitToWillkommen(t *testing.T) {
	cfg := StartConfig{Laib: fakeLaib(t, allGreen(t), nil), Welcome: true}
	req := httptest.NewRequest("GET", "/start", nil)
	req.Header.Set("Remote-User", "anna")
	rec := httptest.NewRecorder()
	Start(cfg).ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/willkommen" {
		t.Fatalf("first visit: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	req.AddCookie(&http.Cookie{Name: welcomeCookie, Value: "gesehen"})
	rec = httptest.NewRecorder()
	Start(cfg).ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("seen: %d\n%s", rec.Code, rec.Body.String())
	}
}

// The key owner's open questions in Immich are one task among theirs, with
// the count as it is now, leading to „Dieselbe Person?“; gone once nothing
// is open (owner 2026-11-07).
func TestImmichFragenSindEineAufgabe(t *testing.T) {
	cfg := setupBox(t, "fotos")
	cfg.Einrichtung.Haken.Setzen("anna", "fotos", einrichten.Hand, time.Now())
	n := 4
	cfg.Einrichtung.Immich = func(p string) int {
		if p == "anna" {
			return n
		}
		return 0
	}
	mustContain(t, welcomePage(t, cfg).Body.String(), `<a href="/kontakte/dieselbe"><b>4 Personen in Immich prüfen</b>`)
	n = 0
	page := welcomePage(t, cfg).Body.String()
	mustContain(t, page, "Alles eingerichtet.")
	mustNotContain(t, page, "in Immich prüfen")
}
