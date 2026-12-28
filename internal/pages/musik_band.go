package pages

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/mix"
)

// MixBildPath is a band's picture out of the household's music, by the
// item's id in Jellyfin (?i=); only one that shows a band there.
const MixBildPath = MixPath + "/bild"

// mixBildZeigen answers MixBildPath.
func mixBildZeigen(w http.ResponseWriter, r *http.Request, cfg StartConfig, person string) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	b, err := cfg.Mix.Bild(ctx, r.URL.Query().Get("i"))
	if ct := http.DetectContentType(b); err == nil && person != "" && strings.HasPrefix(ct, "image/") {
		w.Header().Set("Content-Type", ct)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "private, max-age=86400")
		w.Write(b)
		return
	}
	http.NotFound(w, r)
}

// weil says why a band is suggested.
func weil(v mix.Vorschlag) string {
	if len(v.Weil) == 1 {
		return "weil du " + v.Weil[0] + " magst"
	}
	return "weil du " + v.Weil[0] + " und " + v.Weil[1] + " magst"
}
