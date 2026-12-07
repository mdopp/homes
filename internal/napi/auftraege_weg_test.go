package napi

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
)

func stand(bf *brettfake.Brett, id string) any { return bf.Show(id)["task"].(map[string]any)["status"] }

// laib Ablauf L-154 („Wie werde ich alte wieder los?“, owner 2026-12-07):
// the owner and another admin clear a card away; it is archived on the
// board, never deleted, and the list shows it under „Erledigt“. Another
// person gets the admins' sentence and the card stays (TestAuftraegeOnlyForAdmins
// holds that the board is not asked).
func TestWegraeumenPerViewer(t *testing.T) {
	bf, _, h := brettHaus(t, nil)
	if code, body := raw(t, h, "DELETE", "/napi/auftraege/"+brettfake.Frage, "dev1", ""); code != http.StatusForbidden || reply(t, body)["fehler"] != saysNurAdmins {
		t.Fatalf("anna: %d %s", code, body)
	}
	if s := stand(bf, brettfake.Frage); s != "blocked" {
		t.Fatalf("anna's tap changed the card: %v", s)
	}
	for _, c := range []struct{ dev, id string }{{"devM", brettfake.Frage}, {"devP", brettfake.Besprechung}, {"devM", brettfake.Fertig}} {
		code, body := raw(t, h, "DELETE", "/napi/auftraege/"+c.id, c.dev, "")
		if out := reply(t, body); code != 200 || out["id"] != c.id || out["stand"] != "archiviert" {
			t.Errorf("%s clears %s: %d %s", c.dev, c.id, code, body)
		}
		if s := stand(bf, c.id); s != "archived" {
			t.Errorf("%s: the card is %v on the board, want archived", c.id, s)
		}
	}
	// the app's undo window ending twice is no error
	if code, body := raw(t, h, "DELETE", "/napi/auftraege/"+brettfake.Frage, "devP", ""); code != 200 {
		t.Errorf("cleared twice: %d %s", code, body)
	}
	_, body := raw(t, h, "GET", "/napi/auftraege", "devM", "")
	ks := karten(t, body)
	for _, id := range []string{brettfake.Frage, brettfake.Besprechung, brettfake.Fertig} {
		if ks[id] == nil || ks[id]["stand"] != "archiviert" {
			t.Errorf("%s is not under Erledigt: %v", id, ks[id])
		}
	}
	for _, a := range bf.Anfragen() {
		if strings.HasPrefix(a, "DELETE") {
			t.Errorf("Homes asked the board to delete: %s", a)
		}
	}
}

// A running card is not taken from its worker: the answer says to stop it
// first, and the card runs on. A card the board does not have, a board that
// fails or is slow: each said in words, nothing changed.
func TestWegraeumenGehtNicht(t *testing.T) {
	bf, _, h := brettHaus(t, nil)
	bf.Arbeitet(brettfake.Gescheitert, time.Now().Unix(), nil)
	code, body := raw(t, h, "DELETE", "/napi/auftraege/"+brettfake.Gescheitert, "devM", "")
	if code != http.StatusConflict || reply(t, body)["fehler"] != saysLaeuftNoch {
		t.Errorf("running: %d %s", code, body)
	}
	if s := stand(bf, brettfake.Gescheitert); s != "running" {
		t.Errorf("the running card is %v", s)
	}
	if code, body := raw(t, h, "DELETE", "/napi/auftraege/t_weg", "devM", ""); code != 404 || reply(t, body)["fehler"] != saysAuftragWeg {
		t.Errorf("gone: %d %s", code, body)
	}
	bf.Status = 500
	if code, body := raw(t, h, "DELETE", "/napi/auftraege/"+brettfake.Frage, "devM", ""); code != 502 || reply(t, body)["fehler"] != saysBrettWeg {
		t.Errorf("hermes 500: %d %s", code, body)
	}
	bf.Status, bf.Langsam = 0, 300*time.Millisecond
	old := auftragWait
	auftragWait = 50 * time.Millisecond
	t.Cleanup(func() { auftragWait = old })
	if code, body := raw(t, h, "DELETE", "/napi/auftraege/"+brettfake.Frage, "devM", ""); code != http.StatusGatewayTimeout || reply(t, body)["fehler"] != saysBrettLangsam {
		t.Errorf("slow: %d %s", code, body)
	}
}

// laib#1429 and L-154: a „Besprechen: #n“ card clears itself once Inbox
// entry n is decided; one whose entry is still open stays, as does every
// card when Laib cannot say.
func TestBesprechenRaeumtSichWeg(t *testing.T) {
	lf := laibfake.New()
	lsrv := lf.Server()
	t.Cleanup(lsrv.Close)
	lf.Offen = inboxEintraege()
	bf, _, h := brettHaus(t, func(c *Config) { c.Laib = &laib.Client{URL: lsrv.URL, Token: "homes"} })
	_, a := besprochen(t, h, "devM", `{"inbox":12}`)
	_, b := besprochen(t, h, "devM", `{"inbox":13}`)
	zwoelf, dreizehn := a["id"].(string), b["id"].(string)
	_, body := raw(t, h, "GET", "/napi/auftraege", "devM", "")
	if ks := karten(t, body); ks[zwoelf]["stand"] == "archiviert" || ks[dreizehn]["stand"] == "archiviert" {
		t.Fatalf("an open entry's card was cleared: %s", body)
	}
	lsrv.Close() // Laib silent: nothing is cleared
	lf.Offen[0]["status"] = "approved"
	raw(t, h, "GET", "/napi/auftraege", "devM", "")
	if s := stand(bf, zwoelf); s == "archived" {
		t.Fatal("cleared while Laib was silent")
	}
	lsrv2 := lf.Server()
	t.Cleanup(lsrv2.Close)
	bf2, _, h2 := brettHaus(t, func(c *Config) { c.Laib = &laib.Client{URL: lsrv2.URL, Token: "homes"} })
	_, a = besprochen(t, h2, "devP", `{"inbox":12}`)
	_, b = besprochen(t, h2, "devP", `{"inbox":13}`)
	zwoelf, dreizehn = a["id"].(string), b["id"].(string)
	_, body = raw(t, h2, "GET", "/napi/auftraege", "devP", "")
	ks := karten(t, body)
	if ks[zwoelf]["stand"] != "archiviert" || stand(bf2, zwoelf) != "archived" {
		t.Errorf("the card of the decided #12 stayed: %v", ks[zwoelf])
	}
	if ks[dreizehn]["stand"] == "archiviert" || stand(bf2, dreizehn) == "archived" {
		t.Errorf("the card of the open #13 was cleared: %v", ks[dreizehn])
	}
	if ks[brettfake.Frage]["stand"] == "archiviert" {
		t.Error("a card that talks no entry through was cleared")
	}
}
