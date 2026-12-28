// Package sammlung is the household's music for the app's player (owner
// 2026-12-25): all of it at once as one person has it, so that the phone
// searches and leafs by itself, also without a net; and the few things a
// person changes in it. Jellyfin keeps everything; here is only which songs
// are the music's, so that Homes' key passes on nothing else.
package sammlung

import (
	"cmp"
	"context"
	"math"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/lrclib"
	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/protokoll"
)

// frisch is how long the list of the songs holds before it is read anew, beside
// what is asked meanwhile.
const frisch = 30 * time.Minute

// geduld is how long a request waits for a list that is not there yet; the
// phone waits a little longer.
const geduld = 50 * time.Second

// immer: a list of any age will do.
const immer = time.Duration(math.MaxInt64)

// einlesen is how long reading the whole collection may take.
const einlesen = 15 * time.Minute

// A play older than this, or from the future, is no play (a phone's wrong clock).
const altesHoeren = 90 * 24 * time.Hour

var (
	// ErrLiest is a collection still being read for the first time.
	ErrLiest = protokoll.Errorf("Homes liest eure Musik gerade zum ersten Mal ein. Schau in ein paar Minuten noch einmal.")
	// ErrUnbekannt is a song or an album that is not in the household's music.
	ErrUnbekannt = protokoll.Errorf("Das Lied ist nicht mehr in eurer Sammlung.")
	// ErrName is a playlist without a name, or with one of Homes' own.
	ErrName = protokoll.Errorf("Gib der Playlist einen anderen Namen.")
)

// Service is the music. Mix may be nil: no „Dein Mix“.
type Service struct {
	Musik  *jellyfin.Client // with the key
	Ordner func(context.Context) ([]string, error)
	Mix    *mix.Service
	Now    func() time.Time
	Dir    string                                                                               // where the waves and words are kept
	Worte  func(ctx context.Context, band, titel string, dauer float64) ([]lrclib.Zeile, error) // a song's, when its file has none; nil: nobody is asked

	misst chan struct{}

	mu     sync.Mutex
	lieder []jellyfin.Stueck // as they are for everybody; never changed, only replaced
	da     map[string]bool   // songs, albums and bands of the music
	am     time.Time         // when it was read; zero: not yet
	liest  *lauf             // the reading under way

	sichten map[string]*sicht // by person, for their guests
}

// lauf is one reading of the collection; err stands once fertig is closed.
type lauf struct {
	fertig chan struct{}
	err    error
}

// Neu is the music, its waves kept in dir.
func Neu(m *jellyfin.Client, ordner func(context.Context) ([]string, error), mx *mix.Service, dir string) *Service {
	return &Service{Musik: m, Ordner: ordner, Mix: mx, Now: time.Now, Dir: dir, misst: make(chan struct{}, 1)}
}

// Alles is what the phone keeps: MixID names „Dein Mix“ among the playlists.
type Alles struct {
	Lieder    []jellyfin.Stueck   `json:"lieder"`
	Alben     []string            `json:"herz_alben"`
	Playlists []jellyfin.Playlist `json:"playlists"`
	MixID     string              `json:"mix,omitempty"`
}

// Bereit reads the collection, so that it is there when somebody asks.
func (s *Service) Bereit() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lesen()
}

// Baender are the bands of the collection as last read.
func (s *Service) Baender() []string {
	s.mu.Lock()
	ls := s.lieder
	s.mu.Unlock()
	da, bands := map[string]bool{}, []string{}
	for _, l := range ls {
		if l.Band != "" && !da[l.Band] {
			da[l.Band] = true
			bands = append(bands, l.Band)
		}
	}
	return bands
}

// lesen starts a reading, or says the one under way. With s.mu held.
func (s *Service) lesen() *lauf {
	if s.liest != nil {
		return s.liest
	}
	l := &lauf{fertig: make(chan struct{})}
	s.liest = l
	go func() {
		ctx, stop := context.WithTimeout(context.Background(), einlesen)
		defer stop()
		ab := time.Now()
		ls, err := s.alle(ctx)
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.liest, l.err = nil, err; err == nil {
			s.lieder, s.da, s.am = ls, bekannt(ls), s.Now()
			protokoll.Printf("homes: musik: %d songs read in %v", len(ls), time.Since(ab).Round(time.Millisecond))
		} else {
			protokoll.Printf("homes: musik: the collection was not read after %v: %v", time.Since(ab).Round(time.Millisecond), err)
		}
		close(l.fertig)
	}()
	return l
}

func (s *Service) alle(ctx context.Context) ([]jellyfin.Stueck, error) {
	ordner, err := s.Ordner(ctx)
	if err != nil {
		return nil, err
	}
	alle := []jellyfin.Stueck{}
	for _, o := range ordner {
		ls, err := s.Musik.Alles(ctx, o)
		if err != nil {
			return nil, err
		}
		alle = append(alle, ls...)
	}
	return alle, nil
}

// stand is the collection as last read, at once; one older than alt is waited
// for, one older than frisch read anew beside it.
func (s *Service) stand(ctx context.Context, alt time.Duration) ([]jellyfin.Stueck, map[string]bool, error) {
	s.mu.Lock()
	alter, noch := s.Now().Sub(s.am), s.am.IsZero()
	var l *lauf
	if noch || alter > min(alt, frisch) {
		l = s.lesen()
	}
	ls, da := s.lieder, s.da
	s.mu.Unlock()
	if !noch && alter <= alt {
		return ls, da, nil
	}
	uhr := time.NewTimer(geduld)
	defer uhr.Stop()
	select {
	case <-l.fertig:
		if l.err != nil {
			return nil, nil, l.err
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.lieder, s.da, nil
	case <-uhr.C:
		return nil, nil, ErrLiest
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
}

// Lesen is everything as the person has it now.
func (s *Service) Lesen(ctx context.Context, person string) (Alles, error) {
	a := Alles{Lieder: []jellyfin.Stueck{}, Alben: []string{}, Playlists: []jellyfin.Playlist{}}
	ordner, err := s.Ordner(ctx)
	if err != nil {
		return a, err
	}
	ls, da, err := s.stand(ctx, immer)
	if err != nil {
		return a, err
	}
	a.Lieder = slices.Clone(ls)
	eigen := map[string]jellyfin.Eigenes{}
	for _, o := range ordner {
		es, err := s.Musik.Eigene(ctx, person, o)
		if err != nil {
			return a, err
		}
		for _, e := range es {
			eigen[e.ID] = e
		}
		hs, err := s.Musik.Herzen(ctx, person, o)
		if err != nil {
			return a, err
		}
		a.Alben = append(a.Alben, hs...)
	}
	for i := range a.Lieder {
		if e, ok := eigen[a.Lieder[i].ID]; ok {
			e.Auf(&a.Lieder[i])
		}
	}
	if a.Playlists, err = s.listen(ctx, person, da); err != nil {
		return a, err
	}
	if s.Mix != nil {
		if st, err := s.Mix.Von(person); err == nil {
			a.MixID = st.Mix.ID
		}
	}
	return a, nil
}

// Listen are the playlists the person has, with the songs that are in the music.
func (s *Service) Listen(ctx context.Context, person string) ([]jellyfin.Playlist, error) {
	_, da, err := s.stand(ctx, immer)
	if err != nil {
		return nil, err
	}
	return s.listen(ctx, person, da)
}

// Stuecke are the songs ids names, in that order; none while the collection is not read.
func (s *Service) Stuecke(ctx context.Context, ids []string) []jellyfin.Stueck {
	ls, _, err := s.stand(ctx, immer)
	if err != nil {
		return nil
	}
	nach := make(map[string]jellyfin.Stueck, len(ls))
	for _, l := range ls {
		nach[l.ID] = l
	}
	out := make([]jellyfin.Stueck, 0, len(ids))
	for _, id := range ids {
		if l, ok := nach[id]; ok {
			out = append(out, l)
		}
	}
	return out
}

// sicht is what one person's Jellyfin account may see of the music.
type sicht struct {
	lesen  sync.Mutex // one reading at a time
	lieder map[string]bool
	am     time.Time
}

// FuerGast is every song the person's own account may see, as it is for
// everybody: without their hearts and plays. What they may see is read anew
// after frisch; the first time the caller waits for it.
func (s *Service) FuerGast(ctx context.Context, person string) ([]jellyfin.Stueck, error) {
	ls, _, err := s.stand(ctx, immer)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	if s.sichten == nil {
		s.sichten = map[string]*sicht{}
	}
	if s.sichten[person] == nil {
		s.sichten[person] = &sicht{}
	}
	x := s.sichten[person]
	s.mu.Unlock()
	x.lesen.Lock()
	defer x.lesen.Unlock()
	if x.lieder == nil || s.Now().Sub(x.am) > frisch {
		ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), geduld)
		defer stop()
		ordner, err := s.Ordner(ctx)
		if err != nil {
			return nil, err
		}
		da := map[string]bool{}
		for _, o := range ordner {
			if err := s.Musik.Sichtbar(ctx, person, o, da); err != nil {
				return nil, err
			}
		}
		x.lieder, x.am = da, s.Now()
	}
	return slices.DeleteFunc(slices.Clone(ls), func(l jellyfin.Stueck) bool { return !x.lieder[l.ID] }), nil
}

func (s *Service) listen(ctx context.Context, person string, da map[string]bool) ([]jellyfin.Playlist, error) {
	ps, err := s.Musik.Playlists(ctx, person)
	if err != nil {
		return nil, err
	}
	out := []jellyfin.Playlist{}
	for _, p := range ps {
		lieder := []string{}
		for _, l := range p.Lieder {
			if da[l] {
				lieder = append(lieder, l)
			}
		}
		if p.Lieder = lieder; len(lieder) > 0 || p.Eigen { // one of films only is none here
			out = append(out, p)
		}
	}
	return out, nil
}

// bekannt are the ids the phone may ask for: the songs, their albums and bands.
func bekannt(ls []jellyfin.Stueck) map[string]bool {
	da := make(map[string]bool, len(ls))
	for _, l := range ls {
		da[l.ID], da[l.AlbumID], da[l.BandID] = true, true, true
	}
	delete(da, "")
	return da
}

// Pruefen refuses what is not in the music.
func (s *Service) Pruefen(ctx context.Context, ids ...string) error {
	if gibt, err := s.Vorhanden(ctx, ids); err != nil || len(gibt) < len(ids) {
		return cmp.Or(err, ErrUnbekannt)
	}
	return nil
}

// Vorhanden are those of ids that are in the music, looking afresh once when
// one is new: a row the phone kept may name a song that is gone, and the
// others play all the same. ErrUnbekannt when none is left.
func (s *Service) Vorhanden(ctx context.Context, ids []string) ([]string, error) {
	_, da, err := s.stand(ctx, immer)
	if err == nil && fehlt(da, ids) {
		_, da, err = s.stand(ctx, time.Minute)
	}
	if err != nil {
		return nil, err
	}
	gibt := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return !da[id] })
	if len(gibt) == 0 {
		return nil, ErrUnbekannt
	}
	return gibt, nil
}

func fehlt(da map[string]bool, ids []string) bool {
	for _, id := range ids {
		if !da[id] {
			return true
		}
	}
	return false
}

// Ton is a song's sound.
func (s *Service) Ton(ctx context.Context, id string, klein bool, bereich string) (*http.Response, error) {
	if err := s.Pruefen(ctx, id); err != nil {
		return nil, err
	}
	return s.Musik.Ton(ctx, id, klein, bereich)
}

// Bild is an album's cover, or a song's.
func (s *Service) Bild(ctx context.Context, id string) ([]byte, error) {
	if err := s.Pruefen(ctx, id); err != nil {
		return nil, err
	}
	return s.Musik.Bild(ctx, id)
}

// Herz gives or takes the person's heart.
func (s *Service) Herz(ctx context.Context, person, id string, an bool) error {
	if err := s.Pruefen(ctx, id); err != nil {
		return err
	}
	return s.Musik.HerzSetzen(ctx, person, id, an)
}

// Gehoert is one song heard, at AmMs.
type Gehoert struct {
	ID   string `json:"id"`
	AmMs int64  `json:"am_ms"`
}

// Melden counts what the phone played, also what it played without a net, and
// says how many it took from the front: the rest the phone sends again.
func (s *Service) Melden(ctx context.Context, person string, gs []Gehoert) (int, error) {
	for i, g := range gs {
		am, now := time.UnixMilli(g.AmMs), s.Now()
		if am.After(now.Add(time.Hour)) || am.Before(now.Add(-altesHoeren)) {
			continue
		}
		switch err := s.Pruefen(ctx, g.ID); {
		case err == ErrUnbekannt:
			continue // gone from the box meanwhile
		case err != nil:
			return i, err
		}
		if err := s.Musik.GehoertMelden(ctx, person, g.ID, am); err != nil {
			return i, err
		}
	}
	return len(gs), nil
}

// NichtImMix keeps a song out of the person's mix from now on.
func (s *Service) NichtImMix(ctx context.Context, person, id string) error {
	if s.Mix == nil {
		return ErrUnbekannt
	}
	if err := s.Pruefen(ctx, id); err != nil {
		return err
	}
	return s.Mix.NichtMehr(person, id)
}

// Aenderung is one change of a playlist: Was is neu (Name, Lieder), dazu
// (Lieder), raus (Lied), schieben (Lied, Nach), nennen (Name) or weg.
type Aenderung struct {
	Was    string   `json:"was"`
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Lied   string   `json:"lied"`
	Lieder []string `json:"lieder"`
	Nach   int      `json:"nach"`
}

// ErrWas is a change there is none of.
var ErrWas = protokoll.Errorf("Das hat Homes nicht verstanden.")

const laengsterName = 100

// GuterName says whether a person may call a playlist so.
func GuterName(name string) bool {
	return name != "" && len([]rune(name)) <= laengsterName && !strings.HasPrefix(name, "Homes:")
}

// Aendern does it, and says the playlist's id then ("" once it is gone).
func (s *Service) Aendern(ctx context.Context, person string, a Aenderung) (string, error) {
	name := strings.TrimSpace(a.Name)
	if a.Was == "neu" || a.Was == "nennen" {
		if !GuterName(name) {
			return "", ErrName
		}
	}
	if len(a.Lieder) > 0 {
		if err := s.Pruefen(ctx, a.Lieder...); err != nil {
			return "", err
		}
	}
	switch a.Was {
	case "neu":
		return s.Musik.PlaylistNeu(ctx, person, name, a.Lieder)
	case "dazu":
		return a.ID, s.Musik.PlaylistDazu(ctx, person, a.ID, a.Lieder, -1)
	case "raus":
		return a.ID, s.Musik.PlaylistRaus(ctx, person, a.ID, a.Lied)
	case "schieben":
		return a.ID, s.Musik.PlaylistSchieben(ctx, person, a.ID, a.Lied, max(a.Nach, 0))
	case "nennen":
		return s.Musik.PlaylistNennen(ctx, person, a.ID, name)
	case "weg":
		return "", s.Musik.PlaylistWeg(ctx, person, a.ID)
	}
	return "", ErrWas
}
