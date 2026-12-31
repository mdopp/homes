package napi

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/gesehen"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/notes"
)

// Wishes stand on Hören and Sehen, all kinds on one list, and never under
// Einkauf; the recipes come with their ingredients (owner 2026-12-24).
func TestWuenscheUndRezepte(t *testing.T) {
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	l := einkauf.Open(&caldav.Client{URL: dav.URL, User: "homes", Password: "pw"})
	if err := l.Ensure(t.Context()); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "rezepte"), 0o755)
	os.WriteFile(filepath.Join(dir, "rezepte", "waffeln.md"), []byte("---\nart: rezept\n---\n# Waffeln\n\n*Für 4 Portionen*\n\n## Zutaten\n\n- 500 g Mehl\n- 10 Eier\n"), 0o644)
	nd, err := notes.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	h := Handler(Config{Validate: StaticValidator([]string{"anna", "ben"}), Whoami: func(b string) (string, bool) { return b, b != "" }, MusicInbox: t.TempDir(),
		Gesehen: &gesehen.Service{DAV: l.DAV.(*caldav.Client)}, Haushalt: haushalt.Config{Einkauf: l, Notes: nd, Wuensche: &einkauf.Wuensche{Listen: l}}})
	ruf := func(wer, method, path, body string, out any) int {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+wer)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
		}
		return rec.Code
	}
	var a wunschAntwort
	for _, b := range []string{`{"tun":"dazu","titel":"Wanda - Amore","art":"Musik"}`, `{"tun":"dazu","titel":"Arrival","art":"Film"}`} {
		if code := ruf("anna", "POST", "/napi/wuensche", b, &a); code != 200 || a.Satz == "" {
			t.Fatalf("%d %+v", code, a)
		}
	}
	var m musikAntwort
	ruf("ben", "GET", "/napi/musik", "", &m) // the household's: ben sees anna's
	if w := m.Wuensche; w == nil || len(w.Zeilen) != 2 || strings.Join(w.Arten, ",") != "Musik,Film,Serie,Buch" ||
		w.Zeilen[0].Titel != "Wanda – Amore" || w.Zeilen[0].Text != "Musik · von anna" || w.Zeilen[0].Pfad == "" ||
		w.Zeilen[1].Titel != "Arrival" || w.Zeilen[1].Text != "Film · von anna" || w.Zeilen[1].Pfad != "" {
		t.Fatalf("%+v", w)
	}
	var g gesehenAntwort
	if ruf("ben", "GET", "/napi/gesehen", "", &g); g.Wuensche == nil || !reflect.DeepEqual(g.Wuensche, m.Wuensche) { // the same list on Sehen
		t.Errorf("%+v", g.Wuensche)
	}
	film := m.Wuensche.Zeilen[1]
	for tun, n := range map[string]int{"haken": 1} {
		if ruf("ben", "POST", "/napi/wuensche", `{"tun":"`+tun+`","liste":"`+film.Liste+`","id":"`+film.ID+`"}`, &a); len(a.Wuensche.Zeilen) != n {
			t.Errorf("%s: %+v", tun, a.Wuensche)
		}
	}
	if ruf("ben", "POST", "/napi/wuensche", `{"tun":"offen","liste":"`+film.Liste+`","id":"`+film.ID+`"}`, &a); len(a.Wuensche.Zeilen) != 2 {
		t.Errorf("not back: %+v", a.Wuensche)
	}
	var nein map[string]any
	for _, b := range []string{`{"tun":"dazu","titel":" ","art":"Musik"}`, `{"tun":"haken","liste":"einkauf","id":"x"}`} {
		if code := ruf("anna", "POST", "/napi/wuensche", b, &nein); code != 400 {
			t.Errorf("%s: %d %v", b, code, nein)
		}
	}
	var e einkaufAntwort
	if ruf("anna", "GET", "/napi/einkauf", "", &e); len(e.Listen) != 1 || e.Listen[0].ID != "einkauf" {
		t.Errorf("Einkauf has the wishes too: %+v", e.Listen)
	}
	var rs struct{ Rezepte []rezept }
	if ruf("anna", "GET", "/napi/rezepte", "", &rs); len(rs.Rezepte) != 1 || rs.Rezepte[0].Titel != "Waffeln" || rs.Rezepte[0].Portionen != 4 ||
		strings.Join(rs.Rezepte[0].Zutaten, "|") != "500 g Mehl|10 Eier" || !strings.HasSuffix(rs.Rezepte[0].Pfad, "waffeln.md") {
		t.Errorf("%+v", rs)
	}
}
