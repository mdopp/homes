package pages

import (
	"testing"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/warten"
)

// /wartet (owner 2026-12-11: „… aber wo und welche … finde ich
// nirgends“): by its parts, each item with why it waits and the one button
// that opens it, Laib's Inbox entry in Laib, a card in the app. Per viewer:
// the owner and an admin who is not the owner the same, the family
// nothing; a source that is silent is said, never a raw error.
func TestWartetSeite(t *testing.T) {
	bf := brettfake.New()
	bsrv := bf.Server()
	t.Cleanup(bsrv.Close)
	cfg := cfg362(t, false)
	cfg.Wartet.Brett = &brett.Client{URL: bsrv.URL, Key: brettfake.Key}
	for _, p := range []string{"anna", "clara"} {
		_, body, _ := familyPageAs(t, Wartet, cfg, "GET", warten.Pfad, p, "family,admins")
		mustContain(t, body, "<h1>Wartet auf dich <span class=anzahl", ">4</span></h1>",
			"2 Entscheidungen in der Inbox · 1 Frage auf dem Auftragsbrett · 1 gescheiterter Auftrag.",
			`<section class=karte data-art="entscheidung"><h2>2 Entscheidungen in der Inbox</h2>`,
			`<li data-wartet="1"><b><a href="https://laib.box.test/inbox#1">Vorschlag #1</a></b>`, ">In Laib entscheiden</a>",
			`<li data-wartet="`+brettfake.Frage+`"><b><a href="https://www.box.test/auftraege/`+brettfake.Frage+`">`, ">In der App antworten</a>",
			`<section class=karte data-art="fehler"><h2>1 gescheiterter Auftrag</h2>`, ">In der App ansehen</a>",
			`<a href=/aufgaben>Deine Aufgaben</a>`)
		before(t, body, "data-art=\"entscheidung\"", "data-art=\"frage\"")
		before(t, body, "data-art=\"frage\"", "data-art=\"fehler\"")
	}
	_, ben, _ := familyPageAs(t, Wartet, cfg, "GET", warten.Pfad, "ben", "family")
	mustContain(t, ben, "Gerade wartet nichts auf dich.")
	mustNotContain(t, ben, "<li data-wartet", "Entscheidung", "class=anzahl")

	bf.Status = 502 // the board silent: said, the Inbox's still there
	cfg.Wartet.Laib = &laib.Client{URL: "http://127.0.0.1:1", Token: "x"}
	_, stumm, _ := familyPageAs(t, Wartet, cfg, "GET", warten.Pfad, "anna", "family,admins")
	mustContain(t, stumm, warten.SagtInboxStumm, warten.SagtBrettStumm, "Gerade wartet nichts auf dich.")
	mustNotContain(t, stumm, "502", "connection refused")
	if code, _, _ := familyPageAs(t, Wartet, cfg, "GET", "/wartet/x", "anna", "family,admins"); code != 404 {
		t.Errorf("/wartet/x → %d", code)
	}
}
