package pages

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abs"
	"github.com/mdopp/homes/internal/abs/absfake"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/podcasts"
)

// tick is the person's „Ist eingerichtet“ on a module's block, from Homes' own page.
func tick(t *testing.T, cfg StartConfig, name, from string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("POST", EinrichtenPages+name, strings.NewReader(url.Values{"zurueck": {from}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	rec := httptest.NewRecorder()
	Einrichten(cfg).ServeHTTP(rec, req)
	return rec
}

// owner 2026-11-04: a module with its own app is a task, on Deine
// Aufgaben with the counter beside its heading, beside Mehr in the bar
// and beside Aufgaben in the list; the counter is the open rows' number.
func TestTheCounterIsTheOpenTasks(t *testing.T) {
	cfg := setupBox(t)
	_, body, _ := familyPage(t, DeineAufgaben, cfg, "GET", "/aufgaben", "family")
	mustContain(t, body, `<h1>Deine Aufgaben <span class=anzahl aria-label="2 offen">2</span></h1>`,
		`<a href="/einrichten/fotos">Fotos auf dem Handy einrichten</a>`, `<a href="/podcasts#einrichten-podcasts">Podcasts auf dem Handy einrichten</a>`)
	mustNotContain(t, body, "Kalender auf dem Handy", "DAVx") // owner 2026-11-04: the calendar has no setup task
	open := body[strings.Index(body, "karte-offen"):]
	if n := strings.Count(open[:strings.Index(open, "</section>")], "<li>"); n != 2 {
		t.Errorf("%d open rows, the counter says 2", n)
	}
	_, body, _ = familyPage(t, Start, cfg, "GET", "/start", "family") // Start's line counts the same (owner 2026-12-06)
	mustContain(t, body, `<span class=zahl>2 Aufgaben offen</span>`)

	if rec := tick(t, cfg, "fotos", "/aufgaben"); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/aufgaben" {
		t.Fatalf("tick: %d %q %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	_, body, _ = familyPage(t, DeineAufgaben, cfg, "GET", "/aufgaben", "family")
	mustContain(t, body, `<span class=anzahl aria-label="1 offen">1</span></h1>`, "Noch einmal: Mit der App „Immich“.")
	_, body, _ = familyPage(t, Start, cfg, "GET", "/start", "family")
	mustContain(t, body, `<span class=zahl>1 Aufgabe offen</span>`)

	for _, weg := range []string{"//evil.example", `/\evil.example`, "https://evil.example", ""} { // back only within Homes
		if rec := tick(t, cfg, "fotos", weg); rec.Header().Get("Location") != "/einrichten/fotos" {
			t.Errorf("back to %q: %q", weg, rec.Header().Get("Location"))
		}
	}

	tick(t, cfg, "podcasts", "/podcasts")
	_, body, _ = familyPage(t, Start, cfg, "GET", "/start", "family")
	mustNotContain(t, body, "aufgaben-zeile")
}

// The person's tick: from Homes' own page only, back where it was
// pressed (a local path), and it holds; a module that is off is no task.
func TestTheTickByHand(t *testing.T) {
	cfg := setupBox(t)
	req := httptest.NewRequest("POST", EinrichtenPages+"fotos", nil)
	req.Header.Set("Remote-User", "anna")
	rec := httptest.NewRecorder()
	bewacht(Einrichten(cfg)).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("a POST from elsewhere: %d", rec.Code)
	}
	if rec := tick(t, cfg, "fotos", "//elsewhere.example"); rec.Header().Get("Location") != "/einrichten/fotos" {
		t.Errorf("back to another site: %q", rec.Header().Get("Location"))
	}
	if s := cfg.Einrichtung.Haken.Von("anna")["fotos"]; s.Wie != einrichten.Hand {
		t.Errorf("kept: %+v", s)
	}
	if rec := tick(t, cfg, "notizen", "/"); rec.Code != http.StatusNotFound {
		t.Errorf("a module without an app: %d", rec.Code)
	}
	cfg.Einrichtung.Haken = einrichten.Open(t.TempDir() + "/gibtsnicht")
	if rec := tick(t, cfg, "kalender", "/kalender"); rec.Code != http.StatusNotFound {
		t.Errorf("the calendar has no setup task: %d", rec.Code)
	}
	if rec := tick(t, cfg, "podcasts", "/podcasts"); rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "ließ sich gerade nicht abhaken") {
		t.Errorf("a tick that cannot be kept: %d %s", rec.Code, rec.Body)
	}
}

// owner 2026-11-04: on a module's own page its setup leads while it is
// open (the steps, the store, the address, the guide, the tick); once done
// it shrinks to one quiet line at the bottom, to set up another device.
func TestAModulePageBeforeAndAfterItsSetup(t *testing.T) {
	fake := absfake.New("k")
	defer fake.Close()
	cfg := setupBox(t)
	cfg.Podcasts = podcasts.Open(&abs.Client{URL: fake.URL, Token: "k"}, t.TempDir())
	_, body, _ := familyPage(t, Podcasts, cfg, "GET", PodcastsPath, "family")
	mustContain(t, body, `<section class="karte einrichten" id=einrichten-podcasts><h2>Podcasts auf dem Handy einrichten</h2>`,
		"Lade die App „Audiobookshelf“ aufs Handy.", `href="https://play.google.com/store/apps/details?id=com.audiobookshelf.app">App laden</a>`,
		"<span class=adresse>https://hoerbuecher.box.test</span>", `href="https://www.audiobookshelf.org/guides/">Ausführliche Anleitung</a>`,
		`action=/einrichten/podcasts><input type=hidden name=zurueck value="/podcasts">`, `data-laeuft="Hakt ab …">Ist eingerichtet</button>`)
	before(t, body, "einrichten-podcasts", "Podcast abonnieren")
	mustNotContain(t, body, "Auf einem weiteren Gerät einrichten")

	tick(t, cfg, "podcasts", "/podcasts")
	_, body, _ = familyPage(t, Podcasts, cfg, "GET", PodcastsPath, "family")
	mustContain(t, body, `<p class=leise-weg id=einrichten-podcasts><a href=/einrichten/podcasts>Auf einem weiteren Gerät einrichten</a></p>`)
	mustNotContain(t, body, "karte einrichten", "Ist eingerichtet")
	before(t, body, "Podcast abonnieren", "Auf einem weiteren Gerät")

	// its own page has the steps for the next device, no tick
	_, body, _ = familyPage(t, Einrichten, cfg, "GET", "/einrichten/podcasts", "")
	mustContain(t, body, "<h1>Podcasts auf dem Handy einrichten</h1>", "Lade die App „Audiobookshelf“")
	mustNotContain(t, body, "Ist eingerichtet")
	if code, _, _ := familyPage(t, Einrichten, cfg, "GET", "/einrichten/gibtsnicht", ""); code != http.StatusNotFound {
		t.Errorf("/einrichten/gibtsnicht → %d", code)
	}
}

// A module that leaves the box takes its task along (owner 2026-11-04: its
// steps are gone with it); the others stay.
func TestARemovedModuleDropsItsTask(t *testing.T) {
	cfg := setupBox(t, "podcasts", "notizen")
	_, body, _ := familyPage(t, DeineAufgaben, cfg, "GET", "/aufgaben", "family")
	mustContain(t, body, "Podcasts auf dem Handy einrichten")
	mustNotContain(t, body, "Fotos", "Immich")
}

// A setup is done once the module's service saw a device of the person's
// (Audiobookshelf: a session from its phone app), marked „gesehen“ and
// shown as „Erledigt, gesehen am …“ — per viewer: the owner's phone ticks
// only hers; another person with only the web page keeps hers open; an
// admin who is not the owner gets her own from her own phone, never from
// the owner's. A task ticked by hand never says „gesehen“.
func TestGesehenPerViewer(t *testing.T) {
	f := absfake.New("k")
	defer f.Close()
	f.Sitzung("anna", true)  // the owner
	f.Sitzung("ben", false)  // another person: the web page only
	f.Sitzung("clara", true) // an admin who is not the owner
	ab := &abs.Client{URL: f.URL, Token: "k"}
	l, err := modul.Bauen([]modul.Modul{
		{Name: "hoerbuecher", Titel: "Hörbücher", Einrichtung: einrichten.App("Audiobookshelf", "com.audiobookshelf.app", "https://hoerbuecher.box.test", "https://www.audiobookshelf.org/guides/", "schritt.anmelden")},
		{Name: "fotos", Titel: "Fotos", Einrichtung: einrichten.App("Immich", "app.alextran.immich", "https://photos.box.test", "https://immich.app/docs", "schritt.fotos")}})
	if err != nil {
		t.Fatal(err)
	}
	am := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	cfg := StartConfig{Module: l, Einrichtung: &einrichten.Quellen{Module: l, Haken: einrichten.Open(t.TempDir()), Now: func() time.Time { return am },
		Gesehen: map[string]func(context.Context, string) (bool, error){"hoerbuecher": ab.HatGeraet}}}
	gesehen := "Erledigt, gesehen am 11.12.2026 · Noch einmal: Mit der App „Audiobookshelf“."
	for _, v := range []struct {
		user, groups string
		seen         bool
	}{{"anna", "family,admins", true}, {"ben", "family", false}, {"clara", "family,admins", true}} {
		_, body, _ := familyPageAs(t, DeineAufgaben, cfg, "GET", aufgabenPath, v.user, v.groups)
		offen := section(t, body, "karte-offen")
		if v.seen {
			mustContain(t, body, gesehen)
			mustNotContain(t, offen, "Hörbücher auf dem Handy einrichten")
		} else {
			mustContain(t, offen, "Hörbücher auf dem Handy einrichten")
			mustNotContain(t, body, "gesehen am")
		}
		mustContain(t, offen, "Fotos auf dem Handy einrichten") // no check for Immich: open for everyone
		if s := cfg.Einrichtung.Haken.Von(v.user)["hoerbuecher"]; v.seen != (s == einrichten.Stand{Am: "2026-12-11", Wie: einrichten.Gesehen}) {
			t.Errorf("%s kept %+v", v.user, s)
		}
	}
	_, body, _ := familyPageAs(t, Einrichten, cfg, "GET", EinrichtenPages+"hoerbuecher", "anna", "family,admins")
	mustContain(t, body, "<p class=k>Erledigt, gesehen am 11.12.2026</p>")
	mustNotContain(t, body, "<form method=post") // seen: nothing left to tick

	// ben ticks it by hand: done, and it does not say „gesehen“
	req := httptest.NewRequest("POST", EinrichtenPages+"hoerbuecher", strings.NewReader("zurueck=/aufgaben"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Remote-User", "ben")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	Einrichten(cfg).ServeHTTP(httptest.NewRecorder(), req)
	_, body, _ = familyPageAs(t, DeineAufgaben, cfg, "GET", aufgabenPath, "ben", "family")
	mustContain(t, body, "Noch einmal: Mit der App „Audiobookshelf“.")
	mustNotContain(t, body, "gesehen am")
}

// Immich and the Bote are checked by Laib (laib docs/DATA.md, flow 40:
// `laib status <service>`'s „gesehen“, logins only): per viewer — the
// owner's Immich app ticks only her Fotos; another person who has written
// to the Bote gets only her Sprechen; an admin who is not the owner gets
// neither the owner's Fotos nor anything for Passwörter, which no check
// reads (no second program reads Vaultwarden's database, owner
// 2026-12-11): it stays open until she ticks it. A check that did not
// measure (no „gesehen“) leaves every task open.
func TestGesehenVonLaibPerViewer(t *testing.T) {
	fake := laibfake.New()
	srv := fake.Server()
	defer srv.Close()
	lc := &laib.Client{URL: srv.URL, Token: "t"}
	fake.Status("immich", `{"gesehen":{"anna":"2026-11-04"}}`)
	fake.Status("bote", `{"gesehen":{"ben":""}}`)
	app := func(name string) *modul.Einrichtung {
		return einrichten.App(name, "app."+name, "https://"+name+".box.test", "https://"+name+".example/docs", "schritt.anmelden")
	}
	l, err := modul.Bauen([]modul.Modul{{Name: "fotos", Titel: "Fotos", Einrichtung: app("Immich")},
		{Name: "passwoerter", Titel: "Passwörter", Einrichtung: app("Bitwarden")}, {Name: "sprechen", Titel: "Sprechen", Einrichtung: app("Signal")}})
	if err != nil {
		t.Fatal(err)
	}
	am := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	q := &einrichten.Quellen{Module: l, Haken: einrichten.Open(t.TempDir()), Now: func() time.Time { return am },
		Gesehen: map[string]func(context.Context, string) (bool, error){"fotos": lc.GesehenVon("immich"), "sprechen": lc.GesehenVon("bote")}}
	cfg := StartConfig{Module: l, Einrichtung: q}
	titel := map[string]string{"fotos": "Fotos auf dem Handy einrichten", "passwoerter": "Passwörter auf dem Handy einrichten", "sprechen": "Sprechen auf dem Handy einrichten"}
	for _, v := range []struct {
		user, groups, seen string
	}{{"anna", "family,admins", "fotos"}, {"ben", "family", "sprechen"}, {"clara", "family,admins", ""}} {
		_, body, _ := familyPageAs(t, DeineAufgaben, cfg, "GET", aufgabenPath, v.user, v.groups)
		offen := section(t, body, "karte-offen")
		for m, tt := range titel {
			if m == v.seen {
				mustNotContain(t, offen, tt)
			} else {
				mustContain(t, offen, tt)
			}
			if s := q.Haken.Von(v.user)[m]; (m == v.seen) != (s == einrichten.Stand{Am: "2026-12-11", Wie: einrichten.Gesehen}) {
				t.Errorf("%s %s kept %+v", v.user, m, s)
			}
		}
		if v.seen != "" {
			mustContain(t, body, "Erledigt, gesehen am 11.12.2026")
		} else {
			mustNotContain(t, body, "Erledigt, gesehen am")
		}
	}

	// Immich's check did not measure: dora's Fotos stays open, nothing is kept for her
	fake.Status("immich", `{"andere":1}`)
	_, body, _ := familyPageAs(t, DeineAufgaben, cfg, "GET", aufgabenPath, "dora", "family")
	mustContain(t, section(t, body, "karte-offen"), titel["fotos"])
	if s := q.Haken.Von("dora"); len(s) != 0 {
		t.Errorf("dora kept %+v", s)
	}
}
