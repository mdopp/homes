package pages

import (
	"log"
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

// The line above an admin's floor (owner 2026-12-19: „Noch offen: … –
// jetzt einrichten“): the first open step alone — the devices not placed —
// opening the edit mode at it; a step done is gone, with the last one the
// line. The plan is no step of Homes' (owner 2026-12-21: the Rundgang sets
// it up, ADR 0008). The same for the owner and an admin who is not the
// owner; never another person's. Robert's room no name matches (the
// Wohnzimmer is none of the house's) is no open step.
func TestHauskarteOffen(t *testing.T) {
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		_, cfg, store := etagenHaus(t)
		offen := func() string {
			t.Helper()
			_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", v.user, v.groups)
			if i := strings.Index(body, "<p class=offen>"); i >= 0 {
				before(t, body, "<p class=offen>", "<figure")
				return body[i : i+strings.Index(body[i:], "</p>")+4]
			}
			return ""
		}
		if got := offen(); got != `<p class=offen><a href="/hauskarte?ordnen=1&amp;etage=eg">Noch offen: Geräte auf die Karte legen – jetzt einrichten</a></p>` {
			t.Errorf("first: %s", got)
		}
		store.Setze("light.flur", plaetze.Platz{X: 0.2, Y: 0.2, Karte: karteID, Etage: "eg"})
		store.Setze(robert, plaetze.Platz{X: 0.5, Y: 0.6, Karte: karteID, Etage: "eg"})
		if got := offen(); got != "" {
			t.Errorf("all done: %s", got)
		}
		_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=og", v.user, v.groups)
		mustContain(t, og, `<a class=knopf href="/hauskarte?ordnen=1&amp;etage=og">Karte bearbeiten</a>`) // a floor without a map has no pencil on one
		mustNotContain(t, og, "Noch offen", "Grundriss für diese Etage")
	}
	_, cfg, _ := etagenHaus(t)
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "anna", "family")
	mustNotContain(t, anna, "Noch offen", "einrichten", "class=bild-laden", "class=stift", "Karte bearbeiten")
	_, anna, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&ordnen=1", "anna", "family")
	mustContain(t, anna, `<figure class="hauskarte"`) // another person's edit mode is the map
	mustNotContain(t, anna, "ordnen\"", "id=etagen", "Karte bearbeiten", "class=im-haus")
}

// The edit mode, an admin's (the owner, an admin who is not the owner):
// the same map with handles and its tray, rooms first, then this floor's
// map as pictures to tap, „Grundriss im Haus einrichten“ (the Rundgang's
// tab, owner 2026-12-21), Fertig, in that order; Robert's rooms no name
// matches are not asked (owner 2026-12-20); no sheets, no pencil, no
// „Durchs Haus gehen“, no upload of Homes' own. Without the apps' address,
// no link into the Rundgang.
func TestHauskarteBearbeiten(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	cfg.AppsURL = "https://apps.box.test"
	imHaus := `<p class=im-haus><a class=knopf href="https://apps.box.test/rundgang/?einrichten=grundriss">Grundriss im Haus einrichten</a></p>`
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		_, view, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", v.user, v.groups)
		mustContain(t, view, `<a class=stift href="/hauskarte?ordnen=1&amp;etage=eg" aria-label="Karte bearbeiten">✎</a>`)
		mustNotContain(t, view, "?einrichten=grundriss")
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&etage=eg", v.user, v.groups)
		order := []string{"<h2>Karte bearbeiten</h2>", `<figure class="hauskarte ordnen"`, "id=ablage", "id=etagen", imHaus, `<a class=knopf href="/hauskarte?etage=eg">Fertig</a>`}
		for i := 1; i < len(order); i++ {
			before(t, body, order[i-1], order[i])
		}
		mustContain(t, body, `<input type=hidden name=ordnen value="1">`, `<button type=button class=ablage-ding data-platz="area.flur"`, `<div class="platz raum" style="left:50.00%;top:50.00%"><button type=button class=punkt data-platz="area.kueche">Küche</button></div>`)
		mustNotContain(t, body, "<div popover", `popovertarget="raum`, `popovertarget="blatt`, "class=stift", "Durchs Haus gehen", "jetzt einrichten", "data-schritt", "id=zuordnen", "<select", "– keiner –",
			"id=grundriss", "type=file", "/hauskarte/grundriss")
		before(t, body, `data-platz="area.flur"`, `data-platz="light.flur"`)
	}
	cfg.AppsURL = ""
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&etage=eg", "mdopp", "family,admins")
	mustContain(t, body, "id=etagen")
	mustNotContain(t, body, "class=im-haus", "einrichten=")
}

// A room's sheet (owner 2026-12-21: its photos and furniture are set up in
// the Rundgang): an admin's — the owner's, another admin's — ends in „Im
// Haus einrichten“, the Rundgang's tab Räume at that room; another person's
// has none, and none has Homes' photos, „Foto machen“ or „Möbel erkennen“;
// without the apps' address no one's.
func TestRaumBlattImHaus(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	cfg.AppsURL = "https://apps.box.test"
	link := `<p class=im-haus><a class=knopf href="https://apps.box.test/rundgang/?einrichten=raeume&amp;raum=flur">Im Haus einrichten</a></p>`
	for _, v := range []struct {
		user, groups string
		sieht        bool
	}{{"mdopp", "family,admins", true}, {"ben", "admins", true}, {"anna", "family", false}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&raum=flur", v.user, v.groups)
		mustContain(t, body, `<div popover id="raum-flur" class=blatt data-offen>`)
		mustNotContain(t, body, "raum-fotos", "Foto machen", "Möbel erkennen", "type=file", "/hauskarte/foto")
		if v.sieht {
			mustContain(t, body, link)
			before(t, body, `<div popover id="raum-flur"`, link)
			before(t, body, link, `<div popover id="raum-kueche"`)
		} else {
			mustNotContain(t, body, "class=im-haus", "einrichten=")
		}
	}
	cfg.AppsURL = ""
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&raum=flur", "mdopp", "family,admins")
	mustNotContain(t, body, "class=im-haus", "einrichten=")
}
