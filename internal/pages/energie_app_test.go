package pages

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/energie"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// statDays gives a statistic one value a day, noon in Berlin, on the days
// from from to to (exclusive), what perDay says for each.
func statDays(t *testing.T, fake *hafake.HA, id string, from, to time.Time, perDay func(time.Time) float64, today []hafake.Stat) {
	t.Helper()
	var pts []hafake.Stat
	for d := from; d.Before(to); d = d.AddDate(0, 0, 1) {
		pts = append(pts, hafake.Stat{Start: d.Add(12 * time.Hour), Change: perDay(d)})
	}
	fake.SetStatistics(id, append(pts, today...))
}

// todayHours is today until 10:00 (startNow), each hour what each says.
func todayHours(t *testing.T, each float64) []hafake.Stat {
	var out []hafake.Stat
	d := time.Date(2026, 10, 14, 0, 0, 0, 0, berlin(t))
	for h := 0; h < 10; h++ {
		out = append(out, hafake.Stat{Start: d.Add(time.Duration(h) * time.Hour), Change: each})
	}
	return out
}

// the owner's house (haus#65): SENEC's counters, its long-term statistics
// from 2 June 2026 on (the restore); Bezug 2 kWh a day until September,
// 3 in October; the sun 10, of which 6 went into the grid
func senecSince2June(t *testing.T, fake *hafake.HA) StartConfig {
	t.Helper()
	loc := berlin(t)
	kwh := map[string]any{"device_class": "energy", "unit_of_measurement": "kWh", "state_class": "total_increasing"}
	fake.Set("sensor.senec_grid_import_energy", "1803", kwh)
	fake.Set("sensor.senec_grid_export_energy", "2306", kwh)
	fake.Set("sensor.senec_solar_energy", "5012", kwh)
	from, today := time.Date(2026, 6, 2, 0, 0, 0, 0, loc), time.Date(2026, 10, 14, 0, 0, 0, 0, loc)
	statDays(t, fake, "sensor.senec_grid_import_energy", from, today, func(d time.Time) float64 {
		if d.Month() == time.October {
			return 3
		}
		return 2
	}, todayHours(t, 0.2))
	statDays(t, fake, "sensor.senec_grid_export_energy", from, today, func(time.Time) float64 { return 6 }, todayHours(t, 0.1))
	statDays(t, fake, "sensor.senec_solar_energy", from, today, func(time.Time) float64 { return 10 }, todayHours(t, 0.3))
	return StartConfig{Energy: energie.Map{Stats: energie.Stats{Bezug: "sensor.senec_grid_import_energy",
		Einspeisung: "sensor.senec_grid_export_energy", Solar: "sensor.senec_solar_energy"}}}
}

// flowLegs sets the four flow legs (W) by the fallback's friendly names;
// "" leaves a leg out.
func flowLegs(t *testing.T, fake *hafake.HA, pv, house, grid, battery string) {
	t.Helper()
	power := func(name string) map[string]any {
		return map[string]any{"friendly_name": name, "device_class": "power", "unit_of_measurement": "W"}
	}
	for _, l := range []struct{ id, v, name string }{{"sensor.pv", pv, "Aktuell erzeugter PV-Strom"}, {"sensor.haus", house, "Aktueller Hausverbrauch"},
		{"sensor.netz", grid, "Aktuelle Netz Leistung"}, {"sensor.akku", battery, "Aktuelle Akku Leistung"}} {
		if l.v != "" {
			fake.Set(l.id, l.v, power(l.name))
		}
	}
}

// a house as the fallback finds it, by friendly name: the four flow legs
// and the five counters, each counter with today's history since
// midnight (startNow is 14 Oct 10:00 in Berlin)
func energyHouse(t *testing.T, fake *hafake.HA) {
	t.Helper()
	power := func(name string) map[string]any {
		return map[string]any{"friendly_name": name, "device_class": "power", "unit_of_measurement": "W"}
	}
	kwh := func(name string) map[string]any {
		return map[string]any{"friendly_name": name, "device_class": "energy", "unit_of_measurement": "kWh"}
	}
	fake.Set("sensor.pv", "3420", power("Aktuell erzeugter PV-Strom"))
	fake.Set("sensor.haus", "1180", power("Aktueller Hausverbrauch"))
	fake.Set("sensor.netz", "-1840", power("Aktuelle Netz Leistung"))
	fake.Set("sensor.akku", "400", power("Aktuelle Akku Leistung"))
	fake.Set("sensor.kuehlschrank", "80", power("Kühlschrank"))
	fake.Set("sensor.pv_total", "5012.4", kwh("PV Erzeugung"))
	fake.Set("sensor.einsp_total", "2306", kwh("Netzeinspeisung"))
	fake.Set("sensor.bezug_total", "1803.1", kwh("Netzbezug"))
	fake.Set("sensor.akku_laden", "700.5", kwh("Batterie laden"))
	fake.Set("sensor.akku_entladen", "650.2", kwh("Batterie entladen"))
	at := func(state, when string) map[string]any { return map[string]any{"state": state, "last_changed": when} }
	fake.SetHistory("sensor.pv_total", []map[string]any{at("5000", "2026-10-13T22:00:00Z"), at("5006.1", "2026-10-14T06:00:00Z")})         // +12,4
	fake.SetHistory("sensor.einsp_total", []map[string]any{at("2300", "2026-10-13T22:00:00Z")})                                            // +6
	fake.SetHistory("sensor.bezug_total", []map[string]any{at("1800", "2026-10-13T22:00:00Z"), at("unavailable", "2026-10-14T01:00:00Z")}) // +3,1
	fake.SetHistory("sensor.akku_laden", []map[string]any{at("698", "2026-10-13T22:00:00Z")})                                              // +2,5
	fake.SetHistory("sensor.akku_entladen", []map[string]any{at("648", "2026-10-13T22:00:00Z")})                                           // +2,2
}

// energieText is the app's Energie for one span, a line for each thing it draws: a picture
// („= “), its nodes and its ways with their share, the bars that have something to say
// („| “, the chosen one „> “), the comparisons („# “).
func energieText(t *testing.T, cfg StartConfig, zeitraum string) string {
	t.Helper()
	rec := httptest.NewRecorder()
	cfg.Loc = berlin(t)
	if cfg.Now == nil {
		cfg.Now = func() time.Time { return startNow(t) }
	}
	EnergieApp(cfg)(rec, httptest.NewRequest("GET", "/napi/energie?zeitraum="+zeitraum, nil), "anna")
	var a enAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil || rec.Code != 200 {
		t.Fatalf("%d %v %s", rec.Code, err, rec.Body.String())
	}
	var b strings.Builder
	zeile := func(form string, was ...any) { fmt.Fprintf(&b, form+"\n", was...) }
	zeile("! %s", a.Hinweis)
	for _, f := range []*enFluss{a.Jetzt, a.Summe} {
		if f == nil {
			continue
		}
		zeile("= %s · %s", f.Titel, f.Autarkie)
		for _, k := range f.Knoten {
			voll := ""
			if k.Voll != nil {
				voll = fmt.Sprintf(" %.0f %%", *k.Voll)
			}
			zeile("%s: %s · %s · %s%s", k.ID, k.Zahl, k.Text, k.Mehr, voll)
		}
		for _, w := range f.Wege {
			zeile("%s→%s %.2f", w.Von, w.Nach, w.Teil)
		}
	}
	for i, x := range a.Balken {
		vor := "|"
		if i == a.Wahl {
			vor = ">"
		}
		gesch, jahr := "", ""
		if len(x.Geschaetzt) > 0 {
			gesch = fmt.Sprintf(" geschätzt %.1f", x.Geschaetzt["bezug"])
		}
		if x.Vorjahr != nil {
			jahr = fmt.Sprintf(" vorjahr %.1f", *x.Vorjahr)
		}
		zeile("%s %s: %s · %s%s%s", vor, x.Lang, x.Haus, x.Dinge, gesch, jahr)
	}
	for _, v := range a.Vergleich {
		zeile("# %s: %s", v.Titel, v.Text)
		for _, z := range v.Zeilen {
			gut := ""
			if z.Gut != nil {
				gut = map[bool]string{true: " gut", false: " schlecht"}[*z.Gut]
			}
			zeile("%s: %s · %s%s · %s", z.Name, z.Zahl, z.Gegen, gut, z.Text)
		}
	}
	return b.String()
}

// The picture of now (owner 2026-10-22, 2026-11-03): the sun into the house first, then into the
// battery, then into the grid; what the house needs beyond that from the battery, then from the
// grid; only the ways the power takes, the strongest 1. Words, never a sign to decode.
func TestEnergieAppJetzt(t *testing.T) {
	for _, c := range []struct {
		name, pv, house, grid, bat string
		want, not                  []string
	}{
		{"a sunny noon", "4000", "1500", "-1500", "1000",
			[]string{"solar: 4 kW · Solar erzeugt", "haus: 1,5 kW · Haus verbraucht", "netz: 1,5 kW · ins Netz", "akku: 1 kW · Akku lädt", "solar→haus 1.00\nsolar→akku 0.67\nsolar→netz 1.00\n"},
			[]string{"netz→", "akku→"}},
		{"a night", "0", "400", "400", "0", []string{"netz→haus 1.00", "netz: 400 W · aus dem Netz", "akku: 0 W · Akku ruht"}, []string{"solar→"}},
		{"an evening on the battery", "300", "1200", "100", "-800", []string{"solar→haus 0.38\nakku→haus 1.00\nnetz→haus 0.12\n", "akku: 800 W · Akku entlädt"}, []string{"solar→netz", "solar→akku"}},
		{"the grid charges the battery", "0", "300", "1300", "1000", []string{"netz→haus 0.30", "netz→akku 1.00"}, []string{"solar→", "akku→"}},
		{"the grid resting", "500", "500", "0", "0", []string{"solar→haus 1.00", "netz: 0 W · Netz ruht"}, nil},
		{"a leg out of reach, never a zero", "2000", "800", "-1200", "unavailable", []string{"akku:  · Akku nicht erreichbar", "solar: 2 kW"}, []string{"→", "Akku lädt", "Akku ruht"}},
		{"a house without a battery", "2000", "800", "-1200", "", []string{"solar→haus 0.67\nsolar→netz 1.00\n"}, []string{"akku", "Akku"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			fake, hc := house(t)
			flowLegs(t, fake, c.pv, c.house, c.grid, c.bat)
			got := energieText(t, StartConfig{HA: hc}, "tag")
			mustContain(t, got, append(c.want, "= Jetzt")...)
			mustNotContain(t, got, append(c.not, "Eigenverbrauch", "sensor.")...)
		})
	}
	// how full the battery is, 0 to 100
	fake, hc := house(t)
	flowLegs(t, fake, "0", "300", "300", "0")
	fake.Set("sensor.soc", "83", map[string]any{"friendly_name": "Akku-Füllstand in Prozent", "device_class": "battery", "unit_of_measurement": "%"})
	mustContain(t, energieText(t, StartConfig{HA: hc}, "tag"), "akku: 0 W · Akku ruht ·  83 %")
	// MW as HA may send it, a reading that is no number
	unit := func(name, u string) map[string]any {
		return map[string]any{"friendly_name": name, "device_class": "power", "unit_of_measurement": u}
	}
	fake.Set("sensor.pv", "Inf", unit("Aktuell erzeugter PV-Strom", "W"))
	fake.Set("sensor.haus", "0.0012", unit("Aktueller Hausverbrauch", "MW"))
	fake.Set("sensor.netz", "-0.4", unit("Aktuelle Netz Leistung", "W"))
	fake.Set("sensor.akku", "999.6", unit("Aktuelle Akku Leistung", "W"))
	mustContain(t, energieText(t, StartConfig{HA: hc}, "tag"), "solar:  · Solar unbekannt", "haus: 1,2 kW", "netz: 0 W · Netz ruht", "akku: 1 kW · Akku lädt")
	// the template's sensors count, not the friendly names
	fake.Set("sensor.inverter", "2500", unit("Inverter", "W"))
	got := energieText(t, StartConfig{HA: hc, Energy: energie.Map{Flow: map[string]string{"pv": "sensor.inverter"}}}, "tag")
	mustContain(t, got, "solar: 2,5 kW")
	mustNotContain(t, got, "haus:", "netz:")
}

// haus#65: the history from HA's long-term statistics by hour, day and month: each span's sums as
// the same picture in kWh with its Autarkie, each bar's own line, the latest with values chosen.
func TestEnergieAppVerlauf(t *testing.T) {
	fake, hc := house(t)
	cfg := senecSince2June(t, fake)
	cfg.HA = hc
	tag := energieText(t, cfg, "tag")
	mustContain(t, tag, "= Heute bis jetzt · 50\u00a0%", "solar: 3 kWh", "haus: 4 kWh", "netz: 2 kWh · aus dem Netz · 1 kWh ins Netz", "solar→haus 1.00\nsolar→netz 0.50\nnetz→haus 1.00\n",
		"\n> 9–10 Uhr: 0,4 kWh verbraucht · 0,2 direkt von der Sonne · 0,2 aus dem Netz · 0,1 ins Netz", "\n| 23–24 Uhr: noch keine Werte")
	mustNotContain(t, tag, "akku", "sensor.")
	periods := map[string]bool{}
	for _, a := range fake.StatisticsAsked() {
		periods[a["period"].(string)] = true
		if units, _ := a["units"].(map[string]any); units["energy"] != "kWh" {
			t.Errorf("asked without kWh: %v", a)
		}
	}
	if !periods["hour"] || !periods["day"] {
		t.Fatalf("asked %v, want the day by the hour and the days", periods)
	}
	mustContain(t, energieText(t, cfg, "woche"), "= Die letzten sieben Tage", "solar: 63 kWh", "netz: 20 kWh", // Bezug 6×3+2, Solar 6×10+3
		"\n| Dienstag, 13. Oktober: 7 kWh verbraucht · 4 direkt von der Sonne · 3 aus dem Netz · 6 ins Netz", "\n> Mittwoch, 14. Oktober: 4 kWh")
	mustContain(t, energieText(t, cfg, "monat"), "= Oktober 2026 bis heute · 57\u00a0%", "solar: 133 kWh", "haus: 95 kWh", "netz: 41 kWh · aus dem Netz · 79 kWh ins Netz", // Bezug 13×3+2
		"\n| 31. Oktober: noch keine Werte ·  geschätzt 2.1\n")
	mustContain(t, energieText(t, cfg, "jahr"), "= Das Jahr 2026 bis heute", "solar: 1.343 kWh", "netz: 283 kWh", // Bezug 121×2 + 13×3 + 2
		"\n| Januar 2026: noch keine Werte · \n", "\n> Oktober 2026: 95 kWh", "geschätzt 35.7\n| November 2026: noch keine Werte ·  geschätzt 62.9\n")
	// nothing to compare yet is said once, from when it can be, never as a zero; the forecast is an estimate:
	// 281 kWh in 134 days, the 79 left at that mean: 446,7
	mustContain(t, tag, "# Dieser Monat und der im Vorjahr: Vergleich ab Juni 2027\n# Das Jahr bis heute und das Vorjahr: Vergleich ab Juni 2027\n# Prognose bis Jahresende 2026 (geschätzt): ",
		"der Rest geschätzt nach dem Tagesmittel bisher · gezählt ab dem 2. Juni", "Erzeugt: etwa 2.130 kWh", "Netzbezug: etwa 447 kWh ·  · bisher 281 kWh")
	mustNotContain(t, tag, "Vormonat")
}

// A bar's battery and its three hungriest devices with the rest, never a part of another device;
// a month's as the sum of its days.
func TestEnergieAppAkkuUndGeraete(t *testing.T) {
	fake, hc := house(t)
	cfg := senecSince2June(t, fake)
	cfg.HA = hc
	fake.SetEnergyPrefs(map[string]any{
		"energy_sources": []any{map[string]any{"type": "battery", "stat_energy_from": "sensor.akku_aus", "stat_energy_to": "sensor.akku_ein"}},
		"device_consumption": []any{
			map[string]any{"stat_consumption": "sensor.wp_energie", "name": "Wärmepumpe"}, map[string]any{"stat_consumption": "sensor.trockner", "name": "Trockner"},
			map[string]any{"stat_consumption": "sensor.kuehl", "name": "Kühlschrank"}, map[string]any{"stat_consumption": "sensor.router", "name": "Router"},
			map[string]any{"stat_consumption": "sensor.dose", "name": "Dose", "included_in_stat": "sensor.wp_energie"},
		},
	})
	loc := berlin(t)
	nine, first := time.Date(2026, 10, 14, 9, 0, 0, 0, loc), time.Date(2026, 10, 1, 12, 0, 0, 0, loc)
	for id, v := range map[string]float64{"sensor.akku_ein": 0.1, "sensor.trockner": 0.2, "sensor.kuehl": 0.05, "sensor.router": 0.02, "sensor.dose": 0.25} {
		fake.SetStatistics(id, []hafake.Stat{{Start: nine, Change: v}})
	}
	fake.SetStatistics("sensor.akku_aus", []hafake.Stat{{Start: first, Change: 1}, {Start: nine, Change: 0.3}})
	fake.SetStatistics("sensor.wp_energie", []hafake.Stat{{Start: first, Change: 2}, {Start: nine, Change: 0.3}})
	tag := energieText(t, cfg, "tag")
	mustContain(t, tag, "> 9–10 Uhr: 0,6 kWh verbraucht · 0,1 direkt von der Sonne · 0,3 aus dem Akku · 0,2 aus dem Netz · 0,1 ins Netz · 0,1 in den Akku · Wärmepumpe 0,3 kWh · Trockner 0,2 kWh · Kühlschrank 0,05 kWh · Rest 0,05 kWh\n",
		"| 8–9 Uhr: 0,4 kWh verbraucht · 0,2 direkt von der Sonne · 0,2 aus dem Netz · 0,1 ins Netz · \n")
	mustNotContain(t, tag, "Dose", "Router")
	mustContain(t, energieText(t, cfg, "jahr"), "> Oktober 2026: 96,2 kWh verbraucht · 53,9 direkt von der Sonne · 1,3 aus dem Akku · 41 aus dem Netz · 79 ins Netz · 0,1 in den Akku · Wärmepumpe 2,3 kWh · ")
}

// Against last year: more made is good, more from the grid bad, more into it neither; whole days
// only; the forecast takes the rest of the year as it came last year.
func TestEnergieAppVergleich(t *testing.T) {
	loc := berlin(t)
	from, to := time.Date(2025, 1, 1, 0, 0, 0, 0, loc), time.Date(2026, 10, 14, 0, 0, 0, 0, loc)
	for _, c := range []struct {
		name         string
		before, then [3]float64 // solar, einsp, bezug a day, in 2025 and in 2026
		want         []string
	}{
		{"more of everything", [3]float64{10, 6, 2}, [3]float64{12, 7, 3}, []string{"Netzbezug: 39 kWh · +50 % · schlechter schlecht · Vorjahr 26 kWh", "Erzeugt: 156 kWh · +20 % · besser gut · Vorjahr 130 kWh", "Ins Netz: 91 kWh · +17 % · "}},
		{"less of everything", [3]float64{12, 7, 3}, [3]float64{10, 6, 2}, []string{"Netzbezug: 26 kWh · −33 % · besser gut", "Erzeugt: 130 kWh · −17 % · schlechter schlecht", "Ins Netz: 78 kWh · −14 % · "}},
	} {
		t.Run(c.name, func(t *testing.T) {
			fake, hc := house(t)
			for i, id := range []string{"sensor.solar", "sensor.einsp", "sensor.bezug"} {
				statDays(t, fake, id, from, to, func(d time.Time) float64 {
					return map[bool]float64{true: c.then[i], false: c.before[i]}[d.Year() == 2026]
				}, nil)
			}
			cfg := StartConfig{HA: hc, Energy: energie.Map{Stats: energie.Stats{Solar: "sensor.solar", Einspeisung: "sensor.einsp", Bezug: "sensor.bezug"}}}
			mustContain(t, energieText(t, cfg, "monat"), append(c.want, "# Dieser Monat und der im Vorjahr: Verglichen mit Oktober 2025 bis zum 13.\n")...)
		})
	}
	fake, hc := house(t)
	statDays(t, fake, "sensor.bezug", from, to, func(d time.Time) float64 { return float64(d.Year() - 2024) }, nil) // 1 a day in 2025, 2 in 2026
	jahr := energieText(t, StartConfig{HA: hc, Energy: energie.Map{Stats: energie.Stats{Bezug: "sensor.bezug"}}}, "jahr")
	mustContain(t, jahr, "Netzbezug: 26 kWh · +100 % · schlechter schlecht · Vorjahr 13 kWh", "# Das Jahr bis heute und das Vorjahr: Verglichen mit 2025 bis zum 13. Oktober\nNetzbezug: 572 kWh",
		"der Rest geschätzt wie im Vorjahr\nNetzbezug: etwa 651 kWh · +78 % · schlechter schlecht · bisher 572 kWh · 2025: 365 kWh") // the rest as last year's 79 days
	mustNotContain(t, jahr, "Erzeugt", "Ins Netz", "= Das Jahr 2026 bis heute · 0") // only Bezug is counted: no other series, no Autarkie
}

// What is missing is one plain sentence and leaks nothing of HA; what is there stays.
func TestEnergieAppSagtWasFehlt(t *testing.T) {
	fake, hc := house(t)
	fake.Set("light.flur", "on", map[string]any{"friendly_name": "Flurlicht"})
	mustContain(t, energieText(t, StartConfig{HA: hc}, "tag"), "! Für dieses Haus ist noch kein Stromzähler eingerichtet.\n")
	energyHouse(t, fake)
	fake.StatisticsDown(true)
	got := energieText(t, StartConfig{HA: hc}, "tag")
	mustContain(t, got, "! Der Verlauf lässt sich gerade nicht lesen.\n", "haus: 1,2 kW")
	mustNotLeak(t, got, "recorder")
	fake.StatisticsDown(false)
	got = energieText(t, StartConfig{HA: hc}, "tag")
	mustContain(t, got, "! Für diese Zähler gibt es noch keinen Verlauf.")
	mustNotContain(t, got, "Vergleich", "|")
	fake.Down(true)
	got = energieText(t, StartConfig{HA: hc}, "tag")
	mustContain(t, got, "! Die Stromzähler antworten gerade nicht.\n")
	mustNotContain(t, got, "kW", "eingerichtet")
}
