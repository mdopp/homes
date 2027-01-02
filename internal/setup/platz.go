package setup

import (
	"context"
	"slices"

	"github.com/mdopp/homes/internal/ha"
)

// Home Assistant finds an appliance in the network and holds a dialog open for it. While that is open it
// refuses any other way to the same one („already_in_progress“; owner 2027-01-02: signed in, and „Das hat
// nicht geklappt“). So the find is ended for the sign-in, and shown here until the appliance is connected.

func (s *Setup) merkeFund(f *ha.Fund) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fund = f
}

func (s *Setup) gemerkterFund() *ha.Fund {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.fund
}

func (s *Setup) istGemerkt(id string) bool {
	f := s.gemerkterFund()
	return f != nil && f.ID == id
}

// platz ends the finds of the appliance that is being signed in; it may have been found anew meanwhile.
func (s *Setup) platz(ctx context.Context) error {
	m := s.gemerkterFund()
	if m == nil {
		return nil
	}
	l, err := s.Haus.Gefunden(ctx)
	for _, f := range l {
		if f.Dienst == m.Dienst && f.Name == m.Name {
			s.Haus.Abbrechen(ctx, f.ID) // over already: nothing in the way
		}
	}
	return err
}

// funde are Home Assistant's, and the one taken out of the way; not the maker's cloud where the house has the
// direct way to an appliance, found or connected (owner 2027-01-02: it came up once the oven was connected).
func (s *Setup) funde(ctx context.Context) ([]ha.Fund, error) {
	l, err := s.Haus.Gefunden(ctx)
	if m := s.gemerkterFund(); err == nil && m != nil {
		l = append(slices.DeleteFunc(slices.Clone(l), func(f ha.Fund) bool { return f.Dienst == m.Dienst && f.Name == m.Name }), *m)
	}
	if err != nil || !slices.ContainsFunc(l, func(f ha.Fund) bool { return f.Dienst == hausgeraetWolke }) {
		return l, err
	}
	direkt := slices.ContainsFunc(l, func(f ha.Fund) bool { return f.Dienst == hausgeraet })
	if !direkt {
		da, err := s.Haus.Eintraege(ctx, hausgeraet)
		if direkt = len(da) > 0; err != nil {
			return nil, err
		}
	}
	if direkt {
		l = slices.DeleteFunc(slices.Clone(l), func(f ha.Fund) bool { return f.Dienst == hausgeraetWolke })
	}
	return l, nil
}
