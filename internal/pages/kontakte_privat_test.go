package pages

import (
	"image/color"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/immich"
	"github.com/mdopp/homes/internal/immich/immichfake"
)

// Owner 2026-11-06: Immich's people are no longer offered as contacts;
// every contact gets an Immich person instead (gesichter.Abgleichen), and
// the key's owner reaches each of their own Handy-Kontakte's photos.

// privatConfig: Immich with the key of anna's account (anna@box.test),
// Oma Erna with her face; the household's book; anna's own Handy-Kontakte
// Carla and Oma Erna, ben's his own; the hourly run done once.
func privatConfig(t *testing.T) (StartConfig, *immichfake.Server) {
	t.Helper()
	dav, c := addressBook(t, "oma|Oma Erna|0170 1234567|erna@example.org", "x|Xaver||")
	dav.AddPrincipal("anna")
	dav.AddPrincipal("ben")
	dav.AddAddressBook("/anna/handy-kontakte/", "Handy-Kontakte")
	dav.Put("/anna/handy-kontakte/c.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:c\r\nFN:Carla Berg\r\nTEL:0711 2\r\nEND:VCARD\r\n")
	dav.Put("/anna/handy-kontakte/o.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:o\r\nFN:Oma Erna\r\nEND:VCARD\r\n")
	dav.AddAddressBook("/ben/handy-kontakte/", "Handy-Kontakte")
	dav.Put("/ben/handy-kontakte/e.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:e\r\nFN:Emil Geheim\r\nEND:VCARD\r\n")
	fake := immichfake.New("key")
	t.Cleanup(fake.Close)
	fake.Person("p-oma", "Oma Erna", "1", false, faceJPEG(t, color.RGBA{200, 40, 40, 255}))
	g := &gesichter.Gesichter{Immich: &immich.Client{URL: fake.URL, Key: "key"}, Kontakte: c, Web: "https://photos.box.test", Dir: t.TempDir()}
	cfg := StartConfig{Contacts: c, Gesichter: g}
	if err := g.Auffrischen(t.Context()); err != nil {
		t.Fatal(err)
	}
	return cfg, fake
}

// as asks a page as a person with an e-mail.
func as(page func(StartConfig) http.HandlerFunc, cfg StartConfig, target, user, email string) *httptest.ResponseRecorder {
	return asIn(page, cfg, target, user, email, "family")
}

// asAdmin asks a page as an admin who is not the Immich key's owner: an
// owner-only page is not theirs either (one test per viewer: owner, other
// person, admin).
func asAdmin(page func(StartConfig) http.HandlerFunc, cfg StartConfig, target string) *httptest.ResponseRecorder {
	return asIn(page, cfg, target, "carla", "carla@box.test", "family,admins")
}

func asIn(page func(StartConfig) http.HandlerFunc, cfg StartConfig, target, user, email, groups string) *httptest.ResponseRecorder {
	req := httptest.NewRequest("GET", target, nil)
	req.Header.Set("Remote-User", user)
	req.Header.Set("Remote-Email", email)
	req.Header.Set("Remote-Groups", groups)
	rec := httptest.NewRecorder()
	page(cfg).ServeHTTP(rec, req)
	return rec
}
