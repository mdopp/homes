package pages

import (
	"context"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/musicbrainz"
)

func shoppingList(t *testing.T) (*einkauf.Liste, *int) {
	t.Helper()
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	l := einkauf.Open(&caldav.Client{URL: dav.URL, User: "homes", Password: "pw"})
	if err := l.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	told := 0
	l.Changed = func(caldav.ListRef) { told++ }
	return l, &told
}

type fundFake struct{ f musicbrainz.Fund }

func (f fundFake) Suchen(context.Context, string, string, bool, time.Time) (musicbrainz.Fund, error) {
	return f.f, nil
}
