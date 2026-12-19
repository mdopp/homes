package pages

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/bumper"
	"github.com/mdopp/homes/internal/bumper/bumperfake"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/sauger"
)

// wlanHaus is hauskarteHaus with Bumper's bumper-wlan, no map yet.
func wlanHaus(t *testing.T) (*hafake.HA, *bumperfake.Fake, StartConfig) {
	t.Helper()
	fake, cfg := hauskarteHaus(t)
	b := bumperfake.New()
	t.Cleanup(b.Server.Close)
	cfg.WLAN = &bumper.Client{URL: b.Server.URL, Key: bumperfake.Key, HTTP: b.Server.Client()}
	return fake, b, cfg
}

// Off, its segment only: a GET that switches it on, nothing asked of
// Bumper. On, the levels over the map in the picture's own frame, their
// legend, when they were measured, and the segment pressed: its GET
// switches it off. The floor stays in both.
func TestHauskarteWLAN(t *testing.T) {
	_, b, cfg := wlanHaus(t)
	b.Setze(&bumperfake.Demo)
	_, aus, _ := familyPage(t, Hauskarte, cfg, "GET", HauskartePath, "family")
	mustContain(t, aus, `<form method=get action=/hauskarte><input type=hidden name=wlan value="1"><button aria-pressed=false data-laeuft="WLAN lädt …">WLAN</button></form>`,
		`<div class="ebene wlan" hidden></div>`)
	mustNotContain(t, aus, "<ul class=wlan-legende>", "<rect")
	_, an, _ := familyPage(t, Hauskarte, cfg, "GET", HauskartePath+"?wlan=1", "family")
	mustContain(t, an, `<form method=get action=/hauskarte><button aria-pressed=true data-laeuft="WLAN lädt …">WLAN</button>`,
		`<div class="ebene wlan"><svg viewBox="0 0 120 80" preserveAspectRatio="xMidYMid meet" aria-hidden=true><g class=gut><rect x="8" y="8" width="50" height="40"/></g><g class=mittel>`,
		`<g class=schwach><rect x="88" y="8" width="24" height="64"/>`,
		`</figure><ul class=wlan-legende><li><span class="farbe gut"></span>gut</li><li><span class="farbe mittel"></span>mittel</li><li><span class="farbe schwach"></span>schwach</li></ul>`,
		"So gut war das WLAN, als Robert am 16.12. 11:04 gesaugt hat.")
	mustNotContain(t, an, `name=wlan value="1"`)
	req := httptest.NewRequest("GET", HauskartePath+"?wlan=1", nil)
	req.Header.Set("Remote-Groups", "family")
	req.Header.Set("Accept-Language", "en")
	rec := httptest.NewRecorder()
	cfg.Loc = berlin(t)
	Hauskarte(cfg).ServeHTTP(rec, req)
	mustContain(t, rec.Body.String(), ">Wi-Fi</button>", "good</li>", "How good the Wi-Fi was when Robert cleaned on 16.12. 11:04.")
}

// Bumper has no map yet (or an empty one): the sentence that the robot
// measures it at its next clean, no layer, no legend.
func TestHauskarteWLANNochNie(t *testing.T) {
	_, b, cfg := wlanHaus(t)
	for _, e := range []*bumperfake.Ebene{nil, {Gemessen: time.Now(), Stufen: map[string][][4]float64{"gut": nil}}} {
		b.Setze(e)
		_, body, _ := familyPage(t, Hauskarte, cfg, "GET", HauskartePath+"?wlan=1", "family")
		mustContain(t, body, `aria-pressed=true`, `<div class="ebene wlan" hidden></div>`, `<p class="k wlan-stand" role=status>Noch keine WLAN-Karte: Robert misst beim nächsten Saugen.</p>`)
		mustNotContain(t, body, "<ul class=wlan-legende>", "<rect")
	}
}

// Bumper failing, not answering in time, or HA's picture no SVG with a
// viewBox: the page says why in a sentence, the chip stays pressed, the
// map stays; never a raw error.
func TestHauskarteWLANFehler(t *testing.T) {
	fake, b, cfg := wlanHaus(t)
	b.Setze(&bumperfake.Demo)
	b.Status(http.StatusInternalServerError)
	_, body, _ := familyPage(t, Hauskarte, cfg, "GET", HauskartePath+"?wlan=1", "family")
	mustContain(t, body, `aria-pressed=true`, `<img src="/raeume/`+robert+`/karte`, `<p class="k wlan-stand bad" role=status>Die WLAN-Karte ist gerade nicht zu bekommen, weil die Box den Saugroboter-Dienst nicht erreicht.`)
	mustNotContain(t, body, "<rect", "500")
	b.Status(0)
	cfg.WLAN.URL = "http://127.0.0.1:1" // nobody there
	_, body, _ = familyPage(t, Hauskarte, cfg, "GET", HauskartePath+"?wlan=1", "family")
	mustContain(t, body, "Die WLAN-Karte ist gerade nicht zu bekommen")
	cfg.WLAN = &bumper.Client{URL: b.Server.URL, Key: bumperfake.Key, HTTP: b.Server.Client()}
	fake.SetBild("image."+hafake.Deebot+"_karte", hafake.Bild{Typ: "image/png", Daten: []byte("\x89PNG")})
	_, body, _ = familyPage(t, Hauskarte, cfg, "GET", HauskartePath+"?wlan=1", "family")
	mustContain(t, body, `<p class="k wlan-stand bad" role=status>Die WLAN-Karte lässt sich gerade nicht über die Karte legen, weil Home Assistant kein passendes Bild der Karte liefert.`)
	mustNotContain(t, body, "<rect")
}

// Bumper answering too late: an honest sentence, not an endless page.
func TestHauskarteWLANZuLangsam(t *testing.T) {
	old := backendWait
	backendWait = 100 * time.Millisecond
	defer func() { backendWait = old }()
	_, _, cfg := wlanHaus(t)
	langsam := http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })}
	defer langsam.Close()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go langsam.Serve(l)
	cfg.WLAN.URL = "http://" + l.Addr().String()
	cfg.WLAN.HTTP = nil
	began := time.Now()
	_, body, _ := familyPage(t, Hauskarte, cfg, "GET", HauskartePath+"?wlan=1", "family")
	mustContain(t, body, "Die WLAN-Karte ist gerade nicht zu bekommen")
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("the page waited %s for Bumper", took)
	}
}

// No segment without Bumper and in the edit mode; the floor goes with the
// segment's GET; none for a robot that is no Ecovacs (Bumper serves only those).
func TestHauskarteWLANWo(t *testing.T) {
	_, b, cfg := wlanHaus(t)
	b.Setze(&bumperfake.Demo)
	ohne := cfg
	ohne.WLAN = nil
	_, body, _ := familyPage(t, Hauskarte, ohne, "GET", HauskartePath+"?wlan=1", "family")
	mustNotContain(t, body, ">WLAN</button>", "<rect")
	cfg.Plaetze = plaetze.Open(t.TempDir())
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&wlan=1", "mdopp", "family,admins")
	mustNotContain(t, body, ">WLAN</button>", "<rect")
	_, ecfg, _ := etagenHaus(t)
	ecfg.WLAN = &bumper.Client{URL: b.Server.URL, Key: bumperfake.Key, HTTP: b.Server.Client()}
	_, body, _ = familyPage(t, Hauskarte, ecfg, "GET", HauskartePath+"?etage=eg", "family")
	mustContain(t, body, `<form method=get action=/hauskarte><input type=hidden name=etage value="eg"><input type=hidden name=wlan value="1"><button aria-pressed=false data-laeuft="WLAN lädt …">WLAN</button>`)
	_, body, _ = familyPage(t, Hauskarte, ecfg, "GET", HauskartePath+"?etage=eg&wlan=1", "family")
	mustContain(t, body, `<input type=hidden name=etage value="eg"><button aria-pressed=true data-laeuft="WLAN lädt …">WLAN</button>`, "<rect")
	v := sauger.Sauger{Vacuum: ha.State{EntityID: robert}, Karte: "image.x"}
	for platform, want := range map[string]bool{"ecovacs": true, "roborock": false, "": false} {
		e := etagenBlick{reg: ha.Registry{Platforms: map[string]string{robert: platform}}}
		if got := wlanFuer(cfg, e, v); got != want {
			t.Errorf("platform %q: %v", platform, got)
		}
	}
	if wlanFuer(cfg, etagenBlick{reg: ha.Registry{Platforms: map[string]string{robert: "ecovacs"}}}, sauger.Sauger{Vacuum: v.Vacuum}) {
		t.Error("a robot without a map has no layer to lay")
	}
}

func TestViewBox(t *testing.T) {
	for in, want := range map[string]string{
		`<svg xmlns="x" viewBox="-212 -183 391 307"><g/></svg>`: "-212 -183 391 307",
		`<svg viewBox="0,0,120.5,80">`:                          "0 0 120.5 80",
		`<svg><rect viewBox="0 0 1 1"/></svg>`:                  "",
		`<svg viewBox="0 0 1">`:                                 "",
		`<svg viewBox="a b c d">`:                               "",
		"\x89PNG":                                               "",
	} {
		if got, ok := viewBox([]byte(in)); got != want || ok != (want != "") {
			t.Errorf("%q: %q %v, want %q", in, got, ok, want)
		}
	}
}
