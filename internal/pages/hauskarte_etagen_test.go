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
// every viewer; an admin (the owner, an admin who is not the owner) has
// the card with the next step under it and the way to the whole setup,
// where the floor's map is chosen; never another person.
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
			mustContain(t, abschnitt(t, body, "einrichten"), `<h2>Einrichten: noch 3 Schritte</h2><p><b>Grundriss hinzufügen</b></p>`, `<a href="/hauskarte?etage=eg&amp;nach=grundriss#einrichten">Später</a>`)
			mustContain(t, body, `<a href="/hauskarte?einrichten=1&amp;etage=eg">Einrichtung ansehen</a>`)
			mustNotContain(t, body, "id=etagen", "id=zuordnen", "id=grundriss", "id=raumfotos", "id=karte-loeschen", "Karte dieser Etage", "Etagen in Home Assistant anlegen")
			before(t, body, "<h2>Räume auf dieser Etage</h2>", "id=einrichten")
			_, setup, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1", v.user, v.groups)
			mustContain(t, abschnitt(t, setup, "etagen"), `<h2>Karte dieser Etage</h2>`, `<input type=hidden name=tun value="etagen">`, `<input type=hidden name=auf value="eg"><input type=hidden name=einrichten value="1">`,
				`<input type=radio name=karte value="422199614" required checked><img src="/raeume/`+robert+`/karte`, `<b>Karte ohne Namen <small>422199614</small></b><small>gerade geladen</small></label>`)
			mustNotContain(t, setup, "liegt auf", "Etagen in Home Assistant anlegen", "<figure")
		} else {
			mustNotContain(t, body, "id=etagen", "Karte dieser Etage", "name=karte", "id=einrichten", "Einrichtung ansehen")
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
	_, eg, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg", "mdopp", "family,admins")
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
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath+"?etage=eg&etagen-gespeichert="+url.QueryEscape(robert)+"#einrichten" {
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
	mustContain(t, abschnitt(t, eg, "einrichten"), `<p class=k role=status>Gespeichert.</p>`)
	_, eg, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg&etagen-gespeichert="+robert, "ben", "admins")
	mustContain(t, abschnitt(t, eg, "etagen"), `<small>gerade geladen</small><small>liegt auf Obergeschoss</small>`, `<b>Karte „Keller“</b><small>noch kein Bild – Homes sieht sie, sobald Robert sie lädt</small><small>liegt auf Keller</small>`, "Gespeichert.")
	rec = post(t, Hauskarte(cfg), HauskartePath+"?etage=eg", url.Values{"tun": {"etagen"}, "geraet": {robert}, "karte": {"Keller"}, "auf": {"keller"}, "einrichten": {"1"}}, "ben", map[string]string{"Remote-Groups": "admins"})
	if rec.Header().Get("Location") != HauskartePath+"?einrichten=1&etage=eg&etagen-gespeichert="+url.QueryEscape(robert)+"#etagen" {
		t.Errorf("from the setup, back to it: %s", rec.Header().Get("Location"))
	}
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
	_, start, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg", "mdopp", "family,admins")
	mustContain(t, start, `<a class=knopf href="/hauskarte?ordnen=1&amp;etage=eg">Geräte platzieren</a>`)
}

// Without floors in HA the page is one floor as before: no chips, no
// floor's rooms; an admin reads in the setup how to make floors in HA,
// with the link when Homes knows HA's address; another person reads
// nothing of it.
func TestHauskarteOhneEtagen(t *testing.T) {
	_, cfg, _ := geraeteHaus(t)
	cfg.HAPublicURL = "https://ha.example.org/"
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustContain(t, body, `data-etage=""`, `data-seite="/raeume/light.kueche"`)
		mustNotContain(t, body, `class="chips etagen"`, "id=etage-raeume", "noch keine Karte", "mehrere Etagen")
		_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1", v.user, v.groups)
		if v.admin {
			mustContain(t, abschnitt(t, body, "etagen"), "Hat das Haus mehrere Etagen? Leg sie in Home Assistant an",
				`<a href="https://ha.example.org/config/areas/dashboard">Etagen in Home Assistant anlegen</a>`)
			mustNotContain(t, body, "tun value=etagen")
		} else {
			mustNotContain(t, body, "id=etagen", "mehrere Etagen")
		}
	}
	cfg.HAPublicURL = ""
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1", "mdopp", "family,admins")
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

// The box as the owner saw it (2026-12-19), set right by the first view,
// whoever's: „1.OG“ moves from the Erdgeschoss to 1 OG by its name, the
// others stay, the map Robert no longer reports is noted, all logged
// once. An admin (the owner, an admin who is not the owner) reads one
// quiet line on every floor, with „ändern“ to that floor's setup; another
// person none. The floors show the same for everyone.
func TestHauskarteKartenSelbstPerViewer(t *testing.T) {
	_, cfg, store := boxKarten(t)
	jetzt := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	cfg.Now = func() time.Time { return jetzt }
	logs := logZeilen(t)
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "anna", "family")
	m, _ := store.Etagen(robert)
	st, _ := store.Staende(robert)
	if m["1.OG"] != "1_og" || m["Erdgeschoss"] != "eg" || m[erste] != "eg" || m[zweite] != "1_og" || m["1614473801"] != "keller" ||
		st["1.OG"].Etage != "1_og" || !st["1.OG"].Am.Equal(jetzt) || !st["1614473801"].Fehlt.Equal(jetzt) || len(st) != 2 {
		t.Fatalf("set right: %v %v", m, st)
	}
	if l := logs(); !strings.Contains(l, `map "1.OG" put on floor "1_og" by itself (was "eg")`) {
		t.Errorf("not logged: %s", l)
	}
	mustContain(t, anna, `<figure class="hauskarte bewahrt"><img src="/raeume/`+robert+`/karte?karte=Erdgeschoss&amp;s=`)
	mustNotContain(t, anna, "liegt jetzt auf", "id=einrichten")
	familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	if l := logs(); strings.Contains(l, "by itself") {
		t.Errorf("decided twice: %s", l)
	}
	zeile := `<p class="k selbst">Karte „1.OG“ liegt jetzt auf 1 OG – <a href="/hauskarte?einrichten=1&amp;etage=1_og#etagen">ändern</a></p>`
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		for _, etage := range []string{"eg", "1_og", "keller"} {
			_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage="+etage, v.user, v.groups)
			mustContain(t, abschnitt(t, body, "einrichten"), zeile)
		}
		_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=1_og", v.user, v.groups)
		etagen := abschnitt(t, og, "etagen")
		mustContain(t, etagen, `<p class=k>2 Karten liegen auf dieser Etage, sie zeigt Karte ohne Namen `+zweite+`. Nimm die richtige, dann liegt nur sie hier.</p>`,
			`<input type=radio name=karte value="`+zweite+`" required checked>`, `<b>Karte „1.OG“</b><small>noch kein Bild – Homes sieht sie, sobald Robert sie lädt</small></label>`,
			`<b>Karte „Erdgeschoss“</b><small>zuletzt gesehen 15.12.2026</small><small>liegt auf Erdgeschoss</small></label>`)
		mustNotContain(t, og, "der Name sagt", "Vergessen", "nicht mehr", "1614473801")
	}
	jetzt = jetzt.Add(plaetze.Vergessen)
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "mdopp", "family,admins")
	mustNotContain(t, body, "liegt jetzt auf") // news for two weeks, not for ever
}

// A map an admin put elsewhere stays there: Homes decides a map once. A
// map whose name says a floor and that is on none goes there by itself;
// „1.OG“ ≈ „1 OG“ ≈ 1_og, „EG“ ≈ Erdgeschoss, „KG“ ≈ Keller.
func TestHauskarteNameSagtEtage(t *testing.T) {
	fake, cfg, store := boxKarten(t)
	familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	if rec := post(t, Hauskarte(cfg), HauskartePath+"?etage=keller", url.Values{"tun": {"etagen"}, "geraet": {robert}, "karte": {"1.OG"}, "auf": {"keller"}, "einrichten": {"1"}}, "ben", map[string]string{"Remote-Groups": "admins"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("taken: %d %s", rec.Code, rec.Body)
	}
	fake.Set(selectID, zweite, map[string]any{"friendly_name": "Robert Aktive Karte", "options": []any{"1.OG", "Erdgeschoss", zweite, erste, "KG"}})
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=keller", "mdopp", "family,admins")
	if m, _ := store.Etagen(robert); m["1.OG"] != "keller" || m["KG"] != "keller" || m["1614473801"] != "" {
		t.Errorf("stored: %v", m)
	}
	mustContain(t, body, `Karte „KG“ liegt jetzt auf Keller`)
	mustNotContain(t, body, "Karte „1.OG“ liegt jetzt auf") // the admin moved it since
	for _, c := range []struct{ name, etage string }{{"1.og", "1_og"}, {"1 OG", "1_og"}, {"1_OG", "1_og"}, {"keller", "keller"}, {"KG", "keller"}, {"Kellergeschoss", "keller"},
		{"Erd-geschoss", "eg"}, {"EG", "eg"}, {"eg", "eg"}, {"2.OG", ""}, {"", ""}} {
		if got := (etagenBlick{reg: ha.Registry{Floors: []ha.Floor{{ID: "1_og", Name: "1 OG"}, {ID: "eg", Name: "Erdgeschoss"}, {ID: "keller"}}}}).namensEtage(c.name); got != c.etage {
			t.Errorf("%q says %q, not %q", c.name, got, c.etage)
		}
	}
}

// A map Robert no longer reports leaves its floor by itself after two
// weeks, not a day before, logged; the floor then asks nothing about it.
// Without HA's list of his maps, none is missing.
func TestHauskarteKarteVergessenSelbst(t *testing.T) {
	fake, cfg, store := boxKarten(t)
	jetzt := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	cfg.Now = func() time.Time { return jetzt }
	logs := logZeilen(t)
	for _, tage := range []int{0, 13} {
		jetzt = jetzt.Add(time.Duration(tage) * 24 * time.Hour)
		familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
		if m, _ := store.Etagen(robert); m["1614473801"] != "keller" {
			t.Fatalf("forgotten after %d days: %v", tage, m)
		}
	}
	jetzt = jetzt.Add(24 * time.Hour)
	_, keller, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=keller", "mdopp", "family,admins")
	if m, _ := store.Etagen(robert); m["1614473801"] != "" || len(m) != 4 {
		t.Errorf("after 14 days: %v", m)
	}
	if l := logs(); !strings.Contains(l, `map "1614473801" forgotten, not reported for 336h0m0s`) {
		t.Errorf("not logged: %s", l)
	}
	mustNotContain(t, keller, "1614473801", "Vergessen", "nicht mehr")
	store.SetzeEtage(robert, "alt", "keller")
	fake.Set(selectID, zweite, map[string]any{"friendly_name": "Robert Aktive Karte"})
	jetzt = jetzt.Add(30 * 24 * time.Hour)
	familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	if m, _ := store.Etagen(robert); m["alt"] != "keller" {
		t.Errorf("forgotten without HA's list: %v", m)
	}
}
