package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/reitti"
)

// Home Assistant's menu gets a person's everyday pages and nothing of an
// admin's. Who somebody is, they say themselves, signed in to Homes; the
// pages behind Homes' own login do not change by it.
func TestTheEntriesInHomeAssistantsMenu(t *testing.T) {
	const key = "ein-langer-schluessel-fuer-beide"
	s := leafSite(t)
	s.proxySecret, s.publicURL, s.laibURL = "vorn", "https://www.example.org", "https://laib.example"
	s.napi.Einrichtung.Admins = einrichten.OpenAdmins(t.TempDir())
	s.napi.Einrichtung.SahAdmin("anna", true)
	ohne, liste := len(tabelle(s)), filepath.Join(t.TempDir(), "kennungen.json")
	var err error
	if s.haVerbunden, err = haapp.VerbundenIn(t.TempDir(), liste); err != nil {
		t.Fatal(err)
	}
	s.haAusweis = haPersonen(false, s.haVerbunden, &s.napi)
	gone := map[string]bool{}
	vorne, dahinter := haGetrennt(tabelle(s), s.alsApp)
	tuer, err := haBruecke(s, key, dahinter, func(l string) bool { return gone[l] })
	if err != nil {
		t.Fatal(err)
	}
	dort := func(art, pfad, id string, kopf ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(art, "http://homes:8653"+pfad, strings.NewReader("{}"))
		for k, v := range map[string]string{"X-Homes-Schluessel": key, "X-Remote-User-Id": id, "X-Remote-User-Name": "anna", "X-Remote-User-Display-Name": "Anna <b>", "X-Remote-User-Groups": haapp.Admins, "X-Forwarded-For": "192.168.1.20", "X-Forwarded-Host": "home.example.org", "Origin": "https://home.example.org"} {
			r.Header.Set(k, v)
		}
		for i := 0; i < len(kopf); i += 2 {
			r.Header.Set(kopf[i], kopf[i+1])
		}
		w := httptest.NewRecorder()
		tuer.ServeHTTP(w, r)
		return w
	}
	if w := dort("GET", "/", "id-a", "X-Homes-Schluessel", "falsch"); w.Code != http.StatusForbidden {
		t.Error("a wrong key:", w.Code)
	}
	if w := dort("GET", "/napi/einkauf", "id-a"); w.Code != http.StatusForbidden {
		t.Error("taken by the name:", w.Code)
	}
	if w := dort("GET", "/", ""); w.Code != http.StatusForbidden {
		t.Error("nobody at all:", w.Code)
	}
	w := dort("GET", "/", "id-a")
	m := regexp.MustCompile(`https://www\.example\.org/ha-verbinden\?code=([A-Z0-9]+)`).FindStringSubmatch(w.Body.String())
	if w.Code != 200 || m == nil {
		t.Fatal("no question who this is:", w.Code, w.Body)
	}
	vorn := routes(s)
	hier := func(art, pfad, wer string, form url.Values) *httptest.ResponseRecorder {
		r := httptest.NewRequest(art, "https://www.example.org"+pfad, strings.NewReader(form.Encode()))
		r.Header.Set("X-Homes-Proxy", "vorn")
		r.Header.Set("Origin", "https://www.example.org")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if wer != "" {
			r.Header.Set("Remote-User", wer)
		}
		w := httptest.NewRecorder()
		vorn.ServeHTTP(w, r)
		return w
	}
	if w := hier("GET", "/ha-verbinden?code="+m[1], "", nil); w.Code != http.StatusForbidden {
		t.Error("the question without a login:", w.Code)
	}
	if w := hier("GET", "/ha-verbinden?code="+m[1], "anna", nil); w.Code != 200 || !strings.Contains(w.Body.String(), "Anna &lt;b&gt;") || s.haVerbunden.Hat("anna") {
		t.Error("the question:", w.Code, w.Body)
	}
	if w := hier("POST", "/ha-verbinden", "anna", url.Values{"code": {m[1]}}); w.Code != 200 || !strings.Contains(w.Body.String(), "Fertig") {
		t.Error("the yes:", w.Code, w.Body)
	}
	if w := hier("POST", "/ha-verbinden", "ben", url.Values{"code": {m[1]}}); w.Code != http.StatusGone {
		t.Error("the same code again:", w.Code)
	}
	if w := dort("GET", "/", "id-a"); w.Code != 200 || !strings.Contains(w.Body.String(), `href="#einkauf"`) {
		t.Error("the page:", w.Code)
	}
	for _, p := range []string{"/napi/einkauf", "/napi/notizen", "/napi/kontakte"} {
		if w := dort("GET", p, "id-a"); w.Code != 200 {
			t.Error(p, w.Code, w.Body)
		}
	}
	// anna is an admin of the box; by this way she is not
	for _, p := range []string{"/napi/gaeste", "/napi/mitbewohner", "/napi/kann", "/napi/anzeigen", "/napi/hoeren/lautsprecher", "/napi/raeume", "/personen", "/../box", "/../einstellungen", "/../napi/gaeste", "/ha-verbinden"} {
		if w := dort("GET", p, "id-a"); w.Code != http.StatusNotFound {
			t.Error(p, "answers", w.Code)
		}
	}
	if w := dort("POST", "/napi/einkauf", "id-a", "Origin", "https://boese.example"); w.Code != http.StatusForbidden {
		t.Error("another site changes the list:", w.Code)
	}
	gone["anna"] = true
	if w := dort("GET", "/napi/einkauf", "id-a"); w.Code != http.StatusForbidden {
		t.Error("removed from the household, and still in:", w.Code)
	}
	gone["anna"] = false
	if w := hier("POST", "/ha-verbinden", "anna", url.Values{"tun": {"trennen"}}); w.Code != 200 || dort("GET", "/napi/einkauf", "id-a").Code != http.StatusForbidden {
		t.Error("ended, and still in")
	}
	// the household's sign-in names ben by his number: no question; anna ended it, so she is asked
	os.WriteFile(liste, []byte(`{"nr-a":"anna","nr-b":"ben"}`), 0o644)
	if w := dort("GET", "/napi/einkauf", "id-b", haapp.Nummer, "nr-b"); w.Code != 200 {
		t.Error("the sign-in's word does not count:", w.Code)
	}
	if w := dort("GET", "/napi/einkauf", "id-a", haapp.Nummer, "nr-a"); w.Code != http.StatusForbidden {
		t.Error("ended, and in by the number:", w.Code)
	}
	if w := dort("GET", "/", "id-c", haapp.Nummer, "nr-c"); !strings.Contains(w.Body.String(), "von allein") {
		t.Error("somebody new is not told to wait:", w.Body)
	}
	gone["ben"] = true
	if w := dort("GET", "/napi/einkauf", "id-b", haapp.Nummer, "nr-b"); w.Code != http.StatusForbidden {
		t.Error("removed from the household, and in by the number:", w.Code)
	}
	var me struct{ Menue []haapp.Punkt }
	if json.Unmarshal(dort("GET", "/bereit", "").Body.Bytes(), &me); len(me.Menue) < 4 {
		t.Error("the menu:", me.Menue)
	}
	for _, p := range me.Menue {
		if (p.Link == "") == (len(p.Teile) == 0) || p.Name == "" || p.Bild == "" || slices.Contains([]string{"laib", "homes-setup"}, p.Pfad) != p.Admin {
			t.Errorf("%+v", p)
		}
	}
	for _, r := range vorne {
		if strings.Contains(r.Muster, haapp.Pfad) {
			t.Error(r.Muster, "behind Homes' own login")
		}
	}
	if len(vorne) != ohne+2 {
		t.Error("the other door changed:", ohne, len(vorne))
	}
}

// The menu offers no recipes where no shopping list is: their page would say so.
func TestNoRecipesInTheMenuWithoutAShoppingList(t *testing.T) {
	s := leafSite(t)
	for _, mit := range []bool{true, false} {
		if !mit {
			s.hh.Einkauf = nil
		}
		got := slices.ContainsFunc(haMenue(s), func(p haapp.Punkt) bool { return slices.Contains(p.Teile, "rezepte") })
		if got != mit {
			t.Errorf("a shopping list %v: recipes offered %v", mit, got)
		}
	}
}

// Photos and places open their own pages, and only where the house has them.
func TestPhotosAndPlacesInTheMenuAreLinks(t *testing.T) {
	s := leafSite(t)
	s.gesichter, s.napi.Reitti = &gesichter.Gesichter{Web: "https://photos.example"}, &reitti.Reitti{PublicURL: "https://reitti.example"}
	links := func() (out []string) {
		for _, p := range haMenue(s) {
			if p.Link != "" && !p.Admin && p.Pfad != "sehen" {
				out = append(out, p.Name+" "+p.Link)
			}
		}
		return out
	}
	if got := links(); !slices.Equal(got, []string{"Fotos https://photos.example", "Wo ich war https://reitti.example"}) {
		t.Error(got)
	}
	film := func() bool {
		return slices.ContainsFunc(haMenue(s), func(p haapp.Punkt) bool { return p.Pfad == "sehen" && p.Link == "https://media.example.org" })
	}
	if s.domain = "example.org"; film() != (s.napi.Sammlung != nil) {
		t.Error("films offered by a house without Jellyfin, or missing")
	}
	s.domain = ""
	if film() {
		t.Error("films without an address")
	}
	s.gesichter, s.napi.Reitti = nil, nil
	if got := links(); len(got) > 0 {
		t.Error("offered without them:", got)
	}
}
