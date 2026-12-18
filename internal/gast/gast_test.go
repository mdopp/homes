package gast

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
)

func buch(t *testing.T, now *time.Time) *Buch {
	t.Helper()
	b := Oeffnen(t.TempDir())
	b.Now = func() time.Time { return *now }
	return b
}

// Ein Admin lädt Oma ein: der Link öffnet ihre Einladung, die Datei hält
// nur den Hash, nie den Link; beendet oder abgelaufen sagt der Link
// „vorbei“, ein fremder „gibt es nicht“.
func TestEinladungLebtUndEndet(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	b := buch(t, &now)
	token, e, err := b.Neu("anna", "  Oma \n Erna ", []string{"Küche", "Küche", " "}, []string{"light.flur"}, now.Add(48*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 43 || e.Name != "Oma Erna" || len(e.Raeume) != 1 || e.Von != "anna" || len(e.ID) != 16 {
		t.Fatalf("token %q, %+v", token, e)
	}
	raw, _ := os.ReadFile(b.Pfad)
	if strings.Contains(string(raw), token) || !strings.Contains(string(raw), e.Hash) {
		t.Fatalf("the file holds the token or lacks its hash:\n%s", raw)
	}
	if got, err := b.Zum(token); err != nil || got.ID != e.ID {
		t.Fatalf("Zum: %+v %v", got, err)
	}
	if _, err := b.Zum(token[:42] + "x"); !errors.Is(err, ErrWeg) {
		t.Fatalf("another token: %v", err)
	}
	if _, err := b.Zum("kurz"); !errors.Is(err, ErrWeg) {
		t.Fatalf("a short one: %v", err)
	}
	now = now.Add(48 * time.Hour) // the end itself: over
	if _, err := b.Zum(token); !errors.Is(err, ErrVorbei) {
		t.Fatalf("expired: %v", err)
	}
	now = now.Add(-time.Hour)
	if _, err := b.Beenden(e.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Zum(token); !errors.Is(err, ErrVorbei) {
		t.Fatalf("ended: %v", err)
	}
	if _, err := b.Beenden("0000000000000000"); !errors.Is(err, ErrWeg) {
		t.Fatalf("ending none: %v", err)
	}
	now = now.Add(Aufheben + time.Minute) // a month after its end it is gone from the list and the file
	if all, _ := b.Alle(); len(all) != 0 {
		t.Fatalf("still listed: %+v", all)
	}
	if _, err := b.Zum(token); !errors.Is(err, ErrWeg) {
		t.Fatalf("dropped: %v", err)
	}
}

// Ohne Ende gilt sie, bis jemand sie beendet; benutzt zählt sie mit.
func TestOhneEndeUndGezaehlt(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	b := buch(t, &now)
	token, e, err := b.Neu("anna", "", nil, []string{"switch.kaffee"}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	now = now.AddDate(2, 0, 0)
	if _, err := b.Zum(token); err != nil {
		t.Fatalf("two years on: %v", err)
	}
	b.Benutzt(e.ID)
	b.Benutzt(e.ID)
	got, _ := b.Zum(token)
	if got.Mal != 2 || !got.Zuletzt.Equal(now) {
		t.Fatalf("counted %d, last %v", got.Mal, got.Zuletzt)
	}
}

// Was nicht passt, wird nicht angelegt: nichts gewählt, ein Ende in der
// Vergangenheit, ein zu langer Name, eine Geräte-ID, die keine ist, mehr
// als Offen offene Einladungen.
func TestNeuLehntAb(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	b := buch(t, &now)
	for _, c := range []struct {
		name            string
		raeume, geraete []string
		bis             time.Time
		want            error
	}{
		{"leer", nil, []string{" "}, time.Time{}, ErrLeer},
		{"vorbei", []string{"Küche"}, nil, now, ErrForm},
		{strings.Repeat("ä", NameLaenge+1), []string{"Küche"}, nil, time.Time{}, ErrForm},
		{"id", nil, []string{"light.flur; drop"}, time.Time{}, ErrForm},
	} {
		if _, _, err := b.Neu("anna", c.name, c.raeume, c.geraete, c.bis); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
	if _, _, err := b.Neu("anna", strings.Repeat("ä", NameLaenge), []string{"Küche"}, nil, time.Time{}); err != nil {
		t.Errorf("a name of %d characters: %v", NameLaenge, err)
	}
	for range Offen - 1 {
		if _, _, err := b.Neu("anna", "", []string{"Küche"}, nil, time.Time{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := b.Neu("anna", "", []string{"Küche"}, nil, time.Time{}); !errors.Is(err, ErrZuViele) {
		t.Fatalf("one more than Offen: %v", err)
	}
	all, _ := b.Alle()
	b.Beenden(all[0].ID) // an ended one makes room
	if _, _, err := b.Neu("anna", "", []string{"Küche"}, nil, time.Time{}); err != nil {
		t.Fatalf("after one ended: %v", err)
	}
}

// Ein Gast darf schalten, was die Einladung nennt, selbst oder über
// seinen Raum; ein Ding ohne Raum nur selbst.
func TestErlaubt(t *testing.T) {
	e := Einladung{Raeume: []string{"Küche"}, Geraete: []string{"light.flur"}}
	for _, c := range []struct {
		id, raum string
		want     bool
	}{{"light.flur", "", true}, {"light.flur", "Bad", true}, {"switch.kaffee", "Küche", true}, {"light.bad", "Bad", false}, {"light.x", "", false}} {
		if got := e.Erlaubt(c.id, c.raum); got != c.want {
			t.Errorf("%s in %q: %v", c.id, c.raum, got)
		}
	}
}

// Für einen Gast taugen Lampen, Schalter, Spieler und Rollläden mit
// bekannter Art; ein Tor, eine Tür, ein Rollladen ohne Art, ein Schloss,
// eine Alarmanlage, eine Kamera, eine Automation, ein Sauger nie.
func TestGeeignet(t *testing.T) {
	for id, want := range map[string]bool{"light.a": true, "switch.a": true, "media_player.a": true, "lock.a": false, "alarm_control_panel.a": false,
		"camera.a": false, "automation.a": false, "vacuum.a": false, "climate.a": false, "button.a": false, "select.a": false} {
		if got := Geeignet(ha.State{EntityID: id}); got != want {
			t.Errorf("%s: %v", id, got)
		}
	}
	for dc, want := range map[string]bool{"shutter": true, "blind": true, "garage": false, "door": false, "gate": false, "": false} {
		if got := Geeignet(ha.State{EntityID: "cover.a", Attributes: map[string]any{"device_class": dc}}); got != want {
			t.Errorf("cover %q: %v", dc, got)
		}
	}
	for s := range Darf { // what a guest may ask is no lock's, no alarm's, no setting
		if strings.HasPrefix(s, "lock.") || strings.Contains(s, "alarm") || strings.Contains(s, "set_") || strings.HasPrefix(s, "automation.") {
			t.Errorf("Darf holds %s", s)
		}
	}
}
