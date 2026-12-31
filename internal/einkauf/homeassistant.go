package einkauf

import (
	"context"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
)

// errNurEine is what a list of Home Assistant cannot do for Homes.
var errNurEine = protokoll.Errorf("Eigene Listen legst du in Home Assistant an.")

// ausHA is one list of Home Assistant as the household's shopping list: the
// house has it already, so Homes keeps none of its own.
type ausHA struct {
	ha     *ha.Client
	entity func() string // "": the first there is
}

// AusHA is the household's shopping list in Home Assistant.
func AusHA(c *ha.Client, entity func() string) *Liste { return Open(&ausHA{c, entity}) }

func (a *ausHA) welche(ctx context.Context) (string, error) {
	if e := a.entity(); e != "" {
		return e, nil
	}
	ls, err := a.ha.Listen(ctx)
	if err != nil {
		return "", err
	}
	if len(ls) == 0 {
		return "", protokoll.Errorf("einkauf: Home Assistant has no list")
	}
	return ls[0], nil
}

func (a *ausHA) tun(ctx context.Context, was string, mit map[string]any) error {
	e, err := a.welche(ctx)
	if err != nil {
		return err
	}
	mit["entity_id"] = e
	_, err = a.ha.Call(nurListe(ctx), "todo", was, mit)
	return err
}

// nurListe is for the to-do lists' own services and nothing else: a line
// switches nothing in the house, so whoever Homes let in may read and write
// it from anywhere, in the shop above all, as with a list in Radicale.
func nurListe(ctx context.Context) context.Context { return daheim.Erlaubt(ctx) }

func (a *ausHA) ListItems(ctx context.Context, _ caldav.ListRef) ([]caldav.Item, error) {
	e, err := a.welche(ctx)
	if err != nil {
		return nil, err
	}
	ps, err := a.ha.Liste(nurListe(ctx), e)
	var offen, fertig []caldav.Item
	for _, p := range ps {
		it := caldav.Item{UID: p.UID, Summary: p.Text, Done: p.Status == "completed"}
		if it.Done {
			fertig = append(fertig, it)
		} else {
			offen = append(offen, it)
		}
	}
	return append(offen, fertig...), err
}

func (a *ausHA) AddItem(ctx context.Context, _ caldav.ListRef, summary, _ string) (string, error) {
	return "", a.tun(ctx, "add_item", map[string]any{"item": summary})
}

func (a *ausHA) AddItemAs(ctx context.Context, r caldav.ListRef, _, summary, herkunft string) error {
	_, err := a.AddItem(ctx, r, summary, herkunft)
	return err
}

func (a *ausHA) UpdateItem(ctx context.Context, it caldav.Item) error {
	status := "needs_action"
	if it.Done {
		status = "completed"
	}
	return a.tun(ctx, "update_item", map[string]any{"item": it.UID, "rename": it.Summary, "status": status})
}

func (a *ausHA) DeleteItem(ctx context.Context, it caldav.Item) error {
	return a.tun(ctx, "remove_item", map[string]any{"item": it.UID})
}

func (a *ausHA) Lists(context.Context, string) ([]caldav.List, error) {
	return []caldav.List{{Ref: caldav.Einkauf, Name: Name}}, nil
}

func (a *ausHA) EnsureList(context.Context, caldav.ListRef, string) error { return nil }

func (a *ausHA) MakeList(context.Context, string, string, string) (caldav.ListRef, error) {
	return caldav.ListRef{}, errNurEine
}

func (a *ausHA) DeleteList(context.Context, caldav.ListRef) error { return errNurEine }

func (a *ausHA) ListAbzug(context.Context, caldav.ListRef) (caldav.Abzug, error) {
	return caldav.Abzug{}, errNurEine
}

func (a *ausHA) ListZurueck(context.Context, caldav.ListRef, caldav.Abzug) error { return errNurEine }
