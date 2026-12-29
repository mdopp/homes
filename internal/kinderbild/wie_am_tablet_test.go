package kinderbild

import (
	"slices"
	"testing"

	"github.com/mdopp/gestaltung"
)

// The Kobo's page is the tablet's (gestaltung ADR 0002 rule 29): the same
// tabs, words and order. The app tests its page against the same list.
func TestWieAmTablet(t *testing.T) {
	d := gestaltung.Displays()
	worte := func(zs []RaumZeile) (out []string) {
		for _, z := range zs {
			out = append(out, z.Text)
		}
		return
	}
	if got := worte(reiterTeile); !slices.Equal(got, d.Reiter) {
		t.Errorf("tabs %q, everywhere else %q", got, d.Reiter)
	}
	auch := slices.DeleteFunc(slices.Clone(d.Menue), func(w string) bool { return !slices.Contains(worte(menueTeile), w) })
	if got := worte(menueTeile); !slices.Equal(got, auch) {
		t.Errorf("menu %q, everywhere else %q", got, d.Menue)
	}
	if wortSender != d.Worte["sender"] || wortDrauf != d.Worte["drauf"] {
		t.Errorf("buttons %q %q, everywhere else %q", wortSender, wortDrauf, d.Worte)
	}
	if want := []string{"uhr", "reiter", "inhalt", "timer"}; !slices.Equal(d.Aufbau, want) {
		t.Fatalf("the order is now %q: draw it, and test it below", d.Aufbau)
	}

	// Wherever one is, the tabs stand in the same line and order; the content is below them, the timers below that.
	r := kueche()
	r.Auswahl = RaumAuswahl{Box: "Küche", Zeilen: []RaumZeile{{ID: "1", Text: "Welle Nord"}}}
	oben := 0
	for _, an := range []string{Hoeren, Termine, Einkauf, Menue} {
		_, felder := Raum(r, an, 0)
		letztes, inhalt, timer := -1, 0, Hoehe
		for _, f := range felder {
			i := slices.IndexFunc(reiterTeile, func(z RaumZeile) bool { return f.Tun == Gehe && f.ID == z.ID })
			switch {
			case i >= 0:
				if oben == 0 {
					oben = f.Wo.Min.Y
				}
				if f.Wo.Min.Y != oben || f.Wo.Min.X <= letztes || oben < 100 {
					t.Errorf("%s: the tab %s moved: %v", an, f.ID, f.Wo)
				}
				letztes = f.Wo.Min.X
			case f.Tun == Weg || f.Tun == Gehe && len(f.ID) > len(Laenger) && f.ID[:len(Laenger)] == Laenger:
				timer = min(timer, f.Wo.Min.Y)
			default:
				inhalt = max(inhalt, f.Wo.Max.Y)
				if f.Wo.Min.Y < oben {
					t.Errorf("%s: %s:%s stands above the tabs", an, f.Tun, f.ID)
				}
			}
		}
		if timer == Hoehe || inhalt > timer {
			t.Errorf("%s: timers from %d, content to %d", an, timer, inhalt)
		}
	}
}
