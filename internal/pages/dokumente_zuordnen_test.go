package pages

import (
	"errors"
)

// fakeZuordnen is the list Dokumente left (laib DATA.md gap 6) and the answers given.
type fakeZuordnen struct {
	offen    []Scan
	personen []Person
	gegeben  []string
}

func (f *fakeZuordnen) Stand() ([]Scan, []Person) { return f.offen, f.personen }

func (f *fakeZuordnen) Antworte(id int, zeichen, an, von string) error {
	for i, s := range f.offen {
		if s.ID == id && s.Zeichen == zeichen {
			f.offen[i].An = an
			f.gegeben = append(f.gegeben, an+" von "+von)
			return nil
		}
	}
	return errors.New("gone")
}

func zuordnenCfg() (*fakeZuordnen, StartConfig) {
	z := &fakeZuordnen{offen: []Scan{{ID: 7, Zeichen: "z7", Absender: "Praxis Dr. Muster", Datum: "2026-11-03", Seiten: 2, Seit: "10.11. 09:14"}},
		personen: []Person{{"anna", "Anna"}, {"ben", "Ben"}}}
	return z, StartConfig{Zuordnen: z}
}
