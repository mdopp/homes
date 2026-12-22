package pages

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// rundgangBlattHaus is one floor: in the Wohnzimmer a colour lamp (on at
// 50 %), a lamp that only switches, a blind at 40 % (wired the wrong way
// round when inverted), the radio, a lock, the heating, the oven's plug and
// a fairy-light plug, a temperature, a window, a motion sensor, a battery
// sensor; in the Garage the garage door; Robert in the Wohnzimmer, his
// rooms Küche and Wohnzimmer matched; a lamp HA hides.
func rundgangBlattHaus(t *testing.T) (*hafake.HA, StartConfig) {
	t.Helper()
	fake, hc := house(t)
	fake.SetFloors([]map[string]any{{"floor_id": "erdgeschoss", "name": "Erdgeschoss"}})
	ents := []map[string]any{{"entity_id": "cover.garage", "area_id": "garage"}, {"entity_id": "light.versteckt", "area_id": "wohnzimmer", "hidden_by": "user"}}
	for _, id := range []string{"light.stehlampe", "light.flur", "cover.wohnzimmer", "media_player.radio", "lock.haustuer", "climate.heizung", "switch.backofen",
		"switch.lichterkette", "sensor.temperatur", "binary_sensor.fenster", "binary_sensor.bewegung", "sensor.akku"} {
		ents = append(ents, map[string]any{"entity_id": id, "area_id": "wohnzimmer"})
	}
	fake.SetRegistries([]map[string]any{{"area_id": "wohnzimmer", "name": "Wohnzimmer", "floor_id": "erdgeschoss"}, {"area_id": "garage", "name": "Garage", "floor_id": "erdgeschoss"},
		{"area_id": "kueche", "name": "Küche", "floor_id": "erdgeschoss"}}, nil, ents)
	fake.AddDeebot("wohnzimmer", time.Date(2026, 12, 13, 14, 0, 0, 0, time.UTC))
	fake.Set("light.stehlampe", "on", map[string]any{"friendly_name": "Stehlampe", "brightness": 127.5, "supported_color_modes": []any{"color_temp", "hs"}, "color_mode": "hs", "rgb_color": []any{255.0, 0.0, 0.0}})
	fake.Set("light.flur", "off", map[string]any{"friendly_name": "Flurlicht", "supported_color_modes": []any{"onoff"}})
	fake.Set("light.versteckt", "on", map[string]any{"friendly_name": "Versteckte Lampe", "brightness": 255.0})
	fake.Set("cover.wohnzimmer", "open", map[string]any{"friendly_name": "Wohnzimmerrollo", "device_class": "shutter", "supported_features": 15.0, "current_position": 40.0})
	fake.Set("cover.garage", "closed", map[string]any{"friendly_name": "Garagentor", "device_class": "garage", "supported_features": 15.0, "current_position": 0.0})
	fake.Set("media_player.radio", "paused", map[string]any{"friendly_name": "Radio", "supported_features": 1.0 + 4 + 16384})
	fake.Set("lock.haustuer", "locked", map[string]any{"friendly_name": "Haustür"})
	fake.Set("climate.heizung", "heat", map[string]any{"friendly_name": "Heizung", "current_temperature": 20.5, "temperature": 21.0})
	fake.Set("switch.backofen", "off", map[string]any{"friendly_name": "Steckdose Backofen", "device_class": "outlet"})
	fake.Set("switch.lichterkette", "off", map[string]any{"friendly_name": "Lichterkette", "device_class": "outlet"})
	fake.Set("sensor.temperatur", "21.5", map[string]any{"friendly_name": "Temperatur", "device_class": "temperature", "unit_of_measurement": "°C"})
	fake.Set("binary_sensor.fenster", "on", map[string]any{"friendly_name": "Fenster", "device_class": "window"})
	fake.Set("binary_sensor.bewegung", "off", map[string]any{"friendly_name": "Bewegung", "device_class": "motion"})
	fake.Set("sensor.akku", "80", map[string]any{"friendly_name": "Fernbedienung Batterie", "device_class": "battery", "unit_of_measurement": "%"})
	if err := haVon(fake).SetzeRaumzuordnung(daheim.Erlaubt(t.Context()), robert, map[string][]string{"kueche": {"422199614_1"}, "wohnzimmer": {"422199614_2"}}, nil); err != nil {
		t.Fatal(err)
	}
	return fake, StartConfig{HA: hc, Daten: t.TempDir()}
}

func rundgangGeraete(t *testing.T, cfg StartConfig) (map[string]rundgangGeraet, map[string]rundgangRaum, string) {
	t.Helper()
	rec := rundgangReq(t, cfg, "GET", RundgangPfad+".json", "", nil)
	var got rundgangJSON
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil || len(got.Etagen) != 1 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	ding, raum := map[string]rundgangGeraet{}, map[string]rundgangRaum{}
	for _, d := range got.Etagen[0].Geraete {
		ding[d.ID] = d
	}
	for _, r := range got.Etagen[0].Raeume {
		raum[r.ID] = r
	}
	return ding, raum, rec.Body.String()
}

func wieviel(p *int) int {
	if p == nil {
		return -1
	}
	return *p
}

// Was ein Tippen auf der Karte tut: eine Lampe, ein Schalter, ein Spieler
// schalten sofort; ein Rollo, ein Schloss, ein Tor, die Heizung, der
// Sauger, ein Sensor, ein Fenster und die Steckdose des Backofens öffnen
// nur ihr Blatt.
func TestRundgangTippen(t *testing.T) {
	_, cfg := rundgangBlattHaus(t)
	ding, _, _ := rundgangGeraete(t, cfg)
	for id, want := range map[string]string{"light.stehlampe": "schalten", "light.flur": "schalten", "switch.lichterkette": "schalten", "media_player.radio": "schalten",
		"cover.wohnzimmer": "blatt", "cover.garage": "blatt", "lock.haustuer": "blatt", "climate.heizung": "blatt", robert: "blatt",
		"sensor.temperatur": "blatt", "binary_sensor.fenster": "blatt", "binary_sensor.bewegung": "blatt", "switch.backofen": "blatt"} {
		if got := ding[id]; got.Tippen != want {
			t.Errorf("%s: tippen %q, want %q (%+v)", id, got.Tippen, want, got)
		}
	}
	for _, name := range []string{"Herd", "Heizlüfter", "Wasserkocher", "Bügeleisen", "Oven plug", "Space heater"} {
		if got := rundgangTippen(hafakeState("switch.x", name)); got != "blatt" {
			t.Errorf("%s: %s", name, got)
		}
	}
	if got := rundgangTippen(hafakeState("switch.x", "Ventilator")); got != "schalten" {
		t.Errorf("a fan: %s", got)
	}
}

// Was das Blatt eines Geräts zeigt und anbietet, wie Homes' eigene Seiten:
// die Helligkeit einer dimmbaren Lampe (auch aus: 0) und ihre Farbchips, keine bei einer, die nur schaltet; die
// Position eines Rollos, einstellbar, die eines Tors nicht; der Wert eines
// Sensors, ob ein Fenster offen ist, der Akku des Saugers; ein Schloss
// und ein Bewegungsmelder sind da, nie ein Batteriesensor, nie, was HA
// versteckt. Ein Raum nennt die Sauger, die ihn allein saugen.
func TestRundgangBlattFelder(t *testing.T) {
	fake, cfg := rundgangBlattHaus(t)
	ding, raum, body := rundgangGeraete(t, cfg)
	l := ding["light.stehlampe"]
	if !l.Dimmbar || wieviel(l.Hell) != 50 || !l.Farben || len(l.Farbwahl) != 10 || l.Farbwahl[0] != (rundgangFarbe{ID: "warmweiss", Name: "Warmweiß"}) {
		t.Errorf("the colour lamp: %+v", l)
	}
	if f := ding["light.flur"]; f.Dimmbar || f.Hell != nil || f.Farben || f.Farbwahl != nil {
		t.Errorf("a lamp that only switches: %+v", f)
	}
	if c := ding["cover.wohnzimmer"]; !c.Positionierbar || wieviel(c.Position) != 40 {
		t.Errorf("the blind: %+v", c)
	}
	if g := ding["cover.garage"]; g.Positionierbar || wieviel(g.Position) != 0 || !g.Tor {
		t.Errorf("the garage: %+v", g)
	}
	if s := ding["sensor.temperatur"]; s.Art != "sensor" || s.Wert != "21,5 °C" || s.Schaltbar {
		t.Errorf("the temperature: %+v", s)
	}
	if f := ding["binary_sensor.fenster"]; f.Art != "fenster" || f.Wert != "offen" || f.Schaltbar {
		t.Errorf("the window: %+v", f)
	}
	if b := ding["binary_sensor.bewegung"]; b.Art != "sensor" || b.Wert == "" || b.Schaltbar {
		t.Errorf("the motion sensor: %+v", b)
	}
	if s := ding["lock.haustuer"]; s.Art != "schloss" || s.Schaltbar {
		t.Errorf("the lock: %+v", s)
	}
	if v := ding[robert]; v.Art != "sauger" || wieviel(v.Akku) != 46 {
		t.Errorf("Robert: %+v", v)
	}
	for _, id := range []string{"sensor.akku", "light.versteckt", "sensor." + hafake.Deebot + "_batterie"} {
		if _, ok := ding[id]; ok {
			t.Errorf("%s is listed", id)
		}
	}
	if !reflect.DeepEqual(raum["kueche"].HierSaugen, []string{robert}) || !reflect.DeepEqual(raum["wohnzimmer"].HierSaugen, []string{robert}) || raum["garage"].HierSaugen != nil {
		t.Errorf("rooms: %+v", raum)
	}
	if strings.Contains(body, `"akku"`) && !strings.Contains(body, `"akku":46`) || !strings.Contains(body, `"tippen":"blatt"`) {
		t.Errorf("body: %s", body)
	}
	// a robot HA does not reach cleans no room alone
	fake.Set(robert, "unavailable", map[string]any{"friendly_name": "Robert", "supported_features": 13180.0 + 16384})
	if _, raum, _ := rundgangGeraete(t, cfg); raum["kueche"].HierSaugen != nil {
		t.Errorf("unreachable Robert: %+v", raum)
	}
	// a blind wired the wrong way round, as the family sees it
	cfg.Inverted = map[string]bool{"cover.wohnzimmer": true}
	if ding, _, _ := rundgangGeraete(t, cfg); wieviel(ding["cover.wohnzimmer"].Position) != 60 {
		t.Errorf("inverted: %+v", ding["cover.wohnzimmer"])
	}
}

func hafakeState(id, name string) ha.State {
	return ha.State{EntityID: id, Attributes: map[string]any{"friendly_name": name}}
}

// Jede Bedienung des Blatts macht genau den Aufruf, den Homes' eigene
// Seite macht, für die genannte Person, mit ihrer Zeile im Journal, und
// sagt das Gerät danach.
func TestRundgangTun(t *testing.T) {
	for _, c := range []struct{ body, want string }{
		{`{"geraet":"light.stehlampe","person":"anna","tun":"hell","wert":75}`, "light.turn_on light.stehlampe brightness_pct=75"},
		{`{"geraet":"light.stehlampe","person":"anna","tun":"hell","wert":0}`, "light.turn_off light.stehlampe"},
		{`{"geraet":"light.stehlampe","person":"anna","tun":"farbe","wert":"blau"}`, "light.turn_on light.stehlampe rgb_color=[0 0 255]"},
		{`{"geraet":"light.stehlampe","person":"anna","tun":"farbe","wert":"warmweiss"}`, "light.turn_on light.stehlampe color_temp_kelvin=2700"},
		{`{"geraet":"cover.wohnzimmer","person":"anna","tun":"auf"}`, "cover.open_cover cover.wohnzimmer"},
		{`{"geraet":"cover.wohnzimmer","person":"anna","tun":"zu","wert":null}`, "cover.close_cover cover.wohnzimmer"},
		{`{"geraet":"cover.wohnzimmer","person":"anna","tun":"stopp"}`, "cover.stop_cover cover.wohnzimmer"},
		{`{"geraet":"cover.wohnzimmer","person":"anna","tun":"position","wert":30}`, "cover.set_cover_position cover.wohnzimmer position=30"},
		{`{"geraet":"cover.garage","person":"anna","tun":"zu"}`, "cover.close_cover cover.garage"},
		{`{"geraet":"cover.garage","person":"anna","tun":"stopp"}`, "cover.stop_cover cover.garage"},
		{`{"geraet":"` + robert + `","person":"anna","tun":"saugen"}`, "vacuum.start " + robert},
		{`{"geraet":"` + robert + `","person":"anna","tun":"station"}`, "vacuum.return_to_base " + robert},
		{`{"geraet":"` + robert + `","person":"anna","tun":"pause"}`, "vacuum.pause " + robert},
		{`{"geraet":"` + robert + `","person":"anna","tun":"hier_saugen","wert":"kueche"}`, "vacuum.clean_area " + robert + " cleaning_area_id=[kueche]"},
		{`{"geraet":"light.flur","person":"anna"}`, "light.turn_on light.flur"},
	} {
		fake, cfg := rundgangBlattHaus(t)
		rec := rundgangReq(t, cfg, "POST", RundgangPfad+"/schalten", c.body, nil)
		var got struct {
			Satz   string         `json:"satz"`
			Geraet rundgangGeraet `json:"geraet"`
		}
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &got) != nil || got.Satz == "" || !strings.Contains(c.body, got.Geraet.ID) || got.Geraet.Tippen == "" {
			t.Errorf("%s: %d %s", c.body, rec.Code, rec.Body)
		}
		if s := aufrufe(fake); s != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.body, s, c.want)
		}
		if strings.Contains(c.body, robert) && wieviel(got.Geraet.Akku) != 46 {
			t.Errorf("Robert's battery after: %s", rec.Body)
		}
	}
	// the blind wired the wrong way round: Auf is HA's close, a position 100 − the sheet's
	fake, cfg := rundgangBlattHaus(t)
	cfg.Inverted = map[string]bool{"cover.wohnzimmer": true}
	rundgangReq(t, cfg, "POST", RundgangPfad+"/schalten", `{"geraet":"cover.wohnzimmer","person":"anna","tun":"auf"}`, nil)
	rundgangReq(t, cfg, "POST", RundgangPfad+"/schalten", `{"geraet":"cover.wohnzimmer","person":"anna","tun":"position","wert":30}`, nil)
	if s := aufrufe(fake); s != "cover.close_cover cover.wohnzimmer; cover.set_cover_position cover.wohnzimmer position=70" {
		t.Errorf("inverted: %s", s)
	}
}

// aufrufe are the calls HA heard, each with its data but the entity.
func aufrufe(fake *hafake.HA) string {
	var out []string
	for _, c := range fake.Calls() {
		s := c.Domain + "." + c.Service + " " + c.Data["entity_id"].(string)
		for _, k := range []string{"brightness_pct", "rgb_color", "color_temp_kelvin", "position", "cleaning_area_id"} {
			if v, ok := c.Data[k]; ok {
				s += " " + k + "=" + strings.ReplaceAll(strings.Trim(jsonOf(v), `"`), ",", " ")
			}
		}
		out = append(out, s)
	}
	return strings.Join(out, "; ")
}

func jsonOf(v any) string {
	b, _ := json.Marshal(v)
	return strings.ReplaceAll(string(b), `"`, "")
}

// Was Homes' Seiten nicht dürfen, darf der Rundgang nicht: ohne Person;
// was HA versteckt; ein Garagentor auf oder auf eine Position (dort fragt
// Homes vorher); ein Schloss; eine Bedienung, die zum Gerät nicht passt
// (eine Farbe für eine Lampe ohne Farben, eine Helligkeit für eine, die
// nicht dimmt, ein Raum, den der Sauger nicht kennt): 403 mit einem Satz.
// Ein unbekanntes tun oder ein wert falscher Art oder außerhalb 0–100:
// 400 mit einem Satz. HA hört nie etwas davon.
func TestRundgangTunVerweigert(t *testing.T) {
	fake, cfg := rundgangBlattHaus(t)
	for _, c := range []struct {
		body string
		code int
		satz string
	}{
		{`{"geraet":"light.stehlampe","tun":"hell","wert":50}`, 403, saysRundgangWer},
		{`{"geraet":"light.stehlampe","person":"anna mit leerzeichen","tun":"hell","wert":50}`, 403, saysRundgangWer},
		{`{"geraet":"light.versteckt","person":"anna","tun":"hell","wert":50}`, 403, saysRundgangNicht},
		{`{"geraet":"light.versteckt","person":"anna"}`, 403, saysRundgangNicht},
		{`{"geraet":"cover.garage","person":"anna","tun":"auf"}`, 403, saysRundgangTor},
		{`{"geraet":"cover.garage","person":"anna","tun":"position","wert":100}`, 403, saysRundgangTor},
		{`{"geraet":"cover.garage","person":"anna"}`, 403, saysRundgangTor},
		{`{"geraet":"lock.haustuer","person":"anna","tun":"auf"}`, 403, saysRundgangNicht},
		{`{"geraet":"lock.haustuer","person":"anna"}`, 403, saysRundgangNicht},
		{`{"geraet":"climate.heizung","person":"anna","tun":"hell","wert":50}`, 403, saysRundgangNicht},
		{`{"geraet":"light.flur","person":"anna","tun":"hell","wert":50}`, 403, saysRundgangNicht},
		{`{"geraet":"light.flur","person":"anna","tun":"farbe","wert":"rot"}`, 403, saysRundgangNicht},
		{`{"geraet":"light.stehlampe","person":"anna","tun":"farbe","wert":"tuerkis"}`, 403, saysRundgangNicht},
		{`{"geraet":"cover.wohnzimmer","person":"anna","tun":"saugen"}`, 403, saysRundgangNicht},
		{`{"geraet":"` + robert + `","person":"anna","tun":"hier_saugen","wert":"garage"}`, 403, saysRundgangNicht},
		{`{"geraet":"sensor.temperatur","person":"anna"}`, 403, saysRundgangNicht},
		{`{"geraet":"light.stehlampe","person":"anna","tun":"blinken"}`, 400, "Das kann der Rundgang nicht."},
		{`{"geraet":"light.stehlampe","person":"anna","tun":"hell","wert":101}`, 400, "Dieser Wert passt hier nicht."},
		{`{"geraet":"light.stehlampe","person":"anna","tun":"hell","wert":-1}`, 400, "Dieser Wert passt hier nicht."},
		{`{"geraet":"light.stehlampe","person":"anna","tun":"hell","wert":12.5}`, 400, "Dieser Wert passt hier nicht."},
		{`{"geraet":"light.stehlampe","person":"anna","tun":"hell","wert":"50"}`, 400, "Dieser Wert passt hier nicht."},
		{`{"geraet":"light.stehlampe","person":"anna","tun":"hell"}`, 400, "Dieser Wert passt hier nicht."},
		{`{"geraet":"light.stehlampe","person":"anna","tun":"farbe","wert":3}`, 400, "Dieser Wert passt hier nicht."},
		{`{"geraet":"cover.wohnzimmer","person":"anna","tun":"auf","wert":50}`, 400, "Dieser Wert passt hier nicht."},
		{`{"geraet":"cover.wohnzimmer","person":"anna","wert":50}`, 400, "Dieser Wert passt hier nicht."},
		{`{"geraet":"` + robert + `","person":"anna","tun":"hier_saugen","wert":""}`, 400, "Dieser Wert passt hier nicht."},
	} {
		rec := rundgangReq(t, cfg, "POST", RundgangPfad+"/schalten", c.body, nil)
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), `"satz":"`+c.satz+`"`) {
			t.Errorf("%s: %d %s", c.body, rec.Code, rec.Body)
		}
	}
	if len(fake.Calls()) != 0 {
		t.Fatalf("HA heard %v", calls(fake))
	}
	rec := rundgangReq(t, cfg, "POST", RundgangPfad+"/schalten", `{"geraet":"light.stehlampe","person":"anna","tun":"blinken"}`, map[string]string{"Accept-Language": "fr"})
	if !strings.Contains(rec.Body.String(), "La visite ne peut pas faire cela.") {
		t.Errorf("in French: %s", rec.Body)
	}
	// HA that does not answer the call: Homes' sentence, 502
	fake.FailCalls(500)
	if rec := rundgangReq(t, cfg, "POST", RundgangPfad+"/schalten", `{"geraet":"light.stehlampe","person":"anna","tun":"hell","wert":20}`, nil); rec.Code != 502 || !strings.Contains(rec.Body.String(), saysSwitchFailed) {
		t.Errorf("failed: %d %s", rec.Code, rec.Body)
	}
}
