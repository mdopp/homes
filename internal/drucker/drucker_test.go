package drucker

import (
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/texte"
)

// jetzt is the tests' now; epson's states say no last_changed, so none sleeps.
var jetzt = time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)

func epson(state string, reason any, black string) Drucker {
	attrs := map[string]any{"friendly_name": "EPSON WF-3540 Series", "device_class": "enum"}
	if reason != nil {
		attrs["state_reason"] = reason
	}
	return Drucker{Status: ha.State{EntityID: "sensor.epson", State: state, Attributes: attrs},
		Inks: []ha.State{{EntityID: "sensor.epson_black_ink", State: black, Attributes: map[string]any{"friendly_name": "EPSON WF-3540 Series Black ink", "unit_of_measurement": "%"}}}}
}

// The owner (2026-11-14): „Wird auch der Status ‚druckt‘ dargestellt?“ The
// state in the family's words, idle as the printer's page says it.
func TestWord(t *testing.T) {
	for state, want := range map[string]string{"idle": "bereit", "printing": "druckt", "stopped": "angehalten",
		"processing": "erreichbar", "unavailable": "nicht erreichbar", "unknown": "nicht erreichbar", "": "nicht erreichbar"} {
		if got := epson(state, nil, "40").Word("de", jetzt); got != want {
			t.Errorf("%q: %q, want %q", state, got, want)
		}
	}
}

// IPP's printer-state-reasons as HA's ipp sensor passes them on
// (state_reason: one keyword, a list, or comma-separated): what a person
// can act on, short; a -report, an unknown keyword and none say nothing.
func TestReason(t *testing.T) {
	for _, c := range []struct {
		reason any
		want   string
	}{{"media-empty-error", "Papier leer"}, {"media-needed-warning", "Papier leer"}, {"media-jam-error", "Papierstau"},
		{"marker-supply-empty-warning", "Tinte leer"}, {"cover-open-error", "Klappe offen"}, {"door-open", "Klappe offen"},
		{[]any{"other-warning", "media-jam-error"}, "Papierstau"}, {"spool-area-full-report, media-empty-error", "Papier leer"},
		{"media-empty-report", ""}, {"marker-supply-low-warning", ""}, {"something-new-error", ""}, {nil, ""}} {
		if got := epson("stopped", c.reason, "40").Reason(); got != c.want {
			t.Errorf("%v: %q, want %q", c.reason, got, c.want)
		}
	}
}

// The line after the state: the reason, then the black ink, a warning
// when either asks for a hand; nothing while unreachable. Text is the one
// line the app shows.
func TestDetailAndText(t *testing.T) {
	for _, c := range []struct {
		p            Drucker
		detail, text string
		warn         bool
	}{
		{epson("printing", nil, "42"), "Schwarz 42 %", "druckt · Schwarz 42 %", false},
		{epson("idle", nil, "12"), "Schwarz fast leer · 12 %", "bereit · Schwarz fast leer · 12 %", true},
		{epson("stopped", "media-empty-error", "40"), "Papier leer · Schwarz 40 %", "angehalten · Papier leer · Schwarz 40 %", true},
		{epson("idle", nil, "unknown"), "", "bereit", false},
		{epson("unavailable", "media-empty-error", "40"), "", "nicht erreichbar", false},
	} {
		d, warn := c.p.Detail()
		if d != c.detail || warn != c.warn || c.p.Text("de", jetzt) != c.text {
			t.Errorf("%s: %q %v %q, want %q %v %q", c.p.Status.State, d, warn, c.p.Text("de", jetzt), c.detail, c.warn, c.text)
		}
	}
}

// Of finds the printer from its state sensor or a marker, nothing else.
func TestOf(t *testing.T) {
	p := epson("idle", nil, "40")
	states := []ha.State{p.Status, p.Inks[0], {EntityID: "sensor.temp", State: "21"}}
	reg := ha.Registry{Platforms: map[string]string{"sensor.epson": "ipp", "sensor.epson_black_ink": "ipp"},
		Devices: map[string]string{"sensor.epson": "d", "sensor.epson_black_ink": "d"}}
	for _, id := range []string{"sensor.epson", "sensor.epson_black_ink"} {
		if got, ok := Of(states, reg, id); !ok || got.Status.EntityID != "sensor.epson" {
			t.Errorf("%s: %+v %v", id, got, ok)
		}
	}
	if _, ok := Of(states, reg, "sensor.temp"); ok {
		t.Error("a temperature is a printer")
	}
}

// asleep is the Epson unavailable since HA's last_changed ago.
func asleep(ago time.Duration) Drucker {
	p := epson("unavailable", nil, "unavailable")
	p.Status.LastChanged = jetzt.Add(-ago).Format(time.RFC3339Nano)
	return p
}

// The owner (2026-12-16): a printer whose sensors are unavailable „schläft“
// for up to a day, calm: no achtung; after 24 h it is „nicht erreichbar“ as
// before. The word in every client language.
func TestSchlaeft(t *testing.T) {
	for _, c := range []struct {
		ago           time.Duration
		schlaeft      bool
		word, achtung string
	}{
		{time.Minute, true, "schläft", ""},
		{8 * time.Hour, true, "schläft", ""},
		{24*time.Hour - time.Second, true, "schläft", ""},
		{24 * time.Hour, false, "nicht erreichbar", "nicht erreichbar"},
		{3 * 24 * time.Hour, false, "nicht erreichbar", "nicht erreichbar"},
	} {
		p := asleep(c.ago)
		if p.Schlaeft(jetzt) != c.schlaeft || p.Word("de", jetzt) != c.word || p.Text("de", jetzt) != c.word || p.Achtung(jetzt) != c.achtung {
			t.Errorf("%v: %v %q %q %q", c.ago, p.Schlaeft(jetzt), p.Word("de", jetzt), p.Text("de", jetzt), p.Achtung(jetzt))
		}
	}
	for sp, want := range map[texte.Sprache]string{"de": "schläft", "en": "asleep", "es": "en reposo", "fr": "en veille"} {
		if got := asleep(time.Hour).Word(sp, jetzt); got != want {
			t.Errorf("%s: %q, want %q", sp, got, want)
		}
	}
	if got := asleep(25*time.Hour).Word("en", jetzt); got != "not reachable" {
		t.Errorf("en after a day: %q", got)
	}
}

// Only unavailable with a time HA says is sleep: unknown, a state sensor
// HA has not, a last_changed it does not say, and a printer that answers
// do not sleep.
func TestSchlaeftNur(t *testing.T) {
	unknown := asleep(time.Hour)
	unknown.Status.State = "unknown"
	noTime := asleep(time.Hour)
	noTime.Status.LastChanged = ""
	idle := asleep(time.Hour)
	idle.Status.State = "idle"
	for name, p := range map[string]Drucker{"unknown": unknown, "no time": noTime, "idle": idle, "none": {}} {
		if p.Schlaeft(jetzt) {
			t.Errorf("%s sleeps", name)
		}
	}
	if unknown.Achtung(jetzt) != "nicht erreichbar" || noTime.Word("de", jetzt) != "nicht erreichbar" {
		t.Errorf("unknown %q, no time %q", unknown.Achtung(jetzt), noTime.Word("de", jetzt))
	}
}
