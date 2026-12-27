package pages

import (
	"context"
	"fmt"
	"time"

	"github.com/mdopp/homes/internal/charts"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/listenbrainz"
	"github.com/mdopp/homes/internal/musicbrainz"
)

type mixFake struct{ err error }

func (f *mixFake) Gehoert(_ context.Context, person, _ string, _ int) (ls []jellyfin.Lied, _ error) {
	if person == "carla" {
		return nil, jellyfin.ErrNoUser
	}
	for i := 0; person == "anna" && i < 30; i++ {
		ls = append(ls, jellyfin.Lied{ID: fmt.Sprint(i), Titel: fmt.Sprintf("Lied <%d>", i), Kuenstler: fmt.Sprintf("Band %d", i), Mal: 4, Zuletzt: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)})
	}
	return ls, f.err
}
func (f *mixFake) LiederVon(context.Context, string, string, string, int) ([]jellyfin.Lied, error) {
	return nil, nil
}
func (f *mixFake) AlleKuenstler(context.Context, string) ([]jellyfin.Kuenstler, error) {
	return []jellyfin.Kuenstler{{ID: "1", Name: "Band <1>"}, {ID: "2", Name: "Band 2", Bild: "b2"}}, f.err
}
func (f *mixFake) Aehnlich(context.Context, string) ([]listenbrainz.Band, error) {
	return []listenbrainz.Band{{MBID: "n", Name: "Nah dran", Naehe: 1}}, nil
}
func (f *mixFake) Namen(context.Context, []string) (map[string][]string, error) { return nil, nil }

func (f *mixFake) Frisch(context.Context) ([]listenbrainz.Neu, error) {
	return []listenbrainz.Neu{{Band: "Ganz Fremd", MBIDs: []string{"z"}, Titel: "Egal", Am: "2026-12-20", ID: "r0"}, {Band: "Nah dran", MBIDs: []string{"n"}, Titel: "Frisch gepresst", Art: "Album", Am: "2026-12-18", ID: "r1"}, {Band: "Nah dran", MBIDs: []string{"n"}, Titel: "Frisch gepresst", Art: "Album", Am: "2026-12-18", ID: "r2"}}, f.err
}
func (f *mixFake) Deutschland(context.Context) ([]charts.Lied, error) {
	return []charts.Lied{{ID: "c1", Titel: "Alle singen mit", Band: "Glasperlen"}}, f.err
}

func (f *mixFake) MeistGehoert(context.Context, string) ([]string, error) {
	return []string{"1"}, f.err
}
func (f *mixFake) Titel(context.Context, []string) (map[string]string, error) {
	return map[string]string{"1": "Lied <eins>"}, nil
}
func (f *mixFake) Bild(context.Context, string) ([]byte, error) {
	return []byte("\xff\xd8\xff\xe0"), nil
}
func (f *mixFake) Band(_ context.Context, name string) (string, string, error) {
	if name == "Gibtsnicht" {
		return "", "", musicbrainz.ErrNichts
	}
	return name, "x", nil
}
func (f *mixFake) Fuellen(context.Context, string, string, string, []string) (string, error) {
	return "p", nil
}
