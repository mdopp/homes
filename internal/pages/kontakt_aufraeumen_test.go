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
	page := aufraeumenText(t, cfg, "anna", nil)
	mustContain(t, page, "Alexander Block, Lasertag OS aber wann?: Nachname: Block · Notiz: Lasertag OS aber wann? [", "Alexander Ginten, Renegades: ", "Zusatz: Renegades [")
	mustNotContain(t, page, "My Contacts", "TFC OS", "Gruppe: Renegades")
	mustNotContain(t, frag(MeineKontakte(cfg), "GET", MeineKontaktePath+"/gi", "anna", "family", nil).Body.String(), "My Contacts")
	// Passt sends the note to the phone as a note
	aufraeumenText(t, cfg, "anna", url.Values{"aufraeumen": {"passt"}, "uid": {"bl"}})
	if got := annaWartet(cfg, "bl"); got != "name:Alexander Block, Lasertag OS aber wann?>Alexander Block | notiz:>Lasertag OS aber wann?" {
		t.Fatalf("%s", got)
	}
}

// „So lassen“ can be undone (field bug 2026-11-30): „Erledigte anzeigen“ lists it with „Doch
// anpassen“; taken from there it is open again and goes to the phone. Per viewer.
func TestAufraeumenErledigteWiederOeffnen(t *testing.T) {
	cfg := anpassenCfg(t)
	mustNotContain(t, aufraeumenText(t, cfg, "anna", nil), "Erledigte")
	page := aufraeumenText(t, cfg, "anna", url.Values{"aufraeumen": {"lassen"}, "uid": {"bl"}})
	teile := strings.SplitN(page, "# Erledigte", 2)
	if len(teile) != 2 {
		t.Fatalf("no Erledigte: %s", page)
	}
	mustNotContain(t, teile[0], "Alexander Block")
	mustContain(t, teile[1], "Alexander Block, Lasertag OS aber wann?: ", "[Doch anpassen]")
	mustNotContain(t, teile[1], "[Passt]", "[So lassen]")
	for _, v := range []string{"ben", "carla"} {
		mustNotContain(t, aufraeumenText(t, cfg, v, nil), "Erledigte", "Alexander Block")
	}
	page = aufraeumenText(t, cfg, "anna", url.Values{"aufraeumen": {"anpassen"}, "uid": {"bl"}, "vorname": {"Alexander"},
		"nachname": {"Block"}, "zusatz": {"Lasertag"}, "notiz": {""}})
	mustContain(t, page, "1 übernommen.", "Alexander Block, Lasertag OS aber wann?: Übernommen")
	mustNotContain(t, page, "Erledigte")
	if g := cfg.Antworten.Gelassen("anna"); g["bl"] {
		t.Error("still said So lassen")
	}
	if got := annaWartet(cfg, "bl"); got != "name:Alexander Block, Lasertag OS aber wann?>Alexander Block [Lasertag]" {
		t.Fatalf("%s", got)
	}
}
