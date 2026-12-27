// Package mix is „Musik für dich“ (owner 2026-12-25): from what a person
// hears, as Jellyfin counts it, Homes mixes two playlists of the
// household's own music into the person's own Jellyfin account, so any
// player on it (Symfonium) has them: „Homes: Dein Mix“, new every Monday,
// and „Homes: Lange nicht gehört“. Only for who asked for it; what is
// heard and mixed stays on the box.
package mix

import (
	"cmp"
	"context"
	"encoding/json"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/charts"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/listenbrainz"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
)

// The playlists' names in Jellyfin; Homes writes to no other.
const (
	NameMix   = "Homes: Dein Mix"
	NameLange = "Homes: Lange nicht gehört"
)

const (
	anzahl      = 40                   // songs in a mix
	vertraut    = 16                   // of them, songs the person hears often
	jeKuenstler = 3                    // songs by one artist
	kuenstler   = 20                   // artists the mix looks further into
	halbwert    = 180 * 24 * time.Hour // a play counts half after this time
	langeHer    = 180 * 24 * time.Hour
	datei       = "musik-mix.json"
)

// ErrNichts: Jellyfin has not counted enough of the person's plays.
var ErrNichts = protokoll.Errorf("noch zu wenig gehört")

// Musik is the household's music (jellyfin.Client with the key).
type Musik interface {
	Gehoert(ctx context.Context, person, ordner string, n int) ([]jellyfin.Lied, error)
	LiederVon(ctx context.Context, person, ordner, kuenstler string, n int) ([]jellyfin.Lied, error)
	AlleKuenstler(ctx context.Context, ordner string) ([]jellyfin.Kuenstler, error)
	Bild(ctx context.Context, id string) ([]byte, error)
	Fuellen(ctx context.Context, person, id, name string, lieder []string) (string, error)
}

// Liste is one playlist as Homes last filled it.
type Liste struct {
	ID     string `json:"id"`
	Lieder []Lied `json:"lieder"`
}

// Lied is a song in it.
type Lied struct {
	ID        string `json:"id"`
	Titel     string `json:"titel"`
	Kuenstler string `json:"kuenstler"`
}

// Stand is one person's.
type Stand struct {
	An    bool      `json:"an"` // renewed every Monday
	Am    time.Time `json:"am"` // when it was last mixed
	Mix   Liste     `json:"mix"`
	Lange Liste     `json:"lange"`
	Bands []Band    `json:"bands,omitempty"` // „Was magst du?“, as offered
	// Gefragt: the person was asked which bands they like and went on.
	Gefragt bool `json:"gefragt,omitempty"`
	// Nein are the bands the person does not want („Nicht meins“).
	Nein []string `json:"nein,omitempty"`
	// NeinLieder are single songs the person does not want in the mix.
	NeinLieder []string `json:"nein_lieder,omitempty"`
}

// Service is everyone's mixes. Ordner are the music's folders (Homes' own
// music-only user sees just those).
type Service struct {
	Musik  Musik
	Ordner func(context.Context) ([]string, error)
	Neben  Aehnlich
	Suche  Bandsuche
	Liste  Chartliste // nil: no charts
	Loc    *time.Location
	Now    func() time.Time

	path    string
	mu      sync.Mutex // the file
	mischen sync.Mutex // one mix at a time

	charts gemerkte[charts.Lied]
	frisch gemerkte[listenbrainz.Neu]

	hausMu sync.Mutex // the collection as last read (sammlung)
	haus   map[string]jellyfin.Kuenstler
	ordner []string
	hausAm time.Time
}

// Open is the service with its store in dir.
func Open(m Musik, ordner func(context.Context) ([]string, error), neben Aehnlich, suche Bandsuche, dir string, loc *time.Location) *Service {
	return &Service{Musik: m, Ordner: ordner, Neben: neben, Suche: suche, Loc: loc, Now: time.Now, path: filepath.Join(dir, datei)}
}

func (s *Service) alle() (map[string]Stand, error) {
	m := map[string]Stand{}
	b, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return m, nil
	} else if err != nil {
		return nil, err
	}
	return m, json.Unmarshal(b, &m)
}

// Von is the person's.
func (s *Service) Von(person string) (Stand, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.alle()
	return m[person], err
}

func (s *Service) aendern(person string, f func(*Stand)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.alle()
	if err != nil {
		return err
	}
	st := m[person]
	f(&st)
	m[person] = st
	return jsonfile.Save(s.path, m)
}

// NichtMehr keeps a song out of the person's next mixes.
func (s *Service) NichtMehr(person, lied string) error {
	return s.aendern(person, func(st *Stand) {
		if !slices.Contains(st.NeinLieder, lied) {
			st.NeinLieder = append(st.NeinLieder, lied)
		}
	})
}

// Aus stops the renewing; the playlists stay, the person's to delete.
func (s *Service) Aus(person string) error {
	return s.aendern(person, func(st *Stand) { st.An = false })
}

// Mischen fills the person's playlists anew and turns the renewing on.
func (s *Service) Mischen(ctx context.Context, person string) (Stand, error) {
	s.mischen.Lock()
	defer s.mischen.Unlock()
	s.Richten(ctx, person)
	st, err := s.Von(person)
	if err != nil {
		return st, err
	}
	alle, ordner, err := s.sammlung(ctx)
	if err != nil {
		return st, err
	}
	gehoert, err := s.gehoert(ctx, person, ordner)
	if err != nil {
		return st, err
	}
	now, mag := s.Now(), s.vorlieben(ctx, person, st)
	if gehoert, err = s.mitVerlauf(ctx, person, ordner, gehoert, alle, mag, now); err != nil {
		return st, err
	}
	nein := func(l jellyfin.Lied) bool { return st.mag(l.Kuenstler) < 0 || slices.Contains(st.NeinLieder, l.ID) }
	gehoert = slices.DeleteFunc(gehoert, nein)
	weitere, err := s.weitere(ctx, person, ordner, gehoert, alle, mag, now)
	if err != nil {
		return st, err
	}
	mix := waehlen(gehoert, slices.DeleteFunc(weitere, nein), st.Mix.Lieder, mag, now)
	if len(mix) < 10 {
		return st, ErrNichts
	}
	if err := s.fuellen(ctx, person, NameMix, &st.Mix, mix, now, func(a *Stand) { a.An, a.Am, a.Mix, a.Gefragt = true, now, st.Mix, true }); err != nil {
		return st, err
	}
	if lange := langeNicht(gehoert, mix, now); len(lange) >= 10 { // fewer: what was there stays
		if err := s.fuellen(ctx, person, NameLange, &st.Lange, lange, now, func(a *Stand) { a.Lange = st.Lange }); err != nil {
			return st, err
		}
	}
	return s.Von(person)
}

func (s *Service) gehoert(ctx context.Context, person string, ordner []string) (out []jellyfin.Lied, err error) {
	for _, o := range ordner {
		ls, err := s.Musik.Gehoert(ctx, person, o, 2000)
		if err != nil {
			return nil, err
		}
		out = append(out, ls...)
	}
	return out, nil
}

func (s *Service) fuellen(ctx context.Context, person, name string, l *Liste, lieder []jellyfin.Lied, now time.Time, merken func(*Stand)) error {
	ids := make([]string, len(lieder))
	neu := Liste{Lieder: make([]Lied, len(lieder))}
	for i, x := range lieder {
		ids[i], neu.Lieder[i] = x.ID, Lied{x.ID, x.Titel, x.Kuenstler}
	}
	var err error
	if neu.ID, err = s.Musik.Fuellen(ctx, person, l.ID, name, ids); err != nil {
		return err
	}
	*l = neu
	return s.aendern(person, merken)
}

// gewicht is how much a song is the person's now: its plays, the older the less.
func gewicht(l jellyfin.Lied, now time.Time) float64 {
	return float64(l.Mal) * math.Exp2(-float64(now.Sub(l.Zuletzt))/float64(halbwert))
}

// weitere are songs the person hardly heard, by the artists they tapped,
// those near them and those they hear most (1 for the most heard).
func (s *Service) weitere(ctx context.Context, person string, ordner []string, gehoert []jellyfin.Lied, alle map[string]jellyfin.Kuenstler, mag map[string]float64, now time.Time) ([]jellyfin.Lied, error) {
	summe := map[string]float64{}
	for _, l := range gehoert {
		if l.KuenstlerID != "" {
			summe[l.KuenstlerID] += gewicht(l, now)
		}
	}
	meist := 0.0
	for _, v := range summe {
		meist = max(meist, v)
	}
	for id := range summe {
		summe[id] /= max(meist, 1e-9)
	}
	for p, v := range mag {
		if k, ok := alle[p]; ok {
			summe[k.ID] += v
		}
	}
	ids := make([]string, 0, len(summe))
	for id := range summe {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b string) int { return cmp.Or(cmp.Compare(summe[b], summe[a]), cmp.Compare(a, b)) })
	var out []jellyfin.Lied
	for _, id := range ids[:min(len(ids), kuenstler)] {
		for _, o := range ordner {
			ls, err := s.Musik.LiederVon(ctx, person, o, id, 30)
			if err != nil {
				return nil, err
			}
			out = append(out, slices.DeleteFunc(ls, func(l jellyfin.Lied) bool { return l.Mal > 1 })...)
		}
	}
	return out, nil
}

// waehlen is a mix: often heard ones, drawn by their weight, then hardly
// heard ones by the same artists, then whatever is left; the last mix's
// songs only when nothing else is there; no two by one artist in a row
// where it can be helped.
func waehlen(gehoert, weitere []jellyfin.Lied, zuletzt []Lied, mag map[string]float64, now time.Time) []jellyfin.Lied {
	alt := map[string]bool{}
	for _, l := range zuletzt {
		alt[l.ID] = true
	}
	drin, je := map[string]bool{}, map[string]int{}
	var out []jellyfin.Lied
	nimm := func(ls []jellyfin.Lied, bis int, auchAlt bool) {
		for _, l := range ls {
			if len(out) >= bis {
				return
			}
			if drin[l.ID] || je[l.Kuenstler] >= jeKuenstler || (alt[l.ID] && !auchAlt) {
				continue
			}
			drin[l.ID] = true
			je[l.Kuenstler]++
			out = append(out, l)
		}
	}
	oft := gezogen(gehoert, func(l jellyfin.Lied) float64 { return gewicht(l, now) * (1 + 3*mag[namen.Plain(l.Kuenstler)]) })
	neu := gezogen(weitere, func(l jellyfin.Lied) float64 { return 1 + 3*mag[namen.Plain(l.Kuenstler)] })
	nimm(oft, vertraut, false)
	nimm(neu, anzahl, false)
	nimm(oft, anzahl, false)
	nimm(oft, anzahl, true)
	nimm(neu, anzahl, true)
	return gestreut(out)
}

// langeNicht are songs heard at least three times, but not for half a year.
func langeNicht(gehoert, mix []jellyfin.Lied, now time.Time) []jellyfin.Lied {
	drin := map[string]bool{}
	for _, l := range mix {
		drin[l.ID] = true
	}
	var alt []jellyfin.Lied
	for _, l := range gehoert {
		if l.Mal >= 3 && !l.Zuletzt.IsZero() && now.Sub(l.Zuletzt) > langeHer && !drin[l.ID] {
			alt = append(alt, l)
		}
	}
	alt = gezogen(alt, func(l jellyfin.Lied) float64 { return float64(l.Mal) })
	return gestreut(alt[:min(len(alt), anzahl)])
}

// gezogen is ls in a random order, the heavier the likelier first.
func gezogen(ls []jellyfin.Lied, gewicht func(jellyfin.Lied) float64) []jellyfin.Lied {
	type los struct {
		l jellyfin.Lied
		z float64
	}
	lose := make([]los, len(ls))
	for i, l := range ls {
		lose[i] = los{l, rand.ExpFloat64() / max(gewicht(l), 1e-9)}
	}
	slices.SortFunc(lose, func(a, b los) int { return cmp.Compare(a.z, b.z) })
	out := make([]jellyfin.Lied, len(ls))
	for i, x := range lose {
		out[i] = x.l
	}
	return out
}

// gestreut is ls shuffled, an artist's songs apart where another's is left.
func gestreut(ls []jellyfin.Lied) []jellyfin.Lied {
	rest := slices.Clone(ls)
	rand.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
	out := make([]jellyfin.Lied, 0, len(ls))
	for len(rest) > 0 {
		i := 0
		if len(out) > 0 {
			i = max(0, slices.IndexFunc(rest, func(l jellyfin.Lied) bool { return l.Kuenstler != out[len(out)-1].Kuenstler }))
		}
		out = append(out, rest[i])
		rest = slices.Delete(rest, i, i+1)
	}
	return out
}

// montag is the last Monday, four in the morning, at t.
func montag(t time.Time, loc *time.Location) time.Time {
	t = t.In(loc)
	m := time.Date(t.Year(), t.Month(), t.Day()-(int(t.Weekday())+6)%7, 4, 0, 0, 0, loc)
	if m.After(t) {
		m = time.Date(m.Year(), m.Month(), m.Day()-7, 4, 0, 0, 0, loc)
	}
	return m
}

// Naechster is when the mix is renewed next.
func (s *Service) Naechster() time.Time {
	m := montag(s.Now(), s.Loc)
	return time.Date(m.Year(), m.Month(), m.Day()+7, 4, 0, 0, 0, s.Loc)
}

// Erneuern mixes anew for everyone whose mix is from before this Monday.
func (s *Service) Erneuern(ctx context.Context) {
	s.mu.Lock()
	m, err := s.alle()
	s.mu.Unlock()
	if err != nil {
		protokoll.Printf("homes: mix: %v", err)
		return
	}
	for person, st := range m {
		if !st.An || !st.Am.Before(montag(s.Now(), s.Loc)) {
			continue
		}
		if neu, err := s.Mischen(ctx, person); err != nil {
			protokoll.Printf("homes: mix: renewing for %s: %v", person, err)
		} else {
			protokoll.Printf("homes: mix: renewed for %s, %d songs", person, len(neu.Mix.Lieder))
		}
	}
}

// Pflegen renews until ctx ends, looking every every.
func (s *Service) Pflegen(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		s.Erneuern(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
