package pages

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/rundgang/rundgangfake"
)

// etagenHaus is a house with floors in HA's order Obergeschoss,
// Erdgeschoss, Keller: Flur and Küche downstairs (Robert lives in the
// Flur), Bad and Kinderzimmer upstairs, the Waschkeller below. The
// Rundgang keeps Robert's two maps: the one he has loaded on the
// Erdgeschoss with the kitchen lamp on it, „Oben“ on the Obergeschoss with
// the bathroom lamp; the Keller has none.
func etagenHaus(t *testing.T) (*hafake.HA, StartConfig, *rundgangfake.Server) {
	t.Helper()
	fake, hc := house(t)
	fake.ApplyCalls(true)
	fake.SetRegistries([]map[string]any{{"area_id": "flur", "name": "Flur", "floor_id": "eg"}, {"area_id": "kueche", "name": "Küche", "floor_id": "eg"},
		{"area_id": "bad", "name": "Bad", "floor_id": "og"}, {"area_id": "kinderzimmer", "name": "Kinderzimmer", "floor_id": "og"}, {"area_id": "waschkeller", "name": "Waschkeller", "floor_id": "keller"}}, nil,
		[]map[string]any{{"entity_id": "light.kueche", "area_id": "kueche"}, {"entity_id": "light.flur", "area_id": "flur"}, {"entity_id": "light.bad", "area_id": "bad"}, {"entity_id": "light.wasch", "area_id": "waschkeller"}})
	fake.SetFloors([]map[string]any{{"floor_id": "og", "name": "Obergeschoss", "level": 1}, {"floor_id": "eg", "name": "Erdgeschoss", "level": 0}, {"floor_id": "keller", "name": "Keller", "level": -1}})
	fake.AddDeebot("flur", time.Date(2026, 10, 13, 14, 0, 0, 0, berlin(t)))
	fake.Set("select."+hafake.Deebot+"_aktive_karte", "422199614", map[string]any{"friendly_name": "Robert Aktive Karte", "options": []any{"422199614", "Oben"}})
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küchenlicht"})
	fake.Set("light.flur", "off", map[string]any{"friendly_name": "Flurlicht"})
	fake.Set("light.bad", "off", map[string]any{"friendly_name": "Badlicht"})
	fake.Set("light.wasch", "off", map[string]any{"friendly_name": "Waschkellerlicht"})
	cfg := StartConfig{HA: hc, AppsURL: "https://apps.box.test"}
	rg := rundgangMit(t, &cfg, etagenModell("eg"))
	return fake, cfg, rg
}

// etagenModell is etagenHaus' Rundgang with Robert's loaded map on floor unten.
func etagenModell(unten string) rundgang.Haus {
	return rundgang.Haus{Etagen: []rundgang.Etage{
		{ID: "og", Karten: []rundgang.Karte{robertsKarte("Oben")}, Plaetze: map[string]rundgang.Platz{"light.bad": {X: 0.5, Y: 0.5, Karte: "Oben"}}},
		{ID: unten, Karten: []rundgang.Karte{robertsKarte("422199614")}, Plaetze: map[string]rundgang.Platz{"light.kueche": {X: 0.5, Y: 0.5, Karte: "422199614"}, "light.bad": {X: 0.1, Y: 0.1, Karte: "Oben"}}},
		{ID: "keller", Karten: []rundgang.Karte{}},
	}}
}

// The floors on top as pills in HA's order, the floor of Robert's loaded
// map shown first: that map live from HA, its devices from the Rundgang
// (not another map's), its rooms' sheets; not the Obergeschoss' lamp or
// rooms, no list of rooms under a map. The same for every viewer. Under the
// map one row: „Im Haus ansehen“ into the Rundgang for everyone, and only
// for an admin (the owner, an admin who is not the owner) „Einrichten“, the
// Rundgang's mode at its first tab; none of the four buttons of before.
func TestHauskarteEtagenPerViewer(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	ansehen := `<a class=knopf href="https://apps.box.test/rundgang/">Im Haus ansehen</a>`
	einrichten := `<a class="knopf leise" href="https://apps.box.test/rundgang/?einrichten=grundriss">Einrichten</a>`
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustContain(t, body, `<nav class="chips etagen" aria-label="Etagen"><a class=chip href="/hauskarte?etage=og">Obergeschoss</a><a class=chip href="/hauskarte?etage=eg" aria-current=page>Erdgeschoss</a><a class=chip href="/hauskarte?etage=keller">Keller</a></nav>`,
			`<figure class="hauskarte" data-teil="karte-`+robert+`-343232313939363134"><img src="/raeume/`+robert+`/karte?v=`, `data-seite="/raeume/light.kueche"`,
			`<div popover id="raum-flur" class=blatt>`, `<div popover id="raum-kueche" class=blatt>`,
			`<button type=button class=raum-marke popovertarget="raum-kueche" style="left:50.00%;top:50.00%" data-x="0.5" data-y="0.5">Küche</button>`)
		mustNotContain(t, body, `data-seite="/raeume/light.bad"`, `id="raum-bad"`, "Kinderzimmer", "noch keine Karte", "class=raum-liste", "Stand vom", "class=stift", "ordnen=1")
		before(t, body, "<h1>", `class="chips etagen"`)
		before(t, body, `class="chips etagen"`, "<figure")
		mustNotContain(t, body, "Durchs Haus gehen", "Karten und Etagen im Haus einrichten", "Geräte im Haus platzieren", "Grundriss im Haus einrichten", "einrichten=ebenen", "einrichten=moebel")
		if v.admin {
			mustContain(t, body, `<p class=haus-knoepfe>`+ansehen+einrichten+`</p>`)
		} else {
			mustContain(t, body, `<p class=haus-knoepfe>`+ansehen+`</p>`)
			mustNotContain(t, body, "einrichten=", "Einrichten<", "Noch kein Gerät hat seinen Platz")
		}
		before(t, body, "</figure>", `<p class=haus-knoepfe>`)
		if n := strings.Count(body, `class=haus-knoepfe`); n != 1 {
			t.Errorf("%s: %d rows of buttons", v.user, n)
		}
	}
	cfg.AppsURL = ""
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"anna", "family"}, {"ben", "admins"}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustNotContain(t, body, "einrichten=", "class=im-haus", "class=haus-knoepfe", "/rundgang/")
	}
}

// A floor whose map Robert has not loaded shows it as the Rundgang kept it,
// fetched through Homes, saying how old it is and why it is not live, its
// devices on it to switch, back on that floor; no Wi-Fi there. Robert's map loaded upstairs:
// the page opens there, and downstairs is the kept one.
func TestHauskarteBewahrtVomRundgang(t *testing.T) {
	fake, cfg, rg := etagenHaus(t)
	cfg.Loc = berlin(t)
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"anna", "family"}, {"ben", "admins"}} {
		_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=og", v.user, v.groups)
		mustContain(t, og, `<p class=k role=status>Stand vom 20.12., Robert hat gerade eine andere Karte geladen.</p><figure class="hauskarte bewahrt" data-teil="karte-`+robert+`-4f62656e"><img src="/hauskarte/karte/`+robert+`/4f62656e?s=`,
			`<div class="platz schaltbar aus" style="left:50.00%;top:50.00%" data-seite="/raeume/light.bad"><form method=post action=/schalten><input type=hidden name=geraet value="light.bad"><input type=hidden name=tun value="light.turn_on"><input type=hidden name=zurueck value="/hauskarte?etage=og">`)
		mustNotContain(t, og, `data-seite="/raeume/light.kueche"`, "/karte?v=")
	}
	rg.Setze(etagenModell("og"))
	fake.Set("select."+hafake.Deebot+"_aktive_karte", "Oben", map[string]any{"friendly_name": "Robert Aktive Karte", "options": []any{"422199614", "Oben"}})
	_, body, _ := familyPage(t, Hauskarte, cfg, "GET", HauskartePath, "family")
	mustContain(t, body, `<a class=chip href="/hauskarte?etage=og" aria-current=page>`, `<figure class="hauskarte" data-teil="karte-`+robert+`-4f62656e"><img src="/raeume/`+robert+`/karte?v=`)
}

// A floor the Rundgang has no map of says so plainly and lists its rooms
// with their devices to switch, Robert's sheet to open; never a figure.
func TestHauskarteEtageOhneKarte(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"anna", "family"}, {"ben", "admins"}} {
		_, keller, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=keller", v.user, v.groups)
		mustContain(t, keller, `<p class=k role=status>Für diese Etage gibt es noch keine Karte. Lass Robert dort einmal saugen.</p><div class=raum-liste><button type=button class=chip popovertarget="blatt-`+robert+`">Robert</button></div>`,
			`<h2 id=karte-waschkeller>Waschkeller</h2>`, `<input type=hidden name=geraet value="light.wasch"><input type=hidden name=tun value="light.turn_on"><input type=hidden name=zurueck value="/hauskarte?etage=keller">`)
		mustNotContain(t, keller, "<figure", "Küchenlicht")
	}
}

// When the Rundgang does not answer, or not in time, the page says so in
// one sentence where the map would be and lists the floor's rooms with
// their switches; never a raw error, never waiting longer than its time;
// a box without a Rundgang says that. Answering again, the map is back.
func TestHauskarteRundgangWegLangsam(t *testing.T) {
	_, cfg, rg := etagenHaus(t)
	old := hauskarteRundgangZeit
	hauskarteRundgangZeit = 100 * time.Millisecond
	t.Cleanup(func() { hauskarteRundgangZeit = old })
	liste := []string{`<div class=raum-liste><button type=button class=chip popovertarget="blatt-` + robert + `">Robert</button></div>`, `<h2 id=karte-kueche>Küche</h2>`,
		`<input type=hidden name=geraet value="light.kueche"><input type=hidden name=tun value="light.turn_off"><input type=hidden name=zurueck value="/hauskarte">`, `<div popover id="raum-kueche" class=blatt>`}
	ohne := cfg
	ohne.Rundgang = nil
	for _, c := range []struct {
		name string
		cfg  StartConfig
		tun  func()
		satz string
	}{
		{"weg", cfg, func() { rg.Status(http.StatusServiceUnavailable) }, "Die Karte fehlt gerade, weil der Rundgang, der sie zeichnet, nicht antwortet. Die Geräte schaltest du hier in der Liste; die Karte kommt von selbst zurück, sobald er wieder da ist."},
		{"langsam", cfg, func() { rg.Status(0); rg.Langsam(2 * time.Second) }, "Die Karte fehlt gerade, weil der Rundgang nicht rechtzeitig geantwortet hat. Die Geräte schaltest du hier in der Liste; lad die Seite in einer Minute noch einmal."},
		{"ohne", ohne, func() { rg.Langsam(0) }, "Die Karten der Etagen zeichnet der Rundgang, und den gibt es auf dieser Box nicht. Die Geräte schaltest du hier in der Liste."},
	} {
		c.tun()
		began := time.Now()
		code, body, _ := familyPageAs(t, Hauskarte, c.cfg, "GET", HauskartePath, "anna", "family")
		if took := time.Since(began); code != http.StatusOK || took > time.Second {
			t.Errorf("%s: %d after %s", c.name, code, took)
		}
		mustContain(t, body, append([]string{`<p class=k role=status>` + c.satz + `</p>`}, liste...)...)
		mustNotContain(t, body, "<figure", "503", "kaputt", "context deadline", "rundgang:")
		before(t, body, c.satz, liste[0])
	}
	rg.Status(0)
	_, body, _ := familyPage(t, Hauskarte, cfg, "GET", HauskartePath, "family")
	mustContain(t, body, `<figure class="hauskarte"`)
	mustNotContain(t, body, "Die Karte fehlt gerade")
}

// A kept map's picture comes through Homes from the Rundgang as a robot's
// map does (nothing in it runs); one the Rundgang does not have, a name
// that is none or no Rundgang is a 404, a Rundgang that does not answer a
// 502 with its sentence; nothing but GET.
func TestHauskarteKarteBild(t *testing.T) {
	_, cfg, rg := etagenHaus(t)
	holen := func(cfg StartConfig, method, pfad string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, pfad, nil)
		rec := httptest.NewRecorder()
		HauskarteKarte(cfg).ServeHTTP(rec, req)
		return rec
	}
	rec := holen(cfg, "GET", HauskarteKartePfad+robert+"/4f62656e?s=1")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(rec.Header().Get("Content-Security-Policy"), "sandbox") || rec.Body.String() != string(hafake.DeebotKarte.Daten) {
		t.Errorf("picture: %d %v %.60s", rec.Code, rec.Header(), rec.Body)
	}
	ohne := cfg
	ohne.Rundgang = nil
	for _, c := range []struct {
		cfg  StartConfig
		pfad string
	}{{cfg, robert + "/6e6f6e65"}, {cfg, robert + "/4F62656E"}, {cfg, "light.kueche/4f62656e"}, {cfg, "vacuum.x/../4f62656e"}, {cfg, robert}, {ohne, robert + "/4f62656e"}} {
		if rec := holen(c.cfg, "GET", HauskarteKartePfad+c.pfad); rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d", c.pfad, rec.Code)
		}
	}
	if rec := holen(cfg, "POST", HauskarteKartePfad+robert+"/4f62656e"); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: %d", rec.Code)
	}
	rg.Status(http.StatusServiceUnavailable)
	if rec := holen(cfg, "GET", HauskarteKartePfad+robert+"/4f62656e"); rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != "Die Karte kommt gerade nicht vom Rundgang." {
		t.Errorf("down: %d %q", rec.Code, rec.Body)
	}
	if rec := post(t, Hauskarte(cfg), HauskartePath, url.Values{"tun": {"karte-loeschen"}, "geraet": {robert}}, "mdopp", map[string]string{"Remote-Groups": "family,admins"}); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("deleting a map: %d", rec.Code)
	}
}
