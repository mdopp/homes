package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"slices"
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

// The owner, 2026-12-11: „Ein Frontend muss immer konsistent sein!“, and
// 2026-12-22: one place, „Für dich“, its orange number the same everywhere.
// His evening of that day: two cards of the board ask him (one is „Wissen“,
// the other stopped with a report and no question), sixteen things for when
// there is time. The badge and the notification's line (/napi/jetzt),
// /napi/wartet, Start's row, the page and the Box page say 2, the board's own
// list labels those two; the tile „Werkstatt“ says no number of them, nothing of the sixteen counts; and at 0
// nothing at all: no number, no line, no badge, no „0“.
func TestEverySurfaceSaysTheOneCount(t *testing.T) {
	s, lf, bf := wartenSite(t)
	lf.Offen = []map[string]any{}
	bf.Leeren()
	var sechzehn []map[string]any
	for i := range 16 {
		sechzehn = append(sechzehn, map[string]any{"id": i + 1, "titel": fmt.Sprint("Für ein andermal ", i+1), "fuer": "admins", "erinnern": "2026-01-01"})
	}
	lf.Aufgaben(sechzehn, nil)
	wissen := bf.Wissen()
	bf.Schreibt(wissen, "werkstatt", "Soll sich jeder Arbeiter das merken?\nwahl: [\"Übernehmen\", \"Weglassen\"]")
	bericht := bf.Karte("Kalender: Schulferien eintragen", "blocked")
	bf.Schreibt(bericht, "werkstatt", "Angehalten von der Werkstatt: seit 15:58 keine Änderung am Arbeitsstand.")
	h := routes(s)
	alle := func(want int, satz string) {
		t.Helper()
		s.ops.ForgetAufgaben()
		for _, p := range []string{"michael", "petra", "anna"} {
			st := s.napi.Wartet.Fuer(t.Context(), "de", p, s.napi.Einrichtung.IstAdmin(p))
			n, wort := want, satz
			if p == "anna" { // none of it is a family member's
				n, wort = 0, ""
			}
			if st.Anzahl != n || len(st.Eintraege) != n || st.Satz != wort {
				t.Fatalf("%s: warten.Fuer %d with %d items %q, want %d %q", p, st.Anzahl, len(st.Eintraege), st.Satz, n, wort)
			}
			jedeOberflaeche(t, s, h, p, st)
		}
	}
	alle(2, "1 Auftrag fragt dich · 1 Auftrag kommt nicht weiter")
	if l := seite(h, warten.Pfad, "michael", true); strings.Count(l, "<li data-zeit=\"aufgabe-") != 16 || !strings.Contains(l, "Der Auftrag kommt nicht weiter. Weiter versuchen oder beenden?") ||
		!strings.Contains(l, "<summary>Mehr</summary><p>Angehalten von der Werkstatt") {
		t.Errorf("the sixteen folded, the report behind Mehr:\n%s", l)
	}

	// with releases and a request too
	lf.Offen = []map[string]any{
		{"id": 848, "actor": "claude", "reason": "Modelltest-Seite kürzer", "status": "open", "card": map[string]any{"summary": "Modelltest bekommt ein Update"}},
		{"id": 849, "actor": "claude", "reason": "Seite weltraum veröffentlichen", "status": "open"},
	}
	if _, err := s.zugang.Annehmen(zugang.Anfrage{Name: "Oma Hilde", Kontakt: "0711 445566"}, "192.0.2.7"); err != nil {
		t.Fatal(err)
	}
	alle(5, "2 Freigaben · 1 Auftrag fragt dich · 1 Auftrag kommt nicht weiter · 1 Anfrage")

	// all answered, „Wissen“ still standing on the board: every surface is quiet
	lf.Offen = []map[string]any{}
	bf.Schreibt(wissen, "werkstatt", "Übernommen. Fertig, es ist nichts mehr offen.")
	bf.Archiviere(bericht)
	for _, a := range must(s.zugang.Offen()) {
		if err := s.zugang.Erledigen(a.ID); err != nil {
			t.Fatal(err)
		}
	}
	alle(0, "")
}

// The old places lead to the one page: a phone's kept notification, a bookmark.
func TestTheOldPlacesLeadToFuerDich(t *testing.T) {
	s, _, _ := wartenSite(t)
	h := routes(s)
	for _, alt := range []string{"/wartet", "/aufgaben", "/aufgaben?nur=box"} {
		req := httptest.NewRequest("GET", alt, nil)
		req.Header.Set("X-Homes-Proxy", "geheim")
		req.Header.Set("Remote-User", "anna")
		req.Header.Set("Remote-Groups", "family")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != warten.Pfad {
			t.Errorf("%s → %d %q", alt, rec.Code, rec.Header().Get("Location"))
		}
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
	if want := map[bool]string{true: "Für dich: " + st.Satz}[st.Anzahl > 0]; zeile != want {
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
	if !strings.Contains(start, "href=/fuer-dich") || st.Anzahl == 0 && strings.Contains(start, "data-anzahl") {
		t.Errorf("%s: Start's row: %s", p, start)
	}
	// the page: as many cards as the number says
	l := seite(h, warten.Pfad, p, admin)
	if n := strings.Count(l, "<article class=karte data-fuer-dich="); n != st.Anzahl {
		t.Errorf("%s: the page lists %d items, warten.Fuer %d", p, n, st.Anzahl)
	}
	if n := zahlIn(l, `<span class=orange data-anzahl>(\d+)</span>`); n != st.Anzahl {
		t.Errorf("%s: the page's number %d", p, n)
	}
	if st.Anzahl == 0 && !strings.Contains(l, "Gerade ") {
		t.Errorf("%s: the page does not say that nothing waits", p)
	}
	// the setup list an older app shows: nothing of it is orange
	var ein struct{ Aufgaben []struct{ Dringend bool } }
	napiJSON(t, h, "/napi/einrichtung", dev, &ein)
	for _, a := range ein.Aufgaben {
		if a.Dringend {
			t.Errorf("%s: a task for another day is urgent in the app: %+v", p, a)
		}
	}
	if !admin {
		return // the Box page and the Aufträge are the admins'
	}
	box := seite(h, "/box?ganz=1", p, true)
	if got, want := strings.Contains(box, "Für dich: "+st.Satz+"</a>"), st.Anzahl > 0; got != want {
		t.Errorf("%s: the Box page's line (want %v) for %q", p, want, st.Satz)
	}
	tile := bereiche(s, s.napi.Einrichtung.IstAdmin)(t.Context(), p)["auftraege"]
	karten := st.Zahl(warten.Frage) + st.Zahl(warten.Fehler) + st.Zahl(warten.Pruefung)
	if tile != "Gerade nichts in Arbeit" { // nothing runs here: the number lives in „Für dich“ alone (2026-12-22)
		t.Errorf("%s: the tile „Werkstatt“ says %q", p, tile)
	}
	// the board's list, as the app labels its cards
	var brettListe struct {
		Karten []struct {
			Stand string
			Ruht  bool
		}
	}
	napiJSON(t, h, "/napi/auftraege", dev, &brettListe)
	n := 0
	for _, k := range brettListe.Karten {
		if slices.Contains([]string{"rueckfrage", "blockiert", "gescheitert", "pruefung"}, k.Stand) && !k.Ruht {
			n++
		}
	}
	if n != karten {
		t.Errorf("%s: the board labels %d cards as his, the badge %d", p, n, karten)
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
