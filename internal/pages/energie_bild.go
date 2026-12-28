package pages

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/energie"
	"github.com/mdopp/homes/internal/ha"
)

// The app's Energie page after the sketch the owner approved (2026-12-28,
// „Ja bitte genau so bauen!“): one sentence and a drawn house for now, one
// share, one chart and three numbers for a span, and this year against the
// last as bars. What the drawing needs beyond the page's words, as numbers.
type (
	enGegen struct {
		Jahr   int            `json:"jahr"`
		Text   string         `json:"text"` // how the rest is estimated, or why there is nothing yet
		Zeilen []enGegenReihe `json:"zeilen,omitempty"`
	}
	// enGegenReihe is one series in kWh: measured until yesterday, the rest
	// estimated, and last year's same days and its rest, when HA has them all.
	enGegenReihe struct {
		ID          string   `json:"id"` // solar, bezug, einsp
		Ist         float64  `json:"ist"`
		Rest        float64  `json:"rest"`
		Vorjahr     *float64 `json:"vorjahr,omitempty"`
		VorjahrRest *float64 `json:"vorjahr_rest,omitempty"`
		Satz        string   `json:"satz,omitempty"` // „6 % mehr Sonne · besser“
		Gut         *bool    `json:"gut,omitempty"`
		Text        string   `json:"text,omitempty"` // which days are compared, when not all
	}
)

// hausTeile turns what the meters say, hour by hour or day by day, into what
// the house used from the sun, the battery and the grid, and what went into
// the battery and the grid: every span's bars add up from the same hours or
// days. Days before the battery was counted are there without it.
func hausTeile(a amounts) amounts {
	out := amounts{}
	for _, m := range []string{"solar", "bezug", "einsp", "entladen", "geladen"} {
		for at := range a[m] {
			s := energie.Stunde{Solar: a["solar"][at], Einsp: a["einsp"][at], Bezug: a["bezug"][at], Entladen: a["entladen"][at], Geladen: a["geladen"][at]}
			for _, t := range []struct {
				key, von string
				v        float64
			}{{"solar", "solar", s.Selbst()}, {"akku", "entladen", s.Akku()}, {"bezug", "bezug", s.Netz()}, {"geladen", "geladen", s.Geladen}, {"einsp", "einsp", s.Einsp}} {
				if a[t.von] == nil {
					continue
				}
				if out[t.key] == nil {
					out[t.key] = map[int64]float64{}
				}
				out[t.key][at] = t.v
			}
		}
	}
	return out
}

// istNacht asks HA's sun; without it, no power from the roof is night.
func istNacht(states []ha.State, f fluss) bool {
	for _, s := range states {
		if s.EntityID == "sun.sun" {
			return s.State == "below_horizon"
		}
	}
	return f.known["solar"] && f.solar < 1
}

// enJetzt adds the sentence, the night and each node's power.
func enJetzt(out *enFluss, f fluss, nacht bool) {
	out.Satz, out.Nacht = jetztSatz(f), nacht
	watt := map[string]float64{"solar": f.solar, "haus": f.haus, "netz": f.bezug - f.einsp, "akku": f.entladen - f.laden}
	for i, k := range out.Knoten {
		if w := watt[k.ID]; f.known[k.ID] {
			out.Knoten[i].Watt = &w
		}
	}
}

// jetztSatz is what carries the house now, in one sentence; "" when a
// meter it needs does not answer.
func jetztSatz(f fluss) string {
	k, ok := f.kanten()
	braucht := k.solarHaus + k.akkuHaus + k.netzHaus
	switch {
	case !ok:
		return ""
	case braucht < f.least():
		return "Das Haus braucht gerade nichts"
	case k.solarHaus >= 0.95*braucht:
		return "Die Sonne schafft alles"
	case k.solarHaus >= braucht/2:
		return "Die Sonne schafft das meiste"
	case k.akkuHaus >= braucht/2:
		return "Der Akku trägt das Haus"
	case k.netzHaus >= braucht/2:
		return "Der Strom kommt aus dem Netz"
	}
	return "Sonne, Akku und Netz helfen zusammen"
}

// enSumme adds a span's numbers, its bars' (haus) in sum, and what used most
// over all of them. eigen counts all that came from the grid, also what the
// battery took of it.
func enSumme(out *enFluss, f fluss, stunden []energie.Stunde, haus []bucket) {
	if e, ok := f.eigen(); ok {
		e = math.Round(e * 100)
		out.Eigen = &e
	}
	out.KWh = map[string]float64{}
	for _, b := range haus {
		for k, v := range b.v {
			out.KWh[k] += v
		}
	}
	if f.known["haus"] {
		out.KWh["haus"] = out.KWh["solar"] + out.KWh["akku"] + out.KWh["bezug"]
	}
	var alle energie.Stunde
	for _, s := range stunden {
		alle.Solar, alle.Einsp, alle.Bezug = alle.Solar+s.Solar, alle.Einsp+s.Einsp, alle.Bezug+s.Bezug
		alle.Entladen, alle.Geladen = alle.Entladen+s.Entladen, alle.Geladen+s.Geladen
		if alle.Geraete == nil {
			alle.Geraete = append(alle.Geraete, s.Geraete...)
			continue
		}
		for i, g := range s.Geraete { // every bar has the same devices in the same order
			alle.Geraete[i].KWh += g.KWh
		}
	}
	out.Dinge = meiste(alle)
}

// enGestern lays yesterday behind the day: each hour's amounts, what the day
// came to, and an hour without a value yet says yesterday's. The bars are
// there from midnight on, before today has a value.
func enGestern(out *enAntwort, x energieStand, heute, haus []bucket, now time.Time, loc *time.Location) {
	mittag := midnight(now, loc).Add(-12 * time.Hour)
	_, bs := buckets("tag", mittag, loc, x.daily, x.hourly, zaehlerReihen)
	_, teile := buckets("tag", mittag, loc, nil, hausTeile(x.hourly), hausReihen)
	alt := wahlOf("tag", bs, x.hourly, x.geraete, mittag)
	je := map[int]int{} // by the clock: a day may have 23 or 25 hours
	any := false
	for i, b := range bs {
		je[time.Unix(b.at, 0).In(loc).Hour()] = i
		any = any || len(b.v) > 0
	}
	if !any {
		return
	}
	f := flussSpanne("Gestern", bs, x.daily, x.hourly)
	out.Gestern = enBild(f)
	enSumme(out.Gestern, f, alt.stunden, teile)
	if len(out.Balken) == 0 { // nothing today yet
		w := wahlOf("tag", heute, x.hourly, x.geraete, now.In(loc))
		for i, b := range haus {
			out.Balken = append(out.Balken, enBalken{Kurz: b.label, Lang: w.name[i], Haus: w.worte[i][0], KWh: b.v})
			out.Balken[i].Satz, out.Balken[i].Woher = balkenWorte("tag", b, w, i)
		}
		out.Titel, out.Wahl = "Heute, Stunde für Stunde", w.wahl
	}
	for i, b := range haus {
		j, ok := je[time.Unix(b.at, 0).In(loc).Hour()]
		if !ok || len(bs[j].v) == 0 {
			continue
		}
		z := &out.Balken[i]
		z.Gestern = teile[j].v
		if len(b.v) == 0 {
			satz, woher := balkenWorte("tag", teile[j], alt, j)
			z.Satz, z.Woher = strings.Replace(satz, ":", " gestern:", 1), woher
			z.Dinge = ""
		}
	}
}

// balkenWorte are a touched bar's lines: what the house used, from where, and
// under that what went into the battery and the grid.
func balkenWorte(view string, b bucket, w *wahlBalken, i int) (satz, woher string) {
	name := w.name[i]
	if view == "jahr" {
		name, _, _ = strings.Cut(b.long, " ")
	}
	if !w.hat[i] {
		return name + ": noch keine Werte", ""
	}
	satzVon := func(keys ...string) string {
		var teile []string
		for _, k := range keys {
			if v := b.v[k]; v >= 0.005 {
				teile = append(teile, stundeKWh(v)+" "+teilWorte[k])
			}
		}
		return strings.Join(teile, " · ")
	}
	woher = strings.Trim(satzVon("solar", "akku", "bezug")+"\n"+satzVon("geladen", "einsp"), "\n")
	return name + ": " + stundeKWh(b.v["solar"]+b.v["akku"]+b.v["bezug"]) + " kWh verbraucht", woher
}

var teilWorte = map[string]string{"solar": "von der Sonne", "akku": "aus dem Akku", "bezug": "aus dem Netz", "geladen": "in den Akku", "einsp": "ins Netz"}

// gegenVorjahr is this month or year against last year's: the days until
// yesterday, and what the rest may bring; nil for the shorter spans.
func gegenVorjahr(view string, today time.Time, loc *time.Location, daily amounts) *enGegen {
	jahr := time.Date(today.Year(), time.January, 1, 0, 0, 0, 0, loc)
	von, bis, leer := jahr, jahr.AddDate(1, 0, 0), saysYearJustBegun
	switch view {
	case "monat":
		von = time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, loc)
		bis, leer = von.AddDate(0, 1, 0), saysMonthJustBegun
	case "jahr":
	default:
		return nil
	}
	out := &enGegen{Jahr: today.Year(), Text: leer}
	if !von.Before(today) {
		return out
	}
	for _, key := range []string{"solar", "bezug", "einsp"} {
		days := daily[key]
		e, ok := schaetzerFor(today, jahr, loc, days)
		if !ok {
			continue
		}
		if len(out.Zeilen) == 0 {
			out.Text = wieGeschaetzt(e.wieVorjahr) + "."
		}
		z := enGegenReihe{ID: key, Rest: e.est(today, bis)}
		z.Ist, _ = sumDays(days, von, today)
		ab := gemeinsamAb(von, today, e.first, 1, 0)
		if !ab.Before(today) {
			erst := maxTime(e.first.AddDate(1, 0, 0), von)
			z.Text = "Vergleich ab " + months[erst.Month()-1] + " " + strconv.Itoa(erst.Year())
			out.Zeilen = append(out.Zeilen, z)
			continue
		}
		damals := back(today, 1, 0, true)
		jetzt, _ := sumDays(days, ab, today)
		alt, _ := sumDays(days, back(ab, 1, 0, false), damals)
		z.Satz, z.Gut = gegenSatz(key, deltaOf(key, jetzt, alt))
		if ab.After(von) {
			z.Text = "verglichen ab dem " + strconv.Itoa(ab.Day()) + ". " + months[ab.Month()-1]
		} else {
			rest, _ := sumDays(days, damals, back(bis, 1, 0, true))
			z.Vorjahr, z.VorjahrRest = &alt, &rest
		}
		out.Zeilen = append(out.Zeilen, z)
	}
	return out
}

// gegenSatz is a change in words: „6 % mehr Sonne · besser“; gut is nil
// where more is neither good nor bad.
func gegenSatz(key string, d delta) (satz string, gut *bool) {
	was := ""
	if key == "solar" {
		was = " Sonne"
	}
	switch {
	case d.klasse == "":
		return "", nil
	case d.klasse == "gleich":
		return "gleich viel" + was, nil
	case d.pfeil == "▲":
		satz = strings.TrimPrefix(d.signed, "+") + " % mehr" + was
	default:
		satz = strings.TrimPrefix(d.signed, "−") + " % weniger" + was
	}
	if d.wort != "" {
		besser := d.klasse == "gut"
		return satz + " · " + d.wort, &besser
	}
	return satz, nil
}
