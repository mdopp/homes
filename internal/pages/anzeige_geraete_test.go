package pages

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/kinderbild"
)

// Ein Display schaltet nur Lampen, Rollläden und Steckdosen seines eigenen
// Raums: keine Tür, keine Garage, kein Schloss, nichts aus einem anderen Raum
// und nicht die Steckdose, an der ein Display lädt.
func TestAnzeigeGeraete(t *testing.T) {
	fake, cfg, _ := gastHaus(t)
	fake.ApplyCalls(true)
	klasse := func(k string) map[string]any { return map[string]any{"device_class": k} }
	var ents []map[string]any
	for _, x := range []struct {
		id, state string
		attr      map[string]any
		raum      string
	}{
		{"light.decke", "on", map[string]any{"brightness": 102.0}, "kueche"},
		{"light.anrichte", "off", nil, "kueche"},
		{"light.weg", "unavailable", nil, "kueche"},
		{"light.sofa", "on", nil, "wohn"},
		{"light.nirgends", "on", nil, ""},
		{"cover.rollladen", "open", klasse("shutter"), "kueche"},
		{"cover.verkehrt", "open", klasse("shutter"), "kueche"},
		{"cover.garage", "closed", klasse("garage"), "kueche"},
		{"cover.tor", "closed", klasse("gate"), "kueche"},
		{"cover.unbekannt", "closed", nil, "kueche"},
		{"lock.haustuer", "locked", nil, "kueche"},
		{"switch.kaffee", "off", klasse("outlet"), "kueche"},
		{"switch.laden", "off", klasse("outlet"), "kueche"},
		{"switch.kindersicherung", "off", nil, "kueche"},
	} {
		if x.attr == nil {
			x.attr = map[string]any{}
		}
		fake.Set(x.id, x.state, x.attr)
		e := map[string]any{"entity_id": x.id}
		if x.raum != "" {
			e["area_id"] = x.raum
		}
		ents = append(ents, e)
	}
	fake.SetRegistries([]map[string]any{{"area_id": "kueche", "name": "Küche"}, {"area_id": "wohn", "name": "Wohnzimmer"}}, nil, ents)
	cfg.HA = &ha.Client{URL: fake.URL, Token: "ha-token"}
	cfg.Inverted = map[string]bool{"cover.verkehrt": true}
	var err error
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	_, code, _ := cfg.Anzeigen.Anbieten("anna")
	a, _, err := cfg.Anzeigen.Einloesen(code)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Anzeigen.Stellen(a.ID, "Küche")
	cfg.Anzeigen.Stecken(a.ID, "switch.laden")
	a = cfg.Anzeigen.Alle()[0]
	reg, _ := cfg.HA.CachedRegistry(t.Context())
	lesen := func(raum string) (ids []string, an []string) {
		states, err := cfg.HA.States(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range anzeigeGeraete(cfg, states, reg, raum) {
			ids = append(ids, g.ID)
			if g.An {
				an = append(an, g.ID+" "+g.Wort)
			}
		}
		return
	}
	darf := []string{"light.anrichte", "light.decke", "cover.rollladen", "cover.verkehrt", "switch.kaffee"}
	ids, an := lesen("Küche")
	if !slices.Equal(ids, darf) {
		t.Errorf("%q", ids)
	}
	if len(an) != 2 || !strings.HasPrefix(an[0], "light.decke ") || !strings.HasSuffix(an[0], "40 %") || !strings.HasPrefix(an[1], "cover.rollladen ") {
		t.Errorf("on or open: %q", an)
	}
	if ids, _ := lesen(""); len(ids) != 0 {
		t.Errorf("a display without a room: %q", ids)
	}

	ctx := daheim.Erlaubt(t.Context())
	for _, id := range []string{"light.sofa", "light.nirgends", "cover.garage", "cover.tor", "cover.unbekannt", "lock.haustuer", "switch.laden", "switch.kindersicherung", "script.alles", ""} {
		vorher := len(fake.Calls())
		if err := anzeigeSchalten(ctx, cfg, a, id); !errors.Is(err, anzeige.ErrWeg) || len(fake.Calls()) != vorher {
			t.Errorf("%s: %v", id, err)
		}
	}
	if err := anzeigeSchalten(t.Context(), cfg, a, "light.decke"); err == nil {
		t.Error("switched without being at home")
	}
	// a reader's key: the room's lamps, all of them, and nothing else
	for _, x := range []struct {
		an   bool
		will string
	}{{true, "turn_on light.anrichte"}, {false, "turn_off light.anrichte turn_off light.decke"}, {true, "turn_on light.anrichte turn_on light.decke"}, {false, "turn_off light.anrichte turn_off light.decke"}} {
		vorher := len(fake.Calls())
		if err := anzeigeLicht(ctx, cfg, a, x.an); err != nil {
			t.Fatal(err)
		}
		var tat []string
		for _, c := range fake.Calls()[vorher:] {
			tat = append(tat, c.Service+" "+fmt.Sprint(c.Data["entity_id"]))
		}
		if got := strings.Join(tat, " "); got != x.will {
			t.Errorf("all lamps %v: %s", x.an, got)
		}
	}
	if err := anzeigeLicht(t.Context(), cfg, a, true); err == nil {
		t.Error("the key switches without being at home")
	}
	anzeigeSchalten(ctx, cfg, a, "light.decke") // on again, as before
	for id, will := range map[string]string{"light.decke": "turn_off", "light.anrichte": "turn_on", "switch.kaffee": "turn_on", "cover.rollladen": "close_cover", "cover.verkehrt": "close_cover"} {
		if err := anzeigeSchalten(ctx, cfg, a, id); err != nil {
			t.Fatal(id, err)
		}
		c := fake.Calls()[len(fake.Calls())-1]
		if c.Service != will || c.Data["entity_id"] != id {
			t.Errorf("%s: %s %v", id, c.Service, c.Data)
		}
	}

	b := raumBild(azAntwort{Raum: "Küche", Geraete: []azGeraet{{ID: "light.decke", Name: "Decke", Wort: "An", An: true}}}, time.Now())
	if len(b.Dinge) != 1 || b.Dinge[0] != (kinderbild.RaumDing{ID: "light.decke", Name: "Decke", Wort: "An", An: true}) || b.Geraete != "" {
		t.Errorf("%+v", b.Dinge)
	}
	if b = raumBild(azAntwort{Raum: "Küche", Stumm: []string{"haus"}}, time.Now()); b.Geraete != saysAnzeigeHaus {
		t.Errorf("no answer looks like nothing there: %q", b.Geraete)
	}
}
