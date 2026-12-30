package main

import (
	"errors"
	"fmt"
	"image"
	"time"
)

const (
	nachsehen = 20 * time.Second // does the picture still hold
	warteFehl = 20 * time.Second // Homes did not say whether something is new
	akkuAlle  = 10 * time.Minute
	akkuLeer  = 5                // percent: enough to say so and to sleep, and no more
	fensterZu = 12 * time.Second // to choose the Kobo's own program at the start
	geduld    = 3 * time.Minute  // so long Homes may be silent before the picture goes
	ruhig     = 30 * time.Second // nobody touched it: a flash disturbs nobody
	alt       = 3.0              // so many screens redrawn: clear the ghosts in a quiet moment
	uralt     = 15.0             // at the latest
)

// geraet is what the player needs of the Kobo; the tests have another.
type geraet interface {
	zeigen(b *image.Gray, wo []image.Rectangle, ganz bool)
	verbinden() (wie string, err error) // joins the network, errKeinNetz when it knows none
	trennen()
	schlafen() bool // as a whole, until its switch is pressed; false: it would not
	akku() (int, bool)
	laedt() bool // it hangs on its cable
	merken(schluessel string)
	sagt(f string, a ...any)
}

var errKeinNetz = errors.New("no network is known")

// How the player ends.
const (
	neuStarten = "neu"
	normal     = "normal"   // once into the Kobo's own program
	erneuert   = "erneuert" // a newer program lies in this one's place
)

const (
	taste     = "taste" // the switch at the top
	tasteKurz = "kurz"  // the key below the screen
	tasteLang = "lang"
	tasteRuht = "ruht" // nobody pressed it: the radio may go off
	nochmal   = "nochmal"
	zurueck   = "zurueck"
	wach      = "wach"
	saysAuf   = "Ich verbinde mich mit Homes …"
	saysWeg   = "Homes ist gerade nicht da"
	saysNetz  = "Das WLAN fehlt"
	saysWach  = "Ich wache auf …"
	saysLeer  = "Akku leer"
)

// ereignisse are the finger, the switch and the key below the screen.
type ereignisse struct {
	tipps  <-chan punkt
	tasten <-chan struct{}
	haus   <-chan string // tasteKurz, tasteLang
}

type spieler struct {
	g               geraet
	h               *homes
	e               ereignisse
	p               programm
	bewaehrt        bool        // it has shown a picture of Homes'
	versucht        string      // the program that was fetched last, by its sum
	an              bool        // the radio is on
	stehen          *image.Gray // what the panel shows
	da              *image.Gray // with the mark of a finger, if there is one
	gemalt          float64     // screens redrawn since the last flash
	fehler          int         // times in a row Homes was silent
	zuletzt, akkuAm time.Time
	gut             time.Time // Homes answered last; before its first answer: when it was first asked
}

func (s *spieler) malen(b *image.Gray, ganz bool) {
	s.stehen = b
	s.zeigen(b, ganz || s.gemalt >= uralt)
}

// zeigen draws only what is new on the panel; ganz all of it, with a flash.
func (s *spieler) zeigen(b *image.Gray, ganz bool) {
	wo := unterschied(s.da, b)
	for _, r := range wo {
		s.gemalt += float64(r.Dx()*r.Dy()) / (Breite * Hoehe)
	}
	if ganz {
		wo, s.gemalt = []image.Rectangle{b.Rect}, 0
	}
	if len(wo) == 0 {
		return
	}
	s.da = b
	s.g.zeigen(b, wo, ganz)
}

// warten is what the finger is on, or taste, or "" after lang.
func (s *spieler) warten(se seite, lang time.Duration) string {
	ende := time.After(lang)
	for {
		select {
		case p := <-s.e.tipps:
			if t := se.tun(p); t != "" {
				s.malen(druck(se.Bild, p), false)
				return t
			}
		case <-s.e.tasten:
			return taste
		case <-ende:
			return ""
		}
	}
}

// fragen shows a page until one of its buttons is touched.
func (s *spieler) fragen(se seite) string {
	s.malen(se.Bild, true)
	for {
		if t := s.warten(se, time.Hour); t != "" && t != taste {
			return t
		}
	}
}

func (s *spieler) menue() string {
	return s.fragen(satz("Pause?", s.p.fassung(), knopf{"Weiter", zurueck}, knopf{"Neu starten", neuStarten}, knopf{"Zum normalen Kobo", normal}))
}

// laufen is the player from the start until somebody ends it.
func (s *spieler) laufen() string {
	se := satz("Homes", saysAuf, knopf{"Zum normalen Kobo", normal})
	s.malen(se.Bild, true)
	if s.warten(se, fensterZu) == normal {
		return normal
	}
	for {
		var wie string
		if s.leer() {
			s.leerSchlafen()
		}
		if !s.an {
			wie = s.netz()
		}
		if wie == "" && s.h.schluesel == "" {
			wie = s.koppeln()
		}
		if wie == "" {
			wie = s.spielen()
		}
		if wie == neuStarten || wie == normal || wie == erneuert {
			return wie
		}
	}
}

func (s *spieler) verbinden() (err error) {
	s.h.wach, err = s.g.verbinden()
	return err
}

// netz joins, or says what is missing.
func (s *spieler) netz() string {
	err := s.verbinden()
	if s.an = err == nil; s.an {
		return ""
	}
	s.g.sagt("network: %v", err)
	se := satz(saysNetz, s.seit(time.Now())+"Ist es zu weit weg oder aus? Ich probiere es jede Minute wieder.", knopf{"Jetzt probieren", nochmal}, knopf{"Zum normalen Kobo", normal})
	if errors.Is(err, errKeinNetz) {
		se = satz(saysNetz, "Geh zum normalen Kobo und schließe ihn an den PC an. Lege ganz oben die Datei wlan.txt an: erste Zeile der Name, zweite Zeile das Passwort. Dann neu starten.",
			knopf{"Neu starten", neuStarten}, knopf{"Zum normalen Kobo", normal})
	}
	s.malen(se.Bild, true)
	if t := s.warten(se, time.Minute); t == neuStarten || t == normal {
		return t
	}
	return nochmal
}

// seit is since when Homes has not answered (owner 2026-12-30: „Bitte füge ein
// "seit" hinzu“): how long, because the Kobo's clock may be wrong.
func (s *spieler) seit(jetzt time.Time) string {
	if s.gut.IsZero() {
		s.gut = jetzt
	}
	wort := "weniger als einer Minute"
	switch m := int(jetzt.Sub(s.gut).Minutes()); {
	case m >= 2*24*60:
		wort = fmt.Sprintf("%d Tagen", m/(24*60))
	case m >= 2*60:
		wort = fmt.Sprintf("%d Stunden", m/60)
	case m >= 2:
		wort = fmt.Sprintf("%d Minuten", m)
	case m == 1:
		wort = "einer Minute"
	}
	return "Seit " + wort + ". "
}

func (s *spieler) koppeln() string {
	getippt, hinweis := "", ""
	ganz := true
	for {
		se := zahlSeite(getippt, hinweis)
		s.malen(se.Bild, ganz)
		ganz = false
		switch t := s.warten(se, time.Hour); t {
		case "":
		case taste:
			if t := s.menue(); t != zurueck {
				return t
			}
			ganz = true
		case loeschen:
			getippt = getippt[:max(0, len(getippt)-1)]
		default:
			getippt += t
		}
		if len(getippt) < zahlLang {
			continue
		}
		s.malen(zahlSeite(getippt, "Einen Moment …").Bild, false)
		err := s.h.koppeln(getippt)
		if err == nil {
			s.g.merken(s.h.schluesel)
			s.g.sagt("paired")
			return ""
		}
		s.g.sagt("pairing: %v", err)
		getippt, hinweis = "", "Homes hat nicht geantwortet. Ist das WLAN da? Tippe die Zahl noch einmal."
		if errors.Is(err, errZahl) {
			hinweis = "Diese Zahl gilt nicht oder nicht mehr. Hol dir am Handy eine neue: Gäste & Displays, Plus, Ein alter E-Reader."
		}
	}
}

// spielen shows Homes' picture and passes the finger on.
func (s *spieler) spielen() string {
	s.zuletzt, s.h.marke = time.Now(), ""
	select {
	case <-s.e.haus: // pressed on a page of the Kobo's own, where it means nothing
	default:
	}
	if wie := s.antwort(s.h.bild()); wie != "" {
		return wie
	}
	neu, ende := make(chan struct{}, 1), make(chan struct{})
	defer close(ende)
	go s.h.warten(neu, ende, warteFehl)
	for {
		wie := ""
		uhr := time.NewTimer(s.takt())
		select {
		case p := <-s.e.tipps:
			wie = s.finger(p)
		case t := <-s.e.haus:
			if wie = s.wecken(); wie == wach {
				wie = s.haus(t)
			}
		case <-s.e.tasten:
			if wie = s.wecken(); wie != wach {
				break
			}
			if wie = s.menue(); wie == zurueck {
				s.h.marke = ""
				wie = s.tat(nil, s.h.bild)
			}
		case <-uhr.C:
			wie = s.still()
		case <-neu: // a timer set by voice, a song, an answer to show
			if s.an {
				wie = s.still()
			}
		}
		uhr.Stop()
		if wie != "" {
			return wie
		}
	}
}

// takt is how long the picture holds: until Homes said it is another one, and
// never longer than somebody may wait for what others did.
func (s *spieler) takt() time.Duration {
	if !s.an || s.h.wieder.IsZero() {
		return nachsehen
	}
	return min(nachsehen, max(time.Second, time.Until(s.h.wieder)+100*time.Millisecond))
}

// still is a moment nobody touches it.
func (s *spieler) still() string {
	if s.leer() {
		return nochmal
	}
	if !s.an && s.fehler == 0 {
		if s.h.wecken.IsZero() && !s.h.ruht.Empty() && s.g.schlafen() {
			s.akkuAm = time.Time{} // how full it is now is news
		}
		if s.h.wecken.IsZero() || time.Now().Before(s.h.wecken) {
			return ""
		}
		s.zuletzt = time.Now() // an alarm goes: the radio is on again, as if somebody had touched it
	}
	if s.gemalt >= alt && time.Since(s.zuletzt) > ruhig {
		s.malen(s.stehen, true)
	}
	if s.fehler == 0 && time.Since(s.zuletzt) > ruhig && s.erneuern() {
		return erneuert
	}
	if s.fehler == 0 && s.h.ruhe > 0 && time.Since(s.zuletzt) > s.h.ruhe {
		if b, err := s.h.taste(tasteRuht); err == nil { // a silent Homes is met below
			s.gemalt = uralt // it is looked at for long: no ghosts
			s.antwort(b, nil)
			if !s.h.ruht.Empty() { // a moon says so, and the picture stays
				s.g.trennen()
				s.an = false
			}
			return ""
		}
	}
	if n, ok := s.g.akku(); ok && s.fehler == 0 && time.Since(s.akkuAm) > akkuAlle {
		s.akkuAm = time.Now()
		s.h.akku(n)
	}
	b, err := s.holen()
	if err == nil || errors.Is(err, errFremd) || time.Since(s.gut) >= geduld {
		return s.antwort(b, err)
	}
	// Homes starts anew, or the Wi-Fi hung: the picture stays, and the next try may do
	if s.fehler++; s.fehler > 1 {
		s.g.trennen()
		s.an = false
	}
	s.g.sagt("silent, %d: %v", s.fehler, err)
	return ""
}

// leer says that the power is as good as gone; twice, for one reading may be wrong.
func (s *spieler) leer() bool {
	for range 2 {
		if n, ok := s.g.akku(); !ok || n > akkuLeer || s.g.laedt() {
			return false
		}
	}
	return true
}

// leerSchlafen says so and sleeps until there is power again.
func (s *spieler) leerSchlafen() {
	if n, _ := s.g.akku(); s.an {
		s.h.akku(n)
		s.g.trennen()
		s.an = false
	}
	s.malen(leerSeite().Bild, true)
	for {
		s.g.schlafen()
		if !s.leer() {
			break
		}
		s.warten(seite{Bild: s.stehen}, nachsehen) // the cable says it charges after a moment
		if !s.leer() {
			break
		}
	}
	s.akkuAm = time.Time{}
	s.vergessen()
}

// holen is Homes' picture, over a new connection where the old one was given up.
func (s *spieler) holen() (*image.Gray, error) {
	if !s.an {
		if err := s.verbinden(); err != nil {
			return nil, err
		}
		s.an = true
	}
	return s.h.bild()
}

// finger is a touch on Homes' picture.
func (s *spieler) finger(p punkt) string {
	return s.tat(druck(s.stehen, p), func() (*image.Gray, error) { return s.h.tipp(p) })
}

// wecken ends the sleep a key was pressed in, and does nothing else; wach: it did not sleep.
func (s *spieler) wecken() string {
	if s.h.ruht.Empty() {
		return wach
	}
	return s.tat(umgekehrt(s.stehen, image.Rectangle{}), func() (*image.Gray, error) { return s.h.tipp(punkt{}) })
}

// haus is the key below the screen: its sign turns over at once.
func (s *spieler) haus(wie string) string {
	return s.tat(umgekehrt(s.stehen, s.h.schild), func() (*image.Gray, error) { return s.h.taste(wie) })
}

// tat shows gleich and does tun. After a rest the picture may be an old one:
// what was meant holds only if Homes still shows the same.
func (s *spieler) tat(gleich *image.Gray, tun func() (*image.Gray, error)) string {
	s.zuletzt = time.Now()
	vorher, war := s.stehen, !s.an
	ruhte := !s.h.ruht.Empty()
	if ruhte {
		s.gemalt = uralt // the faded page goes with a flash, or its pattern stays behind
	}
	if gleich != nil {
		if ruhte {
			wachWird(gleich, s.h.ruht)
		}
		s.zeigen(gleich, false)
	}
	if !s.an {
		if err := s.verbinden(); err != nil {
			return nochmal
		}
		s.an = true
	}
	if !ruhte && war { // Homes was silent; one that slept says so with the touch
		if b, err := s.h.bild(); err != nil || b != nil {
			return s.antwort(b, err)
		}
	}
	b, err := tun()
	if err != nil && !errors.Is(err, errFremd) { // whether it arrived, the picture says
		b, err = s.h.bild()
	}
	if err == nil && b == nil {
		b = vorher
	}
	s.vergessen() // touched again while waiting: it meant the old picture
	return s.antwort(b, err)
}

func (s *spieler) vergessen() {
	select {
	case <-s.e.tipps:
	default:
	}
	select {
	case <-s.e.haus:
	default:
	}
}

// antwort shows what Homes gave, or says why there is nothing.
func (s *spieler) antwort(b *image.Gray, err error) string {
	s.fehler = 0
	if err == nil {
		if !s.bewaehrt {
			s.p.gut()
			s.bewaehrt = true
		}
		s.gut = time.Now()
	}
	switch {
	case errors.Is(err, errFremd): // an admin sent it away
		s.h.schluesel = ""
		s.g.merken("")
		return nochmal
	case err != nil:
		s.g.sagt("Homes: %v", err)
		s.g.trennen()
		s.an = false
		se := satz(saysWeg, s.seit(time.Now())+"Ich probiere es gleich wieder.", knopf{"Jetzt probieren", nochmal})
		s.malen(se.Bild, true)
		if s.warten(se, 30*time.Second) == taste {
			if t := s.menue(); t != zurueck {
				return t
			}
		}
		return nochmal
	case b != nil:
		s.malen(b, false)
	}
	return ""
}
