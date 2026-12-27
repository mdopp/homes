package gast

import (
	"encoding/json"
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
	token, e, err := b.Neu("anna", "  Oma \n Erna ", []string{"Küche", "Küche", " "}, []string{"light.flur"}, Musik{}, now.Add(48*time.Hour))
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
	token, e, err := b.Neu("anna", "", nil, []string{"switch.kaffee"}, Musik{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	now = now.AddDate(2, 0, 0)
	if _, err := b.Zum(token); err != nil {
		t.Fatalf("two years on: %v", err)
	}
	b.Benutzt(e.ID, "")
	b.Benutzt(e.ID, "")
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
		if _, _, err := b.Neu("anna", c.name, c.raeume, c.geraete, Musik{}, c.bis); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
	if _, _, err := b.Neu("anna", strings.Repeat("ä", NameLaenge), []string{"Küche"}, nil, Musik{}, time.Time{}); err != nil {
		t.Errorf("a name of %d characters: %v", NameLaenge, err)
	}
	for range Offen - 1 {
		if _, _, err := b.Neu("anna", "", []string{"Küche"}, nil, Musik{}, time.Time{}); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := b.Neu("anna", "", []string{"Küche"}, nil, Musik{}, time.Time{}); !errors.Is(err, ErrZuViele) {
		t.Fatalf("one more than Offen: %v", err)
	}
	all, _ := b.Alle()
	b.Beenden(all[0].ID) // an ended one makes room
	if _, _, err := b.Neu("anna", "", []string{"Küche"}, nil, Musik{}, time.Time{}); err != nil {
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
		if strings.HasPrefix(s, "lock.") || strings.Contains(s, "alarm") || strings.Contains(s, "set_") && s != "cover.set_cover_position" || strings.HasPrefix(s, "automation.") {
			t.Errorf("Darf holds %s", s)
		}
	}
}

// Zu einer Lampe gehört genau ein Wert: Helligkeit, Weiß oder Farbe, als ganze
// Zahl in ihren Grenzen; zu einem Rollladen eine Höhe; zu allem anderen nichts.
func TestDaten(t *testing.T) {
	for _, c := range []struct {
		do, data string
		want     bool
	}{
		{"light.turn_on", `{}`, true},
		{"light.turn_on", `{"brightness_pct":1}`, true},
		{"light.turn_on", `{"brightness_pct":100}`, true},
		{"light.turn_on", `{"brightness_pct":0}`, false},
		{"light.turn_on", `{"brightness_pct":101}`, false},
		{"light.turn_on", `{"brightness_pct":50.5}`, false},
		{"light.turn_on", `{"brightness_pct":"50"}`, false},
		{"light.turn_on", `{"brightness_pct":null}`, false},
		{"light.turn_on", `{"color_temp_kelvin":2700}`, true},
		{"light.turn_on", `{"color_temp_kelvin":1}`, false},
		{"light.turn_on", `{"rgb_color":[0,128,255]}`, true},
		{"light.turn_on", `{"rgb_color":[0,128]}`, false},
		{"light.turn_on", `{"rgb_color":[0,128,256]}`, false},
		{"light.turn_on", `{"rgb_color":"rot"}`, false},
		{"light.turn_on", `{"brightness_pct":50,"rgb_color":[1,2,3]}`, false},
		{"light.turn_on", `{"entity_id":"light.b"}`, false},
		{"light.turn_off", `{"brightness_pct":50}`, false},
		{"light.turn_off", `{}`, true},
		{"cover.set_cover_position", `{"position":0}`, true},
		{"cover.set_cover_position", `{"position":100}`, true},
		{"cover.set_cover_position", `{"position":-1}`, false},
		{"cover.set_cover_position", `{}`, false},
		{"cover.open_cover", `{"position":5}`, false},
		{"media_player.volume_up", `{"volume_level":1}`, false},
	} {
		var data map[string]any
		if err := json.Unmarshal([]byte(c.data), &data); err != nil {
			t.Fatal(err)
		}
		if got := Daten(c.do, data); got != c.want {
			t.Errorf("%s %s: %v", c.do, c.data, got)
		}
	}
}

// Wer sich anmeldet, steht mit Namen und Zeit in der Einladung. Wer rausfliegt,
// ist sofort draußen und kann mit dem Link nur wieder fragen; ohne das Ja eines
// Admins ist niemand drin; die anderen bleiben, auch nach einem neuen Link.
func TestAnmeldenUndHinaus(t *testing.T) {
	now := time.Date(2026, 12, 26, 18, 0, 0, 0, time.UTC)
	b := buch(t, &now)
	link, e, err := b.Neu("anna", "Fest", []string{"Küche"}, nil, Musik{}, now.Add(48*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "  ", strings.Repeat("ä", NameLaenge+1)} {
		if _, _, err := b.Anmelden(e.ID, name); !errors.Is(err, ErrForm) {
			t.Errorf("the name %q: %v", name, err)
		}
	}
	paul, p, err := b.Anmelden(e.ID, " Paul ")
	if err != nil || p.Name != "Paul" || !p.Seit.Equal(now) {
		t.Fatalf("%+v %v", p, err)
	}
	if _, _, err := b.Gast(paul); !errors.Is(err, ErrWartet) {
		t.Fatalf("in without an admin's yes: %v", err)
	}
	if _, err := b.Herein(e.ID, p.ID); err != nil {
		t.Fatal(err)
	}
	lena, l, _ := b.Anmelden(e.ID, "Lena")
	b.Herein(e.ID, l.ID)
	b.Benutzt(e.ID, p.ID)
	if raw, _ := os.ReadFile(b.Pfad); strings.Contains(string(raw), paul) {
		t.Error("the person's token is in the file")
	}
	if in, who, err := b.Gast(paul); err != nil || in.ID != e.ID || who.Mal != 1 {
		t.Fatalf("%+v %v", who, err)
	}
	if _, err := b.Hinaus(e.ID, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.Gast(paul); !errors.Is(err, ErrRaus) {
		t.Errorf("Paul is still in: %v", err)
	}
	b.Herein(e.ID, p.ID)
	if _, _, err := b.Gast(paul); !errors.Is(err, ErrRaus) {
		t.Errorf("a late yes takes back the no: %v", err)
	}
	peter, _, err := b.Anmelden(e.ID, "Peter")
	if _, _, gErr := b.Gast(peter); err != nil || !errors.Is(gErr, ErrWartet) {
		t.Errorf("under a new name they only ask again: %v %v", err, gErr)
	}
	neu, _, err := b.Neuer(e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Zum(link); !errors.Is(err, ErrWeg) {
		t.Errorf("the old link opens: %v", err)
	}
	if got, err := b.Zum(neu); err != nil || got.ID != e.ID {
		t.Errorf("the new link: %v", err)
	}
	if _, _, err := b.Gast(lena); err != nil {
		t.Errorf("Lena is out: %v", err)
	}
	if _, _, err := b.Gast(paul); !errors.Is(err, ErrWeg) { // sent out, but the new link asks him anew
		t.Errorf("Paul after a new link: %v", err)
	}
	if all, _ := b.Alle(); len(all[0].Leute) != 3 || all[0].Leute[0].Raus.IsZero() {
		t.Errorf("Paul left the list: %+v", all[0].Leute)
	}
	if _, _, err := b.Anmelden(e.ID, "Oma"); err != nil {
		t.Errorf("the new link takes nobody: %v", err)
	}
	for i := 2; i < Fragen; i++ { // Peter and Oma wait
		b.Anmelden(e.ID, "x")
	}
	if _, _, err := b.Anmelden(e.ID, "zu viel"); !errors.Is(err, ErrVoll) {
		t.Errorf("one more than Fragen: %v", err)
	}
	now = now.Add(FragenBis + time.Second)
	if _, _, err := b.Gast(peter); !errors.Is(err, ErrWeg) {
		t.Errorf("a question from yesterday still waits: %v", err)
	}
	now = now.Add(48 * time.Hour)
	if _, _, err := b.Gast(lena); !errors.Is(err, ErrVorbei) {
		t.Errorf("after the end: %v", err)
	}
}
