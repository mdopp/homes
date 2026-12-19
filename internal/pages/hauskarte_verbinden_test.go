package pages

import (
	"bytes"
	"encoding/json"
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/erkennen"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/judge/proxyfake"
)

// verbindenHaus is erkennenHaus with a second lamp in the Küche („Deckenlicht“): after a run the
// Küche's things are the models' (a „Stehlampe“ among them) and two the admin adds.
func verbindenHaus(t *testing.T) StartConfig {
	t.Helper()
	fake, cfg, store := etagenHaus(t)
	fake.SetRegistries([]map[string]any{{"area_id": "flur", "name": "Flur", "floor_id": "eg"}, {"area_id": "kueche", "name": "Küche", "floor_id": "eg"},
		{"area_id": "bad", "name": "Bad", "floor_id": "og"}}, nil,
		[]map[string]any{{"entity_id": "light.kueche", "area_id": "kueche"}, {"entity_id": "light.decke", "area_id": "kueche"},
			{"entity_id": "light.flur", "area_id": "flur"}, {"entity_id": "light.bad", "area_id": "bad"}})
	fake.Set("light.decke", "off", map[string]any{"friendly_name": "Deckenlicht"})
	for range 2 {
		if _, err := store.FotoSetzen("kueche", testJPEG(t, 400, 300), time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	f := proxyfake.New("qwen3.6-35b-a3b")
	t.Cleanup(f.Close)
	f.Modelle = proxyfake.KatalogMit("inkling-2-mini", "Inkling 2 Mini")
	f.Lease, f.Leihen = proxyfake.Lease{State: "none", Alias: "qwen3.6-35b-a3b"}, true
	f.ProModell = map[string]proxyfake.Antwort{"inkling-2-mini": {Content: erkanntInkling}, "qwen3.6-35b-a3b": {Content: erkanntQwen}}
	cfg.Erkennen = erkennen.Open(t.TempDir(), &judge.Client{URL: f.Base(), Model: "qwen3.6-35b-a3b", Key: "model-key"})
	cfg.Erkennen.Laden, cfg.Erkennen.Zeit, cfg.Erkennen.Takt, cfg.Erkennen.Ruhe = time.Second, 300*time.Millisecond, 10*time.Millisecond, 10*time.Millisecond
	erkennenStart(t, cfg)
	for _, name := range []string{"Hängeleuchte über dem Esstisch", "Fernseher"} {
		if rec := erkennenPost(t, cfg, url.Values{"raum": {"kueche"}, "name": {name}}, "ben", "admins", true); rec.Code != http.StatusSeeOther {
			t.Fatalf("add %s: %d", name, rec.Code)
		}
	}
	return cfg
}

func verbinden(t *testing.T, cfg StartConfig, name, geraet, user, groups string, still bool) *testResponse {
	t.Helper()
	f := url.Values{"tun": {"verbinden"}, "raum": {"kueche"}, "etage": {"eg"}, "name": {name}, "geraet": {geraet}}
	if still {
		f.Set("still", "1")
	}
	rec := erkennenPost(t, cfg, f, user, groups, true)
	return &testResponse{rec.Code, rec.Body.String(), rec.Header().Get("Location")}
}

type testResponse struct {
	code           int
	body, location string
}

// Was die Modelle sahen, ist das echte Gerät: zwei Lampen im Bild und zwei Lichter im Raum, deren Namen
// nicht passen, fragt die Seite je Lampe einmal, mit einem Chip je Licht und „keine davon“; den Fernseher ohne Fernseher im Raum nennt sie in einer ruhigen Zeile nicht schaltbar.
// Der Besitzer und ein Admin, der nicht der Besitzer ist, sehen und beantworten es; eine andere Person
// sieht nichts davon und darf nichts ändern. Nach einer Antwort verbindet Homes die letzte Lampe selbst,
// ausgeblendet ist ausgeblendet, und ein neuer Lauf der Modelle ändert nichts daran.
func TestVerbindenPerViewer(t *testing.T) {
	cfg := verbindenHaus(t)
	frageHaenge := html.EscapeString("Welche Lampe ist die Hängeleuchte über dem Esstisch?")
	nicht := "Der Fernseher ist nicht schaltbar. Mit einer smarten Steckdose ginge das."
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		kueche := kuecheAls(t, cfg, v.user, v.groups)
		if i := strings.Index(kueche, "<div class=verbinden>"); i >= 0 {
			kueche = kueche[i:]
		}
		if !v.admin {
			mustNotContain(t, kueche, "Was davon schaltbar ist", "Welche Lampe", "nicht schaltbar", "keine davon")
			if r := verbinden(t, cfg, "Stehlampe", "light.kueche", v.user, v.groups, false); r.code != http.StatusForbidden {
				t.Errorf("%s may link: %d", v.user, r.code)
			}
			continue
		}
		mustContain(t, kueche, `<div class=verbinden><h4>Was davon schaltbar ist</h4>`, `<li class=frage><p>Welche Lampe ist die Stehlampe?</p>`, `<li class=frage><p>`+frageHaenge+`</p>`,
			`<input type=hidden name=name value="Hängeleuchte über dem Esstisch"><input type=hidden name=geraet value="light.decke"><button class=zweit aria-pressed=false data-laeuft="Speichert …">Deckenlicht</button>`,
			`<input type=hidden name=geraet value="light.kueche"><button class=zweit aria-pressed=false data-laeuft="Speichert …">Küchenlicht</button>`,
			`<input type=hidden name=geraet value="keine"><button class=zweit aria-pressed=false data-laeuft="Speichert …">keine davon</button>`,
			`<li class=nicht>`+nicht+`<form method=post action=/hauskarte/erkennen>`, `<input type=hidden name=still value="1"><button class=zweit data-laeuft="Speichert …">Ausblenden</button>`)
		mustNotContain(t, kueche, "Sofa ist", "Regal ist", "Holzbank")
		if n := strings.Count(kueche, "<li class=frage>"); n != 2 {
			t.Errorf("%s: %d questions", v.user, n)
		}
	}
	if r := verbinden(t, cfg, "Hängeleuchte über dem Esstisch", "light.decke", "ben", "admins", false); r.code != http.StatusSeeOther || r.location != "/hauskarte?etage=eg&raum=kueche" {
		t.Fatalf("ben's answer: %+v", r)
	}
	if r := verbinden(t, cfg, "Fernseher", "", "mdopp", "family,admins", true); r.code != http.StatusSeeOther {
		t.Fatalf("hide: %+v", r)
	}
	if r := verbinden(t, cfg, "Stehlampe", "<script>", "mdopp", "family,admins", false); r.code != http.StatusConflict || !strings.Contains(r.body, "geändert") {
		t.Errorf("a device that is none: %+v", r)
	}
	want := []string{`<li class=verbunden>Die Hängeleuchte über dem Esstisch ist „Deckenlicht“. <span class=k>von dir zugeordnet</span><details><summary>Ändern</summary>`,
		`<input type=hidden name=geraet value="light.decke"><button class=zweit aria-pressed=true`,
		`<li class=verbunden>Die Stehlampe ist „Küchenlicht“. <span class=k>von Homes zugeordnet</span>`}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&raum=kueche", "mdopp", "family,admins")
	mustContain(t, body, verbindenStyle)
	for runde := range 2 {
		kueche := kuecheAls(t, cfg, "mdopp", "family,admins")
		mustContain(t, kueche, want...)
		mustNotContain(t, kueche, "Welche Lampe", "nicht schaltbar")
		if runde == 0 {
			erkennenStart(t, cfg) // the models once more: the owner's word stays
		}
	}
	// the device he chose leaves the room: said, and asked again
	if r := verbinden(t, cfg, "Hängeleuchte über dem Esstisch", "light.weg", "mdopp", "family,admins", false); r.code != http.StatusSeeOther {
		t.Fatalf("%+v", r)
	}
	mustContain(t, kuecheAls(t, cfg, "ben", "admins"), html.EscapeString("Das Gerät „light.weg“, das du gewählt hattest, ist in Home Assistant nicht mehr in diesem Raum."),
		`<li class=frage><p>`+frageHaenge+`</p>`)
}

// Der Rundgang bekommt die Verbindung von beiden Seiten: das Möbel nennt sein Gerät, das Gerät sein
// Möbel; was nicht verbunden ist, nennt nichts (nur zusätzliche Felder).
func TestRundgangVerbunden(t *testing.T) {
	cfg := verbindenHaus(t)
	verbinden(t, cfg, "Hängeleuchte über dem Esstisch", "light.decke", "mdopp", "family,admins", false)
	rec := rundgangReq(t, cfg, "GET", RundgangPfad+".json", "", nil)
	var j rundgangJSON
	if err := json.Unmarshal(rec.Body.Bytes(), &j); err != nil || rec.Code != 200 {
		t.Fatalf("%d %v %s", rec.Code, err, rec.Body)
	}
	moebel, geraete := map[string]string{}, map[string]string{}
	for _, e := range j.Etagen {
		for _, r := range e.Raeume {
			for _, m := range r.Moebel {
				moebel[r.ID+"/"+m.Name] = m.Geraet
			}
		}
		for _, d := range e.Geraete {
			geraete[d.ID] = d.Moebel
		}
	}
	for k, want := range map[string]string{"kueche/Hängeleuchte über dem Esstisch": "light.decke", "kueche/Stehlampe": "light.kueche", "kueche/Fernseher": "", "kueche/Sofa": ""} {
		if got, ok := moebel[k]; !ok || got != want {
			t.Errorf("furniture %s: %q (%v), want %q", k, got, ok, want)
		}
	}
	for k, want := range map[string]string{"light.decke": "Hängeleuchte über dem Esstisch", "light.kueche": "Stehlampe", "light.flur": ""} {
		if got, ok := geraete[k]; !ok || got != want {
			t.Errorf("device %s: %q (%v), want %q", k, got, ok, want)
		}
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"geraet":"light.decke"`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`"moebel":"Stehlampe"`)) || bytes.Contains(rec.Body.Bytes(), []byte(`"geraet":""`)) {
		t.Errorf("the fields: %s", rec.Body)
	}
}

// Was ein erkanntes Ding sein kann: die Lampen des Raums, ein Schalter, der Licht oder Lampe heißt
// (an einer Steckdose nur über den Besitzer), Rollos, aber nie ein Garagentor, eine Tür oder ein Tor,
// Spieler; nichts, was HA versteckt, nichts eines anderen Raums.
func TestRaumKandidaten(t *testing.T) {
	s := func(id, name, dc string) ha.State {
		return ha.State{EntityID: id, Attributes: map[string]any{"friendly_name": name, "device_class": dc}}
	}
	states := []ha.State{s("light.a", "Deckenlicht", ""), s("switch.stehlampe", "Stehlampe", ""), s("switch.kaffee", "Kaffeemaschine", ""), s("cover.rollo", "Rollo", "shutter"),
		s("cover.tor", "Garagentor", "garage"), s("cover.tuer", "Tür", "door"), s("media_player.tv", "Fernseher", ""), s("light.versteckt", "Versteckt", ""),
		s("light.flur", "Flurlicht", ""), s("sensor.t", "Temperatur", "")}
	reg := ha.Registry{Rooms: map[string]string{}, AreaIDs: map[string]string{"Wohnzimmer": "wohnzimmer", "Flur": "flur"}, Hidden: map[string]bool{"light.versteckt": true}}
	for _, st := range states {
		reg.Rooms[st.EntityID] = map[bool]string{true: "Flur", false: "Wohnzimmer"}[st.EntityID == "light.flur"]
	}
	var got []string
	for _, k := range raumKandidaten(states, reg, "wohnzimmer") {
		got = append(got, k.ID+":"+k.Art)
	}
	if want := "light.a:licht switch.stehlampe:licht cover.rollo:rollo media_player.tv:medien"; strings.Join(got, " ") != want {
		t.Errorf("%v, want %s", got, want)
	}
}
