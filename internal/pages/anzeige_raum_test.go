package pages

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/kinderbild"
	"github.com/mdopp/homes/internal/notes"
)

// Ein Kobo in der Küche: er fragt nach dem Raum, zeigt dann dessen Seite, und
// ein Finger hakt ab, stellt einen Timer und schlägt ein Rezept auf, wie am
// Tablet. Abgehakt wird, was der Finger sah, auch wenn die Liste inzwischen
// eine andere ist.
func TestAnzeigeRaumAlsBild(t *testing.T) {
	_, cfg, _ := gastHaus(t)
	now := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	cfg.Now, cfg.Loc = func() time.Time { return now }, time.UTC
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	cfg.Calendar = &caldav.Client{URL: dav.URL, User: "homes", Password: "pw", Loc: time.UTC}
	cfg.Einkauf = einkauf.Open(cfg.Calendar)
	if err := cfg.Einkauf.Ensure(t.Context()); err != nil {
		t.Fatal(err)
	}
	dazu := func(was string) {
		t.Helper()
		if _, err := cfg.Einkauf.Dazu(t.Context(), []einkauf.Zeile{{Posten: einkauf.Parse(was)}}); err != nil {
			t.Fatal(err)
		}
	}
	dazu("Milch")
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "waffeln.md"), []byte("---\nart: rezept\n---\n# Waffeln\n\n## Zutaten\n\n- 500 g Mehl\n\n## Zubereitung\n\n1. Backen.\n"), 0o644)
	var err error
	if cfg.Notes, err = notes.Open(dir); err != nil {
		t.Fatal(err)
	}
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	cfg.Anzeigen.Now = cfg.Now
	_, zahl, _ := cfg.Anzeigen.Anbieten("anna")
	a, key, err := cfg.Anzeigen.Einloesen(zahl)
	if err != nil {
		t.Fatal(err)
	}
	b := &raumBilder{}
	ruf := func(pfad, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("GET", pfad, nil)
		if body != "" {
			r = httptest.NewRequest("POST", pfad, strings.NewReader(body))
		}
		a, _ = cfg.Anzeigen.Wer(key)
		rec := httptest.NewRecorder()
		b.raum(rec, r, cfg, a)
		if m, err := png.Decode(bytes.NewReader(rec.Body.Bytes())); rec.Code != 200 || err != nil || m.Bounds() != image.Rect(0, 0, 600, 800) {
			t.Fatalf("%s: %d %v", pfad, rec.Code, err)
		}
		if rec.Header().Get(schlafKopf) != "" {
			t.Error("a page with a clock lets the reader sleep")
		}
		return rec
	}
	tippen := func(tun, id string) {
		t.Helper()
		for _, f := range b.felder[a.ID] {
			if f.Tun == tun && (id == "*" || f.ID == id) {
				p := f.Wo.Min.Add(f.Wo.Size().Div(2))
				ruf(kinderTippPfad, `{"x":`+strconv.Itoa(p.X)+`,"y":`+strconv.Itoa(p.Y)+`}`)
				return
			}
		}
		t.Fatalf("no field %s %s in %v", tun, id, b.felder[a.ID])
	}
	ruf(kinderBildPfad, "")
	raeume, _ := anzeigeRaeume(t.Context(), cfg)
	tippen(kinderbild.Raumist, raeume[0])
	if a, _ = cfg.Anzeigen.Wer(key); a.Raum != raeume[0] {
		t.Fatalf("it stands in %q", a.Raum)
	}
	dazu("Butter")
	tippen(kinderbild.Gehe, kinderbild.Einkauf)
	dazu("Eier") // before the finger comes down, somewhere else
	tippen(kinderbild.Haken, "*")
	tippen(kinderbild.Gehe, "")
	offen, _ := cfg.Einkauf.Lesen(t.Context())
	for _, z := range offen {
		if z.Done != (z.Summary == "Milch") {
			t.Errorf("%s: done %v", z.Summary, z.Done)
		}
	}
	tippen(kinderbild.Gehe, kinderbild.Einkauf)
	tippen(kinderbild.Gehe, kinderbild.Hinzu)
	if v := b.lesen(a.ID, now).vorrat; len(v) != 1 || v[0].Text != "Milch" {
		t.Errorf("what was bought before, without what is on the list: %v", v)
	}
	tippen(kinderbild.Drauf, "Milch")
	if v := b.lesen(a.ID, now).vorrat; !v[0].Drauf {
		t.Error("the circle is still empty")
	}
	offen, _ = cfg.Einkauf.Lesen(t.Context())
	if !slices.ContainsFunc(offen, func(z caldav.Item) bool { return z.Summary == "Milch" && !z.Done }) {
		t.Errorf("milk is not on the list again: %v", offen)
	}
	tippen(kinderbild.Gehe, kinderbild.Einkauf)
	tippen(kinderbild.Gehe, "")
	tippen(kinderbild.Gehe, kinderbild.Menue)
	tippen(kinderbild.Gehe, kinderbild.Timers)
	tippen(kinderbild.Stellen, "10")
	ts := cfg.Anzeigen.Timer(a.Raum)
	if len(ts) != 1 || ts[0].Bleibt(now) != 10*time.Minute {
		t.Fatalf("%+v", ts)
	}
	tippen(kinderbild.Gehe, kinderbild.Laenger+ts[0].ID)
	tippen(kinderbild.Mehr, "5")
	if ts = cfg.Anzeigen.Timer(a.Raum); ts[0].Bleibt(now) != 15*time.Minute {
		t.Errorf("%+v", ts)
	}
	tippen(kinderbild.Weg, ts[0].ID)
	if len(cfg.Anzeigen.Timer(a.Raum)) != 0 {
		t.Error("the timer is still there")
	}
	tippen(kinderbild.Gehe, kinderbild.Menue)
	tippen(kinderbild.Gehe, kinderbild.Rezepte)
	tippen(kinderbild.Gehe, "0")
	now = now.Add(time.Hour)
	if b.lesen(a.ID, now).wo != "0" {
		t.Error("the recipe is gone while cooking")
	}
	tippen(kinderbild.Gehe, kinderbild.Rezepte)
	now = now.Add(raumBleibt + time.Second)
	if b.lesen(a.ID, now).wo != "" {
		t.Error("a list nobody looks at stays")
	}

	marke := ruf(kinderBildPfad, "").Header().Get("ETag")
	r := httptest.NewRequest("GET", kinderBildPfad, nil)
	r.Header.Set("If-None-Match", marke)
	rec := httptest.NewRecorder()
	if b.raum(rec, r, cfg, a); rec.Code != http.StatusNotModified {
		t.Errorf("the same picture again: %d", rec.Code)
	}
}

// Was der Raum nicht weiß, sagt er; leer ist es nur, wenn es leer ist.
func TestRaumBildSagtWasFehlt(t *testing.T) {
	now := time.Date(2026, 12, 29, 9, 5, 0, 0, time.UTC)
	b := raumBild(azAntwort{Raum: "Flur", Stumm: []string{"kalender", "einkauf"}, Timer: []azTimer{{Rest: 61_000}, {Rest: 1}, {Rest: -1}, {Rest: 5, Steht: true}}}, now)
	if b.Kalender == "" || b.Liste != "Die Liste antwortet gerade nicht." || b.Tag != "Dienstag, 29.12." || b.Uhr != "09:05" {
		t.Errorf("%+v", b)
	}
	var rest []string
	for _, x := range b.Timer {
		rest = append(rest, x.Rest+strconv.FormatBool(x.Um))
	}
	if got := strings.Join(rest, " "); got != "noch 2 minfalse gleichfalse gleichtrue Pausefalse" {
		t.Error(got)
	}
	if b = raumBild(azAntwort{}, now); b.Kalender != "" || b.Liste != "Nichts zu besorgen" {
		t.Errorf("%+v", b)
	}
}
