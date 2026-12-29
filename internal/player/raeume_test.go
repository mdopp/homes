package player

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha/hafake"
)

// haus is a house with four rooms: Küche and Bad are Google speakers with
// Music Assistant's player beside them, Nabu only Music Assistant's.
func haus(t *testing.T) (*Lautsprecher, *hafake.HA) {
	t.Helper()
	f := hafake.New("ha")
	t.Cleanup(f.Close)
	f.ApplyCalls(true)
	alles := kannPlay | kannSeek | kannPause | kannStop | kannLaut
	var entities, geraete []map[string]any
	for _, r := range []string{"Küche ", "Bad"} {
		id := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(r, "ü", "ue")))
		f.Set("media_player."+id, "idle", map[string]any{"friendly_name": r, "supported_features": alles, "volume_level": 0.3})
		f.Set("media_player."+id+"_ma", "idle", map[string]any{"friendly_name": r, "supported_features": alles, "volume_level": 0.3})
		entities = append(entities, map[string]any{"entity_id": "media_player." + id, "platform": "cast", "device_id": id + "1"},
			map[string]any{"entity_id": "media_player." + id + "_ma", "platform": "music_assistant", "device_id": id + "2"})
		geraete = append(geraete, map[string]any{"id": id + "1", "identifiers": [][]string{{"cast", id + "aabbccddeeff"}}}, map[string]any{"id": id + "2", "identifiers": [][]string{{"music_assistant", id + "aabbccddeeff"}}})
	}
	f.Set("media_player.nabu", "idle", map[string]any{"friendly_name": "Nabu", "supported_features": alles})
	entities = append(entities, map[string]any{"entity_id": "media_player.nabu", "platform": "music_assistant"})
	f.SetRegistries(nil, geraete, entities)
	l := neueBoxen(f)
	return l, f
}

func spielt(titel, uri string) map[string]any {
	return map[string]any{"friendly_name": "Küche ", "supported_features": kannPlay | kannSeek | kannPause | kannStop | kannLaut, "volume_level": 0.3, "app_id": "music_assistant",
		"media_title": titel, "media_artist": "Band", "media_content_id": uri, "media_position": 12.0, "media_duration": 200.0}
}

func raeume(t *testing.T, l *Lautsprecher) []Raum {
	t.Helper()
	rs, err := l.Raeume(daheim.Erlaubt(t.Context()))
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

// A Google speaker with Music Assistant's stream on it is one room, with
// Music Assistant's title, and its list is everybody's.
func TestRaumMitListe(t *testing.T) {
	l, f := haus(t)
	if rs := raeume(t, l); len(rs) != 0 {
		t.Fatalf("a quiet house: %+v", rs)
	}
	f.Set("media_player.kueche", "playing", map[string]any{"friendly_name": "Küche ", "supported_features": kannPlay, "media_content_id": "http://box:8097/flow/x.flac", "media_title": "Music Assistant"})
	f.Set("media_player.kueche_ma", "playing", spielt("Moos", "library://track/1"))
	f.SetQueue("media_player.kueche_ma", 1, 0, "library://track/0", "library://track/1", "library://track/2", "library://track/3")
	f.Set("media_player.bad", "buffering", map[string]any{"friendly_name": "Bad", "supported_features": kannPlay, "app_id": "Spotify", "media_title": "Fremd", "media_content_id": "spotify:x"})
	rs := raeume(t, l)
	slices.SortFunc(rs, func(a, b Raum) int { return -strings.Compare(a.ID, b.ID) })
	if len(rs) != 2 || rs[0].ID != "media_player.kueche" || rs[0].Name != "Küche" || rs[0].Titel != "Moos" || rs[0].Von != "Band" ||
		rs[0].Art != ArtMusik || !rs[0].Spielt || !rs[0].Liste || !rs[0].Umzug || !rs[0].Google || rs[0].Dauer != 200 {
		t.Fatalf("%+v", rs)
	}
	if b := rs[1]; b.Art != ArtAndere || b.Liste || b.Umzug || b.Titel != "Fremd" {
		t.Errorf("another app's: %+v", b)
	}
	q, err := l.RaumListe(daheim.Erlaubt(t.Context()), "media_player.kueche")
	if err != nil || q.Stelle != 1 || len(q.Lieder) != 4 || q.Lieder[1].Titel != "Lied 1" || q.Lieder[1].Von != "Band" {
		t.Fatalf("%+v %v", q, err)
	}
	if q, err := l.RaumListe(daheim.Erlaubt(t.Context()), "media_player.bad"); err != nil || q.Lieder == nil || len(q.Lieder) != 0 {
		t.Errorf("another app has a list: %+v %v", q, err)
	}
	if _, err := l.RaumListe(daheim.Erlaubt(t.Context()), "media_player.nabu"); err != ErrNichts {
		t.Errorf("a quiet room: %v", err)
	}
	ctx := daheim.Erlaubt(t.Context())
	if _, err := l.RaumSteuern(ctx, "media_player.kueche", "pause", 0); err != nil {
		t.Fatal(err)
	}
	if c := letzter(f); c.Service != "media_pause" || c.Data["entity_id"] != "media_player.kueche_ma" {
		t.Errorf("paused by %+v", c)
	}
	if _, err := l.RaumSteuern(t.Context(), "media_player.kueche", "weiter", 0); !errors.Is(err, daheim.ErrDraussen) {
		t.Errorf("from outside: %v", err)
	}
}

// A station's song hides neither the station nor, on a display, the speaker
// (owner 2026-12-29: „das von wo geht verloren“); an address is no name.
func TestRaumSagtDenSender(t *testing.T) {
	l, f := haus(t)
	f.Set("media_player.kueche_ma", "playing", spielt("Moos", "library://radio/7"))
	f.SetQueue("media_player.kueche_ma", 0, 0, "library://radio/7")
	if rs := raeume(t, l); len(rs) != 1 || rs[0].Art != ArtRadio || rs[0].Titel != "Moos" || rs[0].Sender != "Lied 7" {
		t.Errorf("%+v", rs)
	}
	f.Set("media_player.kueche_ma", "playing", spielt("Lied 7", "library://radio/7"))
	if rs := raeume(t, l); rs[0].Sender != "" {
		t.Errorf("said twice: %+v", rs)
	}
	f.Set("media_player.kueche_ma", "playing", spielt("Moos", "library://track/7"))
	if rs := raeume(t, l); rs[0].Sender != "" {
		t.Errorf("a song has no station: %+v", rs)
	}
}

func letzter(f *hafake.HA) hafake.Call {
	cs := slices.DeleteFunc(f.Calls(), func(c hafake.Call) bool { return c.Service == "get_queue" })
	return cs[len(cs)-1]
}

// Two people change one list: added, laid next, moved, taken out; who laid
// a song on stays with it.
func TestEineListeFuerAlle(t *testing.T) {
	l, f := haus(t)
	ctx := daheim.Erlaubt(t.Context())
	const kueche, ma = "media_player.kueche", "media_player.kueche_ma"
	f.Set(ma, "playing", spielt("a", "library://track/a"))
	f.SetQueue(ma, 0, 0, "library://track/a", "library://track/b")
	l.Gestartet(ctx, kueche, "Anna")
	aendern := func(wer string, a Aendern, soll ...string) Liste {
		t.Helper()
		q, _, err := l.RaumAendern(ctx, kueche, a, wer)
		if err != nil {
			t.Fatalf("%+v: %v", a, err)
		}
		var ist []string
		for _, e := range q.Lieder[q.Stelle:] {
			ist = append(ist, strings.TrimPrefix(e.Titel, "Lied ")+":"+e.Wer)
		}
		if !slices.Equal(ist, soll) {
			t.Fatalf("%+v: %v, want %v", a, ist, soll)
		}
		return q
	}
	aendern("Ben", Aendern{Was: "dazu", Lieder: []string{"c"}}, "a:Anna", "b:Anna", "c:Ben")
	q := aendern("Ben", Aendern{Was: "danach", Lieder: []string{"d"}}, "a:Anna", "d:Ben", "b:Anna", "c:Ben")
	q = aendern("Anna", Aendern{Was: "schieben", ID: q.Lieder[3].ID, Um: -2}, "a:Anna", "c:Ben", "d:Ben", "b:Anna")
	q = aendern("Anna", Aendern{Was: "weg", ID: q.Lieder[2].ID}, "a:Anna", "c:Ben", "b:Anna")
	if rs := raeume(t, l); rs[0].Wer != "Anna" {
		t.Errorf("who laid it on: %+v", rs[0])
	}
	if _, _, err := l.RaumAendern(ctx, kueche, Aendern{Was: "weg", ID: "längst weg"}, "Anna"); err != ErrVeraendert {
		t.Errorf("a song that is gone: %v", err)
	}
	if _, _, err := l.RaumAendern(ctx, kueche, Aendern{Was: "weg", ID: q.Lieder[0].ID}, "Anna"); err != ErrGleich {
		t.Errorf("the song that plays: %v", err)
	}
	q = aendern("Anna", Aendern{Was: "weg", ID: q.Lieder[1].ID}, "a:Anna", "b:Anna")
	if _, _, err := l.RaumAendern(ctx, kueche, Aendern{Was: "weg", ID: q.Lieder[1].ID}, "Anna"); err != ErrLetztes {
		t.Errorf("the last one: %v", err)
	}
	if _, _, err := l.RaumAendern(ctx, kueche, Aendern{Was: "tanzen"}, "Anna"); err != ErrBefehl {
		t.Errorf("an order nobody knows: %v", err)
	}
	if _, _, err := l.RaumAendern(t.Context(), kueche, Aendern{Was: "dazu", Lieder: []string{"x"}}, "Anna"); !errors.Is(err, daheim.ErrDraussen) {
		t.Errorf("from outside: %v", err)
	}
}

// The speaker holds its next song already: that one stays, once, and the
// others keep their order behind it.
func TestDasNaechsteBleibt(t *testing.T) {
	l, f := haus(t)
	ctx := daheim.Erlaubt(t.Context())
	const ma = "media_player.kueche_ma"
	f.Set(ma, "playing", spielt("a", "library://track/a"))
	f.SetQueue(ma, 0, 1, "library://track/a", "library://track/b", "library://track/c", "library://track/d")
	q, _ := l.RaumListe(ctx, "media_player.kueche")
	if _, _, err := l.RaumAendern(ctx, "media_player.kueche", Aendern{Was: "schieben", ID: q.Lieder[3].ID, Um: -1}, "Anna"); err != nil {
		t.Fatal(err)
	}
	if got := f.Queue(ma); !slices.Equal(got, []string{"library://track/a", "library://track/b", "library://track/d", "library://track/c"}) {
		t.Errorf("%v", got)
	}
	q, _ = l.RaumListe(ctx, "media_player.kueche")
	if _, _, err := l.RaumAendern(ctx, "media_player.kueche", Aendern{Was: "weg", ID: q.Lieder[1].ID}, "Anna"); err != ErrGleich {
		t.Errorf("the next one taken out: %v", err)
	}
	if got := f.Queue(ma); !slices.Equal(got, []string{"library://track/a", "library://track/b", "library://track/d", "library://track/c"}) {
		t.Errorf("after the refusal: %v", got)
	}
}

// An episode, started by Anna, goes to another room at its place; a list
// goes whole; what another app plays stays.
func TestUmziehen(t *testing.T) {
	l, f := haus(t)
	ctx := daheim.Erlaubt(t.Context())
	if _, _, err := l.Spielen(ctx, "media_player.kueche", adresse, 600, Worte{Titel: "Folge 7", Von: "Podcast", Bild: "https://x.example/b.jpg"}); err != nil {
		t.Fatal(err)
	}
	l.Gestartet(ctx, "media_player.kueche", "Anna")
	rs := raeume(t, l)
	if len(rs) != 1 || rs[0].Art != ArtFolge || rs[0].Titel != "Folge 7" || rs[0].Wer != "Anna" || rs[0].Bild == "" || rs[0].Liste || !rs[0].Umzug {
		t.Fatalf("%+v", rs)
	}
	if _, err := l.Umziehen(ctx, "media_player.kueche", "media_player.bad"); err != nil {
		t.Fatal(err)
	}
	rs = raeume(t, l)
	if len(rs) != 1 || rs[0].ID != "media_player.bad" || rs[0].Titel != "Folge 7" || rs[0].Wer != "Anna" || rs[0].Sekunden == nil || *rs[0].Sekunden < 600 {
		t.Fatalf("%+v", rs)
	}
	f.Set("media_player.kueche_ma", "playing", spielt("a", "library://track/a"))
	f.SetQueue("media_player.kueche_ma", 0, 0, "library://track/a", "library://track/b")
	if _, err := l.Umziehen(ctx, "media_player.kueche", "media_player.nabu"); err != nil {
		t.Fatal(err)
	}
	if c := letzter(f); c.Service != "transfer_queue" || c.Data["entity_id"] != "media_player.nabu" || c.Data["source_player"] != "media_player.kueche_ma" {
		t.Errorf("%+v", c)
	}
	f.Set("media_player.kueche", "playing", map[string]any{"friendly_name": "Küche", "supported_features": kannPlay, "app_id": "Spotify", "media_content_id": "spotify:x"})
	if _, err := l.Umziehen(ctx, "media_player.kueche", "media_player.nabu"); err != ErrBleibt {
		t.Errorf("another app's: %v", err)
	}
	if _, err := l.Umziehen(t.Context(), "media_player.bad", "media_player.kueche"); !errors.Is(err, daheim.ErrDraussen) {
		t.Errorf("from outside: %v", err)
	}
}

// Paused since yesterday is over.
func TestLangeStillIstVorbei(t *testing.T) {
	s := maStand("paused", time.Now().Add(-3*time.Hour))
	if aktiv(s) {
		t.Error("paused for three hours counts as playing")
	}
	if !aktiv(maStand("paused", time.Now().Add(-time.Hour))) {
		t.Error("paused an hour ago does not")
	}
}

// Something new laid on is told from what went on: the phones bring back a notice that was put away.
func TestSeitWannUndSchlafuhr(t *testing.T) {
	l, f := haus(t)
	f.Set("media_player.kueche", "playing", map[string]any{"friendly_name": "Küche ", "supported_features": kannPlay, "media_content_id": "http://box:8097/flow/x.flac"})
	f.Set("media_player.kueche_ma", "playing", spielt("Moos", "library://track/1"))
	f.SetQueue("media_player.kueche_ma", 0, 0, "library://track/1")
	if r := raeume(t, l)[0]; r.Seit != 0 || r.Schlaf != nil {
		t.Fatalf("started by voice: %+v", r)
	}
	ctx := daheim.Erlaubt(t.Context())
	l.Gestartet(ctx, "media_player.kueche", "Anna")
	if _, err := l.RaumSteuern(ctx, "media_player.kueche", "schlaf", 30); err != nil {
		t.Fatal(err)
	}
	r := raeume(t, l)[0]
	if r.Seit == 0 || r.Wer != "Anna" || r.Schlaf == nil || *r.Schlaf < 1700 || *r.Schlaf > 1800 {
		t.Errorf("%+v", r)
	}
	if _, err := l.RaumSteuern(ctx, "media_player.kueche", "schlaf", 0); err != nil {
		t.Fatal(err)
	}
}

// To a later song of the list: those between are left out, also one the
// speaker holds already; what plays, what was played and an unknown one are none.
func TestZuEinemLiedDerListe(t *testing.T) {
	const kueche, ma = "media_player.kueche", "media_player.kueche_ma"
	for fest := range 2 {
		l, f := haus(t)
		f.ApplyCalls(true)
		ctx := daheim.Erlaubt(t.Context())
		f.Set(ma, "playing", spielt("Lied a", "library://track/a"))
		f.SetQueue(ma, 0, fest, "library://track/a", "library://track/b", "library://track/c", "library://track/d", "library://track/e")
		q, err := l.RaumListe(ctx, kueche)
		if err != nil {
			t.Fatal(err)
		}
		if err := l.RaumAb(ctx, kueche, q.Lieder[3].ID); err != nil {
			t.Fatal(err)
		}
		if got := f.Queue(ma); len(got) != 2 || got[0] != "library://track/d" || got[1] != "library://track/e" {
			t.Errorf("held %d: %v", fest, got)
		}
		for _, id := range []string{q.Lieder[0].ID, "längst weg"} {
			if err := l.RaumAb(ctx, kueche, id); err != ErrVeraendert {
				t.Errorf("%s: %v", id, err)
			}
		}
		if q, _ = l.RaumListe(ctx, kueche); l.RaumAb(ctx, kueche, q.Lieder[q.Stelle+1].ID) != nil || len(f.Queue(ma)) != 1 {
			t.Errorf("the very next: %v", f.Queue(ma))
		}
	}
}
