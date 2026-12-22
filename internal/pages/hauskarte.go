package pages

import (
	"html"
	"net/http"
	"net/url"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// HauskartePath is the house map. It is the Rundgang's (owner 2026-12-22:
// „Ich möchte an einem Ort alles machen können. Die Karte im Zentrum.“,
// ADR 0008): the path stays, because the app's /napi names it and a robot's
// sheet opens it in a Custom Tab, and answers a 302 to the Rundgang, which
// adds no history entry, so back still leads where the tap was. A room
// named (?raum=<HA area>) is carried as the Rundgang's ?raum=, the one
// parameter its map reads; everything else (an old ?etage=, layers, sheets)
// is not, the Rundgang opens at its own first floor. Without the apps'
// address or the Rundgang, a page says so and leads to the room list,
// whose devices switch as always; the Rundgang down is its own page's
// matter (the owner agreed: then there is no map, the lists still switch).
const HauskartePath = "/hauskarte"

// Hauskarte is the redirect, or the page saying the map is not set up.
func Hauskarte(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != HauskartePath {
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/raeume", "Alle Räume"}.write(w, r, cfg)
			return
		}
		if !showOnly(w, r, "Hauskarte") {
			return
		}
		if ziel := cfg.hauskarteZiel(r.URL.Query().Get("raum")); ziel != "" {
			http.Redirect(w, r, ziel, http.StatusFound)
			return
		}
		protokoll.Printf("homes: hauskarte: no Rundgang here (HOMES_APPS_URL %t, HOMES_RUNDGANG_TOKEN %t)", cfg.AppsURL != "", cfg.Rundgang)
		sp := texte.Von(r)
		b := familyHead(r, cfg, sp.T(texte.Hauskarte))
		b.WriteString("<h1>" + html.EscapeString(sp.T(texte.Hauskarte)) + "</h1><p>" + html.EscapeString(sp.T(texte.HauskarteFehlt)) + "</p>")
		if isAdmin(r) {
			b.WriteString("<p class=k>Für Admins: Die Hauskarte ist der Rundgang (laib-apps). Homes braucht seine Adresse (HOMES_APPS_URL) und seinen Schlüssel (HOMES_RUNDGANG_TOKEN), die Laib mit dem Rundgang einrichtet.</p>")
		}
		b.WriteString("<p><a href=/raeume>" + html.EscapeString(sp.T(texte.HauskarteZuRaeumen)) + "</a></p>")
		writePage(w, http.StatusOK, b)
	}
}

// hauskarteZiel is where the house map is: the Rundgang's map, at raum (an
// HA area) when one is named; "" without the apps' address or the Rundgang.
func (cfg StartConfig) hauskarteZiel(raum string) string {
	if cfg.AppsURL == "" || !cfg.Rundgang {
		return ""
	}
	ziel := cfg.AppsURL + "/rundgang/"
	if raum != "" {
		ziel += "?raum=" + url.QueryEscape(raum)
	}
	return ziel
}

// areaNamen is an area's id → its name.
func areaNamen(reg ha.Registry) map[string]string {
	out := map[string]string{}
	for name, id := range reg.AreaIDs {
		out[id] = name
	}
	return out
}
