package pages

import (
	"cmp"
	"context"
	"fmt"
	"image"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/einkauf"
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
	wo       string // "" or a part of the room's page (kinderbild.Hoeren or a list of it, Termine, Einkauf, Menue), or a page: Hinzu, Timers, Rezepte, Laenger with a timer, or a recipe's number
	seite    int
	rezepte  []azRezept // as they were when the page was opened
	stumm    bool       // they were not reached
	vorrat   []kinderbild.Vorrat
	boxen    []azDing // the room's speakers, when their page was opened
	liste    string   // the list it was opened from
	box      string   // the one chosen for what is begun next; "": the room's own
	beruehrt time.Time
}

// leer is what an empty page says: nichts, or that nobody answered.
func (s raumStand) leer(nichts string) string {
	if s.stumm {
		return saysAnzeigeHaus
	}
	return nichts
}

// raumBilder is where each display is, in memory.
type raumBilder struct {
	covers raumCovers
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
		t, ok := kinderFinger(w, r)
		if !ok {
			return
		}
		b.mu.Lock()
		felder := b.felder[a.ID]
		b.mu.Unlock()
		if felder == nil { // Homes began anew; the reader still shows the page
			_, felder = b.malen(r, http.Header{}, cfg, a, b.lesen(a.ID, now))
		}
		f, ok := kinderbild.Wo(felder, t.X, t.Y)
		if t.Taste != "" {
			f, ok = tasteTut(felder, t.Taste), true
		}
		if ok {
			if err := b.tun(r, cfg, &a, f, now); err != nil {
				protokoll.Printf("homes: anzeige %s: %s: %v", protokoll.Wort(a.ID), f.Tun, err)
			}
		}
	}
	m, felder := b.malen(r, w.Header(), cfg, a, b.lesen(a.ID, now))
	b.mu.Lock()
	if b.felder == nil {
		b.felder = map[string][]kinderbild.Feld{}
	}
	b.felder[a.ID] = felder
	b.mu.Unlock()
	if f, ok := kinderbild.Taste(felder); ok {
		w.Header().Set(schildKopf, fmt.Sprintf("%d %d %d %d", f.Schild.Min.X, f.Schild.Min.Y, f.Schild.Max.X, f.Schild.Max.Y))
	}
	bildSagen(w, r, m)
}

// A reader with a key below its screen says so (tasteKopf) and learns where the
// key's sign hangs, to answer a press at once (schildKopf: left, top, right, bottom).
const (
	tasteKopf  = "X-Homes-Taste"
	schildKopf = "X-Homes-Schild"
)

// tasteTut is what the sign over the key says; held, or where none hangs, it
// leads to the first page.
func tasteTut(felder []kinderbild.Feld, wie string) kinderbild.Feld {
	if f, ok := kinderbild.Taste(felder); ok && wie == tasteKurz {
		return f
	}
	return kinderbild.Feld{Tun: kinderbild.Gehe}
}

func (b *raumBilder) tun(r *http.Request, cfg StartConfig, a *anzeige.Anzeige, f kinderbild.Feld, now time.Time) error {
	s := b.lesen(a.ID, now)
	s.beruehrt = now
	defer func() { b.setzen(a.ID, s) }()
	n, _ := strconv.Atoi(f.ID)
	vorher := s.wo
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
		if f.ID == kinderbild.Hinzu {
			var err error
			s.vorrat, err = vorratLesen(r.Context(), cfg.Einkauf)
			s.stumm = err != nil
			return err
		}
		if f.ID == kinderbild.Boxen {
			s.boxen, s.liste = hoerenLesen(r.Context(), cfg, *a).Boxen, vorher
		}
		if f.ID == "" {
			s.rezepte = nil
		}
	case kinderbild.Box:
		s.wo, s.seite, s.box = s.liste, 0, f.ID
		zieht, err := raumUmziehen(r.Context(), cfg, *a, f.ID)
		if zieht {
			s.box = "" // the room's own is that one now
		}
		return err
	case kinderbild.Drauf:
		i := slices.IndexFunc(s.vorrat, func(v kinderbild.Vorrat) bool { return v.Text == f.ID })
		if i < 0 {
			return anzeige.ErrWeg
		}
		if err := anzeigeTat(r, cfg, *a, azFrage{Tun: "drauf", Name: f.ID}); err != nil {
			return err
		}
		s.vorrat = slices.Clone(s.vorrat)
		s.vorrat[i].Drauf = true
	case kinderbild.Raumist:
		if err := anzeigeTat(r, cfg, *a, azFrage{Tun: "raum", Name: f.ID}); err != nil {
			return err
		}
		a.Raum, s.seite = f.ID, 0
	case kinderbild.Stellen:
		s.wo, s.seite = "", 0
		return anzeigeTat(r, cfg, *a, azFrage{Tun: "timer", Name: f.ID + " Minuten", Sekunden: n * 60})
	case kinderbild.Mehr:
		id := strings.TrimPrefix(s.wo, kinderbild.Laenger)
		s.wo = ""
		return anzeigeTat(r, cfg, *a, azFrage{Tun: "mehr", ID: id, Sekunden: n * 60})
	case kinderbild.Minute:
		return anzeigeTat(r, cfg, *a, azFrage{Tun: "mehr", ID: f.ID, Sekunden: 60})
	case kinderbild.Licht:
		return anzeigeLicht(r.Context(), cfg, *a, f.ID == kinderbild.LichtAn)
	case kinderbild.Pause, kinderbild.Weiter, kinderbild.Vorige, kinderbild.Naechste, kinderbild.Lauter, kinderbild.Leiser:
		s.wo = kinderbild.Hoeren // paused, it stays in sight
		return anzeigeTat(r, cfg, *a, azFrage{Tun: "musik", Name: musikWort[f.Tun]})
	case kinderbild.Springen:
		s.wo, s.seite = kinderbild.Hoeren, 0
		return anzeigeTat(r, cfg, *a, azFrage{Tun: f.Tun, ID: f.ID})
	case kinderbild.Spielen:
		box := s.box
		s.wo, s.seite, s.box = kinderbild.Hoeren, 0, ""
		return anzeigeTat(r, cfg, *a, azFrage{Tun: "spielen", ID: f.ID, Name: box})
	default: // haken, weg
		return anzeigeTat(r, cfg, *a, azFrage{Tun: f.Tun, ID: f.ID})
	}
	return nil
}

const anzeigeVorratPfad = AnzeigePfad + "/vorrat"

// saysVorratLeer says how something gets there (owner 2026-12-30: „dann sollte
// er mir sagen wie ich da etwas rein bekomme“).
const saysVorratLeer = "Noch keine Vorschläge da. Schreibt am Handy in Homes unter „Einkauf“ auf, was fehlt. Was ihr davon abhakt, steht danach hier, und ein Tipp setzt es wieder auf die Liste."

// vorratLesen is what was bought before, most often first, with what is ticked
// off on the list now; what is still to be bought is not there.
func vorratLesen(ctx context.Context, l *einkauf.Liste) (out []kinderbild.Vorrat, err error) {
	if l == nil {
		return nil, anzeige.ErrWeg
	}
	items, err := l.Lesen(ctx)
	da := map[string]bool{}
	for _, it := range items {
		if !it.Done {
			da[einkauf.Parse(it.Summary).Key()] = true
		}
	}
	dazu := func(was string) {
		if k := einkauf.Parse(was).Key(); !da[k] && len(out) < 72 { // four pages
			da[k] = true
			out = append(out, kinderbild.Vorrat{Text: was})
		}
	}
	for _, was := range l.Frueher(200) {
		dazu(was)
	}
	for _, it := range items {
		dazu(it.Summary)
	}
	return out, err
}

// vorratSagen answers with it.
func vorratSagen(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	vs, err := vorratLesen(r.Context(), cfg.Einkauf)
	if err != nil {
		azNein(w, err)
		return
	}
	out := make([]string, len(vs))
	for i, v := range vs {
		out[i] = v.Text
	}
	fdSagen(w, http.StatusOK, map[string]any{"vorrat": out})
}

// raumFrage asks where a display without a room stands.
func raumFrage(r *http.Request, cfg StartConfig, seite int) (*image.Gray, []kinderbild.Feld) {
	raeume, da := anzeigeRaeume(r.Context(), cfg)
	var zs []kinderbild.RaumZeile
	for _, x := range raeume {
		zs = append(zs, kinderbild.RaumZeile{ID: x, Text: x})
	}
	leer := "In Home Assistant gibt es noch keinen Raum."
	if !da {
		leer = saysAnzeigeHaus
	}
	return kinderbild.Auswahl("Wo steht dieses Display?", zs, leer, kinderbild.Raumist, seite, "")
}

func (b *raumBilder) malen(r *http.Request, kopf http.Header, cfg StartConfig, a anzeige.Anzeige, s raumStand) (*image.Gray, []kinderbild.Feld) {
	if a.Raum == "" {
		return raumFrage(r, cfg, s.seite)
	}
	now, _ := cfg.clock()
	if was, seit, _ := cfg.Anzeigen.Zeigt(a.Raum, time.Now()); was == anzeige.Wetter && s.beruehrt.Before(seit) { // asked by voice, until a finger comes
		s = raumStand{wo: kinderbild.Wetter}
	}
	lesen := func() azAntwort {
		l := anzeigeLesen(r, cfg, a)
		kopf.Set(wiederKopf, strconv.FormatInt(wieder(l, now).Milliseconds(), 10))
		return l
	}
	switch n, err := strconv.Atoi(s.wo); {
	case s.wo == kinderbild.Hinzu:
		return kinderbild.HinzuSeite(s.vorrat, s.leer(saysVorratLeer), s.seite)
	case strings.HasPrefix(s.wo, kinderbild.Laenger):
		l := raumBild(lesen(), now)
		if i := slices.IndexFunc(l.Timer, func(t kinderbild.RaumTimer) bool { return kinderbild.Laenger+t.ID == s.wo && !t.Um }); i >= 0 {
			return kinderbild.LaengerSeite(l.Timer[i])
		}
		s.wo = "" // it rang meanwhile
	case s.wo == kinderbild.Boxen:
		var zs []kinderbild.RaumZeile
		for _, x := range s.boxen {
			zs = append(zs, kinderbild.RaumZeile{ID: x.ID, Text: x.Text})
		}
		return kinderbild.Auswahl("Worauf soll es spielen?", zs, saysAnzeigeHaus, kinderbild.Box, s.seite, s.liste)
	case s.wo == kinderbild.NeuTimer:
		return kinderbild.TimerSeite(kinderbild.Timers)
	case s.wo == kinderbild.Timers:
		if ts := raumBild(lesen(), now).Timer; len(ts) > 0 {
			return kinderbild.LaufendeSeite(ts, s.seite)
		}
		return kinderbild.TimerSeite(kinderbild.Menue)
	case s.wo == kinderbild.Rezepte:
		var zs []kinderbild.RaumZeile
		for i, x := range s.rezepte {
			zs = append(zs, kinderbild.RaumZeile{ID: strconv.Itoa(i), Text: x.Titel})
		}
		return kinderbild.Auswahl("Rezepte", zs, s.leer("Noch kein Rezept da. Teile eins am Handy mit Homes, dann steht es hier."), kinderbild.Gehe, s.seite, kinderbild.Menue)
	case err == nil && n >= 0 && n < len(s.rezepte):
		z := s.rezepte[n]
		taste := kinderbild.RezeptTaste{Da: r.Header.Get(tasteKopf) != ""}
		if taste.Da {
			if ts := raumBild(lesen(), now).Timer; len(ts) > 0 && ts[0].Um {
				taste.Um = &ts[0]
			}
		}
		return kinderbild.Rezept(z.Titel, z.Zutaten, z.Schritte, s.seite, taste)
	}
	var h azHoeren
	var f azFolge
	var w azAusblick
	hoert := slices.Contains([]string{kinderbild.Hoeren, kinderbild.Sender, kinderbild.Playlists, kinderbild.Buecher, kinderbild.Podcasts}, s.wo)
	var wg sync.WaitGroup // at once: a finger waits for the slowest, not for all of them
	if hoert {
		wg.Go(func() { h = hoerenLesen(r.Context(), cfg, a) })
	}
	if s.wo == kinderbild.Hoeren {
		wg.Go(func() { f = anzeigeFolge(r.Context(), cfg, a.Raum) })
	}
	if s.wo == kinderbild.Wetter {
		wg.Go(func() { w = ausblick(r.Context(), cfg) })
	}
	l := lesen()
	wg.Wait()
	bild := raumBild(l, now)
	bild.Kalender = cmp.Or(ohneKalender(cfg), bild.Kalender)
	bild.Taste = r.Header.Get(tasteKopf) != ""
	var kommt bool
	if bild.Musik, kommt = b.covers.musik(r.Context(), cfg, l.Laeuft); kommt {
		kopf.Set(wiederKopf, strconv.FormatInt(coverKommt.Milliseconds(), 10))
	}
	bild.Software = cfg.Programm.stand(r)
	akkuDazu(cfg, a, &bild)
	if s.wo == kinderbild.Wetter {
		bild.Ausblick = w.bild()
	}
	if hoert && (bild.Musik == nil || !bild.Musik.Film) {
		bild.Auswahl = hoerenBild(h, s.wo, s.box)
	}
	if s.wo == kinderbild.Hoeren && l.Laeuft != nil && l.Laeuft.Folge {
		bild.Folge = f.bild()
	}
	return kinderbild.Raum(bild, s.wo, s.seite)
}

// ohneKalender is what stands for the dates where nobody chose a calendar: not
// „nichts“, for nobody was asked.
func ohneKalender(cfg StartConfig) string {
	if cfg.AlsHAApp && len(cfg.HAWahl.Wahl().Kalender) == 0 {
		return "Noch kein Kalender gewählt"
	}
	return ""
}

// akkuDazu puts the reader's own battery on its page.
func akkuDazu(cfg StartConfig, a anzeige.Anzeige, bild *kinderbild.RaumBild) {
	if bild.Akku, _ = cfg.Anzeigen.Prozent(a.ID); bild.Akku > 0 {
		bild.Haus = append(bild.Haus, akkuWort(bild.Akku))
	}
}

// akkuWort is the reader's own battery behind the menu.
func akkuWort(p int) string {
	if p <= kinderbild.AkkuLeer {
		return fmt.Sprintf("Dieses Display: %d %%, bitte laden", p)
	}
	return fmt.Sprintf("Dieses Display: %d %% geladen", p)
}

var wochentage = [...]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}

// raumBild puts the tablet's answer in words.
func raumBild(l azAntwort, now time.Time) kinderbild.RaumBild {
	out := kinderbild.RaumBild{Uhr: now.Format("15:04"), Tag: fmt.Sprintf("%s, %d.%d.", wochentage[now.Weekday()], now.Day(), now.Month())}
	for _, t := range l.Timer {
		out.Timer = append(out.Timer, kinderbild.RaumTimer{ID: t.ID, Name: t.Name, Rest: raumRest(t), Um: t.Rest <= 0 && !t.Steht, Klingelt: t.Stimme && !t.Stoppt})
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
		out.Himmel = w.Art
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
	if len(teile) > 0 {
		out.Haus = append(out.Haus, strings.Join(teile, " · "))
	}
	if s := l.Laeuft; s != nil && s.Spielt && !s.Hier {
		out.Haus = append(out.Haus, s.Raum+": "+cmp.Or(s.Titel, "Musik"))
	}
	for _, g := range l.Geraete {
		out.Dinge = append(out.Dinge, kinderbild.RaumDing{ID: g.ID, Name: g.Name, Wort: g.Wort, An: g.An})
		if g.Art == "light" && out.Licht != kinderbild.LichtAn {
			out.Licht = map[bool]string{true: kinderbild.LichtAn, false: kinderbild.LichtAus}[g.An]
		}
	}
	switch {
	case slices.Contains(l.Stumm, "haus"):
		out.Geraete = saysAnzeigeHaus
	case len(l.Geraete) == 0:
		out.Geraete = "In diesem Raum gibt es nichts zu schalten."
	}
	return out
}

func raumKW(w float64) string {
	return strings.Replace(fmt.Sprintf("%.1f kW", w/1000), ".", ",", 1)
}

// wiederKopf says in how many milliseconds the picture is another one: the
// clock's next minute, a timer's next step.
const wiederKopf = "X-Homes-Wieder"

func wieder(l azAntwort, now time.Time) time.Duration {
	out := now.Truncate(time.Minute).Add(time.Minute).Sub(now)
	if l.Zeigen != nil {
		out = min(out, time.Duration(l.Zeigen.Rest+50)*time.Millisecond)
	}
	for _, t := range l.Timer {
		if t.Rest <= 0 || t.Steht {
			continue
		}
		schritt := int64(60_000)
		if t.Rest <= 60_000 {
			schritt = 10_000
		}
		bis := t.Rest % schritt
		if bis == 0 {
			bis = schritt
		}
		out = min(out, time.Duration(bis)*time.Millisecond)
	}
	return out
}

// raumRest is said in minutes, the last one in steps of ten seconds (owner
// 2026-12-29): paper is no place for every second.
func raumRest(t azTimer) string {
	if t.Steht {
		return "Pause"
	}
	if t.Rest > 60_000 {
		return fmt.Sprintf("%d min", (t.Rest+59_999)/60_000)
	}
	return fmt.Sprintf("%d s", max(0, t.Rest+9_999)/10_000*10)
}
