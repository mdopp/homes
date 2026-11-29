package pages

import (
	"net/url"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/kontaktantwort"
)

// kennenCfg is pruefenCfg with anna's own Björn, Thomas Kita (met through Björn, in Kita), Anna
// (Yoga), Zoe (Kita) and the field bug's Agnes Büscher and Alexander Block (surnames, 2026-11-29).
func kennenCfg(t *testing.T) StartConfig {
	cfg, dav := pruefenCfg(t)
	for name, card := range map[string]string{
		"b": "UID:b\r\nFN:Björn Beispiel\r\nN:Beispiel;Björn;;;\r\n",
		"t": "UID:t\r\nFN:Thomas Kita\r\nN:Kita;Thomas;;;\r\nRELATED;TYPE=x-referred-by;VALUE=text:Björn Beispiel\r\nCATEGORIES:Kita\r\n",
		"y": "UID:y\r\nFN:Anna (Yoga)\r\nN:;Anna (Yoga);;;\r\n",
		"z": "UID:z\r\nFN:Zoe (Kita)\r\n",
		"g": "UID:g\r\nFN:Agnes Büscher\r\nN:Büscher;Agnes;;;\r\n",
		"k": "UID:k\r\nFN:Alexander Block\r\n",
	} {
		dav.Put("/anna/handy-kontakte/"+name+".vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\n"+card+"END:VCARD\r\n")
	}
	dav.AddAddressBook("/ben/handy-kontakte/", "Handy-Kontakte")
	return cfg
}

// Owner 2026-11-29: Kennengelernt über, bei and the Zusatz on one's own contact's page — the owner's
// alone: über a link to Björn's page, Björn's page lists whom one knows through him, the groups as
// chips; another person and an admin (not the owner) never see anna's contacts.
func TestKennenAufDerEigenenSeite(t *testing.T) {
	cfg := kennenCfg(t)
	page := frag(MeineKontakte(cfg), "GET", MeineKontaktePath+"/t", "anna", "family", nil).Body.String()
	mustContain(t, page, "<h2>Kennengelernt</h2>", `<a href="/kontakte/privat/b">Björn Beispiel</a>`, `<option selected>Björn Beispiel</option>`,
		`<a href="/kontakte/privat?gruppe=Kita">Kita</a><button name=bei-weg value="Kita"`, `name=zusatz value="Kita"`, "Vorschlag – ändere ihn")
	mustContain(t, frag(MeineKontakte(cfg), "GET", MeineKontaktePath+"/b", "anna", "family", nil).Body.String(),
		`Über Björn kennst du: <a href="/kontakte/privat/t">Thomas Kita</a>`)
	for _, v := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
		if body := frag(MeineKontakte(cfg), "GET", MeineKontaktePath+"/t", v[0], v[1], nil).Body.String(); strings.Contains(body, "Kennengelernt") || strings.Contains(body, "Björn") {
			t.Errorf("%s sees anna's contact's notes", v[0])
		}
	}
	// the household's card and the person-facing form carry none of it
	mustNotContain(t, frag(Kontakt(cfg), "GET", "/kontakte/h1", "anna", "family,admins", nil).Body.String(), "Kennengelernt")
	token := startLink(t, cfg, "haushalt", "h1", "family,admins")
	mustNotContain(t, frag(KontaktServer(cfg), "GET", "/"+token, "", "", nil).Body.String(), "Kennengelernt", "Zusatz", "name=ueber")
}

// A change made is a correction for the phone, said at once and shown waiting; a Zusatz with markup is refused.
func TestKennenAendernFuersTelefon(t *testing.T) {
	cfg := kennenCfg(t)
	post := func(f url.Values) string {
		f.Set("uid", "t")
		return frag(MeineKontakte(cfg), "POST", MeineKontaktePath+"/t", "anna", "family", f).Body.String()
	}
	mustContain(t, post(url.Values{"kennen": {"zusatz"}, "zusatz": {"<b>"}}), "höchstens 40 Zeichen")
	body := post(url.Values{"kennen": {"zusatz"}, "zusatz": {"Kita"}})
	mustContain(t, body, "Gespeichert: Zusatz „Kita“.", "Dein Telefon trägt es ein: Zusatz „Kita“.")
	post(url.Values{"kennen": {"bei"}, "bei-weg": {"Kita"}})
	post(url.Values{"kennen": {"ueber"}, "ueber": {"Anna (Yoga)"}})
	mustContain(t, post(url.Values{"kennen": {"ueber"}, "ueber": {"Erfunden"}}), "Das ist schon so.") // no such contact: nothing
	ws := cfg.Antworten.FuersHandy("anna")
	var got []string
	for _, f := range ws {
		for _, a := range f.Aenderungen {
			got = append(got, a.Art+":"+a.Vorher+">"+a.Nachher)
		}
	}
	if strings.Join(got, " ") != "zusatz:>Kita gruppe:Kita> ueber:Björn Beispiel>Anna (Yoga)" {
		t.Fatalf("%v", got)
	}
	if len(cfg.Antworten.FuersHandy("ben")) != 0 {
		t.Error("ben's phone gets anna's")
	}
	// ben cannot change anna's contact: it is none of his
	f := url.Values{"kennen": {"zusatz"}, "zusatz": {"X"}, "uid": {"t"}}
	frag(MeineKontakte(cfg), "POST", MeineKontaktePath+"/t", "ben", "family,admins", f)
	if len(cfg.Antworten.FuersHandy("ben")) != 0 || len(cfg.Antworten.FuersHandy("anna")) != 3 {
		t.Error("a change of another's contact kept")
	}
}

// Namen aufräumen: anna's rows only — never a surname (Thomas Kita, Agnes Büscher, Alexander
// Block: field bug 2026-11-29), the group only where it is one already — Passt a correction, So
// lassen gone for good; per viewer.
func TestAufraeumenJeBetrachter(t *testing.T) {
	cfg := kennenCfg(t)
	list := frag(MeineKontakte(cfg), "GET", MeineKontaktePath, "anna", "family", nil).Body.String()
	mustContain(t, list, `<a href="/kontakte/privat/aufraeumen">Namen aufräumen (2)</a>`, `<a href="/kontakte/privat?gruppe=Kita">Kita</a>`)
	page := frag(MeineKontakte(cfg), "GET", MeineAufraeumenPath, "anna", "family", nil).Body.String()
	mustContain(t, page, "<b>Anna (Yoga)</b> → Name Anna, Zusatz Yoga?", "<b>Zoe (Kita)</b> → Name Zoe, Zusatz Kita, Gruppe Kita?", "Alle passenden übernehmen")
	mustNotContain(t, page, "<b>Thomas Kita</b>", "<b>Agnes Büscher</b>", "<b>Alexander Block</b>", "Gruppe Büscher", "Gruppe Block", "Gruppe Yoga")
	for _, v := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
		body := frag(MeineKontakte(cfg), "GET", MeineAufraeumenPath, v[0], v[1], nil).Body.String()
		mustContain(t, body, "Alles aufgeräumt")
		mustNotContain(t, body, "<b>Zoe (Kita)</b>", "<b>Anna (Yoga)</b>")
	}
	body := frag(MeineKontakte(cfg), "POST", MeineAufraeumenPath, "anna", "family", url.Values{"aufraeumen": {"lassen"}, "uid": {"y"}}).Body.String()
	mustContain(t, body, "Bleibt so.")
	mustNotContain(t, body, "Anna (Yoga)</b>")
	body = frag(MeineKontakte(cfg), "POST", MeineAufraeumenPath, "anna", "family", url.Values{"alle-passt": {"1"}}).Body.String()
	mustContain(t, body, "1 übernommen.", "Alles aufgeräumt")
	ws := cfg.Antworten.FuersHandy("anna")
	if len(ws) != 1 || ws[0].UID != "z" {
		t.Fatalf("%+v", ws)
	}
	var arten []string
	for _, a := range ws[0].Aenderungen {
		arten = append(arten, a.Art+":"+a.Nachher)
	}
	if strings.Join(arten, " ") != "nachname: "+kontaktantwort.ArtZusatz+":Kita "+kontaktantwort.ArtGruppe+":Kita" {
		t.Fatalf("%v", arten)
	}
}
