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
// Erdgeschoss, Keller (levels 1, 0, -1): Flur and Küche downstairs (Robert
// lives in the Flur), Bad and Kinderzimmer upstairs, the Waschkeller
// below. The Rundgang names them bottom up Keller, Erdgeschoss, 1 OG and
// keeps the plans of the Erdgeschoss and the 1 OG (planEG, planOG) with
// Robert's maps laid on them; the Keller has none.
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
	rg := rundgangMit(t, &cfg, etagenModell())
	return fake, cfg, rg
}

// gelegt is Robert's map name laid on the plan: its picture 12 × 8 m from the plan's corner.
func gelegt(name string) rundgang.Karte {
	k := robertsKarte(name)
	k.Lage = &[6]float64{12, 0, 0, 0, -8, 8}
	return k
}

// planEG is the Erdgeschoss as the Rundgang draws it: the Küche (its name
// written), the Flur (no name), a room of no HA area, the Garage outside,
// the heating one cannot walk; two stairs, the bigger one with „Treppe“
// written, a wall, a table; the kitchen lamp pushed aside from its place,
// Robert, a lamp HA does not know.
func planEG() *rundgang.Zeichnung {
	return &rundgang.Zeichnung{Etage: "erdgeschoss", HAEtage: "eg", Name: "Erdgeschoss", Rahmen: [4]float64{0, 0, 12, 8},
		Raeume: []rundgang.ZRaum{
			{Umriss: []rundgang.Punkt{{0, 0}, {6, 0}, {6, 8}, {0, 8}}, Art: "raum", Name: "Küche", Area: "kueche", Etikett: &rundgang.Punkt{3, 4}},
			{Umriss: []rundgang.Punkt{{6, 0}, {12, 0}, {12, 4}, {6, 4}}, Art: "raum", Name: "Flur", Area: "flur"},
			{Umriss: []rundgang.Punkt{{6, 4}, {9, 4}, {9, 8}}, Art: "zu", Name: "Heizung <alt>", Etikett: &rundgang.Punkt{7.5, 6}},
			{Umriss: []rundgang.Punkt{{9, 4}, {12, 4}, {12, 8}, {9, 8}}, Art: "draussen", Name: "Garage", Area: "garage", Etikett: &rundgang.Punkt{10.5, 6}},
			{Umriss: []rundgang.Punkt{{1, 1}, {2, 2}}, Art: "raum", Name: "Strich"},
		},
		Treppen: []rundgang.ZFlaeche{{Umriss: []rundgang.Punkt{{6.5, 0.5}, {7.5, 0.5}, {7.5, 3}, {6.5, 3}}, Etikett: &rundgang.Punkt{7, 2}},
			{Umriss: []rundgang.Punkt{{11, 0.5}, {11.5, 0.5}, {11.5, 1}}}},
		Waende: []rundgang.ZWand{{A: rundgang.Punkt{6, 0}, B: rundgang.Punkt{6, 8}, D: 0.12}, {A: rundgang.Punkt{0, 0}, B: rundgang.Punkt{12, 0}, D: 0.01}},
		Moebel: []rundgang.ZFlaeche{{Umriss: []rundgang.Punkt{{1, 1}, {2, 1}, {2, 2}, {1, 2}}}},
		Geraete: []rundgang.ZGeraet{{Entity: "light.kueche", Art: "licht", X: 3, Y: 6, AX: 3, AY: 7}, {Entity: robert, Art: "sauger", X: 9, Y: 2, AX: 9, AY: 2},
			{Entity: "light.unbekannt", Art: "licht", X: 1, Y: 1, AX: 1, AY: 1}},
	}
}

// planOG is the 1 OG: the Bad with its lamp.
func planOG() *rundgang.Zeichnung {
	return &rundgang.Zeichnung{Etage: "1_og", HAEtage: "og", Name: "1 OG", Rahmen: [4]float64{0, 0, 6, 4},
		Raeume:  []rundgang.ZRaum{{Umriss: []rundgang.Punkt{{0, 0}, {6, 0}, {6, 4}, {0, 4}}, Art: "raum", Name: "Bad", Area: "bad", Etikett: &rundgang.Punkt{3, 3}}},
		Geraete: []rundgang.ZGeraet{{Entity: "light.bad", Art: "licht", X: 3, Y: 2, AX: 3, AY: 2}}}
}

// etagenModell is etagenHaus' Rundgang: the Keller without a plan, the Erdgeschoss with Robert's loaded map, the
// 1 OG with his map „Oben“.
func etagenModell() rundgang.Haus {
	return rundgang.Haus{Etagen: []rundgang.Etage{
		{ID: "keller", Name: "Keller", Karten: []rundgang.Karte{}},
		{ID: "eg", Name: "Erdgeschoss", Zeichnung: planEG(), Karten: []rundgang.Karte{gelegt("422199614")}},
		{ID: "og", Name: "1 OG", Zeichnung: planOG(), Karten: []rundgang.Karte{gelegt("Oben")}},
	}}
}

// The floors on top as the Rundgang names and orders them, bottom up, the
// floor of Robert's loaded map shown first: its plan drawn, its devices,
// its rooms' sheets; not the 1 OG's lamp or rooms, no list of rooms. The
// same for every viewer (the owner, a family member, an admin who is not
// the owner). No sentence above the plan. Under it one row: „Im Haus
// ansehen“ into the Rundgang for everyone, and only for an admin
// „Einrichten“, the Rundgang's mode at its first tab.
func TestHauskarteEtagenPerViewer(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	ansehen := `<a class=knopf href="https://apps.box.test/rundgang/">Im Haus ansehen</a>`
	einrichten := `<a class="knopf leise" href="https://apps.box.test/rundgang/?einrichten=grundriss">Einrichten</a>`
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustContain(t, body, `<nav class="chips etagen" aria-label="Etagen"><a class=chip href="/hauskarte?etage=keller">Keller</a><a class=chip href="/hauskarte?etage=eg" aria-current=page>Erdgeschoss</a><a class=chip href="/hauskarte?etage=og">1 OG</a></nav>`,
			`<figure class=hauskarte data-teil="plan-eg"><div class=plan-flaeche><svg class=plan viewBox="0 0 12 8" role=img aria-label="Plan: Erdgeschoss">`, `data-seite="/raeume/light.kueche"`,
			`<div popover id="raum-flur" class=blatt>`, `<div popover id="raum-kueche" class=blatt>`)
		mustNotContain(t, body, `data-seite="/raeume/light.bad"`, `id="raum-bad"`, "Kinderzimmer", "class=raum-liste", "Stand vom", "<img", "<p class=k role=status>", "Noch kein Gerät hat seinen Platz", "Admin")
		before(t, body, "<h1>", `class="chips etagen"`)
		before(t, body, `class="chips etagen"`, "<figure")
		if v.admin {
			mustContain(t, body, `<p class=haus-knoepfe>`+ansehen+einrichten+`</p>`)
		} else {
			mustContain(t, body, `<p class=haus-knoepfe>`+ansehen+`</p>`)
			mustNotContain(t, body, "einrichten=", "Einrichten<")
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

// The plan as the Rundgang's list says it, in its frame (y up becomes y
// down): each room in its colour by its kind, a room of an HA area a link
// to its sheet (an outline of two points none, a room of no area no
// link); the stair, the furniture, each wall as thick as it is (a thin one
// still seen); each name where the list writes it, escaped, none where it
// writes none, „Treppe“ where the list writes it (once, the other stair
// has none); each device HA knows as its kind's symbol, live, no name
// written beside it (its button says it, and its title), with a thin line
// and a dot to its place when the two differ, as thin as the Rundgang's;
// Robert opens his sheet.
func TestHauskartePlanGezeichnet(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "anna", "family")
	mustContain(t, body,
		`<a href="/hauskarte?etage=eg&amp;raum=kueche" data-blatt="raum-kueche" aria-label="Küche"><path class="raum " d="M0 8L6 8L6 0L0 0Z"/></a>`,
		`<a href="/hauskarte?etage=eg&amp;raum=flur" data-blatt="raum-flur" aria-label="Flur"><path class="raum " d="M6 8L12 8L12 4L6 4Z"/></a>`,
		`<path class="raum zu" d="M6 4L9 4L9 0Z"/>`, `<path class="raum draussen" d="M9 4L12 4L12 0L9 0Z"/>`, `<path class="raum " d=""/>`,
		`<path class=treppe d="M6.5 7.5L7.5 7.5L7.5 5L6.5 5Z"/>`, `<path class=moebel d="M1 7L2 7L2 6L1 6Z"/>`,
		`<line class=wand x1="6" y1="8" x2="6" y2="0" stroke-width="0.12"/>`, `<line class=wand x1="0" y1="8" x2="12" y2="8" stroke-width="0.05"/>`,
		`<line class=linie x1="3" y1="2" x2="3" y2="1" stroke-width="0.031"/><circle class=linie-ort cx="3" cy="1" r="0.062"/>`,
		`<span class="raum-name treppe-name" style="left:58.33%;top:75.00%">Treppe</span>`,
		`<span class="raum-name " style="left:25.00%;top:50.00%">Küche</span>`, `<span class="raum-name " style="left:62.50%;top:25.00%">Heizung &lt;alt&gt;</span>`,
		`<span class="raum-name draussen" style="left:87.50%;top:25.00%">Garage</span>`,
		`<div class="platz art-licht schaltbar an" style="left:25.00%;top:25.00%" title="Küchenlicht" data-seite="/raeume/light.kueche"><svg class=symbol viewBox="-13 -13 26 26" aria-hidden=true><circle class=ring r=13 /><g><circle cx="0" cy="-2" r="5"/><path d="M-2.5 4L2.5 4"/><path d="M-2 6.5L2 6.5"/></g></svg><form method=post action=/schalten><input type=hidden name=geraet value="light.kueche"><input type=hidden name=tun value="light.turn_off"><input type=hidden name=zurueck value="/hauskarte?etage=eg">`,
		`<div class="platz art-sauger sauger aus" style="left:75.00%;top:75.00%" title="Robert" data-seite="/raeume/`+robert+`"><svg class=symbol viewBox="-13 -13 26 26" aria-hidden=true><circle class=ring r=13 /><g><circle cx="0" cy="0" r="6"/><circle cx="0" cy="-2" r="1.5" class=voll/></g></svg><button type=button class=punkt popovertarget="blatt-`+robert+`" aria-label="Robert: `)
	if n := strings.Count(body, "treppe-name"); n != 1 {
		t.Errorf("„Treppe“ %d times", n)
	}
	mustNotContain(t, body, "light.unbekannt", "class=platz-name", `<line class=linie x1="9"`, `<circle class=linie-ort cx="9"`, ">Flur</span>", "Heizung <alt>", `aria-label="Garage"`, "class=platz-stumm", `<line class=linie x1="9"`)
	before(t, body, `class="raum "`, "class=treppe")
	before(t, body, "class=treppe", "class=moebel")
	before(t, body, "class=moebel", "class=wand")
	before(t, body, "</svg>", `class="raum-name`)
}

// A tap on a room opens its sheet: the room's link is the page with it
// open (data-offen), which the script opens in place instead; there is no
// nearest-room guess any more.
func TestHauskarteRaumTipp(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&raum=kueche", "anna", "family")
	mustContain(t, body, `<div popover id="raum-kueche" class=blatt data-offen>`, `closest('a[data-blatt]')`, "p.showPopover()")
	mustNotContain(t, body, "raum-marke", "getBoundingClientRect", `<div popover id="raum-flur" class=blatt data-offen>`)
}

// Robert's state only when it matters: answering, his symbol and nothing
// else (his name only in his button's words); silent since 9:20 today, one short line beside
// his symbol instead, nothing above the plan; on a floor whose plan he is
// not on, the same line on his chip at the plan's foot; a day later the
// date. His sheet keeps its hint.
func TestHauskarteRobertStumm(t *testing.T) {
	fake, cfg, _ := etagenHaus(t)
	cfg.Now = func() time.Time { return time.Date(2026, 10, 13, 10, 0, 0, 0, berlin(t)) }
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "anna", "family")
	mustNotContain(t, body, "antwortet nicht", "class=platz-stumm")
	robertStumm(t, fake, cfg, time.Date(2026, 10, 13, 9, 20, 0, 0, berlin(t)))
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"anna", "family"}, {"ben", "admins"}} {
		_, eg, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", v.user, v.groups)
		mustContain(t, eg, `aria-label="Robert: `, `<span class=platz-stumm>Robert antwortet nicht – Stand 09:20</span></div>`)
		mustNotContain(t, eg, "class=platz-name", "Robert: keine Antwort", `<button type=button class=chip popovertarget="blatt-`+robert+`">`)
		before(t, eg, "</figure>", "Robert meldet sich nicht mehr") // the hint in his sheet only
		_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=og", v.user, v.groups)
		mustContain(t, og, `<div class=karte-knoepfe>`, `<button type=button class=chip popovertarget="blatt-`+robert+`">Robert antwortet nicht – Stand 09:20</button></div></figure>`)
	}
	cfg.Now = func() time.Time { return time.Date(2026, 10, 14, 10, 0, 0, 0, berlin(t)) }
	_, eg, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "anna", "family")
	mustContain(t, eg, "Robert antwortet nicht – Stand 13.10.")
}

// The chips: the Rundgang's floors in its order with its names; an HA floor
// it has no plan of („Draußen“) last, only while something there can be
// switched (a sensor or a lock is nothing to switch). Without the Rundgang,
// or when it does not answer, HA's floors by level (none last), the same
// rule for each.
func TestHauskarteEtagenChips(t *testing.T) {
	fake, cfg, rg := etagenHaus(t)
	fake.SetFloors([]map[string]any{{"floor_id": "draussen", "name": "Draußen"}, {"floor_id": "og", "name": "Obergeschoss", "level": 1}, {"floor_id": "eg", "name": "Erdgeschoss", "level": 0}, {"floor_id": "keller", "name": "Keller", "level": -1}})
	fake.SetRegistries([]map[string]any{{"area_id": "flur", "name": "Flur", "floor_id": "eg"}, {"area_id": "kueche", "name": "Küche", "floor_id": "eg"},
		{"area_id": "bad", "name": "Bad", "floor_id": "og"}, {"area_id": "waschkeller", "name": "Waschkeller", "floor_id": "keller"}, {"area_id": "garten", "name": "Garten", "floor_id": "draussen"}}, nil,
		[]map[string]any{{"entity_id": "light.kueche", "area_id": "kueche"}, {"entity_id": "light.bad", "area_id": "bad"}, {"entity_id": "light.wasch", "area_id": "waschkeller"},
			{"entity_id": "lock.gartentor", "area_id": "garten"}, {"entity_id": "light.garten", "area_id": "garten"}})
	fake.Set("lock.gartentor", "locked", map[string]any{"friendly_name": "Gartentor"})
	chips := func(cfg StartConfig) []string {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "anna", "family")
		var out []string
		for _, a := range strings.Split(body, `<a class=chip href="/hauskarte?etage=`)[1:] {
			out = append(out, a[strings.Index(a, ">")+1:strings.Index(a, "</a>")])
		}
		return out
	}
	if got := chips(cfg); strings.Join(got, " · ") != "Keller · Erdgeschoss · 1 OG" {
		t.Errorf("only a lock outside: %v", got)
	}
	fake.Set("light.garten", "off", map[string]any{"friendly_name": "Gartenlicht"})
	if got := chips(cfg); strings.Join(got, " · ") != "Keller · Erdgeschoss · 1 OG · Draußen" {
		t.Errorf("a lamp outside: %v", got)
	}
	_, draussen, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=draussen", "anna", "family")
	mustContain(t, draussen, `<a class=chip href="/hauskarte?etage=draussen" aria-current=page>Draußen</a>`, `<h2 id=karte-garten>Garten</h2>`, `value="light.garten"`)
	mustNotContain(t, draussen, "<figure")
	ohne := cfg
	ohne.Rundgang = nil
	if got := chips(ohne); strings.Join(got, " · ") != "Keller · Erdgeschoss · Obergeschoss · Draußen" {
		t.Errorf("without the Rundgang: %v", got)
	}
	rg.Status(http.StatusServiceUnavailable)
	if got := chips(cfg); strings.Join(got, " · ") != "Keller · Erdgeschoss · Obergeschoss · Draußen" {
		t.Errorf("the Rundgang down: %v", got)
	}
	rg.Status(0)
	fake.SetFloors(nil)
	rg.Setze(rundgang.Haus{})
	cfg.HA = haVon(fake) // a registry read anew
	if got := chips(cfg); len(got) != 0 {
		t.Errorf("no floors anywhere: %v", got)
	}
}

// A floor without a plan in the Rundgang (the Keller), and every floor of
// a Rundgang that sends no plans yet (one of before this change): no
// picture and no sentence, the floor's rooms with their devices to switch,
// Robert's sheet to open.
func TestHauskarteEtageOhneZeichnung(t *testing.T) {
	_, cfg, rg := etagenHaus(t)
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"anna", "family"}, {"ben", "admins"}} {
		_, keller, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=keller", v.user, v.groups)
		mustContain(t, keller, `<div class=raum-liste><button type=button class=chip popovertarget="blatt-`+robert+`">Robert</button></div>`,
			`<h2 id=karte-waschkeller>Waschkeller</h2>`, `<input type=hidden name=geraet value="light.wasch"><input type=hidden name=tun value="light.turn_on"><input type=hidden name=zurueck value="/hauskarte?etage=keller">`)
		mustNotContain(t, keller, "<figure", "<svg class=plan", "Küchenlicht", "<p class=k role=status>", "noch keine Karte")
	}
	alt := etagenModell() // the Rundgang of before: no names, no plans, no Lage
	for i := range alt.Etagen {
		alt.Etagen[i].Name, alt.Etagen[i].Zeichnung = "", nil
		for j := range alt.Etagen[i].Karten {
			alt.Etagen[i].Karten[j].Lage = nil
		}
	}
	rg.Setze(alt)
	_, eg, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "anna", "family")
	mustContain(t, eg, `<a class=chip href="/hauskarte?etage=og">Obergeschoss</a>`, `<h2 id=karte-kueche>Küche</h2>`, `value="light.kueche"`)
	mustNotContain(t, eg, "<figure", "<svg class=plan", "Roberts Karte", "<p class=k role=status>")
}

// When the Rundgang does not answer, or not in time, or the box has none:
// the floor's rooms with their switches, no sentence, never a raw error,
// never waiting longer than its time. Answering again, the plan is back.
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
	}{
		{"weg", cfg, func() { rg.Status(http.StatusServiceUnavailable) }},
		{"langsam", cfg, func() { rg.Status(0); rg.Langsam(2 * time.Second) }},
		{"ohne", ohne, func() { rg.Langsam(0) }},
	} {
		c.tun()
		began := time.Now()
		code, body, _ := familyPageAs(t, Hauskarte, c.cfg, "GET", HauskartePath, "anna", "family")
		if took := time.Since(began); code != http.StatusOK || took > time.Second {
			t.Errorf("%s: %d after %s", c.name, code, took)
		}
		mustContain(t, body, liste...)
		mustNotContain(t, body, "<figure", "503", "kaputt", "context deadline", "rundgang:", "<p class=k role=status>", "Rundgang")
	}
	rg.Status(0)
	_, body, _ := familyPage(t, Hauskarte, cfg, "GET", HauskartePath, "family")
	mustContain(t, body, `<svg class=plan`)
	mustNotContain(t, body, "class=raum-liste")
}

// The layers at the plan's foot, each only when it exists: „Geräte“ while a
// device is on the plan (on unless geraete=aus: the dots and their lines
// gone), „Roberts Karte“ while a map is laid on the floor (karte=1: its
// kept picture through Homes under the walls, turned by its Lage into the
// plan's frame), „WLAN“ while such a map is Ecovacs' and Bumper is wired.
// A floor whose map is not laid has none of the two.
func TestHauskarteEbenen(t *testing.T) {
	_, cfg, rg := etagenHaus(t)
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "anna", "family")
	mustContain(t, body, `<div class=ebenen-wahl role=group aria-label="Was die Karte zeigt"><form method=get action=/hauskarte><input type=hidden name=etage value="eg"><input type=hidden name=geraete value="aus"><button aria-pressed=true data-laeuft="Geräte …">Geräte</button></form>`+
		`<form method=get action=/hauskarte><input type=hidden name=etage value="eg"><input type=hidden name=karte value="1"><button aria-pressed=false data-laeuft="Roberts Karte …">Roberts Karte</button></form></div>`)
	mustNotContain(t, body, "<image", ">WLAN<", "class=karte-lage")
	_, an, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&karte=1", "anna", "family")
	mustContain(t, an, `<g class=karte-lage transform="matrix(12 0 0 8 0 0)"><image class=karte-bild href="/hauskarte/karte/`+robert+`/343232313939363134?s=`, `width=1 height=1 preserveAspectRatio=none /></g>`,
		`<form method=get action=/hauskarte><input type=hidden name=etage value="eg"><button aria-pressed=true data-laeuft="Roberts Karte …">Roberts Karte</button></form>`,
		`name=zurueck value="/hauskarte?etage=eg&amp;karte=1"`)
	before(t, an, "class=karte-lage", "class=treppe")
	_, aus, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&geraete=aus", "anna", "family")
	mustContain(t, aus, `<div class="ebene geraete" hidden>`, `<button aria-pressed=false data-laeuft="Geräte …">Geräte</button>`)
	mustNotContain(t, aus, "class=linie")
	ohne := etagenModell()
	ohne.Etagen[1].Karten[0].Lage = nil
	ohne.Etagen[1].Zeichnung.Geraete = nil
	rg.Setze(ohne)
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&karte=1", "anna", "family")
	mustContain(t, body, `<svg class=plan`)
	mustNotContain(t, body, "<div class=ebenen-wahl", "<image", "Roberts Karte")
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
