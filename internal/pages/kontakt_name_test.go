package pages

import (
	"net/url"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
)

// Namen-Entwurf 2026-11-30 (owner „Ja“, decisions 4 and 5): a name the phone did not write shows both
// names on one's own contact's page — what the phone has now, what was to be written — and one tap
// each way: „B eintragen“ sends it again against what the phone has, „A lassen“ ends it; nothing by
// itself. A name in the form before the redesign comes back the same way. Per viewer: anna's alone —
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
	if _, err := cfg.Antworten.VomHandyMit(f.ID, "anna", nil, nil, map[int]namen.Name{0: jetzt}); err != nil {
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

	// „lassen“, and a name in the old form (field by field), never sent: looked at again
	alt, _ := cfg.Antworten.FuersTelefon("anna", ct, []kontaktantwort.Aenderung{{Art: "nachname", Vorher: "Meier", Nachher: "Mayer"}})
	if len(cfg.Antworten.FuersHandy("anna")) != 1 {
		t.Fatal("the old form went to the phone")
	}
	page = get("anna", "family")
	mustContain(t, page, "von vor dem Umbau", "Auf deinem Telefon steht jetzt: Hans Meier.", ">Hans Mayer eintragen</button>", ">Hans Meier lassen</button>")
	mustContain(t, post("anna", url.Values{"name-konflikt": {"lassen"}, "name-frage": {alt.ID}}), "Bleibt so: „Hans Meier“.")
	if got, _ := cfg.Antworten.Eine(alt.ID, "anna"); got.Aenderungen[0].Stand != kontaktantwort.Abgelehnt || len(cfg.Antworten.FuersHandy("anna")) != 1 {
		t.Fatalf("lassen: %+v", got.Aenderungen)
	}
	mustContain(t, post("anna", url.Values{"name-konflikt": {"lassen"}, "name-frage": {alt.ID}}), "Diese Antwort gibt es nicht")
}
