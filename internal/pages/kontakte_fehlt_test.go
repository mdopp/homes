package pages

import (
	"net/url"
	"strings"
	"testing"
)

// fehltCfg is pruefenCfg's house with a second card that lacks nothing (h2) and a firm's (f1).
func fehltCfg(t *testing.T) StartConfig {
	t.Helper()
	cfg, dav := pruefenCfg(t)
	dav.Put("/homes/haushalt-kontakte/h2.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:h2\r\nFN:Ben Muster\r\nN:Muster;Ben;;;\r\nTEL;TYPE=HOME:0711 1234567\r\nTEL:0160 9876543\r\n"+
		"EMAIL:ben@example.org\r\nADR:;;Hauptstraße 5;Stadt;;12345;\r\nBDAY:1990-04-01\r\nEND:VCARD\r\n")
	dav.Put("/homes/haushalt-kontakte/f1.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:f1\r\nFN:Stadtwerke\r\nORG:Stadtwerke\r\nCATEGORIES:Firma\r\nEND:VCARD\r\n")
	return cfg
}

// owner 2026-11-28 („Kontakte fragen auffindbar“): a contact that lacks what the link asks for
// says so at the top of its page, with „Anna selbst fragen“ instead of the button under the name
// — for an admin (the owner of the box or not); a family member sees neither; a complete contact
// keeps its button where it was.
func TestKontaktSaysWhatItLacksAtTheTopPerViewer(t *testing.T) {
	cfg := fehltCfg(t)
	karte := `<section class=fehlt role=note><p>Bei Anna fehlen Adresse und Geburtstag.</p><form method=post action=/kontakte/pruefen class="teilen fragen" data-teilen>` +
		`<input type=hidden name=buch value=haushalt><input type=hidden name=uid value="h1"><button data-laeuft="Erstellt den Link …" data-kopiert="Link kopiert" data-nochmal="Jetzt teilen">Anna selbst fragen</button></form></section>`
	for _, admin := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		body := frag(Kontakt(cfg), "GET", "/kontakte/h1", admin.user, admin.groups, nil).Body.String()
		mustContain(t, body, karte)
		before(t, body, "<h1>Anna Beispiel</h1>", karte)
		before(t, body, karte, "+49 151 23456789")
		mustNotContain(t, body, ">Daten prüfen lassen</button>") // one way to ask, not two

		full := frag(Kontakt(cfg), "GET", "/kontakte/h2", admin.user, admin.groups, nil).Body.String()
		mustContain(t, full, "<div class=oben>", ">Daten prüfen lassen</button>")
		mustNotContain(t, full, "<section class=fehlt", "selbst fragen")
		mustNotContain(t, frag(Kontakt(cfg), "GET", "/kontakte/f1", admin.user, admin.groups, nil).Body.String(), "<section class=fehlt") // a firm is not asked
	}
	other := frag(Kontakt(cfg), "GET", "/kontakte/h1", "anna", "family", nil).Body.String()
	mustContain(t, other, "<h1>Anna Beispiel</h1>")
	mustNotContain(t, other, "<section class=fehlt", "fehlen", "selbst fragen", "action=/kontakte/pruefen")

	cfg.KontaktURL = "" // the feature not on this box: nobody is offered it
	mustNotContain(t, frag(Kontakt(cfg), "GET", "/kontakte/h1", "mdopp", "family,admins", nil).Body.String(), "<section class=fehlt", "action=/kontakte/pruefen")
}

// A Handy-Kontakt is its person's: its card for them alone; another person, an admin among them,
// never reaches it (their own book has no such card).
func TestKontaktSaysWhatItLacksOnTheOwnHandyKontakt(t *testing.T) {
	cfg := fehltCfg(t)
	own := frag(MeineKontakte(cfg), "GET", "/kontakte/privat/3789r1-2B4D", "anna", "family", nil).Body.String()
	mustContain(t, own, `<p>Bei Oma &lt;b&gt;Hilde&lt;/b&gt; fehlen Mobilnummer, E-Mail, Adresse und Geburtstag.</p>`, `<input type=hidden name=buch value=privat>`, ">Oma &lt;b&gt;Hilde&lt;/b&gt; selbst fragen</button>") // known by its display name alone: never split
	for _, v := range []struct{ user, groups string }{{"ben", "family"}, {"mdopp", "family,admins"}} {
		if rec := frag(MeineKontakte(cfg), "GET", "/kontakte/privat/3789r1-2B4D", v.user, v.groups, nil); rec.Code != 404 && !strings.Contains(rec.Header().Get("Location"), KontaktePath) {
			t.Errorf("%s reaches anna's Handy-Kontakt: %d", v.user, rec.Code)
		} else {
			mustNotContain(t, rec.Body.String(), "Oma", "selbst fragen")
		}
	}
}

// The card's button is „Link teilen“'s flow: the same link and message, the same refusal in words.
func TestKontaktFragenMakesTheSameLink(t *testing.T) {
	cfg := fehltCfg(t)
	token := startLink(t, cfg, "haushalt", "h1", "family,admins")
	if f, err := cfg.Antworten.Zum(token); err != nil || f.UID != "h1" || f.Vorher.Vorname != "Anna" {
		t.Fatalf("the link: %+v %v", f, err)
	}
	if rec := frag(Pruefen(cfg), "POST", PruefenPath, "anna", "family", url.Values{"buch": {"haushalt"}, "uid": {"h1"}}); rec.Code != 403 || !strings.Contains(rec.Body.String(), "nur ein Admin") {
		t.Errorf("a family member asks: %d %s", rec.Code, rec.Body.String())
	}
}
