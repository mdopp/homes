package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
	"github.com/mdopp/homes/internal/warten"
	"github.com/mdopp/homes/internal/zugang"
)

// wartenSite is a site whose Laib, board and access requests are fakes:
// michael (the owner) and petra are admins, anna is family; each has a
// paired phone (devM, devP, devA).
func wartenSite(t *testing.T) (site, *laibfake.Laib, *brettfake.Brett) {
	t.Helper()
	s, _, _ := fullSite(t)
	lf := laibfake.New()
	lsrv := lf.Server()
	t.Cleanup(lsrv.Close)
	bf := brettfake.New()
	bsrv := bf.Server()
	t.Cleanup(bsrv.Close)
	ops := &laib.Client{URL: lsrv.URL, Token: "homes"}
	s.ops, s.napi.Laib, s.napi.LaibURL, s.publicURL = ops, ops, s.laibURL, "https://homes.example"
	s.napi.Brett = &brett.Client{URL: bsrv.URL, Key: brettfake.Key}
	s.zugang = &zugang.Store{Path: filepath.Join(t.TempDir(), zugang.Datei)}
	s.napi.Module = logModule(&s)
	q := einrichtung(s, nil, nil)
	q.Admins = einrichten.OpenAdmins(t.TempDir())
	q.SahAdmin("michael", true)
	q.SahAdmin("petra", true)
	q.SahAdmin("anna", false)
	s.napi.Einrichtung = q
	geraete := map[string]string{"devM": "michael", "devP": "petra", "devA": "anna"}
	s.napi.Validate = func(_ context.Context, b string) bool { _, ok := geraete[b]; return ok }
	s.napi.Whoami = func(b string) (string, bool) { p, ok := geraete[b]; return p, ok }
	s.napi.Wartet = wartenOf(s)
	return s, lf, bf
}

// The owner, 2026-12-11: „Die App sagt mir in der Übersicht, dass 3 Dinge
// auf mich warten … aber wo und welche … finde ich nirgends. … Ein Frontend
// muss immer konsistent sein!“ For the same state every surface says
// warten.Fuer's number — the badge and the notification's line
// (/napi/jetzt), /napi/wartet, Start's row, the list /wartet, the Box
// page, the Aufträge tile's „wartet auf dich“ — per viewer, and at 0
// nothing at all: no row, no line, no badge, no „0“.
func TestEverySurfaceSaysTheOneCount(t *testing.T) {
	s, lf, bf := wartenSite(t)
	lf.Offen = []map[string]any{
		{"id": 848, "actor": "claude", "reason": "Modelltest-Seite kürzer", "status": "open", "card": map[string]any{"summary": "Modelltest bekommt ein Update"}},
		{"id": 849, "actor": "claude", "reason": "Seite weltraum veröffentlichen", "status": "open"},
	}
	if _, err := s.zugang.Annehmen(zugang.Anfrage{Name: "Oma Hilde", Kontakt: "0711 445566"}, "192.0.2.7"); err != nil {
		t.Fatal(err)
	}
	h := routes(s)
	// the board's fake: a question, a failed card, one in Besprechung (his draft: nobody waits on it), one done
	want := map[string]int{"michael": 5, "petra": 5, "anna": 0} // 2 decisions, 1 question, 1 failed card, 1 request
	for _, p := range []string{"michael", "petra", "anna"} {
		st := s.napi.Wartet.Fuer(t.Context(), p, s.napi.Einrichtung.IstAdmin(p))
		if st.Anzahl != want[p] || len(st.Eintraege) != st.Anzahl {
			t.Fatalf("%s: warten.Fuer %d with %d items, want %d: %+v", p, st.Anzahl, len(st.Eintraege), want[p], st)
		}
		if p != "anna" && st.Satz != "2 Entscheidungen in der Inbox · 1 Frage auf dem Auftragsbrett · 1 gescheiterter Auftrag · 1 Anfrage in Homes" {
			t.Errorf("%s: the parts in words: %q", p, st.Satz)
		}
		jedeOberflaeche(t, s, h, p, st)
	}
	// the same items gone: every surface says nothing
	lf.Offen = []map[string]any{}
	for _, id := range []string{brettfake.Frage, brettfake.Gescheitert} {
		bf.Archiviere(id)
	}
	for _, a := range must(s.zugang.Offen()) {
		if err := s.zugang.Erledigen(a.ID); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"michael", "petra", "anna"} {
		st := s.napi.Wartet.Fuer(t.Context(), p, s.napi.Einrichtung.IstAdmin(p))
		if st.Anzahl != 0 || st.Satz != "" || len(st.Eintraege) != 0 {
			t.Fatalf("%s: nothing waits, warten.Fuer says %+v", p, st)
		}
		jedeOberflaeche(t, s, h, p, st)
	}
}

// jedeOberflaeche checks each surface against st, the shared function's answer for p.
func jedeOberflaeche(t *testing.T, s site, h http.Handler, p string, st warten.Stand) {
	t.Helper()
	dev := map[string]string{"michael": "devM", "petra": "devP", "anna": "devA"}[p]
	admin := p != "anna"
	// the badge and the notification's line: /napi/jetzt
	var jetzt struct {
		Zeilen []struct{ Art, Text, Seite string }
		Wartet *struct {
			Anzahl, Entscheidungen, Fragen int
			Satz, Liste                    string
		}
	}
	napiJSON(t, h, "/napi/jetzt", dev, &jetzt)
	badge := 0
	if jetzt.Wartet != nil {
		badge = jetzt.Wartet.Anzahl
		if jetzt.Wartet.Entscheidungen+jetzt.Wartet.Fragen != badge { // the app of 2026-12-10 sums the two
			t.Errorf("%s: entscheidungen %d + fragen %d is not anzahl %d", p, jetzt.Wartet.Entscheidungen, jetzt.Wartet.Fragen, badge)
		}
		if jetzt.Wartet.Satz != st.Satz || jetzt.Wartet.Liste != warten.Pfad {
			t.Errorf("%s: jetzt's wartet %+v", p, *jetzt.Wartet)
		}
	} else if admin {
		t.Errorf("%s: an admin without wartet", p)
	}
	if badge != st.Anzahl {
		t.Errorf("%s: the badge %d, warten.Fuer %d", p, badge, st.Anzahl)
	}
	var zeile string
	for _, z := range jetzt.Zeilen {
		if z.Art == "wartet" {
			zeile = z.Text
			if z.Seite != warten.Pfad {
				t.Errorf("%s: the line leads to %q, not the list", p, z.Seite)
			}
		}
	}
	if want := map[bool]string{true: "Wartet auf dich: " + st.Satz}[st.Anzahl > 0]; zeile != want {
		t.Errorf("%s: the notification's line %q, want %q", p, zeile, want)
	}
	// /napi/wartet: the same number and exactly its items
	var liste warten.Stand
	napiJSON(t, h, "/napi/wartet", dev, &liste)
	if liste.Anzahl != st.Anzahl || len(liste.Eintraege) != st.Anzahl || liste.Satz != st.Satz {
		t.Errorf("%s: /napi/wartet %d with %d items, warten.Fuer %d", p, liste.Anzahl, len(liste.Eintraege), st.Anzahl)
	}
	for _, e := range liste.Eintraege {
		if e.Link == "" || e.Titel == "" {
			t.Errorf("%s: an item without its title or its link: %+v", p, e)
		}
	}
	// Start's row
	start := seite(h, "/start/box", p, admin)
	if n := zahlIn(start, `<span class="zahl dringend" data-anzahl>(\d+)</span>`); n != st.Anzahl {
		t.Errorf("%s: Start's row says %d, warten.Fuer %d:\n%s", p, n, st.Anzahl, start)
	}
	if st.Anzahl == 0 && strings.Contains(start, "Wartet auf dich") {
		t.Errorf("%s: Start shows a row while nothing waits", p)
	}
	// the list /wartet: as many items as the number, the number in its title
	l := seite(h, warten.Pfad, p, admin)
	if n := strings.Count(l, "<li data-wartet="); n != st.Anzahl {
		t.Errorf("%s: /wartet lists %d items, warten.Fuer %d", p, n, st.Anzahl)
	}
	if n := zahlIn(l, `<h1>Wartet auf dich <span class=anzahl[^>]*>(\d+)</span>`); n != st.Anzahl {
		t.Errorf("%s: /wartet's title says %d", p, n)
	}
	if st.Anzahl == 0 && !strings.Contains(l, "Gerade wartet nichts auf dich.") {
		t.Errorf("%s: /wartet does not say that nothing waits", p)
	}
	if !admin {
		return // the Box page and the Aufträge are the admins'
	}
	box := seite(h, "/box?ganz=1", p, true)
	if got, want := strings.Contains(box, "Wartet auf dich: "+st.Satz+"</a>"), st.Anzahl > 0; got != want {
		t.Errorf("%s: the Box page's line (want %v) for %q", p, want, st.Satz)
	}
	tile := bereiche(s, s.napi.Einrichtung.IstAdmin)(t.Context(), p)["auftraege"]
	karten := st.Zahl(warten.Frage) + st.Zahl(warten.Fehler) + st.Zahl(warten.Pruefung)
	if n := zahlIn(tile, `(\d+) warte?n? auf dich`); n != karten {
		t.Errorf("%s: the Aufträge tile %q, the badge's cards %d", p, tile, karten)
	}
}

func napiJSON(t *testing.T, h http.Handler, path, dev string, v any) {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("Authorization", "Bearer "+dev)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), v) != nil {
		t.Fatalf("GET %s as %s → %d %s", path, dev, rec.Code, rec.Body.String())
	}
}

func seite(h http.Handler, path, p string, admin bool) string {
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("X-Homes-Proxy", "geheim")
	req.Header.Set("Remote-User", p)
	req.Header.Set("Remote-Groups", map[bool]string{true: "family,admins", false: "family"}[admin])
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Body.String()
}

// zahlIn is the number re's first group finds in s, 0 without it.
func zahlIn(s, re string) int {
	m := regexp.MustCompile(re).FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
