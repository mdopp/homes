package anzeige

import (
	"slices"
	"time"
)

// Wecker is the alarm of one display, set on the display itself (owner
// 2026-12-30: „lass ihn den wecker stellen. dann weiß man das man am gerät das
// gerade macht“).
type Wecker struct {
	An     bool      `json:"an"`
	Stunde int       `json:"stunde"`
	Minute int       `json:"minute"`
	Tage   [7]bool   `json:"tage"` // Sunday first; none: once
	Seit   time.Time `json:"seit"` // since when it is so, or when it last rang
}

const (
	weckTag = 24 * 60 // minutes
	// zuSpaet is how long after its time an alarm still rings: Homes may have been starting anew.
	zuSpaet = 20 * time.Minute
)

// Uhr is the display's alarm, or what it begins with: seven on school days, off.
func (a Anzeige) Uhr() Wecker {
	if a.Wecker != nil {
		return *a.Wecker
	}
	return Wecker{Stunde: 7, Tage: [7]bool{1: true, 2: true, 3: true, 4: true, 5: true}}
}

// Naechstes is when it rings next after ab, in ab's time zone; false when it is off.
func (w Wecker) Naechstes(ab time.Time) (time.Time, bool) {
	einmal := !slices.Contains(w.Tage[:], true)
	for i := range 8 {
		d := time.Date(ab.Year(), ab.Month(), ab.Day()+i, w.Stunde, w.Minute, 0, 0, ab.Location())
		if w.An && d.After(ab) && (einmal || w.Tage[d.Weekday()]) {
			return d, true
		}
	}
	return time.Time{}, false
}

// Schieben sets it n minutes later (earlier below 0), and on.
func (w *Wecker) Schieben(n int) {
	m := ((w.Stunde*60+w.Minute+n)%weckTag + weckTag) % weckTag
	w.Stunde, w.Minute, w.An = m/60, m%60, true
}

// Weckt changes the alarm of the display id with f.
func (s *Store) Weckt(id string, f func(*Wecker)) error {
	return s.eine(id, func(a *Anzeige) {
		w := a.Uhr()
		f(&w)
		w.Seit = s.now()
		a.Wecker = &w
	})
}

// Klingeln are the displays whose alarm goes off at now, each once for each time.
func (s *Store) Klingeln(now time.Time) (out []Anzeige, err error) {
	for _, a := range s.Alle() {
		w := a.Uhr()
		um, an := w.Naechstes(w.Seit.In(now.Location()))
		if !an || now.Before(um) {
			continue
		}
		if err := s.eine(a.ID, func(a *Anzeige) {
			n := *a.Wecker
			n.Seit, n.An = now, slices.Contains(n.Tage[:], true)
			a.Wecker = &n
		}); err != nil {
			return out, err
		}
		if now.Sub(um) < zuSpaet {
			out = append(out, a)
		}
	}
	return out, nil
}
