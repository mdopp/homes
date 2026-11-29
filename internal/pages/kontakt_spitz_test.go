package pages

import (
	"net/url"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/teilen"
	"github.com/mdopp/homes/internal/texte"
)

// Owner 2026-11-29: nicknames and gamer tags sit in one closed part at the form's end, never open
// by itself; the form above stays as it was. The card's own show as chips inside it.
func TestSpitzTeilZuUndAmEnde(t *testing.T) {
	cfg, dav := pruefenCfg(t)
	dav.Put("/homes/haushalt-kontakte/h1.vcf", strings.Replace(pruefenKarte, "ORG:", "NICKNAME:Anni,Die Bäckerin\r\nX-SOCIALPROFILE;TYPE=steam:anni_88\r\nORG:", 1))
	token := startLink(t, cfg, "haushalt", "h1", "family,admins")
	body := frag(KontaktServer(cfg), "GET", "/"+token, "", "", nil).Body.String()
	mustContain(t, body, `<details class=spitz><summary>+ Spitzname oder Gamer-Tag (freiwillig)</summary>`, `<input type=hidden name=spitzname value="Anni">Anni<button`,
		`name=entf value=spitz.1 formnovalidate aria-label="Die Bäckerin entfernen"`, `name=profil-plattform value="Steam"`, `name=profil-name value="anni_88"`,
		`<datalist id=plattformen><option value="Discord">`, `<option value="Battle.net">`, `autocomplete=nickname`)
	mustNotContain(t, body, "<details class=spitz open", "})()(function") // two scripts in one tag, apart
	if i, j := strings.Index(body, "<details class=spitz"), strings.Index(body, `name=nachricht`); i < j {
		t.Error("the part is not at the end")
	}
}

// Without the script ✕ and Hinzufügen send the form back with it done, open, the link unused; a
// wrong one says so beside it; the answer reaches the review as chips and, taken, the card.
func TestSpitznamenVomFormularInsAdressbuch(t *testing.T) {
	cfg, dav := pruefenCfg(t)
	dav.Put("/homes/haushalt-kontakte/h1.vcf", strings.Replace(pruefenKarte, "ORG:", "NICKNAME:Anni,Alt\r\nORG:", 1))
	token := startLink(t, cfg, "haushalt", "h1", "family,admins")
	pub := KontaktServer(cfg)
	base := [][2]string{{"vorname", "Anna"}, {"nachname", "Beispiel"}, {"tel", "+49 151 23456789"}, {"tel-art", "mobil"}, {"mail", "anna@example.org"}, {"mail-art", "andere"},
		{"firma", "Bäckerei"}, {"spitzname", "Anni"}, {"spitzname", "Alt"}}
	body := mehrteilig(pub, "/"+token, append(base, [2]string{"entf", "spitz.1"}), nil).Body.String()
	mustContain(t, body, "<details class=spitz open>", `name=spitzname value="Anni"`)
	mustNotContain(t, body, `name=spitzname value="Alt"`, "Danke!")
	body = mehrteilig(pub, "/"+token, append(base[:8:8], [2]string{"spitzname-neu", "<b>x</b>"}, [2]string{"aktion", "senden"}), nil).Body.String()
	mustContain(t, body, "<details class=spitz open>", "Ein Spitzname hat höchstens 40 Zeichen", "passen so noch nicht")
	if _, err := cfg.Antworten.Zum(token); err != nil {
		t.Fatalf("a step used the link up: %v", err)
	}
	ok := append(base[:8:8], [2]string{"spitzname-neu", "Mrs. B_99#1"}, [2]string{"profil-plattform", "discord"}, [2]string{"profil-name", "anna.b"},
		[2]string{"profil-plattform", ""}, [2]string{"profil-name", ""}, [2]string{"aktion", "senden"})
	if body = mehrteilig(pub, "/"+token, ok, nil).Body.String(); !strings.Contains(body, "Danke!") {
		t.Fatalf("answer:\n%s", body)
	}
	f := cfg.Antworten.ZuPruefen("anna")[0]
	page := frag(Kontakt(cfg), "GET", "/kontakte/h1", "anna", "family", nil).Body.String()
	mustContain(t, page, `<span class=vorher><span class=chip>Alt</span></span> <span class=weg>entfernen`, `<span class=nachher><span class=chip>Mrs. B_99#1</span></span> <span class=k>(neu)`,
		`<span class=chip>Discord: anna.b</span>`, "Gamer-Tag oder Profil")
	antworteAuf(cfg, "/kontakte/h1", f.ID, url.Values{"aktion": {"alle"}})
	card := dav.Objects()["/homes/haushalt-kontakte/h1.vcf"]
	mustContain(t, card, "NICKNAME:Anni,Alt,Mrs. B_99#1", "X-SOCIALPROFILE;TYPE=Discord:anna.b", "X-IBAN:DE00")
}

// The card's nicknames and tags show under its name, and the list's search finds by them — the
// household's card for everyone of the house, one's own Handy-Kontakt for its owner alone.
func TestSpitznamenAufDerKontaktseiteJeBetrachter(t *testing.T) {
	cfg, dav := pruefenCfg(t)
	dav.Put("/homes/haushalt-kontakte/h1.vcf", strings.Replace(pruefenKarte, "ORG:", "NICKNAME:Anni\r\nX-SOCIALPROFILE;TYPE=Steam:anni_88\r\nORG:", 1))
	dav.Put("/anna/handy-kontakte/k1.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:3789r1-2B4D\r\nFN:Oma Hilde\r\nNICKNAME:Omi<script>\r\nEND:VCARD\r\n")
	chips := []string{`<ul class=spitz aria-label="Spitznamen und Profile"><li class=chip>Anni</li><li class=chip>Steam: anni_88</li></ul>`}
	for _, v := range [][2]string{{"anna", "family"}, {"ben", "family"}, {"carla", "family,admins"}} {
		mustContain(t, frag(Kontakt(cfg), "GET", "/kontakte/h1", v[0], v[1], nil).Body.String(), chips...)
		mustContain(t, frag(Kontakte(cfg), "GET", "/kontakte", v[0], v[1], nil).Body.String(), `data-suche="annabeispielbackereianni`, `anni88`)
	}
	own := frag(MeineKontakte(cfg), "GET", MeineKontaktePath+"/3789r1-2B4D", "anna", "family", nil).Body.String()
	mustContain(t, own, `<li class=chip>Omi&lt;script&gt;</li>`)
	for _, v := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} {
		if body := frag(MeineKontakte(cfg), "GET", MeineKontaktePath+"/3789r1-2B4D", v[0], v[1], nil).Body.String(); strings.Contains(body, "Omi") {
			t.Errorf("%s sees anna's own contact's nickname", v[0])
		}
	}
}

// Kontakt austauschen: the nicknames and tags the sharer released show on the guest's page.
func TestTeilenKarteSpitznamen(t *testing.T) {
	k := &teilen.Karte{Name: "Anna", Spitznamen: []string{"Anni", "<b>"}, Profile: []teilen.Profil{{Plattform: "Steam", Name: "anni_88"}}}
	got := teilenKarte(texte.Sprache("de"), "tok", teilen.Ansicht{Vorname: "Anna", Freigabe: teilen.Freigabe{Karte: k}})
	mustContain(t, got, "<dt>Spitznamen</dt><dd>Anni, &lt;b&gt;</dd>", "<dt>Gamer-Tags &amp; Profile</dt><dd>Steam: anni_88</dd>")
}
