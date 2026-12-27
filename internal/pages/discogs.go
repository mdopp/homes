package pages

import (
	"context"
	"errors"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/discogs"
	"github.com/mdopp/homes/internal/protokoll"
)

// Discogs is each person's own connection (owner 2026-10-26: "es muss doch
// ein Schlüssel pro User sein"), made and ended in the app, as is Platte
// erfassen (the pages went, owner 2026-12-27). Discogs asks the person in
// their browser and sends it back here: Homes keeps their token, for them
// alone, and says how it went.
const (
	DiscogsZurueckPath = "/discogs/zurueck"

	saysDiscogsEnables = "Damit verbindet jede und jeder im Haus das eigene Discogs-Konto: Homes sieht, welche Platten du schon hast, setzt Wünsche auf deine Wantlist und trägt fotografierte Platten in deine Sammlung ein."
	saysDiscogsWeiter  = "Du kannst diese Seite schließen und in der Homes-App weitermachen."
)

// DiscogsZurueck is the way back from Discogs.
func DiscogsZurueck(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Header.Get("Remote-User")
		if user == "" || cfg.Discogs == nil || r.URL.Path != DiscogsZurueckPath {
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/start", "Zur Startseite"}.write(w, r, cfg)
			return
		}
		if !showOnly(w, r, "Discogs") {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		said, problem := "", ""
		if q := r.URL.Query(); q.Get("denied") != "" {
			problem = "Du hast die Verbindung bei Discogs abgelehnt; nichts ist verbunden."
		} else if name, err := cfg.Discogs.Fertig(ctx, user, q.Get("oauth_token"), q.Get("oauth_verifier")); errors.Is(err, discogs.ErrFremd) {
			problem = err.Error()
		} else if err != nil {
			protokoll.Printf("homes: discogs: connecting %s: %v", user, err)
			problem = "Discogs hat die Verbindung nicht bestätigt. Versuch es noch einmal."
		} else {
			protokoll.Printf("homes: discogs: %s connected", user)
			said = "Verbunden: Homes nutzt jetzt dein Discogs-Konto „" + name + "“."
		}
		b := familyHead(r, cfg, "Discogs")
		b.WriteString("<h1>Discogs</h1>" + gesagt(said, problem) + "<p class=k>" + html.EscapeString(saysDiscogsWeiter) + "</p>")
		writePage(w, http.StatusOK, b)
	}
}

// publicBase is Homes' own address, as another site sends a person back to it.
func publicBase(r *http.Request, cfg StartConfig) string {
	if p := strings.TrimRight(cfg.PublicURL, "/"); p != "" {
		return p
	}
	return "https://" + r.Host
}
