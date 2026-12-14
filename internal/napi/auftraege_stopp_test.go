package napi

import (
	"testing"

	"github.com/mdopp/homes/internal/brett/brettfake"
)

// laib#1567 („Und mach noch X“ or „Stopp“ in the chat reaches the worker
// on that task): „Stopp“ on a card at work or asking is „Anhalten“ — the
// line on the card, the card back to Besprechung, no worker woken — while
// any other line goes to the worker as before; a finished card has
// nothing to stop and stays.
func TestNachrichtStoppHaeltAn(t *testing.T) {
	for _, c := range []struct {
		id, text string
		stopp    bool
		status   string
	}{
		{brettfake.Frage, "Stopp!", true, "triage"},
		{brettfake.Frage, "Hör auf", true, "triage"},
		{brettfake.Frage, "halt, sofort", true, "triage"},
		{brettfake.Frage, "Halt, mach noch die Legende dazu", false, "ready"},
		{brettfake.Frage, "Nicht stoppen, weiter so", false, "ready"},
		{brettfake.Fertig, "Stopp", false, "done"},
	} {
		bf, _, h := brettHaus(t, nil)
		code, body := raw(t, h, "POST", "/napi/auftraege/"+c.id+"/nachricht", "devM", `{"text":"`+c.text+`"}`)
		r := reply(t, body)
		if code != 200 || (r["angehalten"] == true) != c.stopp || r["geweckt"] == true && c.stopp {
			t.Errorf("%q: %d %s", c.text, code, body)
		}
		if st := standVon(bf, c.id); st != c.status {
			t.Errorf("%q: the card %v, want %v", c.text, st, c.status)
		}
		if k := kommentare(bf, c.id); len(k) == 0 || k[len(k)-1] != "du: "+c.text {
			t.Errorf("%q: his line not on the card: %v", c.text, k)
		}
	}
}

// standVon is the card's state on the fake board.
func standVon(bf *brettfake.Brett, id string) any {
	return bf.Show(id)["task"].(map[string]any)["status"]
}
