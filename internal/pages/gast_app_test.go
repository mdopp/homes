package pages

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/jellyfin"
)

// Die App fragt dieselbe Adresse und bekommt dieselben Regeln: erst der Name,
// dann das Ja, dann genau die Dinge der Einladung; draußen nichts.
func TestGastInDerApp(t *testing.T) {
	_, cfg, _ := gastHaus(t)
	token, _, err := cfg.Gaeste.Neu("anna", "Mia", []string{"Küche"}, []string{"light.flur"}, gast.Musik{}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	keks := keinKeks
	frage := func(method, ip string, form url.Values) gastAntwort {
		t.Helper()
		rec := gastReq(t, Gast(cfg), method, GastPrefix+token, ip, form, map[string]string{"Accept": gastJSON, "Sec-Fetch-Site": "", "Cookie": keks})
		if cs := rec.Result().Cookies(); len(cs) == 1 {
			keks = cs[0].Name + "=" + cs[0].Value
		}
		var a gastAntwort
		if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil || strings.Contains(rec.Body.String(), "<") {
			t.Fatalf("%d, no JSON: %v\n%s", rec.Code, err, rec.Body)
		}
		if rec.Code != http.StatusOK || a.Karten == nil {
			t.Errorf("%d %s", rec.Code, rec.Body)
		}
		return a
	}
	if a := frage("GET", draussenIP, nil); a.Stand != "zu" || len(a.Karten) > 0 {
		t.Errorf("outside: %+v", a)
	}
	if a := frage("GET", zuhauseIP, nil); a.Stand != "name" || len(a.Karten) > 0 {
		t.Errorf("first the name: %+v", a)
	}
	if a := frage("POST", zuhauseIP, url.Values{"name": {" "}}); a.Stand != "name" || a.Fehler == "" {
		t.Errorf("no name: %+v", a)
	}
	if a := frage("POST", zuhauseIP, url.Values{"name": {"Mia"}}); a.Stand != "wartet" || keks == keinKeks {
		t.Errorf("then the yes: %+v %q", a, keks)
	}
	an := url.Values{"geraet": {"light.flur"}, "tun": {"light.turn_on"}}
	if a := frage("POST", zuhauseIP, an); a.Stand != "wartet" || len(a.Karten) > 0 {
		t.Errorf("nothing before the yes: %+v", a)
	}
	_, wert, _ := strings.Cut(keks, "=")
	e, p, _ := cfg.Gaeste.Gast(wert)
	cfg.Gaeste.Herein(e.ID, p.ID)
	knopf := func(a gastAntwort, zeile string) string {
		for _, k := range a.Karten {
			for _, z := range k.Zeilen {
				if z.Titel == zeile && len(z.Knoepfe) > 0 {
					return z.Knoepfe[0].Wort + " " + z.Knoepfe[0].Tun + " " + z.Knoepfe[0].Name
				}
			}
		}
		return ""
	}
	a := frage("GET", zuhauseIP, nil)
	if got := knopf(a, "Flurlicht"); a.Stand != "drin" || got != "Einschalten light.turn_on light.flur" {
		t.Errorf("in: %q %+v", got, a)
	}
	kacheln := map[string]map[string]any{}
	for _, r := range a.Raeume {
		for _, c := range r.Cards {
			kacheln[r.Room+"/"+c["entity_id"].(string)] = c
		}
	}
	rollo, radio := kacheln["Küche/cover.kueche"], kacheln["Küche/media_player.radio"]
	if len(kacheln) != 5 || kacheln["Flur/light.flur"]["state"] != "off" || rollo["supported_features"] != 11.0 || radio["text"] == nil {
		t.Errorf("the app's tiles: %v", kacheln)
	}
	b, _ := json.Marshal(a)
	for _, nie := range []string{"media_title", "/raeume/", "Badlicht", "Garagentor", "Haustür", "Geheimes Lied", "Versteckte"} {
		if strings.Contains(string(b), nie) {
			t.Errorf("a guest sees %s", nie)
		}
	}
	if a := frage("POST", zuhauseIP, an); knopf(a, "Flurlicht") != "Ausschalten light.turn_off light.flur" || a.Fehler != "" {
		t.Errorf("switched: %+v", a)
	}
	if a := frage("POST", zuhauseIP, url.Values{"geraet": {"lock.haustuer"}, "tun": {"lock.unlock"}}); a.Fehler == "" {
		t.Errorf("a lock: %+v", a)
	}
	cfg.Gaeste.Hinaus(e.ID, p.ID)
	if a := frage("GET", zuhauseIP, nil); a.Stand != "zu" {
		t.Errorf("shown out: %+v", a)
	}
}

// Die Musik ist eine Zeile je Lautsprecher, ihre Antworten die Sender und Listen.
func TestGastMusikInDerApp(t *testing.T) {
	fake, cfg, token, _ := gastMitMusik(t, gast.Musik{Radio: true})
	var a gastAntwort
	hdr := map[string]string{"Accept": gastJSON}
	json.Unmarshal(gastReq(t, Gast(cfg), "GET", GastPrefix+token, zuhauseIP, nil, hdr).Body.Bytes(), &a)
	k := a.Karten[len(a.Karten)-1]
	if k.Titel != "Musik" || len(k.Zeilen) == 0 || len(k.Zeilen[0].Knoepfe) == 0 {
		t.Fatalf("%+v", a.Karten)
	}
	for _, r := range a.Raeume {
		for _, c := range r.Cards {
			if strings.HasPrefix(c["entity_id"].(string), "media_player.") {
				t.Errorf("a speaker among the devices, though the music picks it: %v", c)
			}
		}
	}
	b := k.Zeilen[0].Knoepfe[0]
	if m := a.Musik; m == nil || len(m.Boxen) == 0 || m.Boxen[0].ID != b.Name || len(m.Wahl) == 0 || m.Wahl[0].Tun != b.Tun || m.Wahl[0].Wert != b.Wert {
		t.Errorf("the app's covers: %+v", a.Musik)
	}
	rec := gastReq(t, Gast(cfg), "POST", GastPrefix+token, zuhauseIP, url.Values{"geraet": {b.Name}, "tun": {b.Tun}, "wert": {b.Wert}}, hdr)
	if rec.Code != http.StatusOK || gespielt(fake) != 1 {
		t.Errorf("%d, played %d\n%s", rec.Code, gespielt(fake), rec.Body)
	}
}

// Der Player zeigt und steuert nur, was dieser Gast gestartet hat.
func TestGastPlayer(t *testing.T) {
	fake, cfg, token, nord := gastMitMusik(t, alleMusik)
	fake.ApplyCalls(true)
	cfg.GastMusik.Lieder = func(_ context.Context, ids []string) (out []jellyfin.Stueck) {
		for _, id := range ids {
			out = append(out, jellyfin.Stueck{ID: id, Titel: "Lied " + id, Von: "Nordlicht", AlbumID: "a" + id, Dauer: 200})
		}
		return out
	}
	cfg.GastMusik.Bild = func(_ context.Context, album string) ([]byte, error) { return []byte("bild von " + album), nil }
	cfg.GastMusik.Welle = func(context.Context, string) ([]byte, error) { return []byte{10, 100}, nil }
	cfg.GastMusik.Text = func(context.Context, string) ([]jellyfin.Zeile, error) { return []jellyfin.Zeile{{Text: "La"}}, nil }
	h, hdr := Gast(cfg), map[string]string{"Accept": gastJSON}
	const box = "media_player.kueche_ma"
	frage := func(form url.Values) (a gastAntwort) {
		method := "GET"
		if form != nil {
			method = "POST"
		}
		json.Unmarshal(gastReq(t, h, method, GastPrefix+token, zuhauseIP, form, hdr).Body.Bytes(), &a)
		if a.Musik == nil {
			t.Fatalf("no music: %+v", a)
		}
		return a
	}
	tun := func(was, wert string) gastAntwort {
		return frage(url.Values{"geraet": {box}, "tun": {was}, "wert": {wert}})
	}
	spielt := func(titel, von, inhalt string) {
		fake.Set(box, "playing", map[string]any{"friendly_name": "Küchenbox", "supported_features": 512.0 + 1 + 2 + 4 + 4096, "media_title": titel, "media_artist": von, "media_content_id": inhalt, "volume_level": 0.4, "media_position": 30.0, "media_position_updated_at": time.Now().UTC().Format(time.RFC3339)})
	}

	spielt("Geheimes Lied", "Familie", "x")
	if a := frage(nil); a.Musik.Spielt != nil {
		t.Errorf("the family's music: %+v", a.Musik.Spielt)
	}
	vorher := len(fake.Calls())
	if a := tun(gastSteuern, "pause"); a.Fehler == "" || len(fake.Calls()) != vorher {
		t.Errorf("steered the family's music: %+v", a)
	}

	tun(gastListe, "p1")
	spielt("Lied l2", "Nordlicht", "x")
	a := frage(nil)
	s := a.Musik.Spielt
	if s == nil || s.Titel != "Lied l2" || s.Von != "Nordlicht" || s.Name != "Küchenbox" || !s.Spielt || s.Dauer != 200 || s.Laut == nil || s.Sekunden == nil || len(s.Bild) != 1 || s.Bild[0] != "bild/al2" || s.Lied != "l2" {
		t.Fatalf("the guest's own: %+v", s)
	}
	if w := a.Musik.Wahl[0]; len(w.Bilder) != 2 || w.Bilder[0] != "bild/al1" {
		t.Errorf("the playlist's covers: %+v", w)
	}
	for weg, code := range map[string]int{"bild/al2": 200, "bild/al3": 404, "bild/": 404, "anderes": 404, "lied/l2": 200, "lied/l3": 404} {
		if rec := gastReq(t, h, "GET", GastPrefix+token+"/"+weg, zuhauseIP, nil, nil); rec.Code != code {
			t.Errorf("%s: %d", weg, rec.Code)
		}
	}
	if rec := gastReq(t, h, "GET", GastPrefix+token+"/bild/al2", draussenIP, nil, nil); rec.Code != http.StatusForbidden {
		t.Errorf("a cover outside: %d", rec.Code)
	}
	if b := gastReq(t, h, "GET", GastPrefix+token+"/lied/l1", zuhauseIP, nil, nil).Body.String(); !strings.Contains(b, `{"welle":[10,100],"zeilen":[{"text":"La"}]}`) {
		t.Errorf("the wave and the words: %s", b)
	}
	vorher = len(fake.Calls())
	if a := tun(gastSteuern, "laut:0.6"); a.Fehler != "" || len(fake.Calls()) != vorher+1 {
		t.Errorf("louder: %+v", a.Fehler)
	}
	for _, falsch := range []string{"aus", "laut", "laut:x", "laut:-1", "pause:3", "stand", ""} {
		if a := tun(gastSteuern, falsch); a.Fehler == "" {
			t.Errorf("%q was taken", falsch)
		}
	}
	spielt("Geheimes Lied", "Familie", "x") // somebody at home took over
	vorher = len(fake.Calls())
	if a := tun(gastSteuern, "pause"); a.Musik.Spielt != nil || len(fake.Calls()) != vorher {
		t.Errorf("taken over: %+v", a.Musik.Spielt)
	}

	tun(gastSender, nord)
	fake.Set(box, "playing", map[string]any{"friendly_name": "Küchenbox", "supported_features": 512.0 + 1 + 4096, "media_content_id": nord})
	if s := frage(nil).Musik.Spielt; s == nil || s.Titel != "Welle Nord" || s.Tun != gastSender {
		t.Errorf("the station: %+v", s)
	}
}
