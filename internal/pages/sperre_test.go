package pages

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
)

// The tests of the way names go to the phone run with it lifted; the pause's own tests
// (namenPause) switch it on (Schutz 2026-11-30).
func TestMain(m *testing.M) {
	kontaktantwort.NamenAnsTelefon = true
	os.Exit(m.Run())
}

// namenPause runs t with names held from the phone, as the box runs by default.
func namenPause(t *testing.T) {
	t.Helper()
	kontaktantwort.NamenAnsTelefon = false
	t.Cleanup(func() { kontaktantwort.NamenAnsTelefon = true })
}

// line is the line said where a name would have gone to the phone, for the name n.
func line(n string) string {
	return "Namen ändert Homes gerade nicht auf deinem Telefon. Bitte im Telefon selbst ändern: " + n
}

// Schutz 2026-11-30, Kontakt fragen: the guest's form leaves a name the card does not hold as
// „given family“ empty, saying how the card has it, and empty it changes nothing; a name typed
// is decided but kept for no phone (Angehalten), the number goes; the contact's page says the
// line to its owner, now and loaded again — never to another person or an admin.
func TestNamenPauseKontaktFragen(t *testing.T) {
	namenPause(t)
	cfg, dav := pruefenCfg(t)
	for _, wer := range []string{"ben", "chef"} {
		dav.AddAddressBook("/"+wer+"/handy-kontakte/", "Handy-Kontakte")
		dav.Put("/"+wer+"/handy-kontakte/k1.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:3789r1-2B4D\r\nFN:Oma Hilde\r\nEND:VCARD\r\n")
	}
	pfad := "/kontakte/privat/3789r1-2B4D"
	seite := func(wer, groups string) string {
		return frag(MeineKontakte(cfg), "GET", pfad, wer, groups, nil).Body.String()
	}

	token := startLink(t, cfg, "privat", "3789r1-2B4D", "family")
	form := frag(KontaktServer(cfg), "GET", "/"+token, "", "", nil).Body.String()
	mustContain(t, form, "So steht dein Name bisher: Oma &lt;b&gt;Hilde&lt;/b&gt;", `name=vorname value=""`, `name=nachname value=""`)
	frag(KontaktServer(cfg), "POST", "/"+token, "", "", url.Values{"vorname": {""}, "nachname": {""}, "tel": {"0711 445577"}, "tel-art": {"privat"}, "aktion": {"senden"}})
	if f := cfg.Antworten.ZuPruefen("anna"); len(f) != 1 || len(f[0].Aenderungen) != 1 || f[0].Aenderungen[0].Art != "telefon" {
		t.Fatalf("names left empty changed them: %+v", f)
	}
	antworteAuf(cfg, pfad, cfg.Antworten.ZuPruefen("anna")[0].ID, url.Values{"aktion": {"verwerfen"}})

	token = startLink(t, cfg, "privat", "3789r1-2B4D", "family")
	frag(KontaktServer(cfg), "POST", "/"+token, "", "", url.Values{"vorname": {"Hilde"}, "nachname": {"Meier"}, "tel": {"0711 445577"}, "tel-art": {"privat"}, "aktion": {"senden"}})
	f := cfg.Antworten.ZuPruefen("anna")[0]
	done := antworteAuf(cfg, pfad, f.ID, url.Values{"aktion": {"alle"}}).Body.String()
	mustContain(t, done, "1 Änderung gehen an dein Telefon.", line("Hilde / Meier"))
	mustContain(t, seite("anna", "family"), line("Hilde / Meier"))
	for _, v := range [][2]string{{"ben", "family"}, {"chef", "family,admins"}} {
		mustNotContain(t, seite(v[0], v[1]), "Namen ändert Homes", "Meier")
	}
	ws := cfg.Antworten.FuersHandy("anna")
	if len(ws) != 1 || ws[0].Aenderungen[0].Stand != kontaktantwort.Angehalten || ws[0].Gehalten(1) || !ws[0].Gehalten(0) { // one name 1:1, then the number
		t.Fatalf("for the phone: %+v", ws)
	}
}

// Schutz 2026-11-30, a whole name on the contact's page: „Name reparieren“ shows the suggestion as
// the line, with no form; a name the phone did not write offers no „Trotzdem so eintragen“ and
// no „Anpassen“, only the line; posted anyway, nothing is kept. Another person and an admin see
// none of anna's.
func TestNamenPauseNameReparierenUndTrotzdem(t *testing.T) {
	cfg := kennenCfg(t)
	kennenDav(t, cfg.Contacts, "w", "UID:w\r\nFN:Björn Siebrands)\r\nN:Siebrands);Björn;;;\r\n")
	pfad := MeineKontaktePath + "/w"
	get := func(wer, gruppen string) string {
		return frag(MeineKontakte(cfg), "GET", pfad, wer, gruppen, nil).Body.String()
	}
	post := func(f url.Values) string {
		f.Set("uid", "w")
		return frag(MeineKontakte(cfg), "POST", pfad, "anna", "family", f).Body.String()
	}
	vorher, nachher := kontaktantwort.GanzerName{Vorname: "Björn", Nachname: "Siebrands)"}, kontaktantwort.GanzerName{Vorname: "Björn", Nachname: "Würfel"}
	f, err := cfg.Antworten.NameFuersTelefon("anna", "w", vorher, nachher, false) // before the pause
	if err != nil {
		t.Fatal(err)
	}
	cfg.Antworten.VomHandy(f.ID, "anna", nil, map[int]kontaktantwort.GanzerName{0: {Vorname: "Björn", Nachname: "(Siebrands)"}})
	namenPause(t)
	page := get("anna", "family")
	mustContain(t, page, "Dein Telefon hat den Namen nicht geändert", line("Björn / Würfel"))
	mustNotContain(t, page, "Trotzdem so eintragen", "<summary>Anpassen</summary>", "<summary>Name reparieren</summary>")
	mustContain(t, post(url.Values{"ganzer-name": {"trotzdem"}, "name-frage": {f.ID}}), line("Björn / Würfel"))
	mustContain(t, post(url.Values{"ganzer-name": {"reparieren"}, "vorname": {"Björn"}, "nachname": {"Würfel"}}), line("Björn / Würfel"))
	if ws := cfg.Antworten.FuersHandy("anna"); len(ws) != 0 {
		t.Fatalf("kept for the phone: %+v", ws)
	}
	kennenDav(t, cfg.Contacts, "v", "UID:v\r\nFN:Eva Siebrands)\r\nN:Siebrands);Eva;;;\r\n")
	page = frag(MeineKontakte(cfg), "GET", MeineKontaktePath+"/v", "anna", "family", nil).Body.String()
	mustContain(t, page, "Dieser Name sieht kaputt aus: „Eva Siebrands)“.", line("Eva / Siebrands"))
	mustNotContain(t, page, "<summary>Name reparieren</summary>", "name=ganzer-name")
	for _, v := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
		mustNotContain(t, get(v[0], v[1]), "Namen ändert Homes", "Würfel")
	}
}

// Schutz 2026-11-30, Kennengelernt: a Zusatz is a part of the name — said as the line, kept for
// no phone; a group and the Über go as before.
func TestNamenPauseKennenZusatz(t *testing.T) {
	namenPause(t)
	cfg := kennenCfg(t)
	post := func(f url.Values) string {
		f.Set("uid", "t")
		return frag(MeineKontakte(cfg), "POST", MeineKontaktePath+"/t", "anna", "family", f).Body.String()
	}
	mustContain(t, post(url.Values{"kennen": {"zusatz"}, "zusatz": {"Hort"}}), line("Thomas / Kita (Hort)"))
	post(url.Values{"kennen": {"bei"}, "bei-weg": {"Kita"}})
	ws := cfg.Antworten.FuersHandy("anna")
	if len(ws) != 1 || len(ws[0].Aenderungen) != 1 || ws[0].Aenderungen[0].Art != kontaktantwort.ArtGruppe {
		t.Fatalf("%+v", ws)
	}
}

// Schutz 2026-11-30, Namen aufräumen: every row changes a name, so all hide behind the one line,
// folded open with each name to set by hand; nothing is taken, not even with „Alle passenden
// übernehmen“; Meine Kontakte still leads there. Another person and an admin see none of anna's.
func TestNamenPauseAufraeumen(t *testing.T) {
	namenPause(t)
	cfg := kennenCfg(t)
	list := frag(MeineKontakte(cfg), "GET", MeineKontaktePath, "anna", "family", nil).Body.String()
	mustContain(t, list, `<a href="/kontakte/privat/aufraeumen">Namen aufräumen (2)</a>`)
	page := frag(MeineKontakte(cfg), "GET", MeineAufraeumenPath, "anna", "family", nil).Body.String()
	mustContain(t, page, "<summary>Namen ändert Homes gerade nicht auf deinem Telefon – 2 Vorschläge warten darauf. Bitte im Telefon selbst ändern:</summary>",
		"<li>Anna (Yoga): Anna / – (Yoga)</li>", "<li>Zoe (Kita): Zoe / – (Kita)</li>")
	mustNotContain(t, page, "Alle passenden übernehmen", "name=aufraeumen value=passt", "Alles aufgeräumt")
	frag(MeineKontakte(cfg), "POST", MeineAufraeumenPath, "anna", "family", url.Values{"alle-passt": {"1"}})
	frag(MeineKontakte(cfg), "POST", MeineAufraeumenPath, "anna", "family", url.Values{"aufraeumen": {"passt"}, "uid": {"z"}})
	if ws := cfg.Antworten.FuersHandy("anna"); len(ws) != 0 {
		t.Fatalf("taken: %+v", ws)
	}
	for _, v := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
		body := frag(MeineKontakte(cfg), "GET", MeineAufraeumenPath, v[0], v[1], nil).Body.String()
		mustNotContain(t, body, "Namen ändert Homes", "Zoe")
	}
}

// Namen-Entwurf 2026-11-30 (owner „Ja“), the guest form's name: „So steht dein Name bei <Von>: …“
// as the phone shows it, „Ändern“ opening its fields — a name known by its display name alone with
// them empty and „Bisher: …“, never a split of it; a clean one with its real parts, Titel and Weitere
// Vornamen only where the phone has them. The owner's Zusatz is never on it. Paused or not.
func TestGastformularName(t *testing.T) {
	form := func(ct caldav.Contact) string {
		vorher := kontaktantwort.FelderVon(ct)
		return frageForm("/t", kontaktantwort.Frage{Von: "Michael", Vorher: vorher}, frageStand{f: kontaktantwort.Sauber(vorher)}, "")
	}
	kaputt := caldav.Contact{UID: "b", Name: "Björn Würfel (Geb. Siebrands)", Teile: namen.Name{Vorname: "Björn Würfel", Weitere: "(Geb.", Nachname: "Siebrands)", Anzeige: "Björn Würfel (Geb. Siebrands)"}}
	for _, an := range []bool{false, true} {
		kontaktantwort.NamenAnsTelefon = an
		body := form(kaputt)
		mustContain(t, body, "So steht dein Name bei Michael: Björn Würfel (Geb. Siebrands)", ">Ändern</button>", "Bisher: Björn Würfel (Geb. Siebrands)", `name=vorname value=""`, `name=nachname value=""`)
		mustNotContain(t, body, "Siebrands)\"", `name=weitere`, "(Geb.\"")
	}
	t.Cleanup(func() { kontaktantwort.NamenAnsTelefon = true })
	body := form(caldav.Contact{UID: "e", Name: "Dr. Hans Peter Meier", Teile: namen.Name{Praefix: "Dr.", Vorname: "Hans", Weitere: "Peter", Nachname: "Meier", Anzeige: "Dr. Hans Peter Meier"}})
	mustContain(t, body, "So steht dein Name bei Michael: Dr. Hans Peter Meier", `name=praefix value="Dr."`, `name=vorname value="Hans"`, `name=weitere value="Peter"`, `name=nachname value="Meier"`, ">Titel<", ">Weitere Vornamen<")
	mustNotContain(t, body, "Bisher:")
	body = form(caldav.Contact{UID: "k", Name: "Thomas Müller, Kita", Teile: namen.Name{Vorname: "Thomas", Nachname: "Müller", Suffix: "Kita", Anzeige: "Thomas Müller, Kita"}})
	mustContain(t, body, "So steht dein Name bei Michael: Thomas Müller<", `name=vorname value="Thomas"`)
	mustNotContain(t, body, "Kita", `name=praefix`, `name=weitere`)
	mustContain(t, form(caldav.Contact{UID: "o", Name: "Oma Hilde"}), "So steht dein Name bei Michael: Oma Hilde", `name=vorname value=""`)
}

// Namen-Entwurf 2026-11-30, the guest's answer: „Ändern“ without the script brings the form back
// with the fields open and keeps nothing; the fields as they were change nothing; one part changed
// is one change of the whole name 1:1 — the name before as the phone has it, with its row — and the
// Zusatz stays in it; the owner's review says it as one line.
func TestGastformularNameAntwort(t *testing.T) {
	cfg, dav := pruefenCfg(t)
	dav.Put("/anna/handy-kontakte/k2.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:lk-hans\r\nFN:Hans Peter Meier\\, Kita\r\nN:Meier;Hans;Peter;;Kita\r\n"+
		"X-HOMES-NAMENSZEILE:42;3\r\nTEL;TYPE=CELL:+49 171 1234567\r\nEND:VCARD\r\n")
	pub := KontaktServer(cfg)
	feld := url.Values{"vorname": {"Hans"}, "weitere": {"Peter"}, "nachname": {"Meier"}, "tel": {"+49 171 1234567"}, "tel-art": {"mobil"}}
	mit := func(k, v string) url.Values {
		f := url.Values{}
		for x, y := range feld {
			f[x] = y
		}
		f.Set(k, v)
		return f
	}
	token := startLink(t, cfg, "privat", "lk-hans", "family")
	body := frag(pub, "POST", "/"+token, "", "", mit("aktion", "name-aendern")).Body.String()
	mustContain(t, body, `<div class=name-felder>`, `name=weitere value="Peter"`, ">Weitere Vornamen<")
	mustNotContain(t, body, "Danke", "Kita")
	if len(cfg.Antworten.ZuPruefen("anna")) != 0 {
		t.Fatal("„Ändern“ kept an answer")
	}
	frag(pub, "POST", "/"+token, "", "", mit("aktion", "stimmt"))
	if f := cfg.Antworten.ZuPruefen("anna"); len(f) != 1 || len(f[0].Aenderungen) != 0 || !f[0].Bestaetigt {
		t.Fatalf("the fields as they were: %+v", f)
	} else {
		antworteAuf(cfg, "/kontakte/privat/lk-hans", f[0].ID, url.Values{"aktion": {"alle"}})
	}
	token = startLink(t, cfg, "privat", "lk-hans", "family")
	frag(pub, "POST", "/"+token, "", "", mit("nachname", "Meyer"))
	open := cfg.Antworten.ZuPruefen("anna")
	if len(open) != 1 {
		t.Fatalf("open: %+v", open)
	}
	as := open[0].Aenderungen
	if len(as) != 1 || as[0].Art != kontaktantwort.ArtName || as[0].Vorher != "Hans Peter Meier" || as[0].Nachher != "Hans Peter Meyer" {
		t.Fatalf("one change of the whole name: %+v", as)
	}
	if v, n := as[0].VorherTeile, as[0].NachherTeile; v == nil || n == nil || v.Zeile != 42 || v.Version != "3" || n.Weitere != "Peter" || n.Suffix != "Kita" || n.Anzeige != "" || n.Zeile != 0 {
		t.Fatalf("1:1: %+v → %+v", v, n)
	}
	seite := frag(MeineKontakte(cfg), "GET", "/kontakte/privat/lk-hans", "anna", "family", nil).Body.String()
	mustContain(t, seite, "<h1>Hans Peter Meier</h1>", "<span class=art>Name</span>", `<span class=vorher>Hans Peter Meier</span> → <span class=nachher>Hans Peter Meyer</span>`)
}

// Schutz 2026-11-30, a new person's answer merged into one's own card (the arrival card, as the
// app's „In meine Kontakte“): the rest goes to the phone, the name is the line; another person
// and an admin find the card gone.
func TestNamenPauseAnkunftMerged(t *testing.T) {
	namenPause(t)
	cfg, _ := pruefenCfg(t)
	id := neuBeantwortet(t, cfg, url.Values{"vorname": {"Hilde"}, "nachname": {"Oma"}, "tel": {"0711 445566"}, "tel-art": {"privat"}, "mail": {"hilde@example.org"}})
	if code, _, _ := ankunftPost(t, cfg, id, "anna", "family,admins", "ergaenzen", "3789r1-2B4D"); code != http.StatusSeeOther {
		t.Fatalf("merged: %d", code)
	}
	_, body := ankunft(t, cfg, id, "anna", "family,admins")
	mustContain(t, body, line("Hilde / Oma"))
	fs := cfg.Antworten.FuersHandy("anna")
	if len(fs) != 1 {
		t.Fatalf("for the phone: %+v", fs)
	}
	for i, a := range fs[0].Aenderungen {
		if kontaktantwort.Namensart(a.Art) != (a.Stand == kontaktantwort.Angehalten) {
			t.Errorf("change %d (%s): %s", i, a.Art, a.Stand)
		}
	}
	for _, wer := range []struct{ user, groups string }{{"ben", "family"}, {"petra", "family,admins"}} {
		if _, body := ankunft(t, cfg, id, wer.user, wer.groups); strings.Contains(body, "Namen ändert Homes") {
			t.Errorf("%s sees anna's", wer.user)
		}
	}
}
