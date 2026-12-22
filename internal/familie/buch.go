package familie

import (
	"context"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/protokoll"
)

// Familie is every person's book „Familie“ and her decisions about it.
type Familie struct {
	Dav  *caldav.Client // Homes' account: `Rrw` on each person's privat-* (laib's Radicale rights)
	Dir  string         // HOMES_DATA: familie/<person>.json holds her decisions
	Land string         // the calling code numbers are compared in; "" 49
	Now  func() time.Time
	// Handy is the phone's corrections: a relation not between two
	// household cards is written there as a Relation row on her phone; nil: none
	Handy *kontaktantwort.Store
}

// dateiMu guards the decisions' files, for every Familie of this process
// (the pages' and the archive's move are two).
var dateiMu sync.Mutex

// ErrKeinePerson is a person Homes keeps no book for: none signed in, or Homes' own account.
var ErrKeinePerson = protokoll.Errorf("Familie: keine Person")

func (f *Familie) now() time.Time {
	if f.Now != nil {
		return f.Now()
	}
	return time.Now()
}

// home is person's home on the server, "/<person>/".
func (f *Familie) home(person string) (string, error) {
	if f == nil || f.Dav == nil {
		return "", caldav.ErrNoClient
	}
	if person == "" || person == f.Dav.User || strings.ContainsAny(person, "/?#") || strings.Contains(person, "..") {
		return "", ErrKeinePerson
	}
	return "/" + url.PathEscape(person) + "/", nil
}

// ort is where person's book is: privat-familie, or privat-familienbuch
// where a calendar „Familie“ she made before holds that name (ADR 0005 §5).
func (f *Familie) ort(ctx context.Context, person string) (string, error) {
	home, err := f.home(person)
	if err != nil {
		return "", err
	}
	if _, found, err := f.Dav.BookCards(ctx, home+caldav.FamilieBuchSonst+"/"); err != nil || found {
		return home + caldav.FamilieBuchSonst + "/", err
	}
	kal, err := f.Dav.IstKalender(ctx, home+caldav.FamilieBuch+"/")
	if kal {
		return home + caldav.FamilieBuchSonst + "/", err
	}
	return home + caldav.FamilieBuch + "/", err
}

// Karten are the cards of person's book; none while there is no book.
func (f *Familie) Karten(ctx context.Context, person string) ([]Karte, error) {
	buch, err := f.ort(ctx, person)
	if err != nil {
		return nil, err
	}
	cards, _, err := f.Dav.BookCards(ctx, buch)
	var out []Karte
	for _, bc := range cards {
		if k, ok := lesen(bc.Data); ok {
			k.url, k.etag = bc.URL, bc.ETag
			out = append(out, k)
		}
	}
	return out, err
}

// Schreiben writes k into person's book, made the first time (nur für
// mich); a new card where none is, a changed one only over what was read
// (caldav.ErrChanged otherwise).
func (f *Familie) Schreiben(ctx context.Context, person string, k Karte) (Karte, error) {
	buch, err := f.ort(ctx, person)
	if err != nil {
		return k, err
	}
	if k.UID == "" {
		k.UID = caldav.NewUUID()
	}
	if k.url == "" {
		if _, found, err := f.Dav.BookCards(ctx, buch); err != nil {
			return k, err
		} else if !found {
			if err := f.Dav.MakeBook(ctx, buch, "Familie"); err != nil {
				return k, err
			}
		}
		k.url = strings.TrimSuffix(buch, "/") + "/" + caldav.CardHref(k.UID)
	}
	etag, err := f.Dav.WriteCard(ctx, k.url, k.etag, k.text(f.now()))
	if err == nil {
		k.etag = etag
	}
	return k, err
}

// datei is person's decisions' file.
func (f *Familie) datei(person string) string {
	return filepath.Join(f.Dir, "familie", url.PathEscape(person)+".json")
}
