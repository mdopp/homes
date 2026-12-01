package pages

import (
	"net/url"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/kontaktantwort"
)

// anpassenCfg is kennenCfg with the owner's two rows of 2026-11-30 (field bug: „kann ich nichts
// machen oder anpassen“): a remark after the name, and a Zusatz that is one of her groups already,
// beside the phone's own „My Contacts“.
func anpassenCfg(t *testing.T) StartConfig {
	cfg := kennenCfg(t)
	for name, card := range map[string]string{
		"bl": "UID:bl\r\nFN:Alexander Block, Lasertag OS aber wann?\r\nN:Block\\, Lasertag OS aber wann?;Alexander;;;\r\n",
		"gi": "UID:gi\r\nFN:Alexander Ginten, Renegades\r\nN:Ginten\\, Renegades;Alexander;;;\r\nCATEGORIES:Renegades,TFC OS Renegades ORGAGRUPPE,TFC OS Renegades,My Contacts\r\n",
	} {
		kennenPut(t, cfg, name, card)
	}
	return cfg
}

// kennenPut puts a new card into anna's mirror.
func kennenPut(t *testing.T, cfg StartConfig, name, card string) {
	t.Helper()
	if err := cfg.Contacts.PutCard(t.Context(), "/anna/handy-kontakte/"+name+".vcf", "", "BEGIN:VCARD\r\nVERSION:3.0\r\n"+card+"END:VCARD\r\n"); err != nil {
		t.Fatal(err)
	}
}

// zeileVon is the row of name on page, "" none.
func zeileVon(page, name string) string {
	i := strings.Index(page, "<li><p><b>"+name+"</b>")
	if i < 0 {
		return ""
	}
	return page[i : i+strings.Index(page[i:], "</form></div></li>")]
}

// annaWartet are anna's changes waiting for the phone of uid, as art:vorher>nachher; a name 1:1 with
// its suffix after it in brackets.
func annaWartet(cfg StartConfig, uid string) string {
	var got []string
	for _, f := range cfg.Antworten.FuersHandy("anna") {
		for _, a := range f.Aenderungen {
			if f.UID == uid {
				got = append(got, wartetText(a))
			}
		}
	}
	return strings.Join(got, " | ")
}

// wartetText is a as art:vorher>nachher, a name 1:1 with its suffix [Zusatz] after it.
func wartetText(a kontaktantwort.Aenderung) string {
	if n := a.NachherTeile; n != nil && n.Suffix != "" {
		return a.Art + ":" + a.Vorher + ">" + a.Nachher + " [" + n.Suffix + "]"
	}
	return a.Art + ":" + a.Vorher + ">" + a.Nachher
}

// The owner's rows: the remark a note, the name cleaned; Ginten's groups out of the row as they
// do not change, „My Contacts“ nowhere in Homes.
func TestAufraeumenDieZweiZeilen(t *testing.T) {
	cfg := anpassenCfg(t)
	page := frag(MeineKontakte(cfg), "GET", MeineAufraeumenPath, "anna", "family", nil).Body.String()
	block := zeileVon(page, "Alexander Block, Lasertag OS aber wann?")
	mustContain(t, block, "<dt>Vorname</dt><dd>Alexander</dd><dt>Nachname</dt><dd><ins>Block</ins></dd><dt>Zusatz</dt><dd><span class=leer>—</span></dd><dt>Notiz</dt><dd><ins>Lasertag OS aber wann?</ins></dd></dl>",
		"In der Liste: „Alexander Block“")
	mustNotContain(t, block, "<dt>Gruppe</dt>", "(Lasertag")
	ginten := zeileVon(page, "Alexander Ginten, Renegades")
	mustContain(t, ginten, "<dt>Zusatz</dt><dd><ins>Renegades</ins></dd></dl>", "In der Liste: „Alexander Ginten (Renegades)“")
	mustNotContain(t, strings.Split(ginten, "class=anpassen")[0], "<dt>Gruppe</dt>", "TFC OS")
	mustNotContain(t, page, "My Contacts")
	mustNotContain(t, frag(MeineKontakte(cfg), "GET", MeineKontaktePath, "anna", "family", nil).Body.String(), "My Contacts")
	mustNotContain(t, frag(MeineKontakte(cfg), "GET", MeineKontaktePath+"/gi", "anna", "family", nil).Body.String(), "My Contacts")
	// Passt sends the note to the phone as a note
	frag(MeineKontakte(cfg), "POST", MeineAufraeumenPath, "anna", "family", url.Values{"aufraeumen": {"passt"}, "uid": {"bl"}})
	if got := annaWartet(cfg, "bl"); got != "name:Alexander Block, Lasertag OS aber wann?>Alexander Block | notiz:>Lasertag OS aber wann?" {
		t.Fatalf("%s", got)
	}
}

// Anpassen: the row's fields prefilled with the suggestion, groups as chips with ✕, the list's
// name under them; Übernehmen sends exactly what she set, the same way as Passt; a refusal comes
// back in its row, open, with what she typed. Per viewer: anna's rows are anna's alone.
func TestAufraeumenAnpassen(t *testing.T) {
	cfg := anpassenCfg(t)
	page := frag(MeineKontakte(cfg), "GET", MeineAufraeumenPath, "anna", "family", nil).Body.String()
	ginten := zeileVon(page, "Alexander Ginten, Renegades")
	id := "anpassen-6769" // hex of „gi“
	mustContain(t, ginten, `<button type=button class="klappt zweit" aria-expanded=false aria-controls=`+id+`>Anpassen</button>`, `<div id=`+id+` class=anpassen hidden>`,
		`name=vorname value="Alexander"`, `name=nachname value="Ginten"`, `name=zusatz value="Renegades"`, `name=notiz value=""`,
		`<li><span>Renegades</span><input type=hidden name=gruppe value="Renegades"><button type=button class=weg aria-label="Aus „Renegades“ entfernen">✕</button></li>`,
		`<input type=hidden name=gruppe value="TFC OS Renegades">`, `list=aufraeumen-gruppen`, `In der Liste: „Alexander Ginten (Renegades)“`,
		`<button name=aufraeumen value=anpassen data-laeuft="Speichert …">Übernehmen</button>`, // the value as sent, nothing stuck to it
		`<button name=aufraeumen value=passt data-laeuft=`, `class="zweit abbrechen">Abbrechen</button>`)
	mustNotContain(t, ginten, `value="My Contacts"`)
	mustContain(t, page, `<datalist id=aufraeumen-gruppen>`, aufraeumenScript)

	senden := func(wer, gruppen string, f url.Values) string {
		f.Set("aufraeumen", "anpassen")
		return frag(MeineKontakte(cfg), "POST", MeineAufraeumenPath, wer, gruppen, f).Body.String()
	}
	gut := url.Values{"uid": {"gi"}, "vorname": {"Alex"}, "nachname": {"Ginten"}, "zusatz": {"Kicker"}, "notiz": {"Spielt Torwart"},
		"gruppe": {"Renegades", "TFC OS Renegades"}, "gruppe-neu": {"Kicker"}}
	// another person and an admin (not the owner): none of theirs, nothing kept
	for _, v := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
		mustContain(t, senden(v[0], v[1], url.Values{"uid": gut["uid"], "vorname": gut["vorname"], "nachname": gut["nachname"]}), "role=alert")
		if len(cfg.Antworten.FuersHandy(v[0])) != 0 || annaWartet(cfg, "gi") != "" {
			t.Fatalf("%s changed anna's", v[0])
		}
	}
	// refused: said in the row, the row open with what she typed
	falsch := url.Values{"uid": {"gi"}, "vorname": {"Alex"}, "nachname": {""}, "zusatz": {"<b>"}, "gruppe": {"Kicker"}}
	body := senden("anna", "family", falsch)
	row := zeileVon(body, "Alexander Ginten, Renegades")
	mustContain(t, row, `aria-expanded=true aria-controls=`+id, `<div id=`+id+` class=anpassen>`, `name=vorname value="Alex"`, `name=zusatz value="&lt;b&gt;"`,
		`<input type=hidden name=gruppe value="Kicker">`, `<p class=fehler role=alert>Ein Zusatz hat höchstens 40 Zeichen`)
	mustNotContain(t, row, `value="TFC OS Renegades"`)
	mustNotContain(t, strings.Split(body, "<h1>")[1][:300], "role=alert") // in the row, not on top
	mustContain(t, zeileVon(senden("anna", "family", url.Values{"uid": {"gi"}}), "Alexander Ginten, Renegades"), "Gib einen Vor- oder Nachnamen ein.")
	if annaWartet(cfg, "gi") != "" {
		t.Fatal("a refused one kept")
	}
	// taken: exactly what she set, folded at once, never twice
	body = senden("anna", "family", gut)
	mustContain(t, body, "1 übernommen.", "<b>Alexander Ginten, Renegades</b></p><p class=wartet-tel role=status>Übernommen – dein Telefon trägt es ein.</p></li>")
	want := "name:Alexander Ginten, Renegades>Alex Ginten [Kicker] | gruppe:TFC OS Renegades ORGAGRUPPE> | gruppe:>Kicker | notiz:>Spielt Torwart"
	if got := annaWartet(cfg, "gi"); got != want {
		t.Fatalf("%s", got)
	}
	senden("anna", "family", gut)
	if got := annaWartet(cfg, "gi"); got != want {
		t.Fatalf("twice: %s", got)
	}
	// set back to the card as it is: So lassen
	mustContain(t, senden("anna", "family", url.Values{"uid": {"bl"}, "vorname": {"Alexander"}, "nachname": {"Block, Lasertag OS aber wann?"}}), "Bleibt so.", "Erledigte anzeigen (1)")
	if annaWartet(cfg, "bl") != "" {
		t.Fatal("nothing to change, yet kept")
	}
}

// „So lassen“ can be undone (field bug 2026-11-30): „Erledigte anzeigen“ lists it with „Doch
// anpassen“; taken from there it is open again and goes to the phone. Per viewer.
func TestAufraeumenErledigteWiederOeffnen(t *testing.T) {
	cfg := anpassenCfg(t)
	page := frag(MeineKontakte(cfg), "GET", MeineAufraeumenPath, "anna", "family", nil).Body.String()
	mustNotContain(t, page, "Erledigte anzeigen")
	page = frag(MeineKontakte(cfg), "POST", MeineAufraeumenPath, "anna", "family", url.Values{"aufraeumen": {"lassen"}, "uid": {"bl"}}).Body.String()
	teile := strings.SplitN(page, "<details class=erledigt>", 2)
	if len(teile) != 2 {
		t.Fatalf("no Erledigte: %s", page)
	}
	mustNotContain(t, teile[0], "<b>Alexander Block, Lasertag OS aber wann?</b>")
	mustContain(t, teile[1], "<summary>Erledigte anzeigen (1)</summary>", "<b>Alexander Block, Lasertag OS aber wann?</b>", ">Doch anpassen</button>", `name=notiz value="Lasertag OS aber wann?"`)
	mustNotContain(t, teile[1], "value=passt", "value=lassen")
	for _, v := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
		mustNotContain(t, frag(MeineKontakte(cfg), "GET", MeineAufraeumenPath, v[0], v[1], nil).Body.String(), "Erledigte", "Alexander Block")
	}
	page = frag(MeineKontakte(cfg), "POST", MeineAufraeumenPath, "anna", "family", url.Values{"aufraeumen": {"anpassen"}, "uid": {"bl"}, "vorname": {"Alexander"},
		"nachname": {"Block"}, "zusatz": {"Lasertag"}, "notiz": {""}}).Body.String()
	mustContain(t, page, "1 übernommen.", "<b>Alexander Block, Lasertag OS aber wann?</b></p><p class=wartet-tel role=status>Übernommen")
	mustNotContain(t, page, "Erledigte anzeigen")
	if g := cfg.Antworten.Gelassen("anna"); g["bl"] {
		t.Error("still said So lassen")
	}
	if got := annaWartet(cfg, "bl"); got != "name:Alexander Block, Lasertag OS aber wann?>Alexander Block [Lasertag]" {
		t.Fatalf("%s", got)
	}
}
