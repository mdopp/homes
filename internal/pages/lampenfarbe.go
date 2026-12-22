package pages

import (
	"math"
	"strconv"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/texte"
)

// lampenfarbe is one colour chip in a colour lamp's sheet (owner,
// 2026-12-09: „Du hast mir nirgends in der App die Möglichkeit gelassen die
// Farbe anzupassen.“): a white by its kelvin (light.turn_on's
// color_temp_kelvin), or a colour by its rgb_color, which is the chip's own
// swatch. The swatches are lamp colours, the family's content, not the
// pages' look (scripts/farben-erlaubt.txt). homes-android's
// ui/DeviceControls.kt has the same table.
type lampenfarbe struct {
	wert   string // the form's farbe
	wort   texte.ID
	kelvin int    // a white's colour temperature; 0: a colour
	swatch string // #rrggbb: what the chip shows, and a colour's rgb_color
}

var lampenfarben = []lampenfarbe{
	{"warmweiss", texte.FarbeWarmweiss, 2700, "#ffc98a"},
	{"neutral", texte.FarbeNeutral, 4000, "#fff1dc"},
	{"kaltweiss", texte.FarbeKaltweiss, 6500, "#e4eeff"},
	{"rot", texte.FarbeRot, 0, "#ff0000"},
	{"orange", texte.FarbeOrange, 0, "#ff8000"},
	{"gelb", texte.FarbeGelb, 0, "#ffd500"},
	{"gruen", texte.FarbeGruen, 0, "#00ff00"},
	{"blau", texte.FarbeBlau, 0, "#0000ff"},
	{"lila", texte.FarbeLila, 0, "#9900ff"},
	{"pink", texte.FarbePink, 0, "#ff0099"},
}

// lampenSwatch is the colour a lamp that is on shows on the plan: its
// chip's swatch (lampeJetzt); "" for none.
func lampenSwatch(s ha.State) string {
	w := lampeJetzt(s)
	for _, f := range lampenfarben {
		if w != "" && f.wert == w {
			return f.swatch
		}
	}
	return ""
}

// HA's colour modes (ColorMode): a white by kelvin, a colour by hue.
var (
	weissModi = map[string]bool{"color_temp": true, "hs": true, "xy": true, "rgb": true, "rgbw": true, "rgbww": true}
	farbModi  = map[string]bool{"hs": true, "xy": true, "rgb": true, "rgbw": true, "rgbww": true}
)

// farbDaten is light.turn_on's data for a chip's farbe; !ok for a word
// that is no chip.
func farbDaten(wert string) (map[string]any, bool) {
	for _, f := range lampenfarben {
		if f.wert != wert {
			continue
		}
		if f.kelvin > 0 {
			return map[string]any{"color_temp_kelvin": f.kelvin}, true
		}
		return map[string]any{"rgb_color": rgbVon(f.swatch)}, true
	}
	return nil, false
}

// rgbVon is #rrggbb as HA's rgb_color.
func rgbVon(hex string) []int {
	out := make([]int, 3)
	for i := range out {
		v, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		out[i] = int(v)
	}
	return out
}

// lampenFarben are the chips for s, as its supported_color_modes allow:
// the whites for a lamp with colour temperature or colour, the colours for
// one with colour; the one it shows now marked (lampeJetzt). None for a
// lamp that only switches or dims.
func lampenFarben(s ha.State) []cards.Farbe {
	jetzt := lampeJetzt(s)
	var out []cards.Farbe
	for _, f := range lampenWahl(s) {
		out = append(out, cards.Farbe{Label: texte.T(f.wort), Wert: f.wert, Swatch: f.swatch, Jetzt: f.wert == jetzt})
	}
	return out
}

// lampenWahl are the chips s's supported_color_modes allow (lampenFarben),
// the Rundgang's farbwahl too.
func lampenWahl(s ha.State) []lampenfarbe {
	weiss, farbe := false, false
	modes, _ := s.Attributes["supported_color_modes"].([]any)
	for _, m := range modes {
		v, _ := m.(string)
		weiss, farbe = weiss || weissModi[v], farbe || farbModi[v]
	}
	var out []lampenfarbe
	for _, f := range lampenfarben {
		if f.kelvin > 0 && weiss || f.kelvin == 0 && farbe {
			out = append(out, f)
		}
	}
	return out
}

// lampeJetzt is the chip a lamp that is on shows now: the nearest white by
// its kelvin (color_temp_kelvin, else HA's older mireds), or the nearest
// colour by hue within 25°, while it is clearly coloured; "" for none.
func lampeJetzt(s ha.State) string {
	if s.State != "on" {
		return ""
	}
	mode, _ := s.Attributes["color_mode"].(string)
	if mode == "color_temp" {
		k, ok := number(s.Attributes["color_temp_kelvin"])
		if m, isM := number(s.Attributes["color_temp"]); !ok && isM && m > 0 {
			k, ok = 1e6/m, true
		}
		if !ok {
			return ""
		}
		best, nah := "", math.Inf(1)
		for _, f := range lampenfarben {
			if d := math.Abs(float64(f.kelvin) - k); f.kelvin > 0 && d < nah {
				best, nah = f.wert, d
			}
		}
		return best
	}
	if !farbModi[mode] {
		return ""
	}
	rgb, _ := s.Attributes["rgb_color"].([]any)
	if len(rgb) != 3 {
		return ""
	}
	var c [3]float64
	for i, v := range rgb {
		if c[i], _ = number(v); c[i] < 0 {
			return ""
		}
	}
	h, sat := farbton(c)
	if sat < 0.4 {
		return ""
	}
	best, nah := "", 25.0
	for _, f := range lampenfarben {
		if f.kelvin > 0 {
			continue
		}
		fc := rgbVon(f.swatch)
		fh, _ := farbton([3]float64{float64(fc[0]), float64(fc[1]), float64(fc[2])})
		if d := math.Min(math.Abs(h-fh), 360-math.Abs(h-fh)); d <= nah {
			best, nah = f.wert, d
		}
	}
	return best
}

// farbton is an rgb colour's hue in degrees and its saturation, 0–1.
func farbton(c [3]float64) (float64, float64) {
	hi, lo := math.Max(c[0], math.Max(c[1], c[2])), math.Min(c[0], math.Min(c[1], c[2]))
	if hi <= 0 || hi == lo {
		return 0, 0
	}
	d := hi - lo
	var h float64
	switch hi {
	case c[0]:
		h = math.Mod((c[1]-c[2])/d, 6)
	case c[1]:
		h = (c[2]-c[0])/d + 2
	default:
		h = (c[0]-c[1])/d + 4
	}
	return math.Mod(h*60+360, 360), d / hi
}
