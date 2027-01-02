package kinder

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestAChildStaysAChildUntilAnAdminSaysOtherwise(t *testing.T) {
	dir := t.TempDir()
	b := In(dir)
	if _, kind, err := b.Wer("mia"); kind || err != nil {
		t.Fatal("nobody said so:", kind, err)
	}
	if err := b.Setzen("Mia", true, []string{"Kinderzimmer", "Bad", "Bad"}); err != nil {
		t.Fatal(err)
	}
	for _, x := range []*Buch{b, In(dir)} {
		r, kind, err := x.Wer("MIA")
		if !kind || err != nil || !slices.Equal(r, []string{"Bad", "Kinderzimmer"}) {
			t.Error(r, kind, err)
		}
	}
	if err := b.Setzen("mia", true, nil); err != nil {
		t.Fatal(err)
	}
	if r, kind, _ := In(dir).Wer("mia"); !kind || len(r) != 0 {
		t.Error("without a room still a child:", r, kind)
	}
	if err := b.Setzen("mia", false, nil); err != nil {
		t.Fatal(err)
	}
	if _, kind, _ := In(dir).Wer("mia"); kind {
		t.Error("still a child")
	}
}

func TestAListThatCannotBeReadSaysSoAndIsNotOverwritten(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "kinder.json")
	os.WriteFile(p, []byte("{"), 0o600)
	b := In(dir)
	if _, _, err := b.Wer("anna"); err == nil {
		t.Error("a broken list is taken for an empty one")
	}
	if b.Setzen("anna", false, nil) == nil {
		t.Error("written over")
	}
	if got, _ := os.ReadFile(p); string(got) != "{" {
		t.Errorf("%s", got)
	}
}
