package daheim

import (
	"context"
	"errors"
	"testing"
)

// A person with a limit acts on what it allows and on nothing else, whatever
// permission is given after it, and never from outside.
func TestALimitOnlyNarrows(t *testing.T) {
	kueche := func(e string) bool { return e == "light.kueche" }
	ctx := Erlaubt(Nur(Erlaubt(context.Background()), kueche))
	for _, c := range []struct {
		err  error
		want error
	}{
		{Ziel(ctx, "light.kueche"), nil}, {Ziel(ctx, "light.bad"), ErrGrenze}, {Ziel(ctx, "light.kueche", "light.bad"), ErrGrenze}, {Ziel(ctx), ErrGrenze},
		{Pruefen(ctx), ErrGrenze}, {Hier(ctx), nil}, {Sieht(ctx, "light.bad"), ErrGrenze}, {Sieht(ctx, "light.kueche"), nil},
		{Ziel(Nur(context.Background(), kueche), "light.kueche"), ErrDraussen},
		{Ziel(Nur(ctx, func(string) bool { return true }), "light.bad"), ErrGrenze},
		{Ziel(Erlaubt(context.Background())), nil}, {Sieht(context.Background(), "light.bad"), nil},
	} {
		if !errors.Is(c.err, c.want) {
			t.Errorf("%v, want %v", c.err, c.want)
		}
	}
	if Darf(ctx) || !Darf(Erlaubt(context.Background())) {
		t.Error("who has a limit may act on the whole house, or who has none may not")
	}
}
