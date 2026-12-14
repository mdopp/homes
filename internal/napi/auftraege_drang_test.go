package napi

import (
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/brett/brettfake"
)

// laib#1564, the field report 2026-12-12/13: the household model answered
// „BAUE ES JETZT“ five times with the same paragraph and „Du kannst mit
// ‚Los‘ starten“, made „Claude läuft nicht“ a brief about Home Assistant
// and asked which devices belong in a brief about the Werkstatt.

// status is the card's state on the fake board, once its last line is the
// household model's „es geht los“ and the move after it had its moment.
func status(bf *brettfake.Brett, id string) any {
	for range 200 {
		if k := kommentare(bf, id); len(k) == 0 || k[len(k)-1] != "hausmodell: "+saysEsGehtLos || bf.Show(id)["task"].(map[string]any)["status"] != "triage" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	return bf.Show(id)["task"].(map[string]any)["status"]
}

// His push on a card the household model has answered is „Los“: the model
// is asked once, told he pushes (only whether the card is heikel counts,
// laib#1567), its line is not written, one line that it goes, the card to
// its worker. A line he wrote
// before is a push too. What only sounds like one stays a talk.
func TestBesprechungDraengenIstLos(t *testing.T) {
	for _, zeile := range []string{"BAUE ES JETZT", "Los", "los!", "Mach schon.", "Jetzt bitte", "Dann fang an", "Bau ein Weltraumspiel mit Sternen",
		"Warum arbeitest du nicht in einer Schleife?", "Warum machst du nicht los?", "Worauf wartest du?"} {
		px, mit := mitHausmodell(t, `{"antwort":"Du kannst mit „Los“ starten.","was":"Ein Weltraumspiel.","fertig_wenn":"","grenzen":""}`)
		bf, _, h := brettHaus(t, mit)
		code, body := raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"`+zeile+`"}`)
		if code != 200 {
			t.Fatalf("%q: %d %s", zeile, code, body)
		}
		k := bis(t, bf, brettfake.Besprechung, 4)
		if k[3] != "hausmodell: "+saysEsGehtLos || status(bf, brettfake.Besprechung) != "ready" {
			t.Errorf("%q is no „Los“: %v, %v", zeile, k, status(bf, brettfake.Besprechung))
		}
		if _, talk := chatText(t, px, 0); len(px.Chats()) != 1 || !strings.Contains(talk, "Seine letzte Zeile drängt") {
			t.Errorf("%q: the model was not asked once, told he pushes: %d", zeile, len(px.Chats()))
		}
	}
	for _, zeile := range []string{"Nicht jetzt", "Ja", "Jetzt bitte die Lampe rot", "Warum ist das Licht nicht an?", "Wartest du auf mich", "Blau"} {
		px, mit := mitHausmodell(t, `{"antwort":"Gut, das nehme ich auf. Wie groß soll es sein?","was":"Ein Weltraumspiel.","fertig_wenn":"","grenzen":""}`)
		bf, _, h := brettHaus(t, mit)
		raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"`+zeile+`"}`)
		k := bis(t, bf, brettfake.Besprechung, 4)
		if k[3] != "hausmodell: Gut, das nehme ich auf. Wie groß soll es sein?" || status(bf, brettfake.Besprechung) != "triage" || len(px.Chats()) != 1 {
			t.Errorf("%q started the card or went unasked: %v, %v", zeile, k, status(bf, brettfake.Besprechung))
		}
	}
	// a push as the first line, before the model said anything, is a wish to talk through
	px, mit := mitHausmodell(t, `{"antwort":"Was soll ich bauen?","was":"Los","fertig_wenn":"","grenzen":""}`)
	bf, _, h := brettHaus(t, mit)
	_, body := raw(t, h, "POST", "/napi/auftraege", "devM", `{"titel":"Los","text":"Los"}`)
	id, _ := reply(t, body)["id"].(string)
	if k := bis(t, bf, id, 2); k[1] != "hausmodell: Was soll ich bauen?" || status(bf, id) != "triage" || len(px.Chats()) != 1 {
		t.Errorf("a first line started the card: %v", k)
	}
}

// The household model never says the same twice: an answer it gave before
// on the card (the same words, or nine in ten) is not written again, the
// card goes; so does its own los, with the brief it wrote.
func TestBesprechungWiederholtSichNie(t *testing.T) {
	for _, antwort := range []string{
		`{"antwort":"Gern. Welche Farbe?","was":"Ein Weltraumspiel mit Sternen.","fertig_wenn":"","grenzen":""}`,
		`{"antwort":"Gern! Welche Farbe?\n","was":"Ein Weltraumspiel mit Sternen.","fertig_wenn":"","grenzen":""}`,
		`{"antwort":"Alles klar, es geht los.","was":"Ein Weltraumspiel mit blauen Sternen.","fertig_wenn":"es läuft.","grenzen":"","los":true}`,
	} {
		_, mit := mitHausmodell(t, antwort)
		bf, _, h := brettHaus(t, mit)
		raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"Warum arbeitest du nicht in einer Schleife?"}`)
		bis(t, bf, brettfake.Besprechung, 4)
		time.Sleep(50 * time.Millisecond) // no second line follows
		if k := kommentare(bf, brettfake.Besprechung); len(k) != 4 || k[3] != "hausmodell: "+saysEsGehtLos || status(bf, brettfake.Besprechung) != "ready" {
			t.Errorf("%s: %v, %v", antwort, k, status(bf, brettfake.Besprechung))
		}
	}
	// „Du kannst mit ‚Los‘ starten“ a second time, in other words, is a repeat (the field report's paragraph)
	for _, c := range []struct {
		vorher string
		los    bool
	}{{"Der Auftrag ist klar; du kannst mit „Los“ starten.", true}, {"Gern. Welche Farbe?", false}} {
		_, mit := mitHausmodell(t, `{"antwort":"Ich habe verstanden. Soll noch Musik dazu? Sonst kannst du mit „Los“ starten.","was":"Ein Weltraumspiel.","fertig_wenn":"","grenzen":""}`)
		bf, _, h := brettHaus(t, mit)
		bf.Schreibt(brettfake.Besprechung, "hausmodell", c.vorher)
		raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"Zu dir als Agenten: nicht reden, machen."}`)
		k := bis(t, bf, brettfake.Besprechung, 5)
		if (k[4] == "hausmodell: "+saysEsGehtLos) != c.los || (status(bf, brettfake.Besprechung) == "ready") != c.los {
			t.Errorf("after %q: %v, %v", c.vorher, k, status(bf, brettfake.Besprechung))
		}
	}
	if b := bf0(t); b != "Was: Ein Weltraumspiel mit blauen Sternen.\nFertig, wenn: es läuft." {
		t.Errorf("its los without the brief it wrote: %q", b)
	}
}

// bf0 is the brief after the household model's los.
func bf0(t *testing.T) string {
	_, mit := mitHausmodell(t, `{"antwort":"Alles klar, es geht los.","was":"Ein Weltraumspiel mit blauen Sternen.","fertig_wenn":"es läuft.","grenzen":"","los":true}`)
	bf, _, h := brettHaus(t, mit)
	raw(t, h, "POST", "/napi/auftraege/"+brettfake.Besprechung+"/nachricht", "devM", `{"text":"Blau, und dann mach"}`)
	bis(t, bf, brettfake.Besprechung, 4)
	return bf.Show(brettfake.Besprechung)["task"].(map[string]any)["body"].(string)
}

// A wish about Claude, the Werkstatt or Laib is the Werkstatt's: no device
// of the house in it (HA's Claude, its assistant, its speech, an update
// are none, „läuft“ names no washing machine, „Werkstatt“ no sensor of that
// name), and the model is told so. A wish
// that names the Werkstatt and a device keeps the device.
func TestBesprechungBoxOhneGeraete(t *testing.T) {
	for _, c := range []struct {
		text, geraet string
		box          bool
	}{
		{"Claude läuft nicht. Die Frage ist warum", "", true},
		{"Die Claude-Sitzungen in der Werkstatt brechen ab", "", true},
		{"Die Werkstatt soll eine Automation für das Licht im Flur bauen", "light.flur", false},
		{"Eine Seite mit den Abfuhrterminen", "", false},
		{"Der Sprachassistent antwortet falsch", "", false},
		// the field report 2026-12-13 (t_e4fb32a5): a wish about the box whose other words match devices
		{"Zwei Claude Code-Sitzungen haben die Verbindung verloren, die automatischen Antworten laufen nicht. Stelle sie wieder her", "", true},
		{"Dann starte die Werkstatt durch. Alle", "", true},
		{"Wenn Claude fertig ist, soll die Lampe im Flur blinken", "light.lampe_flur", false},
	} {
		px, mit := mitHausmodell(t, `{"antwort":"Ich gebe das der Werkstatt.","was":"Herausfinden, warum.","fertig_wenn":"","grenzen":""}`)
		bf, fake, h := brettHaus(t, mit)
		fake.Set("conversation.claude", "on", map[string]any{"friendly_name": "Claude"})
		fake.Set("tts.claude", "on", map[string]any{"friendly_name": "Claude Sprache"})
		fake.Set("update.werkstatt", "off", map[string]any{"friendly_name": "Werkstatt Update"})
		fake.Set("sensor.waschmaschine", "an", map[string]any{"friendly_name": "Waschmaschine läuft"})
		fake.Set("light.flur", "off", map[string]any{"friendly_name": "Licht Flur"})
		fake.Set("conversation.haus", "on", map[string]any{"friendly_name": "Sprachassistent"})
		fake.Set("sensor.werkstatt_temperatur", "18", map[string]any{"friendly_name": "Werkstatt Temperatur"})
		fake.Set("binary_sensor.leuchte_cloud", "on", map[string]any{"friendly_name": "Stehleuchte Cloud-Verbindung"})
		fake.Set("sensor.backup_auto", "ok", map[string]any{"friendly_name": "Backup Automatisches Backup"})
		fake.Set("button.garage_neustart", "unknown", map[string]any{"friendly_name": "Garagentor Neu starten"})
		fake.Set("switch.usb_controller", "on", map[string]any{"friendly_name": "USB Controller alle Geräte"})
		fake.Set("light.lampe_flur", "off", map[string]any{"friendly_name": "Lampe Flur"})
		_, body := raw(t, h, "POST", "/napi/auftraege", "devM", `{"titel":"Frage","text":"`+c.text+`"}`)
		id, _ := reply(t, body)["id"].(string)
		bis(t, bf, id, 2)
		system, talk := chatText(t, px, 0)
		liste, _, _ := strings.Cut(talk, "Gespräch:")
		for _, id := range []string{"conversation.claude", "tts.claude", "update.werkstatt", "sensor.waschmaschine", "conversation.haus", "sensor.werkstatt_temperatur",
			"binary_sensor.leuchte_cloud", "sensor.backup_auto", "button.garage_neustart", "switch.usb_controller"} {
			if strings.Contains(liste, id) {
				t.Errorf("%q: handed %s:\n%s", c.text, id, talk)
			}
		}
		if c.geraet != "" && !strings.Contains(liste, c.geraet) {
			t.Errorf("%q: the device lost:\n%s", c.text, talk)
		}
		if got := strings.Contains(talk, "handelt von der Box oder der Werkstatt"); got != c.box {
			t.Errorf("%q: told it is about the box: %v, want %v", c.text, got, c.box)
		}
		for _, want := range []string{"die Werkstatt (dort arbeiten Arbeiter", "frag dann nicht nach Geräten im Haus", "Wiederhol dich nie", "höchstens eine Runde"} {
			if !strings.Contains(system, want) {
				t.Errorf("the system line lacks %q", want)
			}
		}
	}
}

// One round of questions: once the model asked and he answered, it is told not to ask again; before, it is not.
func TestBesprechungEineRunde(t *testing.T) {
	px, mit := mitHausmodell(t, `{"antwort":"Für wen ist die Seite?","was":"Eine Seite.","fertig_wenn":"","grenzen":""}`)
	bf, _, h := brettHaus(t, mit)
	_, body := raw(t, h, "POST", "/napi/auftraege", "devM", `{"titel":"Seite","text":"Eine Seite mit den Abfuhrterminen"}`)
	id, _ := reply(t, body)["id"].(string)
	bis(t, bf, id, 2)
	if _, talk := chatText(t, px, 0); strings.Contains(talk, "frag nicht noch einmal") {
		t.Errorf("told not to ask before it asked:\n%s", talk)
	}
	px.Chats()
	px.Content = `{"antwort":"Gut, nur für euch.","was":"Eine Seite mit den Abfuhrterminen, nur für den Haushalt.","fertig_wenn":"","grenzen":""}`
	raw(t, h, "POST", "/napi/auftraege/"+id+"/nachricht", "devM", `{"text":"Nur für uns"}`)
	bis(t, bf, id, 4)
	if _, talk := chatText(t, px, 1); !strings.Contains(talk, "frag nicht noch einmal") {
		t.Errorf("asked a second round:\n%s", talk)
	}
}
