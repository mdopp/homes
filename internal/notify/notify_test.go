package notify_test

import (
	"context"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/notify"
	"github.com/mdopp/homes/internal/notify/notifyfake"
)

// laib#1360: Homes tells a person through bote-notify itself, with its own
// key. Every way it does not go out is one German sentence, and nothing is
// sent that bote-notify would cut or that the person could not read.
func TestTellDirekt(t *testing.T) {
	f := notifyfake.New("richtig")
	t.Cleanup(f.Close)
	f.People = []string{"anna", "mama"}
	ctx := context.Background()
	c := &notify.Client{URL: f.URL(), Key: "richtig"}

	if err := c.Tell(ctx, "anna", "Neue Folge\x1b[2J\x00: Lage\tder Nation\n"); err != nil {
		t.Fatal(err)
	}
	if got := f.Sent(); len(got) != 1 || got[0] != "anna: Neue Folge[2J: Lage\tder Nation" {
		t.Errorf("sent %q", got)
	}
	for _, tc := range []struct {
		name string
		c    *notify.Client
		who  string
		text string
		want string
	}{
		{"no key", &notify.Client{URL: f.URL()}, "anna", "x", "Auf dieser Box ist kein Bote, der Nachrichten zustellt; nichts wurde verschickt."},
		{"no client", nil, "anna", "x", "Auf dieser Box ist kein Bote, der Nachrichten zustellt; nichts wurde verschickt."},
		{"wrong key", &notify.Client{URL: f.URL(), Key: "falsch"}, "anna", "x", "Der Bote nimmt Homes' Schlüssel nicht an; die Nachricht an anna ist nicht verschickt."},
		{"unknown person", c, "ben", "x", "ben steht nicht mit einem Kanal in box.yml people; nichts wurde verschickt."},
		{"no login", c, "Anna Beispiel", "x", `"Anna Beispiel" ist kein Name aus box.yml people; nichts wurde verschickt.`},
		{"a number", c, "+4915112345678", "x", `"+4915112345678" ist kein Name aus box.yml people; nichts wurde verschickt.`},
		{"empty", c, "anna", " \x07 ", "Die Nachricht ist leer; nichts wurde verschickt."},
		{"too long", c, "anna", strings.Repeat("ä", notify.MaxText+1), "Die Nachricht hat mehr als 1000 Zeichen; nichts wurde verschickt."},
		{"down", &notify.Client{URL: "http://127.0.0.1:1", Key: "richtig"}, "anna", "x", "Der Bote antwortet nicht; die Nachricht an anna ist nicht verschickt."},
	} {
		if err := tc.c.Tell(ctx, tc.who, tc.text); err == nil || err.Error() != tc.want {
			t.Errorf("%s: %v, want %q", tc.name, err, tc.want)
		}
	}
	if got := f.Sent(); len(got) != 1 {
		t.Errorf("a refused message went out: %q", got)
	}
	if err := c.Tell(ctx, "anna", strings.Repeat("ä", notify.MaxText)); err != nil {
		t.Errorf("exactly %d characters: %v", notify.MaxText, err)
	}
	f.Status = 429
	if err := c.Tell(ctx, "anna", "x"); err == nil || err.Error() != "Zu viele Nachrichten in dieser Minute; später noch einmal." {
		t.Errorf("rate limit: %v", err)
	}
	f.Status = 502
	if err := c.Tell(ctx, "mama", "x"); err == nil || err.Error() != "Kein Kanal von mama hat die Nachricht angenommen." {
		t.Errorf("no channel: %v", err)
	}
	f.Status = 500
	if err := c.Tell(ctx, "mama", "x"); err == nil || err.Error() != "Der Bote lehnt ab (HTTP 500); die Nachricht an mama ist nicht verschickt." {
		t.Errorf("other: %v", err)
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("HOMES_NOTIFY_URL", "http://host.containers.internal:8645/")
	t.Setenv("HOMES_NOTIFY_KEY", "")
	if notify.FromEnv() != nil {
		t.Error("no key: no client")
	}
	t.Setenv("HOMES_NOTIFY_KEY", "k")
	if c := notify.FromEnv(); c == nil || c.URL != "http://host.containers.internal:8645" {
		t.Errorf("%+v", c)
	}
	t.Setenv("HOMES_NOTIFY_URL", "host:8645")
	if notify.FromEnv() != nil {
		t.Error("no http(s) address: no client")
	}
}
