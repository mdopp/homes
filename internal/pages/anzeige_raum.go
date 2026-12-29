package pages

import (
	"cmp"
	"fmt"
	"image"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/kinderbild"
	"github.com/mdopp/homes/internal/protokoll"
)

// A room's page as a picture, for a display that only shows pictures (owner
// 2026-12-29: „die räume sollten mit dem kobo genau so klar kommen wie mit
// einem handy wie mit einem tablet“). It is made of the same answer the tablet
// gets, and a finger on it does the same things.
const (
	raumBleibt   = 2 * time.Minute // a page of choices nobody touches goes back
	rezeptBleibt = 2 * time.Hour   // a recipe is read with floury hands
)

type raumStand struct {
	wo       string // "" the room's page, kinderbild.Menue, Timers, Rezepte, or a recipe's number
	seite    int
	rezepte  []azRezept // as they were when the page was opened
	stumm    bool       // they were not reached
	beruehrt time.Time
}

// raumBilder is where each display is, in memory.
type raumBilder struct {
	mu     sync.Mutex
	stand  map[string]raumStand
	felder map[string][]kinderbild.Feld // of the picture it was last given: what a finger there meant
}

func (b *raumBilder) lesen(id string, now time.Time) raumStand {
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.stand[id]
	bleibt := raumBleibt
	if _, err := strconv.Atoi(s.wo); err == nil {
		bleibt = rezeptBleibt
	}
	if now.Sub(s.beruehrt) > bleibt {
		return raumStand{}
	}
	return s
}

func (b *raumBilder) setzen(id string, s raumStand) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.stand == nil {
		b.stand = map[string]raumStand{}
	}
	b.stand[id] = s
}

// raum answers with the picture, after a touch the one it leads to.
func (b *raumBilder) raum(w http.ResponseWriter, r *http.Request, cfg StartConfig, a anzeige.Anzeige) {
	now, _ := cfg.clock()
	if r.URL.Path == kinderTippPfad {
		x, y, ok := kinderFinger(w, r)
		if !ok {
			return
		}
		b.mu.Lock()
		felder := b.felder[a.ID]
		b.mu.Unlock()
		if f, ok := kinderbild.Wo(felder, x, y); ok {
			if err := b.tun(r, cfg, &a, f, now); err != nil {
				protokoll.Printf("homes: anzeige %s: %s: %v", protokoll.Wort(a.ID), f.Tun, err)
			}
		}
	}
	m, felder := b.malen(r, cfg, a, b.lesen(a.ID, now))
	b.mu.Lock()
	if b.felder == nil {
		b.felder = map[string][]kinderbild.Feld{}
	}
	b.felder[a.ID] = felder
	b.mu.Unlock()
	bildSagen(w, r, m)
}

func (b *raumBilder) tun(r *http.Request, cfg StartConfig, a *anzeige.Anzeige, f kinderbild.Feld, now time.Time) error {
	s := b.lesen(a.ID, now)
	s.beruehrt = now
	defer func() { b.setzen(a.ID, s) }()
	n, _ := strconv.Atoi(f.ID)
	switch f.Tun {
	case kinderbild.Seite:
		s.seite = n
	case kinderbild.Gehe:
		s.wo, s.seite = f.ID, 0
		if f.ID == kinderbild.Rezepte && s.rezepte == nil {
			var err error
			s.rezepte, err = rezepteLesen(r.Context(), cfg)
			s.stumm = err != nil
			return err
		}
		if f.ID == "" {
			s.rezepte = nil
		}
	case kinderbild.Raumist:
		if err := anzeigeTat(r, cfg, *a, azFrage{Tun: "raum", Name: f.ID}); err != nil {
			return err
		}
		a.Raum, s.seite = f.ID, 0
	case kinderbild.Stellen:
		s.wo, s.seite = "", 0
		return anzeigeTat(r, cfg, *a, azFrage{Tun: "timer", Name: f.ID + " Minuten", Sekunden: n * 60})
	case kinderbild.Mehr:
		return anzeigeTat(r, cfg, *a, azFrage{Tun: "mehr", ID: f.ID, Sekunden: 60})
	default: // haken, weg
		return anzeigeTat(r, cfg, *a, azFrage{Tun: f.Tun, ID: f.ID})
	}
	return nil
}

func (b *raumBilder) malen(r *http.Request, cfg StartConfig, a anzeige.Anzeige, s raumStand) (*image.Gray, []kinderbild.Feld) {
	if a.Raum == "" {
		raeume, da := anzeigeRaeume(r.Context(), cfg)
		var zs []kinderbild.RaumZeile
		for _, x := range raeume {
			zs = append(zs, kinderbild.RaumZeile{ID: x, Text: x})
		}
		leer := "In Home Assistant gibt es noch keinen Raum."
		if !da {
			leer = saysAnzeigeHaus
		}
		return kinderbild.Auswahl("Wo steht dieses Display?", zs, leer, kinderbild.Raumist, s.seite, "")
	}
	switch n, err := strconv.Atoi(s.wo); {
	case s.wo == kinderbild.Menue:
		return kinderbild.MenueSeite()
	case s.wo == kinderbild.Timers:
		return kinderbild.TimerSeite()
	case s.wo == kinderbild.Rezepte:
		var zs []kinderbild.RaumZeile
		for i, x := range s.rezepte {
			zs = append(zs, kinderbild.RaumZeile{ID: strconv.Itoa(i), Text: x.Titel})
		}
		leer := "Noch kein Rezept da. Teile eins am Handy mit Homes, dann steht es hier."
		if s.stumm {
			leer = saysAnzeigeHaus
		}
		return kinderbild.Auswahl("Rezepte", zs, leer, kinderbild.Gehe, s.seite, kinderbild.Menue)
	case err == nil && n >= 0 && n < len(s.rezepte):
		z := s.rezepte[n]
		return kinderbild.Rezept(z.Titel, z.Zutaten, z.Schritte, s.seite)
	}
	now, _ := cfg.clock()
	return kinderbild.Raum(raumBild(anzeigeLesen(r, cfg, a), now), s.seite)
}

var wochentage = [...]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}

// raumBild puts the tablet's answer in words.
func raumBild(l azAntwort, now time.Time) kinderbild.RaumBild {
	out := kinderbild.RaumBild{Uhr: now.Format("15:04"), Tag: fmt.Sprintf("%s, %d.%d.", wochentage[now.Weekday()], now.Day(), now.Month()), Name: l.Raum}
	for _, t := range l.Timer {
		out.Timer = append(out.Timer, kinderbild.RaumTimer{ID: t.ID, Name: t.Name, Rest: raumRest(t), Um: t.Rest <= 0 && !t.Steht, Klingelt: t.Stimme})
	}
	zeilen := func(zs []azZeile) (out []kinderbild.RaumZeile) {
		for _, z := range zs {
			out = append(out, kinderbild.RaumZeile{Wann: z.Wann, Text: z.Text})
		}
		return out
	}
	out.Heute, out.Morgen = zeilen(l.Heute), zeilen(l.Morgen)
	if w := l.Wetter; w != nil {
		out.WetterHeute, out.WetterMorgen = w.Heute, w.Morgen
		if w.Grad != nil {
			out.Draussen = gradWort(*w.Grad)
		}
		out.Himmel, out.Wort = w.Art, w.Wort
	}
	if l.Drinnen != nil {
		out.Drinnen = gradWort(*l.Drinnen)
	}
	if slices.Contains(l.Stumm, "kalender") {
		out.Kalender = "Der Kalender antwortet gerade nicht."
	}
	for _, d := range l.Einkauf {
		out.Einkauf = append(out.Einkauf, kinderbild.RaumZeile{ID: d.ID, Text: d.Text})
	}
	switch {
	case slices.Contains(l.Stumm, "einkauf"):
		out.Liste = "Die Liste antwortet gerade nicht."
	case len(l.Einkauf) == 0:
		out.Liste = "Nichts zu besorgen"
	}
	var teile []string
	if s := l.Strom; s != nil {
		if s.Sonne != nil {
			teile = append(teile, "Sonne "+raumKW(*s.Sonne))
		}
		if s.Haus != nil {
			teile = append(teile, "Haus "+raumKW(*s.Haus))
		}
		if s.Akku != nil {
			teile = append(teile, fmt.Sprintf("Akku %.0f %%", *s.Akku))
		}
	}
	if s := l.Laeuft; s != nil && s.Spielt {
		teile = append(teile, cmp.Or(s.Titel, "Musik")+" ("+s.Raum+")")
	}
	out.Unten = strings.Join(teile, " · ")
	return out
}

func raumKW(w float64) string {
	return strings.Replace(fmt.Sprintf("%.1f kW", w/1000), ".", ",", 1)
}

// raumRest is said in minutes: the picture comes a few times a minute, not every second.
func raumRest(t azTimer) string {
	if t.Steht {
		return "Pause"
	}
	if m := (t.Rest + 59_999) / 60_000; m > 1 {
		return fmt.Sprintf("noch %d min", m)
	}
	return "gleich"
}
