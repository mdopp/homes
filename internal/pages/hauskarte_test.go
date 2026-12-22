package pages

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// hauskarteViewers are the owner, another admin and a family member: the
// house map is everyone's, so each gets the same answer.
var hauskarteViewers = []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}, {"anna", "family"}}

// The house map is the Rundgang's (owner 2026-12-22, ADR 0008): /hauskarte
// answers every viewer the same 302 to its map; a room named is carried as
// its ?raum= (escaped), nothing else is (an old ?etage=, a layer, a sheet:
// the Rundgang reads none of them); HEAD the same; a POST changes nothing.
func TestHauskarteLeitetZumRundgang(t *testing.T) {
	cfg := StartConfig{AppsURL: "https://apps.box.test", Rundgang: true}
	for _, c := range []struct{ target, want string }{
		{HauskartePath, "https://apps.box.test/rundgang/"},
		{HauskartePath + "?raum=kueche", "https://apps.box.test/rundgang/?raum=kueche"},
		{HauskartePath + "?etage=eg&raum=flur", "https://apps.box.test/rundgang/?raum=flur"},
		{HauskartePath + "?etage=eg&wlan=1&sauger=vacuum.robert", "https://apps.box.test/rundgang/"},
		{HauskartePath + "?raum=" + "k%C3%BCche%26x%3D1", "https://apps.box.test/rundgang/?raum=k%C3%BCche%26x%3D1"},
	} {
		for _, v := range hauskarteViewers {
			code, _, h := familyPageAs(t, Hauskarte, cfg, "GET", c.target, v.user, v.groups)
			if code != http.StatusFound || h.Get("Location") != c.want {
				t.Errorf("%s as %s: %d %q, want 302 %q", c.target, v.user, code, h.Get("Location"), c.want)
			}
		}
	}
	if code, _, h := familyPageAs(t, Hauskarte, cfg, "HEAD", HauskartePath+"?raum=bad", "anna", "family"); code != http.StatusFound || h.Get("Location") != "https://apps.box.test/rundgang/?raum=bad" {
		t.Errorf("HEAD: %d %q", code, h.Get("Location"))
	}
	if code, _, h := familyPageAs(t, Hauskarte, cfg, "POST", HauskartePath, "mdopp", "family,admins"); code != http.StatusMethodNotAllowed || h.Get("Location") != "" {
		t.Errorf("POST: %d %q", code, h.Get("Location"))
	}
	if code, _, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"/x", "anna", "family"); code != http.StatusNotFound {
		t.Errorf("/hauskarte/x: %d", code)
	}
}

// Without the apps' address or without the Rundgang on the box, no
// redirect: a page in German says the map is not set up and leads to the
// room list, whose devices switch; an admin also reads what is missing,
// another person not. A phone in English reads it in English.
func TestHauskarteOhneRundgang(t *testing.T) {
	for _, cfg := range []StartConfig{{}, {AppsURL: "https://apps.box.test"}, {Rundgang: true}} {
		for _, v := range hauskarteViewers {
			code, body, h := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?raum=kueche", v.user, v.groups)
			if code != http.StatusOK || h.Get("Location") != "" {
				t.Fatalf("%+v as %s: %d %q", cfg, v.user, code, h.Get("Location"))
			}
			mustContain(t, body, "<h1>Hauskarte</h1>", "Die Hauskarte ist hier noch nicht eingerichtet. Licht und Geräte schaltest du in der Liste der Räume.",
				"<a href=/raeume>Zu den Räumen</a>")
			mustNotContain(t, body, "rundgang/")
			if v.user == "anna" {
				mustNotContain(t, body, "Für Admins", "HOMES_APPS_URL")
			} else {
				mustContain(t, body, "Für Admins: Die Hauskarte ist der Rundgang", "HOMES_APPS_URL", "HOMES_RUNDGANG_TOKEN")
			}
		}
	}
	req := httptest.NewRequest("GET", HauskartePath, nil)
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Accept-Language", "en")
	rec := httptest.NewRecorder()
	Hauskarte(StartConfig{}).ServeHTTP(rec, req)
	mustContain(t, rec.Body.String(), "<h1>House map</h1>", "The house map is not set up here yet.", "<a href=/raeume>To the rooms</a>")
}

// Räume links to the house map only while there is one; the link is the
// same redirect.
func TestRaeumeLinktZurHauskarte(t *testing.T) {
	_, hc := house(t)
	cfg := StartConfig{HA: hc}
	_, raeume, _ := familyPage(t, Raeume, cfg, "GET", "/raeume", "family")
	mustNotContain(t, raeume, "/hauskarte")
	cfg.AppsURL, cfg.Rundgang = "https://apps.box.test", true
	_, raeume, _ = familyPage(t, Raeume, cfg, "GET", "/raeume", "family")
	mustContain(t, raeume, `<a href=/hauskarte>Hauskarte</a>`)
}
