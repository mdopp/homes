package pages

import (
	"context"
	"html"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/cards"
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

// verlaufHTML is the history: the spans to choose, the span's totals as
// Jetzt's flow picture in kWh, its chart, the chart as a table; then the comparisons and the year-end forecast (under the
// Jahr chart, else last).
func verlaufHTML(view string, now time.Time, loc *time.Location, daily, hourly amounts, geraete []geraet, err error) string {
	var b strings.Builder
	b.WriteString("<h2 class=abschnitt>Verlauf</h2><nav class=parts aria-label=Zeitraum>")
	for _, v := range views {
		b.WriteString("<a href=\"/energie?zeitraum=" + v.key + "#verlauf\"")
		if v.key == view {
			b.WriteString(" aria-current=page")
		}
		b.WriteString(">" + v.name + "</a>")
	}
	b.WriteString("</nav>")
	if err != nil {
		b.WriteString("<p class=k>" + saysNoEnergyHistory + "</p>")
		return b.String()
	}
	if len(daily) == 0 && len(hourly) == 0 {
		b.WriteString("<p class=k>" + saysNoStatsYet + "</p>")
		return b.String()
	}
	title, bs := buckets(view, now, loc, daily, hourly, zaehlerReihen)
	any := false
	for _, x := range bs {
		any = any || len(x.v) > 0
	}
	if !any {
		b.WriteString("<p class=k>" + saysNothingInSpan + "</p>")
	} else {
		// the span's own numbers are what was; the chart adds the estimate
		b.WriteString(flussHTML(flussSpanne(spanneTitel(view, title), bs, daily, hourly)))
		heute := schaetze(view, now, loc, daily, bs, zaehlerReihen)
		rest := map[string]string{"jahr": "der Rest des Jahres", "monat": "der Rest des Monats"}[view]
		a := daily // the bars' battery and devices
		if view == "tag" {
			a = hourly
		}
		hours := wahlOf(view, bs, a, geraete, now.In(loc))
		b.WriteString(energyChart(title, bs, heute, rest, hours))
	}
	today := midnight(now, loc)
	forecast := ""
	if p, ok := prognose(today, time.Date(today.Year(), time.January, 1, 0, 0, 0, 0, loc), loc, daily); ok {
		forecast = p.html()
	}
	if view == "jahr" && any { // the Jahr chart's headline, right under it
		b.WriteString(forecast)
		forecast = ""
	}
	for _, c := range vergleiche(now, loc, daily) {
		b.WriteString(c.html())
	}
	b.WriteString(forecast)
	return b.String()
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

// html is one key figure: its name, the number, the delta, one quiet
// line.
func (z messwert) html() string {
	s := "<li><span class=name>" + html.EscapeString(z.name) + "</span> <b class=zahl>" + html.EscapeString(z.wert) + "</b>"
	if chip := z.gegen.html(); chip != "" {
		s += " " + chip
	}
	if z.detail != "" {
		s += " <span class=k>" + html.EscapeString(z.detail) + "</span>"
	}
	return s + "</li>"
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

func (c zahlen) html() string {
	if len(c.z) == 0 {
		card := cards.Card{Title: c.title}
		card.Add(c.satz[0], c.satz[1])
		return card.HTML()
	}
	id := cards.Card{Title: c.title}.ID()
	var b strings.Builder
	b.WriteString(`<section class="karte ` + c.klasse + `"`)
	if c.klasse == "prognose" {
		b.WriteString(" id=prognose")
	}
	b.WriteString(` aria-labelledby=` + id + `><h2 id=` + id + `>` + html.EscapeString(c.title) + `</h2><p class=hinweis>` + html.EscapeString(c.hinweis) + `</p><ul class=zahlen>`)
	for _, z := range c.z {
		b.WriteString(z.html())
	}
	b.WriteString(`</ul></section>`)
	return b.String()
}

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

func (d delta) html() string {
	if d.klasse == "" {
		return ""
	}
	return `<span class="delta ` + d.klasse + `"><span aria-hidden=true>` + d.pfeil + `</span> ` + d.text() + "</span>"
}

// The chart's geometry, in the SVG's own units.
const (
	chartW, chartH = 400, 190
	chartL, chartR = 58, 4
	chartT, chartB = 8, 22
	chartGap       = 1.5 // between stacked segments
	// the units are a phone's: 400 wide is about its width, so 12 reads as
	// 10–15 px from a phone to a wide window
	chartBarShare   = 0.68
	chartMinVisible = 0.5 // a segment under half a unit is drawn as nothing
)

// energyChart draws the span (haus#65): one bar a period, what came in
// above the line — what the sun made (Erzeugt) and what came from the
// grid (Netzbezug) — and what went into the grid below it. A bar
// with an estimate (Jahr, Monat: schaetze) carries it hatched on top of
// what was, in the same series' colours, heute a dashed line at where now
// falls (in bars; −1 none), last year a stroke. Each bar names its
// numbers on hover (a title); the legend names the colours; the table
// under it says the same in numbers. No library; on the Tag chart (hours
// not nil) a bar chooses its hour (energie_stunde.go).
func energyChart(title string, bs []bucket, heute float64, rest string, hours *wahlBalken) string {
	var up, down float64
	anyEst, anyVorjahr, anyVorjahrEins := false, false, false
	for _, b := range bs {
		up = math.Max(up, b.v["solar"]+b.v["bezug"]+b.est["solar"]+b.est["bezug"])
		down = math.Max(down, b.v["einsp"]+b.est["einsp"])
		if b.hasVorjahrEins {
			down, anyVorjahrEins = math.Max(down, b.vorjahrEinsp), true
		}
		if b.hasVorjahr {
			up, anyVorjahr = math.Max(up, b.vorjahr), true
		}
		anyEst = anyEst || len(b.est) > 0
	}
	if up+down == 0 {
		up = 1
	}
	plotH := float64(chartH - chartT - chartB)
	scale := plotH / (up + down)
	base := float64(chartT) + up*scale
	plotW := float64(chartW - chartL - chartR)
	step := plotW / float64(len(bs))
	barW := math.Max(2, step*chartBarShare)
	f := func(v float64) string { return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64) }
	label := title + " als Balken"
	if anyEst {
		label += ", " + rest + " geschätzt (schraffiert)"
	}
	var b strings.Builder
	b.WriteString(`<figure class=verlauf><svg viewBox="0 0 ` + strconv.Itoa(chartW) + " " + strconv.Itoa(chartH) + `" role=` + hours.role() + ` aria-label="` +
		html.EscapeString(label+"; die Zahlen stehen in der Tabelle darunter") + `">`)
	if anyEst {
		b.WriteString("<defs>")
		for _, k := range []string{"solar", "bezug", "einsp"} {
			b.WriteString(`<pattern id=schraffur-` + k + ` width=5 height=5 patternUnits=userSpaceOnUse patternTransform="rotate(45)"><rect class=` + k + ` width=2 height=5></rect></pattern>`)
		}
		b.WriteString("</defs>")
	}
	chartAxis(&b, up, down, base)
	if heute >= 0 && anyEst {
		hx := float64(chartL) + step*heute
		b.WriteString(`<line class=heute x1=` + f(hx) + ` x2=` + f(hx) + ` y1=` + strconv.Itoa(chartT) + ` y2=` + strconv.Itoa(chartH-chartB) + `></line>`)
		b.WriteString(`<text class=heute-text x=` + f(math.Min(math.Max(hx, chartL+14), chartW-chartR-14)) + ` y=` + strconv.Itoa(chartT+10) + ` text-anchor=middle>heute</text>`)
	}
	words := func(m map[string]float64, pre string) []string {
		var out []string
		for _, s := range energySeries {
			if v, ok := m[s.key]; ok {
				out = append(out, s.name+" "+pre+roughOr(pre, v))
			}
		}
		return out
	}
	for i, x := range bs {
		cx := float64(chartL) + step*float64(i) + step/2
		left := cx - barW/2
		measured, estimated := words(x.v, ""), words(x.est, "etwa ")
		tip := x.long
		group := "" // the bar's class
		switch {
		case len(measured) > 0 && len(estimated) > 0:
			tip += ": " + strings.Join(measured, " · ") + "; dazu geschätzt: " + strings.Join(estimated, " · ")
			group = "teils"
		case len(estimated) > 0:
			tip += ", geschätzt: " + strings.Join(estimated, " · ")
			group = "geschaetzt"
		case len(measured) > 0:
			tip += ": " + strings.Join(measured, " · ")
		}
		switch {
		case x.hasVorjahr && x.hasVorjahrEins:
			tip += " · Vorjahr " + energyWords(x.vorjahr) + ", eingespeist " + energyWords(x.vorjahrEinsp)
		case x.hasVorjahr:
			tip += " · Vorjahr " + energyWords(x.vorjahr)
		case x.hasVorjahrEins:
			tip += " · Vorjahr eingespeist " + energyWords(x.vorjahrEinsp)
		}
		b.WriteString(hours.bar(group, i, x) + "<title>" + html.EscapeString(tip) + "</title>")
		// the whole column answers the finger, not only the bar
		b.WriteString(`<rect class=treffer x=` + f(cx-step/2) + ` y=` + strconv.Itoa(chartT) + ` width=` + f(step) + ` height=` + f(plotH) + `></rect>`)
		// above the line: what was, then the estimate on top
		y := base
		for _, seg := range []struct {
			key string
			v   float64
			est bool
		}{{"solar", x.v["solar"], false}, {"bezug", x.v["bezug"], false}, {"solar", x.est["solar"], true}, {"bezug", x.est["bezug"], true}} {
			h := seg.v * scale
			if h < chartMinVisible {
				continue
			}
			if y < base {
				y -= chartGap
				h = math.Max(0, h-chartGap)
			}
			class := seg.key
			if seg.est {
				class = `"schaetzung ` + seg.key + `"`
			}
			b.WriteString(`<rect class=` + class + ` x=` + f(left) + ` y=` + f(y-h) + ` width=` + f(barW) + ` height=` + f(h) + ` rx=2></rect>`)
			y -= h
		}
		// below it: what went out, then the estimate under it
		y = base + chartGap/2
		for _, seg := range []struct {
			v   float64
			est bool
		}{{x.v["einsp"], false}, {x.est["einsp"], true}} {
			h := seg.v * scale
			if h < chartMinVisible {
				continue
			}
			if y > base+chartGap {
				y += chartGap
				h = math.Max(0, h-chartGap)
			}
			class := "einsp"
			if seg.est {
				class = `"schaetzung einsp"`
			}
			b.WriteString(`<rect class=` + class + ` x=` + f(left) + ` y=` + f(y) + ` width=` + f(barW) + ` height=` + f(math.Max(0, h-chartGap/2)) + ` rx=2></rect>`)
			y += h
		}
		if x.label != "" {
			b.WriteString(`<text class=achse x=` + f(cx) + ` y=` + strconv.Itoa(chartH-6) + ` text-anchor=middle>` + html.EscapeString(x.label) + `</text>`)
		}
		b.WriteString("</g>")
	}
	b.WriteString(`<line class=nulllinie x1=` + strconv.Itoa(chartL) + ` x2=` + strconv.Itoa(chartW-chartR) + ` y1=` + f(base) + ` y2=` + f(base) + `></line>`)
	// last year as lines across the bars: what came in above the line, what went
	// into the grid below it; a gap where HA does not have the whole period
	line := func(class string, has func(bucket) (float64, bool), sign float64) {
		var d strings.Builder
		for i := 0; i < len(bs); {
			j := i
			for j < len(bs) {
				if _, ok := has(bs[j]); !ok {
					break
				}
				j++
			}
			if j == i {
				i++
				continue
			}
			for k := i; k < j; k++ {
				v, _ := has(bs[k])
				cx, y := float64(chartL)+step*float64(k)+step/2, base-sign*v*scale
				switch {
				case j-i == 1: // one period alone: a short stroke
					d.WriteString("M" + f(cx-barW/2) + " " + f(y) + "L" + f(cx+barW/2) + " " + f(y))
				case k == i:
					d.WriteString("M" + f(cx) + " " + f(y))
				default:
					d.WriteString("L" + f(cx) + " " + f(y))
				}
			}
			i = j
		}
		if d.Len() > 0 {
			b.WriteString(`<path class="vorjahr ` + class + `" d="` + d.String() + `"></path>`)
		}
	}
	line("rein", func(x bucket) (float64, bool) { return x.vorjahr, x.hasVorjahr }, 1)
	line("einsp", func(x bucket) (float64, bool) { return x.vorjahrEinsp, x.hasVorjahrEins }, -1)
	// the legend and the table: only the series this span has
	has := map[string]bool{}
	for _, x := range bs {
		for k := range x.v {
			has[k] = true
		}
		for k := range x.est {
			has[k] = true
		}
	}
	b.WriteString("</svg>" + hours.html() + "<figcaption><ul class=legende>")
	for _, l := range []struct{ key, says string }{{"solar", "Erzeugt"}, {"bezug", "Netzbezug"}, {"einsp", "Ins Netz"}} {
		if has[l.key] {
			b.WriteString("<li><i class=" + l.key + "></i>" + l.says + "</li>")
		}
	}
	if anyEst {
		b.WriteString("<li><i class=schaetzung></i>geschätzt</li>")
	}
	if anyVorjahr || anyVorjahrEins {
		y := strings.Fields(title)
		b.WriteString("<li><i class=vorjahr></i>" + vorjahrWord(y) + "</li>")
	}
	b.WriteString("</ul></figcaption>")
	chartTable(&b, bs, has, anyVorjahr, anyVorjahrEins, hours)
	b.WriteString("</figure>")
	return b.String()
}

// chartTable is the chart's numbers as a table, in a fold: a row a bar
// with numbers, a column a series it has; Vorjahr's when it has them; the
// Tag chart's Verbrauch.
func chartTable(b *strings.Builder, bs []bucket, has map[string]bool, anyVorjahr, anyVorjahrEins bool, hours *wahlBalken) {
	b.WriteString("<details><summary>Als Tabelle</summary><table><thead><tr><th scope=col>Zeit</th>")
	for _, s := range energySeries {
		if has[s.key] {
			b.WriteString("<th scope=col>" + s.name + "</th>")
		}
	}
	if anyVorjahr {
		b.WriteString("<th scope=col>Vorjahr</th>")
	}
	if anyVorjahrEins {
		b.WriteString("<th scope=col>Vorjahr eingespeist</th>")
	}
	if hours != nil {
		b.WriteString("<th scope=col>Verbrauch</th>")
	}
	b.WriteString("</tr></thead><tbody>")
	for i, x := range bs {
		if len(x.v) == 0 && len(x.est) == 0 {
			continue
		}
		b.WriteString("<tr><th scope=row>" + html.EscapeString(x.long) + "</th>")
		for _, s := range energySeries {
			v, ok := x.v[s.key]
			e, okE := x.est[s.key]
			switch {
			case ok && okE:
				b.WriteString("<td>" + energyWords(v) + " + etwa " + roughWords(e) + "</td>")
			case ok:
				b.WriteString("<td>" + energyWords(v) + "</td>")
			case okE:
				b.WriteString("<td>etwa " + roughWords(e) + "</td>")
			case has[s.key]:
				b.WriteString("<td>–</td>")
			}
		}
		for _, c := range []struct {
			any, has bool
			v        float64
		}{{anyVorjahr, x.hasVorjahr, x.vorjahr}, {anyVorjahrEins, x.hasVorjahrEins, x.vorjahrEinsp}} {
			switch {
			case c.has:
				b.WriteString("<td>" + energyWords(c.v) + "</td>")
			case c.any:
				b.WriteString("<td>–</td>")
			}
		}
		b.WriteString(hours.cell(i) + "</tr>")
	}
	b.WriteString("</tbody></table></details>")
}

// chartAxis is the scale: the top, the line at 0, and the bottom when
// something went out — below the line, so its number is negative. The 0
// is left out where it would sit on another number.
func chartAxis(b *strings.Builder, up, down, base float64) {
	f := func(v float64) string { return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64) }
	grid := func(y float64, label string) {
		b.WriteString(`<line class=gitter x1=` + strconv.Itoa(chartL) + ` x2=` + strconv.Itoa(chartW-chartR) + ` y1=` + f(y) + ` y2=` + f(y) + `></line>`)
		b.WriteString(`<text class=achse x=` + strconv.Itoa(chartL-6) + ` y=` + f(y+4) + ` text-anchor=end>` + html.EscapeString(label) + `</text>`)
	}
	grid(float64(chartT), shortKWh(up))
	bottom := float64(chartH - chartB)
	if down > 0 {
		grid(bottom, "−"+shortKWh(down))
	}
	if base-chartT >= chartAxisGap && (down == 0 || bottom-base >= chartAxisGap) {
		b.WriteString(`<text class=achse x=` + strconv.Itoa(chartL-6) + ` y=` + f(base+4) + ` text-anchor=end>0</text>`)
	}
}

// chartAxisGap is how far apart two numbers on the scale must be to be read.
const chartAxisGap = 14

// roughOr is a measured amount as it is, an estimate rough.
func roughOr(pre string, v float64) string {
	if pre != "" {
		return roughWords(v)
	}
	return energyWords(v)
}

// vorjahrWord names last year in the legend: the year before the one in
// the chart's title ("Das Jahr 2026" → 2025), else "Vorjahr".
func vorjahrWord(title []string) string {
	if n := len(title); n > 0 {
		if y, err := strconv.Atoi(title[n-1]); err == nil {
			return strconv.Itoa(y - 1)
		}
	}
	return "Vorjahr"
}

// shortKWh is an axis label: "12 kWh", "0,8 kWh", a sliver to two
// places ("0,01 kWh"), never "0" for something.
func shortKWh(v float64) string {
	if v >= 10 {
		return strconv.Itoa(int(math.Round(v))) + " kWh"
	}
	return stundeKWh(v) + " kWh"
}

// verlaufStyle is the Energie page's look: the shared look's tokens and the chart's series
// colours, its only literals (data, scripts/farben-erlaubt.txt; checked for colour blindness and
// contrast on both grounds) — Solar yellow, Netz blue, Ins Netz green, Akku purple, Haus the
// accent's orange; the report's (haus#65) --ok better, --bad worse, never alone: the arrow, the
// sign and the word say it as well. The cards are the Android widget's (owner,
// 2026-11-03): black without a border in the dark, heavy type; in the
// light the page's white, also without a border.
const verlaufStyle = `<style>:root{--e-bezug:#4f8ff7;--e-einsp:#1fa592;--e-solar:#e3b341;--e-akku:#a78bfa;--e-karte:var(--bg)}
@media (prefers-color-scheme:light){:root{--e-bezug:#2f6fd6;--e-einsp:#0f8a78;--e-solar:#b07d00;--e-akku:#7c4ddb;--e-karte:var(--card)}}
.verlauf{margin:12px 0 0;padding:12px 10px 10px;background:var(--e-karte);border:0;border-radius:var(--radius-m)}
.verlauf svg{display:block;width:100%;height:auto}.verlauf .solar{fill:var(--e-solar)}.verlauf .bezug{fill:var(--e-bezug)}.verlauf .einsp{fill:var(--e-einsp)}
.verlauf .treffer{fill:transparent}.verlauf g:hover .treffer{fill:var(--line)}
.verlauf .gitter{stroke:var(--line)}.verlauf .nulllinie{stroke:var(--faint)}
.verlauf .achse{fill:var(--muted);font-size:12px;font-weight:600;font-variant-numeric:tabular-nums}
.legende{list-style:none;margin:8px 4px 0;padding:0;display:flex;flex-wrap:wrap;gap:4px 14px;font-size:.82rem;font-weight:600;color:var(--ink)}
.legende i{display:inline-block;width:10px;height:10px;border-radius:3px;margin-right:6px;vertical-align:-1px}.legende .solar{background:var(--e-solar)}.legende .bezug{background:var(--e-bezug)}.legende .einsp{background:var(--e-einsp)}
.verlauf details,.fluss details{margin:8px 4px 0;font-size:.82rem;overflow-x:auto}.verlauf summary,.fluss summary{cursor:pointer;color:var(--accent);min-height:44px;display:flex;align-items:center}
.verlauf table,.fluss table{width:100%;border-collapse:collapse;font-variant-numeric:tabular-nums}
.verlauf th,.verlauf td,.fluss th,.fluss td{padding:4px 6px;border-top:1px solid var(--line);text-align:right;font-weight:400}
.verlauf th[scope=row],.verlauf thead th:first-child,.fluss th{text-align:left}.verlauf thead th{color:var(--muted)}
.fluss-bild{background:var(--e-karte);border-radius:var(--radius-m);padding:10px 6px}
.fluss svg{display:block;width:100%;max-width:440px;height:auto;margin:0 auto;font-family:inherit}
.fluss .kante{--c:var(--e-solar)}.fluss .von-netz{--c:var(--e-bezug)}.fluss .von-akku{--c:var(--e-akku)}
.fluss .weg{fill:none;stroke:var(--c);stroke-linecap:round;opacity:.7}.fluss .pfeil{fill:var(--c)}
.fluss .lauf{fill:none;stroke:var(--e-karte);stroke-linecap:round;stroke-dasharray:1 11;opacity:.55;animation:fliesst 1.6s linear infinite}
@keyframes fliesst{to{stroke-dashoffset:-12}}@media (prefers-reduced-motion:reduce){.fluss .lauf{animation:none}}
.knoten.solar{--c:var(--e-solar)}.knoten.netz{--c:var(--e-bezug)}.knoten.akku{--c:var(--e-akku)}.knoten.haus{--c:var(--accent)}
.knoten .pill{fill:var(--c);fill-opacity:.18;stroke:var(--c);stroke-width:2.6}.knoten.aus .pill{fill:none;stroke:var(--faint);stroke-dasharray:5 4;stroke-width:2}
.knoten .fuell-spur,.knoten .fuell{fill:none;stroke:var(--c);stroke-width:3.5}.knoten .fuell-spur{opacity:.25}.knoten .fuell{stroke-linecap:round}
.knoten .fuell-schild{fill:var(--e-karte);stroke:var(--c);stroke-width:1.5}.knoten .fuell-messwert{fill:var(--c);font-size:11px;font-weight:800;font-variant-numeric:tabular-nums}
.knoten .messwert{fill:var(--ink);font-size:22px;font-weight:800;font-variant-numeric:tabular-nums}.knoten .zahl.lang{font-size:17px}
.knoten .wort{fill:var(--ink);font-size:12px;font-weight:700}.knoten .nm{fill:var(--c);font-weight:800}.knoten.aus .nm{fill:var(--faint)}
.knoten .grund{fill:var(--faint);font-size:11px;font-weight:600}.knoten .zweit{fill:var(--ink);font-size:12px;font-weight:700;font-variant-numeric:tabular-nums}
.fluss .autarkie{margin:4px 0 2px;text-align:center;font-size:1.05rem;font-weight:600;color:var(--ink)}.fluss .autarkie b{color:var(--ink);font-weight:800;font-variant-numeric:tabular-nums}
.karte ul.zahlen{background:none;border:0;border-radius:0;display:grid;grid-template-columns:repeat(auto-fill,minmax(148px,1fr));gap:8px}
.karte .zahlen li,.karte .zahlen li:first-child{background:var(--e-karte);border:0;border-radius:var(--radius-m);padding:11px 13px 12px;display:flex;flex-direction:column;align-items:flex-start;gap:3px}
.karte ul.legende{background:none;border:0;border-radius:0}.karte .legende li{padding:0;border:0;min-height:0}.zahlen .name{font-size:.85rem;font-weight:700;color:var(--ink)}
.zahlen .messwert{font-size:1.45rem;font-weight:800;line-height:1.2;font-variant-numeric:tabular-nums;color:var(--ink)}.karte .zahlen .k{font-size:.78rem;margin:0}
.karte>ul{background:var(--e-karte);border:0}
.delta{display:inline-flex;align-items:center;gap:4px;padding:1px 8px;border-radius:999px;font-size:.78rem;font-weight:700;font-variant-numeric:tabular-nums;white-space:nowrap}
.delta.gut{color:var(--ok);background:var(--ok-soft)}.delta.schlecht{color:var(--bad);background:var(--bad-soft)}.delta.neutral,.delta.gleich{color:var(--muted);background:var(--line)}
.verlauf .schaetzung.solar{fill:url(#schraffur-solar);stroke:var(--e-solar)}.verlauf .schaetzung.bezug{fill:url(#schraffur-bezug);stroke:var(--e-bezug)}.verlauf .schaetzung.einsp{fill:url(#schraffur-einsp);stroke:var(--e-einsp)}.verlauf .schaetzung{stroke-width:1}
.verlauf .vorjahr{fill:none;stroke:var(--ink);stroke-width:1.6;stroke-dasharray:5 3;stroke-linejoin:round}.verlauf .vorjahr.einsp{stroke:var(--muted)}.verlauf .heute{stroke:var(--accent);stroke-width:1.2;stroke-dasharray:3 3}
.verlauf .heute-text{fill:var(--accent);font-size:11px;font-weight:700}
.legende .schaetzung{background:repeating-linear-gradient(45deg,var(--muted) 0 2px,transparent 2px 5px);box-shadow:inset 0 0 0 1px var(--muted)}
.legende .vorjahr{width:16px;height:2px;vertical-align:3px;border-radius:0;background:repeating-linear-gradient(90deg,var(--ink) 0 5px,transparent 5px 8px)}
@media (min-width:900px){body>.parts,body>.abschnitt,body>.prognose,body>.vergleich{grid-column:1/-1}body>.verlauf{grid-column:auto;margin-top:46px;align-self:start}
.vergleich ul.zahlen{grid-template-columns:repeat(3,minmax(0,1fr))}
.prognose ul.zahlen{grid-template-columns:repeat(3,minmax(0,1fr))}}</style>`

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
