package pages

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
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

// Heute und morgen nach der Uhr, dann die Tage danach; ohne Vorhersage steht das da.
func TestAusblick(t *testing.T) {
	loc := time.FixedZone("CET", 3600)
	now := time.Date(2026, 12, 29, 16, 20, 0, 0, loc)
	var stunden, tage []string
	for h := range 30 {
		stunden = append(stunden, `{"datetime":"`+now.Truncate(time.Hour).Add(time.Duration(h)*time.Hour).UTC().Format(time.RFC3339)+`","condition":"rainy","temperature":-0.6,"precipitation":`+[]string{"0", "0.3", "2.4"}[h%3]+`}`)
	}
	for d := range 8 {
		tage = append(tage, `{"datetime":"`+now.AddDate(0, 0, d).UTC().Format(time.RFC3339)+`","condition":"cloudy","temperature":4.4,"templow":-2}`)
	}
	stumm := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch body := make([]byte, 200); {
		case r.URL.Path == "/api/states" && stumm:
			w.Write([]byte(`[]`))
		case r.URL.Path == "/api/states":
			w.Write([]byte(`[{"entity_id":"weather.haus","state":"rainy","attributes":{}}]`))
		default:
			n, _ := r.Body.Read(body)
			teile := tage
			if strings.Contains(string(body[:n]), "hourly") {
				teile = stunden
			}
			w.Write([]byte(`{"service_response":{"weather.haus":{"forecast":[` + strings.Join(teile, ",") + `]}}}`))
		}
	}))
	defer srv.Close()
	cfg := StartConfig{HA: &ha.Client{URL: srv.URL, Token: "t"}, Now: func() time.Time { return now }, Loc: loc}
	a := ausblick(daheim.Erlaubt(t.Context()), cfg)
	wann := func(zs []azStunde) (out []string) {
		for _, z := range zs {
			out = append(out, z.Wann)
		}
		return out
	}
	if !slices.Equal(wann(a.Heute), []string{"17", "19", "21", "23"}) || !slices.Equal(wann(a.Morgen), []string{"6", "9", "12", "15", "18", "21"}) {
		t.Errorf("%v %v", wann(a.Heute), wann(a.Morgen))
	}
	if a.Heute[0].Regen != "0,3 mm" || a.Heute[1].Regen != "" || a.Heute[2].Regen != "2 mm" || a.Heute[0].Grad != "−1°" {
		t.Errorf("%+v", a.Heute)
	}
	if len(a.Tage) != tageDanach || a.Tage[0] != (azTag{"Donnerstag", "cloudy", -2, 4}) || a.Stumm || a.bild().Leer != "" {
		t.Errorf("%+v", a.Tage)
	}
	stumm = true
	if a = ausblick(daheim.Erlaubt(t.Context()), cfg); !a.Stumm || a.bild().Leer == "" {
		t.Errorf("%+v", a)
	}
}

// Fragt jemand das Sprachgerät im Raum nach dem Wetter, zeigen es die Displays
// dieses Raums sofort; auch ein Timer,
// ein Lied, eine Lampe und jemand, der ins Zimmer kommt, wecken sie; ein Fenster
// nicht, und nicht, dass sich niemand mehr bewegt.
func TestAnzeigenHorchen(t *testing.T) {
	fake := hafake.New("t")
	t.Cleanup(fake.Close)
	s, err := anzeige.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx, ende := context.WithTimeout(t.Context(), 20*time.Second)
	defer ende()
	go AnzeigenHorchen(ctx, &ha.Client{URL: fake.URL, Token: "t"}, s, 10*time.Millisecond)
	time.Sleep(50 * time.Millisecond)
	if fake.Subscribed() != 0 {
		t.Error("without a display it listens")
	}
	code, _, _ := s.Anbieten("anna")
	if _, _, err := s.Einloesen(code); err != nil {
		t.Fatal(err)
	}
	stand := s.Warten(ctx, 0) // it listens now
	for _, x := range []func(){
		func() { fake.Change("timer_list.kueche", "1", nil) },
		func() { fake.Change("media_player.kueche", "playing", map[string]any{"media_title": "Mondlied"}) },
		func() { fake.Change("light.kueche", "on", nil) },
		func() { fake.Change("binary_sensor.kueche", "on", map[string]any{"device_class": "motion"}) },
		func() { fake.Ereignis(zeigenEreignis, map[string]any{"was": "wetter", "raum": "Küche"}) },
	} {
		x()
		neu := s.Warten(ctx, stand)
		if neu == stand {
			t.Fatal("not told")
		}
		stand = neu
	}
	if was, _, rest := s.Zeigt("Küche", time.Now()); was != anzeige.Wetter || rest > 15*time.Second || rest < 10*time.Second {
		t.Errorf("%q %v", was, rest)
	}
	fake.Change("light.kueche", "on", map[string]any{"brightness": 80})
	fake.Change("binary_sensor.kueche", "off", map[string]any{"device_class": "motion"})
	fake.Change("binary_sensor.fenster", "on", map[string]any{"device_class": "window"})
	fake.Ereignis(zeigenEreignis, map[string]any{"was": "tanzen", "raum": "Bad"})
	kurz, aus := context.WithTimeout(ctx, 150*time.Millisecond)
	defer aus()
	if s.Warten(kurz, stand) != stand {
		t.Error("something they do not show woke them")
	}
}
