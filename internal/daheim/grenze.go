package daheim

import (
	"context"

	"github.com/mdopp/homes/internal/protokoll"
)

// ErrGrenze is an act on something a person with a limit may not switch. No
// finger and no way home changes that.
var ErrGrenze = protokoll.Errorf("daheim: not among the rooms this person switches")

// Grenze says whether a person with a limit may act on an entity.
type Grenze func(entity string) bool

type grenzeKey struct{}

// Nur is ctx for a person who may act on what g allows and on nothing else.
// The limit only ever narrows: it gives no permission, and Erlaubt under it
// does not lift it.
func Nur(ctx context.Context, g Grenze) context.Context {
	if vorher, ok := ctx.Value(grenzeKey{}).(Grenze); ok {
		innen := g
		g = func(e string) bool { return vorher(e) && innen(e) }
	}
	return context.WithValue(ctx, grenzeKey{}, g)
}

// Begrenzt says whether ctx is such a person's.
func Begrenzt(ctx context.Context) bool {
	_, ok := ctx.Value(grenzeKey{}).(Grenze)
	return ok
}

// Sieht is ErrGrenze for a thing a person with a limit may not act on, from
// wherever they ask: lists leave it out.
func Sieht(ctx context.Context, entity string) error {
	if g, ok := ctx.Value(grenzeKey{}).(Grenze); ok && !g(entity) {
		return ErrGrenze
	}
	return nil
}

// Ziel is Pruefen for an act that names what it acts on: with a limit every
// one must be allowed, and none named is refused.
func Ziel(ctx context.Context, entities ...string) error {
	if err := Hier(ctx); err != nil {
		return err
	}
	g, ok := ctx.Value(grenzeKey{}).(Grenze)
	if !ok {
		return nil
	}
	for _, e := range entities {
		if !g(e) {
			return ErrGrenze
		}
	}
	if len(entities) == 0 {
		return ErrGrenze
	}
	return nil
}
