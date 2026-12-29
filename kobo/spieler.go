package main

import (
	"errors"
	"image"
	"time"
)

const (
	nachsehen = 20 * time.Second // does the picture still hold
	akkuAlle  = 10 * time.Minute
	fensterZu = 12 * time.Second // to choose the Kobo's own program at the start
	sauber    = 8                // after so many small updates one that clears the ghosts
)

// geraet is what the player needs of the Kobo; the tests have another.
type geraet interface {
	zeigen(b *image.Gray, ganz bool)
	verbinden() error // joins the network, errKeinNetz when it knows none
	trennen()
	akku() (int, bool)
	merken(schluessel string)
	sagt(f string, a ...any)
}

var errKeinNetz = errors.New("no network is known")

// How the player ends.
const (
	neuStarten = "neu"
	normal     = "normal" // once into the Kobo's own program
)

const (
	taste    = "taste" // the switch at the top
	nochmal  = "nochmal"
	zurueck  = "zurueck"
	saysAuf  = "Ich verbinde mich mit Homes …"
	saysWeg  = "Homes ist gerade nicht da"
	saysNetz = "Das WLAN fehlt"
)

// ereignisse are the finger and the switch.
type ereignisse struct {
	tipps  <-chan punkt
	tasten <-chan struct{}
}

type spieler struct {
	g               geraet
	h               *homes
	e               ereignisse
	an              bool        // the radio is on
	stehen          *image.Gray // what the panel shows
	klein           int
	zuletzt, akkuAm time.Time
}

func (s *spieler) malen(b *image.Gray, ganz bool) {
	if s.klein++; s.klein >= sauber {
		ganz = true
	}
	if ganz {
		s.klein = 0
	}
	s.stehen = b
	s.g.zeigen(b, ganz)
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
	return s.fragen(satz("Pause?", "", knopf{"Weiter", zurueck}, knopf{"Neu starten", neuStarten}, knopf{"Zum normalen Kobo", normal}))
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
		if !s.an {
			wie = s.netz()
		}
		if wie == "" && s.h.schluesel == "" {
			wie = s.koppeln()
		}
		if wie == "" {
			wie = s.spielen()
		}
		if wie == neuStarten || wie == normal {
			return wie
		}
	}
}

// netz joins, or says what is missing.
func (s *spieler) netz() string {
	err := s.g.verbinden()
	if s.an = err == nil; s.an {
		return ""
	}
	s.g.sagt("network: %v", err)
	se := satz(saysNetz, "Ist es zu weit weg oder aus? Ich probiere es jede Minute wieder.", knopf{"Jetzt probieren", nochmal}, knopf{"Zum normalen Kobo", normal})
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
			hinweis = "Diese Zahl gilt nicht oder nicht mehr. Hol dir am Handy eine neue: Zahnrad, Displays, Neues Display."
		}
	}
}

// spielen shows Homes' picture and passes the finger on.
func (s *spieler) spielen() string {
	s.zuletzt, s.h.marke = time.Now(), ""
	if wie := s.antwort(s.h.bild()); wie != "" {
		return wie
	}
	uhr := time.NewTicker(nachsehen)
	defer uhr.Stop()
	for {
		wie := ""
		select {
		case p := <-s.e.tipps:
			wie = s.finger(p)
		case <-s.e.tasten:
			if wie = s.menue(); wie == zurueck {
				s.h.marke = ""
				wie = s.finger(punkt{-1, -1})
			}
		case <-uhr.C:
			wie = s.still()
		}
		if wie != "" {
			return wie
		}
	}
}

// still is a moment nobody touches it.
func (s *spieler) still() string {
	if !s.an {
		return ""
	}
	if s.h.ruhe > 0 && time.Since(s.zuletzt) > s.h.ruhe { // the picture stays
		s.g.trennen()
		s.an = false
		return ""
	}
	if n, ok := s.g.akku(); ok && time.Since(s.akkuAm) > akkuAlle {
		s.akkuAm = time.Now()
		s.h.akku(n)
	}
	return s.antwort(s.h.bild())
}

// finger is a touch on Homes' picture. After a rest the picture may be an old
// one: what the finger meant holds only if Homes still shows the same.
func (s *spieler) finger(p punkt) string {
	s.zuletzt = time.Now()
	vorher := s.stehen
	if p.X >= 0 {
		s.g.zeigen(druck(vorher, p), false)
	}
	if !s.an {
		if err := s.g.verbinden(); err != nil {
			return nochmal
		}
		s.an = true
		b, err := s.h.bild()
		if err != nil || b != nil {
			return s.antwort(b, err)
		}
	}
	if p.X < 0 {
		return s.antwort(s.h.bild())
	}
	b, err := s.h.tipp(p)
	if err == nil && b == nil {
		b = vorher
	}
	select {
	case <-s.e.tipps: // touched again while waiting: it meant the old picture
	default:
	}
	return s.antwort(b, err)
}

// antwort shows what Homes gave, or says why there is nothing.
func (s *spieler) antwort(b *image.Gray, err error) string {
	switch {
	case errors.Is(err, errFremd): // an admin sent it away
		s.h.schluesel = ""
		s.g.merken("")
		return nochmal
	case err != nil:
		s.g.sagt("Homes: %v", err)
		s.g.trennen()
		s.an = false
		se := satz(saysWeg, "Ich probiere es gleich wieder.", knopf{"Jetzt probieren", nochmal})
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
