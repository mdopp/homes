package pages

import (
	"math"
	"strconv"

	"github.com/mdopp/homes/internal/energie"
)

// The flow picture (the owner, 2026-10-22: "Spinnen-Diagramme, die
// Eingang / Ausgang / Verbrauch / Erzeugung übersichtlich darstellen";
// 2026-11-03, the Android widget's second round: "Das Design kann gerne
// auch auf die Webseite"): Solar, Netz, Akku and Haus as pills spread
// over the width — Solar on top, Netz left, Akku right, Haus below — each
// with its number in bold and its name in its colour with what it does
// now; how full the battery is as a ring around its pill. Only the ways
// the power takes now are drawn, from the source's border to the
// destination's, as thick as they carry, the arrowhead at the
// destination pointing in. The same as a table for a screen reader. The
// history draws its span the same way, in kWh (owner, 2026-11-03): every
// way with a total, no battery ring (a charge is a moment, not a span),
// and the span's Autarkie under it.

// flussKnoten are the picture's nodes in the order its words name them.
var flussKnoten = []struct{ key, name string }{{"solar", "Solar"}, {"haus", "Haus"}, {"netz", "Netz"}, {"akku", "Akku"}}

// fluss is what the picture draws: which nodes the house has (da), which
// of them are known, why one is not, and the amounts — power in W now,
// or energy in kWh over a span.
type fluss struct {
	title                                      string
	spanne                                     bool
	da                                         map[string]bool
	known                                      map[string]bool
	off                                        map[string]string // why a node is not known: "nicht erreichbar"
	solar, haus, bezug, einsp, laden, entladen float64
	// over a span the grid has both ways; hasBezug/hasEinsp say which the
	// history reads
	hasBezug, hasEinsp bool
	// how full the battery is now, in %: a ring around the Akku pill
	fuell    float64
	hasFuell bool
}

// kanten are the ways the power takes.
type kanten struct{ solarHaus, solarAkku, solarNetz, netzHaus, netzAkku, akkuHaus float64 }

// flussJetzt is the power now, from the flow legs: grid +W drawn −W fed
// in, battery +W charging −W discharging; under a watt is resting.
func flussJetzt(legs []energie.Leg) fluss {
	f := fluss{title: "Jetzt", da: map[string]bool{}, known: map[string]bool{}, off: map[string]string{}}
	node := map[string]string{"pv": "solar", "house": "haus", "grid": "netz", "battery": "akku"}
	for _, l := range legs {
		k := node[l.Key]
		if k == "" {
			continue
		}
		f.da[k] = true
		w, ok := watts(l.State)
		switch {
		case l.State.State == "unavailable":
			f.off[k] = "nicht erreichbar"
			continue
		case !ok:
			f.off[k] = "unbekannt"
			continue
		}
		f.known[k] = true
		switch k {
		case "solar":
			f.solar = math.Max(0, w)
		case "haus":
			f.haus = math.Max(0, w)
		case "netz":
			switch sign(w) {
			case 1:
				f.bezug = w
			case -1:
				f.einsp = -w
			}
		case "akku":
			switch sign(w) {
			case 1:
				f.laden = w
			case -1:
				f.entladen = -w
			}
		}
	}
	return f
}

// flussSpanne is a span's amounts from its bars: what the sun made, what
// came from the grid and went into it; the house used Solar − Ins Netz +
// Netzbezug, and what the battery gave less what it took. A series the history has but
// this span has no value for is "keine Werte", and the house then is not
// known either.
func flussSpanne(title string, bs []bucket, daily, hourly amounts) fluss {
	f := fluss{title: title, spanne: true, da: map[string]bool{}, known: map[string]bool{}, off: map[string]string{}}
	sum := map[string]float64{}
	has := map[string]bool{}
	for _, x := range bs {
		for k, v := range x.v {
			sum[k] += v
			has[k] = true
		}
	}
	named := func(k string) bool { return daily[k] != nil || hourly[k] != nil }
	f.hasBezug, f.hasEinsp = named("bezug"), named("einsp")
	f.da["solar"], f.da["netz"] = named("solar"), f.hasBezug || f.hasEinsp
	f.da["haus"] = f.da["solar"] || f.da["netz"]
	f.known["solar"] = has["solar"]
	f.known["netz"] = (!f.hasBezug || has["bezug"]) && (!f.hasEinsp || has["einsp"])
	f.known["haus"] = (!f.da["solar"] || f.known["solar"]) && (!f.da["netz"] || f.known["netz"])
	for _, k := range []string{"solar", "netz", "haus"} {
		if f.da[k] && !f.known[k] {
			f.off[k] = "keine Werte"
		}
	}
	f.solar, f.bezug, f.einsp = sum["solar"], sum["bezug"], sum["einsp"]
	f.haus = math.Max(0, f.solar-f.einsp+f.bezug+sum["entladen"]-sum["geladen"])
	return f
}

// least is the smallest amount the picture draws: a watt now, 50 Wh over
// a span (it reads "0,1 kWh").
func (f fluss) least() float64 {
	if f.spanne {
		return 0.05
	}
	return 1
}

// words is an amount the picture's way: W/kW now, kWh over a span.
func (f fluss) words(v float64) string {
	if f.spanne {
		return energyWords(v)
	}
	return powerWords(v)
}

// kanten are the ways, when every node the house has is known: now, the
// sun into the house first, then into the battery, then into the grid;
// what the house needs beyond it from the battery, then from the grid,
// and a battery charging beyond the sun from the grid. Over a span the
// counters say it: what went into the grid came from the sun, the rest
// of the sun stayed, the grid's Bezug went into the house.
func (f fluss) kanten() (kanten, bool) {
	if !f.da["haus"] {
		return kanten{}, false
	}
	for k, da := range f.da {
		if da && !f.known[k] {
			return kanten{}, false
		}
	}
	var k kanten
	if f.spanne {
		k.solarNetz = math.Min(f.solar, f.einsp)
		k.solarHaus = f.solar - k.solarNetz
		k.netzHaus = f.bezug
		return k, true
	}
	rest := f.solar
	k.solarHaus = math.Min(rest, f.haus)
	rest -= k.solarHaus
	k.solarAkku = math.Min(rest, f.laden)
	rest -= k.solarAkku
	k.solarNetz = math.Min(rest, f.einsp)
	need := f.haus - k.solarHaus
	k.akkuHaus = math.Min(need, f.entladen)
	need -= k.akkuHaus
	k.netzHaus = math.Min(need, f.bezug)
	k.netzAkku = math.Max(0, math.Min(f.laden-k.solarAkku, f.bezug-k.netzHaus))
	return k, true
}

// satz is what a pill says under its number: the node's name (drawn in
// its colour) with the words before and after it — "Solar erzeugt",
// "ins Netz", "Netz ruht".
type satz struct{ vor, name, nach string }

func (s satz) String() string { return s.vor + s.name + s.nach }

// knotenText is a pill's number and sentence; a node not known has no
// number, only its reason. The words read for a moment and for a span
// alike: "Solar erzeugt", "Haus verbraucht", "ins Netz"; over a span the
// grid's both ways are its number and the second number under the pill
// (zweit).
func (f fluss) knotenText(key, name string) (zahl string, s satz) {
	s.name = name
	if !f.known[key] {
		return "", s
	}
	switch key {
	case "solar":
		return f.words(f.solar), satz{"", name, " erzeugt"}
	case "haus":
		return f.words(f.haus), satz{"", name, " verbraucht"}
	case "netz":
		switch {
		case f.spanne && f.hasBezug:
			return f.words(f.bezug), satz{"aus dem ", name, ""}
		case f.spanne, f.einsp > 0:
			return f.words(f.einsp), satz{"ins ", name, ""}
		case f.bezug > 0:
			return f.words(f.bezug), satz{"aus dem ", name, ""}
		}
		return f.words(0), satz{"", name, " ruht"}
	case "akku":
		switch {
		case f.spanne && f.laden > 0:
			return f.words(f.laden), satz{"", name, " geladen"}
		case f.spanne && f.entladen > 0:
			return f.words(f.entladen), satz{"", name, " entladen"}
		case f.laden > 0:
			return f.words(f.laden), satz{"", name, " lädt"}
		case f.entladen > 0:
			return f.words(f.entladen), satz{"", name, " entlädt"}
		}
		return f.words(0), satz{"", name, " ruht"}
	}
	return "", s
}

// zweit is the grid's other way over a span, under its pill: what went
// into it when the pill says what came from it; "" otherwise.
func (f fluss) zweit() string {
	if f.spanne && f.known["netz"] && f.hasBezug && f.hasEinsp {
		return f.words(f.einsp) + " ins Netz"
	}
	return ""
}

// flussWege are the ways, by their nodes, the colour they are drawn in
// (the source's: the sun's, the grid's, the battery's) and what they carry.
func flussWege(k kanten) []struct {
	von, nach string
	v         float64
} {
	return []struct {
		von, nach string
		v         float64
	}{
		{"solar", "haus", k.solarHaus}, {"solar", "akku", k.solarAkku}, {"solar", "netz", k.solarNetz},
		{"akku", "haus", k.akkuHaus}, {"netz", "haus", k.netzHaus}, {"netz", "akku", k.netzAkku},
	}
}

// autarkie is, over a span, the share of what the house used that did not
// come from the grid; "" where that cannot be said.
func (f fluss) autarkie() string {
	if e, ok := f.eigen(); ok {
		return share(e)
	}
	return ""
}

// eigen is the share of what the house used that did not come from the grid, 0–1.
func (f fluss) eigen() (float64, bool) {
	k, ok := f.kanten()
	in := k.solarHaus + k.akkuHaus + k.netzHaus
	if !f.spanne || !ok || !f.da["solar"] || !f.da["netz"] || in < f.least() {
		return 0, false
	}
	if f.haus < f.least() {
		return 0, false
	}
	return math.Max(0, 1-f.bezug/f.haus), true // all of the grid's, also what the battery took of it
}

// share is a share as whole percent: "63 %".
func share(v float64) string { return strconv.Itoa(int(math.Round(v*100))) + " %" }
