package pages

import (
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/energie"
	"github.com/mdopp/homes/internal/ha"
)

// The chosen bar (owner, 2026-11-11: „Bei Energie sollte angezeigt
// werden, was in der Stunde, die ich ausgewählt habe, auch verbraucht
// wurde“, and „Das sollte bei jedem stehen“): under every span's chart one
// line says what the house used in the hour, day or month tapped — from
// the sun, the grid, the battery — and, when HA's energy dashboard counts
// devices, the three that used most. Only what was, never the estimate.
// The latest bar HA has values for is chosen at first; the table has a
// Verbrauch column.

// statSlot is one statistic the history reads, and the key its amounts
// are kept under.
type statSlot struct{ key, id string }

// historySlots are the history's three counters.
func historySlots(st energie.Stats) []statSlot {
	return []statSlot{{"solar", st.Solar}, {"bezug", st.Bezug}, {"einsp", st.Einspeisung}}
}

// stundeSlots are what the chosen bar reads besides them: each battery's
// counters and each device's, from HA's energy dashboard.
func stundeSlots(p ha.EnergyPrefs) []statSlot {
	var out []statSlot
	for _, b := range p.Batteries {
		out = append(out, statSlot{"entladen", b.Out}, statSlot{"geladen", b.In})
	}
	for _, d := range p.Devices {
		out = append(out, statSlot{"geraet:" + d.Stat, d.Stat})
	}
	return out
}

// geraet is one device the dashboard counts, by the name the family knows.
type geraet struct {
	stat, name string
	teil       bool
}

// zaehlerWort is what an integration puts behind a device's name for its
// counter („Electric Consumption [kWh]“): no word of the family's.
var zaehlerWort = regexp.MustCompile(`(?i)\s+(electric )?(consumption|energy|energie)(\s*\[kwh\])?$`)

// glaubhaft drops what a device cannot have used: a counter that once
// reported nonsense adds it to that hour in HA for good (owner 2026-12-27:
// a shutter with 5,4 million kWh). More than twice what the house used,
// and 1 kWh for counters read a moment apart, is no use of a device; nor is
// less than nothing. Without the house's own counters: 500 kWh.
func glaubhaft(a amounts) {
	for key, m := range a {
		if !strings.HasPrefix(key, "geraet:") {
			continue
		}
		for at, kwh := range m {
			grenze := 500.0
			if _, da := a["bezug"][at]; da {
				grenze = 1 + 2*energie.Stunde{Solar: a["solar"][at], Einsp: a["einsp"][at], Bezug: a["bezug"][at],
					Entladen: a["entladen"][at], Geladen: a["geladen"][at]}.Verbrauch()
			}
			if kwh < 0 || kwh > grenze {
				delete(m, at)
			}
		}
	}
}

// geraeteOf are the dashboard's devices, each named as the dashboard names
// it, else as HA does (friendly_name), else by its id.
func geraeteOf(p ha.EnergyPrefs, states []ha.State) []geraet {
	names := map[string]string{}
	for _, s := range states {
		if n, _ := s.Attributes["friendly_name"].(string); n != "" {
			names[s.EntityID] = n
		}
	}
	var out []geraet
	for _, d := range p.Devices {
		name := d.Name
		if name == "" {
			name = zaehlerWort.ReplaceAllString(names[d.Stat], "")
		}
		if name == "" {
			name = d.Stat
		}
		out = append(out, geraet{d.Stat, name, d.PartOf != ""})
	}
	return out
}

// wahlBalken are the chart's bars to choose from: each bar's line, what
// the house used (hat: HA has a number for that bar), and the bar chosen
// at first.
type wahlBalken struct {
	zeile     []string
	worte     [][2]string // the same in plain words: the house, its devices
	name      []string
	verbrauch []float64
	hat       []bool
	stunden   []energie.Stunde // each bar's amounts
	wahl      int
}

// wahlOf reads each bar's battery and devices from a (hourly on the Tag
// chart, else daily; a Jahr bar sums its month's days); the bar chosen at
// first is the latest one HA has values for, else the one now.
func wahlOf(view string, bs []bucket, a amounts, geraete []geraet, now time.Time) *wahlBalken {
	next := func(t time.Time) time.Time { return t.AddDate(0, 0, 1) }
	switch view {
	case "tag":
		next = func(t time.Time) time.Time { return t.Add(time.Hour) }
	case "jahr":
		next = func(t time.Time) time.Time { return t.AddDate(0, 1, 0) }
	}
	w := &wahlBalken{wahl: -1}
	jetzt := -1
	for i, x := range bs {
		at := time.Unix(x.at, 0).In(now.Location())
		sum := func(key string) (float64, bool) { return sumDays(a[key], at, next(at)) }
		s := energie.Stunde{Solar: x.v["solar"], Einsp: x.v["einsp"], Bezug: x.v["bezug"]}
		var e, g bool
		s.Entladen, e = sum("entladen")
		s.Geladen, g = sum("geladen")
		hat := len(x.v) > 0 || e || g
		for _, d := range geraete {
			kwh, _ := sum("geraet:" + d.stat)
			s.Geraete = append(s.Geraete, energie.Geraet{Name: d.name, KWh: kwh, Teil: d.teil})
		}
		name := x.long
		if view == "tag" {
			name = stundeName(at)
		}
		haus, dinge := wahlWorte(s, hat)
		zeile := "<p><b>" + html.EscapeString(name) + ":</b> " + haus + "</p>"
		if dinge != "" {
			zeile += "<p class=geraete>" + html.EscapeString(dinge) + "</p>"
		}
		w.zeile, w.name, w.worte = append(w.zeile, zeile), append(w.name, name), append(w.worte, [2]string{haus, dinge})
		w.verbrauch, w.hat = append(w.verbrauch, s.Verbrauch()), append(w.hat, hat)
		w.stunden = append(w.stunden, s)
		if hat && !at.After(now) {
			w.wahl = i
		}
		if !at.After(now) && now.Before(next(at)) {
			jetzt = i
		}
	}
	if w.wahl < 0 {
		w.wahl = max(jetzt, 0)
	}
	return w
}

// stundeName is an hour as the family says it: „12–13 Uhr“.
func stundeName(at time.Time) string {
	end := at.Add(time.Hour).Hour()
	if end == 0 {
		end = 24
	}
	return strconv.Itoa(at.Hour()) + "–" + strconv.Itoa(end) + " Uhr"
}

// wahlWorte are the lines under the chart for one bar: what the house used
// and where it came from, then the devices that used most.
func wahlWorte(s energie.Stunde, hat bool) (haus, dinge string) {
	if !hat {
		return "noch keine Werte", ""
	}
	parts := []string{stundeKWh(s.Verbrauch()) + " kWh verbraucht"}
	for _, p := range []struct {
		v     float64
		words string
	}{{s.Selbst(), "direkt von der Sonne"}, {s.Entladen, "aus dem Akku"}, {s.Bezug, "aus dem Netz"}, {s.Einsp, "ins Netz"}, {s.Geladen, "in den Akku"}} {
		if p.v >= 0.005 {
			parts = append(parts, stundeKWh(p.v)+" "+p.words)
		}
	}
	haus = strings.Join(parts, " · ")
	return haus, meiste(s)
}

// meiste are the three devices that used most, and the rest.
func meiste(s energie.Stunde) string {
	top, rest := s.Top(3)
	if len(top) == 0 {
		return ""
	}
	var gs []string
	for _, g := range top {
		gs = append(gs, g.Name+" "+stundeKWh(g.KWh)+" kWh")
	}
	if rest >= 0.005 {
		gs = append(gs, "Rest "+stundeKWh(rest)+" kWh")
	}
	return strings.Join(gs, " · ")
}

// stundeKWh is a bar's amount: to two places below 0,1 (0,05), to one
// below 100 (0,9), else whole with the thousands marked (2.130).
func stundeKWh(v float64) string {
	if math.Abs(v) >= 99.95 {
		return strings.TrimSuffix(energyWords(v), " kWh")
	}
	if math.Round(v*100) < 10 {
		return strings.Replace(strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64), ".", ",", 1)
	}
	return decimal(v)
}
