package buecher_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/buecher/buecherfake"
)

// Zu welcher Reihe ein Buch gehört, sagt seine metadata.json, sonst der
// Ordner, sonst der Anfang des Titels. Eins allein ist noch keine Reihe; ein
// neuer Band ist von selbst dabei, an seinem Platz.
func TestReihen(t *testing.T) {
	regal := t.TempDir()
	ton := buecherfake.MP3(60, "")
	wort := func(titel, reihe string) []byte { return fmt.Appendf(nil, `{"title":%q,"series":[%q]}`, titel, reihe) }
	lege(t, regal, map[string][]byte{
		"A/Zehn/1.mp3": ton, "A/Zehn/metadata.json": wort("Der Sturm", "Waldbande #10"),
		"A/Zwei/1.mp3": ton, "A/Zwei/metadata.json": wort("Der Fluss", "waldbande #2"),
		"B/Mondkatzen/002 - Hinauf/1.mp3": ton, "B/Mondkatzen/001 - Los/1.mp3": ton,
		"Rakete Rosa ???, Folge 12 - Start/1.mp3": ton, "Rakete Rosa ???, Folge 3 - Ziel/1.mp3": ton,
		"Drachenfreunde - Das Ei/1.mp3": ton, "Drachenfreunde - Der Flug/1.mp3": ton,
		"C/Ganz allein/1.mp3": ton, "C/Ganz allein/metadata.json": wort("Ganz allein", "Einsam #1"),
		"Lange Reise: Teil eins/1.mp3": ton, "D/Zwei Scheiben/CD 1/1.mp3": ton, "D/Zwei Scheiben/CD 2/1.mp3": ton,
	})
	jetzt := time.Now()
	r := buecher.Open(regal, t.TempDir())
	r.Now = func() time.Time { return jetzt }
	sagt := func() (out string) {
		t.Helper()
		bs, err := r.Alle()
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range buecher.Reihen(bs) {
			out += x.Name + ":"
			for _, b := range x.Buecher {
				out += " " + b.Titel
			}
			out += "\n"
		}
		return out
	}
	will := "Drachenfreunde: Drachenfreunde - Das Ei Drachenfreunde - Der Flug\nMondkatzen: Los Hinauf\n" +
		"Rakete Rosa ???: Rakete Rosa ???, Folge 3 - Ziel Rakete Rosa ???, Folge 12 - Start\n"
	if s := sagt(); s != will+"waldbande: Der Fluss Der Sturm\n" && s != will+"Waldbande: Der Fluss Der Sturm\n" {
		t.Errorf("%s", s)
	}
	bs, _ := r.Alle()
	id := ""
	for _, x := range buecher.Reihen(bs) {
		if len(x.Buecher) == 2 && x.Buecher[0].Titel == "Der Fluss" {
			id = x.ID
		}
	}
	lege(t, regal, map[string][]byte{"A/Drei/1.mp3": ton, "A/Drei/metadata.json": wort("Die Höhle", "Waldbande  #3")})
	jetzt = jetzt.Add(time.Minute)
	if x, err := r.Reihe(id); err != nil || len(x.Buecher) != 3 || x.Buecher[1].Titel != "Die Höhle" {
		t.Errorf("the new volume: %+v %v", x, err)
	}
	if _, err := r.Reihe("x"); err != buecher.ErrKeinBuch {
		t.Errorf("no series: %v", err)
	}
}
