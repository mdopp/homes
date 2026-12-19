package pages

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/plaetze"
)

// zweiKarten: Robert has two maps, the Erdgeschoss' (422199614, loaded)
// and the Büro's upstairs (1059044456); his picture is deebot-client's
// SVG with the charger, his path and himself.
const (
	ohneRobert  = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 80"><defs><g id="d"><circle r="5"/></g></defs><image href="data:image/png;base64,AAAA"/>`
	erdgeschoss = ohneRobert + `<g transform-origin="50% 50%" transform="scale(1 -1)"><path stroke="#fff" d="M 1 2 L 3 4" fill="none"/></g><use href="#c" x="10" y="10"/><use href="#d" x="40.5" y="22"/></svg>`
	buero       = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 30 20"><path d="M2 2h26v16H2z"/></svg>`
	erste       = "422199614"
	zweite      = "1059044456"
	selectID    = "select." + hafake.Deebot + "_aktive_karte"
)

func zweiKarten(t *testing.T, gesetzt map[string]string) (*hafake.HA, StartConfig, *plaetze.Store) {
	t.Helper()
	fake, cfg, store := etagenHaus(t)
	fake.Set(selectID, erste, map[string]any{"friendly_name": "Robert Aktive Karte", "options": []any{erste, zweite}})
	fake.SetBild(karteID, hafake.Bild{Typ: "image/svg+xml", Daten: []byte(erdgeschoss)})
	for k, f := range gesetzt {
		if err := store.SetzeEtage(robert, k, f); err != nil {
			t.Fatal(err)
		}
	}
	return fake, cfg, store
}

// karteHolen asks Homes for Robert's map (?karte=… for a kept one), as the page's <img> does.
func karteHolen(t *testing.T, cfg StartConfig, query string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", "/raeume/"+robert+"/karte"+query, nil)
	req.Header.Set("Remote-User", "anna")
	rec := httptest.NewRecorder()
	Ding(cfg).ServeHTTP(rec, req)
	return rec
}

// wechseln loads Robert's other map: the select names it, HA draws it.
func wechseln(fake *hafake.HA, karte, bild, stand string) {
	fake.Set(selectID, karte, map[string]any{"friendly_name": "Robert Aktive Karte", "options": []any{erste, zweite}})
	fake.Set(karteID, stand, map[string]any{"friendly_name": "Robert Karte"})
	fake.SetBild(karteID, hafake.Bild{Typ: "image/svg+xml", Daten: []byte(bild)})
}

// Robert cleaned the Büro and has its map loaded (owner 2026-12-18): the
// Erdgeschoss shows the picture Homes kept of its map, its age said,
// without Robert or his path on it and nothing live; the Obergeschoss
// shows the Büro live. The same for every viewer.
func TestHauskarteBewahrtPerViewer(t *testing.T) {
	fake, cfg, store := zweiKarten(t, map[string]string{erste: "eg", zweite: "og"})
	if rec := karteHolen(t, cfg, ""); rec.Code != 200 || rec.Body.String() != erdgeschoss {
		t.Fatalf("live map: %d %q", rec.Code, rec.Body)
	}
	kb, ok := store.KarteBewahrt(robert, erste)
	if !ok || kb.Typ != "image/svg+xml" || kb.Stand.Format("2006-01-02 15:04") != "2026-12-15 09:12" {
		t.Fatalf("kept: %+v %v", kb, ok)
	}
	wechseln(fake, zweite, buero, "2026-12-18T10:00:00+00:00")
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"anna", "family"}, {"ben", "admins"}} {
		_, eg, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", v.user, v.groups)
		mustContain(t, eg, `<p class=k role=status>Stand vom 15.12., Robert hat gerade eine andere Karte geladen.</p><figure class="hauskarte bewahrt"><img src="/raeume/`+robert+`/karte?karte=`+erste+`&amp;s=`,
			`<button type=button class=chip popovertarget="raum-flur">Flur</button>`)
		mustNotContain(t, eg, `data-karte=`, "Karte einer anderen Etage", "noch keine Karte", "ohne Etage")
		_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=og", v.user, v.groups)
		mustContain(t, og, `data-karte="`+karteID+`" data-etage="og"`)
		mustNotContain(t, og, "Stand vom")
	}
	rec := karteHolen(t, cfg, "?karte="+erste)
	if body := rec.Body.String(); rec.Code != 200 || rec.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(rec.Header().Get("Content-Security-Policy"), "sandbox") ||
		body != ohneRobert+`<use href="#c" x="10" y="10"/></svg>` {
		t.Errorf("kept map: %d %v %q", rec.Code, rec.Header(), body)
	}
	if rec := karteHolen(t, cfg, "?karte=999"); rec.Code != http.StatusNotFound {
		t.Errorf("a map never kept: %d", rec.Code)
	}
	if rec := karteHolen(t, cfg, "?karte="+zweite); rec.Body.String() != buero { // the loaded one is live
		t.Errorf("loaded map: %q", rec.Body)
	}
	// a map gone from Robert's „Aktive Karte“ takes its picture with it
	fake.Set(selectID, zweite, map[string]any{"options": []any{zweite}})
	karteHolen(t, cfg, "")
	if _, ok := store.KarteBewahrt(robert, erste); ok {
		t.Error("the picture of a map Robert no longer has stayed")
	}
	if _, ok := store.KarteBewahrt(robert, zweite); !ok {
		t.Error("the Büro's map was not kept")
	}
}

// A picture is kept only when it surely is the map the select names: not
// while HA still shows the picture from before the change, not when the
// select changes while the picture is fetched; the picture still goes out.
func TestKarteBewahrenNurPassend(t *testing.T) {
	fake, cfg, store := zweiKarten(t, nil)
	fake.Set(karteID, "2026-10-01T08:00:00+00:00", map[string]any{"friendly_name": "Robert Karte"}) // drawn before the select's change
	if rec := karteHolen(t, cfg, ""); rec.Code != 200 {
		t.Fatalf("old picture: %d", rec.Code)
	}
	if _, ok := store.KarteBewahrt(robert, erste); ok {
		t.Error("a picture older than the select's change was kept")
	}
	fake.Set(karteID, "2026-12-15T09:12:00+00:00", map[string]any{"friendly_name": "Robert Karte"})
	ziel, _ := url.Parse(fake.URL)
	proxy := httputil.NewSingleHostReverseProxy(ziel)
	vorne := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/image_proxy/") { // Robert loads the other map while Homes fetches the picture
			fake.Set(selectID, zweite, map[string]any{"options": []any{erste, zweite}})
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(vorne.Close)
	mitte := cfg
	mitte.HA = &ha.Client{URL: vorne.URL, Token: "ha-token"}
	if rec := karteHolen(t, mitte, ""); rec.Code != 200 || rec.Body.String() != erdgeschoss {
		t.Fatalf("raced picture: %d %q", rec.Code, rec.Body)
	}
	for _, k := range []string{erste, zweite} {
		if _, ok := store.KarteBewahrt(robert, k); ok {
			t.Errorf("a picture fetched while the map changed was kept as %s", k)
		}
	}
}

// A new map Homes cannot place itself (a number for a name, its rooms on
// two floors) and no admin put on a floor (owner 2026-12-18: the Büro's
// map landed on the Erdgeschoss): no floor shows it, nothing is stored;
// on a floor without a map an admin (the owner, an admin who is not the
// owner) reads „Noch offen: Karte für diese Etage“, and the edit mode has
// it among Robert's maps as a picture to tap, none taken; the
// Erdgeschoss, which has its map, asks nothing; another person reads
// nothing of it. A tap puts it there and lands in the edit mode, saying
// so; the step is gone.
func TestHauskarteNeueKartePerViewer(t *testing.T) {
	fake, cfg, store := zweiKarten(t, map[string]string{erste: "eg"})
	karteHolen(t, cfg, "")
	wechseln(fake, zweite, buero, "2026-12-18T10:00:00+00:00")
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustContain(t, body, `href="/hauskarte?etage=eg" aria-current=page`, "Stand vom 15.12., Robert hat gerade eine andere Karte geladen.")
		mustNotContain(t, body, `data-karte=`, "Karte für diese Etage")
		_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=og", v.user, v.groups)
		mustNotContain(t, og, "<figure", "Stand vom")
		if !v.admin {
			mustNotContain(t, og, "Noch offen", "name=karte")
			continue
		}
		mustContain(t, og, `<p class=offen><a href="/hauskarte?ordnen=1&amp;etage=og#etagen">Noch offen: Karte für diese Etage – jetzt einrichten</a></p>`)
		_, setup, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&etage=og", v.user, v.groups)
		mustContain(t, abschnitt(t, setup, "etagen"), `<input type=radio name=karte value="`+zweite+`" required data-nimmt="Speichert …"><img src="/raeume/`+robert+`/karte?v=`,
			`<b>Karte ohne Namen</b><small>gerade geladen</small></label>`, `<small>liegt auf Erdgeschoss</small>`)
		mustNotContain(t, setup, " checked>", "Als Karte dieser Etage nehmen")
	}
	if m, _ := store.Etagen(robert); len(m) != 1 {
		t.Fatalf("stored before the answer: %v", m)
	}
	rec := post(t, Hauskarte(cfg), HauskartePath+"?etage=og", url.Values{"tun": {"etagen"}, "geraet": {robert}, "karte": {zweite}, "auf": {"og"}, "ordnen": {"1"}}, "ben", map[string]string{"Remote-Groups": "admins"})
	if m, _ := store.Etagen(robert); rec.Code != http.StatusSeeOther || m[zweite] != "og" || m[erste] != "eg" || rec.Header().Get("Location") != HauskartePath+"?etage=og&etagen-gespeichert="+url.QueryEscape(robert)+"&ordnen=1#etagen" {
		t.Fatalf("answered: %d %v %v", rec.Code, m, rec.Header())
	}
	_, og, _ := familyPageAs(t, Hauskarte, cfg, "GET", rec.Header().Get("Location"), "mdopp", "family,admins")
	mustContain(t, og, `data-karte="`+karteID+`" data-etage="og"`, `<p class=k role=status>Gespeichert.</p>`)
	_, og, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=og", "mdopp", "family,admins")
	mustNotContain(t, og, "Karte für diese Etage")
}

// A robot's one map, no floor put: it is on the floor of his own room, as
// on a fresh install; nobody is asked.
func TestHauskarteEineKarteGeraten(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, "mdopp", "family,admins")
	mustContain(t, body, `data-karte="`+karteID+`" data-etage="eg"`)
	mustNotContain(t, body, "Karte für diese Etage")
}

// „Karte löschen“ takes the picture Homes kept of that map with it.
func TestKarteLoeschenBewahrt(t *testing.T) {
	_, cfg, store := zweiKarten(t, map[string]string{erste: "eg", zweite: "og"})
	karteHolen(t, cfg, "")
	if _, ok := store.KarteBewahrt(robert, erste); !ok {
		t.Fatal("not kept")
	}
	if rec := post(t, Hauskarte(cfg), HauskartePath, loeschForm(erste), "mdopp", map[string]string{"Remote-Groups": "family,admins"}); rec.Code != http.StatusSeeOther {
		t.Fatalf("deleted: %d %s", rec.Code, rec.Body)
	}
	if _, ok := store.KarteBewahrt(robert, erste); ok {
		t.Error("the deleted map's picture stayed")
	}
}

// A floor's plan aligned on a map that is not this floor's says so and
// offers „Neu ausrichten“; aligned on this floor's map it does not.
func TestGrundrissAndereKarte(t *testing.T) {
	_, cfg, store := zweiKarten(t, map[string]string{erste: "eg", zweite: "og"})
	if err := store.GrundrissSetzen("eg", testJPEG(t, 40, 30), cfg.jetzt()); err != nil {
		t.Fatal(err)
	}
	if err := store.Ausrichten("eg", plaetze.Ausrichtung{Sauger: robert, Karte: zweite, S: 1, Seite: 0.66}); err != nil {
		t.Fatal(err)
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&etage=eg", "mdopp", "family,admins")
	mustContain(t, abschnitt(t, body, "grundriss"), "Der Grundriss wurde auf einer anderen Karte ausgerichtet (Karte ohne Namen), nicht auf der Karte dieser Etage.",
		`<a class=knopf href="/hauskarte?ausrichten=1&amp;etage=eg">Neu ausrichten</a>`)
	if err := store.Ausrichten("eg", plaetze.Ausrichtung{Sauger: robert, Karte: erste, S: 1, Seite: 0.66}); err != nil {
		t.Fatal(err)
	}
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&etage=eg", "mdopp", "family,admins")
	mustContain(t, abschnitt(t, body, "grundriss"), "Der Grundriss liegt auf der Karte von Robert.", ">Auf die Karte legen</a>")
	mustNotContain(t, body, "anderen Karte ausgerichtet", "Neu ausrichten")
}
