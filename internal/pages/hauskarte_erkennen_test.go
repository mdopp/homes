package pages

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/erkennen"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/judge/proxyfake"
)

const erkanntSofa = `{"dinge":[{"name":"Sofa","groesse":"2,0×0,9×0,8","wo":"links an der Wand"},{"name":"Regal","groesse":"0,8×0,3×1,8","wo":"rechts"}],` +
	`"tuer":true,"fenster":false,"treppe":false,"raumhoehe_m":2.4,"sicherheit":"mittel"}`

// erkennenHaus is etagenHaus with two photos of the Küche and a probe
// against a fake proxy: Qwen sees the sofa and a shelf, Gemma 12B does not
// answer in time, Gemma E4B answers an error, Inkling is not offered.
func erkennenHaus(t *testing.T) (StartConfig, *proxyfake.Server) {
	t.Helper()
	_, cfg, store := etagenHaus(t)
	for range 2 {
		if _, err := store.FotoSetzen("kueche", testJPEG(t, 1600, 1200), time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	f := proxyfake.New("qwen3.6-35b-a3b")
	t.Cleanup(f.Close)
	f.Lease, f.Leihen = proxyfake.Lease{State: "none", Alias: "qwen3.6-35b-a3b"}, true
	f.ProModell = map[string]proxyfake.Antwort{"qwen3.6-35b-a3b": {Content: erkanntSofa}, "gemma-4-12b": {Hang: 3 * time.Second}, "gemma-4-e4b": {Status: 500}}
	cfg.Erkennen = erkennen.Open(t.TempDir(), &judge.Client{URL: f.Base(), Model: "qwen3.6-35b-a3b", Key: "model-key"})
	cfg.Erkennen.Laden, cfg.Erkennen.Zeit, cfg.Erkennen.Takt = time.Second, 300*time.Millisecond, 10*time.Millisecond
	return cfg, f
}

// erkennenPost is a probe's POST from Homes' own page (or another site's), as user in groups.
func erkennenPost(t *testing.T, cfg StartConfig, felder url.Values, user, groups string, homes bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("POST", erkennenPfad, strings.NewReader(felder.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", map[bool]string{true: "same-origin", false: "cross-site"}[homes])
	req.Header.Set("Remote-User", user)
	req.Header.Set("Remote-Groups", groups)
	rec := httptest.NewRecorder()
	HauskarteBilder(cfg).ServeHTTP(rec, req)
	return rec
}

func erkennenFertig(t *testing.T, cfg StartConfig) {
	t.Helper()
	for bis := time.Now().Add(20 * time.Second); cfg.Erkennen.Jetzt().Laeuft; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(bis) {
			t.Fatal("the probe never ended")
		}
	}
}

// The probe is an admin's: the owner and an admin who is not the owner
// see „Möbel erkennen (Probe)“ in the fold of a room with photos (the
// Küche, not the Flur), start it, see each model's card and tick; another
// person sees none of it and is refused a start and a tick, as is a POST
// from another site.
func TestErkennenPerViewer(t *testing.T) {
	cfg, f := erkennenHaus(t)
	start := url.Values{"tun": {"start"}, "raum": {"kueche"}, "etage": {"eg"}}
	for _, v := range []struct{ user, groups string }{{"anna", "family"}, {"mdopp", "family,admins"}} {
		if rec := erkennenPost(t, cfg, start, v.user, v.groups, false); rec.Code != http.StatusForbidden {
			t.Errorf("%s from another site: %d", v.user, rec.Code)
		}
	}
	if rec := erkennenPost(t, cfg, start, "anna", "family", true); rec.Code != http.StatusForbidden || cfg.Erkennen.Jetzt().Laeuft || len(f.Chats()) != 0 {
		t.Fatalf("anna's start: %d", rec.Code)
	}
	rec := erkennenPost(t, cfg, start, "mdopp", "family,admins", true)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/hauskarte?einrichten=1&etage=eg&raum=kueche#raum-kueche" {
		t.Fatalf("start: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	erkennenFertig(t, cfg)
	if c := f.Chats(); len(c) != 3 || bytes.Count(c[0].Body, []byte("data:image/jpeg;base64,")) != 2 {
		t.Fatalf("chats: %d", len(c))
	}
	tick := url.Values{"raum": {"kueche"}, "etage": {"eg"}, "modell": {"qwen3.6-35b-a3b"}, "i": {"0"}, "urteil": {"ja"}}
	if rec := erkennenPost(t, cfg, tick, "anna", "family", true); rec.Code != http.StatusForbidden {
		t.Errorf("anna's tick: %d", rec.Code)
	}
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg&raum=kueche", v.user, v.groups)
		if !v.admin {
			mustNotContain(t, body, "Möbel erkennen", "Sofa", "erkennen-modell", "id=erkennen")
			continue
		}
		kueche := body[strings.Index(body, `id="raum-kueche"`):]
		kueche = kueche[:strings.Index(kueche, "</details>")]
		// the closed fold already names the probe (owner 2026-12-19: „Ich sehe nicht wo ich das starten sollte“)
		mustContain(t, kueche, `<span class=erkennen-hin>Möbel erkennen (Probe)</span></summary>`)
		mustContain(t, kueche, `<form method=post action=/hauskarte/erkennen>`, `<button class=zweit data-laeuft="Startet …">Möbel erkennen (Probe)</button>`,
			"Schickt die Fotos dieses Raums (höchstens die 6 neuesten)", "Die Fotos verlassen die Box nicht.", `<h3>Qwen 3.6</h3>`, "Raumhöhe etwa 2,4 m (mittel) · Tür",
			`<b>Sofa</b> 2,0×0,9×0,8 · links an der Wand`, `>stimmt</button>`, `>stimmt nicht</button>`, `placeholder="Fehlt etwas? Zum Beispiel: Sofa"`,
			`<h3>Gemma 4 12B</h3>`, "Keine Antwort innerhalb von 1 Min.; abgebrochen.", "Das Modell hat mit einem Fehler geantwortet",
			`<h3>inkling-2-mini</h3>`, "Die Box bietet dieses Modell gerade nicht an; übersprungen.")
		mustNotContain(t, body[:strings.Index(body, `id="raum-kueche"`)], "Möbel erkennen (Probe)") // the Flur has no photo
		mustNotContain(t, body, "data-auffrischen=3 ", "Fenster")
		if rec := erkennenPost(t, cfg, tick, v.user, v.groups, true); rec.Code != http.StatusSeeOther {
			t.Errorf("%s's tick: %d %s", v.user, rec.Code, rec.Body)
		}
	}
	dazu := url.Values{"raum": {"kueche"}, "etage": {"eg"}, "modell": {"qwen3.6-35b-a3b"}, "i": {"-1"}, "name": {"Lampe"}}
	nein := url.Values{"raum": {"kueche"}, "etage": {"eg"}, "modell": {"qwen3.6-35b-a3b"}, "i": {"1"}, "urteil": {"nein"}}
	for _, felder := range []url.Values{dazu, nein} {
		if rec := erkennenPost(t, cfg, felder, "ben", "admins", true); rec.Code != http.StatusSeeOther {
			t.Errorf("ben: %d %s", rec.Code, rec.Body)
		}
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg&raum=kueche", "mdopp", "family,admins")
	mustContain(t, body, `aria-pressed=true>stimmt</button>`, `aria-pressed=true>stimmt nicht</button>`, `<b>Lampe</b> <span class=knoepfe><em>fehlte</em>`)
	mustContain(t, abschnitt(t, body, "erkennen"), "<h2>Möbel erkennen: welches Modell passt?</h2>", "<li>Qwen 3.6: 50 % stimmen (1 von 2 beurteilten), 1 fehlten, im Schnitt 0 s, Räume: 1</li>")
	if leases := f.Lease; leases.Holder != "" {
		t.Errorf("lease left with %q", leases.Holder)
	}
	// a thing of a model that is not there, a room without a probe: said, nothing kept
	if rec := erkennenPost(t, cfg, url.Values{"raum": {"flur"}, "modell": {"x"}, "i": {"0"}, "urteil": {"ja"}}, "mdopp", "admins", true); rec.Code != http.StatusConflict ||
		!strings.Contains(rec.Body.String(), "geändert") {
		t.Errorf("stale tick: %d %s", rec.Code, rec.Body)
	}
}

// While a probe runs, the room says the step and that the voice is
// slower, the page fetches itself again every 3 s, and a second start is
// refused with a sentence; a room without photos cannot start one.
func TestErkennenLaeuft(t *testing.T) {
	cfg, f := erkennenHaus(t)
	f.ProModell["qwen3.6-35b-a3b"] = proxyfake.Antwort{Content: erkanntSofa, Hang: 250 * time.Millisecond}
	admin := "family,admins"
	if rec := erkennenPost(t, cfg, url.Values{"tun": {"start"}, "raum": {"kueche"}, "etage": {"eg"}}, "mdopp", admin, true); rec.Code != http.StatusSeeOther {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	for cfg.Erkennen.Jetzt().Laedt {
		time.Sleep(2 * time.Millisecond)
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg&raum=kueche", "mdopp", admin)
	mustContain(t, body, `<p class="k erkennen-stand" role=status>Qwen 3.6 schaut sich 2 Fotos an … 1 von 4. Die Sprache ist währenddessen etwas langsamer.</p>`, `<div hidden data-auffrischen=3 data-live=seite></div>`)
	mustContain(t, body, `<button class=zweit disabled data-laeuft="Startet …">Möbel erkennen (Probe)</button>`)
	rec := erkennenPost(t, cfg, url.Values{"tun": {"start"}, "raum": {"kueche"}, "etage": {"eg"}}, "mdopp", admin, true)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Gerade läuft schon eine Probe.") {
		t.Errorf("second start: %d %s", rec.Code, rec.Body)
	}
	erkennenFertig(t, cfg)
	rec = erkennenPost(t, cfg, url.Values{"tun": {"start"}, "raum": {"flur"}, "etage": {"eg"}}, "mdopp", admin, true)
	if rec.Code != http.StatusConflict || cfg.Erkennen.Jetzt().Laeuft {
		t.Errorf("start without photos: %d %s", rec.Code, rec.Body)
	}
}

// While the model loads, the step says so; one never loaded stops after Laden.
func TestErkennenLaedt(t *testing.T) {
	cfg, f := erkennenHaus(t)
	f.Lease = proxyfake.Lease{State: "preparing", Model: "shared", Alias: "qwen3.6-35b-a3b", Loading: true}
	cfg.Erkennen.Laden = 300 * time.Millisecond
	if rec := erkennenPost(t, cfg, url.Values{"tun": {"start"}, "raum": {"kueche"}, "etage": {"eg"}}, "ben", "admins", true); rec.Code != http.StatusSeeOther {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg&raum=kueche", "ben", "admins")
	mustContain(t, body, "Qwen 3.6 wird geladen … 1 von 4. Die Sprache ist währenddessen etwas langsamer.")
	erkennenFertig(t, cfg)
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg&raum=kueche", "ben", "admins")
	mustContain(t, body, `<h3>Qwen 3.6</h3><p class=k>0 s</p><p class=bad>Keine Antwort innerhalb von 1 Min.; abgebrochen.</p>`)
}
