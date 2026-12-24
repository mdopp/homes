package gesehen

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/abs"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

const (
	SagtJellyfinDown   = "Jellyfin antwortet gerade nicht. Lade die Seite gleich noch einmal."
	SagtJellyfinNoUser = "In Jellyfin hast du noch kein Konto. Melde dich einmal in Jellyfin an; danach steht hier, was du schaust."
	SagtJellyfinNone   = "Noch nichts zu Ende geschaut."
	SagtABSDown        = "Audiobookshelf antwortet gerade nicht. Lade die Seite gleich noch einmal."
	SagtABSNoUser      = "In Audiobookshelf hast du noch kein Konto. Melde dich einmal in Audiobookshelf an; danach steht hier, was du hörst."
	SagtABSNone        = "Noch kein Hörbuch angefangen."
	SagtNaechstes      = "Ein Film, eine Serie oder ein Buch, das du als Nächstes willst: Es kommt auf die Wunschliste „" + ListName + "“ – außer die Box hat es schon oder du hast es schon gesehen."
	SagtWunschDown     = "Die Wunschliste ist gerade nicht erreichbar. Versuch es gleich noch einmal; dein Titel steht noch im Feld."
)

// Arten are the kinds a wish can be, in the form's order.
var Arten = []Art{Film, Serie, Buch}

// Eintrag is one line: what it was, and quieter which, how far and when.
type Eintrag struct {
	Titel string `json:"titel"`
	Text  string `json:"text,omitempty"`
}

// Karte is one service's last entries, or why there are none (Satz). Stumm:
// the service did not answer, so what was shown before may still hold.
type Karte struct {
	Titel  string    `json:"titel"`
	Zeilen []Eintrag `json:"zeilen"`
	Satz   string    `json:"satz,omitempty"`
	Stumm  bool      `json:"stumm,omitempty"`
}

// dienst is a service's card: its title, its name in the log, its „no account“ and the
// sentences for no account, no answer and nothing yet.
type dienst struct {
	titel, name string
	keinKonto   error
	sagt        [3]string
}

var (
	schauen = dienst{"Geschaut", "jellyfin", jellyfin.ErrNoUser, [3]string{SagtJellyfinNoUser, SagtJellyfinDown, SagtJellyfinNone}}
	hoeren  = dienst{"Gehört", "audiobookshelf", abs.ErrNoUser, [3]string{SagtABSNoUser, SagtABSDown, SagtABSNone}}
)

// Geschaut is what person watched last in Jellyfin; never anybody else's.
func (s *Service) Geschaut(ctx context.Context, person string, now time.Time, loc *time.Location) Karte {
	xs, err := s.Filme.Geschaut(ctx, person, Zeigen)
	return karte(schauen, xs, err, func(x jellyfin.Gesehen) Eintrag { return filmZeile(x, now, loc) })
}

// Gehoert is what person listened to last in Audiobookshelf.
func (s *Service) Gehoert(ctx context.Context, person string, now time.Time, loc *time.Location) Karte {
	xs, err := s.Buecher.Gehoerte(ctx, person, Zeigen)
	return karte(hoeren, xs, err, func(x abs.Gehoert) Eintrag { return buchZeile(x, now, loc) })
}

// Gewuenschtes are the wish list's open lines, the household's.
func (s *Service) Gewuenschtes(ctx context.Context) Karte {
	k := Karte{Titel: "Wunschliste " + ListName, Zeilen: []Eintrag{}}
	items, err := s.Wuensche(ctx)
	if err != nil {
		protokoll.Printf("homes: gesehen: list: %v", err)
		k.Satz, k.Stumm = SagtWunschDown, true
	} else if len(items) == 0 {
		k.Satz = "Noch nichts gewünscht"
	}
	for _, it := range items {
		k.Zeilen = append(k.Zeilen, Eintrag{it.Summary, it.Herkunft})
	}
	return k
}

// karte is a service's rows, else why there are none.
func karte[T any](d dienst, xs []T, err error, zeile func(T) Eintrag) Karte {
	k := Karte{Titel: d.titel, Zeilen: []Eintrag{}}
	switch {
	case errors.Is(err, d.keinKonto):
		k.Satz = d.sagt[0]
	case err != nil:
		protokoll.Printf("homes: gesehen: %s: %v", protokoll.Wort(d.name), err)
		k.Satz, k.Stumm = d.sagt[1], true
	case len(xs) == 0:
		k.Satz = d.sagt[2]
	}
	for _, x := range xs {
		k.Zeilen = append(k.Zeilen, zeile(x))
	}
	return k
}

// filmZeile is a film or series, its quieter line "Film · 2021 · gestern",
// "Serie · S2E3 · Name · vor 3 Tagen".
func filmZeile(g jellyfin.Gesehen, now time.Time, loc *time.Location) Eintrag {
	parts := []string{"Film"}
	if g.Serie {
		parts = []string{"Serie"}
		if g.Folge != "" {
			parts = append(parts, g.Folge)
		}
	} else if g.Jahr > 0 {
		parts = append(parts, strconv.Itoa(g.Jahr))
	}
	if !g.Zuletzt.IsZero() {
		parts = append(parts, texte.Tag(g.Zuletzt, now, loc))
	}
	return Eintrag{g.Name, strings.Join(parts, " · ")}
}

// buchZeile is a book's: "Hörbuch · zu Ende gehört · gestern",
// "Hörbuch · 40 % · heute".
func buchZeile(h abs.Gehoert, now time.Time, loc *time.Location) Eintrag {
	parts := []string{"Hörbuch"}
	if h.Fertig {
		parts = append(parts, "zu Ende gehört")
	} else {
		parts = append(parts, strconv.Itoa(int(h.Fortschritt*100+0.5))+" %")
	}
	if !h.Zuletzt.IsZero() {
		parts = append(parts, texte.Tag(h.Zuletzt, now, loc))
	}
	return Eintrag{h.Titel, strings.Join(parts, " · ")}
}
