package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/kinder"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/napi"
)

// kindHaus is a house with anna, its admin, ben, and mia, a child.
func kindHaus(t *testing.T, raeume ...string) (site, *hafake.HA, func(art, pfad, wer, ip, body string) *httptest.ResponseRecorder) {
	t.Helper()
	s := alleSite(t)
	fake := hafake.New("ha")
	t.Cleanup(fake.Close)
	s.napi.HA = &ha.Client{URL: fake.URL, Token: "ha"}
	areas, things := []map[string]any{{"area_id": "kiz", "name": "Kinderzimmer"}, {"area_id": "kueche", "name": "Küche"}}, []map[string]any{}
	for id, raum := range map[string]string{"light.sterne": "kiz", "cover.rollo": "kiz", "lock.schrank": "kiz", "cover.garage": "kiz", "media_player.kiz": "kiz", "light.herd": "kueche", "media_player.kueche": "kueche"} {
		things = append(things, map[string]any{"entity_id": id, "area_id": raum})
		zustand, attrs := "on", map[string]any{"friendly_name": id, "supported_features": 15}
		switch {
		case id == "cover.garage":
			attrs["device_class"], zustand = "garage", "open"
		case strings.HasPrefix(id, "cover."):
			attrs["device_class"], zustand = "shutter", "open"
		case strings.HasPrefix(id, "lock."):
			zustand = "locked"
		case strings.HasPrefix(id, "media_player."):
			zustand, attrs["supported_features"] = "idle", 152461
		}
		fake.Set(id, zustand, attrs)
	}
	fake.SetRegistries(areas, nil, things)
	s.proxySecret = "vorn"
	s.napi.Einrichtung.Admins = einrichten.OpenAdmins(t.TempDir())
	s.napi.Einrichtung.SahAdmin("anna", true)
	s.kinderListe = kinder.In(t.TempDir())
	if err := s.kinderListe.Setzen("mia", true, raeume); err != nil {
		t.Fatal(err)
	}
	s.napi.Whoami = func(b string) (string, bool) { return b, slices.Contains([]string{"anna", "ben", "mia"}, b) }
	s.napi.Validate = func(_ context.Context, b string) bool { _, ok := s.napi.Whoami(b); return ok }
	s.napi.Kind = s.kinderListe.Ist
	h := routes(s)
	return s, fake, func(art, pfad, wer, ip, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(art, "https://www.example.org"+pfad, strings.NewReader(body))
		r.Header.Set("X-Forwarded-For", ip)
		if strings.HasPrefix(pfad, "/napi/") {
			r.Header.Set("Authorization", "Bearer "+wer)
		} else {
			r.Header.Set("X-Homes-Proxy", "vorn")
			r.Header.Set("Remote-User", wer)
			r.Header.Set("Origin", "https://www.example.org")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
}

const daheimIP, draussenIP = "192.168.1.20", "198.51.100.7"

// Every route of Homes, asked by a child: what testdata/kind_wege.golden
// lists answers, everything else refuses. A new route is not a child's until
// somebody writes it there and in pages.kindWege.
func TestEinKindHatNurDieseWege(t *testing.T) {
	s, _, _ := kindHaus(t)
	var err error
	if s.haVerbunden, err = haapp.VerbundenIn(t.TempDir(), ""); err != nil {
		t.Fatal(err)
	}
	s.haAusweis = haPersonen(false, s.haVerbunden, &s.napi)
	asked := ""
	rs := slices.Clone(tabelle(s))
	offen := []string{}
	for i := range rs {
		rs[i].Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { asked = "ja" })
	}
	for _, r := range napi.Routen(s.napi) {
		r.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { asked = "ja" })
		rs = append(rs, r)
	}
	h := aufstellen(s, slices.DeleteFunc(slices.Clone(rs), func(r modul.Route) bool { return r.Muster == "/napi/" }))
	frag := func(wer, muster string) bool {
		art, pfad, ok := strings.Cut(muster, " ")
		if !ok {
			art, pfad = "GET", muster
		}
		pfad = strings.NewReplacer("{$}", "", "{", "x", "}", "", "...", "").Replace(pfad)
		r := httptest.NewRequest(art, "https://www.example.org"+pfad, nil)
		for k, v := range map[string]string{"X-Homes-Proxy": "vorn", "Remote-User": wer, "Authorization": "Bearer " + wer, "Origin": "https://www.example.org"} {
			r.Header.Set(k, v)
		}
		if wer == "anna" {
			r.Header.Set("Remote-Groups", "admins")
		}
		asked = ""
		h.ServeHTTP(httptest.NewRecorder(), r)
		return asked != ""
	}
	for _, r := range rs {
		if r.Muster == "/napi/" || r.Klasse == modul.Offen || r.Klasse == modul.Intern { // a code, a token or a key decides, not the person
			continue
		}
		if !frag("anna", r.Muster) {
			t.Error(r.Muster, "does not answer an admin: this test sees nothing there")
		}
		wege := []string{r.Muster}
		if !strings.Contains(r.Muster, " ") { // any method: a page and its form
			wege = []string{"GET " + r.Muster, "POST " + r.Muster, "DELETE " + r.Muster}
		}
		for _, w := range wege {
			if frag("mia", w) {
				offen = append(offen, string(r.Klasse)+" "+w)
			}
		}
	}
	slices.Sort(offen)
	got, datei := strings.Join(slices.Compact(offen), "\n")+"\n", filepath.Join("testdata", "kind_wege.golden")
	if os.Getenv("UPDATE_GOLDEN") != "" {
		os.WriteFile(datei, []byte(got), 0o644)
	}
	if want, _ := os.ReadFile(datei); string(want) != got {
		t.Errorf("what a child reaches changed; if it is meant, UPDATE_GOLDEN=1:\n%s", got)
	}
}

// A child switches what stands in its rooms, and only at home; a door, a
// garage and a lock never, and of the rest of the house it does not even see
// that it is there.
func TestEinKindSchaltetNurSeineRaeumeUndNurDaheim(t *testing.T) {
	s, fake, frag := kindHaus(t, "Kinderzimmer")
	ruf := func(wer, ip, id, dienst string) int {
		return frag("POST", "/napi/ha/call", wer, ip, `{"entity_id":"`+id+`","service":"`+dienst+`","confirmed":true}`).Code
	}
	if c := ruf("mia", daheimIP, "light.sterne", "light.turn_off"); c != 200 || len(fake.Calls()) != 1 {
		t.Fatal("its own lamp:", c, fake.Calls())
	}
	if c := ruf("mia", daheimIP, "cover.rollo", "cover.close_cover"); c != 200 || len(fake.Calls()) != 2 {
		t.Fatal("its own blind:", c)
	}
	for _, x := range [][3]string{
		{daheimIP, "light.herd", "light.turn_off"}, {daheimIP, "media_player.kueche", "media_player.media_play"},
		{daheimIP, "lock.schrank", "lock.unlock"}, {daheimIP, "cover.garage", "cover.open_cover"},
		{draussenIP, "light.sterne", "light.turn_off"},
	} {
		if c := ruf("mia", x[0], x[1], x[2]); c < 400 || len(fake.Calls()) != 2 {
			t.Errorf("%v: %d %v", x, c, fake.Calls())
		}
	}
	for _, p := range []string{"/napi/geraete", "/napi/portal/active", "/napi/portal/start/addable"} {
		if w := frag("GET", p, "mia", daheimIP, ""); w.Code != 200 || strings.Contains(w.Body.String(), "herd") || strings.Contains(w.Body.String(), "garage") || strings.Contains(w.Body.String(), "schrank") {
			t.Error(p, w.Code, w.Body)
		}
		if w := frag("GET", p, "ben", daheimIP, ""); !strings.Contains(w.Body.String(), "herd") {
			t.Error(p, "hides the kitchen from the family too:", w.Code, w.Body)
		}
	}
	if w := frag("GET", "/napi/geraete", "mia", daheimIP, ""); !strings.Contains(w.Body.String(), "light.sterne") {
		t.Error("its own room is not there:", w.Body)
	}
	if w := frag("GET", "/napi/portal/state?entity_id=light.herd", "mia", daheimIP, ""); w.Code != 404 {
		t.Error("asked by its name:", w.Code)
	}
	if w := frag("GET", "/napi/hoeren/lautsprecher", "mia", daheimIP, ""); w.Code != 200 || strings.Contains(w.Body.String(), "kueche") {
		t.Error("the speakers:", w.Code, w.Body)
	}
	if c := ruf("ben", daheimIP, "light.herd", "light.turn_off"); c != 200 {
		t.Error("the family is held too:", c)
	}
	if err := s.kinderListe.Setzen("mia", false, nil); err != nil {
		t.Fatal(err)
	}
	if c := ruf("mia", daheimIP, "light.herd", "light.turn_on"); c != 200 {
		t.Error("the family's again, and still held:", c)
	}
	if err := s.kinderListe.Setzen("anna", true, nil); err != nil {
		t.Fatal(err)
	}
	if w := frag("GET", "/napi/mitbewohner", "anna", daheimIP, ""); w.Code == 404 {
		t.Error("an admin was locked out by the list")
	}
}

// What the app draws itself from: a child's phone gets its three things, and
// no trace of anything to wish for.
func TestDieAppEinesKindes(t *testing.T) {
	_, _, frag := kindHaus(t, "Kinderzimmer")
	var k modul.Kann
	if w := frag("GET", "/napi/kann", "mia", daheimIP, ""); json.Unmarshal(w.Body.Bytes(), &k) != nil || !k.Kind {
		t.Fatal(w.Code, w.Body)
	}
	ids := []string{}
	for _, b := range k.Bereiche {
		ids = append(ids, b.ID)
	}
	if got := strings.Join(ids, " "); got != "start geraete einkauf hoeren musik podcasts homes" {
		t.Error(got)
	}
	if len(k.App.Mehr)+len(k.App.Teilen)+len(k.App.Konto)+len(k.App.Sicherung) != 0 || k.AppsURL != "" {
		t.Errorf("%+v %q", k.App, k.AppsURL)
	}
	var b modul.Kann
	if w := frag("GET", "/napi/kann", "ben", daheimIP, ""); json.Unmarshal(w.Body.Bytes(), &b) != nil || b.Kind || len(b.Bereiche) <= len(k.Bereiche) {
		t.Error("the family's app changed:", w.Body)
	}
	for _, p := range []string{"/", "/start"} {
		if w := frag("GET", p, "mia", daheimIP, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "App") {
			t.Error(p, w.Code)
		}
	}
	if w := frag("GET", "/kontakte", "mia", daheimIP, ""); w.Code != 403 || !strings.Contains(w.Body.String(), "nicht zu deinem Zugang") {
		t.Error(w.Code, w.Body)
	}
}

// A list that cannot be read lets in only admins: forgetting a limit would open the house.
func TestOhneLesbareListeKommenNurAdminsHinein(t *testing.T) {
	s, _, _ := kindHaus(t)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "kinder.json"), []byte("{"), 0o600)
	s.kinderListe = kinder.In(dir)
	h := routes(s)
	for wer, will := range map[string]bool{"anna": true, "ben": false, "mia": false} {
		r := httptest.NewRequest("GET", "/napi/whoami", nil)
		r.Header.Set("Authorization", "Bearer "+wer)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if (w.Code == 200) != will || !will && w.Code != 503 {
			t.Error(wer, w.Code, w.Body)
		}
	}
}

// The other way in, Home Assistant's menu, has the same guard: recognised by
// the household's sign-in, a child gets its three things and nothing else.
func TestEinKindImMenueVonHomeAssistant(t *testing.T) {
	const key = "ein-langer-schluessel-fuer-beide"
	s, fake, _ := kindHaus(t, "Kinderzimmer")
	liste := filepath.Join(t.TempDir(), "kennungen.json")
	os.WriteFile(liste, []byte(`{"nr-m":"mia","nr-b":"ben"}`), 0o644)
	var err error
	if s.haVerbunden, err = haapp.VerbundenIn(t.TempDir(), liste); err != nil {
		t.Fatal(err)
	}
	s.haAusweis = haPersonen(false, s.haVerbunden, &s.napi)
	_, dahinter := haGetrennt(tabelle(s), false)
	tuer, err := haBruecke(s, key, dahinter, func(string) bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	dort := func(art, pfad, nr, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(art, "http://homes:8653"+pfad, strings.NewReader(body))
		for k, v := range map[string]string{"X-Homes-Schluessel": key, "X-Remote-User-Id": "id-" + nr, haapp.Nummer: nr, "X-Forwarded-For": daheimIP, "X-Forwarded-Host": "home.example.org", "Origin": "https://home.example.org", "Content-Type": "application/x-www-form-urlencoded"} {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		tuer.ServeHTTP(w, r)
		return w
	}
	for _, p := range []string{"/", "/raeume", "/napi/einkauf"} {
		if w := dort("GET", p, "nr-m", ""); w.Code != 200 {
			t.Error(p, w.Code, w.Body)
		}
	}
	if w := dort("GET", "/raeume", "nr-m", ""); !strings.Contains(w.Body.String(), "light.sterne") || strings.Contains(w.Body.String(), "light.herd") {
		t.Error("its rooms:", w.Body)
	}
	if w := dort("GET", "/raeume", "nr-b", ""); !strings.Contains(w.Body.String(), "light.herd") {
		t.Error("the family's rooms:", w.Body)
	}
	for _, p := range []string{"/napi/kontakte", "/napi/notizen", "/napi/dokumente", "/napi/energie", "/napi/archiv"} {
		if w := dort("GET", p, "nr-m", ""); w.Code == 200 {
			t.Error(p, "answers a child")
		}
	}
	for id, tun := range map[string]string{"light.herd": "light.turn_off", "lock.schrank": "lock.unlock", "cover.garage": "cover.open_cover"} {
		if w := dort("POST", "/raeume", "nr-m", `{"id":"`+id+`","tun":"`+tun+`"}`); w.Code < 400 || len(fake.Calls()) != 0 {
			t.Error(id, "switched from the menu:", w.Code, fake.Calls())
		}
	}
	if w := dort("POST", "/raeume", "nr-m", `{"id":"light.sterne","tun":"light.turn_off"}`); w.Code != 200 || len(fake.Calls()) != 1 {
		t.Error("its own lamp from the menu:", w.Code, w.Body)
	}
}
