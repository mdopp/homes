package pages

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/warten"
)

// fuerDichCfg is a box with Laib's tasks of three kinds, one failed card,
// the network drive's password open for anna, and a clock to turn.
func fuerDichCfg(t *testing.T) (StartConfig, *laibfake.Laib, *brettfake.Brett, *time.Time) {
	t.Helper()
	lf := laibfake.New()
	lf.Offen = []map[string]any{}
	lf.Aufgaben([]map[string]any{{"id": 1, "titel": "Zweite Festplatte einbauen", "fuer": "admins"}, {"id": 5, "titel": "Für alle", "fuer": "alle"},
		{"id": 6, "titel": "Annas Signal", "fuer": "person:anna"}, {"id": 7, "titel": "Bens Lautsprecher", "fuer": "person:ben"}}, nil)
	lsrv := lf.Server()
	t.Cleanup(lsrv.Close)
	bf := brettfake.New()
	bf.Leeren()
	bsrv := bf.Server()
	t.Cleanup(bsrv.Close)
	now := time.Now()
	_, cfg := netzlaufwerk(t, true) // anna has no password yet
	cfg.Laib = &laib.Client{URL: lsrv.URL, Token: "t"}
	cfg.Wartet = &warten.Quellen{Laib: cfg.Laib, Brett: &brett.Client{URL: bsrv.URL, Key: brettfake.Key}, LaibURL: "https://laib.box.test", HomesURL: "https://www.box.test"}
	cfg.Weg, cfg.Loc, cfg.Now = warten.OpenWeg(t.TempDir()), time.UTC, func() time.Time { return now }
	return cfg, lf, bf, &now
}

func fuerDichPost(cfg StartConfig, user, groups string, form url.Values) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", warten.Pfad, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Remote-User", user)
	r.Header.Set("Remote-Groups", groups)
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	rec := httptest.NewRecorder()
	bewacht(FuerDich(cfg)).ServeHTTP(rec, r)
	return rec
}

// „Später“ is four weeks in one tap, „Nicht nötig“ for good, both undone
// under „Weggelegt“ — for Homes' own rows and Laib's task alike, for this
// person only.
func TestSpaeterUndNichtNoetig(t *testing.T) {
	cfg, _, _, now := fuerDichCfg(t)
	seite := func(user string) (zeit, weg string) {
		_, b, _ := familyPageAs(t, FuerDich, cfg, "GET", warten.Pfad, user, "family")
		_, weg, _ = strings.Cut(b, "<details class=weggelegt>")
		return zeitTeil(b), weg
	}
	for _, c := range []struct{ id, name, titel string }{{"0", "netzlaufwerk", "Netzlaufwerk-Passwort festlegen"}, {"6", "aufgabe-6", "Annas Signal"}} {
		tun := func(was, sagt string) {
			t.Helper()
			rec := fuerDichPost(cfg, "anna", "family", url.Values{"tun": {was}, "id": {c.id}, "name": {c.name}})
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), "<p class=gesagt role=status>"+sagt+"</p>") {
				t.Fatalf("%s %s → %d %s", was, c.titel, rec.Code, rec.Body)
			}
		}
		tun("spaeter", "Kommt in vier Wochen wieder.")
		zeit, weg := seite("anna")
		mustNotContain(t, zeit, c.titel)
		mustContain(t, weg, c.titel, "Zurückholen</button>")
		start := *now
		*now = start.AddDate(0, 0, 27)
		zeit, _ = seite("anna")
		mustNotContain(t, zeit, c.titel)
		*now = start.AddDate(0, 0, 28)
		zeit, _ = seite("anna")
		mustContain(t, zeit, c.titel)
		*now = start
		tun("zurueck", "Wieder da.")
		zeit, _ = seite("anna")
		mustContain(t, zeit, c.titel)
	}
	if rec := fuerDichPost(cfg, "anna", "family", url.Values{"tun": {"nicht"}, "name": {"netzlaufwerk"}}); rec.Code != 200 {
		t.Fatal(rec.Code, rec.Body)
	}
	*now = now.AddDate(5, 0, 0)
	zeit, weg := seite("anna")
	mustNotContain(t, zeit, "Netzlaufwerk-Passwort")
	mustContain(t, weg, "Netzlaufwerk-Passwort") // years on, and back with a tap
	if got := cfg.Weg.Von("ben", *now); len(got) != 0 {
		t.Errorf("ben has anna's: %v", got)
	}
}

// Only the task's own may put it off, reject or tick it: a person's that
// person, the admins' an admin, everyone's anyone; another's is not there.
func TestAufgabeTunPerViewer(t *testing.T) {
	cfg, lf, _, _ := fuerDichCfg(t)
	for _, c := range []struct {
		tun, id, user, groups string
		code                  int
		says                  string
	}{
		{"nicht", "1", "ben", "family", http.StatusForbidden, saysSpaeterAdmins},
		{"erledigt", "1", "ben", "family", http.StatusForbidden, saysSpaeterAdmins},
		{"spaeter", "7", "clara", "family,admins", http.StatusConflict, saysSpaeterWeg},
		{"nicht", "6", "clara", "family,admins", http.StatusConflict, saysSpaeterWeg},
		{"spaeter", "1", "clara", "family,admins", 200, ""},
		{"nicht", "5", "ben", "family", 200, ""},
		{"erledigt", "7", "ben", "family", 200, ""},
		{"loeschen", "7", "ben", "family", http.StatusBadRequest, ""},
		{"spaeter", "", "ben", "family", http.StatusBadRequest, ""},
	} {
		rec := fuerDichPost(cfg, c.user, c.groups, url.Values{"tun": {c.tun}, "id": {c.id}})
		if rec.Code != c.code || c.says != "" && strings.TrimSpace(rec.Body.String()) != c.says {
			t.Errorf("%s %s #%s → %d %q", c.user, c.tun, c.id, rec.Code, rec.Body)
		}
	}
	if len(lf.Erledigt) != 1 || lf.Erledigt[0] != 7 {
		t.Errorf("ticked: %v", lf.Erledigt)
	}
}

// A card that is stuck: „Weiter versuchen“ gives it back to its worker,
// „Beenden“ takes it off the board, asked once; an admin's only.
func TestDerAuftragKommtNichtWeiter(t *testing.T) {
	cfg, _, bf, _ := fuerDichCfg(t)
	neu := func(titel string) string {
		id := bf.Karte(titel, "blocked")
		bf.Schreibt(id, "werkstatt", "Angehalten: <b>seit 15:58</b> keine Änderung.")
		return id
	}
	eins, zwei := neu("Ferien eintragen"), neu("Seite bauen")
	_, b, _ := familyPageAs(t, FuerDich, cfg, "GET", warten.Pfad, "anna", "family,admins")
	mustContain(t, b, "<h3>Ferien eintragen</h3><p>Der Auftrag kommt nicht weiter. Weiter versuchen oder beenden?</p>", `data-laeuft="Gibt weiter …">Weiter versuchen</button>`,
		`data-frage="„Ferien eintragen“ beenden? Der Auftrag steht danach unter „Erledigt“."`, "<summary>Mehr</summary><p>Angehalten: &lt;b&gt;seit 15:58&lt;/b&gt; keine Änderung.</p>")
	if rec := fuerDichPost(cfg, "ben", "family", url.Values{"tun": {"beenden"}, "name": {eins}}); rec.Code != http.StatusForbidden {
		t.Errorf("ben ends it: %d", rec.Code)
	}
	for id, c := range map[string][2]string{eins: {"weiter", "Der Auftrag läuft weiter."}, zwei: {"beenden", "Der Auftrag ist beendet."}} {
		rec := fuerDichPost(cfg, "anna", "family,admins", url.Values{"tun": {c[0]}, "name": {id}})
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), c[1]) || strings.Contains(rec.Body.String(), `data-fuer-dich="`+id+`"`) {
			t.Errorf("%s → %d %s", c[0], rec.Code, rec.Body)
		}
	}
	bf.Status = 502
	if rec := fuerDichPost(cfg, "anna", "family,admins", url.Values{"tun": {"weiter"}, "name": {eins}}); rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "es ist alles, wie es war") {
		t.Errorf("the board away → %d %s", rec.Code, rec.Body)
	}
}

// Failed and timed out: Laib's refusal as Laib says it, Laib slow or away
// a sentence, as text, so the script puts the button back. From elsewhere
// nothing happens.
func TestFuerDichFails(t *testing.T) {
	cfg, lf, _, _ := fuerDichCfg(t)
	form := url.Values{"tun": {"spaeter"}, "id": {"6"}}
	lf.Kaputt = true
	if rec := fuerDichPost(cfg, "anna", "family", form); rec.Code != http.StatusConflict || strings.HasPrefix(rec.Header().Get("Content-Type"), "text/html") {
		t.Errorf("refused → %d %q", rec.Code, rec.Body)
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
	if rec := fuerDichPost(cfg, "anna", "family", form); rec.Code != http.StatusBadGateway || strings.TrimSpace(rec.Body.String()) != saysAufgabeDown {
		t.Errorf("timed out → %d %q", rec.Code, rec.Body)
	}
	r := httptest.NewRequest("POST", warten.Pfad, strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	if bewacht(FuerDich(cfg)).ServeHTTP(rec, r); rec.Code != http.StatusForbidden {
		t.Errorf("cross-site → %d", rec.Code)
	}
}

// The page speaks the reader's language: no German word of its own is left.
func TestFuerDichInFourLanguages(t *testing.T) {
	cfg, _, bf, _ := fuerDichCfg(t)
	bf.Schreibt(bf.Karte("X", "blocked"), "werkstatt", "Y.")
	for lang, want := range map[string][]string{"en": {"For you", "Decide", "When you have time", "1 job is stuck"}, "es": {"Para ti", "Decidir", "Cuando tengas tiempo", "1 encargo no avanza"},
		"fr": {"Pour toi", "À décider", "Quand tu auras le temps", "1 demande est bloquée"}} {
		r := httptest.NewRequest("GET", warten.Pfad, nil)
		r.Header.Set("Remote-User", "anna")
		r.Header.Set("Remote-Groups", "family,admins")
		r.Header.Set("Accept-Language", lang)
		rec := httptest.NewRecorder()
		FuerDich(cfg)(rec, r)
		_, b, _ := strings.Cut(rec.Body.String(), "<h1>")
		b, _, _ = strings.Cut(b, "<script")
		mustContain(t, b, want[0], want[1], want[2])
		mustNotContain(t, b, "Für dich", "Später<", "Nicht nötig", "Alle anzeigen", "Weiter versuchen", "Beenden", "Entscheiden", "Erledigt<", "Einrichten")
		if s := cfg.Wartet.Fuer(t.Context(), texte.Von(r), "anna", true).Satz; s != want[3] {
			t.Errorf("%s: %q", lang, s)
		}
	}
}
