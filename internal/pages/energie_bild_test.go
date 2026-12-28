package pages

import (
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/energie"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// zweiTage is a house with the sun and the grid from January 2025 on, one
// kWh of each a day in 2025, two and one in 2026, and yesterday's hours; today's until bis.
func zweiTage(t *testing.T, fake *hafake.HA, bis int) StartConfig {
	t.Helper()
	loc := berlin(t)
	kwh := map[string]any{"device_class": "energy", "unit_of_measurement": "kWh", "state_class": "total_increasing"}
	today := time.Date(2026, 10, 14, 0, 0, 0, 0, loc)
	for id, je := range map[string]float64{"sensor.sonne": 2, "sensor.bezug": 1, "sensor.einsp": 1} {
		fake.Set(id, "100", kwh)
		var std []hafake.Stat
		for h := 0; h < 24; h++ {
			v := 0.1
			if id == "sensor.sonne" {
				v = 0.4
			}
			std = append(std, hafake.Stat{Start: today.AddDate(0, 0, -1).Add(time.Duration(h) * time.Hour), Change: v})
			if h < bis {
				std = append(std, hafake.Stat{Start: today.Add(time.Duration(h) * time.Hour), Change: v / 2})
			}
		}
		statDays(t, fake, id, time.Date(2025, 1, 1, 0, 0, 0, 0, loc), today.AddDate(0, 0, -1), func(d time.Time) float64 {
			if d.Year() == 2025 {
				return 1
			}
			return je
		}, std)
	}
	return StartConfig{Loc: loc, Energy: energie.Map{Stats: energie.Stats{Bezug: "sensor.bezug", Einspeisung: "sensor.einsp", Solar: "sensor.sonne"}}}
}

func energieAntwort(t *testing.T, cfg StartConfig, view string, now time.Time) enAntwort {
	t.Helper()
	cfg.Now = func() time.Time { return now }
	var a enAntwort
	if code, roh := appRuf(t, EnergieApp(cfg), "/napi/energie?zeitraum="+view, "", "", &a); code != 200 {
		t.Fatalf("%d %s", code, roh)
	}
	return a
}

func nah(a, b float64) bool { return a-b < 0.001 && b-a < 0.001 }

// The day runs from midnight to midnight, with yesterday behind it (owner
// 2026-12-28); an hour still to come says yesterday's.
func TestEnergieAppTagMitGestern(t *testing.T) {
	fake, hc := house(t)
	cfg := zweiTage(t, fake, 10)
	cfg.HA = hc
	a := energieAntwort(t, cfg, "tag", time.Date(2026, 10, 14, 10, 0, 0, 0, berlin(t)))
	if len(a.Balken) != 24 || !nah(a.Balken[9].KWh["solar"], 0.15) || !nah(a.Balken[9].Gestern["solar"], 0.3) ||
		len(a.Balken[15].KWh) != 0 || !nah(a.Balken[15].Gestern["einsp"], 0.1) {
		t.Fatalf("the bars: %+v", a.Balken)
	}
	if b := a.Balken[9]; b.Satz != "9–10 Uhr: 0,2 kWh verbraucht" || b.Woher != "0,2 von der Sonne · 0,05 aus dem Netz\n0,05 ins Netz" {
		t.Errorf("9 o'clock: %q, %q", b.Satz, b.Woher)
	}
	if b := a.Balken[15]; b.Satz != "15–16 Uhr gestern: 0,4 kWh verbraucht" || b.Haus != "noch keine Werte" {
		t.Errorf("15 o'clock: %q, %q", b.Satz, b.Haus)
	}
	if s := a.Summe; s == nil || !nah(s.KWh["solar"], 1.5) || !nah(s.KWh["haus"], 2) || s.Eigen == nil || *s.Eigen != 75 {
		t.Errorf("today: %+v", s)
	}
	if s := a.Gestern; s == nil || !nah(s.KWh["solar"], 7.2) || !nah(s.KWh["einsp"], 2.4) || *s.Eigen != 75 {
		t.Errorf("yesterday: %+v", s)
	}
	if a.Gegen != nil {
		t.Errorf("a day has no year before: %+v", a.Gegen)
	}
}

// Just after midnight nothing is measured: the bars are yesterday's, and
// so are the numbers; there are no sums of today.
func TestEnergieAppKurzNachMitternacht(t *testing.T) {
	fake, hc := house(t)
	cfg := zweiTage(t, fake, 0)
	cfg.HA = hc
	a := energieAntwort(t, cfg, "tag", time.Date(2026, 10, 14, 0, 5, 0, 0, berlin(t)))
	if len(a.Balken) != 24 || a.Summe != nil || a.Gestern == nil || !nah(a.Balken[0].Gestern["solar"], 0.3) || a.Balken[0].KWh == nil {
		t.Errorf("after midnight: %+v", a)
	}
}

// Monat and Jahr against last year's, in numbers.
func TestEnergieAppGegenVorjahr(t *testing.T) {
	fake, hc := house(t)
	cfg := zweiTage(t, fake, 10)
	cfg.HA = hc
	now := time.Date(2026, 10, 14, 10, 0, 0, 0, berlin(t))
	a := energieAntwort(t, cfg, "monat", now)
	if a.Gegen == nil || a.Gegen.Jahr != 2026 || len(a.Gegen.Zeilen) != 3 || a.Gegen.Text != "Bis gestern gemessen, der Rest geschätzt wie im Vorjahr." {
		t.Fatalf("the month: %+v", a.Gegen)
	}
	z := a.Gegen.Zeilen[1] // from the grid: 12 days at 1 and yesterday's 2,4, then 18 days as last year
	if z.ID != "bezug" || !nah(z.Ist, 14.4) || !nah(z.Rest, 18) || !nah(*z.Vorjahr, 13) || !nah(*z.VorjahrRest, 18) || z.Satz != "11 % mehr · schlechter" || *z.Gut {
		t.Errorf("from the grid: %+v", z)
	}
	a = energieAntwort(t, cfg, "jahr", now)
	if z := a.Gegen.Zeilen[0]; z.ID != "solar" || z.Gut == nil || !*z.Gut || !nah(*z.Vorjahr+*z.VorjahrRest, 365) {
		t.Errorf("the sun over the year: %+v", z)
	}
	if b := a.Balken[6]; b.Satz != "Juli: 62 kWh verbraucht" || b.Woher != "31 von der Sonne · 31 aus dem Netz\n31 ins Netz" {
		t.Errorf("July: %q, %q", b.Satz, b.Woher)
	}
	if a = energieAntwort(t, cfg, "monat", time.Date(2026, 10, 1, 9, 0, 0, 0, berlin(t))); a.Gegen == nil || a.Gegen.Text != saysMonthJustBegun || a.Gegen.Zeilen != nil {
		t.Errorf("the first of a month: %+v", a.Gegen)
	}
}

// HA without all of last year: the days both have, or from when it can be said.
func TestEnergieAppGegenOhneVorjahr(t *testing.T) {
	loc := berlin(t)
	tage := func(from time.Time) amounts {
		m := map[int64]float64{}
		for d := from; d.Before(time.Date(2026, 10, 14, 0, 0, 0, 0, loc)); d = d.AddDate(0, 0, 1) {
			m[d.Unix()] = 2
		}
		return amounts{"solar": m}
	}
	today := time.Date(2026, 10, 14, 0, 0, 0, 0, loc)
	z := gegenVorjahr("jahr", today, loc, tage(time.Date(2025, 7, 3, 0, 0, 0, 0, loc))).Zeilen[0]
	if z.Vorjahr != nil || z.Satz != "gleich viel Sonne" || z.Text != "verglichen ab dem 3. Juli" {
		t.Errorf("half a year before: %+v", z)
	}
	g := gegenVorjahr("jahr", today, loc, tage(time.Date(2026, 6, 2, 0, 0, 0, 0, loc)))
	if z := g.Zeilen[0]; z.Vorjahr != nil || z.Satz != "" || z.Text != "Vergleich ab Juni 2027" {
		t.Errorf("no year before: %+v", z)
	}
	if g.Text != "Bis gestern gemessen, der Rest geschätzt nach dem Tagesmittel bisher." {
		t.Errorf("the estimate: %q", g.Text)
	}
}

// One sentence for what carries the house now; none when a meter is silent.
func TestEnergieJetztSatz(t *testing.T) {
	alle := map[string]bool{"solar": true, "haus": true, "netz": true, "akku": true}
	for _, f := range []struct {
		solar, haus, bezug, einsp, laden, entladen float64
		satz                                       string
	}{
		{4200, 900, 0, 1500, 1800, 0, "Die Sonne schafft alles"},
		{600, 1000, 100, 0, 0, 300, "Die Sonne schafft das meiste"},
		{0, 310, 50, 0, 0, 260, "Der Akku trägt das Haus"},
		{0, 310, 310, 0, 0, 0, "Der Strom kommt aus dem Netz"},
		{400, 1000, 300, 0, 0, 300, "Sonne, Akku und Netz helfen zusammen"},
		{10, 0, 0, 10, 0, 0, "Das Haus braucht gerade nichts"},
	} {
		x := fluss{da: alle, known: alle, solar: f.solar, haus: f.haus, bezug: f.bezug, einsp: f.einsp, laden: f.laden, entladen: f.entladen}
		if s := jetztSatz(x); s != f.satz {
			t.Errorf("%+v: %q", f, s)
		}
	}
	if s := jetztSatz(fluss{da: alle, known: map[string]bool{"haus": true}}); s != "" {
		t.Errorf("a silent meter: %q", s)
	}
}

// akkuTage is a house whose battery the grid filled on the 12th and which
// lived from it on the 13th, as the owner's did (2026-12-28: „Der 22. Dez
// wirkt falsch“): in 2025 the same days, its battery counted from akkuAb on.
func akkuTage(t *testing.T, fake *hafake.HA, akkuAb time.Time) StartConfig {
	t.Helper()
	loc := berlin(t)
	kwh := map[string]any{"device_class": "energy", "unit_of_measurement": "kWh", "state_class": "total_increasing"}
	today := time.Date(2026, 10, 14, 0, 0, 0, 0, loc)
	for id, je := range map[string][3]float64{ // on any day, on a 12th, on a 13th
		"sensor.sonne": {3, 2, 3}, "sensor.bezug": {5, 11, 0.5}, "sensor.einsp": {1, 1, 1}, "sensor.ab": {0, 0, 6}, "sensor.auf": {0, 6, 0.5}} {
		fake.Set(id, "100", kwh)
		from := time.Date(2025, 1, 1, 0, 0, 0, 0, loc)
		if id == "sensor.ab" || id == "sensor.auf" {
			from = akkuAb
		}
		statDays(t, fake, id, from, today, func(d time.Time) float64 {
			switch d.Day() {
			case 12:
				return je[1]
			case 13:
				return je[2]
			}
			return je[0]
		}, []hafake.Stat{{Start: today, Change: je[1] / 10}})
	}
	fake.SetEnergyPrefs(map[string]any{"energy_sources": []any{map[string]any{"type": "battery", "stat_energy_from": "sensor.ab", "stat_energy_to": "sensor.auf"}}})
	return StartConfig{Loc: loc, Energy: energie.Map{Stats: energie.Stats{Bezug: "sensor.bezug", Einspeisung: "sensor.einsp", Solar: "sensor.sonne"}}}
}

// Every span's bars are what the house used, the battery among it.
func TestEnergieAppMitAkku(t *testing.T) {
	fake, hc := house(t)
	cfg := akkuTage(t, fake, time.Date(2025, 1, 1, 0, 0, 0, 0, berlin(t)))
	cfg.HA = hc
	now := time.Date(2026, 10, 14, 10, 0, 0, 0, berlin(t))
	gleich := func(was string, m map[string]float64, solar, akku, bezug, geladen, einsp float64) {
		t.Helper()
		if !nah(m["solar"], solar) || !nah(m["akku"], akku) || !nah(m["bezug"], bezug) || !nah(m["geladen"], geladen) || !nah(m["einsp"], einsp) {
			t.Errorf("%s: %v", was, m)
		}
	}
	for view, i := range map[string]int{"monat": 11, "woche": 4} {
		a := energieAntwort(t, cfg, view, now)
		gleich(view+", filled", a.Balken[i].KWh, 0, 0, 6, 6, 1)
		gleich(view+", lived from", a.Balken[i+1].KWh, 1.5, 6, 0.5, 0.5, 1)
		b := a.Balken[i+1]
		if !strings.HasSuffix(b.Satz, ": 8 kWh verbraucht") || b.Woher != "1,5 von der Sonne · 6 aus dem Akku · 0,5 aus dem Netz\n0,5 in den Akku · 1 ins Netz" {
			t.Errorf("%s: %q %q", view, b.Satz, b.Woher)
		}
	}
	m := energieAntwort(t, cfg, "monat", now)
	if v := m.Balken[12].Vorjahr; v == nil || !nah(*v, 8) {
		t.Errorf("last year's day, the battery too: %v", v)
	}
	gleich("the month's last day, as last year's", m.Balken[30].Geschaetzt, 2, 0, 5, 0, 1)
	j := energieAntwort(t, cfg, "jahr", now) // July: 29 days of 2+5, the 12th, the 13th
	gleich("July", j.Balken[6].KWh, 59.5, 6, 151.5, 6.5, 31)
	if v := j.Balken[6].Vorjahr; v == nil || !nah(*v, 217) {
		t.Errorf("last July: %v", v)
	}
	d := energieAntwort(t, cfg, "tag", now)
	gleich("an hour", d.Balken[0].KWh, 0, 0, 0.6, 0.6, 0.1)
	if s := d.Summe; !nah(s.KWh["haus"], 0.6) || s.Eigen == nil || *s.Eigen != 0 {
		t.Errorf("a day that fills the battery from the grid: %+v", s)
	}
}

// A battery counted only since spring: last year's bars stay, without it.
func TestEnergieAppVorjahrOhneAkku(t *testing.T) {
	fake, hc := house(t)
	cfg := akkuTage(t, fake, time.Date(2026, 3, 1, 0, 0, 0, 0, berlin(t)))
	cfg.HA = hc
	a := energieAntwort(t, cfg, "monat", time.Date(2026, 10, 14, 10, 0, 0, 0, berlin(t)))
	if v := a.Balken[12].Vorjahr; v == nil || !nah(*v, 2.5) {
		t.Errorf("last year without the battery: %v", v)
	}
}
