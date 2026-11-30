package namen

import "testing"

func TestPlain(t *testing.T) {
	if got := Plain("Ärzte & Co."); got != "arzteundco" {
		t.Errorf("%q", got)
	}
}

// TestSichtbar: what changes how a name shows without showing goes; letters, accents, emoji and
// the newline stay.
func TestSichtbar(t *testing.T) {
	c := func(r rune) string { return string(r) }
	for in, want := range map[string]string{
		"Anna" + c(0x202e) + "egleB":                     "AnnaegleB",
		"An" + c(0x200b) + "na":                          "Anna",
		c(0xfeff) + "Anna" + c(0x2066) + "x" + c(0x2069): "Annax",
		"Ma" + c(0xad) + "rie":                           "Marie",
		"a" + c(0x2028) + "b" + c(0x2029) + "c":          "a b c",
		"x" + c(0x85) + "y" + c(0x9b) + "z":              "xyz",
		"Zoë 😀\nO'Brien\t":                               "Zoë 😀\nO'Brien\t",
	} {
		if got := Sichtbar(in); got != want {
			t.Errorf("Sichtbar(%q) = %q, want %q", in, got, want)
		}
	}
}

// Field bug 2026-11-30: a name typed on one phone composed, on another decomposed, is one name.
func TestNFCUndForm(t *testing.T) {
	for in, want := range map[string]string{
		"Bjo\u0308rn":                     "Björn",
		"Mu\u0308ller-Lu\u0308denscheidt": "Müller-Lüdenscheidt",
		"Franc\u0327ois":                  "François",
		"Dvor\u030ca\u0301k":              "Dvořák",
		"Björn":                           "Björn",
		"q\u0308":                         "q\u0308", // no composite: as it was
		"\u0308a":                         "\u0308a",
	} {
		if got := NFC(in); got != want {
			t.Errorf("NFC(%q) = %q, want %q", in, got, want)
		}
	}
	if Form("  Anna   Lena ") != "Anna Lena" || Form("Bjo\u0308rn  W") != "Björn W" {
		t.Error("Form")
	}
}
