package pages

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
)

// Das Wetter kommt aus Home Assistant; steht draußen ein eigenes Thermometer,
// gilt seine Zahl, von mehreren die kälteste.
func TestAnzeigeWetter(t *testing.T) {
	asked := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.URL.Path
		w.Write([]byte(`{"service_response":{"weather.haus":{"forecast":[
			{"datetime":"2026-12-29T11:00:00+00:00","condition":"pouring","temperature":9.4,"templow":2.6},
			{"datetime":"2026-12-30T11:00:00+00:00","condition":"exceptional","temperature":-1.0,"templow":-6.2},
			{"datetime":"2026-12-31T11:00:00+00:00","condition":"sunny","temperature":3}]}}}`))
	}))
	defer srv.Close()
	loc := time.FixedZone("CET", 3600)
	now := time.Date(2026, 12, 29, 23, 30, 0, 0, loc)
	mess := func(id, name, wert, art string) ha.State {
		return ha.State{EntityID: id, State: wert, Attributes: map[string]any{"friendly_name": name, "device_class": art}}
	}
	reg := ha.Registry{Rooms: map[string]string{"sensor.t1": "Terrasse", "sensor.innen": "Küche"}, Hidden: map[string]bool{"sensor.chip": true}}
	dienst := ha.State{EntityID: "weather.haus", State: "partlycloudy", Attributes: map[string]any{"temperature": 7.6}}
	innen := mess("sensor.innen", "Klima", "20", "temperature")
	lies := func(states ...ha.State) *azWetter {
		t.Helper()
		w, err := anzeigeWetter(daheim.Erlaubt(t.Context()), &ha.Client{URL: srv.URL, Token: "t"}, states, reg, now)
		if err != nil {
			t.Fatal(err)
		}
		return w
	}
	if w := lies(innen); w != nil || asked != "" {
		t.Errorf("a room's thermometer is no weather: %+v %q", w, asked)
	}
	w := lies(innen, dienst)
	if *w.Grad != 8 || w.Hier || w.Wort != "leicht bewölkt" || w.Heute != "3 bis 9°, starker Regen" || w.Morgen != "−6 bis −1°" {
		t.Errorf("%+v", w)
	}
	eigene := []ha.State{mess("sensor.t1", "Fühler", "6.4", "temperature"), mess("sensor.t2", "Balkon Süd", "14", "temperature"),
		mess("sensor.t3", "Garten Feuchte", "-40", "humidity"), mess("sensor.chip", "Garten Chip", "-9", "temperature"), mess("sensor.t4", "Garten", "unavailable", "temperature")}
	if w = lies(append(eigene, dienst)...); *w.Grad != 6 || !w.Hier || !strings.HasPrefix(w.Heute, "3 bis") {
		t.Errorf("%+v", w)
	}
	if w = lies(eigene...); *w.Grad != 6 || w.Heute != "" || w.Art != "" {
		t.Errorf("a station without a service: %+v", w)
	}

	kueche := []ha.State{innen, mess("sensor.i2", "Kühlschrank", "5", "temperature"), mess("sensor.i3", "Gerät", "48", "temperature"), mess("sensor.i4", "Feuchte", "15", "humidity"), mess("sensor.i5", "Herd", "24", "temperature")}
	for _, s := range kueche {
		reg.Rooms[s.EntityID] = "Küche"
	}
	if g := drinnen(kueche, reg, "Küche"); g == nil || *g != 20 {
		t.Errorf("the kitchen: %v", g)
	}
	if drinnen(kueche, reg, "Flur") != nil || drinnen(kueche, reg, "") != nil {
		t.Error("another room's degrees")
	}
}
