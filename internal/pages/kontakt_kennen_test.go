package pages

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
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
			got = append(got, wartetText(a))
		}
	}
	if strings.Join(got, " ") != "name:Thomas Kita>Thomas Kita [Kita] gruppe:Kita> ueber:Björn Beispiel>Anna (Yoga)" { // the Zusatz the name's suffix (Namen-Entwurf 2026-11-30)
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
	mustContain(t, page, "<b>Anna (Yoga)</b>", "<b>Zoe (Kita)</b>", "Alle passenden übernehmen",
		// owner 2026-11-30: what lands in which field, phone-contact style; Anna's N had it all in the first name
		"<dt>Vorname</dt><dd><ins>Anna</ins></dd><dt>Nachname</dt><dd><span class=leer>—</span></dd><dt>Zusatz</dt><dd><ins>Yoga</ins></dd></dl><p class=\"liste-name k\">In der Liste: „Anna (Yoga)“</p>",
		"<dt>Vorname</dt><dd><ins>Zoe</ins></dd><dt>Nachname</dt><dd><span class=leer>—</span></dd><dt>Zusatz</dt><dd><ins>Kita</ins></dd><dt>Gruppe</dt><dd><ins>Kita (neu)</ins></dd></dl><p class=\"liste-name k\">In der Liste: „Zoe (Kita)“</p>")
	mustNotContain(t, page, "<b>Thomas Kita</b>", "<b>Agnes Büscher</b>", "<b>Alexander Block</b>", "Gruppe Büscher", "Gruppe Block", "Gruppe Yoga")
	for _, v := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
		body := frag(MeineKontakte(cfg), "GET", MeineAufraeumenPath, v[0], v[1], nil).Body.String()
		mustContain(t, body, "Alles aufgeräumt")
		mustNotContain(t, body, "<b>Zoe (Kita)</b>", "<b>Anna (Yoga)</b>")
	}
	body := frag(MeineKontakte(cfg), "POST", MeineAufraeumenPath, "anna", "family", url.Values{"aufraeumen": {"lassen"}, "uid": {"y"}}).Body.String()
	mustContain(t, body, "Bleibt so.", "Erledigte anzeigen (1)") // field bug 2026-11-30: reopened from there
	mustNotContain(t, strings.Split(body, "<details class=erledigt")[0], "Anna (Yoga)</b>")
	body = frag(MeineKontakte(cfg), "POST", MeineAufraeumenPath, "anna", "family", url.Values{"alle-passt": {"1"}}).Body.String()
	mustContain(t, body, "1 übernommen.", "<b>Zoe (Kita)</b></p><p class=wartet-tel role=status>Übernommen – dein Telefon trägt es ein.</p></li>")
	mustNotContain(t, body, `value="z"`, "Alles aufgeräumt")
	ws := cfg.Antworten.FuersHandy("anna")
	if len(ws) != 1 || ws[0].UID != "z" {
		t.Fatalf("%+v", ws)
	}
	var arten []string
	for _, a := range ws[0].Aenderungen {
		arten = append(arten, wartetText(kontaktantwort.Aenderung{Art: a.Art, Nachher: a.Nachher, NachherTeile: a.NachherTeile}))
	}
	if strings.Join(arten, " ") != "name:>Zoe [Kita] "+kontaktantwort.ArtGruppe+":>Kita" {
		t.Fatalf("%v", arten)
	}
}

// Field bug 2026-11-30 („Passt“ übernahm scheinbar nichts): the row folds to „Übernommen“ at once and
// is never taken twice; the phone's written answer brings Homes' mirror along, so the row is gone
// without the app's backup; a mirror changed meanwhile is left as it is and the row stays gone; the
// phone writing none brings the row back with why. Per viewer: anna's taps are anna's alone.
func TestAufraeumenPasstBisInsTelefon(t *testing.T) {
	for _, fall := range []string{"geschrieben", "abweichend", "nicht"} {
		t.Run(fall, func(t *testing.T) {
			cfg := kennenCfg(t)
			dav := cfg.Contacts
			passt := url.Values{"aufraeumen": {"passt"}, "uid": {"z"}}
			mustContain(t, frag(MeineKontakte(cfg), "POST", MeineAufraeumenPath, "anna", "family", passt).Body.String(), "1 übernommen.", "Übernommen – dein Telefon trägt es ein.")
			frag(MeineKontakte(cfg), "POST", MeineAufraeumenPath, "anna", "family", passt) // a second tap: nothing twice
			ws := cfg.Antworten.FuersHandy("anna")
			if len(ws) != 1 {
				t.Fatalf("waiting: %+v", ws)
			}
			for _, v := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
				if len(cfg.Antworten.FuersHandy(v[0])) != 0 {
					t.Errorf("%s's phone gets anna's", v[0])
				}
				mustNotContain(t, frag(MeineKontakte(cfg), "GET", MeineAufraeumenPath, v[0], v[1], nil).Body.String(), "Zoe", "Übernommen")
			}
			mustContain(t, frag(MeineKontakte(cfg), "GET", MeineKontaktePath, "anna", "family", nil).Body.String(), "Namen aufräumen (1)") // Anna (Yoga) alone is open
			alle := []int{0, 1, 2}
			switch fall {
			case "abweichend": // the mirror's card changed before the phone's answer came (a backup, another phone): still a suggestion
				kennenDav(t, dav, "z", "UID:z\r\nFN:Zoe (Kita)\r\nN:Neu;Zoe;;;\r\n")
			case "nicht":
				alle = nil
			}
			f, err := cfg.Antworten.VomHandy(ws[0].ID, "anna", alle, nil)
			if err != nil {
				t.Fatal(err)
			}
			err = kontaktantwort.Spiegeln(context.Background(), dav, "anna", f, "")
			page := frag(MeineKontakte(cfg), "GET", MeineAufraeumenPath, "anna", "family", nil).Body.String()
			karte := kennenKarte(t, cfg, "z")
			switch fall {
			case "geschrieben":
				if err != nil || !strings.Contains(karte, "N:;Zoe;;;Kita\r\n") || !strings.Contains(karte, "FN:Zoe (Kita)\r\n") || !strings.Contains(karte, "CATEGORIES:Kita\r\n") {
					t.Fatalf("the mirror: %v\n%s", err, karte)
				}
				mustNotContain(t, page, "Zoe")
			case "abweichend":
				if !errors.Is(err, caldav.ErrAbweichend) || !strings.Contains(karte, "N:Neu;Zoe;;;\r\n") || strings.Contains(karte, "CATEGORIES") {
					t.Fatalf("a changed mirror: %v\n%s", err, karte)
				}
				mustNotContain(t, page, "<b>Zoe (Kita)</b>", "Dein Telefon konnte") // the phone wrote it: decided, though the mirror lags
			case "nicht":
				if err != nil || strings.Contains(karte, "\nN:") {
					t.Fatalf("nothing written, yet the mirror: %v\n%s", err, karte)
				}
				mustContain(t, page, "<b>Zoe (Kita)</b></p><p class=fehler role=status>Dein Telefon konnte das nicht eintragen", `value="z"`)
				mustContain(t, frag(MeineKontakte(cfg), "GET", MeineKontaktePath, "anna", "family", nil).Body.String(), "Namen aufräumen (2)")
			}
		})
	}
}

// kennenDav puts anna's mirror card name anew.
func kennenDav(t *testing.T, dav *caldav.Client, name, card string) {
	t.Helper()
	if err := dav.PutCard(context.Background(), "/anna/handy-kontakte/"+name+".vcf", kennenEtag(t, dav, name), "BEGIN:VCARD\r\nVERSION:3.0\r\n"+card+"END:VCARD\r\n"); err != nil {
		t.Fatal(err)
	}
}

// kennenEtag is anna's mirror card name's ETag.
func kennenEtag(t *testing.T, dav *caldav.Client, name string) string {
	t.Helper()
	cards, _, _ := dav.BookCards(context.Background(), "/anna/handy-kontakte/")
	for _, c := range cards {
		if strings.HasSuffix(c.URL, "/"+name+".vcf") {
			return c.ETag
		}
	}
	return ""
}

// kennenKarte is anna's mirror card of uid.
func kennenKarte(t *testing.T, cfg StartConfig, uid string) string {
	t.Helper()
	cards, _, _ := cfg.Contacts.BookCards(context.Background(), "/anna/handy-kontakte/")
	for _, c := range cards {
		if strings.Contains(c.Data, "UID:"+uid+"\r\n") {
			return c.Data
		}
	}
	return ""
}
