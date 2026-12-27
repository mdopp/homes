package pages

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/immich/immichfake"
	kontaktnetz "github.com/mdopp/homes/internal/netz"
)

// netzConfig: dieselbeConfig's Immich with photos: Anna and Ben on two
// days, Ben and Carla on two, Anna and Carla on two, Anna and Dora on one;
// the household has Anna and Ben; the net computed.
func netzConfig(t *testing.T) StartConfig {
	t.Helper()
	cfg, fake := dieselbeConfig(t, "a|Anna||anna@box.test", "b|Ben||")
	foto := func(d string, wer ...string) immichfake.Foto {
		return immichfake.Foto{ID: d + wer[1], Wann: d + "T12:00:00.000Z", Stadt: "Ulm", Wer: wer}
	}
	fake.Bibliothek = []immichfake.Foto{foto("2024-01-01", "p-anna", "p-ben"), foto("2025-01-01", "p-anna", "p-ben"),
		foto("2024-02-01", "p-ben", "p-carla"), foto("2025-02-01", "p-ben", "p-carla"), foto("2025-03-01", "p-anna", "p-dora"),
		foto("2023-04-01", "p-anna", "p-carla"), foto("2025-04-01", "p-anna", "p-carla")}
	cfg.Gesichter.Merke("anna", "anna@box.test")
	if err := cfg.Gesichter.Abgleichen(t.Context()); err != nil {
		t.Fatal(err)
	}
	cfg.Netz = &kontaktnetz.Netz{G: cfg.Gesichter}
	if err := cfg.Netz.Rechnen(t.Context()); err != nil {
		t.Fatal(err)
	}
	return cfg
}

// A contact's „Beziehungen“ are only shown (owner 2026-11-29, decision 6:
// one place to change; ADR 0005: never in the archive): the other and the
// word the cards carry, no choice, no link into the archive. The key's
// owner sees them; another person and an admin who is not the owner do
// not; a change posted from an old page changes nothing and says so.
func TestNetzBeziehungNurAnzeigen(t *testing.T) {
	cfg := netzConfig(t)
	for _, c := range [][2]string{{"a", "urn:uuid:b"}, {"b", "urn:uuid:a"}} {
		if _, err := cfg.Contacts.CorrectShared(t.Context(), c[0], []caldav.Korrektur{{Prop: "RELATED", Neu: c[1], Art: "acquaintance", Label: "Ex-Partner/in"}}); err != nil {
			t.Fatal(err)
		}
	}
	cfg.Netz = &kontaktnetz.Netz{G: cfg.Gesichter, Now: func() time.Time { return time.Now().Add(25 * time.Hour) }} // the next day's read
	if err := cfg.Netz.Rechnen(t.Context()); err != nil {
		t.Fatal(err)
	}
	cfg.Archive, cfg.ArchivURL = map[string]bool{"anna": true}, "https://archiv.box.test"
	body := as(Kontakt, cfg, "/kontakte/b", "anna", "anna@box.test").Body.String()
	mustContain(t, body, "<h2>Beziehungen</h2><ul class=bzeile><li><span>Anna</span><span class=k>Ex-Partner/in</span></li></ul>")
	mustNotContain(t, body, "<select name=art", "name=antwort value=aendern", "/tresor/umfeld")
	for _, b := range []string{as(Kontakt, cfg, "/kontakte/b", "ben", "ben@box.test").Body.String(), asAdmin(Kontakt, cfg, "/kontakte/b").Body.String()} {
		mustNotContain(t, b, "Ex-Partner/in")
	}
	mustContain(t, antworteBei(Kontakt(cfg), "/kontakte/b", "anna", url.Values{"x": {"p-ben"}, "y": {"p-anna"}, "antwort": {"aendern"}, "art": {"freund"}}).Body.String(),
		"Beziehungen stehen hier gerade nur")
	cards, _, _ := cfg.Contacts.Cards(t.Context())
	for _, c := range cards {
		if strings.Contains(c.Text(), "TYPE=friend") {
			t.Errorf("an old page's post changed card %s:\n%s", c.UID, c.Text())
		}
	}
}
