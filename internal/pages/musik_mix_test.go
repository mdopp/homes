package pages

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/charts"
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
	return []jellyfin.Kuenstler{{ID: "1", Name: "Band <1>"}, {ID: "2", Name: "Band 2", Bild: "b2"}}, f.err
}
func (f *mixFake) Aehnlich(context.Context, string) ([]listenbrainz.Band, error) {
	return []listenbrainz.Band{{MBID: "n", Name: "Nah dran", Naehe: 1}}, nil
}
func (f *mixFake) Namen(context.Context, []string) (map[string][]string, error) { return nil, nil }

func (f *mixFake) Frisch(context.Context) ([]listenbrainz.Neu, error) {
	return []listenbrainz.Neu{{Band: "Ganz Fremd", MBIDs: []string{"z"}, Titel: "Egal", Am: "2026-12-20", ID: "r0"}, {Band: "Nah dran", MBIDs: []string{"n"}, Titel: "Frisch gepresst", Art: "Album", Am: "2026-12-18", ID: "r1"}, {Band: "Nah dran", MBIDs: []string{"n"}, Titel: "Frisch gepresst", Art: "Album", Am: "2026-12-18", ID: "r2"}}, f.err
}
func (f *mixFake) Deutschland(context.Context) ([]charts.Lied, error) {
	return []charts.Lied{{ID: "c1", Titel: "Alle singen mit", Band: "Glasperlen"}}, f.err
}

func (f *mixFake) MeistGehoert(context.Context, string) ([]string, error) {
	return []string{"1"}, f.err
}
func (f *mixFake) Titel(context.Context, []string) (map[string]string, error) {
	return map[string]string{"1": "Lied <eins>"}, nil
}
func (f *mixFake) Bild(context.Context, string) ([]byte, error) {
	return []byte("\xff\xd8\xff\xe0"), nil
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
	mustContain(t, body, "<h1>Was magst du?</h1>", "aria-checked=false><span class=mf-bild", ">Band &lt;1&gt;</span></button>", `<img src="/musik-fuer-dich/bild?i=b2"`, ">Ohne Auswahl weiter</button>", "nie mit deinem Namen")
	mustNotContain(t, body, "<b>Dein Mix</b>", "aria-checked=true>", "Nah dran")
	body = post(t, h, mixBands, url.Values{"tun": {"band"}, "band": {"Band <1>"}}, "anna", nil).Body.String()
	mustContain(t, body, "aria-checked=true><span", ">Nah dran</span></button>", ">Fertig (1 gewählt)</button>")
	such := func(name string) string {
		return post(t, h, mixBands, url.Values{"tun": {"suchen"}, "name": {name}}, "anna", nil).Body.String()
	}
	mustContain(t, such("Neue Band"), "„Neue Band“ ist dabei.", ">Fertig (2 gewählt)</button>")
	mustContain(t, such("Gibtsnicht"), "nicht gefunden", ">Fertig (2 gewählt)</button>")

	verlauf := func(lieder string) string {
		return post(t, h, mixBands, url.Values{"tun": {"verlauf"}, "lieder": {lieder}}, "dora", nil).Body.String()
	}
	mustContain(t, verlauf("kaputt"), "kein Lied aus YouTube Music", "Aus YouTube Music übernehmen")
	mustContain(t, verlauf(`[{"Titel":"A","Kanal":"<Neu> - Topic","Mal":2,"Zuletzt":1780000000}]`), "Übernommen: 1 Lied von 1 Band.", "aria-checked=true><span", ">&lt;Neu&gt;</span>", "zählt mit: 1 Lied von 1 Band.", ">Löschen</button>")
	mustContain(t, post(t, h, mixBands, url.Values{"tun": {"vergessen"}}, "dora", nil).Body.String(), "ist gelöscht", "Aus YouTube Music übernehmen")

	body = tun("anna", "mischen")
	mustContain(t, body, "Fertig: 30 Lieder.", "„Homes: Dein Mix“.", "<b>Dein Mix</b>", "30 Lieder aus eurer Sammlung, neu am Montag, ", ">Neu mischen</button>", "Lied &lt;1&gt;", ">Nicht mehr erneuern</button>", `<a href="/musik-fuer-dich?bands=1">Meine Bands ändern</a>`,
		"Neu für dich", `href="/musik-fuer-dich?band=n"`, "<b>Nah dran</b><small>weil du Neue Band und Band &lt;1&gt; magst</small>")
	mustNotContain(t, body, "Habt ihr schon")
	_, body, _ = familyPage(t, MusikMix, cfg, "GET", mixBands, "family")
	mustContain(t, body, "Was magst du?", "aria-checked=true><span", ">Neue Band</span></button>")
	_, body, _ = familyPageAs(t, MusikMix, cfg, "GET", MixPath, "ben", "family,admins") // an admin sees only their own
	mustContain(t, body, "Was magst du?", "Ohne Auswahl weiter")
	mustNotContain(t, body, "Lied &lt;", "aria-checked=true>")
	mustContain(t, tun("ben", "mischen"), "zu wenig in eurer Sammlung", "Was magst du?")
	mustContain(t, tun("carla", "mischen"), "noch kein Konto in Jellyfin")

	band := mixBandLink("n")
	_, body, _ = familyPage(t, MusikMix, cfg, "GET", band, "family")
	mustContain(t, body, "<h1>Nah dran</h1>", "Passt zu Neue Band und Band &lt;1&gt;", "Lied &lt;eins&gt;", ">Mehr davon</button>", ">Nicht meins</button>")
	mustNotContain(t, body, "+ Wunsch") // no wish list here
	_, body, _ = familyPageAs(t, MusikMix, cfg, "GET", band, "ben", "family")
	mustNotContain(t, body, "Nah dran") // anna's, not ben's
	body = post(t, h, band, url.Values{"tun": {"nein"}}, "anna", nil).Body.String()
	mustContain(t, body, "Gemerkt: Nah dran kommt nicht mehr.")
	mustNotContain(t, body, "Neu für dich")
	if c, b, hd := familyPage(t, MusikMix, cfg, "GET", MixBildPath+"?i=b2", "family"); c != 200 || b == "" || hd.Get("Content-Type") != "image/jpeg" {
		t.Errorf("picture: %d %v", c, hd)
	}
	if c, _, _ := familyPage(t, MusikMix, cfg, "GET", MixBildPath+"?i=fremd", "family"); c != 404 {
		t.Errorf("another item's picture: %d", c)
	}

	f.err = errors.New("down")
	mustContain(t, tun("anna", "mischen"), "nicht geantwortet", "Lied &lt;1&gt;")
	body = tun("anna", "aus")
	mustContain(t, body, "wird nicht mehr erneuert", "gemischt heute<", "Neu mischen")
	mustNotContain(t, body, ">Nicht mehr erneuern<")

	if c := post(t, h, MixPath, url.Values{"tun": {"weg"}}, "anna", nil).Code; c != 400 {
		t.Errorf("unknown: %d", c)
	}
	_, body, _ = familyPage(t, MusikMix, StartConfig{Module: modulListe(t, "gesehen")}, "GET", MixPath, "family")
	mustNotContain(t, body, "Was magst du?")
}
