package mix

import (
	"cmp"
	"context"
	"slices"

	"github.com/mdopp/homes/internal/namen"
)

const (
	vorschlaege = 12 // of each kind
	meistLieder = 5
)

// Vorschlag is a band that goes with ones the person tapped.
type Vorschlag struct {
	Name, MBID string
	Weil       []string // the tapped bands it goes with, nearest first
	Da         bool     // the household has it
	Mag, Nein  bool     // what the person said of it
	naehe      float64
}

// Vorschlaege are bands heard along with the tapped ones, those that go
// with several first: what the household has, and what is new. Only from
// what is kept: nothing goes out for it.
func (s *Service) Vorschlaege(ctx context.Context, st Stand) (da, neu []Vorschlag, err error) {
	alle, _, err := s.sammlung(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, v := range s.verwandte(st) {
		_, v.Da = alle[namen.Plain(v.Name)]
		switch {
		case v.Mag || v.Nein || sammler(v.Name):
		case v.Da && len(da) < vorschlaege:
			da = append(da, v)
		case !v.Da && len(neu) < vorschlaege:
			neu = append(neu, v)
		}
	}
	return da, neu, nil
}

func (s *Service) verwandte(st Stand) []Vorschlag {
	kept, je := s.gemerkt(), map[string]*Vorschlag{}
	type grund struct {
		von   string
		naehe float64
	}
	weil := map[string][]grund{}
	for _, b := range st.Bands {
		if !b.Mag || b.MBID == "" {
			continue
		}
		for _, n := range kept[b.MBID].Bands {
			v := je[n.MBID]
			if v == nil {
				m := st.mag(n.Name)
				v = &Vorschlag{Name: n.Name, MBID: n.MBID, Mag: m > 0, Nein: m < 0}
				je[n.MBID] = v
			}
			v.naehe += 0.3 + n.Naehe // going with several counts for itself
			weil[n.MBID] = append(weil[n.MBID], grund{b.Name, n.Naehe})
		}
	}
	out := make([]Vorschlag, 0, len(je))
	for id, v := range je {
		slices.SortStableFunc(weil[id], func(a, b grund) int { return cmp.Compare(b.naehe, a.naehe) })
		for _, g := range weil[id] {
			v.Weil = append(v.Weil, g.von)
		}
		out = append(out, *v)
	}
	slices.SortFunc(out, func(a, b Vorschlag) int { return cmp.Or(cmp.Compare(b.naehe, a.naehe), cmp.Compare(a.MBID, b.MBID)) })
	return out
}

// Einer is the suggested band of that id.
func (s *Service) Einer(ctx context.Context, st Stand, mbid string) (Vorschlag, bool) {
	vs := s.verwandte(st)
	i := slices.IndexFunc(vs, func(v Vorschlag) bool { return v.MBID == mbid })
	if i < 0 {
		return Vorschlag{}, false
	}
	if alle, _, err := s.sammlung(ctx); err == nil {
		_, vs[i].Da = alle[namen.Plain(vs[i].Name)]
	}
	return vs[i], true
}

// Lieder are the band's songs people hear most, kept once known.
func (s *Service) Lieder(ctx context.Context, mbid string) ([]string, error) {
	if ls := s.gemerkt()[mbid].Lieder; len(ls) > 0 {
		return ls, nil
	}
	ids, err := s.Neben.MeistGehoert(ctx, mbid)
	if err != nil || len(ids) == 0 {
		return nil, err
	}
	ids = ids[:min(len(ids), 3*meistLieder)]
	titel, err := s.Suche.Titel(ctx, ids)
	if err != nil {
		return nil, err
	}
	var ls []string
	drin := map[string]bool{"": true}
	for _, id := range ids {
		if p := namen.Plain(titel[id]); !drin[p] && len(ls) < meistLieder {
			drin[p] = true
			ls = append(ls, titel[id])
		}
	}
	return ls, s.merken(mbid, func(k *kept) { k.Lieder = ls })
}

// Urteil is „Mehr davon“ (ja) or „Nicht meins“ about a suggested band.
func (s *Service) Urteil(ctx context.Context, person string, v Vorschlag, ja bool) error {
	if ja {
		if err := s.aendern(person, func(st *Stand) { st.vorn(Band{Name: v.Name, MBID: v.MBID}) }); err != nil {
			return err
		}
		return s.Tippen(ctx, person, v.Name)
	}
	return s.aendern(person, func(st *Stand) {
		st.Bands = slices.DeleteFunc(st.Bands, gleich(v.Name))
		if st.mag(v.Name) == 0 {
			st.Nein = append(st.Nein, v.Name)
		}
	})
}

// Bilder says which item's picture shows a band, "" for none.
func (s *Service) Bilder(ctx context.Context) func(name string) string {
	alle, _, _ := s.sammlung(ctx)
	heissen := s.heissen()
	return func(name string) string {
		k := alle[namen.Plain(name)]
		if fremd(heissen, name, k.MBID) {
			return k.Cover
		}
		return k.Bild
	}
}

// Bild is the picture of an item that shows one of the household's bands;
// nil for any other.
func (s *Service) Bild(ctx context.Context, id string) ([]byte, error) {
	alle, _, err := s.sammlung(ctx)
	if err != nil {
		return nil, err
	}
	for _, k := range alle {
		if id != "" && (k.Bild == id || k.Cover == id) {
			return s.Musik.Bild(ctx, id)
		}
	}
	return nil, nil
}
