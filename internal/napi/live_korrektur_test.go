package napi

import (
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
)

// Field bug 2026-11-29: a correction of one's own contacts taken on the page
// waited for the nightly backup. Now it is one korrektur frame {"id"} on the
// streams of the person's devices, and only theirs: not another person's,
// not an admin's who is not the owner, not a device of nobody. Discarded, a
// house contact's, or the phone's own report: no frame.
func TestATakenCorrectionIsAFrameToThePersonsPhonesOnly(t *testing.T) {
	store := &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	people := map[string]string{"anna1": "anna", "anna2": "anna", "ben1": "ben", "admin1": "admin"}
	h := Handler(Config{Validate: StaticValidator([]string{"anna1", "anna2", "ben1", "admin1", "nobody1"}), Antworten: store,
		Whoami: func(b string) (string, bool) { p, ok := people[b]; return p, ok }})
	srv := httptest.NewServer(h)
	defer srv.Close()
	streams := map[string]<-chan string{}
	for _, dev := range []string{"anna1", "anna2", "ben1", "admin1", "nobody1"} {
		resp, lines := stream(t, srv.URL, dev)
		defer resp.Body.Close()
		streams[dev] = lines
	}
	time.Sleep(50 * time.Millisecond) // every stream has joined
	frames := func(dev string) []string {
		var out []string
		deadline := time.After(150 * time.Millisecond)
		for {
			select {
			case l := <-streams[dev]:
				if l != "" && l[0] != ':' {
					out = append(out, l)
				}
			case <-deadline:
				return out
			}
		}
	}
	vorher := kontaktantwort.Felder{Vorname: "Oma", Nachname: "Hilde", Teile: &namen.Name{Vorname: "Oma", Nachname: "Hilde", Anzeige: "Oma Hilde"}} // a card's name 1:1
	nachher := kontaktantwort.Felder{Vorname: "Oma", Nachname: "Hilde-Maria"}
	decide := func(wer, buch string, nimm []int) kontaktantwort.Frage {
		token, f, err := store.Neu(wer, "", buch, "k1", vorher)
		if err != nil {
			t.Fatal(err)
		}
		store.Beantworten(token, kontaktantwort.Antwort{Aenderungen: kontaktantwort.Vergleich(vorher, nachher)})
		got, _ := store.Eine(f.ID, wer)
		done, err := store.Entscheiden(f.ID, wer, kontaktantwort.Stand(got, false, nimm))
		if err != nil {
			t.Fatal(err)
		}
		return done
	}
	f := decide("anna", kontaktantwort.Privat, []int{0})
	want := []string{"event: korrektur", `data: {"id":"` + f.ID + `"}`}
	for _, dev := range []string{"anna1", "anna2"} {
		if got := frames(dev); len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
			t.Errorf("%s: %q", dev, got)
		}
	}
	for _, dev := range []string{"ben1", "admin1", "nobody1"} {
		if got := frames(dev); len(got) != 0 {
			t.Errorf("%s hears anna's correction: %q", dev, got)
		}
	}
	decide("anna", kontaktantwort.Privat, nil)        // discarded: nothing waits
	decide("anna", kontaktantwort.Haushalt, []int{0}) // the house's: Homes writes it itself
	store.VomHandy(f.ID, "anna", []int{0}, nil)       // the phone's own report
	if got := frames("anna1"); len(got) != 0 {
		t.Errorf("a frame for nothing waiting: %q", got)
	}
}
