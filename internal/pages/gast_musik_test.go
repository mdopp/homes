package pages

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/radio"
)

// gastMitMusik is gastHaus with a station, anna's playlists and two speakers:
// Küche (reached by Cast and by Music Assistant, invited by its room through
// the first) and Bad, which no guest here has.
func gastMitMusik(t *testing.T, musik gast.Musik) (*hafake.HA, StartConfig, string, string) {
	t.Helper()
	fake, cfg, _ := gastHaus(t)
	fake.SetRegistries([]map[string]any{{"area_id": "kueche", "name": "Küche"}, {"area_id": "bad", "name": "Bad"}},
		[]map[string]any{{"id": "d1", "identifiers": [][]string{{"cast", "aabbccddeeff"}}}, {"id": "d2", "identifiers": [][]string{{"music_assistant", "aabbccddeeff"}}}},
		[]map[string]any{{"entity_id": "media_player.kueche", "area_id": "kueche", "platform": "cast", "device_id": "d1"}, {"entity_id": "media_player.kueche_ma", "area_id": "kueche", "platform": "music_assistant", "device_id": "d2"},
			{"entity_id": "media_player.bad_ma", "area_id": "bad", "platform": "music_assistant"}, {"entity_id": "light.flur"}})
	for id, name := range map[string]string{"media_player.kueche": "Küchenbox", "media_player.kueche_ma": "Küchenbox", "media_player.bad_ma": "Badbox"} {
		fake.Set(id, "idle", map[string]any{"friendly_name": name, "supported_features": 512.0 + 1 + 4096})
	}
	strom := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("Content-Type", "audio/mpeg") }))
	t.Cleanup(strom.Close)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "sender.m3u"), []byte("#EXTM3U\n#EXTINF:-1,Welle Nord\n"+strom.URL+"/nord\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rad := radio.Open(dir)
	rad.Fetch, rad.Verzeichnis = abruf.Fetcher{AllowPrivate: true}, strom.URL
	cfg.GastMusik = &GastMusik{Boxen: &player.Lautsprecher{HA: cfg.HA, Fetch: abruf.Fetcher{AllowPrivate: true}, Schritt: time.Millisecond, Sender: rad.Ist}, Radio: rad,
		Listen: func(_ context.Context, person string) ([]jellyfin.Playlist, error) {
			if person != "anna" {
				return nil, nil
			}
			return []jellyfin.Playlist{{ID: "p1", Name: "Sommerfest", Lieder: []string{"l1", "l2"}}, {ID: "p2", Name: "Nur für mich", Lieder: []string{"l3"}}, {ID: "p3", Name: "Leer"}}, nil
		}}
	token, _, err := cfg.Gaeste.Neu("anna", "Paul", []string{"Küche"}, []string{"light.flur"}, musik, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	gastDrin(t, cfg, token, "Paul")
	return fake, cfg, token, strom.URL + "/nord"
}

var alleMusik = gast.Musik{Radio: true, Listen: []gast.Liste{{ID: "p1", Name: "Sommerfest"}}}

func gespielt(fake *hafake.HA) (n int) {
	for _, c := range fake.Calls() {
		if c.Service == "play_media" {
			n++
		}
	}
	return n
}

// Der Gast sieht die Sender und die eine gewählte Playlist, nur auf dem
// Lautsprecher, den die Einladung nennt; ohne Musik in der Einladung nichts davon.
func TestGastSiehtSeineMusik(t *testing.T) {
	_, cfg, token, _ := gastMitMusik(t, alleMusik)
	_, body, _ := strings.Cut(gastReq(t, Gast(cfg), "GET", GastPrefix+token, zuhauseIP, nil, map[string]string{"Accept-Language": "de"}).Body.String(), "<h1>")
	mustContain(t, body, "Auf Küchenbox aussuchen", "Welle Nord", "Sommerfest", `value="media_player.kueche_ma"`, `data-laeuft="Startet …"`)
	mustNotContain(t, body, "Badbox", "Nur für mich", "Leer<")

	_, cfg, token, _ = gastMitMusik(t, gast.Musik{})
	_, body, _ = strings.Cut(gastReq(t, Gast(cfg), "GET", GastPrefix+token, zuhauseIP, nil, nil).Body.String(), "<h1>")
	mustNotContain(t, body, "aussuchen", "Welle Nord", "Sommerfest")
}

// Ein Tipp spielt; der Link zählt es mit.
func TestGastSpielt(t *testing.T) {
	fake, cfg, token, nord := gastMitMusik(t, alleMusik)
	fake.ApplyCalls(true)
	for tun, wert := range map[string]string{gastSender: nord, gastListe: "p1"} {
		rec := gastReq(t, Gast(cfg), "POST", GastPrefix+token, zuhauseIP, url.Values{"geraet": {"media_player.kueche_ma"}, "tun": {tun}, "wert": {wert}}, nil)
		if rec.Code != http.StatusSeeOther {
			t.Errorf("%s: %d %s", tun, rec.Code, rec.Body)
		}
	}
	if n := gespielt(fake); n != 2 {
		t.Errorf("played %d", n)
	}
	if alle, _ := cfg.Gaeste.Alle(); alle[0].Mal != 2 {
		t.Errorf("counted %d", alle[0].Mal)
	}
}

// Was die Einladung nicht nennt, spielt nie: ein anderer Lautsprecher, eine
// andere Playlist, eine fremde Adresse, von draußen, eine Einladung ohne Musik.
func TestGastSpieltNichtsAnderes(t *testing.T) {
	fake, cfg, token, nord := gastMitMusik(t, alleMusik)
	_, ohne, tokenOhne, _ := gastMitMusik(t, gast.Musik{})
	for _, c := range []struct {
		name                      string
		cfg                       StartConfig
		token, ip, box, tun, wert string
		code                      int
	}{
		{"Bad", cfg, token, zuhauseIP, "media_player.bad_ma", gastSender, nord, http.StatusForbidden},
		{"fremde Playlist", cfg, token, zuhauseIP, "media_player.kueche_ma", gastListe, "p2", http.StatusForbidden},
		{"fremde Adresse", cfg, token, zuhauseIP, "media_player.kueche_ma", gastSender, "https://boese.example/x", http.StatusBadGateway},
		{"draußen", cfg, token, draussenIP, "media_player.kueche_ma", gastSender, nord, http.StatusForbidden},
		{"ohne Musik", ohne, tokenOhne, zuhauseIP, "media_player.kueche_ma", gastSender, nord, http.StatusForbidden},
	} {
		rec := gastReq(t, Gast(c.cfg), "POST", GastPrefix+c.token, c.ip, url.Values{"geraet": {c.box}, "tun": {c.tun}, "wert": {c.wert}}, map[string]string{"X-Homes-Skript": "1"})
		if rec.Code != c.code {
			t.Errorf("%s: %d %s", c.name, rec.Code, rec.Body)
		}
	}
	if n := gespielt(fake); n != 0 {
		t.Errorf("played %d", n)
	}
}

// Beim Einladen: die eigenen Playlists zur Wahl, und ohne Lautsprecher sagt die Seite es.
func TestGaesteMusikWaehlen(t *testing.T) {
	_, cfg, _, _ := gastMitMusik(t, gast.Musik{})
	h := Gaeste(cfg)
	_, body, _ := strings.Cut(gaesteReq(t, h, "GET", nil, "admins").Body.String(), "<h1>")
	mustContain(t, body, "Welche Musik darf der Gast aussuchen?", "Eure Radiosender", "Deine Playlist „Sommerfest“")
	mustNotContain(t, body, "„Leer“")
	f := url.Values{"geraet": {"light.flur"}, "dauer": {"immer"}, "musik": {"radio"}, "liste": {"p1"}}
	mustContain(t, gaesteReq(t, h, "POST", f, "admins").Body.String(), "Gib oben auch einen Lautsprecher frei")
	f["raum"] = []string{"Küche"}
	if rec := gaesteReq(t, h, "POST", f, "admins"); !gastLinkRE.MatchString(rec.Body.String()) {
		t.Fatalf("no link: %d", rec.Code)
	}
	alle, _ := cfg.Gaeste.Alle()
	if m := alle[0].Musik; !m.Radio || len(m.Listen) != 1 || m.Listen[0] != (gast.Liste{ID: "p1", Name: "Sommerfest"}) {
		t.Errorf("kept %+v", m)
	}
	f["liste"] = []string{"fremd"}
	mustContain(t, gaesteReq(t, h, "POST", f, "admins").Body.String(), "Eine der Playlists gibt es nicht mehr")
}

// Ein Lautsprecher steht nur einmal da, die Bildschirm-Anzeige von Music
// Assistant nie, und was nicht antwortet auch nicht (Feldbild 2026-12-26).
func TestGastSiehtJedenLautsprecherEinmal(t *testing.T) {
	fake, cfg, token, _ := gastMitMusik(t, gast.Musik{})
	fake.SetRegistries([]map[string]any{{"area_id": "kueche", "name": "Küche"}},
		[]map[string]any{{"id": "d1", "identifiers": [][]string{{"cast", "ddd3b687070104cf22c1"}}}, {"id": "d2", "identifiers": [][]string{{"music_assistant", "ddd3b687-0701-04cf-22c1"}}}},
		[]map[string]any{{"entity_id": "media_player.kueche", "area_id": "kueche", "platform": "cast", "device_id": "d1"}, {"entity_id": "media_player.kueche_ma", "area_id": "kueche", "platform": "music_assistant", "device_id": "d2"},
			{"entity_id": "media_player.schirm", "area_id": "kueche", "platform": "music_assistant", "unique_id": "dashboard:x1"}, {"entity_id": "light.stumm", "area_id": "kueche"}})
	fake.Set("media_player.schirm", "idle", map[string]any{"friendly_name": "Küchenschirm", "supported_features": 512.0 + 1})
	fake.Set("light.stumm", "unavailable", map[string]any{"friendly_name": "Stumme Lampe"})
	var a gastAntwort
	json.Unmarshal(gastReq(t, Gast(cfg), "GET", GastPrefix+token, zuhauseIP, nil, map[string]string{"Accept": gastJSON}).Body.Bytes(), &a)
	var ids []string
	for _, r := range a.Raeume {
		for _, c := range r.Cards {
			if id := c["entity_id"].(string); id != "light.flur" {
				ids = append(ids, id)
			}
		}
	}
	if !slices.Equal(ids, []string{"media_player.kueche_ma"}) {
		t.Errorf("the devices: %v", ids)
	}
}
