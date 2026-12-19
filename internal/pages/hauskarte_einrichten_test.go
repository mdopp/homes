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
// the page opens there for everyone, upstairs has no map; an admin reads
// the quiet line, another person not. Rooms on two floors decide nothing
// (etagenHaus: the Bad upstairs), nor does a robot HA cannot ask for rooms.
func TestHauskarteSelbstNachRaeumen(t *testing.T) {
	_, cfg, store := raeumeHaus(t)
	logs := logZeilen(t)
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"anna", "family", false}, {"mdopp", "family,admins", true}, {"ben", "admins", true}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustContain(t, body, `href="/hauskarte?etage=eg" aria-current=page`, `data-karte="`+karteID+`" data-etage="eg"`)
		_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=og", v.user, v.groups)
		mustContain(t, og, "Für diese Etage gibt es noch keine Karte.")
		if zeile := "Karte ohne Namen 422199614 liegt jetzt auf Erdgeschoss – <a href=\"/hauskarte?einrichten=1&amp;etage=eg#etagen\">ändern</a>"; v.admin {
			mustContain(t, body, zeile)
		} else {
			mustNotContain(t, body, "liegt jetzt auf")
		}
	}
	if m, _ := store.Etagen(robert); m["422199614"] != "eg" || len(m) != 1 {
		t.Errorf("stored: %v", m)
	}
	if l := logs(); strings.Count(l, "by itself") != 1 {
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

// The card under an admin's floor (owner 2026-12-19: „deutlich geführter
// … und entschlackt“): the next open step alone, in order — the plan, a
// room's photo, the devices — „Später“ to the next, round again after the
// last; laying the plan on the map once there is one; each step done is
// gone, with the last one the card, and only „Einrichtung ansehen“ stays.
// A step started on the card lands back on it, saying what was done. The
// same for the owner and an admin who is not the owner; never another person's.
func TestEinrichtenKarte(t *testing.T) {
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		_, cfg, store := etagenHaus(t)
		karte := func(q string) string {
			t.Helper()
			_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+q, v.user, v.groups)
			return abschnitt(t, body, "einrichten")
		}
		k := karte("?etage=eg")
		mustContain(t, k, `<h2>Einrichten: noch 3 Schritte</h2><p><b>Grundriss hinzufügen</b></p><p class=k>Ein Foto oder Screenshot vom Plan dieser Etage`,
			`<form class=bild-laden method=post enctype=multipart/form-data action=/hauskarte/grundriss><input type=hidden name=etage value="eg"><label class=knopf>Grundriss hinzufügen`,
			`<a href="/hauskarte?etage=eg&amp;nach=grundriss#einrichten">Später</a>`)
		mustNotContain(t, k, "name=einrichten")
		k = karte("?etage=eg&nach=grundriss")
		mustContain(t, k, `<p><b>Fotos der Räume</b></p><p class=k>Flur hat noch kein Foto.`, `<input type=hidden name=raum value="flur">`, `capture=environment`, `nach=fotos#einrichten">Später</a>`)
		k = karte("?etage=eg&nach=fotos")
		mustContain(t, k, `<p><b>Geräte platzieren</b></p><p class=k>Noch ohne Platz auf der Karte: 2 Geräte.</p><p><a class=knopf href="/hauskarte?ordnen=1&amp;etage=eg">Geräte platzieren</a>`)
		mustContain(t, karte("?etage=eg&nach=geraete"), "<b>Grundriss hinzufügen</b>") // round again
		rec := bildPost(t, cfg, grundrissPfad, url.Values{"etage": {"eg"}}, testJPEG(t, 40, 30), v.user, v.groups)
		if loc := rec.Header().Get("Location"); rec.Code != http.StatusSeeOther || loc != HauskartePath+"?etage=eg&gemacht=grundriss#einrichten" {
			t.Fatalf("a plan from the card: %d %s", rec.Code, loc)
		}
		k = karte("?etage=eg&gemacht=grundriss")
		mustContain(t, k, `<p class=k role=status>Grundriss gespeichert.</p>`, `<h2>Einrichten: noch 3 Schritte</h2><p><b>Auf die Karte legen</b></p><p class=k>Der Grundriss liegt noch nicht auf der Karte von Robert.</p><p><a class=knopf href="/hauskarte?ausrichten=1&amp;etage=eg">Auf die Karte legen</a>`)
		if err := store.Ausrichten("eg", plaetze.Ausrichtung{Sauger: robert, Karte: "422199614", S: 1, Seite: 0.66}); err != nil {
			t.Fatal(err)
		}
		mustContain(t, karte("?etage=eg"), `<h2>Einrichten: noch 2 Schritte</h2><p><b>Fotos der Räume</b></p>`)
		rec = bildPost(t, cfg, raumFotoPfad, url.Values{"etage": {"eg"}, "raum": {"flur"}}, testJPEG(t, 40, 30), v.user, v.groups)
		if loc := rec.Header().Get("Location"); loc != HauskartePath+"?etage=eg&gemacht=foto&raum=flur#einrichten" {
			t.Fatalf("a photo from the card: %d %s", rec.Code, loc)
		}
		mustContain(t, karte("?etage=eg&gemacht=foto&raum=flur"), "Foto gespeichert.", "Küche hat noch kein Foto.")
		store.FotoSetzen("kueche", testJPEG(t, 40, 30), cfg.jetzt())
		k = karte("?etage=eg")
		mustContain(t, k, `<h2>Einrichten: noch 1 Schritt</h2><p><b>Geräte platzieren</b></p>`)
		mustNotContain(t, k, "Später")
		store.Setze("light.flur", plaetze.Platz{X: 0.2, Y: 0.2, Karte: karteID, Etage: "eg"})
		store.Setze(robert, plaetze.Platz{X: 0.5, Y: 0.6, Karte: karteID, Etage: "eg"})
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", v.user, v.groups)
		mustContain(t, body, `<div class=einrichten id=einrichten><p><a href="/hauskarte?einrichten=1&amp;etage=eg">Einrichtung ansehen</a></p></div>`)
		mustNotContain(t, body, "Einrichten:", "einrichten-schritt")
	}
	_, cfg, _ := etagenHaus(t)
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&nach=grundriss", "anna", "family")
	mustNotContain(t, anna, "id=einrichten", "Einrichten:", "Einrichtung ansehen", "Später", "class=bild-laden")
}

// The setup behind „Einrichtung ansehen“, an admin's: back to the map,
// the floor's map, the rooms' matching, the plan, the photos, placing the
// devices, deleting the map, in that order; no map. A
// change made there lands back there.
func TestEinrichtenAnsicht(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg", v.user, v.groups)
		mustContain(t, body, `<p><a href="/hauskarte?etage=eg">Zurück zur Hauskarte</a></p>`, `<input type=hidden name=einrichten value="1">`)
		order := []string{"Zurück zur Hauskarte", "id=etagen", "id=zuordnen", "id=grundriss", "id=raumfotos", "?ordnen=1", "id=karte-loeschen"}
		for i := 1; i < len(order); i++ {
			before(t, body, order[i-1], order[i])
		}
		mustNotContain(t, body, "<figure", "id=einrichten>", "Nur einen Raum saugen")
	}
	rec := bildPost(t, cfg, raumFotoPfad, url.Values{"etage": {"eg"}, "raum": {"flur"}, "einrichten": {"1"}}, testJPEG(t, 40, 30), "mdopp", "family,admins")
	if loc := rec.Header().Get("Location"); loc != HauskartePath+"?einrichten=1&etage=eg&gemacht=foto&raum=flur#raum-flur" {
		t.Errorf("a photo from the setup: %d %s", rec.Code, loc)
	}
}
