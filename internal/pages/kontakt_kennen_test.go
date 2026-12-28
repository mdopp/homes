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
	page := aufraeumenText(t, cfg, "anna", nil)
	mustContain(t, page, "Anna (Yoga): Vorname: Anna · ", "Zusatz: Yoga", "Zoe (Kita): Vorname: Zoe · ", "Zusatz: Kita · ", "[Alle passenden übernehmen]")
	mustNotContain(t, page, "Thomas Kita", "Agnes Büscher", "Alexander Block", "Büscher", "Gruppe: Yoga")
	for _, v := range []string{"ben", "carla"} {
		mustNotContain(t, aufraeumenText(t, cfg, v, nil), "Zoe", "Yoga")
	}
	body := aufraeumenText(t, cfg, "anna", url.Values{"aufraeumen": {"lassen"}, "uid": {"y"}})
	mustContain(t, body, "Bleibt so.", "# Erledigte") // field bug 2026-11-30: reopened from there
	mustNotContain(t, strings.Split(body, "# Erledigte")[0], "Anna (Yoga):")
	body = aufraeumenText(t, cfg, "anna", url.Values{"alle-passt": {"1"}})
	mustContain(t, body, "1 übernommen.", "Zoe (Kita): Übernommen – dein Telefon trägt es ein.\n")
	mustNotContain(t, body, "Alles aufgeräumt")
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
			mustContain(t, aufraeumenText(t, cfg, "anna", passt), "1 übernommen.", "Übernommen – dein Telefon trägt es ein.")
			aufraeumenText(t, cfg, "anna", passt) // a second tap: nothing twice
			ws := cfg.Antworten.FuersHandy("anna")
			if len(ws) != 1 {
				t.Fatalf("waiting: %+v", ws)
			}
			for _, v := range []string{"ben", "carla"} {
				if len(cfg.Antworten.FuersHandy(v)) != 0 {
					t.Errorf("%s's phone gets anna's", v)
				}
				mustNotContain(t, aufraeumenText(t, cfg, v, nil), "Zoe", "Übernommen")
			}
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
			page := aufraeumenText(t, cfg, "anna", nil)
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
				mustNotContain(t, page, "Zoe (Kita)", "Dein Telefon konnte") // the phone wrote it: decided, though the mirror lags
			case "nicht":
				if err != nil || strings.Contains(karte, "\nN:") {
					t.Fatalf("nothing written, yet the mirror: %v\n%s", err, karte)
				}
				mustContain(t, page, "Zoe (Kita): ", " · Dein Telefon konnte das nicht eintragen", "[Passt]")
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
