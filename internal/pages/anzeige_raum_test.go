package pages

import (
	"bytes"
	"errors"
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
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/kinderbild"
	"github.com/mdopp/homes/internal/notes"
	"github.com/mdopp/homes/internal/player"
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
	tippen(kinderbild.Gehe, kinderbild.Termine)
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
	tippen(kinderbild.Gehe, kinderbild.Termine)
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

// Läuft im Raum des Displays Musik, steht sie vorn und lässt sich bedienen;
// was woanders läuft, wird nur gesagt.
func TestAnzeigeMusikImRaum(t *testing.T) {
	fake, cfg, _, _ := gastMitMusik(t, alleMusik)
	fake.ApplyCalls(true)
	reg, _ := cfg.HA.CachedRegistry(t.Context())
	box := "media_player.kueche"
	raum := reg.Rooms[box]
	if raum == "" {
		t.Fatalf("no room for %s: %v", box, reg.Rooms)
	}
	fake.Set(box, "playing", map[string]any{"friendly_name": "Küchenbox", "media_title": "Mondlied", "media_artist": "Glasperlen", "volume_level": 0.5, "supported_features": 1.0 + 4 + 512 + 16384})
	var cover bytes.Buffer
	png.Encode(&cover, image.NewGray(image.Rect(0, 0, 40, 40)))
	fake.SetBild(box, hafake.Bild{Typ: "image/png", Daten: cover.Bytes()})
	l, err := anzeigeLaeuft(t.Context(), cfg, raum)
	if err != nil || l == nil || !l.Hier || !l.Laut || l.Titel != "Mondlied" || l.Bild == "" {
		t.Fatalf("%+v %v", l, err)
	}
	var c raumCovers
	if m := c.musik(t.Context(), cfg, l); m == nil || m.Bild == nil || !m.Laut || !m.Spielt {
		t.Errorf("%+v", m)
	}
	rec := httptest.NewRecorder()
	if c.sagen(rec, httptest.NewRequest("GET", anzeigeCoverPfad, nil), cfg, raum); rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), cover.Bytes()) {
		t.Errorf("the cover: %d", rec.Code)
	}
	woanders, _ := anzeigeLaeuft(t.Context(), cfg, "Bad")
	if woanders == nil || woanders.Hier || woanders.Bild != "" || c.musik(t.Context(), cfg, woanders) != nil {
		t.Errorf("another room's: %+v", woanders)
	}
	rec = httptest.NewRecorder()
	if c.sagen(rec, httptest.NewRequest("GET", anzeigeCoverPfad, nil), cfg, "Bad"); rec.Code != http.StatusNotFound {
		t.Errorf("another room's cover: %d", rec.Code)
	}
	ctx := daheim.Erlaubt(t.Context())
	vorher := len(fake.Calls())
	if err := musikTat(ctx, cfg, "Bad", "pause"); !errors.Is(err, player.ErrNichts) || len(fake.Calls()) != vorher {
		t.Errorf("the bathroom stopped the kitchen: %v", err)
	}
	for was, dienst := range map[string]string{"lauter": "volume_set", "pause": "media_pause"} {
		if err := musikTat(ctx, cfg, raum, was); err != nil {
			t.Errorf("%s: %v", was, err)
		}
		cs := fake.Calls()
		if len(cs) == vorher || !slices.ContainsFunc(cs[vorher:], func(c hafake.Call) bool { return c.Service == dienst }) {
			t.Errorf("%s: %v", was, cs[vorher:])
		}
	}
	if err := musikTat(ctx, cfg, raum, "aus"); err == nil {
		t.Error("an order nobody can tap")
	}
}

// Läuft im Raum nichts, bietet das Display an, was dort zu hören ist: die
// Playlists von dem, der es eingerichtet hat, und die Sender. Ein Tipp spielt
// auf dem Lautsprecher des Raums; bis er anfängt, steht da „Startet …“.
func TestAnzeigeHoerenAussuchen(t *testing.T) {
	fake, cfg, _, nord := gastMitMusik(t, alleMusik)
	fake.ApplyCalls(true)
	a := anzeige.Anzeige{ID: "d1", Raum: "Küche", Von: "anna"}
	h := hoerenLesen(t.Context(), cfg, a)
	if h.Box != "Küchenbox" || len(h.Playlists) != 2 || h.Playlists[0].Text != "Sommerfest" || len(h.Sender) != 1 || len(h.Stumm) != 0 {
		t.Fatalf("%+v", h)
	}
	if fremd := hoerenLesen(t.Context(), cfg, anzeige.Anzeige{Raum: "Küche", Von: "paul"}); len(fremd.Playlists) != 0 {
		t.Errorf("somebody else's lists: %+v", fremd.Playlists)
	}
	ctx := daheim.Erlaubt(t.Context())
	flur := a
	flur.Raum = "Flur"
	if err := raumSpielen(ctx, cfg, flur, h.Sender[0].ID); !errors.Is(err, player.ErrKeinLautsprecher) {
		t.Errorf("a room without a speaker: %v", err)
	}
	if b := hoerenBild(hoerenLesen(t.Context(), cfg, flur), kinderbild.Sender); len(b.Zeilen) != 0 || b.Leer != "In diesem Raum steht kein Lautsprecher." {
		t.Errorf("%+v", b)
	}
	if err := raumSpielen(ctx, cfg, a, "sender:http://woanders.example/strom"); !errors.Is(err, anzeige.ErrWeg) {
		t.Errorf("an address nobody offered: %v", err)
	}
	if n := gespielt(fake); n != 0 {
		t.Fatalf("played %d already", n)
	}
	for i, id := range []string{"sender:" + nord, "playlists:p1"} {
		if err := raumSpielen(ctx, cfg, a, id); err != nil {
			t.Fatal(err)
		}
		for n := 0; n < 2000; n++ {
			if s, da := cfg.GastMusik.begonnen(a.Raum); !da || s.nein {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		if s, da := cfg.GastMusik.begonnen(a.Raum); da || gespielt(fake) != i+1 {
			t.Errorf("%s: %+v, played %d", id, s, gespielt(fake))
		}
	}
	// what was only just asked for is said, and nothing of it can be steered
	for nein, von := range map[bool]string{false: "Startet …", true: "Das geht gerade nicht. Versuch es noch einmal."} {
		cfg.GastMusik.beginnt = map[string]raumBeginn{"Küche": {titel: "Sommerfest", seit: time.Now(), nein: nein}}
		l, err := anzeigeLaeuft(t.Context(), cfg, "Küche")
		if err != nil || !l.Wartet || l.Titel != "Sommerfest" || l.Von != von || l.Spielt == nein || l.Vor || l.Laut {
			t.Errorf("%+v %v", l, err)
		}
		if err := musikTat(ctx, cfg, "Küche", "pause"); !errors.Is(err, player.ErrNichts) {
			t.Errorf("steered before it began: %v", err)
		}
	}
}

// Wer nicht antwortet, steht nicht als leer da.
func TestHoerenBildSagtWasFehlt(t *testing.T) {
	for art, will := range map[string]string{kinderbild.Hoeren: "Die Playlists antworten gerade nicht.", kinderbild.Buecher: "Noch kein Hörbuch da."} {
		if b := hoerenBild(azHoeren{Box: "Küche", Stumm: []string{kinderbild.Playlists}}, art); b.Leer != will || len(b.Zeilen) != 0 {
			t.Errorf("%s: %+v", art, b)
		}
	}
	if b := hoerenBild(azHoeren{Stumm: []string{"boxen"}}, ""); b.Leer != saysAnzeigeHaus {
		t.Errorf("%+v", b)
	}
}
