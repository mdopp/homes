package pages

import (
	"net/url"
	"testing"

	"github.com/mdopp/homes/internal/kontaktantwort"
)

// Field bug 2026-11-30 („Björn Siebrands)“): a broken name offers „Name reparieren“ on one's own
// contact's page, prefilled; what she sets goes to the phone as one whole name and the page follows
// it; a phone that has another name says which, with „Trotzdem so eintragen“ and „Anpassen“. Per
// viewer: anna's alone — ben and carla (an admin, not the owner) neither see nor change it.
func TestNameReparierenUndTrotzdem(t *testing.T) {
	cfg := kennenCfg(t)
	kennenDav(t, cfg.Contacts, "w", "UID:w\r\nFN:Björn Siebrands)\r\nN:Siebrands);Björn;;;\r\n")
	pfad := MeineKontaktePath + "/w"
	get := func(wer, gruppen string) string {
		return frag(MeineKontakte(cfg), "GET", pfad, wer, gruppen, nil).Body.String()
	}
	post := func(wer string, f url.Values) string {
		f.Set("uid", "w")
		return frag(MeineKontakte(cfg), "POST", pfad, wer, "family", f).Body.String()
	}
	page := get("anna", "family")
	mustContain(t, page, "Dieser Name sieht kaputt aus: „Björn Siebrands)“", "<summary>Name reparieren</summary>",
		`name=vorname value="Björn"`, `name=nachname value="Siebrands"`, `name=ganzer-name value=reparieren data-laeuft="Speichert …"`)
	mustNotContain(t, page, "Trotzdem so eintragen")
	mustNotContain(t, frag(MeineKontakte(cfg), "GET", MeineKontaktePath+"/b", "anna", "family", nil).Body.String(), "Name reparieren") // Björn Beispiel is whole
	for _, v := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
		mustNotContain(t, get(v[0], v[1]), "Name reparieren", "Siebrands")
		post(v[0], url.Values{"ganzer-name": {"reparieren"}, "vorname": {"X"}, "nachname": {"Y"}})
		if len(cfg.Antworten.FuersHandy(v[0])) != 0 || len(cfg.Antworten.FuersHandy("anna")) != 0 {
			t.Fatalf("%s changed anna's contact", v[0])
		}
	}
	mustContain(t, post("anna", url.Values{"ganzer-name": {"reparieren"}, "vorname": {" "}, "nachname": {""}}), "Gib einen Vor- oder Nachnamen ein.")
	body := post("anna", url.Values{"ganzer-name": {"reparieren"}, "vorname": {"Björn"}, "nachname": {"Würfel  geb. Siebrands"}, "zusatz": {""}})
	mustContain(t, body, "Übernommen – dein Telefon trägt den ganzen Namen ein.", "Dein Telefon trägt es ein")
	mustNotContain(t, body, "<summary>Name reparieren</summary>") // waiting: not offered twice
	ws := cfg.Antworten.FuersHandy("anna")
	if len(ws) != 1 || len(ws[0].Aenderungen) != 1 || ws[0].Aenderungen[0].Art != kontaktantwort.ArtName || ws[0].Aenderungen[0].Erzwingen ||
		ws[0].Aenderungen[0].VorherName.Text() != "Björn Siebrands)" || ws[0].Aenderungen[0].NachherName.Text() != "Björn Würfel geb. Siebrands" {
		t.Fatalf("%+v", ws)
	}

	// the phone has another name: it says which, and the two ways on
	if _, err := cfg.Antworten.VomHandy(ws[0].ID, "anna", nil, map[int]kontaktantwort.GanzerName{0: {Vorname: "Björn", Nachname: "(Siebrands)"}}); err != nil {
		t.Fatal(err)
	}
	page = get("anna", "family")
	mustContain(t, page, "Dein Telefon hat den Namen nicht geändert: dort steht „Björn (Siebrands)“, nicht „Björn Siebrands)“.",
		`<button name=ganzer-name value=trotzdem`, "Trotzdem so eintragen", "<summary>Anpassen</summary>", `name=nachname value="Würfel geb. Siebrands"`)
	mustNotContain(t, page, "<summary>Name reparieren</summary>")
	for _, v := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
		mustNotContain(t, get(v[0], v[1]), "Trotzdem so eintragen")
	}
	mustContain(t, post("anna", url.Values{"ganzer-name": {"trotzdem"}, "name-frage": {ws[0].ID}}), "Übernommen – dein Telefon trägt den ganzen Namen ein.")
	ws = cfg.Antworten.FuersHandy("anna")
	if a := ws[0].Aenderungen[0]; len(ws) != 1 || !a.Erzwingen || a.VorherName.Text() != "Björn (Siebrands)" || a.NachherName.Text() != "Björn Würfel geb. Siebrands" {
		t.Fatalf("trotzdem: %+v", ws)
	}
	// another's answer id is no way into anna's contact
	post("ben", url.Values{"ganzer-name": {"trotzdem"}, "name-frage": {ws[0].ID}})
	if len(cfg.Antworten.FuersHandy("ben")) != 0 || len(cfg.Antworten.FuersHandy("anna")) != 1 {
		t.Error("ben forced anna's name")
	}
}
