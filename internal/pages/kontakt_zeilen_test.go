package pages

import (
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/kontaktantwort"
)

// langeMail is 60 characters: wider than a phone's field.
const langeMail = "buchhaltung.nebenkosten@hausverwaltung-schmidt-stuttgart.de"

func zeilenForm(vorher kontaktantwort.Felder, st frageStand) string {
	if st.f.Vorname == "" && len(st.f.Mails) == 0 {
		st.f = kontaktantwort.Sauber(vorher)
	}
	return frageForm("/t", kontaktantwort.Frage{Vorher: vorher, Bis: time.Now()}, st, "")
}

// teil is the fieldset of the list name, as the page has it.
func teil(t *testing.T, body, name string) string {
	t.Helper()
	i := strings.Index(body, `<fieldset class=liste data-liste=`+name+` `)
	if i < 0 {
		t.Fatalf("no list %s:\n%s", name, body)
	}
	return body[i : i+strings.Index(body[i:], `</fieldset>`)]
}

// owner 2026-11-30: „Man sollte immer die ganze E-Mail-Adresse sehen können“ — one row per
// address with the whole value (it wraps, never cut), its kind, a ★ for the main one at its
// left; one address and five alike.
func TestKontaktZeilenEineUndFuenf(t *testing.T) {
	eine := teil(t, zeilenForm(kontaktantwort.Felder{Mails: []kontaktantwort.Mail{{Adresse: "anna@example.org", Haupt: true}}}, frageStand{}), "mail")
	if n := strings.Count(eine, `<div class="eintrag`); n != 2 { // the one, and the empty row „+ Neu“ opens
		t.Fatalf("%d rows:\n%s", n, eine)
	}
	mustContain(t, eine, `<button type=button class=stern aria-pressed=true aria-label="Haupt-Adresse">★</button><button type=button class=wert aria-expanded=false><span class=text>anna@example.org</span><span class=art>andere</span>`,
		`<div class="eintrag frei">`, `<button type=button class="neu nurskript" aria-label="Neue E-Mail">+ Neu</button>`, `data-stern-leer="Trag erst die Adresse ein`)

	fuenf := []kontaktantwort.Mail{{Adresse: "anna@example.org", Art: "privat"}, {Adresse: "a.beispiel@arbeit.example", Art: "geschaeftlich"}, {Adresse: langeMail, Art: "geschaeftlich", Haupt: true},
		{Adresse: "anna.b@verein.example", Art: "andere"}, {Adresse: "anna@familie.example", Art: "privat"}}
	body := zeilenForm(kontaktantwort.Felder{Mails: fuenf}, frageStand{})
	liste := teil(t, body, "mail")
	if n := strings.Count(liste, `<div class="eintrag`); n != 6 {
		t.Fatalf("%d rows", n)
	}
	if strings.Count(liste, `aria-pressed=true`) != 1 || strings.Count(liste, `aria-pressed=false aria-label="Haupt-Adresse">☆`) != 5 {
		t.Errorf("not one ★ and five ☆ (four and the empty row):\n%s", liste)
	}
	mustContain(t, liste, `aria-pressed=true aria-label="Haupt-Adresse">★</button><button type=button class=wert aria-expanded=false><span class=text>`+langeMail+`</span><span class=art>geschäftlich</span>`,
		`<input type=radio name=mail-haupt value=2 checked>`, // the ★ is the radio of before: the answer is read as it was
		`<span class=art>andere</span>`, `>Löschen</button><span class=sicher hidden>Wirklich löschen? <button type=button class="zweit ja">Ja</button><button type=button class="zweit nein">Nein</button></span><button type=button class=fertigknopf>Fertig</button>`,
		`name=loeschen value=mail.4 class=papierkorb`)
	// the whole value, wrapping where it must: never cut with an ellipsis, never kept on one line
	mustContain(t, zeilenStyle, `.wert .text{grid-column:1;min-width:0;font-size:16px;overflow-wrap:anywhere}`, `.wert .art{grid-column:1;`, `textarea.spiegel{resize:none;overflow:hidden;field-sizing:content;overflow-wrap:anywhere}`)
	mustNotContain(t, zeilenStyle, "ellipsis", "nowrap")
	mustNotContain(t, frageStyle, "ellipsis")
	// without the script the fields as before: the list's line and buttons hidden, the input sent
	mustContain(t, zeilenStyle, `.nurskript{display:none}`, `.zeilen .lesen,.zeilen .zeilenende{display:flex}`)
	mustContain(t, liste, `<input name=mail value="`+langeMail+`" type=email`)
	if !strings.Contains(zeilenScript, "f.classList.add('zeilen')") {
		t.Error("the script does not make the lists")
	}
}

// ★ is the main one: the radio's value says which row, and the answer has it as before.
func TestKontaktZeilenSternIstHaupt(t *testing.T) {
	r := httptest.NewRequest("POST", "/t", nil)
	r.PostForm = url.Values{"mail": {"anna@example.org", langeMail, ""}, "mail-art": {"privat", "geschaeftlich", "privat"}, "mail-haupt": {"1"},
		"tel": {"0711 1234567", "0171 2345678"}, "tel-art": {"privat", "mobil"}, "tel-haupt": {"0"}}
	_, f := frageNachher(r, kontaktantwort.Felder{Mails: []kontaktantwort.Mail{{Adresse: "anna@example.org", Haupt: true}}}, time.Now())
	if len(f.Mails) < 2 || f.Mails[0].Haupt || !f.Mails[1].Haupt || f.Mails[1].Adresse != langeMail || !f.Telefone[0].Haupt || f.Telefone[1].Haupt {
		t.Fatalf("mails %+v, numbers %+v", f.Mails, f.Telefone)
	}
}

// A row's states as the page draws them: one marked to go struck through with Rückgängig on its
// line, one with a wrong field open with the error beside it, a new one emptied hidden until
// „+ Neu“; addresses are a list too, without a ★.
func TestKontaktZeilenZustaende(t *testing.T) {
	vorher := kontaktantwort.Felder{Telefone: []kontaktantwort.Telefon{{Nummer: "0711 1234567", Art: "privat"}},
		Mails:    []kontaktantwort.Mail{{Adresse: "anna@example.org"}},
		Adressen: []kontaktantwort.Adresse{{Strasse: "Lindenweg", Hausnummer: "3", PLZ: "70173", Ort: "München"}}}
	st := frageStand{f: kontaktantwort.Felder{Telefone: vorher.Telefone, Mails: []kontaktantwort.Mail{{Adresse: "anna@example.org"}, {Adresse: "anna@"}}, Adressen: vorher.Adressen},
		weg: map[string]bool{"tel.0": true}, fehler: map[string]string{"mail.1": "So ist die E-Mail-Adresse nicht gültig, etwa name@beispiel.de."}}
	body := zeilenForm(vorher, st)

	tel := teil(t, body, "tel")
	mustContain(t, tel, `<div class="eintrag geloescht"><div class="lesen nurskript"><button type=button class=stern aria-pressed=false`,
		`<button type=button class=zurueckzeile>Rückgängig</button>`, `<input type=hidden name=weg value=tel.0>`, `name=tel value="0711 1234567" readonly `)
	mail := teil(t, body, "mail")
	mustContain(t, mail, `<div class="eintrag offen"><div class="lesen nurskript"><button type=button class=stern aria-pressed=false aria-label="Haupt-Adresse">☆</button><button type=button class=wert aria-expanded=true><span class=text>anna@</span>`,
		`aria-invalid=true aria-describedby=f-mail.1><span class=fehler id=f-mail.1>So ist die E-Mail-Adresse nicht gültig`, `<p class="fehler sternfehler" role=alert hidden></p>`)
	if strings.Contains(mail, `zurueckzeile`) != true || strings.Count(mail, `zurueckzeile`) != 1 { // a new one has nothing to undo
		t.Errorf("Rückgängig on a new row:\n%s", mail)
	}
	adr := teil(t, body, "adr")
	mustContain(t, adr, `<span class=text>Lindenweg 3, 70173 München</span><span class=pfeil aria-hidden=true>›</span>`, `aria-label="Neue Adresse">+ Neu`,
		`autocomplete="section-adr1 address-line1"`, `<p class=k>Weitere Adresse</p>`)
	mustNotContain(t, adr, `class=stern`, `data-stern-leer`)
	if n := len(regexp.MustCompile(`<fieldset class=liste data-liste=adr `).FindAllString(body, -1)); n != 1 {
		t.Errorf("%d address lists, want one", n)
	}

	// an address with a wrong postal code opens, the others stay a line
	st = frageStand{f: vorher, fehler: map[string]string{"adr-plz.0": "So sieht hier keine Postleitzahl aus"}}
	mustContain(t, teil(t, zeilenForm(vorher, st), "adr"), `<div class="eintrag offen">`)
	mustContain(t, teil(t, zeilenForm(vorher, frageStand{}), "adr"), `<div class="eintrag"><div class="lesen nurskript">`)
}
