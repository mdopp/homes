package pages

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/mix"
)

// „Musik für dich“ in the app: „Was magst du?“ first, then the mix, the
// bands to find and one of them; each person only their own.
func TestMixApp(t *testing.T) {
	now, f := startNow(t), &mixFake{}
	svc := mix.Open(f, func(context.Context) ([]string, error) { return []string{"m"}, nil }, f, f, t.TempDir(), berlin(t))
	svc.Liste = f
	svc.Now = func() time.Time { return now }
	h := MixApp(StartConfig{Mix: svc, Loc: berlin(t), Now: svc.Now})
	ruf := func(wer, ziel, body string, want int) (a struct {
		mixAntwort
		Fehler string
	}) {
		t.Helper()
		if code, roh := appRuf(t, func(w http.ResponseWriter, r *http.Request, _ string) { h(w, r, wer) }, "/napi/mix"+ziel, body, "", &a); code != want {
			t.Fatalf("%s %s%s → %d %s", wer, ziel, body, code, roh)
		}
		return a
	}
	a := ruf("anna", "", "", 200)
	if a.Gefragt || a.Lieder != 0 || len(a.Bands) != 2 || a.Bands[0].Name != "Band <1>" || a.Bands[1].Bild != "b2" || a.Bands[0].Mag || len(a.Vorschlaege) != 0 {
		t.Fatalf("at first: %+v", a)
	}
	if a = ruf("anna", "", `{"tun":"band","name":"Band <1>"}`, 200); !a.Bands[0].Mag {
		t.Errorf("tapped: %+v", a.Bands)
	}
	if a = ruf("anna", "", `{"tun":"suchen","name":"Neue Band"}`, 200); a.Satz != "„Neue Band“ ist dabei." {
		t.Errorf("looked for: %q", a.Satz)
	}
	if a = ruf("anna", "", `{"tun":"suchen","name":"Gibtsnicht"}`, 409); a.Fehler != saysMixOhne {
		t.Errorf("unknown: %q", a.Fehler)
	}
	if a = ruf("anna", "", `{"tun":"mischen"}`, 200); a.Satz != "Fertig: 30 Lieder in deinem Mix." || !a.Gefragt || !a.An || a.Lieder != 30 || !strings.HasPrefix(a.Wann, "neu am Montag, ") {
		t.Errorf("mixed: %+v", a)
	}
	if len(a.Vorschlaege) != 1 || a.Vorschlaege[0].ID != "n" || a.Vorschlaege[0].Text != "weil du Neue Band und Band <1> magst" {
		t.Errorf("to find: %+v", a.Vorschlaege)
	}
	if n := a.Neuheiten; len(n) != 1 || n[0].ID != "r1" || n[0].Name != "Frisch gepresst" || n[0].Text != "Nah dran · Album · 18.12." {
		t.Errorf("new, only of bands that go with theirs, each once: %+v", n)
	}
	if c := a.Charts; len(c) != 1 || c[0].Name != "Alle singen mit" || c[0].Text != "Glasperlen" {
		t.Errorf("charts: %+v", c)
	}
	ruf("anna", "", `{"tun":"wunsch","id":"c1"}`, 503) // known, but no wish list here
	ruf("anna", "", `{"tun":"wunsch","id":"weg"}`, 410)
	if a = ruf("anna", "?id=n", "", 200); a.Band == nil || a.Band.Text != "Passt zu Neue Band und Band <1>" || len(a.Band.Lieder) != 1 || a.Band.Wunsch {
		t.Errorf("one band: %+v", a.Band)
	}
	ruf("ben", "?id=n", "", 410) // anna's, not ben's
	ruf("ben", "", `{"tun":"nein","id":"n"}`, 410)
	ruf("ben", "", `{"tun":"mischen"}`, 409)
	if a = ruf("carla", "", `{"tun":"mischen"}`, 409); a.Fehler != saysMixKonto {
		t.Errorf("no account: %q", a.Fehler)
	}
	ruf("anna", "", `{"tun":"wunsch","id":"n","name":"Lied <eins>"}`, 503) // no wish list here
	if a = ruf("anna", "", `{"tun":"nein","id":"n"}`, 200); a.Satz != "Gemerkt: Nah dran kommt nicht mehr." || len(a.Vorschlaege) != 0 {
		t.Errorf("not mine: %+v", a)
	}

	if a = ruf("dora", "", `{"tun":"verlauf","lieder":[{"Titel":"A","Kanal":"Neu - Topic","Mal":2,"Zuletzt":1780000000}]}`, 200); a.Verlauf != "1 Lied von 1 Band" || !a.Bands[0].Mag {
		t.Errorf("history: %+v", a)
	}
	ruf("dora", "", `{"tun":"verlauf","lieder":[]}`, 409)
	if a = ruf("dora", "", `{"tun":"vergessen"}`, 200); a.Verlauf != "" {
		t.Errorf("forgotten: %q", a.Verlauf)
	}
	ruf("anna", "", `{"tun":"weg"}`, 400)
	ruf("anna", "", `{`, 400)
	f.err = errors.New("down")
	ruf("anna", "", `{"tun":"mischen"}`, 503)
	if a = ruf("anna", "", `{"tun":"aus"}`, 200); a.An || a.Lieder != 30 || a.Wann != "gemischt heute" {
		t.Errorf("off, the last one kept: %+v", a)
	}
}

func TestMixBildApp(t *testing.T) {
	f := &mixFake{}
	h := MixBildApp(StartConfig{Mix: mix.Open(f, func(context.Context) ([]string, error) { return []string{"m"}, nil }, f, f, t.TempDir(), berlin(t))})
	for i, want := range map[string]int{"b2": 200, "fremd": 404} {
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest("GET", "/napi/mix/bild?i="+i, nil), "anna")
		if rec.Code != want {
			t.Errorf("%s: %d", i, rec.Code)
		}
	}
}

// A song of the charts and a new record go on the wish list by their id.
func TestMixAppWish(t *testing.T) {
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	dav.AddPrincipal("anna")
	l := einkauf.Open(&caldav.Client{URL: dav.URL, User: "homes", Password: "pw"})
	l.Ensure(context.Background())
	now, f := startNow(t), &mixFake{}
	svc := mix.Open(f, func(context.Context) ([]string, error) { return []string{"m"}, nil }, f, f, t.TempDir(), berlin(t))
	svc.Liste, svc.Now = f, func() time.Time { return now }
	h := MixApp(StartConfig{Mix: svc, Wuensche: &einkauf.Wuensche{Listen: l, Dir: t.TempDir()}, Loc: berlin(t), Now: svc.Now})
	for _, c := range []struct{ body, satz string }{
		{"", ""}, // offers the first bands
		{`{"tun":"band","name":"Band 2"}`, ""},
		{`{"tun":"wunsch","id":"c1"}`, "Glasperlen – Alle singen mit"},
		{`{"tun":"wunsch","id":"r1"}`, "Nah dran – Frisch gepresst"},
	} {
		var a mixAntwort
		if code, roh := appRuf(t, h, "/napi/mix", c.body, "", &a); code != 200 || !strings.Contains(a.Satz, c.satz) {
			t.Errorf("%s: %d %s", c.body, code, roh)
		}
	}
}
