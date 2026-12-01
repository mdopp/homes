package pages

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
)

// Namen-Entwurf 2026-11-30 (owner „Ja“, decisions 4 and 5): a name the phone did not write shows both
// names on one's own contact's page — what the phone has now, what was to be written — and one tap
// each way: „B eintragen“ sends it again against what the phone has, „A lassen“ ends it; nothing by
// itself. A name in the form before the redesign does not: it is an older answer. Per viewer: anna's alone —
// ben and carla (an admin, not the owner) neither see nor decide it.
func TestNamensKonflikt(t *testing.T) {
	cfg := kennenCfg(t)
	kennenDav(t, cfg.Contacts, "w", "UID:w\r\nFN:Hans Meier\r\nN:Meier;Hans;;;\r\nX-HOMES-NAMENSZEILE:7;0\r\n")
	pfad := MeineKontaktePath + "/w"
	get := func(wer, gruppen string) string {
		return frag(MeineKontakte(cfg), "GET", pfad, wer, gruppen, nil).Body.String()
	}
	post := func(wer string, f url.Values) string {
		f.Set("uid", "w")
		return frag(MeineKontakte(cfg), "POST", pfad, wer, "family", f).Body.String()
	}
	v := namen.Name{Vorname: "Hans", Nachname: "Meier", Anzeige: "Hans Meier", Zeile: 7, Version: "0"}
	n := namen.Name{Vorname: "Hans", Nachname: "Meyer"}
	ct := caldav.Contact{UID: "w", Name: "Hans Meier", Teile: v}
	f, err := cfg.Antworten.FuersTelefon("anna", ct, []kontaktantwort.Aenderung{{Art: kontaktantwort.ArtName, Vorher: v.Text(), Nachher: n.Text(), VorherTeile: &v, NachherTeile: &n}})
	if err != nil {
		t.Fatal(err)
	}
	mustNotContain(t, get("anna", "family"), "namen-konflikt") // waiting: nothing to decide
	jetzt := namen.Name{Vorname: "Hans", Nachname: "Maier", Anzeige: "Hans Maier", Zeile: 7, Version: "1"}
	if _, err := cfg.Antworten.VomHandy(f.ID, "anna", nil, map[int]namen.Name{0: jetzt}); err != nil {
		t.Fatal(err)
	}
	page := get("anna", "family")
	mustContain(t, page, "Auf deinem Telefon steht jetzt: Hans Maier. Eingetragen werden sollte: Hans Meyer.",
		`<button name=name-konflikt value=eintragen`, ">Hans Meyer eintragen</button>", ">Hans Maier lassen</button>")
	mustNotContain(t, page, "Trotzdem so eintragen", "Anpassen", "Name reparieren")
	for _, w := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
		mustNotContain(t, get(w[0], w[1]), "Hans Maier", "namen-konflikt")
		post(w[0], url.Values{"name-konflikt": {"eintragen"}, "name-frage": {f.ID}})
		if len(cfg.Antworten.FuersHandy(w[0])) != 0 || len(cfg.Antworten.FuersHandy("anna")) != 0 {
			t.Fatalf("%s decided anna's name", w[0])
		}
	}
	body := post("anna", url.Values{"name-konflikt": {"eintragen"}, "name-frage": {f.ID}})
	mustContain(t, body, "„Hans Meyer“ geht an dein Telefon.")
	mustNotContain(t, body, "namen-konflikt")
	ws := cfg.Antworten.FuersHandy("anna")
	if a := ws[0].Aenderungen[len(ws[0].Aenderungen)-1]; len(ws) != 1 || *a.VorherTeile != jetzt || a.NachherTeile.Nachname != "Meyer" || a.Erzwingen {
		t.Fatalf("eintragen: %+v", ws)
	}

	// a name in the old form (field by field): never sent, no conflict — an older answer (owner 2026-12-01)
	if _, err := cfg.Antworten.FuersTelefon("anna", ct, []kontaktantwort.Aenderung{{Art: "nachname", Vorher: "Meier", Nachher: "Mayer"}}); err != nil {
		t.Fatal(err)
	}
	if len(cfg.Antworten.FuersHandy("anna")) != 1 {
		t.Fatal("the old form went to the phone")
	}
	mustNotContain(t, get("anna", "family"), "Hans Mayer eintragen", "Auf deinem Telefon steht jetzt: Hans Meier.")
}

// Owner 2026-12-01 (frisch vor dem Schreiben): a value the phone's fresh card no longer had comes
// back the same way — its field, both values, „B eintragen“ / „A lassen“ — and only to its owner.
func TestWertKonflikt(t *testing.T) {
	cfg := kennenCfg(t)
	kennenDav(t, cfg.Contacts, "w", "UID:w\r\nFN:Hans Meier\r\nN:Meier;Hans;;;\r\nORG:Bäckerei Krause\r\n")
	pfad := MeineKontaktePath + "/w"
	get := func(wer, gruppen string) string {
		return frag(MeineKontakte(cfg), "GET", pfad, wer, gruppen, nil).Body.String()
	}
	post := func(wer string, f url.Values) string {
		f.Set("uid", "w")
		return frag(MeineKontakte(cfg), "POST", pfad, wer, "family", f).Body.String()
	}
	ct := caldav.Contact{UID: "w", Name: "Hans Meier", Company: "Bäckerei Berg"}
	f, err := cfg.Antworten.FuersTelefon("anna", ct, []kontaktantwort.Aenderung{{Art: "firma", Vorher: "Bäckerei Berg", Nachher: "Bäckerei Berg & Sohn"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.Antworten.Frisch(f.ID, "anna", caldav.Contact{UID: "w", Name: "Hans Meier", Company: "Bäckerei Krause"}); err != nil {
		t.Fatal(err)
	}
	page := get("anna", "family")
	mustContain(t, page, "wert-konflikt", "Auf deinem Telefon steht jetzt: Bäckerei Krause. Eingetragen werden sollte: Bäckerei Berg &amp; Sohn.",
		`<button name=wert-konflikt value=eintragen`, ">Bäckerei Berg &amp; Sohn eintragen</button>", ">Bäckerei Krause lassen</button>")
	for _, w := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
		mustNotContain(t, get(w[0], w[1]), "Bäckerei Krause", "wert-konflikt")
		post(w[0], url.Values{"wert-konflikt": {"eintragen"}, "name-frage": {f.ID}, "wert-nr": {"0"}})
		if len(cfg.Antworten.FuersHandy("anna")) != 0 {
			t.Fatalf("%s decided anna's value", w[0])
		}
	}
	mustContain(t, post("anna", url.Values{"wert-konflikt": {"eintragen"}, "name-frage": {f.ID}, "wert-nr": {"7"}}), "Diese Antwort gibt es nicht")
	body := post("anna", url.Values{"wert-konflikt": {"eintragen"}, "name-frage": {f.ID}, "wert-nr": {"0"}})
	mustContain(t, body, "„Bäckerei Berg &amp; Sohn“ geht an dein Telefon.")
	mustNotContain(t, body, "wert-konflikt")
	ws := cfg.Antworten.FuersHandy("anna")
	if len(ws) != 1 || ws[0].Aenderungen[1].Vorher != "Bäckerei Krause" || ws[0].Aenderungen[1].Nachher != "Bäckerei Berg & Sohn" {
		t.Fatalf("eintragen: %+v", ws)
	}
	g, _ := cfg.Antworten.FuersTelefon("anna", ct, []kontaktantwort.Aenderung{{Art: "firma", Vorher: "Bäckerei Berg", Nachher: "Berg"}})
	cfg.Antworten.Frisch(g.ID, "anna", caldav.Contact{UID: "w", Company: "Bäckerei Krause"})
	mustContain(t, post("anna", url.Values{"wert-konflikt": {"lassen"}, "name-frage": {g.ID}, "wert-nr": {"0"}}), "Bleibt so: „Bäckerei Krause“.")
	if got, _ := cfg.Antworten.Eine(g.ID, "anna"); got.Aenderungen[0].Stand != kontaktantwort.Abgelehnt {
		t.Fatalf("lassen: %+v", got.Aenderungen)
	}
}

// Owner 2026-12-01: one's own contact's page says how fresh it is — with the phone's app online it
// asks for the card („aktualisiert gerade …“, the page follows it); offline „Stand vom <time>“ in one
// muted line; fresh, nothing. The viewer's own phone only: ben's page of his contact asks ben's.
func TestKontaktSeiteFrisch(t *testing.T) {
	cfg := kennenCfg(t)
	online := map[string]bool{}
	var gefragt []string
	cfg.Antworten.Rufen(func(wer, uid string) bool { gefragt = append(gefragt, wer+"/"+uid); return online[wer] })
	get := func(wer, uid string) string {
		return frag(MeineKontakte(cfg), "GET", MeineKontaktePath+"/"+uid, wer, "family", nil).Body.String()
	}
	mustContain(t, get("anna", "b"), `<p class="k karte-stand">Stand der letzten Sicherung deines Telefons</p>`)
	cfg.Antworten.Gespiegelt("anna", "")
	mustContain(t, get("anna", "g"), `<p class="k karte-stand">Stand vom `)
	online["anna"] = true
	page := get("anna", "t")
	mustContain(t, page, "aktualisiert gerade …", `data-karte="`+kontaktantwort.KarteLive("anna", "t")+`"`, "data-auffrischen=5")
	cfg.Antworten.Gespiegelt("anna", "t")
	mustNotContain(t, get("anna", "t"), "karte-stand")
	if gefragt[len(gefragt)-1] != "anna/t" {
		t.Errorf("asked: %v", gefragt)
	}
	get("ben", "t") // ben has no such contact: his own phone, never anna's, and only for a contact he has
	for _, g := range gefragt {
		if strings.HasPrefix(g, "ben/") && g != "ben/t" {
			t.Errorf("ben's page asked %s", g)
		}
	}
}

// Owner 2026-12-01: an answer from before the name redesign is one line, „Ältere Antwort vom … –
// erledigt“, its details on a tap; its old name never shown as a change of now.
func TestAeltereAntwort(t *testing.T) {
	cfg := kennenCfg(t)
	vorher := kontaktantwort.Felder{Vorname: "Björn", Nachname: "Beispiel"}
	token, f, err := cfg.Antworten.Neu("anna", "Anna", kontaktantwort.Privat, "b", vorher)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Antworten.Beantworten(token, kontaktantwort.Antwort{Aenderungen: kontaktantwort.Vergleich(vorher, kontaktantwort.Felder{Vorname: "Björn (Geb.", Nachname: "Siebrands)", Firma: "Bäckerei"})})
	got, _ := cfg.Antworten.Eine(f.ID, "anna")
	if _, err := cfg.Antworten.Entscheiden(f.ID, "anna", kontaktantwort.Stand(got, true, nil)); err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.Antworten.VomHandy(f.ID, "anna", []int{2}, nil); err != nil { // the company written; the old names never went
		t.Fatal(err)
	}
	page := frag(MeineKontakte(cfg), "GET", MeineKontaktePath+"/b", "anna", "family", nil).Body.String()
	am := time.Now().Format("02.01.")
	mustContain(t, page, `<details class=aelter><summary>Ältere Antwort vom `+am+` – erledigt</summary>`)
	if i, j := strings.Index(page, "<details class=aelter>"), strings.Index(page, "Siebrands)"); j >= 0 && (i < 0 || j < i) {
		t.Errorf("the old name outside the fold:\n%s", page)
	}
	mustNotContain(t, page, "Siebrands) eintragen", "Namen ändert Homes gerade nicht")
}
