package mix

import (
	"context"
	"slices"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
)

// AusLied is a mix around one song (owner 2026-12-25: „Mix aus diesem Lied“),
// itself first: the same band, those other people hear along with it, and,
// lighter, the same genre; never what the person does not want.
func (s *Service) AusLied(ctx context.Context, person string, l jellyfin.Stueck, alle []jellyfin.Stueck) ([]string, error) {
	st, err := s.Von(person)
	if err != nil {
		return nil, err
	}
	nah := map[string]float64{namen.Plain(l.Band): 1}
	if !sammler(l.Band) {
		bs, _, err := s.neben(ctx, l.Band, "")
		if err != nil {
			protokoll.Printf("homes: mix: bands heard along with one: %v", err) // the genre is left
		}
		for _, b := range bs {
			nah[namen.Plain(b.Name)] = 0.2 + 0.6*b.Naehe
		}
	}
	for _, n := range st.Nein {
		delete(nah, namen.Plain(n))
	}
	nein := func(band string) bool {
		return slices.ContainsFunc(st.Nein, func(n string) bool { return namen.Plain(n) == namen.Plain(band) })
	}
	wie := map[string]float64{}
	var ls []jellyfin.Lied
	for _, x := range alle {
		g := nah[namen.Plain(x.Band)]
		if g == 0 && x.Genre != "" && x.Genre == l.Genre {
			g = 0.02
		}
		if g == 0 || x.ID == l.ID || slices.Contains(st.NeinLieder, x.ID) || nein(x.Band) {
			continue
		}
		wie[x.ID] = g
		ls = append(ls, jellyfin.Lied{ID: x.ID, Titel: x.Titel, Kuenstler: x.Band})
	}
	je, wahl := map[string]int{l.Band: 1}, []jellyfin.Lied{}
	for _, x := range gezogen(ls, func(x jellyfin.Lied) float64 { return wie[x.ID] }) {
		if len(wahl) == anzahl-1 {
			break
		}
		if je[x.Kuenstler] < jeKuenstler {
			je[x.Kuenstler]++
			wahl = append(wahl, x)
		}
	}
	ids := []string{l.ID}
	for _, x := range gestreut(wahl) {
		ids = append(ids, x.ID)
	}
	return ids, nil
}
