package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/modul"
)

// Beside Home Assistant, under Laib, its menu gets a person's everyday pages
// and nothing of an admin's; who comes without a name both know gets nothing,
// and the pages behind Homes' own login do not change by it.
func TestTheMenuBesideHomeAssistant(t *testing.T) {
	s := leafSite(t)
	s.dataDir = t.TempDir()
	s.napi.Einrichtung.Admins = einrichten.OpenAdmins(t.TempDir())
	var err error
	if s.anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	s.haAusweis = haPersonen(true, &s.napi)
	vorher := len(tabelle(s))
	s.haNeben = true
	vorne, nebenan := haGetrennt(s, tabelle(s))
	h := haNeben("ein-langer-schluessel-fuer-beide", s, nebenan)
	frag := func(pfad, name string, kopf map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "http://homes:8653"+pfad, nil)
		r.Header.Set("X-Homes-Schluessel", "ein-langer-schluessel-fuer-beide")
		r.Header.Set("X-Remote-User-Name", name)
		r.Header.Set("X-Remote-User-Groups", haapp.Admins)
		r.Header.Set("X-Forwarded-For", "192.168.1.20")
		for k, v := range kopf {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := frag("/", "anna", map[string]string{"X-Homes-Schluessel": "falsch"}); w.Code != http.StatusForbidden {
		t.Error("a wrong key:", w.Code)
	}
	if w := frag("/", "", map[string]string{"X-Remote-User-Id": "0123", "Remote-User": "anna"}); w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "Familienkonto") {
		t.Error("nobody known:", w.Code, w.Body)
	}
	w := frag("/", "anna", nil)
	if w.Code != 200 || strings.Contains(w.Body.String(), `href="#personen"`) || strings.Contains(w.Body.String(), `href="#gaeste"`) {
		t.Error("the page:", w.Code, "with an admin's tiles")
	}
	for _, p := range []string{"/personen", "/dienste", "/displays", "/wahl", "/../box", "/../napi/kann"} {
		if w := frag(p, "anna", nil); w.Code == 200 {
			t.Error(p, "is there for everybody")
		}
	}
	if w := frag("/napi/einkauf", "anna", nil); w.Code != 200 {
		t.Error("the list:", w.Code, w.Body)
	}
	if w := frag("/napi/notizen", "anna", nil); w.Code != 200 {
		t.Error("the notes:", w.Code, w.Body)
	}
	var m struct{ Menue []haapp.Punkt }
	if json.Unmarshal(frag("/bereit", "", nil).Body.Bytes(), &m); len(m.Menue) == 0 {
		t.Error("no menu")
	}
	for _, p := range m.Menue {
		if (p.Link == "") == (len(p.Teile) == 0) || p.Name == "" || p.Bild == "" || p.Pfad == "laib" && !p.Admin {
			t.Errorf("%+v", p)
		}
	}
	if len(vorne) != vorher {
		t.Error("the other door changed:", vorher, len(vorne))
	}
	for _, r := range vorne {
		if strings.Contains(r.Muster, haapp.Pfad) {
			t.Error(r.Muster, "behind Homes' own login", r.Klasse == modul.Person)
		}
	}
}
