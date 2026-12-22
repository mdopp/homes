package pages

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/messen"
)

// homes ADR 0006 §6: Box → Haushalt → Messungen shows each state — waiting
// until when, allowed and measuring, refused, measured with the summary
// the person saw, failed with its reason, expired — and is the admins'.
func TestMessungenShowsEachState(t *testing.T) {
	s, err := messen.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 3, 13, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	neu := func(art, ziel string, port int) messen.Anfrage {
		a, err := s.Neu("anna", "", "claude:werkstatt", art, ziel, port, false, false, 5*time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	if got := messungenCard(s, time.UTC); !strings.Contains(got, "Noch keine Messung") {
		t.Errorf("empty: %s", got)
	}
	abgelaufen := neu("dns", "example.org", 0)
	now = now.Add(10 * time.Minute)
	neu("ping", "drucker.local", 0)
	erlaubt := neu("tcp", "drucker.local", 631)
	s.Antworte(erlaubt.ID, "anna", "d1", "Pixel", true)
	nein := neu("netinfo", "", 0)
	s.Antworte(nein.ID, "anna", "d1", "Pixel", false)
	gut := neu("ipp", "ipp://drucker.local/ipp/print", 0)
	s.Antworte(gut.ID, "anna", "d1", "Pixel", true)
	s.Ergebnis(gut.ID, "anna", "d1", messen.Ergebnis{OK: true, Zusammenfassung: "bereit, Schwarz 40 %"})
	rot := neu("http", "https://example.org/", 0)
	s.Antworte(rot.ID, "anna", "d1", "Pixel", true)
	s.Ergebnis(rot.ID, "anna", "d1", messen.Ergebnis{OK: false, Zusammenfassung: "keine Verbindung", Fehler: "Zeitüberschreitung nach 10 s"})
	got := messungenCard(s, time.UTC)
	for _, want := range []string{"Welche Adressen nennt das Telefon für example.org?", "abgelaufen, niemand hat geantwortet",
		"Antwortet drucker.local auf einen Ping?", "wartet auf Ja oder Nein bis 13:15", "erlaubt, misst …", "anna · Pixel", "gefragt von claude:werkstatt",
		"In welchem Netz ist das Telefon gerade?", "abgelehnt", "Wie geht es dem Drucker ipp://drucker.local/ipp/print?", "gemessen · bereit, Schwarz 40 %",
		"keine Verbindung · Zeitüberschreitung nach 10 s", "03.12. 13:10"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if strings.Index(got, "Was antwortet https://example.org/?") > strings.Index(got, abgelaufen.Beschreibung) {
		t.Error("not newest first")
	}
	// the admins' page; anyone else goes to Start
	cfg := BoxConfig{Messen: s}
	for groups, want := range map[string]int{"admins": 200, "family": 303} {
		req := httptest.NewRequest("GET", messungenPath, nil)
		req.Header.Set("Remote-User", "anna")
		req.Header.Set("Remote-Groups", groups)
		rec := httptest.NewRecorder()
		bewachtAdmin(BoxPage(cfg))(rec, req)
		if rec.Code != want {
			t.Errorf("%s: %d, want %d", groups, rec.Code, want)
		}
	}
	if _, ok := boxPageOf(messungenPath, BoxConfig{}); ok {
		t.Error("the page without the queue")
	}
}
