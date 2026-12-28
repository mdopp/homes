package pages

import (
	"context"
	"math"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/mdopp/homes/internal/ha"
)

// The history (haus#65): what the sun made, what went into the grid and
// came from it, by hour, day or month, from HA's long-term statistics;
// and the comparisons a family asks about — this month against last
// year's, the year so far against last year's, and where the year will
// end. Not this month against the last: the sun makes that a comparison
// of seasons (owner, 2026-11-03: "bringt bei PV nicht viel").

// What the history says when it cannot show something.
const (
	saysNoEnergyHistory = "Der Verlauf lässt sich gerade nicht lesen."
	saysNoStatsYet      = "Für diese Zähler gibt es noch keinen Verlauf. Er beginnt, sobald sie Werte aufzeichnen."
	saysNothingInSpan   = "Für diesen Zeitraum gibt es noch keine Werte."
	saysMonthJustBegun  = "Der Monat hat gerade erst angefangen; der Vergleich kommt morgen."
	saysYearJustBegun   = "Das Jahr hat gerade erst angefangen; die Zahlen kommen morgen."
)

// energySeries are the history's three amounts, in the order the page
// names them: what the sun made, what went into the grid, what came from
// it.
var energySeries = []struct{ key, name string }{
	{"solar", "Erzeugt"}, {"einsp", "Ins Netz"}, {"bezug", "Netzbezug"},
}

// reihen are the series a chart's bars have; rein those of them above the
// line, in whose sum last year's bar stands behind.
type reihen struct{ alle, rein []string }

var (
	// zaehlerReihen: what the meters say, the battery beside them
	zaehlerReihen = reihen{[]string{"solar", "einsp", "bezug", "entladen", "geladen"}, []string{"solar", "bezug"}}
	// hausReihen: what the house used and from where, and what left it (hausTeile)
	hausReihen = reihen{[]string{"solar", "akku", "bezug", "geladen", "einsp"}, []string{"solar", "akku", "bezug"}}
)

// views are the history's spans: today by the hour, the last seven days,
// this month and this year, by day, by month.
var views = []struct{ key, name string }{{"tag", "Tag"}, {"woche", "Woche"}, {"monat", "Monat"}, {"jahr", "Jahr"}}

// amounts are what each series added, by the start of its period (a local
// hour or day, as Unix seconds), in kWh.
type amounts map[string]map[int64]float64

// statsFor reads what HA's long-term statistics say for the slots' ids
// between from and to, by period, each period by its local start, summed
// by the slot's key (two batteries are one); nothing derived.
func statsFor(ctx context.Context, c *ha.Client, slots []statSlot, from, to time.Time, period string, loc *time.Location) (amounts, error) {
	var ids []string
	seen := map[string]bool{}
	for _, sl := range slots {
		if sl.id != "" && !seen[sl.id] {
			ids = append(ids, sl.id)
			seen[sl.id] = true
		}
	}
	sort.Strings(ids)
	got, err := c.Statistics(ctx, ids, from, to, period)
	if err != nil {
		return nil, err
	}
	out := amounts{}
	for _, sl := range slots {
		rows, ok := got[sl.id]
		if sl.id == "" || !ok {
			continue
		}
		m := out[sl.key]
		if m == nil {
			m = map[int64]float64{}
		}
		for _, s := range rows {
			at := s.Start.In(loc)
			if period == "day" {
				y, mo, d := at.Date()
				at = time.Date(y, mo, d, 0, 0, 0, 0, loc)
			}
			m[at.Unix()] += s.Change
		}
		out[sl.key] = m
	}
	glaubhaft(out)
	return out, nil
}

// midnight is the start of t's day in loc.
func midnight(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// sumDays is what a series added on the days in [from, to).
func sumDays(days map[int64]float64, from, to time.Time) (float64, bool) {
	var sum float64
	any := false
	for at, v := range days {
		if at >= from.Unix() && at < to.Unix() {
			sum += v
			any = true
		}
	}
	return sum, any
}

// firstDay is the first day a series has a value for.
func firstDay(days map[int64]float64, loc *time.Location) (time.Time, bool) {
	first, ok := int64(0), false
	for at := range days {
		if !ok || at < first {
			first, ok = at, true
		}
	}
	return time.Unix(first, 0).In(loc), ok
}

// back is t moved back by years and months, on the same day when that
// month has it, else on its last (31 March → 28 February). end says t
// ends a span: a day the month does not have moves to the next month's
// first, so the span keeps every day the month has.
func back(t time.Time, years, months int, end bool) time.Time {
	y, m, d := t.Date()
	first := time.Date(y-years, m-time.Month(months), 1, 0, 0, 0, 0, t.Location())
	last := first.AddDate(0, 1, -1).Day()
	if d > last {
		if end {
			return first.AddDate(0, 1, 0)
		}
		d = last
	}
	return time.Date(first.Year(), first.Month(), d, t.Hour(), t.Minute(), 0, 0, t.Location())
}

// bucket is one bar of the chart: when it starts, its label on the axis
// (may be ""), its name in words, and each series' amount.
type bucket struct {
	at          int64 // the bar's hour, day or month, its start (Unix seconds)
	label, long string
	v           map[string]float64
	// est is the estimate for the rest of the bar's period (Jahr, Monat:
	// schaetze); vorjahr what came in last year (Erzeugt + Netzbezug),
	// vorjahrEinsp what went into the grid, each when HA has all of it
	est                        map[string]float64
	vorjahr, vorjahrEinsp      float64
	hasVorjahr, hasVorjahrEins bool
}

// buckets are the chosen span's bars: today's 24 hours, the last seven
// days, this month's days, this year's months.
func buckets(view string, now time.Time, loc *time.Location, daily, hourly amounts, r reihen) (title string, out []bucket) {
	today := midnight(now, loc)
	take := func(a amounts, at time.Time, b *bucket) {
		for _, k := range r.alle {
			if v, ok := a[k][at.Unix()]; ok {
				b.v[k] += v
			}
		}
	}
	switch view {
	case "tag":
		title = "Heute, Stunde für Stunde"
		for h := today; h.Before(today.AddDate(0, 0, 1)); h = h.Add(time.Hour) {
			b := bucket{at: h.Unix(), long: h.Format("15") + " Uhr", v: map[string]float64{}}
			if h.Hour()%6 == 0 {
				b.label = strconv.Itoa(h.Hour())
			}
			take(hourly, h, &b)
			out = append(out, b)
		}
	case "woche":
		title = "Die letzten sieben Tage"
		for d := today.AddDate(0, 0, -6); !d.After(today); d = d.AddDate(0, 0, 1) {
			b := bucket{at: d.Unix(), label: weekdays[d.Weekday()][:2], long: weekdays[d.Weekday()] + ", " + strconv.Itoa(d.Day()) + ". " + months[d.Month()-1], v: map[string]float64{}}
			take(daily, d, &b)
			out = append(out, b)
		}
	case "monat":
		first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, loc)
		title = months[today.Month()-1] + " " + strconv.Itoa(today.Year())
		for d := first; d.Month() == first.Month(); d = d.AddDate(0, 0, 1) {
			b := bucket{at: d.Unix(), long: strconv.Itoa(d.Day()) + ". " + months[d.Month()-1], v: map[string]float64{}}
			if d.Day() == 1 || d.Day()%7 == 1 {
				b.label = strconv.Itoa(d.Day())
			}
			take(daily, d, &b)
			out = append(out, b)
		}
	default: // jahr
		title = "Das Jahr " + strconv.Itoa(today.Year())
		for m := time.January; m <= time.December; m++ {
			from := time.Date(today.Year(), m, 1, 0, 0, 0, 0, loc)
			b := bucket{at: from.Unix(), label: string([]rune(months[m-1])[:1]), long: months[m-1] + " " + strconv.Itoa(today.Year()), v: map[string]float64{}}
			for _, k := range r.alle {
				if v, ok := sumDays(daily[k], from, from.AddDate(0, 1, 0)); ok {
					b.v[k] = v
				}
			}
			out = append(out, b)
		}
	}
	return title, out
}

// spanneTitel names the span's own totals, under the chart's title.
func spanneTitel(view, title string) string {
	switch view {
	case "tag":
		return "Heute bis jetzt" // the hours HA has summed so far
	case "woche":
		return title
	}
	return title + " bis heute"
}

// vergleiche are the comparison cards (haus#65), from the days HA has:
// this month so far against the same days of the same month last year;
// the year so far against last year's. Only complete
// days count (today is not over). Each series is a headline number and,
// when the earlier days are there, its delta (deltaOf). A comparison
// whose earlier days HA does not have yet says from when it can be made,
// never a zero; one with part of them compares the days both have, and
// says from which day.
func vergleiche(now time.Time, loc *time.Location, daily amounts) (out []zahlen) {
	today := midnight(now, loc)
	monthStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, loc)
	yearStart := time.Date(today.Year(), time.January, 1, 0, 0, 0, 0, loc)
	upTo := "bis zum " + strconv.Itoa(today.AddDate(0, 0, -1).Day()) + "."
	type cmp struct {
		title         string
		from          time.Time
		years, months int
		than          func() string // the earlier span in words
		then          string        // the earlier span in a word
		empty         string
	}
	cmps := []cmp{
		{"Dieser Monat und der im Vorjahr", monthStart, 1, 0, func() string {
			return months[today.Month()-1] + " " + strconv.Itoa(today.Year()-1) + " " + upTo
		}, "Vorjahr", saysMonthJustBegun},
		{"Das Jahr bis heute und das Vorjahr", yearStart, 1, 0, func() string {
			return strconv.Itoa(today.Year()-1) + " bis zum " + strconv.Itoa(today.AddDate(0, 0, -1).Day()) + ". " + months[today.AddDate(0, 0, -1).Month()-1]
		}, "Vorjahr", saysYearJustBegun},
	}
	for _, c := range cmps {
		if !c.from.Before(today) {
			out = append(out, zahlen{title: c.title, satz: [2]string{c.empty}})
			continue
		}
		var items []messwert
		var open []string
		dates := map[string]bool{}
		var firstOf time.Time
		for _, s := range energySeries {
			days := daily[s.key]
			first, ok := firstDay(days, loc)
			if !ok {
				continue
			}
			from := gemeinsamAb(c.from, today, first, c.years, c.months)
			if !from.Before(today) { // HA does not have the earlier days yet
				at := first.AddDate(c.years, c.months, 0)
				if at.Before(c.from) {
					at = c.from
				}
				cur, _ := sumDays(days, c.from, today)
				ab := "Vergleich ab " + months[at.Month()-1] + " " + strconv.Itoa(at.Year())
				items = append(items, messwert{name: s.name, wert: energyWords(cur), detail: ab})
				open, dates[ab], firstOf = append(open, ab), true, first
				continue
			}
			cur, _ := sumDays(days, from, today)
			then, _ := sumDays(days, back(from, c.years, c.months, false), back(today, c.years, c.months, true))
			detail := c.then + " " + energyWords(then)
			if from.After(c.from) {
				detail += " · ab dem " + strconv.Itoa(from.Day()) + ". " + months[from.Month()-1]
			}
			items = append(items, messwert{s.name, energyWords(cur), deltaOf(s.key, cur, then), detail})
		}
		if len(items) == 0 {
			continue
		}
		if len(open) == len(items) && len(dates) == 1 { // nothing to compare yet: one line, not a tile each
			seit := "HA hat die Werte ab dem " + strconv.Itoa(firstOf.Day()) + ". " + months[firstOf.Month()-1] + " " + strconv.Itoa(firstOf.Year()) + "."
			out = append(out, zahlen{title: c.title, satz: [2]string{open[0], seit}})
			continue
		}
		out = append(out, zahlen{title: c.title, klasse: "vergleich", hinweis: "Verglichen mit " + c.than(), z: items})
	}
	return out
}

// gemeinsamAb is the first day from from on whose earlier counterpart HA
// has too (first: its first day); today when there is none.
func gemeinsamAb(from, today, first time.Time, years, months int) time.Time {
	for from.Before(today) && back(from, years, months, false).Before(first) {
		from = from.AddDate(0, 0, 1)
	}
	return from
}

// messwert is one key figure; zahlen a card of them, with the line under its
// title; satz: the one line there is instead of figures, and its detail.
type (
	messwert struct {
		name, wert string
		gegen      delta
		detail     string
	}
	zahlen struct {
		title, klasse, hinweis string
		satz                   [2]string
		z                      []messwert
	}
)

// goodWhenMore is which way is good for the household, by series: more
// sun is good, more from the grid bad; more fed in is neither — more paid
// for it, but less of the sun kept.
var goodWhenMore = map[string]int{"solar": 1, "bezug": -1, "einsp": 0}

// deltaOf is now against then the way a report says it: an arrow, the
// signed change in whole percent and, when the change is good or bad for
// the household, the word — the colour (gut, schlecht) is never alone.
// Nothing to compare with (then 0) is no chip.
func deltaOf(key string, now, then float64) delta {
	if then <= 0 {
		return delta{}
	}
	p := math.Round((now - then) / then * 100)
	d := delta{pfeil: "=", signed: "±0", klasse: "neutral"}
	switch {
	case p > 0:
		d.pfeil, d.signed = "▲", "+"+strconv.Itoa(int(p))
	case p < 0:
		d.pfeil, d.signed = "▼", "−"+strconv.Itoa(int(-p))
	}
	switch g := goodWhenMore[key] * int(math.Copysign(1, p)); {
	case p == 0:
		d.klasse, d.wort = "gleich", "gleich"
	case goodWhenMore[key] == 0:
	case g > 0:
		d.klasse, d.wort = "gut", "besser"
	default:
		d.klasse, d.wort = "schlecht", "schlechter"
	}
	return d
}

// delta is now against then: the arrow, the change, how it is drawn, its word; empty: nothing to compare with.
type delta struct{ pfeil, signed, klasse, wort string }

func (d delta) text() string {
	if d.klasse == "" {
		return ""
	}
	s := d.signed + " %"
	if d.wort != "" {
		s += " · " + d.wort
	}
	return s
}

// zeitraumOf is the span the page asks for (?zeitraum=…); the day when
// it names none it knows.
func zeitraumOf(r *http.Request) string {
	v := r.URL.Query().Get("zeitraum")
	for _, z := range views {
		if z.key == v {
			return v
		}
	}
	return "tag"
}
