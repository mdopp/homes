package pages

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/listenbrainz"
	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/musicbrainz"
)

type mixFake struct{ err error }

func (f *mixFake) Gehoert(_ context.Context, person, _ string, _ int) (ls []jellyfin.Lied, _ error) {
	if person == "carla" {
		return nil, jellyfin.ErrNoUser
	}
	for i := 0; person == "anna" && i < 30; i++ {
		ls = append(ls, jellyfin.Lied{ID: fmt.Sprint(i), Titel: fmt.Sprintf("Lied <%d>", i), Kuenstler: fmt.Sprintf("Band %d", i), Mal: 4, Zuletzt: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)})
	}
	return ls, f.err
}
func (f *mixFake) LiederVon(context.Context, string, string, string, int) ([]jellyfin.Lied, error) {
	return nil, nil
}
func (f *mixFake) AlleKuenstler(context.Context, string) ([]jellyfin.Kuenstler, error) {
	return []jellyfin.Kuenstler{{ID: "1", Name: "Band <1>"}, {ID: "2", Name: "Band 2"}}, f.err
}
func (f *mixFake) Aehnlich(context.Context, string) ([]listenbrainz.Band, error) {
	return []listenbrainz.Band{{MBID: "n", Name: "Nah dran", Naehe: 1}}, nil
}
func (f *mixFake) Band(_ context.Context, name string) (string, string, error) {
	if name == "Gibtsnicht" {
		return "", "", musicbrainz.ErrNichts
	}
	return name, "x", nil
}
func (f *mixFake) Fuellen(context.Context, string, string, string, []string) (string, error) {
	return "p", nil
}

// Owner 2026-12-25, „Musik für dich“: nothing is made before the person
// asks; then their mix with when it is new, renewed or switched off here;
// each person their own; too little heard, no account and a silent
// Jellyfin each one plain line, the last mix kept.
func TestMusikMixPage(t *testing.T) {
	now := startNow(t)
	f := &mixFake{}
	svc := mix.Open(f, func(context.Context) ([]string, error) { return []string{"m"}, nil }, f, f, t.TempDir(), berlin(t))
	svc.Now = func() time.Time { return now }
	cfg := StartConfig{Mix: svc, Loc: berlin(t), Now: svc.Now, Module: modulListe(t, "gesehen")}
	h := MusikMix(cfg)
	tun := func(person, was string) string {
		return post(t, h, MixPath, url.Values{"tun": {was}}, person, nil).Body.String()
	}

	_, body, _ := familyPage(t, MusikMix, cfg, "GET", MixPath, "family")
	mustContain(t, body, "<h1>Was magst du?</h1>", "aria-checked=false>Band &lt;1&gt;</button>", ">Ohne Auswahl mischen</button>", "nie mit deinem Namen")
	mustNotContain(t, body, "Dein Mix</h2>", "aria-checked=true>", "Nah dran")
	body = post(t, h, mixBands, url.Values{"tun": {"band"}, "band": {"Band <1>"}}, "anna", nil).Body.String()
	mustContain(t, body, "aria-checked=true>Band &lt;1&gt;</button>", "aria-checked=false>Nah dran</button>", ">Mix aus 1 Band anlegen</button>")
	such := func(name string) string {
		return post(t, h, mixBands, url.Values{"tun": {"suchen"}, "name": {name}}, "anna", nil).Body.String()
	}
	mustContain(t, such("Neue Band"), "„Neue Band“ ist dabei.", ">Mix aus 2 Bands anlegen</button>")
	mustContain(t, such("Gibtsnicht"), "nicht gefunden", ">Mix aus 2 Bands anlegen</button>")

	body = tun("anna", "mischen")
	mustContain(t, body, "Fertig: 30 Lieder in „Homes: Dein Mix“.", "Dein Mix</h2>", "Gemischt heute, neu am Montag, ", ">Neu mischen</button>", "Alle 30 Lieder", "Lied &lt;1&gt;", ">Nicht mehr erneuern</button>", `<a href="/musik-fuer-dich?bands=1">Meine 2 Bands ändern</a>`)
	_, body, _ = familyPage(t, MusikMix, cfg, "GET", mixBands, "family")
	mustContain(t, body, "Was magst du?", "aria-checked=true>Neue Band</button>")
	_, body, _ = familyPageAs(t, MusikMix, cfg, "GET", MixPath, "ben", "family,admins") // an admin sees only their own
	mustContain(t, body, "Was magst du?", "Ohne Auswahl mischen")
	mustNotContain(t, body, "Lied &lt;", "aria-checked=true>")
	mustContain(t, tun("ben", "mischen"), "zu wenig in eurer Sammlung", "Was magst du?")
	mustContain(t, tun("carla", "mischen"), "noch kein Konto in Jellyfin")

	f.err = errors.New("down")
	mustContain(t, tun("anna", "mischen"), "nicht geantwortet", "Lied &lt;1&gt;")
	body = tun("anna", "aus")
	mustContain(t, body, "wird nicht mehr erneuert", "Gemischt heute<", "Neu mischen")
	mustNotContain(t, body, ">Nicht mehr erneuern<")

	if c := post(t, h, MixPath, url.Values{"tun": {"weg"}}, "anna", nil).Code; c != 400 {
		t.Errorf("unknown: %d", c)
	}
	_, body, _ = familyPage(t, MusikMix, StartConfig{Module: modulListe(t, "gesehen")}, "GET", MixPath, "family")
	mustNotContain(t, body, "Was magst du?")
}
