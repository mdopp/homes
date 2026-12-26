package pages

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/gast"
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
	b := k.Zeilen[0].Knoepfe[0]
	if m := a.Musik; m == nil || len(m.Boxen) == 0 || m.Boxen[0].ID != b.Name || len(m.Wahl) == 0 || m.Wahl[0].Tun != b.Tun || m.Wahl[0].Wert != b.Wert {
		t.Errorf("the app's covers: %+v", a.Musik)
	}
	rec := gastReq(t, Gast(cfg), "POST", GastPrefix+token, zuhauseIP, url.Values{"geraet": {b.Name}, "tun": {b.Tun}, "wert": {b.Wert}}, hdr)
	if rec.Code != http.StatusOK || gespielt(fake) != 1 {
		t.Errorf("%d, played %d\n%s", rec.Code, gespielt(fake), rec.Body)
	}
}
