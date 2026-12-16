package pages

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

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
			mustContain(t, abschnitt(t, body, "etagen"), `<h2>Karten und Etagen</h2>`, `<input type=hidden name=tun value=etagen>`,
				`<label class=zuordnung><span>Karte „422199614“ · gerade geladen</span><select name="k.422199614"><option value="og">Obergeschoss</option><option value="eg" selected>Erdgeschoss</option><option value="keller">Keller</option></select></label>`)
			mustNotContain(t, body, "Etagen in Home Assistant anlegen")
			before(t, body, "<figure", "<h2>Karten und Etagen</h2>") // right under the map (owner 2026-12-16: „ich kann nicht sagen wohin eine Karte gehört“)
			before(t, body, "<h2>Karten und Etagen</h2>", "<h2>Räume auf dieser Etage</h2>")
		} else {
			mustNotContain(t, body, "id=etagen", "Karten und Etagen")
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
		{url.Values{"tun": {"etagen"}, "geraet": {robert}, "k.422199614": {"og"}}, "anna", map[string]string{"Remote-Groups": "family"}, http.StatusForbidden, "ein Admin"},
		{url.Values{"tun": {"etagen"}, "geraet": {robert}, "k.422199614": {"dach"}}, "mdopp", admin, http.StatusConflict, "Lade die Seite neu"},
		{url.Values{"tun": {"etagen"}, "geraet": {robert}, "k.999": {"og"}}, "mdopp", admin, http.StatusConflict, "Lade die Seite neu"},
		{url.Values{"tun": {"etagen"}, "geraet": {"vacuum.anderer"}, "k.422199614": {"og"}}, "mdopp", admin, http.StatusConflict, "Lade die Seite neu"},
	} {
		rec := post(t, Hauskarte(cfg), HauskartePath, c.form, c.user, c.hdr)
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.saying) {
			t.Errorf("%v as %s: %d %q", c.form, c.user, rec.Code, rec.Body)
		}
	}
	if m, _ := store.Etagen(robert); len(m) != 0 {
		t.Fatalf("a refused choice was stored: %v", m)
	}
	rec := post(t, Hauskarte(cfg), HauskartePath+"?etage=eg", url.Values{"tun": {"etagen"}, "geraet": {robert}, "k.422199614": {"og"}, "k.Keller": {"keller"}}, "ben", map[string]string{"Remote-Groups": "admins"})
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
	mustContain(t, abschnitt(t, eg, "etagen"), `<option value="og" selected>Obergeschoss</option>`, `<span>Karte „Keller“</span>`, "Gespeichert.")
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
