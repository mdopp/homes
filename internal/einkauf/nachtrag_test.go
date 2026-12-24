package einkauf

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
)

// The app sends a change until it has an answer: each is done once, also
// when a line it made is gone since, and also over a restart of Homes.
func TestNachtragenDoesEachChangeOnce(t *testing.T) {
	ctx := context.Background()
	l, _, told := list(t)
	dir := t.TempDir()
	l.Merken(dir)
	tun := func(l *Liste, a Aenderung) {
		t.Helper()
		if a.Liste == "" {
			a.Liste = "einkauf"
		}
		if err := l.Nachtragen(ctx, "anna", a); err != nil {
			t.Fatalf("%+v: %v", a, err)
		}
	}
	soll := func(want string) {
		t.Helper()
		if got := strings.Join(lines(t, l), "|"); got != want {
			t.Errorf("list = %q, want %q", got, want)
		}
	}
	milch := Aenderung{ID: "op-milch-1", Was: Dazu, Zeile: "zeile-milch", Text: "  Milch \n"}
	tun(l, milch)
	tun(l, milch)
	soll("Milch")
	tun(l, Aenderung{ID: "op-milch-2", Was: Haken, Zeile: "zeile-milch"})
	soll("✓ Milch")
	tun(l, Aenderung{ID: "op-ben-01", Was: Offen, Zeile: "zeile-milch"})  // another phone: the last to reach Homes holds
	tun(l, Aenderung{ID: "op-milch-2", Was: Haken, Zeile: "zeile-milch"}) // sent again: done before, not ticked again
	soll("Milch")
	tun(l, Aenderung{ID: "op-ben-02", Was: Weg, Zeile: "zeile-milch"})
	soll("")
	tun(l, Aenderung{ID: "op-milch-3", Was: Haken, Zeile: "zeile-milch"}) // a tick on a deleted line: it stays gone
	tun(l, Aenderung{ID: "op-ben-03", Was: Weg, Zeile: "zeile-milch"})
	tun(l, milch)
	soll("")
	// taken back on the phone: the same line again, as it was
	tun(l, Aenderung{ID: "op-milch-4", Was: Dazu, Zeile: "zeile-milch", Text: "Milch", Herkunft: "Kuchen"})
	soll("Milch [Kuchen]")
	tun(l, Aenderung{ID: "op-milch-5", Was: Weg, Zeile: "zeile-milch"})
	neu := Open(l.DAV) // Homes restarted
	neu.Merken(dir)
	tun(neu, milch)
	soll("")
	if *told == 0 {
		t.Error("the open pages were not told")
	}

	// Homes stopped between the line and its note of it: the UID is the phone's, so it is one line
	brot := Aenderung{ID: "op-brot-1", Was: Dazu, Zeile: "zeile-brot", Text: "Brot"}
	tun(l, brot)
	tun(Open(l.DAV), brot)
	soll("Brot")
}

// What never can be done is refused for good; what only failed now is not.
func TestNachtragenRefuses(t *testing.T) {
	ctx := context.Background()
	l, dav, _ := list(t)
	if _, err := l.DAV.MakeList(ctx, "anna", "geschenke", "Geschenke"); err != nil {
		t.Fatal(err)
	}
	a := Aenderung{ID: "op-000001", Liste: "anna/liste-geschenke", Was: Dazu, Zeile: "zeile-0001", Text: "Buch"}
	if err := l.Nachtragen(ctx, "ben", a); err != ErrListeWeg {
		t.Errorf("another person's list: %v", err)
	}
	if err := l.Nachtragen(ctx, "anna", a); err != nil {
		t.Errorf("her own: %v", err)
	}
	for name, x := range map[string]Aenderung{
		"no name":      {Liste: "einkauf", Was: Haken, Zeile: "zeile-0001"},
		"no such verb": {ID: "op-000002", Liste: "einkauf", Was: "alles", Zeile: "zeile-0001"},
		"no text":      {ID: "op-000003", Liste: "einkauf", Was: Dazu, Zeile: "zeile-0002", Text: " "},
		"too long":     {ID: "op-000004", Liste: "einkauf", Was: Dazu, Zeile: "zeile-0002", Text: strings.Repeat("a", TextMax+1)},
		"a path":       {ID: "op-000005", Liste: "einkauf", Was: Dazu, Zeile: "../../anna/x", Text: "Brot"},
	} {
		if err := l.Nachtragen(ctx, "anna", x); err != ErrUnklar {
			t.Errorf("%s: %v", name, err)
		}
	}
	weg := Aenderung{ID: "op-000006", Liste: "liste-weg", Was: Dazu, Zeile: "zeile-0003", Text: "Nägel"}
	if err := l.Nachtragen(ctx, "anna", weg); err != ErrListeWeg {
		t.Errorf("a list deleted since: %v", err)
	}
	// a phone app changed the line in between: read again, then ticked
	dav.RaceOnPut = "/anna/liste-geschenke/zeile-0001.ics"
	if err := l.Nachtragen(ctx, "anna", Aenderung{ID: "op-000007", Liste: a.Liste, Was: Haken, Zeile: a.Zeile}); err != nil {
		t.Errorf("raced: %v", err)
	}
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadGateway) }))
	defer down.Close()
	still := Open(&caldav.Client{URL: down.URL, User: "homes", Password: "pw"})
	err := still.Nachtragen(ctx, "anna", Aenderung{ID: "op-000008", Liste: "einkauf", Was: Dazu, Zeile: "zeile-0004", Text: "Brot"})
	if err == nil || errors.Is(err, ErrListeWeg) || errors.Is(err, ErrUnklar) || still.getan.schon("op-000008") {
		t.Errorf("Radicale away is not for good: %v", err)
	}
}
