package pages

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// owner 2026-12-26: searching is the same everywhere — one field with the
// magnifier, no „Suchen“ button, what is found in one place.
func TestSucheIstUeberallGleich(t *testing.T) {
	_, docs := dokSucheCfg(t)
	_, contacts := calendar(t)
	nd := notesDir(t, map[string]time.Duration{"Einkaufsliste": time.Hour})
	for path, body := range map[string]string{
		"/notizen":   seiteVon(t, StartConfig{Notes: nd}, "/notizen"),
		"/rezepte":   seiteVon(t, StartConfig{Notes: rezeptNotes(t)}, "/rezepte"),
		"/dokumente": getDokumente(docs, "/dokumente", nil).Body.String(),
		"/kontakte":  seiteVon(t, StartConfig{Contacts: contacts}, "/kontakte"),
	} {
		if strings.Contains(body, ">Suchen</button>") {
			t.Errorf("%s has a button for it", path)
		}
		if strings.Contains(body, "<input type=search") != strings.Contains(body, "<span class=field>"+lupe) {
			t.Errorf("%s: a search field of its own", path)
		}
		if path != "/kontakte" {
			mustContain(t, body, "<form class=suche method=get", "<div id=treffer data-fehler=", "window.homesSuche")
		}
	}
}

func seiteVon(t *testing.T, cfg StartConfig, path string) string {
	t.Helper()
	page := map[string]func(StartConfig) string{
		"/notizen":  func(c StartConfig) string { _, b, _ := familyPage(t, Notizen, c, "GET", path, "family"); return b },
		"/rezepte":  func(c StartConfig) string { _, b, _ := familyPage(t, Rezepte, c, "GET", path, "family"); return b },
		"/kontakte": func(c StartConfig) string { _, b, _ := familyPage(t, Kontakte, c, "GET", path, "family"); return b },
	}[path]
	return page(cfg)
}

// The head is large from outside Homes and small from one of its own pages;
// the area's sign has the area's colour.
func TestKopfGrossVonAussen(t *testing.T) {
	r := httptest.NewRequest("GET", "http://www.box.test/dokumente/suche?q=x", nil)
	mustContain(t, zurueckZuStart(r), `<header class="head large">`, "Homes</span>", `class="sign paper"`)
	r.Header.Set("Referer", "http://www.box.test/start")
	mustNotContain(t, zurueckZuStart(r), "large", "class=home")
	r.Header.Set("Referer", "https://anderswo.test/")
	mustContain(t, zurueckZuStart(r), "head large")
}
