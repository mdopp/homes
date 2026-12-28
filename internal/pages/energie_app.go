package pages

import (
	"math"
	"net/http"
	"time"
)

// Energie as the app's own screen (owner 2026-12-26): the page's numbers and
// words, which the app draws: the picture of now, the chosen span's totals
// and bars, the comparisons and the forecast.
type (
	enAntwort struct {
		Hinweis   string     `json:"hinweis,omitempty"` // why there is nothing, or no history
		Jetzt     *enFluss   `json:"jetzt,omitempty"`
		Zeitraum  string     `json:"zeitraum"`
		Titel     string     `json:"titel,omitempty"` // the bars'
		Summe     *enFluss   `json:"summe,omitempty"`
		Balken    []enBalken `json:"balken,omitempty"`
		Wahl      int        `json:"wahl"`  // the bar shown first
		Heute     float64    `json:"heute"` // where now falls, in bars; −1: not shown
		Vergleich []enZahlen `json:"vergleich,omitempty"`
		// the page after the sketch of 2026-12-28 (energie_bild.go)
		Gestern *enFluss `json:"gestern,omitempty"` // Tag: what yesterday came to
		Gegen   *enGegen `json:"gegen,omitempty"`   // Monat and Jahr against last year's
	}
	enFluss struct {
		Titel    string     `json:"titel"`
		Knoten   []enKnoten `json:"knoten"`
		Wege     []enWeg    `json:"wege"`
		Autarkie string     `json:"autarkie,omitempty"`
		// now: one sentence, and whether the sun is down; over a span: the
		// share without the grid (0–100), the amounts, what used most
		Satz  string             `json:"satz,omitempty"`
		Nacht bool               `json:"nacht,omitempty"`
		Eigen *float64           `json:"eigen,omitempty"`
		KWh   map[string]float64 `json:"kwh,omitempty"`
		Dinge string             `json:"dinge,omitempty"`
	}
	enKnoten struct {
		ID   string   `json:"id"` // solar, haus, netz, akku
		Zahl string   `json:"zahl,omitempty"`
		Text string   `json:"text"`
		Mehr string   `json:"mehr,omitempty"` // the grid's other way over a span
		Voll *float64 `json:"voll,omitempty"` // the battery, 0–100
		Watt *float64 `json:"watt,omitempty"` // now; grid and battery: into the house, out of it below 0
	}
	enWeg struct {
		Von  string  `json:"von"`
		Nach string  `json:"nach"`
		Teil float64 `json:"teil"` // of the strongest way, 0–1
	}
	// enBalken: kWh by hausReihen; geschaetzt the rest of its period.
	enBalken struct {
		Kurz  string `json:"kurz,omitempty"`
		Lang  string `json:"lang"`
		Haus  string `json:"haus"`            // what the house used, from where
		Dinge string `json:"dinge,omitempty"` // what used most of it
		Satz  string `json:"satz"`            // „Juli: 347 kWh verbraucht“
		Woher string `json:"woher,omitempty"` // „210 von der Sonne · 12 aus dem Netz“
		// Tag: yesterday's same hour, behind today's (owner 2026-12-28)
		Gestern    map[string]float64 `json:"gestern,omitempty"`
		KWh        map[string]float64 `json:"kwh"`
		Geschaetzt map[string]float64 `json:"geschaetzt,omitempty"`
		Vorjahr    *float64           `json:"vorjahr,omitempty"` // what the house used then
	}
	enZahlen struct {
		Titel  string   `json:"titel"`
		Text   string   `json:"text,omitempty"`
		Zeilen []enZahl `json:"zeilen,omitempty"`
	}
	enZahl struct {
		Name  string `json:"name"`
		Zahl  string `json:"zahl"`
		Gegen string `json:"gegen,omitempty"` // „−12 % · besser“
		Gut   *bool  `json:"gut,omitempty"`
		Text  string `json:"text,omitempty"`
	}
)

// EnergieApp answers GET /napi/energie?zeitraum= for the device's person.
func EnergieApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	return func(w http.ResponseWriter, r *http.Request, person string) {
		view := zeitraumOf(r)
		x := energieLesen(r, cfg, view)
		out := enAntwort{Hinweis: x.sagt, Zeitraum: view, Heute: -1}
		if x.hatJetzt {
			out.Jetzt = enBild(x.jetzt)
			enJetzt(out.Jetzt, x.jetzt, x.nacht)
		}
		if x.hatVerlauf {
			now, loc := cfg.clock()
			enVerlauf(&out, x, view, now, loc)
		}
		fdSagen(w, http.StatusOK, out)
	}
}

func enVerlauf(out *enAntwort, x energieStand, view string, now time.Time, loc *time.Location) {
	switch {
	case x.err != nil:
		out.Hinweis = saysNoEnergyHistory
		return
	case len(x.daily) == 0 && len(x.hourly) == 0:
		out.Hinweis = saysNoStatsYet
		return
	}
	title, bs := buckets(view, now, loc, x.daily, x.hourly, zaehlerReihen)
	tage, stunden := hausTeile(x.daily), hausTeile(x.hourly)
	_, haus := buckets(view, now, loc, tage, stunden, hausReihen)
	any := false
	for _, b := range bs {
		any = any || len(b.v) > 0
	}
	if any {
		out.Titel = title
		summe := flussSpanne(spanneTitel(view, title), bs, x.daily, x.hourly)
		out.Summe = enBild(summe)
		out.Heute = schaetze(view, now, loc, tage, haus, hausReihen)
		a := x.daily
		if view == "tag" {
			a = x.hourly
		}
		wahl := wahlOf(view, bs, a, x.geraete, now.In(loc))
		out.Wahl = wahl.wahl
		enSumme(out.Summe, summe, wahl.stunden, haus)
		for i, b := range haus {
			z := enBalken{Kurz: b.label, Lang: wahl.name[i], Haus: wahl.worte[i][0], Dinge: wahl.worte[i][1], KWh: b.v, Geschaetzt: b.est}
			z.Satz, z.Woher = balkenWorte(view, b, wahl, i)
			if b.hasVorjahr {
				z.Vorjahr = &b.vorjahr
			}
			out.Balken = append(out.Balken, z)
		}
	} else {
		out.Hinweis = saysNothingInSpan
	}
	alle := vergleiche(now, loc, x.daily)
	today := midnight(now, loc)
	if view == "tag" {
		enGestern(out, x, bs, haus, now, loc)
	}
	out.Gegen = gegenVorjahr(view, today, loc, x.daily)
	if p, ok := prognose(today, time.Date(today.Year(), time.January, 1, 0, 0, 0, 0, loc), loc, x.daily); ok {
		alle = append(alle, p)
	}
	for _, c := range alle {
		k := enZahlen{Titel: c.title, Text: c.hinweis}
		if len(c.z) == 0 {
			k.Text = c.satz[0]
		}
		for _, z := range c.z {
			e := enZahl{Name: z.name, Zahl: z.wert, Gegen: z.gegen.text(), Text: z.detail}
			if gut := z.gegen.klasse == "gut"; gut || z.gegen.klasse == "schlecht" {
				e.Gut = &gut
			}
			k.Zeilen = append(k.Zeilen, e)
		}
		out.Vergleich = append(out.Vergleich, k)
	}
}

// enBild is the picture f: its nodes with their words, and the ways the power takes.
func enBild(f fluss) *enFluss {
	out := &enFluss{Titel: f.title, Knoten: []enKnoten{}, Wege: []enWeg{}, Autarkie: f.autarkie()}
	for _, n := range flussKnoten {
		if !f.da[n.key] {
			continue
		}
		zahl, s := f.knotenText(n.key, n.name)
		k := enKnoten{ID: n.key, Zahl: zahl, Text: s.String()}
		switch {
		case !f.known[n.key]:
			k.Text = n.name + " " + f.off[n.key]
		case n.key == "netz":
			k.Mehr = f.zweit()
		}
		if n.key == "akku" && f.hasFuell {
			k.Voll = &f.fuell
		}
		out.Knoten = append(out.Knoten, k)
	}
	if k, ok := f.kanten(); ok {
		big := 0.0
		for _, w := range flussWege(k) {
			if w.v >= f.least() && f.da[w.von] && f.da[w.nach] {
				big = math.Max(big, w.v)
				out.Wege = append(out.Wege, enWeg{w.von, w.nach, w.v})
			}
		}
		for i := range out.Wege {
			out.Wege[i].Teil /= big
		}
	}
	return out
}
