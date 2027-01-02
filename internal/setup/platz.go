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

// funde are Home Assistant's, and the one taken out of the way.
func (s *Setup) funde(ctx context.Context) ([]ha.Fund, error) {
	l, err := s.Haus.Gefunden(ctx)
	if m := s.gemerkterFund(); err == nil && m != nil {
		l = append(slices.DeleteFunc(slices.Clone(l), func(f ha.Fund) bool { return f.Dienst == m.Dienst && f.Name == m.Name }), *m)
	}
	return l, err
}
