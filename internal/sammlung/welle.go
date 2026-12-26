package sammlung

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/protokoll"
)

// A song's loudness over its length, for the player's time bar (owner
// 2026-12-26: „auf dem Zeitstrahl die Lautstärke darstellen, damit man
// schätzen kann wo die richtige Stelle ist“). Jellyfin makes the sound small
// and raw, Homes measures it once and keeps the result beside its own data.

const (
	balken = 120               // the bars of a wave
	block  = jellyfin.Rohe / 4 // samples measured together
)

// Welle is the song's: balken values, 100 the loudest.
func (s *Service) Welle(ctx context.Context, id string) ([]byte, error) {
	if err := s.Pruefen(ctx, id); err != nil {
		return nil, err
	}
	datei := filepath.Join(s.Dir, "wellen", filepath.Base(id))
	if w, err := os.ReadFile(datei); err == nil && len(w) == balken {
		return w, nil
	}
	select { // one at a time: each is a conversion in Jellyfin
	case s.misst <- struct{}{}:
		defer func() { <-s.misst }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	res, err := s.Musik.Roh(ctx, id)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	bs, err := bloecke(res.Body)
	if err != nil {
		return nil, err
	}
	l, _ := s.lied(id)
	if da := float64(len(bs)) * block / jellyfin.Rohe; res.StatusCode != http.StatusOK || len(bs) == 0 || da < 0.9*l.Dauer {
		return nil, protokoll.Errorf("jellyfin: only %.0f of a song's %.0f seconds to measure", da, l.Dauer)
	}
	w := welle(bs)
	if err := os.MkdirAll(filepath.Dir(datei), 0o755); err != nil {
		return nil, err
	}
	return w, os.WriteFile(datei, w, 0o644)
}

func (s *Service) lied(id string) (jellyfin.Stueck, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.lieder, func(l jellyfin.Stueck) bool { return l.ID == id })
	if i < 0 {
		return jellyfin.Stueck{}, false
	}
	return s.lieder[i], true
}

// bloecke are the loudness (root mean square) of each quarter second.
func bloecke(r io.Reader) ([]float64, error) {
	var out []float64
	b, buf := bufio.NewReaderSize(r, 64<<10), make([]byte, 2*block)
	for {
		n, err := io.ReadFull(b, buf)
		summe := 0.0
		for i := 0; i+1 < n; i += 2 {
			v := float64(int16(binary.LittleEndian.Uint16(buf[i:])))
			summe += v * v
		}
		if n > 1 {
			out = append(out, math.Sqrt(summe/float64(n/2)))
		}
		switch err {
		case nil:
		case io.EOF, io.ErrUnexpectedEOF:
			return out, nil
		default:
			return nil, err
		}
	}
}

// welle draws the blocks together to balken bars.
func welle(bs []float64) []byte {
	werte, meist := make([]float64, balken), 0.0
	for i := range werte {
		ab := i * len(bs) / balken
		bis := max(ab+1, (i+1)*len(bs)/balken)
		for _, v := range bs[ab:bis] {
			werte[i] += v / float64(bis-ab)
		}
		meist = max(meist, werte[i])
	}
	w := make([]byte, balken)
	for i, v := range werte {
		if meist > 0 {
			w[i] = byte(math.Round(100 * v / meist))
		}
	}
	return w
}

// ohneText is how long a song without words anywhere is not asked for again.
const ohneText = 60 * 24 * time.Hour

// Text is the song's words, as its file or one beside it has them, else as
// lrclib.net does (owner 2026-12-26: „lrclib passt“), asked once for everyone.
func (s *Service) Text(ctx context.Context, id string) ([]jellyfin.Zeile, error) {
	if err := s.Pruefen(ctx, id); err != nil {
		return nil, err
	}
	zs, err := s.Musik.Text(ctx, id)
	l, da := s.lied(id)
	if err != nil || len(zs) > 0 || !da || s.Worte == nil {
		return zs, err
	}
	datei := filepath.Join(s.Dir, "texte", filepath.Base(id))
	if raw, err := os.ReadFile(datei); err == nil && json.Unmarshal(raw, &zs) == nil {
		if i, err := os.Stat(datei); len(zs) > 0 || err == nil && s.Now().Sub(i.ModTime()) < ohneText {
			return zs, nil
		}
	}
	band := l.Band
	if !strings.HasPrefix(l.Von, band) {
		band = l.Von // a compilation's „band“ is nobody
	}
	fremd, err := s.Worte(ctx, band, l.Titel, l.Dauer)
	if err != nil {
		protokoll.Printf("homes: musik: no words: %v", err)
		return zs, nil // the player goes on without; asked again next time
	}
	for _, z := range fremd {
		zs = append(zs, jellyfin.Zeile(z))
	}
	raw, err := json.Marshal(zs)
	if err == nil {
		err = errors.Join(os.MkdirAll(filepath.Dir(datei), 0o755), os.WriteFile(datei, raw, 0o644))
	}
	if err != nil {
		protokoll.Printf("homes: musik: the words were not kept: %v", err)
	}
	return zs, nil
}

// AusLied are songs that go with one, itself first.
func (s *Service) AusLied(ctx context.Context, person, id string) ([]string, error) {
	if err := s.Pruefen(ctx, id); err != nil {
		return nil, err
	}
	l, ok := s.lied(id)
	if !ok || s.Mix == nil {
		return nil, ErrUnbekannt
	}
	ls, _, err := s.stand(ctx, immer)
	if err != nil {
		return nil, err
	}
	return s.Mix.AusLied(ctx, person, l, ls)
}
