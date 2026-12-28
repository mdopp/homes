package pages

import (
	"cmp"
	"context"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/energie"
	"github.com/mdopp/homes/internal/ha"
)

// What Energie says when it cannot show the house's power.
const (
	saysNoEnergy = "Die Stromzähler antworten gerade nicht."
	saysNoMeters = "Für dieses Haus ist noch kein Stromzähler eingerichtet."
)

// Energie is the house's power (haus#12), in the Android widget's look
// (owner, 2026-11-03): Jetzt, what the house uses and what the sun, the
// grid and the battery do right now, as the flow picture
// (energie_fluss.go); then the history, whose Tag is today so far (the
// owner, 2026-11-03: no separate Heute block, the Tag picture says it). The sensors are package energie's choice, the widgets'
// energy picture's too. None found is one plain line; HA not answering is
// one plain line; its history alone not answering keeps Jetzt. A path
// under /energie/ is a 404 with the way back.
func Energie(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !showOnly(w, r, "Energie") {
			return
		}
		if cfg.HA == nil {
			notSetHA.write(w, r, cfg, "Energie")
			return
		}
		if r.URL.Path != "/energie" {
			missing{http.StatusNotFound, "Diese Seite gibt es nicht.", "Energie", "/energie", "Energie"}.write(w, r, cfg)
			return
		}
		view := zeitraumOf(r)
		x := energieLesen(r, cfg, view)
		b := familyHead(r, cfg, "Energie")
		b.WriteString(refreshEvery(60)) // Jetzt follows the sun; the history is HA's statistics, not every second
		b.WriteString("<h1>Energie</h1>")
		if x.sagt != "" {
			b.WriteString("<p class=k>" + x.sagt + "</p>")
			writePage(w, http.StatusOK, b)
			return
		}
		b.WriteString(verlaufStyle)
		if x.hatJetzt {
			b.WriteString(flussHTML(x.jetzt))
		}
		if x.hatVerlauf {
			now, loc := cfg.clock()
			b.WriteString("<div id=verlauf></div>")
			b.WriteString(verlaufHTML(view, now, loc, x.daily, x.hourly, x.geraete, x.err))
		}
		writePage(w, http.StatusOK, b)
	}
}

// energieStand is the house's power as read for one span, for the page and
// the app: sagt is why there is nothing to show, err why the history is not.
type energieStand struct {
	sagt                 string
	hatJetzt, hatVerlauf bool
	jetzt                fluss
	nacht                bool // the sun is down
	daily, hourly        amounts
	geraete              []geraet
	err                  error
}

func energieLesen(r *http.Request, cfg StartConfig, view string) (x energieStand) {
	var (
		states         []ha.State
		prefs          ha.EnergyPrefs
		haErr, prefErr error
	)
	fetch(r, func(ctx context.Context) { states, haErr = cfg.HA.States(ctx) },
		func(ctx context.Context) { prefs, prefErr = cfg.HA.EnergyPrefs(ctx) }) // the chosen bar's battery and devices
	logErrs("energie", map[string]error{"home assistant": haErr, "energy dashboard": prefErr})
	if haErr != nil {
		x.sagt = saysNoEnergy
		return x
	}
	legs, counters, _ := cfg.Energy.Pick(states)
	stats := cfg.Energy.History(counters)
	x.hatJetzt, x.hatVerlauf = len(legs) > 0, stats.Any()
	if !x.hatJetzt && !x.hatVerlauf {
		x.sagt = saysNoMeters
		return x
	}
	now, loc := cfg.clock()
	today := midnight(now, loc)
	var dailyE, hourlyE error
	var reads []func(context.Context)
	if x.hatVerlauf { // the history from HA's long-term statistics (haus#65)
		slots := append(historySlots(stats), stundeSlots(prefs)...)
		reads = append(reads, func(ctx context.Context) {
			// last year's January on: the comparisons and the forecast
			x.daily, dailyE = statsFor(ctx, cfg.HA, slots, time.Date(today.Year()-1, time.January, 1, 0, 0, 0, 0, loc), today.AddDate(0, 0, 1), "day", loc)
		})
		if view == "tag" { // and yesterday's hours, which lie behind today's in the app
			reads = append(reads, func(ctx context.Context) {
				x.hourly, hourlyE = statsFor(ctx, cfg.HA, slots, today.AddDate(0, 0, -1), today.AddDate(0, 0, 1), "hour", loc)
			})
		}
	}
	fetch(r, reads...)
	logErrs("energie", map[string]error{"statistics": dailyE, "hourly statistics": hourlyE})
	if x.err = dailyE; x.err == nil {
		x.err = hourlyE
	}
	if x.hatJetzt {
		x.jetzt = flussJetzt(legs)
		x.nacht = istNacht(states, x.jetzt)
		if x.jetzt.da["akku"] {
			x.jetzt.fuell, _, x.jetzt.hasFuell = cfg.Energy.Charge(states)
		}
	}
	x.geraete = geraeteOf(prefs, states)
	return x
}

// watts is a power sensor's reading in W, from W, kW or MW.
func watts(s ha.State) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s.State), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	u, _ := s.Attributes["unit_of_measurement"].(string)
	switch strings.TrimSpace(u) {
	case "kW":
		v *= 1e3
	case "MW":
		v *= 1e6
	}
	return v, true
}

// sign is -1, 0 or 1; below 1 W is 0.
func sign(w float64) int {
	switch {
	case w >= 1:
		return 1
	case w <= -1:
		return -1
	}
	return 0
}

// powerWords is a power the German way: "850 W" below a kilowatt, else
// "1,2 kW".
func powerWords(w float64) string {
	if math.Round(w) < 1000 {
		return strconv.Itoa(int(math.Round(w))) + " W"
	}
	return decimal(w/1000) + " kW"
}

// energyWords is an amount of energy: "12,4 kWh"; from 100 on whole,
// with the thousands marked, as a report prints it: "2.130 kWh".
func energyWords(kwh float64) string {
	if math.Abs(kwh) < 99.95 {
		return decimal(kwh) + " kWh"
	}
	n := int(math.Round(math.Abs(kwh)))
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	if kwh < 0 {
		s = "-" + s
	}
	return s + " kWh"
}

// EnergieKurz is the Energie tile's line, the web's and the app's: the
// app's words (owner 2026-12-06: the two said it differently, the app's
// win) — „Haus 260 W · heute 5,3 kWh erzeugt“: what the house draws now and
// what the sun made today, else what came from the grid today; "" without
// either. Today is read from HA's history at most every five minutes
// (energie.HeuteMerker), within two seconds.
func EnergieKurz(ctx context.Context, cfg StartConfig, states []ha.State) string {
	if cfg.OhneEnergie { // energie switched off (ADR 0001 H6)
		return ""
	}
	legs, counters, _ := cfg.Energy.Pick(states)
	var parts []string
	if f := flussJetzt(legs); f.known["haus"] {
		parts = append(parts, "Haus "+kachelWatt(f.haus))
	}
	if heute := energieHeute(ctx, cfg, counters); heute != "" {
		parts = append(parts, heute)
	}
	return strings.Join(parts, " · ")
}

// kachelWatt is a power as the app's tile says it: „260 W“, from 1 kW on „1,2 kW“.
func kachelWatt(w float64) string {
	if math.Abs(w) >= 1000 {
		return kommaEins(math.Abs(w)/1000) + " kW"
	}
	return strconv.Itoa(int(math.Round(math.Abs(w)))) + " W"
}

// kommaEins is one decimal, always, as the app's tile writes it: „5,0“.
func kommaEins(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', 1, 64), ".", ",", 1)
}

// heuteMerker keeps the counters' today for the tile (one per Homes).
var heuteMerker energie.HeuteMerker

// energieHeute is „heute 5,3 kWh erzeugt“ from the sun's counter, else
// „heute 2,1 kWh Netzbezug“ from the grid's: the counters told by the words
// of their entity and label, as the app told them.
func energieHeute(ctx context.Context, cfg StartConfig, counters []energie.Counter) string {
	if cfg.HA == nil {
		return ""
	}
	worte := func(c energie.Counter) string {
		name, _ := c.State.Attributes["friendly_name"].(string)
		return strings.ToLower(c.State.EntityID + " " + c.Label + " " + name)
	}
	ist := func(c energie.Counter, w ...string) bool {
		return slices.ContainsFunc(w, func(x string) bool { return strings.Contains(worte(c), x) })
	}
	now, loc := time.Now(), cmp.Or(cfg.Loc, time.Local)
	if cfg.Now != nil {
		now = cfg.Now()
	}
	for _, art := range []struct {
		worte, nicht []string
		sagt         string
	}{
		{[]string{"pv", "supply", "solar", "produktion", "production", "erzeug", "generation"}, nil, " erzeugt"},
		{[]string{"import", "netzbezug", "netz_bezug", "bezug", "consumption"}, []string{"export", "einspeis"}, " Netzbezug"},
	} {
		for _, c := range counters {
			if !ist(c, art.worte...) || ist(c, art.nicht...) {
				continue
			}
			if v, ok := heuteMerker.Wert(ctx, cfg.HA, c.State, now, loc); ok {
				return "heute " + kommaEins(v) + " kWh" + art.sagt
			}
			break
		}
	}
	return ""
}
