package pages

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/plaetze"
)

// etagenHaus is a house with floors in HA's order Obergeschoss,
// Erdgeschoss, Keller: Flur and Küche downstairs (Robert lives in the
// Flur), Bad and Kinderzimmer upstairs, nothing in the Keller. The kitchen
// lamp was placed before floors (its place names none), the bathroom lamp
// on the Obergeschoss; the hall lamp is not placed.
func etagenHaus(t *testing.T) (*hafake.HA, StartConfig, *plaetze.Store) {
	t.Helper()
	fake, hc := house(t)
	fake.ApplyCalls(true)
	fake.SetRegistries([]map[string]any{{"area_id": "flur", "name": "Flur", "floor_id": "eg"}, {"area_id": "kueche", "name": "Küche", "floor_id": "eg"},
		{"area_id": "bad", "name": "Bad", "floor_id": "og"}, {"area_id": "kinderzimmer", "name": "Kinderzimmer", "floor_id": "og"}}, nil,
		[]map[string]any{{"entity_id": "light.kueche", "area_id": "kueche"}, {"entity_id": "light.flur", "area_id": "flur"}, {"entity_id": "light.bad", "area_id": "bad"}})
	fake.SetFloors([]map[string]any{{"floor_id": "og", "name": "Obergeschoss", "level": 1}, {"floor_id": "eg", "name": "Erdgeschoss", "level": 0}, {"floor_id": "keller", "name": "Keller", "level": -1}})
	fake.AddDeebot("flur", time.Date(2026, 10, 13, 14, 0, 0, 0, berlin(t)))
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küchenlicht"})
	fake.Set("light.flur", "off", map[string]any{"friendly_name": "Flurlicht"})
	fake.Set("light.bad", "off", map[string]any{"friendly_name": "Badlicht"})
	store := plaetze.Open(t.TempDir())
	for id, e := range map[string]string{"light.kueche": "", "light.bad": "og"} {
		if err := store.Setze(id, plaetze.Platz{X: 0.5, Y: 0.5, Karte: karteID, Etage: e}); err != nil {
			t.Fatal(err)
		}
	}
	return fake, StartConfig{HA: hc, Plaetze: store}, store
}

// The floors on top as chips in HA's order, Robert's own floor shown
// first: its map, its devices (the lamp placed before floors among them),
// its rooms to tap; not the Obergeschoss' lamp or rooms. The same for
// every viewer; the floors of the maps are an admin's (the owner, an admin
// who is not the owner), never another person's.
func TestHauskarteEtagenPerViewer(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustContain(t, body, `<nav class="chips etagen" aria-label="Etagen"><a class=chip href="/hauskarte?etage=og">Obergeschoss</a><a class=chip href="/hauskarte?etage=eg" aria-current=page>Erdgeschoss</a><a class=chip href="/hauskarte?etage=keller">Keller</a></nav>`,
			`data-karte="`+karteID+`" data-etage="eg"`, `data-seite="/raeume/light.kueche"`, `<h2>Räume auf dieser Etage</h2>`,
			`<a class=chip href="/raeume#karte-flur">Flur</a>`, `<a class=chip href="/raeume#karte-kueche">Küche</a>`)
		mustNotContain(t, body, `data-seite="/raeume/light.bad"`, `>Bad</a>`, "Kinderzimmer", "noch keine Karte")
		before(t, body, "<h1>", `class="chips etagen"`)
		before(t, body, `class="chips etagen"`, "<figure")
		if v.admin {
			mustContain(t, abschnitt(t, body, "etagen"), `<h2>Karte dieser Etage</h2>`, `<input type=hidden name=tun value="etagen">`, `<input type=hidden name=auf value="eg">`,
				`<input type=radio name=karte value="422199614" required checked><img src="/raeume/`+robert+`/karte`, `<b>Karte ohne Namen <small>422199614</small></b><small>gerade geladen</small></label>`)
			mustNotContain(t, body, "<select name=\"k.", "liegt auf")
			mustNotContain(t, body, "Etagen in Home Assistant anlegen")
			before(t, body, "<figure", "<h2>Karte dieser Etage</h2>") // right under the map (owner 2026-12-16: „ich kann nicht sagen wohin eine Karte gehört“)
			before(t, body, "<h2>Karte dieser Etage</h2>", "<h2>Räume auf dieser Etage</h2>")
		} else {
			mustNotContain(t, body, "id=etagen", "Karte dieser Etage", "name=karte")
		}
	}
}

// A floor without a map says so plainly and still lists its rooms; one
// without rooms says that; „nur diesen Raum saugen“ and the map are not
// there. Robert's mapping offers only his floor's rooms.
func TestHauskarteEtageOhneKarte(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"anna", "family"}, {"ben", "admins"}} {
		_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=og", v.user, v.groups)
		mustContain(t, og, `<a class=chip href="/hauskarte?etage=og" aria-current=page>Obergeschoss</a>`,
			`<p class=k role=status>Für diese Etage gibt es noch keine Karte. Lass Robert dort einmal saugen.</p>`,
			`<a class=chip href="/raeume#karte-bad">Bad</a>`, `<a class=chip href="/raeume#karte-kinderzimmer">Kinderzimmer</a>`)
		mustNotContain(t, og, "<figure", "Nur einen Raum saugen", "id=zuordnen", "id=karte-loeschen", `>Küche</a>`)
		_, keller, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=keller", v.user, v.groups)
		mustContain(t, keller, "Für diese Etage gibt es noch keine Karte.", "Auf dieser Etage ist in Home Assistant noch kein Raum.")
	}
	_, eg, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "mdopp", "family,admins")
	zuordnen := abschnitt(t, eg, "zuordnen")
	mustContain(t, zuordnen, `<option value="flur">Flur</option>`, `<option value="kueche">Küche</option>`)
	mustNotContain(t, zuordnen, `value="bad"`, `value="kinderzimmer"`)
	_, fremd, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=dach", "anna", "family")
	mustContain(t, fremd, `href="/hauskarte?etage=eg" aria-current=page`) // a floor HA does not have: Robert's own
}

// An admin puts the map on the Obergeschoss: then it is shown there with
// that floor's devices and rooms, first; the Erdgeschoss has no map now.
// A second map on the Keller, not loaded: the Keller says Robert has
// another floor's map loaded. Another person, a floor or a map HA does
// not have: refused, nothing stored.
func TestHauskarteEtagenZuordnen(t *testing.T) {
	fake, cfg, store := etagenHaus(t)
	fake.Set("select."+hafake.Deebot+"_aktive_karte", "422199614", map[string]any{"options": []any{"422199614", "Keller"}})
	admin := map[string]string{"Remote-Groups": "family,admins", "X-Homes-Skript": "1"}
	for _, c := range []struct {
		form   url.Values
		user   string
		hdr    map[string]string
		code   int
		saying string
	}{
		{url.Values{"tun": {"etagen"}, "geraet": {robert}, "karte": {"422199614"}, "auf": {"og"}}, "anna", map[string]string{"Remote-Groups": "family"}, http.StatusForbidden, "ein Admin"},
		{url.Values{"tun": {"etagen"}, "geraet": {robert}, "karte": {"422199614"}, "auf": {"dach"}}, "mdopp", admin, http.StatusConflict, "Lade die Seite neu"},
		{url.Values{"tun": {"etagen"}, "geraet": {robert}, "karte": {"999"}, "auf": {"og"}}, "mdopp", admin, http.StatusConflict, "Lade die Seite neu"},
		{url.Values{"tun": {"etagen"}, "geraet": {"vacuum.anderer"}, "karte": {"422199614"}, "auf": {"og"}}, "mdopp", admin, http.StatusConflict, "Lade die Seite neu"},
	} {
		rec := post(t, Hauskarte(cfg), HauskartePath, c.form, c.user, c.hdr)
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.saying) {
			t.Errorf("%v as %s: %d %q", c.form, c.user, rec.Code, rec.Body)
		}
	}
	if m, _ := store.Etagen(robert); len(m) != 0 {
		t.Fatalf("a refused choice was stored: %v", m)
	}
	post(t, Hauskarte(cfg), HauskartePath+"?etage=keller", url.Values{"tun": {"etagen"}, "geraet": {robert}, "karte": {"Keller"}, "auf": {"keller"}}, "ben", map[string]string{"Remote-Groups": "admins"})
	rec := post(t, Hauskarte(cfg), HauskartePath+"?etage=eg", url.Values{"tun": {"etagen"}, "geraet": {robert}, "karte": {"422199614"}, "auf": {"og"}}, "ben", map[string]string{"Remote-Groups": "admins"})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath+"?etage=eg&etagen-gespeichert="+url.QueryEscape(robert)+"#etagen" {
		t.Fatalf("saved: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	if m, _ := store.Etagen(robert); m["422199614"] != "og" || m["Keller"] != "keller" {
		t.Errorf("stored %v", m)
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	mustContain(t, body, `href="/hauskarte?etage=og" aria-current=page`, `data-etage="og"`, `data-seite="/raeume/light.bad"`, `>Bad</a>`)
	mustNotContain(t, body, `data-seite="/raeume/light.kueche"`)
	_, eg, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&etagen-gespeichert="+robert, "ben", "admins")
	mustContain(t, eg, "Für diese Etage gibt es noch keine Karte.")
	mustContain(t, abschnitt(t, eg, "etagen"), `<small>gerade geladen</small><small>liegt auf Obergeschoss</small>`, `<b>Karte „Keller“</b><small>noch kein Bild – Homes sieht sie, sobald Robert sie lädt</small><small>liegt auf Keller</small>`, "Gespeichert.")
	_, keller, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=keller", "anna", "family")
	mustContain(t, keller, "Robert hat gerade die Karte einer anderen Etage geladen. Die Karte dieser Etage zeigt er, sobald er wieder hier saugt.")
	mustNotContain(t, keller, "noch keine Karte", "<figure")
}

// Placing on a floor: the place keeps it; a floor HA does not have is
// refused. The tray offers only the floor's devices (and those without a
// room), and Fertig leads back to the floor.
func TestHauskarteEtagenPlatzieren(t *testing.T) {
	_, cfg, store := etagenHaus(t)
	hdr := map[string]string{"Remote-Groups": "family,admins", "X-Homes-Skript": "1"}
	form := url.Values{"tun": {"platz"}, "geraet": {"light.flur"}, "x": {"0.4"}, "y": {"0.6"}, "karte": {karteID}, "etage": {"eg"}}
	if rec := post(t, Hauskarte(cfg), HauskartePath, form, "mdopp", hdr); rec.Code != http.StatusNoContent {
		t.Fatalf("placed: %d %s", rec.Code, rec.Body)
	}
	if ps, _ := store.Auf(karteID, "eg", false); ps["light.flur"].X != 0.4 {
		t.Errorf("on the Erdgeschoss: %v", ps)
	}
	form.Set("etage", "dach")
	if rec := post(t, Hauskarte(cfg), HauskartePath, form, "mdopp", hdr); rec.Code != http.StatusBadRequest {
		t.Errorf("a floor HA does not have: %d", rec.Code)
	}
	store.Weg("light.flur")
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&etage=eg", "mdopp", "family,admins")
	mustContain(t, body, `data-etage="eg"`, `<button type=button class=ablage-ding data-platz="light.flur"`, `<a class=knopf href="/hauskarte?etage=eg">Fertig</a>`, "etage:f.dataset.etage")
	mustNotContain(t, body, `data-platz="light.bad"`)
	_, start, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "mdopp", "family,admins")
	mustContain(t, start, `<a href="/hauskarte?ordnen=1&amp;etage=eg">Geräte platzieren</a>`)
}

// Without floors in HA the page is one floor as before: no chips, no
// floor's rooms; an admin reads how to make floors in HA, with the link
// when Homes knows HA's address; another person reads nothing of it.
func TestHauskarteOhneEtagen(t *testing.T) {
	_, cfg, _ := geraeteHaus(t)
	cfg.HAPublicURL = "https://ha.example.org/"
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustContain(t, body, `data-etage=""`, `data-seite="/raeume/light.kueche"`)
		mustNotContain(t, body, `class="chips etagen"`, "id=etage-raeume", "noch keine Karte")
		if v.admin {
			mustContain(t, abschnitt(t, body, "etagen"), "Hat das Haus mehrere Etagen? Leg sie in Home Assistant an",
				`<a href="https://ha.example.org/config/areas/dashboard">Etagen in Home Assistant anlegen</a>`)
			mustNotContain(t, body, "tun value=etagen")
		} else {
			mustNotContain(t, body, "id=etagen", "mehrere Etagen")
		}
	}
	cfg.HAPublicURL = ""
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "mdopp", "family,admins")
	mustContain(t, body, "Hat das Haus mehrere Etagen?")
	mustNotContain(t, body, "Etagen in Home Assistant anlegen")
}

// Deleting the loaded map takes off the places of its floor only.
func TestKarteLoeschenEtage(t *testing.T) {
	_, cfg, store := etagenHaus(t)
	rec := post(t, Hauskarte(cfg), HauskartePath, loeschForm("422199614"), "mdopp", map[string]string{"Remote-Groups": "family,admins"})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("deleted: %d %s", rec.Code, rec.Body)
	}
	if ps, _ := store.Auf(karteID, "eg", true); len(ps) != 0 {
		t.Errorf("left on the Erdgeschoss: %v", ps)
	}
	if ps, _ := store.Auf(karteID, "og", false); len(ps) != 1 {
		t.Errorf("the Obergeschoss' places went too: %v", ps)
	}
}

// boxKarten is Robert as the owner saw him (2026-12-19: „Das ist etwas
// verwirrend“): floors 1 OG, Erdgeschoss, Keller; four maps, the one
// without a name loaded and on the 1 OG, „1.OG“ on the Erdgeschoss by
// mistake, „Erdgeschoss“ with a picture Homes kept; a fifth map, on the
// Keller, Robert no longer reports.
func boxKarten(t *testing.T) (*hafake.HA, StartConfig, *plaetze.Store) {
	t.Helper()
	fake, cfg, store := etagenHaus(t)
	fake.SetFloors([]map[string]any{{"floor_id": "1_og", "name": "1 OG", "level": 1}, {"floor_id": "eg", "name": "Erdgeschoss", "level": 0}, {"floor_id": "keller", "name": "Keller", "level": -1}})
	fake.Set(selectID, zweite, map[string]any{"friendly_name": "Robert Aktive Karte", "options": []any{"1.OG", "Erdgeschoss", zweite, erste}})
	for k, f := range map[string]string{"1.OG": "eg", zweite: "1_og", "1614473801": "keller", erste: "eg", "Erdgeschoss": "eg"} {
		if err := store.SetzeEtage(robert, k, f); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.KarteBewahren(robert, "Erdgeschoss", []byte(buero), "image/svg+xml", time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	return fake, cfg, store
}

// „Karte dieser Etage“ (owner 2026-12-19: „Warum sortiere ich alle Ebenen
// ein wo ich doch angeblich gerade auf einer Ebene bin?“): Robert's maps
// as tiles for this floor alone, the one its name says first, the one the
// floor truly shows chosen; each with its picture and when Homes saw it,
// or that it has none yet; a number for a name reads „Karte ohne Namen“;
// a map on another floor or a name saying another floor says so; with
// several on the floor, which it shows. No list of every floor. An
// admin's (the owner, an admin who is not the owner), never another person's.
func TestHauskarteKarteDieserEtagePerViewer(t *testing.T) {
	_, cfg, _ := boxKarten(t)
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		_, eg, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", v.user, v.groups)
		mustContain(t, eg, `<figure class="hauskarte bewahrt"><img src="/raeume/`+robert+`/karte?karte=Erdgeschoss&amp;s=`) // what the line says the floor shows
		if !v.admin {
			mustNotContain(t, eg, "id=etagen", "Karte ohne Namen", "name=karte", "nicht mehr", "Vergessen", "ohne Etage")
			continue
		}
		etagen := abschnitt(t, eg, "etagen")
		mustContain(t, etagen, `<h2>Karte dieser Etage</h2>`, `<input type=hidden name=auf value="eg">`,
			`<p class=k>3 Karten liegen auf dieser Etage, sie zeigt Karte „Erdgeschoss“. Nimm die richtige, dann liegt nur sie hier.</p>`,
			`<div class=kacheln><label class=kachel><input type=radio name=karte value="Erdgeschoss" required checked><img src="/raeume/`+robert+`/karte?karte=Erdgeschoss&amp;s=`,
			`<b>Karte „Erdgeschoss“</b><small>zuletzt gesehen 15.12.2026</small></label>`,
			`<input type=radio name=karte value="1.OG" required><b>Karte „1.OG“</b><small>noch kein Bild – Homes sieht sie, sobald Robert sie lädt</small><small>der Name sagt 1 OG</small></label>`,
			`<input type=radio name=karte value="`+zweite+`" required><img src="/raeume/`+robert+`/karte?v=`,
			`<b>Karte ohne Namen <small>`+zweite+`</small></b><small>gerade geladen</small><small>liegt auf 1 OG</small></label>`,
			`<b>Karte ohne Namen <small>`+erste+`</small></b><small>noch kein Bild`, `>Als Karte dieser Etage nehmen</button>`)
		before(t, etagen, `value="Erdgeschoss"`, `value="1.OG"`)
		mustNotContain(t, eg, "Karte „"+zweite, "Karte „"+erste, "<select name=\"k.", "nicht mehr", "Vergessen", "1614473801", "ohne Etage")
		_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=1_og", v.user, v.groups)
		etagen = abschnitt(t, og, "etagen")
		mustContain(t, etagen, `<input type=radio name=karte value="`+zweite+`" required checked>`, `<b>Karte „1.OG“</b><small>noch kein Bild – Homes sieht sie, sobald Robert sie lädt</small><small>liegt auf Erdgeschoss</small></label>`)
		before(t, etagen, `value="1.OG"`, `value="`+zweite+`"`) // its name says this floor
		mustNotContain(t, etagen, "liegen auf dieser Etage", "der Name sagt", "nicht mehr")
	}
}

// Without a picture of any of a floor's maps, the line says it shows none.
func TestHauskarteGleicheEtageOhneBild(t *testing.T) {
	_, cfg, store := boxKarten(t)
	if err := store.KarteWeg(robert, "Erdgeschoss"); err != nil {
		t.Fatal(err)
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "mdopp", "family,admins")
	mustContain(t, abschnitt(t, body, "etagen"), "3 Karten liegen auf dieser Etage, sie zeigt keine: Homes hat noch kein Bild davon. Nimm die richtige, dann liegt nur sie hier.")
	mustNotContain(t, body, "<figure")
}

// A map the admin takes is the floor's alone: it moves here from another
// floor, the floor's other maps leave it and are asked about on top, as
// tiles, on no floor now. Another person, a map or floor HA does not
// have: refused, nothing changed.
func TestHauskarteKarteNehmen(t *testing.T) {
	_, cfg, store := boxKarten(t)
	admin := map[string]string{"Remote-Groups": "admins"}
	nimm := func(karte, auf, user string, hdr map[string]string) int {
		return post(t, Hauskarte(cfg), HauskartePath+"?etage="+auf, url.Values{"tun": {"etagen"}, "geraet": {robert}, "karte": {karte}, "auf": {auf}}, user, hdr).Code
	}
	if c := nimm("1.OG", "1_og", "anna", map[string]string{"Remote-Groups": "family"}); c != http.StatusForbidden {
		t.Errorf("another person: %d", c)
	}
	if c := nimm("2.OG", "1_og", "ben", admin); c != http.StatusConflict {
		t.Errorf("a map Robert does not have: %d", c)
	}
	if c := nimm("1.OG", "dach", "ben", admin); c != http.StatusConflict {
		t.Errorf("a floor HA does not have: %d", c)
	}
	if m, _ := store.Etagen(robert); m["1.OG"] != "eg" || m[zweite] != "1_og" {
		t.Fatalf("a refused choice changed: %v", m)
	}
	if c := nimm("1.OG", "1_og", "ben", admin); c != http.StatusSeeOther {
		t.Fatalf("taken: %d", c)
	}
	m, _ := store.Etagen(robert)
	if _, da := m[zweite]; da || m["1.OG"] != "1_og" || m["Erdgeschoss"] != "eg" || m[erste] != "eg" || m["1614473801"] != "keller" {
		t.Errorf("stored: %v", m)
	}
	_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=1_og", "mdopp", "family,admins")
	mustContain(t, og, `<section class="karte neue-karte"><p><b>Robert hat 1 Karte ohne Etage. Ist eine davon die Karte von 1 OG? Dann tipp sie an.</b></p><form`,
		`<input type=radio name=karte value="`+zweite+`" required><img`, `<input type=radio name=karte value="1.OG" required checked>`)
	before(t, og, `<section class="karte neue-karte">`, "<h2>Karte dieser Etage</h2>")
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=1_og", "anna", "family")
	mustNotContain(t, anna, "ohne Etage", "name=karte")
}

// A map without a floor whose name says this one is chosen, in the
// question on top and in the list, while the floor shows none; nothing is
// stored before the tap. „1.OG“ ≈ „1 OG“ ≈ 1_og.
func TestHauskarteNameWaehltEtage(t *testing.T) {
	fake, cfg, store := boxKarten(t)
	fake.Set(selectID, zweite, map[string]any{"friendly_name": "Robert Aktive Karte", "options": []any{"1.OG", "Erdgeschoss", zweite, erste, "keller"}})
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=keller", "mdopp", "family,admins")
	mustContain(t, body, `Robert hat 1 Karte ohne Etage. Ist eine davon die Karte von Keller? Dann tipp sie an.`)
	mustContain(t, abschnitt(t, body, "etagen"), `<div class=kacheln><label class=kachel><input type=radio name=karte value="keller" required checked>`)
	if m, _ := store.Etagen(robert); m["keller"] != "" {
		t.Errorf("stored before the tap: %v", m)
	}
	for _, c := range []struct{ name, etage string }{{"1.og", "1_og"}, {"1 OG", "1_og"}, {"1_OG", "1_og"}, {"keller", "keller"}, {"Erd-geschoss", "eg"}, {"2.OG", ""}, {"", ""}} {
		if got := (etagenBlick{reg: ha.Registry{Floors: []ha.Floor{{ID: "1_og", Name: "1 OG"}, {ID: "eg", Name: "Erdgeschoss"}, {ID: "keller"}}}}).namensEtage(c.name); got != c.etage {
			t.Errorf("%q says %q, not %q", c.name, got, c.etage)
		}
	}
}

// The map Robert no longer reports is said on the floor it pointed at
// alone, with Vergessen; that takes it out of etagen.json, the others
// stay; again it changes nothing; on another floor it forgets nothing;
// another person is refused.
func TestHauskarteKartenVergessen(t *testing.T) {
	_, cfg, store := boxKarten(t)
	_, keller, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=keller", "ben", "admins")
	mustContain(t, abschnitt(t, keller, "etagen"), `<input type=hidden name=auf value="keller"><input type=hidden name=vergessen value="1"><span class=k>Robert kennt 1 Karte dieser Etage nicht mehr.</span><button data-laeuft="Vergisst …">Vergessen</button>`)
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=keller", "anna", "family")
	mustNotContain(t, anna, "nicht mehr", "Vergessen")
	vergiss := func(auf, user string, hdr map[string]string) int {
		return post(t, Hauskarte(cfg), HauskartePath+"?etage="+auf, url.Values{"tun": {"etagen"}, "geraet": {robert}, "auf": {auf}, "vergessen": {"1"}}, user, hdr).Code
	}
	if c := vergiss("keller", "anna", map[string]string{"Remote-Groups": "family"}); c != http.StatusForbidden {
		t.Errorf("another person: %d", c)
	}
	if c := vergiss("eg", "ben", map[string]string{"Remote-Groups": "admins"}); c != http.StatusSeeOther {
		t.Errorf("another floor: %d", c)
	}
	if m, _ := store.Etagen(robert); m["1614473801"] != "keller" || len(m) != 5 {
		t.Fatalf("forgotten from elsewhere: %v", m)
	}
	for range 2 {
		if c := vergiss("keller", "ben", map[string]string{"Remote-Groups": "admins"}); c != http.StatusSeeOther {
			t.Fatalf("forgotten: %d", c)
		}
		m, _ := store.Etagen(robert)
		if _, da := m["1614473801"]; da || len(m) != 4 || m["1.OG"] != "eg" || m[zweite] != "1_og" {
			t.Errorf("stored after Vergessen: %v", m)
		}
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=keller&etagen-gespeichert="+robert, "mdopp", "family,admins")
	mustContain(t, abschnitt(t, body, "etagen"), "Gespeichert.")
	mustNotContain(t, body, "nicht mehr", "Vergessen")
}
