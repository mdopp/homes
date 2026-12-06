package pages

import (
	"net/http"
	"strings"

	"github.com/mdopp/homes/internal/texte"
)

// bereichStand is where an area's page stands for the person, from what
// Homes keeps itself (Start never waits for a backend for it): its tile's
// line on Start, its row's in the app; "" where there is nothing cheap to
// say. Where a source's data stands is Meine Daten's alone (homes#342).
func bereichStand(r *http.Request, cfg StartConfig, pfad string) string {
	user := r.Header.Get("Remote-User")
	_, loc := cfg.clock()
	switch pfad {
	case netzlaufwerkPath:
		if acc, err := cfg.Samba.Accounts(); err == nil && !acc[user].IsZero() {
			return "Passwort seit " + dayWords(acc[user], loc)
		}
		return "Noch kein Passwort"
	case MusikPath: // the inbox, read here; beets' own word is Laib's, which Mehr does not wait for
		if cfg.MusicInbox == "" {
			return ""
		} else if n := len(zurueck(cfg.MusicInbox, cfg.Loc)); n > 0 {
			return texte.Anzahl(n, "Datei", "Dateien") + " " + texte.Von(r).T(texte.MusikNicht)
		} else if n := len(musikWartet(cfg.MusicInbox)); n > 0 {
			return texte.Anzahl(n, "Datei", "Dateien") + map[bool]string{true: " wird", false: " werden"}[n == 1] + " einsortiert"
		}
		return "Alles einsortiert"
	case PodcastsPath:
		if cfg.Podcasts == nil { // no podcasts on this box
			return ""
		}
		if mine, _ := cfg.Podcasts.Meine(user); len(mine) > 0 {
			return texte.Anzahl(len(mine), "Podcast", "Podcasts") + " abonniert"
		}
	case DiscogsPath:
		if k, ok := cfg.Discogs.Konto(user); ok {
			return "Verbunden mit „" + k.Name + "“"
		}
	}
	return ""
}

// Zeile is a module's row in the app (owner 2026-11-08: „direkter bauen“): where its tap goes
// when not to its page (the timeline itself once Reitti is connected) and the line its tile says on Start.
func Zeile(cfg StartConfig, user, pfad string) (ziel, stand string) {
	if pfad != StandortPath {
		return "", bereichStand(&http.Request{Header: http.Header{"Remote-User": {user}}}, cfg, pfad)
	}
	if _, ok := cfg.Reitti.Konto(user); ok {
		ziel = AppURL(OnDomain(cfg.Reitti.PublicURL, cfg.PublicURL))
	}
	now, loc := cfg.clock()
	stand = standortZeile(cfg, user, now, loc).says // Meine Daten's words
	return ziel, strings.ToUpper(stand[:1]) + stand[1:]
}
