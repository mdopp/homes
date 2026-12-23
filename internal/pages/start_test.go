package pages

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/notes"
)

func berlin(t *testing.T) *time.Location {
	t.Helper()
	l, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// a Wednesday morning in Berlin
func startNow(t *testing.T) time.Time { return time.Date(2026, 10, 14, 10, 0, 0, 0, berlin(t)) }

// allGreen is a box where everything runs, last backed up yesterday
// evening by Start's test clock.
func allGreen(t *testing.T) map[string]any {
	return readyAt(t, time.Date(2026, 10, 13, 21, 31, 0, 0, berlin(t)), "läuft")
}

// readyAt is a box whose last backup was at (zero: none yet), with the
// Operator in that state.
func readyAt(t *testing.T, at time.Time, operator string) map[string]any {
	backup := map[string]any{"ok": false, "repos": 0}
	if !at.IsZero() {
		backup = map[string]any{"at": at.UTC().Format(time.RFC3339), "repos": 2, "ok": true}
	}
	return map[string]any{"state": "bereit", "services": 1, "green": 1, "operator": operator, "lastBackup": backup,
		"lastChange": map[string]any{"summary": "Paperless wird installiert", "at": at.UTC().Format(time.RFC3339), "reversible": true}}
}

func startPage(t *testing.T, cfg StartConfig, groups string) (int, string) {
	t.Helper()
	return startPageAs(t, cfg, "anna", groups)
}

// startPageAs is Start for one person (Remote-User; "" for nobody).
func startPageAs(t *testing.T, cfg StartConfig, user, groups string) (int, string) {
	t.Helper()
	return startPageIn(t, cfg, user, groups, "")
}

// startPageIn is Start for one person, with the browser's Accept-Language ("" for none).
func startPageIn(t *testing.T, cfg StartConfig, user, groups, accept string) (int, string) {
	t.Helper()
	if cfg.Loc == nil {
		cfg.Loc = berlin(t)
	}
	if cfg.Now == nil {
		now := startNow(t)
		cfg.Now = func() time.Time { return now }
	}
	if cfg.Laib != nil { // the box line as the page's script has it from /start/box: Start itself never waits
		boxStatusFor(cfg.Laib).read(backendWait)
	}
	req := httptest.NewRequest("GET", "/start", nil)
	if user != "" {
		req.Header.Set("Remote-User", user)
	}
	if groups != "" {
		req.Header.Set("Remote-Groups", groups)
	}
	if accept != "" {
		req.Header.Set("Accept-Language", accept)
	}
	rec := httptest.NewRecorder()
	Start(cfg).ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func house(t *testing.T) (*hafake.HA, *ha.Client) {
	t.Helper()
	fake := hafake.New("ha-token")
	t.Cleanup(fake.Close)
	return fake, &ha.Client{URL: fake.URL, Token: "ha-token"}
}

func calendar(t *testing.T) (*davfake.Server, *caldav.Client) {
	t.Helper()
	fake := davfake.New("homes", "pw")
	t.Cleanup(fake.Close)
	fake.AddCalendar("/homes/familie/", "Haushalt")
	return fake, &caldav.Client{URL: fake.URL, User: "homes", Password: "pw", Loc: berlin(t)}
}

func event(uid, start, end, summary string) string {
	return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:" + uid + "\r\nDTSTART:" + start + "\r\nDTEND:" + end + "\r\nSUMMARY:" + summary + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
}

func todo(uid, summary, extra string) string {
	return "BEGIN:VCALENDAR\r\nBEGIN:VTODO\r\nUID:" + uid + "\r\nSUMMARY:" + summary + "\r\n" + extra + "END:VTODO\r\nEND:VCALENDAR\r\n"
}

func notesDir(t *testing.T, ns map[string]time.Duration) *notes.Dir {
	t.Helper()
	dir := t.TempDir()
	for title, age := range ns {
		p := filepath.Join(dir, notes.Slug(title)+".md")
		if err := os.WriteFile(p, []byte("# "+title+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-age)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	d, err := notes.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func mustContain(t *testing.T, body string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(body, w) {
			t.Errorf("start page lacks %q:\n%s", w, body)
		}
	}
}

func mustNotContain(t *testing.T, body string, nots ...string) {
	t.Helper()
	for _, n := range nots {
		if strings.Contains(body, n) {
			t.Errorf("start page shows %q:\n%s", n, body)
		}
	}
}

// section is the part of body from the card titled id to the next card,
// or to the end.
func section(t *testing.T, body, id string) string {
	t.Helper()
	i := strings.Index(body, "<h2 id="+id+">")
	if i < 0 {
		t.Fatalf("no %s on the page:\n%s", id, body)
	}
	rest := body[i:]
	if j := strings.Index(rest, "</section>"); j >= 0 {
		rest = rest[:j]
	}
	return rest
}

// a family evening (haus#35's render): Anna and Ben home, two lamps on,
// music playing, four things pinned, three things coming up
func familyEvening(t *testing.T) StartConfig {
	t.Helper()
	fake, hc := house(t)
	fake.Set("person.anna", "home", map[string]any{"friendly_name": "Anna"})
	fake.Set("person.ben", "home", map[string]any{"friendly_name": "Ben"})
	fake.Set("person.carla", "not_home", map[string]any{"friendly_name": "Carla"})
	fake.Set("light.buero", "on", map[string]any{"friendly_name": "Bürolicht", "brightness": 128.0})
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küche"})
	fake.Set("light.flur", "off", map[string]any{"friendly_name": "Flurlicht"})
	fake.Set("cover.wohnzimmer", "open", map[string]any{"friendly_name": "Rollladen Wohnzimmer", "current_position": 40.0})
	fake.Set("climate.bad", "heat", map[string]any{"friendly_name": "Heizung Bad", "current_temperature": 21.5, "temperature": 23.0})
	fake.Set("media_player.wohnzimmer", "playing", map[string]any{"friendly_name": "Wohnzimmer", "media_title": "Abbey Road",
		"media_artist": "The Beatles", "supported_features": 152461.0})
	fake.Set("media_player.kueche", "paused", map[string]any{"friendly_name": "Küchenradio", "media_title": "Deutschlandfunk", "supported_features": 1.0})
	dav, cal := calendar(t)
	dav.Put("/homes/familie/1.ics", event("1", "20261013T080000Z", "20261013T090000Z", "Gestern vorbei"))
	dav.Put("/homes/familie/2.ics", eventAt("2", "20261015T063000Z", "20261015T073000Z", "Zahnarzt", "Ben"))
	dav.Put("/homes/familie/m.ics", todo("muell", "Müll rausbringen", "DUE:20261014T170000Z\r\n"))
	dav.Put("/homes/familie/o.ics", todo("oma", "Geschenk für Oma", "DUE;VALUE=DATE:20261017\r\n"))
	dav.Put("/homes/familie/e.ics", todo("e", "Erledigt schon", "STATUS:COMPLETED\r\nDUE:20261014T070000Z\r\n"))
	return StartConfig{Laib: fakeLaib(t, allGreen(t), []map[string]any{{"name": "immich", "state": "grün"}}), LaibURL: "https://laib.box.test",
		HA: hc, Calendar: cal, Notes: notesDir(t, map[string]time.Duration{"Einkaufsliste": time.Hour}),
		Favorites: favorites(t, `{"anna": ["light.buero", "cover.wohnzimmer", "climate.bad", "light.flur"], "ben": ["light.kueche"]}`)}
}

// owner 2026-12-06 (the web's Start as clean as the app's): Start is
// Homes' mark, name and claim — no date, no admin words — then modul.Start's
// sections in the app's order, each only with something to say: Jetzt,
// Deine Geräte, Für dich, Alles auf einen Blick, Gibt es hier noch
// nicht; then who is signed in. No bar, no Sprechen field, no Heute, no
// Im Haus, no Braucht dich.
func TestStartIsHomes(t *testing.T) {
	named(t, "Ada")
	cfg := familyEvening(t)
	cfg.Module = kalenderModule(t)
	code, body := startPage(t, cfg, "family")
	if code != 200 {
		t.Fatalf("status %d", code)
	}
	mustContain(t, body, "<title>Homes</title>", "<h1>Homes</h1>", "<p class=claim>Deinem Zuhause geht es gut.</p>", "<header class=marke><svg", "url(#marke-clip)", `lang=de`,
		"<h2 id=karte-deine-geraete>Deine Geräte</h2>", "<h2 id=karte-bereiche>Alles auf einen Blick</h2>", "Anna und Ben da", `aria-label="Einstellungen"`)
	mustNotContain(t, body, "Ada", "class=konto", "Nichts zu entscheiden", "nichts für dich", "Mittwoch, 14. Oktober", "karte-braucht-dich", "karte-heute", "karte-im-haus", "karte-jetzt", "action=/sprechen",
		"<nav class=tabs", "<nav class=zurueck", "Alles in Ordnung", "einzurichten", "Alles läuft", "Letzte Sicherung", "Letzte Änderung", "Paperless wird installiert",
		"Operator", "Laib", "Favoriten</h2>", "<script>alert", "fonts.googleapis", "fonts.gstatic")
	before(t, body, "<h1>Homes</h1>", "karte-deine-geraete")
	before(t, body, "data-nachladen=\"/start/box\"", "karte-deine-geraete")
	before(t, body, "karte-deine-geraete", "Anna und Ben da")
	before(t, body, "Anna und Ben da", "karte-bereiche")
}

// owner 2026-12-06: who is home stays on the web, and only there — one
// quiet line under Deine Geräte; nobody home says so; a hidden person and
// a house without persons say nothing; the house not answering, nothing.
func TestStartWerIstDa(t *testing.T) {
	_, body := startPage(t, familyEvening(t), "family")
	mustContain(t, body, `<p class="ruhig wer-da"><span class="punkt grau"></span>Anna und Ben da</p>`)
	mustNotContain(t, body, "Carla da")

	fake, hc := house(t)
	fake.SetRegistries(nil, nil, []map[string]any{{"entity_id": "person.gast", "hidden_by": "user"}})
	fake.Set("person.anna", "not_home", map[string]any{"friendly_name": "Anna"})
	fake.Set("person.gast", "home", map[string]any{"friendly_name": "Gast"})
	_, body = startPage(t, StartConfig{HA: hc}, "")
	mustContain(t, body, ">Niemand zu Hause</p>")
	mustNotContain(t, body, "Gast")

	for _, p := range []string{"Anna", "Ben", "Carla"} {
		fake.Set("person."+strings.ToLower(p), "home", map[string]any{"friendly_name": p})
	}
	_, body = startPage(t, StartConfig{HA: hc}, "")
	mustContain(t, body, "Anna, Ben und Carla da")

	fake2, hc2 := house(t)
	fake2.Set("light.flur", "off", map[string]any{"friendly_name": "Flur"})
	_, body = startPage(t, StartConfig{HA: hc2}, "")
	mustNotContain(t, body, "wer-da", "Niemand")
	fake.Down(true)
	_, body = startPage(t, StartConfig{HA: hc}, "")
	mustNotContain(t, body, "wer-da")
}

// haus#35: Deine Geräte — the person's things, each leading to its own
// page; a lamp's switch is the tile itself. Ben's are Ben's. (The tiles'
// shape: kacheln_test.go.)
func TestStartDeineGeraete(t *testing.T) {
	_, body := startPage(t, familyEvening(t), "family")
	g := section(t, body, "karte-deine-geraete")
	mustContain(t, g,
		`href="/raeume/light.buero" style="--n:9">Bürolicht</a>`,
		`name=geraet value="light.buero"><input type=hidden name=tun value="light.turn_off"><input type=hidden name=zurueck value="/start"><button class=schalter role=switch aria-checked=true aria-label="Bürolicht">`,
		`>Rollladen Wohnzimmer</a>`, `>Heizung Bad</a>`, `<span class=worte>21,5 °C · Soll 23 °C</span>`,
		`name=geraet value="light.flur"><input type=hidden name=tun value="light.turn_on"><input type=hidden name=zurueck value="/start"><button class=schalter role=switch aria-checked=false aria-label="Flurlicht">`)
	mustNotContain(t, g, `value="climate.bad"`, "Küche", "★")
	before(t, g, "Bürolicht", "Rollladen Wohnzimmer")
	before(t, g, "Rollladen Wohnzimmer", "Heizung Bad")
	before(t, g, "Heizung Bad", "Flurlicht")

	_, body = startPageAs(t, familyEvening(t), "ben", "family")
	g = section(t, body, "karte-deine-geraete")
	mustContain(t, g, `href="/raeume/light.kueche" style="--n:5">Küche</a>`)
	mustNotContain(t, g, "Bürolicht", "Rollladen")
}

// owner 2026-12-06: the app's order — what needs a look first, then what is
// on, then the rest, each in the person's order (homes-android Jetzt.ordnen).
func TestStartDeineGeraeteInTheAppsOrder(t *testing.T) {
	fake, hc := house(t)
	fake.Set("light.aus", "off", map[string]any{"friendly_name": "Aus-Lampe"})
	fake.Set("light.an", "on", map[string]any{"friendly_name": "An-Lampe"})
	fake.Set("lock.tuer", "unlocked", map[string]any{"friendly_name": "Haustür"})
	fake.Set("light.weg", "unavailable", map[string]any{"friendly_name": "Weg-Lampe"})
	_, body := startPage(t, StartConfig{HA: hc, Favorites: favorites(t, `{"anna": ["light.aus", "light.an", "lock.tuer", "light.weg"]}`)}, "")
	g := section(t, body, "karte-deine-geraete")
	before(t, g, "Weg-Lampe", "An-Lampe")
	before(t, g, "An-Lampe", "Haustür")
	before(t, g, "Haustür", "Aus-Lampe")
}

// Only what a thing's page shows becomes a tile: a thing of a card domain
// that HA knows and does not hide.
func TestStartMeineGeraeteOnlyWhatItsPageShows(t *testing.T) {
	fake, hc := house(t)
	fake.SetRegistries(nil, nil, []map[string]any{{"entity_id": "light.alt", "hidden_by": "user"}})
	fake.Set("light.buero", "on", map[string]any{"friendly_name": "Bürolicht"})
	fake.Set("light.alt", "on", map[string]any{"friendly_name": "Alte Lampe"})
	fake.Set("person.ben", "home", map[string]any{"friendly_name": "Ben"})
	_, body := startPage(t, StartConfig{HA: hc, Favorites: favorites(t, `{"anna": ["light.weg", "person.ben", "light.alt", "light.buero"]}`)}, "")
	g := section(t, body, "karte-deine-geraete")
	mustContain(t, g, "Bürolicht")
	mustNotContain(t, g, "light.weg", "/raeume/person.ben", "Alte Lampe")
}

// haus#35: an empty Meine Geräte says how it fills — never a blank. With
// nobody asking (no Remote-User) or no store, there is nothing to fill:
// no section.
func TestStartMeineGeraeteEmptySaysHow(t *testing.T) {
	fake, hc := house(t)
	fake.Set("light.buero", "on", map[string]any{"friendly_name": "Bürolicht"})
	for name, fav := range map[string]*favoriten.Store{
		"no file":        favorites(t, ""),
		"an empty list":  favorites(t, `{"anna": []}`),
		"someone else's": favorites(t, `{"ben": ["light.buero"]}`),
		"only unknowns":  favorites(t, `{"anna": ["light.weg"]}`),
	} {
		_, body := startPage(t, StartConfig{HA: hc, Favorites: fav}, "")
		g := section(t, body, "karte-deine-geraete")
		if !strings.Contains(g, "Tippe unter Geräte bei einem Gerät auf ☆, dann erscheint es hier.") || !strings.Contains(g, `href="/raeume"`) {
			t.Errorf("%s: Meine Geräte does not say how it fills:\n%s", name, g)
		}
	}
	for _, c := range []struct {
		fav  *favoriten.Store
		user string
	}{{nil, "anna"}, {favorites(t, `{"anna": ["light.buero"]}`), ""}} {
		_, body := startPageAs(t, StartConfig{HA: hc, Favorites: c.fav}, c.user, "")
		mustNotContain(t, body, "Meine Geräte", "☆", "Favoriten")
	}
	// the house not answering and nothing pinned: Deine Geräte says it, once
	fake.Down(true)
	_, body := startPage(t, StartConfig{HA: hc, Favorites: favorites(t, `{"ben": ["light.buero"]}`)}, "")
	mustContain(t, section(t, body, "karte-deine-geraete"), "Licht und Geräte antworten gerade nicht. Schalten geht im Moment nicht.")
	mustNotContain(t, body, "Tippe unter Geräte", "Favoriten")
	// favorites without the house configured: nothing to draw them from, nothing said
	for _, content := range []string{`{"anna": ["light.buero"]}`, `{"anna": [`} {
		_, body := startPage(t, StartConfig{Favorites: favorites(t, content)}, "")
		mustNotContain(t, body, "Meine Geräte", "Favoriten", "☆")
	}
}

// A favorites file that does not read is said plainly, not as "none";
// HA down with favorites says they cannot be seen.
func TestStartSaysABrokenFavoritesFilePlainly(t *testing.T) {
	fake, hc := house(t)
	fake.Set("light.buero", "on", map[string]any{"friendly_name": "Bürolicht"})
	code, body := startPage(t, StartConfig{HA: hc, Favorites: favorites(t, `{"anna": [`)}, "")
	if code != 200 {
		t.Fatalf("status %d", code)
	}
	mustContain(t, section(t, body, "karte-deine-geraete"), "Deine Favoriten lassen sich gerade nicht lesen.")
	mustNotContain(t, body, "unexpected", "JSON", "favoriten.json", "Tippe unter Geräte")
}

// Many favorites: the first twelve, and how many more.
func TestStartCutsLongFavoriteLists(t *testing.T) {
	fake, hc := house(t)
	var ids []string
	for i := 1; i <= 15; i++ {
		id := fmt.Sprintf("light.l%02d", i)
		fake.Set(id, "off", map[string]any{"friendly_name": fmt.Sprintf("Lampe %02d", i)})
		ids = append(ids, `"`+id+`"`)
	}
	_, body := startPage(t, StartConfig{HA: hc, Favorites: favorites(t, `{"anna": [`+strings.Join(ids, ",")+`]}`)}, "")
	g := section(t, body, "karte-deine-geraete")
	mustContain(t, g, "Lampe 01", "Lampe 12", "und 3 weitere")
	mustNotContain(t, g, "Lampe 13", "Lampe 15")
}

// tileLine is the line of the tile at href on Start's grid; "" for a tile
// without one; the test fails without the tile.
func tileLine(t *testing.T, body, href string) string {
	t.Helper()
	_, g, _ := strings.Cut(body, `<section class="karte bereiche"`) // Start's tiles, or a list behind one (zahnrad.go)
	i := strings.Index(g, `<a href="`+href+`">`)
	if i < 0 {
		t.Fatalf("no tile %s:\n%s", href, g)
	}
	tile := g[i:]
	tile = tile[:strings.Index(tile, "</a>")]
	if j := strings.Index(tile, "<small"); j >= 0 {
		return tile[j:]
	}
	return ""
}

// zahnradPageAs is the page behind Start's gear for one person.
func zahnradPageAs(t *testing.T, cfg StartConfig, user, groups string) (int, string) {
	t.Helper()
	if cfg.Now == nil {
		now := startNow(t)
		cfg.Now = func() time.Time { return now }
	}
	code, body, _ := familyPageAs(t, Zahnrad, cfg, "GET", ZahnradPath, user, groups)
	return code, body
}

// kalenderModule is a box with the Kalender module on.
func kalenderModule(t *testing.T, more ...modul.Modul) *modul.Liste {
	t.Helper()
	l, err := modul.Bauen(append([]modul.Modul{{Name: "kalender", Nav: Nav("kalender")}}, more...))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// owner 2026-12-06: Heute moved onto the Kalender tile — the next of today's
// and tomorrow's appointments and due reminders, an overdue one first;
// nothing coming, no line; done, past, later and undated left out.
func TestStartKalenderZeile(t *testing.T) {
	cfg := familyEvening(t)
	cfg.Module = kalenderModule(t)
	_, body := startPage(t, cfg, "family")
	if got := tileLine(t, body, "/kalender"); got != "<small>19:00 Müll rausbringen</small>" {
		t.Errorf("Kalender's line: %q", got)
	}

	dav, cal := calendar(t)
	dav.Put("/homes/familie/a.ics", todo("a", "Irgendwann", ""))
	dav.Put("/homes/familie/b.ics", todo("b", "Liegt schon", "DUE:20261013T070000Z\r\n"))
	dav.Put("/homes/familie/e.ics", event("e", "20261014T120000Z", "20261014T130000Z", "Termin"))
	_, body = startPage(t, StartConfig{Calendar: cal, Module: kalenderModule(t)}, "")
	if got := tileLine(t, body, "/kalender"); got != "<small>überfällig: Liegt schon</small>" {
		t.Errorf("the overdue first: %q", got)
	}

	dav2, cal2 := calendar(t)
	dav2.Put("/homes/familie/s.ics", event("s", "20261020T150000Z", "20261020T160000Z", "Später"))
	_, body = startPage(t, StartConfig{Calendar: cal2, Module: kalenderModule(t)}, "")
	if got := tileLine(t, body, "/kalender"); got != "<small>Termine der Familie</small>" {
		t.Errorf("nothing today or tomorrow: what is there, %q", got)
	}
	mustNotContain(t, body, "Später")
}

// owner 2026-12-06: Alles auf einen Blick is every area this box has for
// the viewer, in the catalog's order, a line each where there is one: the
// energy on Energie, „Sag Homes …“ on Sprechen (the tile the app shows
// too); an area the box lacks is a trace under the grid, „Gibt es hier
// noch nicht“, not a tile.
func TestStartTilesFromTheCatalog(t *testing.T) {
	fake, hc := house(t)
	fake.Set("sensor.pv", "3200", map[string]any{"friendly_name": "PV", "unit_of_measurement": "W", "device_class": "power"})
	l := kalenderModule(t, modul.Modul{Name: "sprechen", Nav: Nav("sprechen")}, modul.Modul{Name: "energie", Nav: Nav("energie")},
		modul.Modul{Name: "podcasts", Titel: "Podcasts", Warum: modul.Fehlt, Grund: "Kein Audiobookshelf.", Nav: Nav("podcasts")})
	_, body := startPage(t, StartConfig{HA: hc, Module: l}, "family")
	g := section(t, body, "karte-bereiche")
	mustContain(t, g, `<a href="/kalender">`, `<a href="/energie">`)
	mustNotContain(t, g, `href="/podcasts"`, `href="/raeume"`, `href="/sprechen"`, `href="/hoeren-sehen"`) // nothing to hear or watch: no empty tile
	before(t, g, `href="/kalender"`, `href="/energie"`)
	before(t, body, `href="/sprechen"`, "karte-bereiche") // the microphone, in the head
	mustNotContain(t, body, "id=spuren")                  // behind the gear
	_, rad := zahnradPageAs(t, StartConfig{HA: hc, Module: l}, "anna", "family")
	mustContain(t, rad, "<h2 id=spuren>Gibt es hier noch nicht</h2>", `id="spur-podcasts"`)
}

// owner 2026-12-06: Jetzt is the app's — at most two hints, only while
// something wants attention, each with × (shown by its script), the rest
// waiting hidden; a pinned device's words first, as /napi's achtung. One
// test per viewer: the hints are the viewer's own things.
func TestStartJetzt(t *testing.T) {
	fake, hc := house(t)
	fake.Set("light.weg", "unavailable", map[string]any{"friendly_name": "Weg-Lampe"})
	fake.Set("binary_sensor.rauch", "on", map[string]any{"friendly_name": "Rauchmelder", "device_class": "battery"})
	fake.Set("lock.tuer", "unavailable", map[string]any{"friendly_name": "Haustür"})
	fake.Set("light.ok", "on", map[string]any{"friendly_name": "Gute Lampe"})
	cfg := StartConfig{HA: hc, Favorites: favorites(t, `{"anna": ["light.ok", "light.weg", "binary_sensor.rauch", "lock.tuer"], "ben": ["light.ok"], "carla": ["lock.tuer"]}`)}
	_, body := startPageAs(t, cfg, "anna", "family")
	j := section(t, body, "karte-jetzt")
	mustContain(t, j, `<li data-hinweis="geraet:light.weg" data-stand="nicht erreichbar"><a href="/raeume/light.weg">Weg-Lampe: nicht erreichbar</a>`,
		`data-hinweis="geraet:binary_sensor.rauch"`, `<li data-hinweis="geraet:lock.tuer" data-stand="nicht erreichbar" hidden>`,
		`<button type=button class=weg hidden aria-label="Ausblenden: Weg-Lampe: nicht erreichbar">×</button>`)
	mustNotContain(t, j, "Gute Lampe")
	mustContain(t, body, "homes.jetzt.")
	before(t, body, "karte-jetzt", "karte-deine-geraete")

	// another person: her things want nothing, no section
	_, body = startPageAs(t, cfg, "ben", "family")
	mustNotContain(t, body, "karte-jetzt", "Weg-Lampe")
	// an admin who is not the owner: her own door, not anna's lamp
	_, body = startPageAs(t, cfg, "carla", "family,admins")
	mustContain(t, section(t, body, "karte-jetzt"), "Haustür: nicht erreichbar")
	mustNotContain(t, body, "Weg-Lampe")
}

// homes ADR 0006's backup, the phone's: a part that came once and has been
// quiet for more than two days is a hint in Jetzt, leading to Meine Daten.
func TestStartJetztSaysAQuietBackup(t *testing.T) {
	now := startNow(t)
	data := t.TempDir()
	os.MkdirAll(filepath.Join(data, "sicherung", "anna"), 0o700)
	for q, at := range map[string]time.Time{"whatsapp": now.Add(-3*24*time.Hour - time.Hour), "signal": now.Add(-time.Hour)} {
		os.WriteFile(filepath.Join(data, "sicherung", "anna", q+".jsonl"), []byte(`{"pfad":"x.backup","groesse":2048,"zeit":"`+at.UTC().Format(time.RFC3339)+`"}`+"\n"), 0o600)
	}
	s := napi.NewSicherung(t.TempDir(), data)
	_, body := startPageAs(t, StartConfig{Sicherung: s}, "anna", "family")
	j := section(t, body, "karte-jetzt")
	mustContain(t, j, `<a href="/meine-daten">WhatsApp: zuletzt vor 3 Tagen gesichert</a>`)
	mustNotContain(t, j, "Signal")
	_, body = startPageAs(t, StartConfig{Sicherung: s}, "ben", "family")
	mustNotContain(t, body, "karte-jetzt")
}

// How long ago the backup was, the way the family says it.
func TestBackupWords(t *testing.T) {
	loc := berlin(t)
	now := startNow(t) // Wednesday 14.10.2026, 10:00
	for at, want := range map[time.Time]string{
		time.Date(2026, 10, 14, 3, 12, 0, 0, loc):  "von heute Nacht",
		time.Date(2026, 10, 14, 7, 0, 0, 0, loc):   "von heute Morgen",
		time.Date(2026, 10, 14, 11, 0, 0, 0, loc):  "von heute Vormittag", // a clock a little ahead is still today
		time.Date(2026, 10, 13, 21, 31, 0, 0, loc): "von gestern Abend",
		time.Date(2026, 10, 13, 15, 0, 0, 0, loc):  "von gestern Nachmittag",
		time.Date(2026, 10, 13, 12, 30, 0, 0, loc): "von gestern Mittag",
		time.Date(2026, 10, 13, 10, 0, 0, 0, loc):  "von gestern Vormittag",
		time.Date(2026, 10, 12, 23, 30, 0, 0, loc): "von vorgestern Nacht",
		time.Date(2026, 10, 12, 4, 59, 0, 0, loc):  "von vorgestern Nacht",
		time.Date(2026, 10, 12, 5, 0, 0, 0, loc):   "von vorgestern Morgen",
		time.Date(2026, 10, 10, 20, 0, 0, 0, loc):  "von Samstagabend",
		time.Date(2026, 10, 8, 18, 0, 0, 0, loc):   "von Donnerstagabend",
		time.Date(2026, 10, 7, 20, 0, 0, 0, loc):   "vom 7. Oktober",
		time.Date(2026, 10, 1, 20, 0, 0, 0, loc):   "vom 1. Oktober",
	} {
		if got := backupWords(at, now, loc); got != want {
			t.Errorf("%v: %q, want %q", at, got, want)
		}
	}
}

// haus#12, haus#33: a backend in trouble is said in one plain line where
// its rows would be — never a blank, never a 500, never its error or its
// name: the error goes to the log, not to the kitchen table.
func TestStartSaysPlainlyWhatDoesNotAnswer(t *testing.T) {
	fake, hc := house(t)
	fake.Set("light.flur", "on", map[string]any{"friendly_name": "Flur"})
	fake.Down(true)
	_, cal := calendar(t)
	cal.Password = "falsch"
	fav := favorites(t, `{"anna": ["light.flur"]}`)
	code, body := startPage(t, StartConfig{HA: hc, Calendar: cal, Favorites: fav, Laib: brokenLaib(t), Module: kalenderModule(t)}, "family")
	if code != 200 {
		t.Fatalf("status %d", code)
	}
	mustContain(t, body, "<h2 id=karte-deine-geraete>Deine Geräte</h2>", "Deine Favoriten sind gerade nicht zu sehen.")
	if got := tileLine(t, body, "/kalender"); got != "<small>antwortet gerade nicht</small>" {
		t.Errorf("Kalender's line: %q", got)
	}
	mustNotLeak(t, body, "Flur", "Laib", "favoriten.json", "Alles in Ordnung", "<form", host(hc.URL), host(cal.URL))
}

// What is not configured is not mentioned: no HA, no calendar — no
// sections, and no word about them.
func TestStartSaysNothingAboutWhatIsNotConfigured(t *testing.T) {
	code, body := startPage(t, StartConfig{Laib: fakeLaib(t, allGreen(t), nil), LaibURL: "https://laib.box.test"}, "")
	if code != 200 {
		t.Fatalf("status %d", code)
	}
	mustNotContain(t, body, "Alles in Ordnung", "karte-jetzt", "karte-deine-geraete", "wer-da", "/kalender", "/energie", "Licht", "Termin", "Erinnerung", "Notiz", "nicht konfiguriert", "HOMES_")
}

// haus#35, owner 2026-10-15, 2026-12-06: the box on Start is only what is
// wrong, in the family's words, where it belongs: a service the family
// uses down with nobody automatic on it, or the box wrong beyond one, is a
// hint in Jetzt (red: a person must act); the box mending it itself only
// leaves the claim neutral (yellow); the backup is the Meine Daten tile's
// line, orange while it is not done. The admin's words stay on /box.
func TestStartBoxOnStart(t *testing.T) {
	loc := berlin(t)
	immich := map[string]any{"name": "immich", "title": "Immich", "beschreibung": "Fotos"}
	paperless := map[string]any{"name": "paperless", "title": "Paperless", "beschreibung": "Dokumente"}
	row := func(s map[string]any, state string) map[string]any {
		r := map[string]any{"state": state}
		for k, v := range s {
			r[k] = v
		}
		return r
	}
	ok := []map[string]any{row(immich, "grün"), row(paperless, "grün")}
	down := []map[string]any{row(immich, "rot"), row(paperless, "rot"), {"name": "media", "title": "Jellyfin", "beschreibung": "Filme, Serien, Musik", "state": "gelb"}}
	for _, c := range []struct {
		name  string
		ready map[string]any
		rows  []map[string]any
		hint  string // in Jetzt; "": no section
		daten string // the Meine Daten tile's line
	}{
		{"all well", allGreen(t), ok, "", "<small>Gesichert von gestern Abend</small>"},
		{"two down, the box on it", allGreen(t), down, "", "<small>Gesichert von gestern Abend</small>"},
		{"down, nobody automatic", readyAt(t, time.Date(2026, 10, 13, 21, 31, 0, 0, loc), "aus"), down[:1],
			"<span>Gerade nicht erreichbar: Immich (Fotos). Wer die Box betreut, weiß Bescheid.</span>", "<small>Gesichert von gestern Abend</small>"},
		{"no backup for days", readyAt(t, time.Date(2026, 10, 10, 21, 0, 0, 0, loc), "läuft"), ok, "", "<small class=warn>Seit 3 Tagen nicht gesichert</small>"},
		{"never backed up", readyAt(t, time.Time{}, "fehlt"), ok, "", "<small class=warn>Noch nicht gesichert</small>"},
	} {
		cfg := StartConfig{Laib: fakeLaib(t, c.ready, c.rows)}
		_, body := startPage(t, cfg, "family")
		if c.hint == "" {
			mustNotContain(t, body, "karte-jetzt", "Gerade nicht erreichbar")
		} else {
			mustContain(t, section(t, body, "karte-jetzt"), c.hint)
		}
		if warn := strings.Contains(body, `class="kopf rad warn"`); warn != strings.Contains(c.daten, "warn") {
			t.Errorf("%s: the gear marked %t", c.name, warn)
		}
		if _, rad := zahnradPageAs(t, cfg, "anna", "family"); tileLine(t, rad, "/meine-daten") != c.daten {
			got := tileLine(t, rad, "/meine-daten")
			t.Errorf("%s: Meine Daten %q, want %q", c.name, got, c.daten)
		}
		mustNotContain(t, body, `class="achtung`, "Alles läuft", "Letzte Sicherung", "Operator", "Admin", "Letzte Änderung", "Rückgängig",
			"immich", "paperless", "Laib", "rot<", "grün")
	}
	// Laib not answering, or not configured: not a word to the family
	for _, l := range []*laib.Client{brokenLaib(t), nil} {
		code, body := startPage(t, StartConfig{Laib: l}, "")
		if code != 200 {
			t.Fatalf("status %d", code)
		}
		mustNotContain(t, body, "karte-jetzt", "Die Box", "gesichert", "connection refused", "500", "boom")
	}
}

// owner 2026-12-06: the admins' Box tile carries the box's red and yellow,
// the services' and the findings' as /box counts them („Box: 1 rot · 2
// gelb“ moved here), orange with a red one; it comes after the page with
// Für dich (StartBoxPath reads the findings, Start does not wait).
// An admin's Jetzt hint leads to /box, the family's leads nowhere and the
// family gets no Box line.
func TestStartBoxTileForAdmins(t *testing.T) {
	rows := []map[string]any{{"name": "immich", "title": "Immich", "state": "rot"}, {"name": "media", "state": "gelb"}, {"name": "paperless", "state": "grün"}}
	l := fakeLaibWith(t, readyAt(t, time.Date(2026, 10, 13, 21, 31, 0, 0, berlin(t)), "aus"), rows,
		map[string]string{"laib_befunde": `{"at":"2026-11-06T10:00:00Z","findings":[{"severity":"gelb","probe":"platte","detail":"fast voll"}]}`})
	cfg := StartConfig{Laib: l}
	_, body := startPageAs(t, cfg, "carla", "family,admins")
	_, rad := zahnradPageAs(t, cfg, "carla", "family,admins")
	if got := tileLine(t, rad, "/box"); got != "" {
		t.Errorf("Box's line before Laib's findings: %q", got)
	}
	mustContain(t, rad, `data-nachladen="/start/box?nur=box"`, "[data-kachel]", ">Nur für Admins</h2>")
	_, nur, _ := familyPageAs(t, Start, cfg, "GET", StartBoxPath+"?nur=box", "carla", "family,admins")
	if nur != `<span hidden data-kachel="/box" data-zeile="1 rot · 2 gelb" data-warn></span>` {
		t.Errorf("the gear's fetch: %q", nur)
	}
	mustContain(t, section(t, body, "karte-jetzt"), `<a href="/box">Gerade nicht erreichbar: Immich.`)
	mustContain(t, body, "[data-kachel]") // the script that marks the gear
	_, frag, _ := familyPageAs(t, Start, cfg, "GET", StartBoxPath, "carla", "family,admins")
	mustContain(t, frag, `<span hidden data-kachel="/box" data-zeile="1 rot · 2 gelb" data-warn></span>`)

	_, body = startPageAs(t, cfg, "ben", "family")
	mustNotContain(t, body, `href="/box"`, "1 rot")
	mustContain(t, section(t, body, "karte-jetzt"), "<span>Gerade nicht erreichbar: Immich.")
	_, frag, _ = familyPageAs(t, Start, cfg, "GET", StartBoxPath, "ben", "family")
	mustNotContain(t, frag, "data-kachel")
}

// haus#35: the family's pages switch Home Assistant things through
// /schalten; Start itself still takes no POST.
func TestStartDecidesNothing(t *testing.T) {
	rec := httptest.NewRecorder()
	Start(StartConfig{}).ServeHTTP(rec, httptest.NewRequest("POST", "/start", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /start → %d, want 405", rec.Code)
	}
}

// Admins find the Box page as a tile on Start; the family does not see it.
func TestStartLinksTheBoxForAdmins(t *testing.T) {
	_, body := zahnradPageAs(t, StartConfig{}, "anna", "admins,family")
	tileLine(t, body, "/box")
	_, body = zahnradPageAs(t, StartConfig{}, "anna", "family")
	mustNotContain(t, body, `href="/box"`, "href=/box")
}

// haus#12: "/" is Start; every other path Homes does not serve is a 404
// with the way to Start, in the house's frame, never a blank error and
// never Start pretending all is well. The path asked for is not repeated.
func TestOnlyTheRootLandsOnStart(t *testing.T) {
	code, _, hdr := familyPage(t, Elsewhere, StartConfig{}, "GET", "/", "family")
	if code != http.StatusFound || hdr.Get("Location") != "/start" {
		t.Fatalf("/ → %d %q, want 302 /start", code, hdr.Get("Location"))
	}
	for _, p := range []string{"/download", "/p/start", "/unbekannt", "/%3Cb%3Ex"} {
		code, body, hdr := familyPage(t, Elsewhere, StartConfig{}, "GET", p, "family")
		if code != http.StatusNotFound || hdr.Get("Location") != "" {
			t.Fatalf("%s → %d %q, want 404", p, code, hdr.Get("Location"))
		}
		mustContain(t, body, "<title>Nicht gefunden · Homes</title>", "<h1>Nicht gefunden</h1>", "<p>Diese Seite gibt es nicht.</p>",
			"<p><a href=/start>Zur Startseite</a></p>", "<nav class=zurueck")
		mustNotContain(t, body, "unbekannt", "download", "<b>x", "aria-current=page")
	}
}

// brokenLaib answers every call with a 500.
func brokenLaib(t *testing.T) *laib.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "500: boom", http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	return &laib.Client{URL: srv.URL, Token: "t"}
}

// haus#12: Box is the admins' page (laib DEKONSTRUKTION). Anyone else
// asking for /box or /box/… is sent to Start (303) — who sees the admin
// page, not a verdict on anything. Pairing from the phone is untouched.
func TestBoxIsForAdmins(t *testing.T) {
	store, _ := devices.Open(t.TempDir())
	box := Box(fakeLaib(t, allGreen(t), nil), "https://laib.box.test")
	geraete := Geraete(store, "https://homes.example", StartConfig{})
	for _, c := range []struct {
		h      http.HandlerFunc
		method string
		path   string
	}{{box, "GET", "/box"}, {box, "GET", "/box/inbox"}, {geraete, "GET", "/box/geraete"}} {
		for _, groups := range []string{"", "family", "administrators", "family,admins-light"} {
			req := httptest.NewRequest(c.method, c.path, strings.NewReader("name=Pixel"))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("Remote-User", "ben")
			if groups != "" {
				req.Header.Set("Remote-Groups", groups)
			}
			rec := httptest.NewRecorder()
			bewachtAdmin(c.h)(rec, req)
			if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/start" {
				t.Fatalf("%s %s as %q → %d %q, want 303 /start", c.method, c.path, groups, rec.Code, rec.Header().Get("Location"))
			}
		}
	}
	if ds := store.List(); len(ds) != 0 {
		t.Fatalf("a non-admin minted a device: %v", ds)
	}
	for _, c := range []struct {
		h    http.HandlerFunc
		path string
	}{{box, "/box"}, {geraete, "/box/geraete"}} {
		req := httptest.NewRequest("GET", c.path, nil)
		req.Header.Set("Remote-User", "anna")
		req.Header.Set("Remote-Groups", "family,admins")
		rec := httptest.NewRecorder()
		c.h.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("an admin on %s → %d", c.path, rec.Code)
		}
	}
	// the phone's own pairing path is for everyone
	req := httptest.NewRequest("GET", "/pair-device", nil)
	req.Header.Set("Remote-User", "ben")
	req.Header.Set("Remote-Groups", "family")
	rec := httptest.NewRecorder()
	PairDevice(store, StartConfig{}).ServeHTTP(rec, req)
	if rec.Code == http.StatusSeeOther || rec.Code == http.StatusFound {
		t.Fatalf("pairing redirected a family member: %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

// favorites is a favorites store holding content ("" for no file).
func favorites(t *testing.T, content string) *favoriten.Store {
	t.Helper()
	dir := t.TempDir()
	if content != "" {
		if err := os.WriteFile(filepath.Join(dir, favoriten.File), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return favoriten.Open(dir)
}

// The family reads Start on a phone: the page scales to the screen, a
// long name breaks inside its row, and what a finger taps is at least
// 40 px (the design guidelines: "could my mother use it?").
func TestStartFitsAPhone(t *testing.T) {
	fake, hc := house(t)
	fake.Set("light.lang", "on", map[string]any{"friendly_name": strings.Repeat("Wohnzimmerdeckenfluter", 3)})
	_, body := startPage(t, StartConfig{HA: hc}, "")
	mustContain(t, body, "width=device-width", cards.Style, "min-height:40px")
	mustNotContain(t, body, "<script>alert", "<table")
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// haus#173 (laib#856): one place is not „gesichert“ — the Meine Daten
// tile says „Nur hier im Haus“; red lists only what the family uses; a
// problem beyond one service is a hint without its detail; an incident
// being worked is the box's own, no hint.
func TestStartTellsTheTruthAboutTheBackup(t *testing.T) {
	page := func(ready map[string]any, rows []map[string]any) string {
		_, body := startPage(t, StartConfig{Laib: fakeLaib(t, ready, rows)}, "family")
		return body
	}
	ok := []map[string]any{{"name": "immich", "title": "Immich", "beschreibung": "Fotos", "state": "grün"}}
	red := []map[string]any{{"name": "immich", "title": "Immich", "beschreibung": "Fotos", "state": "rot"}}
	rad := func(ready map[string]any) string {
		cfg := StartConfig{Laib: fakeLaib(t, ready, ok)}
		startPage(t, cfg, "family") // keeps the status
		_, body := zahnradPageAs(t, cfg, "anna", "family")
		return body
	}
	nobody := func() map[string]any { r := allGreen(t); r["operator"] = "aus"; return r }

	one := allGreen(t)
	one["lastBackup"].(map[string]any)["repos"] = 1
	if got := tileLine(t, rad(one), "/meine-daten"); got != "<small>Nur hier im Haus gesichert</small>" {
		t.Errorf("one place: %q", got)
	}
	flag := allGreen(t)
	flag["lastBackup"].(map[string]any)["onlyOnDataDisk"] = true
	if got := tileLine(t, rad(flag), "/meine-daten"); got != "<small>Nur hier im Haus gesichert</small>" {
		t.Errorf("only on the data disk: %q", got)
	}

	// only the admins' services red: Start stays calm
	adminRed := []map[string]any{{"name": "llama", "title": "Sprachmodell", "state": "rot"}, {"name": "werkstatt", "state": "rot"}}
	mustNotContain(t, page(nobody(), adminRed), "Sprachmodell", "Gerade nicht erreichbar", "karte-jetzt")

	// a problem beyond one service
	prob := nobody()
	prob["problems"] = []any{map[string]any{"detail": "Datenträger fast voll"}}
	body := page(prob, ok)
	mustContain(t, section(t, body, "karte-jetzt"), "An der Box stimmt gerade etwas nicht.")
	mustNotContain(t, body, "Datenträger")

	// the Operator works an incident: it is on it, no hint
	inc := nobody()
	inc["operatorWork"] = map[string]any{"incident": "immich rot"}
	mustNotContain(t, page(inc, red), "karte-jetzt", "Gerade nicht erreichbar")
	mustContain(t, page(nobody(), red), "Gerade nicht erreichbar: Immich (Fotos).")
}
