package pages

import "testing"

// TestStartSpeaksTheClientsLanguage (owner 2026-11-18): Start
// in the browser's language, by Accept-Language and its weights; one Homes
// does not speak is German. A word not translated stays German.
func TestStartSpeaksTheClientsLanguage(t *testing.T) {
	named(t, "Ada")
	type want struct{ has, hasNot []string }
	german := want{[]string{"<html lang=de>", "<p class=claim>Deinem Zuhause geht es gut.</p>", "<h2 id=karte-deine-geraete>Deine Geräte</h2>", "Anna und Ben da",
		"<h2 id=karte-bereiche>Alles auf einen Blick</h2>", "<span class=name>Kalender</span>", "Angemeldet als", ">Abmelden</a>"},
		[]string{"Your home", "Ta maison"}}
	english := want{[]string{"<html lang=en>", "<p class=claim>Your home is doing fine.</p>", "<h2 id=karte-deine-geraete>Your devices</h2>", "Anna and Ben home",
		">Everything at a glance</h2>", "<span class=name>Calendar</span>", "Signed in as", ">Sign out</a>", ">All →</a>", "Tap to switch"},
		[]string{"lang=de", "Deinem Zuhause", "Alles auf einen Blick", "Abmelden"}}
	french := want{[]string{"<html lang=fr>", "<p class=claim>Ta maison va bien.</p>", "<span class=name>Calendrier</span>", ">Se déconnecter</a>"},
		[]string{"lang=de", "Deinem Zuhause", "Your home"}}
	spanish := want{[]string{"<html lang=es>", "<p class=claim>Tu hogar está bien.</p>", ">Todo de un vistazo</h2>"}, []string{"lang=de", "Your home"}}
	for accept, w := range map[string]want{
		"":                           german,
		"en-US,en;q=0.9":             english,
		"fr":                         french,
		"ja":                         german,
		"ja,fr;q=0.5,en;q=0.8":       english, // the weights, not the order
		"de;q=0.4,es;q=0.6,en;q=0.5": spanish,
		"de-DE,de;q=0.9,en;q=0.8":    german,
	} {
		cfg := familyEvening(t)
		cfg.Module = kalenderModule(t)
		code, body := startPageIn(t, cfg, "anna", "family", accept)
		if code != 200 {
			t.Fatalf("%q: status %d", accept, code)
		}
		mustContain(t, body, w.has...)
		mustNotContain(t, body, w.hasNot...)
		if t.Failed() {
			t.Fatalf("Accept-Language %q", accept)
		}
	}
}
