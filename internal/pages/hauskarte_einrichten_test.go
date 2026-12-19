package pages

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/sauger"
)

// logZeilen catches Homes' log for the test; each call is what it said since the last.
func logZeilen(t *testing.T) func() string {
	var mu sync.Mutex
	var b strings.Builder
	log.SetOutput(schreiber(func(p []byte) { mu.Lock(); b.Write(p); mu.Unlock() }))
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		s := b.String()
		b.Reset()
		return s
	}
}

type schreiber func([]byte)

func (f schreiber) Write(p []byte) (int, error) { f(p); return len(p), nil }

// raeumeHaus is a house whose rooms Robert reports (Küche, Wohnzimmer,
// Flur, Bad) are all downstairs, Wohnzimmer none of HA's, while he lives
// upstairs in the Kinderzimmer; his one map has a number for a name.
func raeumeHaus(t *testing.T) (*hafake.HA, StartConfig, *plaetze.Store) {
	t.Helper()
	fake, hc := house(t)
	fake.SetRegistries([]map[string]any{{"area_id": "flur", "name": "Flur", "floor_id": "eg"}, {"area_id": "kueche", "name": "Küche", "floor_id": "eg"},
		{"area_id": "bad", "name": "Bad", "floor_id": "eg"}, {"area_id": "kinderzimmer", "name": "Kinderzimmer", "floor_id": "og"}}, nil, nil)
	fake.SetFloors([]map[string]any{{"floor_id": "og", "name": "Obergeschoss"}, {"floor_id": "eg", "name": "Erdgeschoss"}})
	fake.AddDeebot("kinderzimmer", time.Date(2026, 12, 13, 14, 0, 0, 0, berlin(t)))
	store := plaetze.Open(t.TempDir())
	return fake, StartConfig{HA: hc, Plaetze: store}, store
}

// By its rooms (owner 2026-12-19): the map whose rooms are all on the
// Erdgeschoss goes there by itself, though Robert lives upstairs, logged;
// the page opens there for everyone, upstairs has no map; no line tells
// of it, an admin changes it in the edit mode. Rooms on two floors decide
// nothing (etagenHaus: the Bad upstairs), nor does a robot HA cannot ask
// for rooms.
func TestHauskarteSelbstNachRaeumen(t *testing.T) {
	_, cfg, store := raeumeHaus(t)
	logs := logZeilen(t)
	for _, v := range []struct{ user, groups string }{{"anna", "family"}, {"mdopp", "family,admins"}, {"ben", "admins"}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustContain(t, body, `href="/hauskarte?etage=eg" aria-current=page`, `data-karte="`+karteID+`" data-etage="eg"`)
		mustNotContain(t, body, "liegt jetzt auf", "422199614 ")
		_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=og", v.user, v.groups)
		mustContain(t, og, "Für diese Etage gibt es noch keine Karte.")
	}
	if m, _ := store.Etagen(robert); m["422199614"] != "eg" || len(m) != 1 {
		t.Errorf("stored: %v", m)
	}
	if l := logs(); strings.Count(l, "put on floor") != 1 {
		t.Errorf("logged: %s", l)
	}
	_, cfg, store = etagenHaus(t)
	familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	if m, _ := store.Etagen(robert); len(m) != 0 {
		t.Errorf("rooms on two floors decided: %v", m)
	}
	fake, cfg, store := raeumeHaus(t)
	fake.Set("vacuum."+hafake.Deebot, "docked", map[string]any{"friendly_name": "Robert", "supported_features": 13180.0})
	familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
	if m, _ := store.Etagen(robert); len(m) != 0 {
		t.Errorf("decided without CLEAN_AREA: %v", m)
	}
}

// A robot that names each room's map (HA's group) has each map judged by
// its own rooms; without groups the rooms are the loaded map's alone.
func TestRaeumeEtage(t *testing.T) {
	e := etagenBlick{reg: ha.Registry{Floors: []ha.Floor{{ID: "og"}, {ID: "eg"}}, AreaIDs: map[string]string{"Küche": "kueche", "Büro": "buero", "Bad": "bad"},
		AreaFloors: map[string]string{"kueche": "eg", "buero": "og", "bad": "og"}}}
	v := sauger.Sauger{AktiveKarte: ha.State{State: "unten", Attributes: map[string]any{"options": []any{"unten", "oben"}}}}
	mit := []ha.Segment{{Name: "Küche", Group: "unten"}, {Name: "Keller", Group: "unten"}, {Name: " büro ", Group: "oben"}, {Name: "Bad", Group: "oben"}}
	ohne := []ha.Segment{{Name: "Küche"}, {Name: "Waschküche"}}
	for _, c := range []struct {
		karte string
		segs  []ha.Segment
		etage string
	}{{"unten", mit, "eg"}, {"oben", mit, "og"}, {"unten", ohne, "eg"}, {"oben", ohne, ""}, {"unten", append(ohne, ha.Segment{Name: "Bad"}), ""}, {"unten", nil, ""}} {
		if got := e.raeumeEtage(v, c.karte, c.segs); got != c.etage {
			t.Errorf("%s with %v: %q, not %q", c.karte, c.segs, got, c.etage)
		}
	}
}

// The line above an admin's floor (owner 2026-12-19: „Noch offen:
// Grundriss für diese Etage – jetzt einrichten“): the first open step
// alone, in order — the plan, laying it on the map, Robert's rooms Homes
// could not match by name (the Wohnzimmer is none of the house's), the
// devices not placed — each opening the edit mode at it; a step done is
// gone, with the last one the line. The same for the owner and an admin
// who is not the owner; never another person's.
func TestHauskarteOffen(t *testing.T) {
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		fake, cfg, store := etagenHaus(t)
		offen := func() string {
			t.Helper()
			_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", v.user, v.groups)
			if i := strings.Index(body, "<p class=offen>"); i >= 0 {
				before(t, body, "<p class=offen>", "<figure")
				return body[i : i+strings.Index(body[i:], "</p>")+4]
			}
			return ""
		}
		if got := offen(); got != `<p class=offen><a href="/hauskarte?ordnen=1&amp;etage=eg#grundriss">Noch offen: Grundriss für diese Etage – jetzt einrichten</a></p>` {
			t.Errorf("first: %s", got)
		}
		rec := bildPost(t, cfg, grundrissPfad, url.Values{"etage": {"eg"}, "ordnen": {"1"}}, testJPEG(t, 40, 30), v.user, v.groups)
		if loc := rec.Header().Get("Location"); rec.Code != http.StatusSeeOther || loc != HauskartePath+"?etage=eg&gemacht=grundriss&ordnen=1#grundriss" {
			t.Fatalf("a plan from the edit mode: %d %s", rec.Code, loc)
		}
		if got := offen(); got != `<p class=offen><a href="/hauskarte?ausrichten=1&amp;etage=eg">Noch offen: Auf die Karte legen – jetzt einrichten</a></p>` {
			t.Errorf("then: %s", got)
		}
		if err := store.Ausrichten("eg", plaetze.Ausrichtung{Sauger: robert, Karte: "422199614", S: 1, Seite: 0.66}); err != nil {
			t.Fatal(err)
		}
		if got := offen(); got != `<p class=offen><a href="/hauskarte?ordnen=1&amp;etage=eg#zuordnen">Noch offen: Räume zuordnen – jetzt einrichten</a></p>` {
			t.Errorf("then: %s", got)
		}
		if err := haVon(fake).SetzeRaumzuordnung(t.Context(), robert, map[string][]string{"kueche": {"422199614_1", "422199614_2"}, "flur": {"422199614_3"}, "bad": {"422199614_4"}}, nil); err != nil {
			t.Fatal(err)
		}
		if got := offen(); got != `<p class=offen><a href="/hauskarte?ordnen=1&amp;etage=eg">Noch offen: Geräte auf die Karte legen – jetzt einrichten</a></p>` {
			t.Errorf("then: %s", got)
		}
		store.Setze("light.flur", plaetze.Platz{X: 0.2, Y: 0.2, Karte: karteID, Etage: "eg"})
		store.Setze(robert, plaetze.Platz{X: 0.5, Y: 0.6, Karte: karteID, Etage: "eg"})
		if got := offen(); got != "" {
			t.Errorf("all done: %s", got)
		}
		_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=og", v.user, v.groups)
		mustContain(t, og, `Noch offen: Grundriss für diese Etage`, `<a class=knopf href="/hauskarte?ordnen=1&amp;etage=og">Karte bearbeiten</a>`) // a floor without a map has no pencil on one
	}
	_, cfg, _ := etagenHaus(t)
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "anna", "family")
	mustNotContain(t, anna, "Noch offen", "einrichten", "class=bild-laden", "class=stift", "Karte bearbeiten")
	_, anna, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&ordnen=1", "anna", "family")
	mustContain(t, anna, `<figure class="hauskarte"`) // another person's edit mode is the map
	mustNotContain(t, anna, "ordnen\"", "id=etagen", "id=grundriss", "Karte bearbeiten")
}

// The edit mode, an admin's (the owner, an admin who is not the owner):
// the same map with handles and its tray, rooms first, then this floor's
// map as pictures to tap, the plan, Robert's rooms not matched, Fertig, in
// that order; no sheets, no pencil, no „Durchs Haus gehen“. A photo taken
// in a room's sheet lands back on the floor with that sheet open.
func TestHauskarteBearbeiten(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	cfg.AppsURL = "https://apps.box.test"
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		_, view, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", v.user, v.groups)
		mustContain(t, view, `<a class=stift href="/hauskarte?ordnen=1&amp;etage=eg" aria-label="Karte bearbeiten">✎</a>`)
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&etage=eg", v.user, v.groups)
		order := []string{"<h2>Karte bearbeiten</h2>", `<figure class="hauskarte ordnen"`, "id=ablage", "id=etagen", "id=grundriss", "id=zuordnen", `<a class=knopf href="/hauskarte?etage=eg">Fertig</a>`}
		for i := 1; i < len(order); i++ {
			before(t, body, order[i-1], order[i])
		}
		mustContain(t, body, `<input type=hidden name=ordnen value="1">`, `<button type=button class=ablage-ding data-platz="area.flur"`, `<div class="platz raum" style="left:50.00%;top:50.00%"><button type=button class=punkt data-platz="area.kueche">Küche</button></div>`)
		mustNotContain(t, body, "<div popover", `popovertarget="raum`, `popovertarget="blatt`, "class=stift", "Durchs Haus gehen", "einrichten", "data-schritt")
		before(t, body, `data-platz="area.flur"`, `data-platz="light.flur"`)
	}
	rec := bildPost(t, cfg, raumFotoPfad, url.Values{"etage": {"eg"}, "raum": {"flur"}}, testJPEG(t, 40, 30), "mdopp", "family,admins")
	if loc := rec.Header().Get("Location"); loc != HauskartePath+"?etage=eg&gemacht=foto&raum=flur" {
		t.Errorf("a photo from the sheet: %d %s", rec.Code, loc)
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&gemacht=foto&raum=flur", "mdopp", "family,admins")
	mustContain(t, body, `<div popover id="raum-flur" class=blatt data-offen>`, `<p class=k role=status>Foto gespeichert.</p>`)
	mustNotContain(t, body, `<div popover id="raum-kueche" class=blatt data-offen>`)
}
