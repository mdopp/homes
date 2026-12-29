package pages

import (
	"bytes"
	"errors"
	"fmt"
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
	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/buecher/buecherfake"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/ha"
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
	hatTaste := false
	ruf := func(pfad, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("GET", pfad, nil)
		if body != "" {
			r = httptest.NewRequest("POST", pfad, strings.NewReader(body))
		}
		if hatTaste {
			r.Header.Set(tasteKopf, "ja")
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
	tippen(kinderbild.Gehe, kinderbild.Timers) // the large timer opens all that run
	tippen(kinderbild.Weg, ts[0].ID)
	tippen(kinderbild.Gehe, kinderbild.Menue) // none left: the page to set one
	if len(cfg.Anzeigen.Timer(a.Raum)) != 0 {
		t.Error("the timer is still there")
	}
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

	// the key below a reader's screen does what its sign says; held, it leads to the first page
	if ruf(kinderBildPfad, "").Header().Get(schildKopf) != "" {
		t.Error("a sign for a reader without a key")
	}
	hatTaste = true
	druecken := func(wie string) string {
		return ruf(kinderTippPfad, `{"taste":"`+wie+`"}`).Header().Get(schildKopf)
	}
	if err := cfg.Anzeigen.Starten(a.Raum, "Nudeln", 5*time.Minute); err != nil {
		t.Fatal(err)
	}
	if ruf(kinderBildPfad, "").Header().Get(schildKopf) == "" {
		t.Error("nobody says what the key does")
	}
	druecken(tasteKurz)
	if ts = cfg.Anzeigen.Timer(a.Raum); ts[0].Bleibt(now) != 6*time.Minute {
		t.Errorf("a minute more: %+v", ts)
	}
	tippen(kinderbild.Gehe, kinderbild.Menue)
	tippen(kinderbild.Gehe, kinderbild.Rezepte)
	tippen(kinderbild.Gehe, "0")
	druecken(tasteKurz)
	if s := b.lesen(a.ID, now); s.wo != "0" || s.seite != 1 {
		t.Errorf("the next step: %+v", s)
	}
	now = now.Add(7 * time.Minute)
	ruf(kinderBildPfad, "")
	druecken(tasteKurz)
	if len(cfg.Anzeigen.Timer(a.Raum)) != 0 || b.lesen(a.ID, now).seite != 1 {
		t.Errorf("it rang while cooking: %+v", b.lesen(a.ID, now))
	}
	druecken(tasteLang)
	if s := b.lesen(a.ID, now); s.wo != "" {
		t.Errorf("held: %+v", s)
	}
	hatTaste = false

	marke := ruf(kinderBildPfad, "").Header().Get("ETag")
	r := httptest.NewRequest("GET", kinderBildPfad, nil)
	r.Header.Set("If-None-Match", marke)
	rec := httptest.NewRecorder()
	if b.raum(rec, r, cfg, a); rec.Code != http.StatusNotModified {
		t.Errorf("the same picture again: %d", rec.Code)
	}

	b = &raumBilder{} // Homes began anew, and the reader still shows the page
	if ruf(kinderTippPfad, `{"x":555,"y":160}`); b.lesen(a.ID, now).wo != kinderbild.Menue {
		t.Error("the first finger after that is lost")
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
	if got := strings.Join(rest, " "); got != "2 minfalse 10 sfalse 0 strue Pausefalse" {
		t.Error(got)
	}
	for _, x := range []struct {
		rest int64
		wort string
		bis  time.Duration
	}{{600_000, "10 min", time.Minute}, {599_000, "10 min", 59 * time.Second}, {61_000, "2 min", time.Second}, {60_000, "60 s", 10 * time.Second}, {50_001, "60 s", time.Millisecond}, {50_000, "50 s", 10 * time.Second}, {4_000, "10 s", 4 * time.Second}} {
		z := azTimer{Rest: x.rest}
		if raumRest(z) != x.wort || wieder(azAntwort{Timer: []azTimer{z, {Rest: -1}, {Rest: 7, Steht: true}}}, now) != x.bis {
			t.Errorf("%d: %s, again in %v", x.rest, raumRest(z), wieder(azAntwort{Timer: []azTimer{z}}, now))
		}
	}
	if d := wieder(azAntwort{}, now.Add(50*time.Second)); d != 10*time.Second {
		t.Errorf("the clock's next minute: %v", d)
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
	if err != nil || l == nil || !l.Hier || !l.Laut || l.Titel != "Mondlied" || l.Bild == "" || l.Box != "" || l.Stufe == nil || *l.Stufe != 50 {
		t.Fatalf("%+v %v", l, err)
	}
	var c raumCovers
	if m, _ := c.musik(t.Context(), cfg, l); m == nil || m.Bild == nil || !m.Laut || !m.Spielt || m.Stufe != 50 {
		t.Errorf("%+v", m)
	}
	rec := httptest.NewRecorder()
	if c.sagen(rec, httptest.NewRequest("GET", anzeigeCoverPfad, nil), cfg, raum); rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), cover.Bytes()) {
		t.Errorf("the cover: %d", rec.Code)
	}
	woanders, _ := anzeigeLaeuft(t.Context(), cfg, "Bad")
	if m, _ := c.musik(t.Context(), cfg, woanders); m != nil {
		t.Errorf("another room's picture: %+v", m)
	}
	if woanders == nil || woanders.Hier || woanders.Bild != "" {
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
	for _, x := range [][2]string{{"lauter", "volume_set"}, {"pause", "media_pause"}} { // in this order: what is paused gets no louder
		was, dienst := x[0], x[1]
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
// Radiosender des Haushalts. Es gehört niemandem: keine Playlists und keine
// Hörbücher, auch nicht von dem, der es eingerichtet hat, und auch nicht auf
// Zuruf. Ein Tipp spielt auf dem Lautsprecher des Raums; bis er anfängt, steht da „Startet …“.
func TestAnzeigeHoerenAussuchen(t *testing.T) {
	fake, cfg, _, nord := gastMitMusik(t, alleMusik)
	fake.ApplyCalls(true)
	a := anzeige.Anzeige{ID: "d1", Raum: "Küche", Von: "anna"}
	h := hoerenLesen(t.Context(), cfg, a)
	if h.Box != "Küchenbox" || len(h.Sender) != 1 || len(h.Stumm) != 0 {
		t.Fatalf("%+v", h)
	}
	ctx := daheim.Erlaubt(t.Context())
	flur := a
	flur.Raum = "Flur"
	if err := raumSpielen(ctx, cfg, flur, h.Sender[0].ID, ""); !errors.Is(err, player.ErrKeinLautsprecher) {
		t.Errorf("a room without a speaker: %v", err)
	}
	if b := hoerenBild(hoerenLesen(t.Context(), cfg, flur), "", ""); len(b.Zeilen) != 0 || b.Leer != "In diesem Raum steht kein Lautsprecher." {
		t.Errorf("%+v", b)
	}
	for _, id := range []string{"sender:http://woanders.example/strom", "playlists:p1", "buecher:b1"} {
		if err := raumSpielen(ctx, cfg, a, id, ""); !errors.Is(err, anzeige.ErrWeg) {
			t.Errorf("%s, which nobody offered: %v", id, err)
		}
	}
	if n := gespielt(fake); n != 0 {
		t.Fatalf("played %d already", n)
	}
	for i, id := range []string{"sender:" + nord} {
		if err := raumSpielen(ctx, cfg, a, id, ""); err != nil {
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
	for will, h := range map[string]azHoeren{
		"Noch kein Sender da. Füge einen in Homes am Handy hinzu.": {Box: "Küche"},
		"Die Radiosender antworten gerade nicht.":                  {Box: "Küche", Stumm: []string{kinderbild.Sender}},
		"In diesem Raum steht kein Lautsprecher.":                  {},
		saysAnzeigeHaus: {Stumm: []string{"boxen"}},
	} {
		if b := hoerenBild(h, "", ""); b.Leer != will || len(b.Zeilen) != 0 {
			t.Errorf("%s: %+v", will, b)
		}
	}
}

// Ein Display, das einer Person gehört, zeigt deren Playlists, Hörbücher und
// Podcasts. Dasselbe Display für alle oder für jemand anderen zeigt nichts
// davon und spielt es auch nicht auf Zuruf. Ein Admin gibt es sich selbst oder
// jemandem ohne Konto, nie einer anderen Person mit Konto.
func TestDisplayGehoertEinerPerson(t *testing.T) {
	fake, cfg, _, _ := gastMitMusik(t, alleMusik)
	fake.ApplyCalls(true)
	regal := t.TempDir()
	for _, datei := range []string{"01 - An Bord", "02 - Der Sturm", "03 - Land"} {
		if err := buecherfake.Lege(regal, "H. M./Der Wal/"+datei+".mp3", buecherfake.MP3(600, "")); err != nil {
			t.Fatal(err)
		}
	}
	b := buecher.Open(regal, t.TempDir())
	cfg.GastMusik.Boxen.Buch = b.Eines
	cfg.Kinder = &KinderSpieler{Boxen: cfg.GastMusik.Boxen, Regal: b, Mit: player.NeueMitschrift(cfg.GastMusik.Boxen, player.Open(b, t.TempDir()))}
	var err error
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	code, _, _ := cfg.Anzeigen.Anbieten("anna")
	a, _, err := cfg.Anzeigen.Einloesen(code)
	if err != nil {
		t.Fatal(err)
	}
	for wem, will := range map[string]error{"ben": anzeige.ErrWeg, "ohne: ": anzeige.ErrName, "ohne:" + strings.Repeat("x", 41): anzeige.ErrName, "anna": nil, "": nil} {
		if err := gehoertSetzen(cfg, "anna", a.ID, wem); !errors.Is(err, will) {
			t.Errorf("%q: %v", wem, err)
		}
	}
	for _, wem := range []string{"ohne:Emil", "ohne: emil "} { // the same child
		if err := gehoertSetzen(cfg, "anna", a.ID, wem); err != nil {
			t.Error(err)
		}
	}
	if l := anzeigeLeute(cfg, "anna"); len(l) != 2 || l[0] != (azDing{"anna", "Anna"}) || l[1] != (azDing{"ohne:Emil", "Emil"}) {
		t.Errorf("%+v", l)
	}
	ctx := daheim.Erlaubt(t.Context())
	arten := func(wem string) (azHoeren, string) {
		a.Raum, a.Gehoert = "Küche", wem
		h := hoerenLesen(ctx, cfg, a)
		var s []string
		for _, l := range h.Listen {
			s = append(s, l.ID)
		}
		return h, strings.Join(s, " ")
	}
	h, got := arten("anna")
	if got != "playlists buecher sender" || len(h.Stumm) != 0 {
		t.Fatalf("anna: %q %+v", got, h)
	}
	lied, buch := h.Listen[0].Dinge[0], h.Listen[1].Dinge[0]
	if len(h.Listen[0].Dinge) != 2 || lied.Text != "Sommerfest" || buch.Text != "Der Wal" {
		t.Errorf("%+v", h.Listen)
	}
	if _, got := arten("ben"); got != "buecher sender" {
		t.Errorf("ben: %q", got)
	}
	if err := raumSpielen(ctx, cfg, a, lied.ID, ""); !errors.Is(err, anzeige.ErrWeg) {
		t.Errorf("ben's display plays anna's: %v", err)
	}
	for _, wem := range []string{"", "ohne:Emil"} {
		if _, got := arten(wem); got != "" {
			t.Errorf("%q: %q", wem, got)
		}
		for _, id := range []string{lied.ID, buch.ID} {
			if err := raumSpielen(ctx, cfg, a, id, ""); !errors.Is(err, anzeige.ErrWeg) {
				t.Errorf("%q plays %s: %v", wem, id, err)
			}
		}
	}
	if n := gespielt(fake); n != 0 {
		t.Fatalf("played %d", n)
	}
	h, _ = arten("anna")
	if x := hoerenBild(h, kinderbild.Buecher, ""); x.An != kinderbild.Buecher || len(x.Listen) != 3 || len(x.Zeilen) != 1 {
		t.Errorf("%+v", x)
	}
	for i, id := range []string{lied.ID, buch.ID} {
		if err := raumSpielen(ctx, cfg, a, id, ""); err != nil {
			t.Fatal(err)
		}
		for n := 0; n < 1000 && gespielt(fake) != i+1; n++ {
			time.Sleep(5 * time.Millisecond)
		}
		if gespielt(fake) != i+1 {
			t.Errorf("%s: played %d", id, gespielt(fake))
		}
	}

	// the book's chapters stand above it, also on everybody's display: the room hears it anyway
	for n := 0; n < 1000; n++ {
		if _, wartet := cfg.GastMusik.begonnen("Küche"); !wartet {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	l, err := anzeigeLaeuft(ctx, cfg, "Küche")
	if err != nil || !l.Hier {
		t.Fatalf("%+v %v", l, err)
	}
	st, _ := cfg.HA.State(ctx, l.dort.Spieler)
	st.Attributes["supported_features"] = 1.0 + 2 + 4 + 512 + 16384 // it seeks
	fake.Set(l.dort.Spieler, "playing", st.Attributes)
	folge := func(an int) azFolge {
		t.Helper()
		f := anzeigeFolge(ctx, cfg, "Küche")
		if f.Art != "kapitel" || len(f.Zeilen) != 3 || f.An != an || f.Zeilen[1].Lang != 600 {
			t.Fatalf("want %d: %+v", an, f)
		}
		return f
	}
	f := folge(0)
	if x := f.bild(); x.Kopf != "Kapitel" || x.Zeilen[1].Wann != "10 min" {
		t.Errorf("%+v", x)
	}
	if err := folgeAb(ctx, cfg, "Küche", f.Zeilen[2].ID); err != nil {
		t.Fatal(err)
	}
	folge(2)
	if err := musikTat(ctx, cfg, "Küche", "vor"); !errors.Is(err, player.ErrNichts) {
		t.Errorf("after the last: %v", err)
	}
	if err := musikTat(ctx, cfg, "Küche", "zurueck"); err != nil {
		t.Error(err)
	}
	folge(1)
	if l, _ := anzeigeLaeuft(ctx, cfg, "Küche"); !l.Folge || !l.Vor || l.Von != f.Zeilen[1].Text {
		t.Errorf("%+v", l)
	}
	for _, id := range []string{"", "k", "k9", "k-1"} {
		if err := folgeAb(ctx, cfg, "Küche", id); !errors.Is(err, player.ErrVeraendert) {
			t.Errorf("%q: %v", id, err)
		}
	}
	if err := folgeAb(ctx, cfg, "Bad", "k0"); !errors.Is(err, player.ErrNichts) {
		t.Errorf("from the bathroom: %v", err)
	}
	if x := anzeigeFolge(ctx, cfg, "Bad"); x.Art != "" || x.Stumm {
		t.Errorf("the bathroom's: %+v", x)
	}
}

// Ein Raum mit mehreren Geräten: es spielt auf seinem Standard, nicht auf dem,
// das heißt wie der Raum; ein anderes lässt sich aussuchen, keins aus einem
// anderen Raum. Neben einem Film steht kein Radio.
func TestDisplaySpieltAufDemStandard(t *testing.T) {
	fake, cfg, _, nord := gastMitMusik(t, alleMusik)
	fake.ApplyCalls(true)
	fake.SetLabels([]map[string]any{{"label_id": "std", "name": ha.StandardLabel}})
	raeume := func(labels []string) {
		fake.SetRegistries([]map[string]any{{"area_id": "kueche", "name": "Küche"}, {"area_id": "bad", "name": "Bad"}}, nil,
			[]map[string]any{{"entity_id": "media_player.kueche", "area_id": "kueche", "platform": "music_assistant"},
				{"entity_id": "media_player.tv", "area_id": "kueche", "platform": "music_assistant", "labels": labels},
				{"entity_id": "media_player.bad_ma", "area_id": "bad", "platform": "music_assistant"}})
		cfg.HA = &ha.Client{URL: cfg.HA.URL, Token: cfg.HA.Token} // what it had read before is gone
		cfg.GastMusik.Boxen.HA = cfg.HA
	}
	kann := 512.0 + 1 + 4096
	fake.Set("media_player.kueche", "idle", map[string]any{"friendly_name": "Küche", "supported_features": kann})
	fake.Set("media_player.tv", "idle", map[string]any{"friendly_name": "Fernseher", "supported_features": kann})
	a := anzeige.Anzeige{ID: "d1", Raum: "Küche"}
	raeume(nil)
	if h := hoerenLesen(t.Context(), cfg, a); h.Box != "Küche" || len(h.Boxen) != 2 {
		t.Fatalf("without a standard: %+v", h)
	}
	fake.Set("media_player.tv", "playing", map[string]any{"friendly_name": "Fernseher", "supported_features": kann, "media_title": "Mondlied"})
	if l, err := anzeigeLaeuft(t.Context(), cfg, "Küche"); err != nil || !l.Film || l.Box != "Fernseher" {
		t.Errorf("a film has no choice below it: %+v %v", l, err)
	}
	fake.Set("media_player.tv", "playing", map[string]any{"friendly_name": "Fernseher", "supported_features": kann, "media_title": "Mondlied", "media_content_type": "music"})
	l, err := anzeigeLaeuft(t.Context(), cfg, "Küche")
	if h := hoerenLesen(t.Context(), cfg, a); err != nil || l.Box != "" || h.Box != "Fernseher" {
		t.Errorf("one speaker, named once: %+v %v %s", l, err, h.Box)
	}
	fake.Set("media_player.tv", "idle", map[string]any{"friendly_name": "Fernseher", "supported_features": kann})
	raeume([]string{"std"})
	h := hoerenLesen(t.Context(), cfg, a)
	if h.Box != "Fernseher" || len(h.Boxen) != 2 || h.Boxen[1].Text != "Küche" {
		t.Fatalf("the standard: %+v", h)
	}
	if b := hoerenBild(h, "", h.Boxen[1].ID); b.Box != "Küche" || !b.Mehrere {
		t.Errorf("%+v", b)
	}
	ctx := daheim.Erlaubt(t.Context())
	if err := raumSpielen(ctx, cfg, a, "sender:"+nord, "media_player.bad_ma"); !errors.Is(err, player.ErrKeinLautsprecher) {
		t.Errorf("another room's: %v", err)
	}
	auf := func(wahl, will string) {
		t.Helper()
		n := gespielt(fake)
		if err := raumSpielen(ctx, cfg, a, "sender:"+nord, wahl); err != nil {
			t.Fatal(err)
		}
		for range 1000 {
			if _, da := cfg.GastMusik.begonnen(a.Raum); !da {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		cs := slices.DeleteFunc(slices.Clone(fake.Calls()), func(c hafake.Call) bool { return c.Service != "play_media" })
		if len(cs) != n+1 || cs[n].Data["entity_id"] != will {
			t.Errorf("%q: %+v", wahl, cs)
		}
	}
	auf("", "media_player.tv")
	auf("media_player.kueche", "media_player.kueche")

	// what plays goes along to the speaker that is chosen
	if zieht, err := raumUmziehen(ctx, cfg, a, "media_player.bad_ma"); zieht || !errors.Is(err, player.ErrKeinLautsprecher) {
		t.Errorf("to another room: %v %v", zieht, err)
	}
	if zieht, err := raumUmziehen(ctx, cfg, a, "media_player.kueche"); zieht || err != nil {
		t.Errorf("to where it plays: %v %v", zieht, err)
	}
	n := len(fake.Calls())
	if err := anzeigeTat(httptest.NewRequestWithContext(ctx, "POST", AnzeigePfad, nil), cfg, a, azFrage{Tun: "umziehen", ID: "media_player.tv"}); err != nil {
		t.Fatal(err)
	}
	if l, _ := anzeigeLaeuft(ctx, cfg, a.Raum); l == nil || l.Von != "Zieht um auf Fernseher …" && l.Wartet {
		t.Errorf("meanwhile: %+v", l)
	}
	for range 1000 {
		if _, da := cfg.GastMusik.begonnen(a.Raum); !da {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	var tat []string
	for _, c := range fake.Calls()[n:] {
		tat = append(tat, c.Service+" "+fmt.Sprint(c.Data["entity_id"]))
	}
	if !slices.Contains(tat, "play_media media_player.tv") || !slices.Contains(tat, "media_stop media_player.kueche") {
		t.Errorf("moved: %v", tat)
	}
	fake.Set("media_player.tv", "idle", map[string]any{"friendly_name": "Fernseher", "supported_features": kann})
	fake.Set("media_player.kueche", "playing", map[string]any{"friendly_name": "Küche", "supported_features": kann, "app_id": "Spotify", "media_content_id": "spotify:x", "media_content_type": "music", "media_title": "Mondlied"})
	if zieht, err := raumUmziehen(ctx, cfg, a, "media_player.tv"); zieht || err != nil {
		t.Errorf("another app's: %v %v", zieht, err)
	}
	if l, _ := anzeigeLaeuft(ctx, cfg, a.Raum); l == nil || !strings.HasPrefix(l.Von, "Das kommt aus einer anderen App") {
		t.Errorf("why not: %+v", l)
	}
	cfg.GastMusik.beginnt = nil

	fake.Set("media_player.kueche", "idle", map[string]any{"friendly_name": "Küche", "supported_features": kann})
	for art, film := range map[string]bool{"movie": true, "": true, "music": false} {
		fake.Set("media_player.tv", "playing", map[string]any{"friendly_name": "Fernseher", "supported_features": kann, "media_title": "Der Nachbar", "media_content_type": art})
		if l, err := anzeigeLaeuft(t.Context(), cfg, "Küche"); err != nil || l == nil || l.Film != film {
			t.Errorf("%q: %+v %v", art, l, err)
		}
	}
}

// Ein Cover, das lange braucht, hält die Seite nicht auf: sie steht ohne es da,
// und die nächste hat es. Kommt es nicht, wird nicht dauernd danach gefragt.
func TestEinLangsamesCoverHaeltNichtAuf(t *testing.T) {
	frei, gefragt := make(chan struct{}), make(chan struct{}, 10)
	art := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		gefragt <- struct{}{}
		<-frei
		w.Header().Set("Content-Type", "image/png")
		w.WriteHeader(art)
		png.Encode(w, image.NewGray(image.Rect(0, 0, 40, 40)))
	}))
	defer srv.Close()
	cfg := StartConfig{HA: &ha.Client{URL: srv.URL, Token: "t"}}
	l := &azLaeuft{Hier: true, Titel: "Mondlied", Bild: "a", dort: player.Raum{Spieler: "media_player.kueche"}}
	var c raumCovers
	for range 2 {
		if m, kommt := c.musik(t.Context(), cfg, l); m.Bild != nil || !kommt {
			t.Fatalf("still on its way: %v %v", m.Bild, kommt)
		}
	}
	close(frei)
	bis := func(ok func(*kinderbild.RaumMusik, bool) bool) {
		t.Helper()
		for range 500 {
			if ok(c.musik(t.Context(), cfg, l)) {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Error("it never came to that")
	}
	bis(func(m *kinderbild.RaumMusik, kommt bool) bool { return m.Bild != nil && !kommt })
	if n := len(gefragt); n != 1 {
		t.Errorf("asked %d times", n)
	}
	art, l.Bild = http.StatusBadGateway, "b"
	bis(func(m *kinderbild.RaumMusik, kommt bool) bool { return m.Bild == nil && !kommt })
	c.musik(t.Context(), cfg, l)
	if n := len(gefragt); n != 2 {
		t.Errorf("one that does not come was asked for %d times", n-1)
	}
}
