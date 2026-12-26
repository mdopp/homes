package gast

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func dazuListe(name string, lieder ...string) func([]EigeneListe) ([]EigeneListe, error) {
	return func(ls []EigeneListe) ([]EigeneListe, error) {
		return append(ls, EigeneListe{ID: name, Name: name, Lieder: lieder}), nil
	}
}

// Playlists of a guest are theirs, and go with them: sent out, the invitation
// ended or expired. Who only waits, or names another invitation, keeps none.
func TestEigeneListenGehenMitDemGast(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	b := buch(t, &now)
	rein := func(id, name string) Person {
		t.Helper()
		_, p, err := b.Anmelden(id, name)
		if err != nil {
			t.Fatal(err)
		}
		if err := b.ListenAendern(id, p.ID, dazuListe("zu früh")); !errors.Is(err, ErrWeg) {
			t.Fatalf("one who waits: %v", err)
		}
		if _, err := b.Herein(id, p.ID); err != nil {
			t.Fatal(err)
		}
		if err := b.ListenAendern(id, p.ID, dazuListe("von "+name, "l1")); err != nil {
			t.Fatal(err)
		}
		return p
	}
	hat := func(p Person, will int) {
		t.Helper()
		ls, err := b.Listen(p.ID)
		raw, _ := os.ReadFile(b.listenPfad())
		if err != nil || len(ls) != will || strings.Contains(string(raw), p.ID) != (will > 0) {
			t.Fatalf("%s has %v (%v), want %d; the file:\n%s", p.Name, ls, err, will, raw)
		}
	}
	_, e1, _ := b.Neu("anna", "Fest", []string{"Küche"}, nil, Musik{Alles: true}, now.Add(48*time.Hour))
	_, e2, _ := b.Neu("anna", "Oma", []string{"Küche"}, nil, Musik{Alles: true}, time.Time{})
	paul, mia, oma := rein(e1.ID, "Paul"), rein(e1.ID, "Mia"), rein(e2.ID, "Oma")
	if err := b.ListenAendern(e2.ID, paul.ID, dazuListe("fremd")); !errors.Is(err, ErrWeg) {
		t.Fatalf("another invitation: %v", err)
	}
	hat(paul, 1)
	if _, err := b.Hinaus(e1.ID, paul.ID); err != nil {
		t.Fatal(err)
	}
	hat(paul, 0)
	hat(mia, 1)
	now = now.Add(49 * time.Hour) // over, and nobody did anything
	if err := b.Aufraeumen(); err != nil {
		t.Fatal(err)
	}
	hat(mia, 0)
	hat(oma, 1)
	if _, err := b.Beenden(e2.ID); err != nil {
		t.Fatal(err)
	}
	hat(oma, 0)
}

func TestEigeneListenHabenGrenzen(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	b := buch(t, &now)
	_, e, _ := b.Neu("anna", "Fest", []string{"Küche"}, nil, Musik{Alles: true}, time.Time{})
	_, p, _ := b.Anmelden(e.ID, "Paul")
	b.Herein(e.ID, p.ID)
	for range EigeneZahl - 1 {
		if err := b.ListenAendern(e.ID, p.ID, dazuListe("x")); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.ListenAendern(e.ID, p.ID, dazuListe("lang", make([]string, EigeneLieder+1)...)); !errors.Is(err, ErrListe) {
		t.Errorf("a song too many: %v", err)
	}
	if err := b.ListenAendern(e.ID, p.ID, dazuListe("voll", make([]string, EigeneLieder)...)); err != nil {
		t.Errorf("a full one: %v", err)
	}
	if err := b.ListenAendern(e.ID, p.ID, dazuListe("mehr")); !errors.Is(err, ErrListe) {
		t.Errorf("a list too many: %v", err)
	}
	if ls, _ := b.Listen(p.ID); len(ls) != EigeneZahl {
		t.Errorf("%d kept", len(ls))
	}
}
