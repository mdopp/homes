package napi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/haushalt"
)

// einkaufBox is a box with the household's list and one of anna's own; each
// bearer is its person's phone (chef: an admin).
func einkaufBox(t *testing.T) (http.Handler, *davfake.Server) {
	t.Helper()
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	dav.AddPrincipal("anna")
	l := einkauf.Open(&caldav.Client{URL: dav.URL, User: "homes", Password: "pw"})
	if err := l.Ensure(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := l.DAV.MakeList(t.Context(), "anna", "geschenke", "Geschenke"); err != nil {
		t.Fatal(err)
	}
	return Handler(Config{Validate: StaticValidator([]string{"anna", "ben", "chef"}), Whoami: func(b string) (string, bool) { return b, true },
		Haushalt: haushalt.Config{Einkauf: l}}), dav
}

func einkaufRuf(t *testing.T, h http.Handler, wer, body string) (int, einkaufAntwort) {
	t.Helper()
	method := "GET"
	if body != "" {
		method = "POST"
	}
	req := httptest.NewRequest(method, "/napi/einkauf", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+wer)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out einkaufAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	return rec.Code, out
}

// Each person's phone has the household's list and their own; nobody else's,
// an admin's neither.
func TestEinkaufPerViewer(t *testing.T) {
	h, _ := einkaufBox(t)
	code, out := einkaufRuf(t, h, "anna", `{"aenderungen":[
		{"id":"op-0000001","liste":"einkauf","was":"dazu","zeile":"zeile-0001","text":"Milch"},
		{"id":"op-0000002","liste":"anna/liste-geschenke","was":"dazu","zeile":"zeile-0002","text":"Buch"},
		{"id":"op-0000003","liste":"einkauf","was":"haken","zeile":"zeile-0001"}]}`)
	if code != 200 || !slices.Equal(out.Getan, []string{"op-0000001", "op-0000002", "op-0000003"}) || len(out.Abgelehnt) != 0 {
		t.Fatalf("%d %+v", code, out)
	}
	for wer, want := range map[string]string{"anna": "einkauf,anna/liste-geschenke", "ben": "einkauf", "chef": "einkauf"} {
		code, out := einkaufRuf(t, h, wer, "")
		var ids []string
		for _, l := range out.Listen {
			ids = append(ids, l.ID)
			if l.Meine != strings.HasPrefix(l.ID, wer+"/") {
				t.Errorf("%s: %+v", wer, l)
			}
		}
		if code != 200 || strings.Join(ids, ",") != want || out.Rezepte != "" {
			t.Errorf("%s sees %v (%d), want %s", wer, ids, code, want)
		}
		if z := out.Listen[0].Zeilen; len(z) != 1 || z[0] != (einkaufZeile{ID: "zeile-0001", Text: "Milch", Erledigt: true}) {
			t.Errorf("%s: %+v", wer, z)
		}
	}
	// ben cannot write onto anna's: refused in words, and the change after it is done
	code, out = einkaufRuf(t, h, "ben", `{"aenderungen":[
		{"id":"op-0000004","liste":"anna/liste-geschenke","was":"weg","zeile":"zeile-0002"},
		{"id":"op-0000005","liste":"einkauf","was":"offen","zeile":"zeile-0001"}]}`)
	if code != 200 || len(out.Abgelehnt) != 1 || out.Abgelehnt[0] != (abgelehnt{"op-0000004", "Diese Liste gibt es nicht mehr."}) || !slices.Equal(out.Getan, []string{"op-0000005"}) {
		t.Errorf("%d %+v", code, out)
	}
	if _, out := einkaufRuf(t, h, "anna", ""); len(out.Listen[1].Zeilen) != 1 || out.Listen[0].Zeilen[0].Erledigt {
		t.Errorf("%+v", out)
	}
}

// Radicale away: a sentence, and nothing said done that is not.
func TestEinkaufWhenRadicaleIsAway(t *testing.T) {
	h, dav := einkaufBox(t)
	dav.Close()
	if code, out := einkaufRuf(t, h, "anna", ""); code != 503 || out.Fehler == "" || out.Listen != nil {
		t.Errorf("%d %+v", code, out)
	}
	code, out := einkaufRuf(t, h, "anna", `{"aenderungen":[{"id":"op-0000001","liste":"einkauf","was":"dazu","zeile":"zeile-0001","text":"Milch"}]}`)
	if code != 503 || out.Fehler == "" || out.Getan != nil || out.Abgelehnt != nil {
		t.Errorf("%d %+v", code, out)
	}
	if code, out := einkaufRuf(t, h, "anna", "kein json"); code != 400 || out.Fehler == "" {
		t.Errorf("%d %+v", code, out)
	}
}
