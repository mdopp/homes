package napi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abs"
	"github.com/mdopp/homes/internal/abs/absfake"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/gesehen"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/musik"
	"github.com/mdopp/homes/internal/papierkorb"
	"github.com/mdopp/homes/internal/texte"
)

func jemand(b string) (string, bool) { return b, true }

// ruf asks as wer's phone and reads the answer into out.
func ruf(t *testing.T, h http.Handler, wer, method, pfad, body string, out any) int {
	t.Helper()
	req := httptest.NewRequest(method, pfad, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+wer)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
		t.Fatalf("%s %s: %d %s", method, pfad, rec.Code, rec.Body)
	}
	return rec.Code
}

// Musik on the phone: the files with where they stand for each person; what beets kept back
// goes in again for anyone, is deleted by who uploaded it or an admin only, and comes back.
func TestMusikPerViewer(t *testing.T) {
	inbox, now := t.TempDir(), time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	run := filepath.Join(inbox, "_nicht-importiert", "2026-12-24_17-20-00")
	os.MkdirAll(run, 0o755)
	os.WriteFile(filepath.Join(run, "kassette.rar"), []byte("Rar!"), 0o644)
	os.WriteFile(filepath.Join(run, "GRUND.txt"), []byte("kassette.rar: RAR kann die Box nicht auspacken\n"), 0o644)
	os.WriteFile(filepath.Join(inbox, "Sommer.zip"), []byte("PK"), 0o644)
	os.Chtimes(filepath.Join(inbox, "Sommer.zip"), now, now)
	own := fmt.Sprintf(`{"letzte":[{"at":%q,"eingang":"kassette.rar","von":"anna","ordner":"_nicht-importiert/2026-12-24_17-20-00","nicht_importiert":[{"datei":"kassette.rar"}]},
		{"at":%q,"eingang":"Album.zip","titel":24,"alben":2}]}`, now.Add(-40*time.Minute).Format(time.RFC3339), now.Add(-3*time.Hour).Format(time.RFC3339))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := json.Marshal(map[string]any{"services": []map[string]any{{"name": "beets", "eigenes": json.RawMessage(own)}}})
		json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []map[string]string{{"text": string(b)}}}})
	}))
	defer srv.Close()
	admins := &einrichten.Quellen{Admins: einrichten.OpenAdmins(t.TempDir())}
	admins.SahAdmin("chef", true)
	h := Handler(Config{Validate: StaticValidator([]string{"anna", "ben", "chef"}), Whoami: jemand, MusicInbox: inbox, Laib: &laib.Client{URL: srv.URL, Token: "t"},
		Papierkorb: &papierkorb.Korb{Dir: t.TempDir()}, Einrichtung: admins, Haushalt: haushalt.Config{Loc: time.UTC}, Now: func() time.Time { return now },
		MusikLinks: func(_ context.Context, _ texte.Sprache, person string) []musik.Link {
			return []musik.Link{{Art: "wunschliste", Titel: "von " + person, Pfad: "/einkauf"}}
		}})
	for wer, darf := range map[string]bool{"anna": true, "ben": false, "chef": true} {
		var out musikAntwort
		if code := ruf(t, h, wer, "GET", "/napi/musik", "", &out); code != 200 || len(out.Zeilen) != 3 || len(out.Dazu) != 1 || out.Links[0].Titel != "von "+wer {
			t.Fatalf("%s: %d %+v", wer, code, out)
		}
		z := out.Zeilen[1]
		if out.Zeilen[0].Stand != musik.Wartet || z.Stand != musik.Nicht || out.Zeilen[2].Stand != musik.Fertig || z.Loeschen != darf || strings.Contains(z.Text, "von anna") != (wer != "anna") {
			t.Errorf("%s: %+v", wer, out.Zeilen)
		}
	}
	tun := func(wer, tun, mehr string) (int, struct{ Satz, Zurueck, Fehler string }) {
		var out struct{ Satz, Zurueck, Fehler string }
		code := ruf(t, h, wer, "POST", "/napi/musik/datei", `{"tun":"`+tun+`",`+mehr+`}`, &out)
		return code, out
	}
	datei := `"lauf":"2026-12-24_17-20-00","name":"kassette.rar"`
	if code, out := tun("ben", "loeschen", datei); code != http.StatusForbidden || !strings.Contains(out.Fehler, "wer es hochgeladen hat") {
		t.Errorf("ben: %d %+v", code, out)
	}
	code, out := tun("anna", "loeschen", datei)
	if _, err := os.Stat(filepath.Join(run, "kassette.rar")); code != 200 || out.Zurueck == "" || err == nil {
		t.Fatalf("anna: %d %+v %v", code, out, err)
	}
	if code, out := tun("anna", "zurueckholen", `"id":"`+out.Zurueck+`"`); code != 200 || !strings.Contains(out.Satz, "wieder da") {
		t.Errorf("%d %+v", code, out)
	}
	if code, out := tun("ben", "nochmal", datei); code != 200 || !strings.Contains(out.Satz, "wieder im Musik-Eingang") {
		t.Errorf("%d %+v", code, out)
	}
	if _, err := os.Stat(filepath.Join(inbox, "kassette.rar")); err != nil {
		t.Error(err)
	}
	for _, mehr := range []string{datei, `"lauf":"..","name":"x"`} { // gone meanwhile, and no place of the inbox's
		if code, out := tun("anna", "nochmal", mehr); code == 200 || out.Fehler == "" {
			t.Errorf("%s: %d %+v", mehr, code, out)
		}
	}
	if code, out := tun("anna", "umbenennen", datei); code != http.StatusBadRequest || out.Fehler == "" {
		t.Errorf("%d %+v", code, out)
	}
}

// filmeFake is what each person watched.
type filmeFake map[string][]jellyfin.Gesehen

func (f filmeFake) Geschaut(_ context.Context, person string, _ int) ([]jellyfin.Gesehen, error) {
	if _, ok := f[person]; !ok {
		return nil, jellyfin.ErrNoUser
	}
	return f[person], nil
}

func (f filmeFake) HatFilm(context.Context, string) (string, bool, error) { return "", false, nil }

// Gesehen & Gehört on the phone: each person their own, an admin too; a wish on the household's list.
func TestGesehenPerViewer(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.UTC)
	books := absfake.New("k")
	defer books.Close()
	books.Hoert("anna", "Krabat", 0.4, false, now.Add(-time.Hour))
	dav := davfake.New("homes", "pw")
	defer dav.Close()
	svc := &gesehen.Service{Filme: filmeFake{"anna": {{Name: "Dune", Jahr: 2021, Zuletzt: now.Add(-24 * time.Hour)}}, "chef": nil}, Buecher: &abs.Client{URL: books.URL, Token: "k"},
		DAV: &caldav.Client{URL: dav.URL, User: "homes", Password: "pw"}}
	cfg := Config{Validate: StaticValidator([]string{"anna", "ben", "chef"}), Whoami: jemand, Gesehen: svc, Haushalt: haushalt.Config{Loc: time.UTC}, Now: func() time.Time { return now }}
	h := Handler(cfg)
	want := map[string]string{
		"anna": "Geschaut:Dune/Film · 2021 · gestern Gehört:Krabat/Hörbuch · 40 % · heute",
		"ben":  "Geschaut:" + gesehen.SagtJellyfinNoUser + " Gehört:" + gesehen.SagtABSNoUser,
		"chef": "Geschaut:" + gesehen.SagtJellyfinNone + " Gehört:" + gesehen.SagtABSNoUser,
	}
	for wer, w := range want {
		var out gesehenAntwort
		code := ruf(t, h, wer, "GET", "/napi/gesehen", "", &out)
		var got []string
		for _, k := range out.Karten {
			s := k.Titel + ":" + k.Satz
			for _, z := range k.Zeilen {
				s += z.Titel + "/" + z.Text
			}
			got = append(got, s)
		}
		if code != 200 || strings.Join(got, " ") != w || len(out.Arten) != 3 || out.Wunschliste == nil {
			t.Errorf("%s: %d %q", wer, code, got)
		}
	}
	var out gesehenAntwort
	if code := ruf(t, h, "anna", "POST", "/napi/gesehen", `{"titel":"Arrival","art":"Film"}`, &out); code != 200 || !strings.Contains(out.Satz, "„Arrival“") || out.Wunschliste.Zeilen[0].Titel != "Arrival (Film)" {
		t.Errorf("%d %+v", code, out)
	}
	if ruf(t, h, "anna", "POST", "/napi/gesehen", `{"titel":"Arrival","art":"Film"}`, &out); len(out.Wunschliste.Zeilen) != 1 {
		t.Errorf("sent twice: %+v", out.Wunschliste)
	}
	var f struct{ Fehler string }
	if code := ruf(t, h, "anna", "POST", "/napi/gesehen", `{"titel":" "}`, &f); code != http.StatusBadRequest || f.Fehler != gesehen.ErrNoTitle.Error() {
		t.Errorf("%d %+v", code, f)
	}
	cfg.Whoami = func(string) (string, bool) { return "", false }
	if code := ruf(t, Handler(cfg), "anna", "GET", "/napi/gesehen", "", &f); code != http.StatusForbidden {
		t.Errorf("nobody's phone: %d", code)
	}
}
