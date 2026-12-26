package pages

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/modul"
)

// The app's „Für dich“ says what the page says, its buttons do what the
// page's do, and each person sees her own only.
func TestFuerDichApp(t *testing.T) {
	cfg, _, bf, _ := fuerDichCfg(t)
	cfg.PublicURL = "https://www.box.test"
	cfg.Einrichtung = &einrichten.Quellen{Module: &modul.Liste{}, Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"michael"}, true }}}
	karte := bf.Karte("Druckerseite", "blocked")
	bf.Schreibt(karte, "werkstatt", "Angehalten: seit 15:58 keine Änderung.")
	h := FuerDichApp(cfg)
	ruf := func(person, body string) (out fdAntwort, code int, roh string) {
		r := httptest.NewRequest("GET", "/napi/fuer-dich", nil)
		if body != "" {
			r = httptest.NewRequest("POST", "/napi/fuer-dich", strings.NewReader(body))
		}
		r.Header.Set("Remote-Groups", "admins") // what a phone claims of itself counts nothing
		rec := httptest.NewRecorder()
		h(rec, r, person)
		json.Unmarshal(rec.Body.Bytes(), &out)
		return out, rec.Code, rec.Body.String()
	}
	zeile := func(a fdAntwort, titel string) (karte string, z fdZeile) {
		for _, k := range a.Karten {
			for _, z := range k.Zeilen {
				if strings.Contains(z.Titel, titel) {
					return k.Titel, z
				}
			}
		}
		return "", fdZeile{}
	}

	a, code, roh := ruf("michael", "")
	if code != 200 {
		t.Fatalf("%d %s", code, roh)
	}
	if k, _ := zeile(a, "Zweite Festplatte"); k != "Wenn du mal Zeit hast" {
		t.Errorf("the admins' task is under %q: %s", k, roh)
	}
	k, z := zeile(a, "Druckerseite")
	if k != "Entscheiden" || len(z.Knoepfe) == 0 {
		t.Fatalf("the stuck card: %q %+v %s", k, z, roh)
	}
	if z.Knoepfe[0].Tun == "weiter" {
		body, _ := json.Marshal(z.Knoepfe[0])
		if a, code, roh := ruf("michael", string(body)); code != 200 || a.Satz != "Der Auftrag läuft weiter." {
			t.Errorf("„Weiter versuchen“: %d %s", code, roh)
		}
	}
	b, _, roh := ruf("anna", "")
	mustNotContain(t, roh, "Zweite Festplatte", "Druckerseite", "Bens Lautsprecher")
	k, z = zeile(b, "Annas Signal")
	if k != "Wenn du mal Zeit hast" || len(z.Knoepfe) < 2 {
		t.Fatalf("Annas task: %q %+v", k, z)
	}
	spaeter := z.Knoepfe[len(z.Knoepfe)-2]
	if spaeter.Wort != "Später" || z.Knoepfe[len(z.Knoepfe)-1].Frage == "" {
		t.Errorf("the buttons: %+v", z.Knoepfe)
	}
	body, _ := json.Marshal(spaeter)
	b, code, roh = ruf("anna", string(body))
	if k, z := zeile(b, "Annas Signal"); code != 200 || k != "Weggelegt" || b.Satz != "Kommt in vier Wochen wieder." || z.Knoepfe[0].Tun != "zurueck" {
		t.Errorf("after „Später“: %d %q %s", code, k, roh)
	}
	// somebody else's task, a stuck card without being an admin, nonsense
	for body, want := range map[string]int{`{"tun":"nicht","id":7}`: 409, `{"tun":"weiter","name":"` + karte + `"}`: 403, `{"tun":"alles"}`: 400, `nichts`: 400} {
		if _, code, roh := ruf("anna", body); code != want || !strings.Contains(roh, `"fehler"`) {
			t.Errorf("%s → %d %s, want %d", body, code, roh, want)
		}
	}
}
