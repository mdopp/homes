package pages

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
)

// spaeterCfg is a box whose Laib (laibfake) has the admins' task, the
// household's, anna's and ben's; Deine Aufgaben's clock is startNow.
func spaeterCfg(t *testing.T) (StartConfig, *laibfake.Laib) {
	t.Helper()
	f := laibfake.New()
	f.Aufgaben([]map[string]any{
		{"id": 1, "titel": "Zweite Platte einbauen", "fuer": "admins", "fertig_wenn": "raid"},
		{"id": 5, "titel": "Homes-App koppeln", "fuer": "alle", "weg": map[string]any{"seite": "/willkommen"}},
		{"id": 6, "titel": "Annas Signal", "fuer": "person:anna"},
		{"id": 7, "titel": "Bens Lautsprecher", "fuer": "person:ben", "weg": map[string]any{"laib": true}},
	}, []map[string]any{})
	srv := f.Server()
	t.Cleanup(srv.Close)
	now := startNow(t)
	return StartConfig{Laib: &laib.Client{URL: srv.URL, Token: "t"}, LaibURL: "https://laib.box.test", Loc: berlin(t), Now: func() time.Time { return now }}, f
}

// Owner 2026-11-29: „wenigstens … Aufgaben zurückstellen“. Each Laib task
// on Deine Aufgaben has Später (a week, a month, a day), each saying
// „Stellt zurück …“ while it runs; done, the row folds in its place with
// its day and Rückgängig, which brings it back today. Only the task's own
// may: the owner (an admin) hers and the admins', an admin who is not the
// owner the admins' but not anna's, another person his and the
// household's. A task's way is its main action; one without has none.
func TestAufgabeSpaeterPerViewer(t *testing.T) {
	cfg, _ := spaeterCfg(t)
	h := DeineAufgaben(cfg)
	admins := map[string]string{"Remote-Groups": "family,admins"}
	family := map[string]string{"Remote-Groups": "family"}

	// idle: the fold with its three choices, the running words on each
	_, owner, _ := familyPageAs(t, DeineAufgaben, cfg, "GET", aufgabenPath, "anna", "family,admins")
	offen := section(t, owner, "karte-offen")
	mustContain(t, offen, `<li id=aufgabe-6><b>Annas Signal</b><div class=spaeter><button type=button class=klappt aria-expanded=false aria-controls=spaeter-6>Später</button><div id=spaeter-6 class=aufgabe-tun hidden>`,
		`<input type=hidden name=id value=6><button name=bis value=2026-10-21 data-laeuft="Stellt zurück …">In einer Woche</button><button name=bis value=2026-11-14 data-laeuft="Stellt zurück …">In einem Monat</button>`,
		`<label>Datum … <input type=date name=bis min=2026-10-15 required></label><button data-laeuft="Stellt zurück …">Zurückstellen</button>`,
		`<a class=knopf href="/willkommen">Öffnen →</a>`,                            // a Homes page: its main action
		`<a class=knopf href="https://laib.box.test/#aufgabe-1">In Laib öffnen</a>`) // the admins' with a finding: on Laib's Status page
	if li := between(t, offen, "<li id=aufgabe-6>", "</li>"); strings.Contains(li, "knopf") || strings.Contains(li, "<a ") {
		t.Errorf("a task without a way has an affordance: %s", li)
	}
	mustNotContain(t, owner, "Bens Lautsprecher")

	// done: folded in its place with its day, the count one less
	rec := post(t, h, aufgabenPath, url.Values{"id": {"6"}, "bis": {"2026-12-06"}}, "anna", admins)
	if rec.Code != 200 {
		t.Fatalf("anna puts off hers → %d %s", rec.Code, rec.Body)
	}
	mustContain(t, rec.Body.String(), `<li id=aufgabe-6 class=gefaltet><span class=text><b>Annas Signal</b>Zurückgestellt bis 6. Dez.</span>`,
		`<input type=hidden name=rueckgaengig value=1><button data-laeuft="Holt zurück …">Rückgängig</button>`, `aria-label="2 offen"`)
	before(t, rec.Body.String(), "Homes-App koppeln", "Annas Signal")
	_, later, _ := familyPageAs(t, DeineAufgaben, cfg, "GET", aufgabenPath, "anna", "family,admins")
	mustNotContain(t, later, "Annas Signal") // put off: gone until its day
	// Rückgängig: back today, unfolded
	rec = post(t, h, aufgabenPath, url.Values{"id": {"6"}, "rueckgaengig": {"1"}}, "anna", admins)
	mustContain(t, rec.Body.String(), `<li id=aufgabe-6><b>Annas Signal</b>`)
	mustNotContain(t, rec.Body.String(), "gefaltet>")

	// who may: the admins' an admin; anna's only anna; the household's anyone
	for _, c := range []struct {
		id, user string
		hdr      map[string]string
		code     int
		says     string
	}{
		{"1", "anna", admins, 200, ""},
		{"1", "clara", admins, 200, ""},
		{"6", "clara", admins, http.StatusConflict, saysSpaeterWeg}, // anna's: for clara as if it were not there
		{"5", "ben", family, 200, ""},
		{"7", "ben", family, 200, ""},
		{"1", "ben", family, http.StatusForbidden, saysSpaeterAdmins},
		{"6", "ben", family, http.StatusConflict, saysSpaeterWeg},
	} {
		rec := post(t, h, aufgabenPath, url.Values{"id": {c.id}, "bis": {"2026-10-21"}}, c.user, c.hdr)
		if rec.Code != c.code || c.says != "" && strings.TrimSpace(rec.Body.String()) != c.says {
			t.Errorf("%s puts off #%s → %d %q", c.user, c.id, rec.Code, rec.Body)
		}
	}
	_, ben, _ := familyPageAs(t, DeineAufgaben, cfg, "GET", aufgabenPath, "ben", "family")
	mustNotContain(t, ben, "https://laib.box.test/#aufgabe") // Laib's page is no way for a person
	_, clara, _ := familyPageAs(t, DeineAufgaben, cfg, "GET", aufgabenPath, "clara", "family,admins")
	mustNotContain(t, clara, "Annas Signal", "Bens Lautsprecher")

	// refused: a sentence, never the page; no day, a day not after today, cross-site
	for _, bad := range []url.Values{{"id": {"6"}}, {"id": {"6"}, "bis": {"2026-10-14"}}, {"id": {"6"}, "bis": {"6.12."}}, {"bis": {"2026-12-06"}}} {
		if rec := post(t, h, aufgabenPath, bad, "anna", admins); rec.Code != http.StatusBadRequest {
			t.Errorf("%v → %d", bad, rec.Code)
		}
	}
	if rec := post(t, h, aufgabenPath, url.Values{"id": {"6"}, "bis": {"2026-12-06"}}, "anna", map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Errorf("cross-site → %d", rec.Code)
	}
}

// Failed and timed out: Laib's refusal as Laib says it, Homes not yet
// allowed said so, Laib slow or away a sentence; the page stays (text, not
// HTML), so the script puts the button back.
func TestAufgabeSpaeterFails(t *testing.T) {
	cfg, f := spaeterCfg(t)
	admins := map[string]string{"Remote-Groups": "family,admins"}
	f.Kaputt = true
	rec := post(t, DeineAufgaben(cfg), aufgabenPath, url.Values{"id": {"6"}, "bis": {"2026-12-06"}}, "anna", admins)
	if rec.Code != http.StatusConflict || strings.TrimSpace(rec.Body.String()) != "laib-haushalt antwortet nicht" || strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Errorf("refused → %d %q", rec.Code, rec.Body)
	}

	no := &aufgabenLaib{noTool: true}
	cfg.Laib = no.client(t)
	rec = post(t, DeineAufgaben(cfg), aufgabenPath, url.Values{"id": {"6"}, "bis": {"2026-12-06"}}, "anna", admins)
	if rec.Code != http.StatusForbidden || strings.TrimSpace(rec.Body.String()) != saysSpaeterNoTool {
		t.Errorf("not allowed → %d %q", rec.Code, rec.Body)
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
	rec = post(t, DeineAufgaben(cfg), aufgabenPath, url.Values{"id": {"6"}, "bis": {"2026-12-06"}}, "anna", admins)
	if rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != saysAufgabeDown {
		t.Errorf("timed out → %d %q", rec.Code, rec.Body)
	}

	for in, want := range map[string]string{"2026-12-06": "6. Dez.", "2027-03-01": "1. März", "2027-05-31": "31. Mai", "2027-09-02": "2. Sep.", "6.12.": "6.12."} {
		if got := kurzerTag(in); got != want {
			t.Errorf("kurzerTag(%s) = %q, want %q", in, got, want)
		}
	}
}
