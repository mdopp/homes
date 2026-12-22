package pages

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/kontaktantwort"
)

// ankunft is GET of anna's answer id's page as user: its status and body.
func ankunft(t *testing.T, cfg StartConfig, id, user, groups string) (int, string) {
	t.Helper()
	rec := frag(Antworten(cfg), "GET", AntwortenPath+"/"+id, user, groups, nil)
	return rec.Code, rec.Body.String()
}

// ankunftPost decides anna's answer id as aktion (ziel the candidate, "" none) as user.
func ankunftPost(t *testing.T, cfg StartConfig, id, user, groups, aktion, ziel string) (int, string, string) {
	t.Helper()
	form := url.Values{"aktion": {aktion}}
	if ziel != "" {
		form.Set("ziel", ziel)
	}
	rec := frag(Antworten(cfg), "POST", AntwortenPath+"/"+id, user, groups, form)
	return rec.Code, rec.Header().Get("Location"), rec.Body.String()
}

// The arrival card (owner 2026-11-28: the Signal line's address, the same card as the exchange's):
// only anna, who sent the link, sees and decides it; ben (another person) and petra (an admin, not
// anna) find it gone, as an address that never was, and decide nothing.
func TestKontaktAnkunftPerViewer(t *testing.T) {
	cfg, _ := pruefenCfg(t)
	id := neuBeantwortet(t, cfg, url.Values{"vorname": {"Erika"}, "nachname": {"Muster"}, "tel": {"0170 1234567"}, "tel-art": {"mobil"}, "mail": {"erika@example.org"}, "firma": {"ACME"}})
	if rec := frag(Antworten(cfg), "GET", AntwortenPath, "anna", "family,admins", nil); rec.Header().Get("Location") != AntwortenPath+"/"+id {
		t.Errorf("the task's address leads to %q", rec.Header().Get("Location"))
	}
	code, body := ankunft(t, cfg, id, "anna", "family,admins")
	if code != 200 {
		t.Fatalf("anna: %d", code)
	}
	mustContain(t, body, "<h1>Neuer Kontakt</h1>", `<section class="teil ankunft"><div class=wer><span class=avatar aria-hidden=true>EM</span><h2>Erika Muster</h2></div>`,
		`<li><span class=k>Telefon</span> 0170 1234567</li>`, `<li><span class=k>E-Mail</span> erika@example.org</li>`, `<li><span class=k>Firma</span> ACME</li>`,
		`<button name=aktion value=anlegen class=gross data-laeuft="Übernimmt …">In meine Kontakte</button>`, `<a href=/kontakte>Später</a>`, `value=verwerfen`)
	mustNotContain(t, body, "Gehört zu", "Zusammenführen", "<input type=checkbox", "class=haken")
	for _, wer := range []struct{ user, groups string }{{"ben", "family"}, {"petra", "family,admins"}} {
		if code, body := ankunft(t, cfg, id, wer.user, wer.groups); code != http.StatusNotFound {
			t.Errorf("%s sees anna's: %d", wer.user, code)
		} else {
			mustContain(t, body, "Diese Antwort gibt es nicht mehr.")
			mustNotContain(t, body, "Erika", "In meine Kontakte")
		}
		if code, _, _ := ankunftPost(t, cfg, id, wer.user, wer.groups, "anlegen", ""); code != http.StatusNotFound {
			t.Errorf("%s decides anna's: %d", wer.user, code)
		}
	}
	if len(cfg.Antworten.ZuPruefen("anna")) != 1 || len(cfg.Antworten.FuersHandy("anna")) != 0 {
		t.Error("decided by someone else")
	}
	if code, body := ankunft(t, cfg, "0123456789abcdef", "anna", "family,admins"); code != http.StatusNotFound || !strings.Contains(body, "Diese Antwort gibt es nicht mehr.") {
		t.Errorf("an address that never was: %d", code)
	}
	if rec := frag(bewacht(Antworten(cfg)), "POST", AntwortenPath+"/"+id, "anna", "family,admins", nil); rec.Code != http.StatusForbidden {
		t.Errorf("a POST from elsewhere: %d", rec.Code)
	}
}

// Taken, then done: „In meine Kontakte“ takes all that came for anna's phone (a new contact, no
// Radicale write) and goes back to the card, which shows the check and what the phone will do;
// pressed again it says it is done already, nothing twice; once the phone wrote it, it says so.
func TestKontaktAnkunftTakenAlreadyDone(t *testing.T) {
	cfg, dav := pruefenCfg(t)
	n := len(dav.Objects())
	id := neuBeantwortet(t, cfg, url.Values{"vorname": {"Erika"}, "nachname": {"Muster"}, "tel": {"0170 1234567"}, "tel-art": {"mobil"}, "mail": {"erika@example.org"}})
	if code, loc, _ := ankunftPost(t, cfg, id, "anna", "family,admins", "anlegen", ""); code != http.StatusSeeOther || loc != AntwortenPath+"/"+id {
		t.Fatalf("taken: %d %q", code, loc)
	}
	_, body := ankunft(t, cfg, id, "anna", "family,admins")
	mustContain(t, body, "<h2>Erika Muster</h2>", "class=haken", "Übernommen – dein Telefon trägt Erika Muster ein, sobald die Homes-App darauf läuft.")
	mustNotContain(t, body, "In meine Kontakte</button>", "Später")
	fs := cfg.Antworten.FuersHandy("anna")
	if len(fs) != 1 || fs[0].UID != "" || len(dav.Objects()) != n {
		t.Fatalf("for the phone: %+v; Radicale %d objects, was %d", fs, len(dav.Objects()), n)
	}
	for i, a := range fs[0].Aenderungen {
		if a.Stand != kontaktantwort.Angenommen {
			t.Errorf("change %d (%s) not taken: %s", i, a.Art, a.Stand)
		}
	}
	code, _, body := ankunftPost(t, cfg, id, "anna", "family,admins", "anlegen", "")
	if code != 200 || len(cfg.Antworten.FuersHandy("anna")) != 1 {
		t.Errorf("pressed again: %d", code)
	}
	mustContain(t, body, "Das ist schon erledigt.", "Übernommen – dein Telefon trägt Erika Muster")
	if _, err := cfg.Antworten.VomHandy(id, "anna", []int{0, 1, 2, 3}, nil); err != nil {
		t.Fatal(err)
	}
	_, body = ankunft(t, cfg, id, "anna", "family,admins")
	mustContain(t, body, "class=haken", "Erika Muster ist in deinen Kontakten.")
}

// Merged: one of anna's own cards with the same number is offered — „Gehört zu X?“ with its reason,
// Zusammenführen and Neu anlegen — never the household's; Zusammenführen leaves it for the phone
// to write into that card; a card that is no candidate is refused in words, nothing decided.
func TestKontaktAnkunftMerged(t *testing.T) {
	cfg, dav := pruefenCfg(t)
	n := len(dav.Objects())
	id := neuBeantwortet(t, cfg, url.Values{"vorname": {"Hilde"}, "nachname": {"Oma"}, "tel": {"0711 445566"}, "tel-art": {"privat"}, "mail": {"hilde@example.org"}})
	_, body := ankunft(t, cfg, id, "anna", "family,admins")
	mustContain(t, body, `<input type=hidden name=ziel value="3789r1-2B4D"><p class=gehoert>Gehört zu Oma &lt;b&gt;Hilde&lt;/b&gt;?<br><span class=k>gleiche Telefonnummer</span></p>`,
		`value=ergaenzen data-laeuft="Übernimmt …">Zusammenführen</button>`, `value=anlegen data-laeuft="Übernimmt …">Neu anlegen</button>`, "Später")
	mustNotContain(t, body, "Anna Beispiel", "class=gross") // the household's card: not anna's own
	code, _, body := ankunftPost(t, cfg, id, "anna", "family,admins", "ergaenzen", "h1")
	mustContain(t, body, "Diesen Kontakt gibt es in deinen Kontakten nicht mehr.", "Zusammenführen")
	if code != 200 || len(cfg.Antworten.ZuPruefen("anna")) != 1 {
		t.Errorf("a card that is no candidate: %d", code)
	}
	if code, _, _ := ankunftPost(t, cfg, id, "anna", "family,admins", "ergaenzen", "3789r1-2B4D"); code != http.StatusSeeOther {
		t.Fatalf("merged: %d", code)
	}
	_, body = ankunft(t, cfg, id, "anna", "family,admins")
	mustContain(t, body, "class=haken", "Übernommen – dein Telefon ergänzt Oma &lt;b&gt;Hilde&lt;/b&gt;, sobald die Homes-App darauf läuft.")
	if fs := cfg.Antworten.FuersHandy("anna"); len(fs) != 1 || fs[0].UID != "3789r1-2B4D" || len(dav.Objects()) != n {
		t.Errorf("for the phone: %+v; Radicale %d objects, was %d", fs, len(dav.Objects()), n)
	}
}

// Discarded: Verwerfen takes nothing, the card says so without the check, Deine Aufgaben has it no
// more; and an answer not yet sent says nothing came.
func TestKontaktAnkunftDiscardedAndWaiting(t *testing.T) {
	cfg, _ := pruefenCfg(t)
	id := neuBeantwortet(t, cfg, url.Values{"vorname": {"Bert"}, "mail": {"bert@example.org"}})
	if code, _, _ := ankunftPost(t, cfg, id, "anna", "family,admins", "verwerfen", ""); code != http.StatusSeeOther {
		t.Fatalf("discarded: %d", code)
	}
	_, body := ankunft(t, cfg, id, "anna", "family,admins")
	mustContain(t, body, "<h2>Bert</h2>", "Verworfen – nichts kam in deine Kontakte.")
	mustNotContain(t, body, "class=haken", "In meine Kontakte</button>")
	if len(cfg.Antworten.ZuPruefen("anna")) != 0 || len(cfg.Antworten.FuersHandy("anna")) != 0 {
		t.Error("Verwerfen kept or took something")
	}
	_, f, err := cfg.Antworten.Einladen("anna", "Anna", cfg.KontaktURL)
	if err != nil {
		t.Fatal(err)
	}
	code, body := ankunft(t, cfg, f.ID, "anna", "family,admins")
	mustContain(t, body, "Es ist noch nichts angekommen.")
	mustNotContain(t, body, "In meine Kontakte</button>")
	if code != 200 {
		t.Errorf("nothing yet: %d", code)
	}
}
