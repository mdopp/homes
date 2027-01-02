package ha_test

import (
	"context"
	"errors"
	"testing"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// For a person with a limit Home Assistant hears only calls that name nothing
// but what they may switch: no room, no group joined, no sentence.
func TestALimitHoldsForEveryCall(t *testing.T) {
	fake := hafake.New("t")
	defer fake.Close()
	fake.Set("light.kueche", "off", nil)
	c := &ha.Client{URL: fake.URL, Token: "t"}
	ctx := daheim.Nur(daheim.Erlaubt(context.Background()), func(e string) bool { return e == "light.kueche" })
	for _, x := range []struct {
		was  map[string]any
		darf bool
	}{
		{map[string]any{"entity_id": "light.kueche"}, true},
		{map[string]any{"entity_id": []string{"light.kueche"}}, true},
		{map[string]any{"entity_id": "light.kueche, light.bad"}, false},
		{map[string]any{"entity_id": "all"}, false},
		{map[string]any{"entity_id": []any{"light.kueche"}}, false},
		{map[string]any{"entity_id": "light.kueche", "area_id": "bad"}, false},
		{map[string]any{"entity_id": "light.kueche", "target": map[string]any{}}, false},
		{map[string]any{"entity_id": "light.kueche", "group_members": []string{"light.bad"}}, false},
		{map[string]any{"entity_id": "light.kueche", "source_player": "light.bad"}, false},
		{nil, false},
	} {
		vorher := len(fake.Calls())
		_, err := c.Call(ctx, "light", "turn_on", x.was)
		if (err == nil) != x.darf || !x.darf && !errors.Is(err, daheim.ErrGrenze) || (len(fake.Calls()) > vorher) != x.darf {
			t.Errorf("%v: %v", x.was, err)
		}
	}
	if _, err := c.Konten(ctx); err != nil { // reading is no act
		t.Error(err)
	}
	if _, _, err := c.Fragen(ctx, ha.Assistent{ID: "x"}, "Mach das Licht aus", ""); !errors.Is(err, daheim.ErrGrenze) {
		t.Errorf("a sentence to the assistant: %v", err)
	}
}
