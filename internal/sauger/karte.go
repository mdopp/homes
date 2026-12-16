package sauger

import "net/http"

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
