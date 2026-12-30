package pages

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/buecher/buecherfake"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/kinderbild"
	"github.com/mdopp/homes/internal/player"
)

// Das Kind stellt seinen Wecker am Display. Er sagt auf dem Lautsprecher guten
// Morgen, immer wieder und lauter, nie lauter als erlaubt, bis jemand wach
// ist; danach ist der Lautsprecher, wie er war. Lampen schaltet es nur in
// seinem Raum.
func TestWeckerAmDisplay(t *testing.T) {
	const box = "media_player.kind"
	fake, cfg, _ := gastHaus(t)
	fake.Set(box, "idle", map[string]any{"friendly_name": "Kinderzimmer", "volume_level": 0.1, "supported_features": 512.0 + 1 + 4 + 16384})
	fake.Set("tts.google_translate", "unknown", nil)
	fake.Set("tts.piper", "unknown", nil)
	var uhr atomic.Int64
	uhr.Store(time.Date(2027, 3, 26, 6, 0, 0, 0, time.UTC).UnixNano()) // a Friday
	cfg.Now, cfg.Loc = func() time.Time { return time.Unix(0, uhr.Load()).UTC() }, time.UTC
	var err error
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	cfg.Anzeigen.Now = cfg.Now
	boxen := &player.Lautsprecher{HA: cfg.HA, Schritt: time.Millisecond}
	k := &KinderSpieler{Boxen: boxen, Mit: &player.Mitschrift{Boxen: boxen, Stellen: player.Open(nil, t.TempDir())}, Ruf: 5 * time.Millisecond}
	cfg.Kinder = k
	code, _, _ := cfg.Anzeigen.Anbieten("anna")
	a, key, err := cfg.Anzeigen.Einloesen(code)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Anzeigen.Stellen(a.ID, "Küche")
	cfg.Anzeigen.FuerKinder(a.ID, &anzeige.Kinder{Von: "anna", Box: box, Laut: 40, Dinge: []anzeige.Ding{{Art: anzeige.Podcast, ID: "x", Titel: "Waldfunk"}}})
	tuer := Anzeige(cfg)
	ruf := func(body string) http.Header {
		t.Helper()
		r := httptest.NewRequest("GET", kinderBildPfad, nil)
		if body != "" {
			r = httptest.NewRequest("POST", kinderTippPfad, strings.NewReader(body))
		}
		r.Header.Set("X-Forwarded-For", imWLAN)
		r.Header.Set("Authorization", "Bearer "+key)
		rec := httptest.NewRecorder()
		tuer(rec, r)
		if rec.Code != 200 {
			t.Fatalf("%s: %d %s", body, rec.Code, rec.Body)
		}
		return rec.Header()
	}
	tippen := func(tun, id string) http.Header { // where the picture has it
		t.Helper()
		x, _ := cfg.Anzeigen.Wer(key)
		_, fs := k.malen(t.Context(), cfg, x)
		for _, f := range fs {
			if m := f.Wo.Min.Add(f.Wo.Size().Div(2)); f.Tun == tun && f.ID == id {
				return ruf(`{"x":` + strconv.Itoa(m.X) + `,"y":` + strconv.Itoa(m.Y) + `}`)
			}
		}
		t.Fatalf("no %s %s in %+v", tun, id, fs)
		return nil
	}
	gerufen := func(dienst string) (n int) {
		for _, c := range fake.Calls() {
			if c.Service == dienst {
				n++
			}
		}
		return n
	}
	laut := func() any { s, _ := cfg.HA.State(t.Context(), box); return s.Attributes["volume_level"] }
	bis := func(was string, f func() bool) {
		t.Helper()
		for range 400 {
			if f() {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("never: %s", was)
	}

	if h := ruf(""); h.Get(schlafKopf) != kinderSchlaf || h.Get(weckKopf) != "" {
		t.Errorf("no alarm: %v", h)
	}
	tippen(kinderbild.Reiter, kinderbild.KindRaum)
	tippen(kinderbild.Schalten, "light.kueche")
	if s, _ := cfg.HA.State(t.Context(), "light.kueche"); s.State != "off" {
		t.Errorf("its lamp: %s", s.State)
	}
	if h := tippen(kinderbild.Reiter, kinderbild.KindUhr); h.Get(schlafKopf) != "" || h.Get(wiederKopf) != "60000" {
		t.Errorf("a clock goes on: %v", h)
	}
	tippen(kinderbild.WeckSeite, "")
	tippen(kinderbild.WeckZeit, "-5") // 6:55, and on
	tippen(kinderbild.Regal, "")      // a finger that slipped in changes nothing
	if h := ruf(""); h.Get(weckKopf) != "" {
		t.Error("an alarm nobody confirmed")
	}
	tippen(kinderbild.Reiter, kinderbild.KindUhr)
	tippen(kinderbild.WeckSeite, "")
	tippen(kinderbild.WeckZeit, "-5")
	tippen(kinderbild.WeckTag, "6") // Saturday, too
	tippen(kinderbild.WeckGilt, "")
	x, _ := cfg.Anzeigen.Wer(key)
	_, fertig := k.malen(t.Context(), cfg, x)
	if f, ok := kinderbild.Wo(fertig, 466, 704); ok {
		t.Errorf("a second tap on „Fertig“ meets %+v", f)
	}
	if h := tippen(kinderbild.Reiter, kinderbild.KindMedien); h.Get(weckKopf) != strconv.Itoa(55*60*1000) {
		t.Errorf("the reader is told when: %v", h)
	}

	schauen := func(plus time.Duration) { uhr.Add(int64(plus)); k.weckSchauen(t.Context(), cfg) }
	schauen(54 * time.Minute)
	if k.klingelt(a.ID) {
		t.Error("too early")
	}
	schauen(time.Minute)
	bis("it calls again and again, as loud as allowed", func() bool { return gerufen("speak") > 9 && laut() == 0.4 })
	for _, c := range fake.Calls() {
		if c.Service == "speak" && (c.Data["entity_id"] != "tts.piper" || c.Data["message"] != "Guten Morgen! Es ist 6 Uhr 55.") {
			t.Fatalf("%+v", c.Data)
		}
	}
	tippen(kinderbild.Schlummer, "")
	bis("the speaker is as it was", func() bool { return laut() == 0.1 })
	schauen(4 * time.Minute)
	if k.klingelt(a.ID) {
		t.Error("not five minutes yet")
	}
	schauen(time.Minute)
	if !k.klingelt(a.ID) {
		t.Fatal("five minutes later")
	}
	ruf(`{"taste":"kurz"}`) // the key below the screen
	if k.klingelt(a.ID) {
		t.Error("awake")
	}
	bis("and quiet", func() bool { return laut() == 0.1 })
	schauen(10 * time.Minute)
	if x, _ := cfg.Anzeigen.Wer(key); k.klingelt(a.ID) || k.weckBild(x, cfg.Now()).Wann != "morgen, Samstag" {
		t.Errorf("tomorrow again: %+v", k.weckBild(x, cfg.Now()))
	}
	tippen(kinderbild.Reiter, kinderbild.KindUhr)
	tippen(kinderbild.WeckSeite, "")
	tippen(kinderbild.WeckAn, "")
	tippen(kinderbild.WeckGilt, "")
	if h := ruf(""); h.Get(weckKopf) != "" {
		t.Error("it is off")
	}
}

// Ein Hörbuch zeigt dem Kind, in welchem Kapitel es ist und wie weit. Die
// Pfeile gehen von Kapitel zu Kapitel, zurück erst an den Anfang des
// laufenden; ein Finger auf ein Kapitel springt dorthin.
func TestKapitelAmKinderdisplay(t *testing.T) {
	fake, cfg, _, _ := gastMitMusik(t, alleMusik)
	fake.ApplyCalls(true)
	regal := t.TempDir()
	for _, datei := range []string{"01 - An Bord", "02 - Der Sturm", "03 - Land"} {
		if err := buecherfake.Lege(regal, "H. M./Der Wal/"+datei+".mp3", buecherfake.MP3(600, "")); err != nil {
			t.Fatal(err)
		}
	}
	b := buecher.Open(regal, t.TempDir())
	bs, err := b.Alle()
	if err != nil || len(bs) != 1 {
		t.Fatal(bs, err)
	}
	cfg.GastMusik.Boxen.Buch = b.Eines
	k := &KinderSpieler{Boxen: cfg.GastMusik.Boxen, Regal: b, Mit: player.NeueMitschrift(cfg.GastMusik.Boxen, player.Open(b, t.TempDir()))}
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	buch := anzeige.Ding{Art: anzeige.Buch, ID: bs[0].ID, Titel: "Der Wal"}
	a := anzeige.Anzeige{ID: "d", Kinder: &anzeige.Kinder{Von: "anna", Box: "media_player.radio", Laut: 40, Dinge: []anzeige.Ding{buch}}}
	s := kinderStand{spieler: true, ding: buch, adresse: "http://x.test/buch", seit: time.Now()}
	st := &kinderbild.Stueck{Stelle: 700, Dauer: bs[0].Dauer}
	kapitelSagen(st, bs[0].Kapitel, false)
	if st.Folge != "Der Sturm" && st.Folge != "02 - Der Sturm" || len(st.Kapitel) != 3 || !st.Vor || !st.Zurueck || !st.Liste {
		t.Errorf("%+v", st)
	}
	zs, an := k.zeilen(s, st)
	if an != 1 || len(zs) != 3 || !zs[0].Gehoert || zs[1].Gehoert {
		t.Errorf("%d %+v", an, zs)
	}
	for _, x := range []struct {
		ab      float64
		d, will int
	}{{700, 1, 2}, {700, -1, 1}, {602, -1, 0}, {3, -1, 0}} {
		s.ab = x.ab // the speaker has not said where it is yet
		k.setzen(a.ID, func(neu *kinderStand) { *neu = s })
		k.springen(daheim.Erlaubt(t.Context()), a, s, x.d)
		if ab := k.lesen(a.ID).ab; ab != bs[0].Kapitel[x.will].Start {
			t.Errorf("from %v by %d: to %v, not chapter %d", x.ab, x.d, ab, x.will)
		}
	}
	s.ab = 100
	k.setzen(a.ID, func(neu *kinderStand) { *neu = s })
	for id, will := range map[string]float64{"0.5000": bs[0].Dauer / 2, "1.0000": bs[0].Dauer - zeitEnde, "0.0000": 0} { // a finger on the bar
		k.tun(daheim.Erlaubt(t.Context()), cfg, a, kinderbild.Feld{Tun: kinderbild.Zeit, ID: id})
		if ab := k.lesen(a.ID).ab; ab != will {
			t.Errorf("%s: to %v, not %v", id, ab, will)
		}
	}
}
