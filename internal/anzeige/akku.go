package anzeige

import "time"

// A tablet that hangs on its charger for good ruins its battery (owner
// 2026-12-28: „direkt mit einer Steckdose verbinden können und die
// Automatisierung wird dann automatisch dafür gebaut“).
const (
	LadenAb  = 30 // %, the plug goes on
	LadenBis = 80 // %, and off again
	// Still is how long a display may say nothing before its plug goes on: better full than dark.
	Still = 30 * time.Minute
)

type akku struct {
	prozent int
	am      time.Time
}

// Akku is what the display id says of its battery.
func (s *Store) Akku(id string, prozent int) {
	if prozent < 0 || prozent > 100 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.akkus[id] = akku{prozent, s.now()}
}

// Prozent is the battery of the display id, when it said so lately.
func (s *Store) Prozent(id string) (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, da := s.akkus[id]
	return a.prozent, da && s.now().Sub(a.am) <= Still
}

// Laden says whether the plug of the display id, now an or not, is to be on.
func (s *Store) Laden(id string, an bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, da := s.akkus[id]
	if !da {
		a = akku{(LadenAb + LadenBis) / 2, s.seit} // Homes just started: wait for its word
	}
	switch {
	case s.now().Sub(a.am) > Still, a.prozent <= LadenAb:
		return true
	case a.prozent >= LadenBis:
		return false
	}
	return an
}
