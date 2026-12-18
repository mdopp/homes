package sauger

import (
	"net/http"
	"regexp"
	"time"
)

// KarteSenden writes a vacuum's map as HA gave it (typ, bild), for the web
// page and the app alike: an SVG or a PNG only, served so that nothing in
// it runs (a sandbox, no script, no load from elsewhere) and never sniffed
// as something else. Any other type is not written: false.
func KarteSenden(w http.ResponseWriter, bild []byte, typ string) bool {
	if typ != "image/svg+xml" && typ != "image/png" {
		return false
	}
	w.Header().Set("Content-Type", typ)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; img-src data:; sandbox")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=30")
	w.Write(bild)
	return true
}

// KarteStand is when HA drew v's map picture, and whether the picture
// fetched surely shows the map v's „Aktive Karte“ names (owner
// 2026-12-18): nach is v read again after the fetch, its select naming
// the same map, unchanged, and the picture drawn after the select last
// changed, so the picture is not still the map loaded before.
func (v Sauger) KarteStand(nach Sauger) (time.Time, bool) {
	bild, berr := time.Parse(time.RFC3339Nano, v.Stand)
	gewechselt, gerr := time.Parse(time.RFC3339Nano, v.AktiveKarte.LastChanged)
	a, n := v.AktiveKarte, nach.AktiveKarte
	return bild, berr == nil && gerr == nil && a.State != "" && a.State == n.State && a.LastChanged == n.LastChanged && v.Karte == nach.Karte && bild.After(gewechselt)
}

// roboter are where deebot-client's SVG map draws the robot and his path:
// the robot's <use href="#d">, the path in its flipped group.
var roboter = []*regexp.Regexp{regexp.MustCompile(`<use\b[^>]*href="#d"[^>]*/>`), regexp.MustCompile(`<g\b[^>]*scale\(1[ ,]+-1\)[^>]*>\s*<path\b[^>]*/>\s*</g>`)}

// OhneRoboter is the map picture without the robot and his path, as a
// map kept for later shows them no more (typ an SVG; a PNG stays as it is).
func OhneRoboter(bild []byte, typ string) []byte {
	if typ != "image/svg+xml" {
		return bild
	}
	for _, re := range roboter {
		bild = re.ReplaceAll(bild, nil)
	}
	return bild
}
