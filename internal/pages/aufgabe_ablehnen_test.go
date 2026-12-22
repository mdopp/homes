package pages

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/laib"
)

// Owner 2026-12-11: „Ich sollte auch die Möglichkeit haben, eine Aufgabe zu
// ‚ignorieren‘ oder abzulehnen.“ Each Laib task on Deine Aufgaben has a
// quiet „Ablehnen“ beside Später that asks once („Nicht mehr fragen?“,
// the house's data-frage) and says „Lehnt ab …“ while it runs; done, the
// row folds in its place, „Abgelehnt“, the count one less, and it is gone
// on the next look. Only the task's own may: the owner (an admin) hers
// and the admins', an admin who is not the owner the admins' but not
// anna's, another person his and the household's.
// laib Ablauf L-169
func TestAufgabeAblehnenPerViewer(t *testing.T) {
	cfg, _ := spaeterCfg(t)
	h := DeineAufgaben(cfg)
	admins := map[string]string{"Remote-Groups": "family,admins"}
	family := map[string]string{"Remote-Groups": "family"}

	// idle: the button beside Später, its question and its running words
	_, owner, _ := familyPageAs(t, DeineAufgaben, cfg, "GET", aufgabenPath, "anna", "family,admins")
	li := between(t, section(t, owner, "karte-offen"), "<li id=aufgabe-6>", "</li>")
	mustContain(t, li, `Später</button>`, `<form class=ablehnen method=post action=/aufgaben data-frage="Nicht mehr fragen? „Annas Signal“ ist dann abgelehnt und kommt nicht wieder."><input type=hidden name=tun value=ablehnen><input type=hidden name=id value=6><button class=leise data-laeuft="Lehnt ab …">Ablehnen</button></form>`)
	before(t, li, "Später</button>", "Ablehnen</button>")

	// done: folded in its place, the count one less, Laib told who
	rec := post(t, h, aufgabenPath, url.Values{"tun": {"ablehnen"}, "id": {"6"}}, "anna", admins)
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("anna rejects hers → %d %s", rec.Code, rec.Body)
	}
	mustContain(t, rec.Body.String(), `<li id=aufgabe-6 class=gefaltet><span class=text><b>Annas Signal</b>Abgelehnt. Laib fragt nicht mehr danach.</span></li>`, `aria-label="2 offen"`)
	mustNotContain(t, between(t, rec.Body.String(), "<li id=aufgabe-6 class=gefaltet>", "</li>"), "Rückgängig", "<form")
	before(t, rec.Body.String(), "Homes-App koppeln", "Annas Signal")
	_, later, _ := familyPageAs(t, DeineAufgaben, cfg, "GET", aufgabenPath, "anna", "family,admins")
	mustNotContain(t, later, "Annas Signal")

	// who may: the admins' an admin; anna's only anna; the household's anyone
	for _, c := range []struct {
		id, user string
		hdr      map[string]string
		code     int
		says     string
	}{
		{"1", "ben", family, http.StatusForbidden, saysAblehnenAdmins},
		{"6", "clara", admins, http.StatusConflict, saysSpaeterWeg}, // anna's, rejected: for clara not there
		{"7", "clara", admins, http.StatusConflict, saysSpaeterWeg}, // ben's: for clara as if it were not there
		{"1", "clara", admins, 200, ""},
		{"5", "ben", family, 200, ""},
		{"7", "ben", family, 200, ""},
	} {
		rec := post(t, h, aufgabenPath, url.Values{"tun": {"ablehnen"}, "id": {c.id}}, c.user, c.hdr)
		if rec.Code != c.code || c.says != "" && strings.TrimSpace(rec.Body.String()) != c.says {
			t.Errorf("%s rejects #%s → %d %q", c.user, c.id, rec.Code, rec.Body)
		}
	}
	_, ben, _ := familyPageAs(t, DeineAufgaben, cfg, "GET", aufgabenPath, "ben", "family")
	mustNotContain(t, ben, "Bens Lautsprecher", "Homes-App koppeln") // his own and the household's, rejected

	// refused: no id, cross-site
	if rec := post(t, h, aufgabenPath, url.Values{"tun": {"ablehnen"}}, "anna", admins); rec.Code != http.StatusBadRequest {
		t.Errorf("no id → %d", rec.Code)
	}
	if rec := post(t, h, aufgabenPath, url.Values{"tun": {"ablehnen"}, "id": {"1"}}, "anna", map[string]string{"Remote-Groups": "admins", "Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Errorf("cross-site → %d", rec.Code)
	}
}

// Failed and timed out: Laib's refusal as Laib says it, a Laib from before
// ablehnen said so in a sentence, Laib slow or away a sentence; the page
// stays (text, not HTML), so the script puts the button back.
func TestAufgabeAblehnenFails(t *testing.T) {
	cfg, f := spaeterCfg(t)
	admins := map[string]string{"Remote-Groups": "family,admins"}
	f.Kaputt = true
	rec := post(t, DeineAufgaben(cfg), aufgabenPath, url.Values{"tun": {"ablehnen"}, "id": {"6"}}, "anna", admins)
	if rec.Code != http.StatusConflict || strings.TrimSpace(rec.Body.String()) != "laib-haushalt antwortet nicht" || strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Errorf("refused → %d %q", rec.Code, rec.Body)
	}

	alt := &aufgabenLaib{alt: true, tasks: []map[string]any{{"id": 6, "titel": "Annas Signal", "fuer": "person:anna"}}}
	cfg.Laib = alt.client(t)
	rec = post(t, DeineAufgaben(cfg), aufgabenPath, url.Values{"tun": {"ablehnen"}, "id": {"6"}}, "anna", admins)
	if rec.Code != http.StatusConflict || strings.TrimSpace(rec.Body.String()) != saysAblehnenAlt {
		t.Errorf("an old Laib → %d %q", rec.Code, rec.Body)
	}

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(300 * time.Millisecond):
		}
	}))
	defer slow.Close()
	was := aufgabeWait
	aufgabeWait = 50 * time.Millisecond
	defer func() { aufgabeWait = was }()
	cfg.Laib = &laib.Client{URL: slow.URL, Token: "t"}
	rec = post(t, DeineAufgaben(cfg), aufgabenPath, url.Values{"tun": {"ablehnen"}, "id": {"6"}}, "anna", admins)
	if rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != saysAufgabeDown {
		t.Errorf("timed out → %d %q", rec.Code, rec.Body)
	}
}

// The Box filter's tasks have „Ablehnen“ beside Erledigt and Später, asked
// once; done, the card says Laib's sentence and the task is among the
// closed ones, „abgelehnt von anna“; an old Laib said so; admins only.
func TestBoxAufgabeAblehnen(t *testing.T) {
	fake := &aufgabenLaib{tasks: []map[string]any{
		{"id": 32, "titel": "Ein Zertifikat für alle Namen", "seit": "2026-11-29", "von": "claude"},
		{"id": 35, "titel": "Neues App-Passwort (Gmail)", "seit": "2026-11-29", "von": "claude"},
	}}
	cfg := BoxConfig{Laib: fake.client(t)}
	mustContain(t, boxFilter(t, cfg.Laib), `<form method=post action=/box/aufgaben data-frage="Nicht mehr fragen? „Ein Zertifikat für alle Namen“ ist dann abgelehnt und kommt nicht wieder."><input type=hidden name=tun value=ablehnen><input type=hidden name=id value=32><button class=leise data-laeuft="Lehnt ab …">Ablehnen</button></form></div></li>`)
	h, admin := bewachtAdmin(Aufgaben(cfg)), map[string]string{"Remote-Groups": "admins"}
	rec := post(t, h, AufgabenPath, url.Values{"tun": {"ablehnen"}, "id": {"32"}}, "anna", admin)
	if rec.Code != 200 {
		t.Fatalf("ablehnen → %d %s", rec.Code, rec.Body)
	}
	mustContain(t, rec.Body.String(), "<p>Box-Aufgabe #32 abgelehnt. Laib fragt nicht mehr danach.</p>", "<p class=k>1 offen</p>", "Zuletzt erledigt oder abgelehnt (1)", "abgelehnt von anna")
	mustNotContain(t, rec.Body.String(), "<li id=aufgabe-32><b>")
	if got := fake.calls[len(fake.calls)-2]; got["action"] != "ablehnen" || got["id"] != "32" || got["von"] != "anna" {
		t.Errorf("laib got %v", got)
	}
	if rec := post(t, h, AufgabenPath, url.Values{"tun": {"ablehnen"}, "id": {"35"}}, "ben", map[string]string{"Remote-Groups": "family"}); rec.Code == 200 {
		t.Error("a non-admin rejected an admins' task")
	}
	fake.alt = true
	if rec := post(t, h, AufgabenPath, url.Values{"tun": {"ablehnen"}, "id": {"35"}}, "anna", admin); rec.Code != http.StatusConflict || strings.TrimSpace(rec.Body.String()) != saysAblehnenAlt {
		t.Errorf("an old Laib → %d %q", rec.Code, rec.Body)
	}
}
