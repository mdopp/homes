package setup

import (
	"context"
	"errors"
	"net/url"

	"github.com/mdopp/homes/internal/ha"
)

// Music on the loudspeakers is Music Assistant. Home Assistant's own setup of
// it installs the app, starts it and waits until somebody went through its
// first page; Setup starts that and says where it is.

const musicAssistant = "music_assistant"

// musik is where it stands: "" not there, laeuft, du (the person's turn), da, fehler.
type musik struct {
	Stand string `json:"stand"`
	Satz  string `json:"satz"`
	Link  string `json:"link,omitempty"`
	Teil  int    `json:"teil,omitempty"` // which of the three steps
}

var (
	musikAus  = musik{Satz: "Radio, Podcasts und deine Musik auf den Lautsprechern im Haus. Dafür kommt „Music Assistant“ dazu, ein freies Programm, das auf diesem Gerät läuft."}
	musikDa   = musik{Stand: "da", Satz: "Läuft. Neue Lautsprecher erscheinen oben, sobald sie gefunden sind."}
	musikLahm = musik{Stand: "fehler", Satz: "Music Assistant ist eingerichtet, antwortet aber gerade nicht.", Link: haGeraete}
	musikNein = musik{Stand: "fehler", Satz: "Das Einrichten ist abgebrochen. Oft war nur das Internet kurz weg, dann hilft ein zweiter Versuch."}
)

// musik is where the setup stands now.
func (s *Setup) musik(ctx context.Context) (musik, error) {
	da, err := s.Haus.Eintraege(ctx, musicAssistant)
	if err != nil {
		return musik{}, err
	}
	id := s.lesen().Musik
	if len(da) > 0 {
		if id != "" {
			if err := s.aendern(func(g *gemerkt) { g.Musik = "" }); err != nil {
				return musik{}, err
			}
		}
		if da[0].Stand != "loaded" && da[0].Stand != "setup_in_progress" {
			return musikLahm, nil
		}
		return musikDa, nil
	}
	if id == "" {
		return musikAus, nil
	}
	a, err := s.Haus.Ablauf(ctx, id)
	if errors.Is(err, ha.ErrNotFound) { // over, and nothing came of it
		return musikNein, nil
	}
	return vomAblauf(a), err
}

// vomAblauf says a step of Home Assistant's in words.
func vomAblauf(a ha.Ablauf) musik {
	switch {
	case a.Art == "abort":
		return musikNein
	case a.Schritt == "onboarding":
		link := ""
		if u, err := url.Parse(a.Adresse); err == nil {
			link = u.Path // Home Assistant's own page, under the address the person is at
		}
		return musik{"du", "Jetzt bist du dran: Öffne Music Assistant einmal und gehe durch seine erste Seite. Danach geht es hier von selbst weiter.", link, 3}
	case a.Schritt == "start_app":
		return musik{"laeuft", "Music Assistant startet. Das dauert meist weniger als eine Minute.", "", 2}
	}
	return musik{"laeuft", "Music Assistant wird geladen. Das kann einige Minuten dauern; du kannst die Seite schließen.", "", 1}
}

// musikLos starts it, once.
func (s *Setup) musikLos(ctx context.Context) (string, string, error) {
	if m, err := s.musik(ctx); err != nil || m.Stand != "" && m != musikNein {
		return "", "", err
	}
	a, err := s.Haus.Einrichten(ctx, musicAssistant)
	if err != nil {
		return "", "", err
	}
	if a.Schritt != "on_supervisor" { // no store of apps here
		return "Die Musik steht schon in deiner Datei compose.yaml: Lösche dort die Zeile „profiles: [musik]“ und starte das Projekt auf dem NAS neu. Danach findet Home Assistant sie von selbst, und sie erscheint hier oben unter „Neu im Haus“.", "", s.Haus.Abbrechen(ctx, a.ID)
	}
	if err := s.aendern(func(g *gemerkt) { g.Musik = a.ID }); err != nil {
		return "", "", err
	}
	_, err = s.Haus.Weiter(ctx, a.ID, map[string]any{"use_app": true})
	return "", "", err
}
