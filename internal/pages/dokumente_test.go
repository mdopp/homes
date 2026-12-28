package pages

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/paperless"
	"github.com/mdopp/homes/internal/paperless/paperlessfake"
)

// haus#68: the Dokumente page shows the ways into Paperless — a mailto to
// the inbox address, a file or the camera straight into Paperless's inbox
// (the app's folder, haus#10), "In Paperless öffnen" — each from the
// config, and what happens to a document.
func dokumente(t *testing.T) (string, StartConfig) {
	t.Helper()
	dir := t.TempDir()
	return dir, StartConfig{DocumentsMail: "dokumente@box.test", Ablage: napi.NewUploads(dir),
		PaperlessPublicURL: "https://paperless.box.test", PaperlessLANOnly: true}
}

func TestTheBareDocumentPathLeadsToDokumente(t *testing.T) {
	_, cfg := dokumente(t)
	rec := httptest.NewRecorder()
	Dokument(cfg).ServeHTTP(rec, httptest.NewRequest("GET", "/dokumente/", nil))
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/dokumente" {
		t.Errorf("/dokumente/: %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestMailAddress(t *testing.T) {
	for raw, want := range map[string]string{"dokumente@dopp.cloud": "dokumente@dopp.cloud", " dokumente@dopp.cloud ": "dokumente@dopp.cloud",
		"Archiv <a@b.c>": "", "a@b.c?subject=x": "", "": "", "kein": "", "a@b@c": ""} {
		if got := MailAddress(raw); got != want {
			t.Errorf("MailAddress(%q) = %q, want %q", raw, got, want)
		}
	}
}

func getFiled(cfg StartConfig, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", path, nil)
	req.Header.Set("Remote-User", "anna")
	rec := httptest.NewRecorder()
	Dokument(cfg).ServeHTTP(rec, req)
	return rec
}

// /dokumente/abgelegt/<mark> asks Paperless which document that file
// became: consumed, Paperless's page of it; still being read (or
// Paperless not answering, or no API), Paperless's newest documents.
func TestFiledSendsToTheDocumentOrTheNewest(t *testing.T) {
	fake := paperlessfake.New("pl")
	defer fake.Close()
	fake.Add(paperlessfake.Doc{ID: 7, Title: "Stromrechnung Oktober", OriginalFileName: "Stromrechnung Oktober-0a1b2c3d.pdf"})
	cfg := StartConfig{PaperlessPublicURL: "https://paperless.example",
		Docs: &paperless.Client{URL: fake.URL, Token: "pl", PublicURL: "https://paperless.example"}}
	newest := "https://paperless.example/documents?sort=added&reverse=1"
	if rec := getFiled(cfg, "/dokumente/abgelegt/0a1b2c3d"); rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://paperless.example/documents/7/details" {
		t.Errorf("consumed: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := getFiled(cfg, "/dokumente/abgelegt/12345678"); rec.Code != http.StatusFound || rec.Header().Get("Location") != newest {
		t.Errorf("still being read: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := getFiled(cfg, "/dokumente/abgelegt/nichtda"); rec.Code != http.StatusNotFound {
		t.Errorf("no mark: %d", rec.Code)
	}
	fake.Status = http.StatusInternalServerError
	if rec := getFiled(cfg, "/dokumente/abgelegt/0a1b2c3d"); rec.Header().Get("Location") != newest {
		t.Errorf("Paperless failing: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	// no API token, only the address: the newest
	if rec := getFiled(StartConfig{PaperlessPublicURL: "https://paperless.example"}, "/dokumente/abgelegt/0a1b2c3d"); rec.Header().Get("Location") != newest {
		t.Errorf("without the API: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	// nowhere to send it
	if rec := getFiled(StartConfig{DocumentsMail: "d@box.test"}, "/dokumente/abgelegt/0a1b2c3d"); rec.Code != http.StatusNotFound {
		t.Errorf("no address: %d", rec.Code)
	}
}
