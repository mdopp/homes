package pages

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/familie"
	"github.com/mdopp/homes/internal/kontaktantwort"
)

// A household with Anna's card (her address) and a Thomas Roth; Anna's
// phone has a Thomas Roth without a number, and her book „Familie“ one
// card for him: Homes asks Anna „Bist das du?“ and whether the two Thomas
// are one.
func werIstWerConfig(t *testing.T) (StartConfig, *davfake.Server) {
	t.Helper()
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	for _, b := range []string{"/homes/haushalt-kontakte/", "/anna/handy-kontakte/", "/ben/handy-kontakte/"} {
		dav.AddAddressBook(b, "Kontakte")
	}
	for _, p := range []string{"anna", "ben", "carla"} {
		dav.AddPrincipal(p)
	}
	v := func(uid, fn, extra string) string {
		return "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:" + uid + "\r\nFN:" + fn + "\r\n" + extra + "END:VCARD\r\n"
	}
	dav.Put("/homes/haushalt-kontakte/h-anna.vcf", v("h-anna", "Anna Roth", "EMAIL:anna@box.test\r\n"))
	dav.Put("/homes/haushalt-kontakte/h-t.vcf", v("h-t", "Thomas Roth", "TEL;TYPE=CELL:0151 1234567\r\nADR:;;Hauptstr. 1;Ulm;;;\r\n"))
	dav.Put("/anna/handy-kontakte/p-t.vcf", v("p-t", "Thomas Roth", ""))
	dav.AddAddressBook("/anna/privat-familie/", "Familie")
	dav.Put("/anna/privat-familie/t.vcf", "BEGIN:VCARD\r\nVERSION:4.0\r\nUID:urn:uuid:t\r\nFN:Thomas Roth\r\nX-HOMES-KARTE:handy/p-t\r\nEND:VCARD\r\n")
	dav.Put("/ben/handy-kontakte/b.vcf", v("b", "Thomas Roth", ""))
	c := &caldav.Client{URL: dav.URL, User: "homes", Password: "pw", Loc: time.UTC}
	return StartConfig{Contacts: c, Familie: &familie.Familie{Dav: c, Dir: t.TempDir()}}, dav
}

// frageIDs are the page's questions' ids, in order.
func frageIDs(body string) []string {
	var out []string
	for _, m := range regexp.MustCompile(`name=frage value="([0-9a-f]+)"`).FindAllStringSubmatch(body, -1) {
		out = append(out, m[1])
	}
	return out
}

// Wer ist wer? per viewer: Anna sees her two questions, each with both
// cards, why, and the three answers that say „Speichert …“ when pressed;
// Ben (another person) and Carla (an admin, not Anna) see none of hers and
// cannot answer them; Ja and Nein are said on the page and the question
// goes; one answered twice says so; a post from elsewhere is refused.
func TestWerIstWerProBetrachter(t *testing.T) {
	cfg, dav := werIstWerConfig(t)
	body := as(WerIstWer, cfg, WerIstWerPath, "anna", "anna@box.test").Body.String()
	mustContain(t, body, "<h1>Wer ist wer?</h1>",
		"Bist das du: Anna Roth im Adressbuch der Familie?",
		"Ist Thomas Roth im Adressbuch der Familie derselbe Mensch wie Thomas Roth in deiner Familie?",
		"<span>… 4567</span><span>Hauptstr. 1, Ulm</span>", "Gleich: der Name.", "Gleich: die E-Mail-Adresse.",
		`<button name=antwort value=ja data-laeuft="Speichert …">Ja, derselbe</button>`, "Nein, zwei Menschen", "Nein, das bin ich nicht",
		`value=spaeter class=leise data-laeuft="Speichert …">Später</button>`)
	ids := frageIDs(body)
	if len(ids) != 2 {
		t.Fatalf("Anna's questions: %v\n%s", ids, body)
	}
	for _, viewer := range []*httptest.ResponseRecorder{as(WerIstWer, cfg, WerIstWerPath, "ben", "ben@box.test"), asAdmin(WerIstWer, cfg, WerIstWerPath)} {
		b := viewer.Body.String()
		mustContain(t, b, "Gerade gibt es nichts zu fragen.")
		mustNotContain(t, b, "Anna Roth", "name=frage")
	}
	for _, user := range []string{"ben", "carla"} {
		mustContain(t, antworteBei(WerIstWer(cfg), WerIstWerPath, user, url.Values{"frage": {ids[0]}, "antwort": {"ja"}}).Body.String(), "Diese Frage ist schon beantwortet")
	}
	if strings.Contains(strings.Join(dav.AddressBooks(), " "), "/ben/privat-familie/") || strings.Contains(strings.Join(dav.AddressBooks(), " "), "/carla/") {
		t.Fatalf("another viewer got a book: %v", dav.AddressBooks())
	}
	ich, thomas := ids[0], ids[1]
	if !strings.Contains(body[strings.Index(body, ich)-600:strings.Index(body, ich)], "Bist das du") {
		ich, thomas = thomas, ich
	}
	b := antworteBei(WerIstWer(cfg), WerIstWerPath, "anna", url.Values{"frage": {ich}, "antwort": {"ja"}}).Body.String()
	mustContain(t, b, "Gespeichert: Anna Roth bist du.")
	mustNotContain(t, b, "Bist das du")
	b = antworteBei(WerIstWer(cfg), WerIstWerPath, "anna", url.Values{"frage": {thomas}, "antwort": {"nein"}}).Body.String()
	mustContain(t, b, "Gespeichert: Thomas Roth ist ein anderer Mensch. Homes fragt nicht wieder.", "Gerade gibt es nichts zu fragen.")
	mustContain(t, antworteBei(WerIstWer(cfg), WerIstWerPath, "anna", url.Values{"frage": {thomas}, "antwort": {"ja"}}).Body.String(), "Diese Frage ist schon beantwortet")
	req := httptest.NewRequest("POST", WerIstWerPath, strings.NewReader(url.Values{"frage": {thomas}, "antwort": {"ja"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	bewacht(WerIstWer(cfg)).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("a post from elsewhere: %d", rec.Code)
	}
	cfg.Antworten, cfg.KontaktURL = &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}, "https://kontakt.box.test" // Meine Kontakte on
	if !strings.Contains(as(MeineKontakte, cfg, MeineKontaktePath, "anna", "anna@box.test").Body.String(), `<a href="/kontakte/wer-ist-wer">Wer ist wer?</a>`) {
		t.Error("Meine Kontakte has no way to it")
	}
}

// The states that are no answer: Radicale not reached says so in German,
// for the page and for an answer; without kontakte there is no page.
func TestWerIstWerFehler(t *testing.T) {
	cfg, dav := werIstWerConfig(t)
	dav.Close()
	mustContain(t, as(WerIstWer, cfg, WerIstWerPath, "anna", "anna@box.test").Body.String(), "Homes kann deine Adressbücher gerade nicht lesen.")
	mustContain(t, antworteBei(WerIstWer(cfg), WerIstWerPath, "anna", url.Values{"frage": {"abc"}, "antwort": {"ja"}}).Body.String(),
		"Das konnte Homes gerade nicht speichern")
	cfg.Familie = nil
	if rec := as(WerIstWer, cfg, WerIstWerPath, "anna", "anna@box.test"); rec.Code != http.StatusSeeOther {
		t.Fatalf("without the book: %d", rec.Code)
	}
}
