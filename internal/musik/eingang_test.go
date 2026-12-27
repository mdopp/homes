package musik

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/papierkorb"
	"github.com/mdopp/homes/internal/texte"
)

// beetsLaib is a Laib whose status of beets says own; "" says nothing of it.
func beetsLaib(t *testing.T, own string) *laib.Client {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		svc := []map[string]any{}
		if own != "" {
			svc = append(svc, map[string]any{"name": "beets", "detail": "Musik-Eingang: …", "eigenes": json.RawMessage(own)})
		}
		b, _ := json.Marshal(map[string]any{"services": svc})
		json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []map[string]string{{"text": string(b)}}}})
	}))
	t.Cleanup(srv.Close)
	return &laib.Client{URL: srv.URL, Token: "t"}
}

// zeilen is the list as person reads it: "stand name: text", + with „Löschen“.
func zeilen(e *Eingang, person string, admin bool) []string {
	var out []string
	for _, z := range e.Zeilen(context.Background(), texte.Waehle(""), person, admin) {
		out = append(out, z.Stand+" "+z.Name+": "+z.Text+map[bool]string{true: " +"}[z.Loeschen])
	}
	return out
}

func gleich(t *testing.T, was string, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s:\n%s\nwant\n%s", was, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// code is the refusal's; 0: none.
func code(err error) int {
	if n := (*Nein)(nil); errors.As(err, &n) {
		return n.Code
	}
	return 0
}

// lauf makes a run beets kept back, with its GRUND.txt; names ending in / are folders with one file.
func lauf(t *testing.T, inbox, name, grund string, dateien ...string) string {
	t.Helper()
	run := filepath.Join(inbox, "_nicht-importiert", name)
	os.MkdirAll(run, 0o755)
	os.WriteFile(filepath.Join(run, "GRUND.txt"), []byte(grund), 0o644)
	for _, d := range dateien {
		if strings.HasSuffix(d, "/") {
			os.MkdirAll(filepath.Join(run, d), 0o755)
			d += "01.mp3"
		}
		os.WriteFile(filepath.Join(run, d), []byte("x"), 0o644)
	}
	return run
}

// Musik verwalten (owner 2026-11-04: „nur Dateien darstellen, aber nichts Komplexes“): one list — being
// sorted in, not sorted in with its reason, the last week's done; no sidecar and nothing older.
func TestEineListe(t *testing.T) {
	inbox, now := t.TempDir(), time.Date(2026, 11, 4, 18, 0, 0, 0, time.UTC)
	lauf(t, inbox, "2026-11-04_17-20-00", "kassette.rar: RAR kann die Box nicht auspacken\n", "kassette.rar")
	os.WriteFile(filepath.Join(inbox, "Sommer.zip"), []byte("PK"), 0o644)
	os.Chtimes(filepath.Join(inbox, "Sommer.zip"), now.Add(-time.Minute), now.Add(-time.Minute))
	os.WriteFile(filepath.Join(inbox, "._Sommer.zip.von"), []byte("anna\n"), 0o644)
	own := fmt.Sprintf(`{"wartet":1,"letzte":[{"at":%q,"eingang":"kassette.rar","nicht_importiert":[{"datei":"kassette.rar","grund":"RAR"}]},
		{"at":%q,"eingang":"Album.zip","titel":24,"alben":2},{"at":"2026-10-01T10:00:00Z","eingang":"alt.mp3","titel":1}]}`,
		now.Add(-40*time.Minute).Format(time.RFC3339), now.Add(-3*time.Hour).Format(time.RFC3339))
	e := &Eingang{Dir: inbox, Laib: beetsLaib(t, own), Loc: time.UTC, Now: func() time.Time { return now }}
	gleich(t, "all three", zeilen(e, "anna", false), Wartet+" Sommer.zip: wird einsortiert …",
		Nicht+" kassette.rar: nicht übernommen · heute, 17:20: RAR kann die Box nicht auspacken +",
		Fertig+" Album.zip: fertig: 2 Alben, 24 Titel in der Musik · heute, 15:00")
	now = now.Add(20 * time.Minute) // waiting long: said so
	if z := zeilen(e, "anna", false)[0]; !strings.Contains(z, "Das dauert länger als sonst") {
		t.Error(z)
	}
	for _, leer := range []*Eingang{{Dir: t.TempDir()}, {Dir: t.TempDir(), Laib: beetsLaib(t, `{"letzte":[]}`)}} {
		gleich(t, "nothing uploaded", zeilen(leer, "anna", false))
	}
}

// owner 2026-10-26: what beets kept back can go into the inbox again — a
// ZIP refused before laib's fix to its path check is taken now.
func TestNochmal(t *testing.T) {
	inbox, l := t.TempDir(), "2026-10-24_18-11-01"
	run := lauf(t, inbox, l, "Musik-Eingang, 2026-10-24\nDiese Dateien …\n\nKREIS.zip: unsicherer Pfad in der ZIP-Datei (absolut): /\n", "KREIS.zip")
	e := &Eingang{Dir: inbox, Loc: time.UTC}
	gleich(t, "kept back", zeilen(e, "anna", false), Nicht+" KREIS.zip: nicht übernommen · 24. Oktober 2026, 18:11: unsicherer Pfad in der ZIP-Datei (absolut): / +")
	for _, bad := range [][2]string{{"..", "KREIS.zip"}, {l, "../x"}, {l, "GRUND.txt"}} {
		if _, err := e.Nochmal("anna", bad[0], bad[1]); code(err) != http.StatusBadRequest {
			t.Errorf("%v → %v", bad, err)
		}
	}
	if satz, err := e.Nochmal("anna", l, "KREIS.zip"); err != nil || !strings.HasPrefix(satz, "„KREIS.zip“ liegt wieder im Musik-Eingang.") {
		t.Fatalf("%q %v", satz, err)
	}
	if z := zeilen(e, "anna", false); len(z) != 1 || !strings.HasPrefix(z[0], Wartet+" KREIS.zip") {
		t.Errorf("%q", z)
	}
	if b, _ := os.ReadFile(filepath.Join(inbox, "KREIS.zip")); string(b) != "x" {
		t.Errorf("not in the inbox: %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(inbox, "._KREIS.zip.von")); string(b) != "anna\n" {
		t.Errorf("who: %q", b)
	}
	if _, err := os.Stat(run); err == nil {
		t.Error("the empty run stayed")
	}
	if _, err := e.Nochmal("anna", l, "KREIS.zip"); code(err) != http.StatusConflict {
		t.Errorf("twice → %v", err)
	}
}

// owner 2026-10-26: "Wenn ich sie einsortieren kann, sollte ich die auch
// löschen können" — a folder too, and the empty run with its last.
func TestLoeschen(t *testing.T) {
	inbox, l := t.TempDir(), "2026-10-25_09-00-00"
	run := lauf(t, inbox, l, "Kaputtes Album: beschädigt\n", "Kaputtes Album/", "rest.mp3")
	e := &Eingang{Dir: inbox}
	if satz, _, err := e.Loeschen(context.Background(), "anna", false, l, "Kaputtes Album"); err != nil || satz != "„Kaputtes Album“ ist gelöscht." {
		t.Fatalf("%q %v", satz, err)
	}
	if _, err := os.Stat(filepath.Join(run, "Kaputtes Album")); err == nil {
		t.Error("still there")
	}
	if z := zeilen(e, "anna", false); len(z) != 1 || !strings.Contains(z[0], "rest.mp3") {
		t.Errorf("%q", z)
	}
	e.Loeschen(context.Background(), "anna", false, l, "rest.mp3")
	if _, err := os.Stat(run); err == nil {
		t.Error("the empty run stayed")
	}
	if _, _, err := e.Loeschen(context.Background(), "anna", false, "..", "musik"); code(err) != http.StatusBadRequest {
		t.Errorf("outside → %v", err)
	}
}

// beets names a file inside an upload's folder ("KREIS/folder.jpg: keine
// Musikdatei"); the folder's line says it (seen on the box, 2026-10-26).
func TestDerGrundEinesOrdners(t *testing.T) {
	inbox := t.TempDir()
	lauf(t, inbox, "2026-10-26_17-45-00", "Musik-Eingang\n\nKREIS/folder.jpg: keine Musikdatei\nKREIS/info.nfo: keine Musikdatei\n", "KREIS/")
	gleich(t, "the folder", zeilen(&Eingang{Dir: inbox, Loc: time.UTC}, "anna", false),
		Nicht+" KREIS: nicht übernommen · 26. Oktober 2026, 17:45: folder.jpg: keine Musikdatei; info.nfo: keine Musikdatei +")
}

// haus#174: a deleted kept-back upload waits 30 days in the inbox's hidden
// Papierkorb (the importer never touches a dot folder); Rückgängig puts it back
func TestLoeschenRueckgaengig(t *testing.T) {
	inbox, l, ctx := t.TempDir(), "2026-10-25_09-00-00", context.Background()
	run := lauf(t, inbox, l, "Album: beschädigt\n", "Album/")
	now := time.Date(2026, 10, 28, 9, 0, 0, 0, time.UTC)
	e := &Eingang{Dir: inbox, Korb: &papierkorb.Korb{Dir: t.TempDir(), Now: func() time.Time { return now }}}
	_, zurueck, err := e.Loeschen(ctx, "anna", false, l, "Album")
	if err != nil || zurueck == "" {
		t.Fatalf("%q %v", zurueck, err)
	}
	if _, err := os.Stat(filepath.Join(run, "Album")); err == nil {
		t.Fatal("still under Nicht übernommen")
	}
	if b, _ := os.ReadFile(filepath.Join(inbox, ".papierkorb", zurueck, "Album", "01.mp3")); string(b) != "x" {
		t.Fatal("not kept in the hidden Papierkorb")
	}
	if satz, err := e.Zurueckholen("anna", zurueck); err != nil || satz != "„Album“ ist wieder da." {
		t.Fatalf("%q %v", satz, err)
	}
	if b, _ := os.ReadFile(filepath.Join(run, "Album", "01.mp3")); string(b) != "x" {
		t.Fatal("not back")
	}
	if _, err := e.Zurueckholen("anna", zurueck); code(err) != http.StatusConflict {
		t.Errorf("twice → %v", err)
	}
	e.Loeschen(ctx, "anna", false, l, "Album")
	now = now.Add(31 * 24 * time.Hour) // after 30 days it is gone, files too
	e.KorbLeeren()
	if ds, _ := os.ReadDir(filepath.Join(inbox, ".papierkorb")); len(ds) != 0 {
		t.Errorf("old files stay: %v", ds)
	}
}

// owner 2026-11-05 (a Google Takeout shared to the music by mistake, which no one could see or
// remove): what beets kept back says when and why in a family's words, a whole folder's many
// files as one reason; Löschen is for who uploaded it, or an admin — anyone, where no one knows.
func TestWerLoeschenDarf(t *testing.T) {
	inbox, l, ctx := t.TempDir(), "2026-11-04_21-30-00", context.Background()
	grund := "Musik-Eingang, 2026-11-04 21:30\n\n"
	for i := range 1204 {
		grund += fmt.Sprintf("takeout-20261104/Takeout/Datei %d.json: keine Musikdatei\n", i)
	}
	run := lauf(t, inbox, l, grund+"lied.wav: beschädigt\n", "takeout-20261104/", "lied.wav")
	own := `{"letzte":[{"at":"2026-11-04T21:30:00Z","eingang":"takeout-20261104.zip","von":"ben","ordner":"_nicht-importiert/2026-11-04_21-30-00",
		"nicht_importiert":[{"datei":"takeout-20261104/Takeout/Datei 0.json","grund":"keine Musikdatei"}]}]}`
	now := time.Date(2026, 11, 4, 22, 0, 0, 0, time.UTC)
	e := &Eingang{Dir: inbox, Laib: beetsLaib(t, own), Loc: time.UTC, Now: func() time.Time { return now }}
	satz := func(person string, admin bool) string { return strings.Join(zeilen(e, person, admin), "\n") }
	for _, w := range []string{"takeout-20261104: nicht übernommen · heute, 21:30 · von ben: keine Musikdatei (1.204 Dateien)", "lied.wav: nicht übernommen · heute, 21:30: beschädigt +"} {
		if !strings.Contains(satz("anna", false), w) {
			t.Errorf("anna: %q lacks %q", satz("anna", false), w)
		}
	}
	for _, w := range []struct {
		person string
		admin  bool
		n      int
	}{{"anna", false, 1}, {"ben", false, 2}, {"anna", true, 2}} { // lied.wav: no one knows who, so anyone
		if n := strings.Count(satz(w.person, w.admin), " +"); n != w.n {
			t.Errorf("%s (admin %v): %d Löschen", w.person, w.admin, n)
		}
	}
	if strings.Contains(satz("ben", false), "von ben") {
		t.Error("ben is told it is his")
	}
	if _, _, err := e.Loeschen(ctx, "anna", false, l, "takeout-20261104"); code(err) != http.StatusForbidden || !strings.Contains(err.Error(), "wer es hochgeladen hat") {
		t.Fatalf("anna → %v", err)
	}
	if _, err := os.Stat(filepath.Join(run, "takeout-20261104")); err != nil {
		t.Fatal("deleted for someone else")
	}
	if _, _, err := e.Loeschen(ctx, "ben", false, l, "takeout-20261104"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(run, "lied.wav")); err != nil {
		t.Error("its run's other upload went too")
	}
	os.MkdirAll(filepath.Join(run, "takeout-20261104"), 0o755)
	if _, _, err := e.Loeschen(ctx, "anna", true, l, "takeout-20261104"); err != nil { // an admin may delete what someone else uploaded
		t.Error(err)
	}
}
