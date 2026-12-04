package assistent

import "testing"

func TestNameDefaultsToHomes(t *testing.T) {
	t.Cleanup(func() { Set("", "") })
	if Name() != "Homes" {
		t.Fatalf("unset: %q", Name())
	}
	Set("  Ada ", "")
	if Name() != "Ada" {
		t.Fatalf("set: %q", Name())
	}
	Set(" ", "")
	if Name() != "Homes" {
		t.Fatalf("blank: %q", Name())
	}
}

// laib ADR 0030 (2026-12-04): the wake word is a box setting, HOMES_WAKEWORD;
// „Okay Nabu“ without it.
func TestWakeDefaultsToOkayNabu(t *testing.T) {
	t.Cleanup(func() { Set("", "") })
	if Wake() != "Okay Nabu" {
		t.Fatalf("unset: %q", Wake())
	}
	Set("", " Hey Jarvis ")
	if Wake() != "Hey Jarvis" {
		t.Fatalf("set: %q", Wake())
	}
	Set("", "")
	if Wake() != "Okay Nabu" {
		t.Fatalf("blank: %q", Wake())
	}
}
