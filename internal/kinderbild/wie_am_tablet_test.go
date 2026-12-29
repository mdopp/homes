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
	if wortDrauf != d.Worte["drauf"] || wortWeg != d.Worte["weg"] {
		t.Errorf("buttons %q %q, everywhere else %q", wortDrauf, wortWeg, d.Worte)
	}

	if want := []string{"uhr", "reiter", "inhalt", "jetzt"}; !slices.Equal(d.Aufbau, want) {
		t.Fatalf("the order is now %q: draw it, and test it below", d.Aufbau)
	}

	// Wherever one is, the tabs stand in the same line and order, the content below them, and at the bottom the one thing that counts.
	r := kueche()
	r.Musik = &RaumMusik{Titel: "Mondlied", Spielt: true}
	r.Dinge = []RaumDing{{ID: "l", Name: "Decke"}}
	r.Auswahl = RaumAuswahl{Box: "Küche", Zeilen: []RaumZeile{{ID: "1", Text: "Welle Nord"}}}
	still := r
	still.Timer = nil
	ruhig := still
	ruhig.Musik = nil
	var folge []string
	for _, x := range []RaumBild{r, still, ruhig} {
		folge = append(folge, jetztArt(x, Termine))
	}
	if !slices.Equal(folge, append(slices.Clone(d.Jetzt), "")) {
		t.Errorf("at the bottom %q, everywhere else %q", folge, d.Jetzt)
	}
	oben, jetzt := 0, 0
	for _, an := range []string{Hoeren, Termine, Einkauf, Zimmer, Menue} {
		_, felder := Raum(r, an, 0)
		letztes, inhalt, unten := -1, 0, Hoehe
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
			case f.Wo.Max.Y == Hoehe:
				unten = min(unten, f.Wo.Min.Y)
			default:
				inhalt = max(inhalt, f.Wo.Max.Y)
				if f.Wo.Min.Y < oben && f.ID != Wetter { // the weather stands in the head
					t.Errorf("%s: %s:%s stands above the tabs", an, f.Tun, f.ID)
				}
			}
		}
		if f, ok := Wo(felder, 540, 80); r.Draussen != "" && (!ok || f.Tun != Gehe || f.ID != Wetter) { // the cloud and the degrees
			t.Errorf("%s: a finger on the weather: %+v", an, f)
		}
		if jetzt == 0 {
			jetzt = unten
		}
		if unten == Hoehe || inhalt > unten || unten != jetzt {
			t.Errorf("%s: the timer from %d, elsewhere %d, content to %d", an, unten, jetzt, inhalt)
		}
	}
}
