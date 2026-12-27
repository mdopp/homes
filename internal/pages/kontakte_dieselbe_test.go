package pages

import (
	"fmt"
	"image/color"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/immich"
	"github.com/mdopp/homes/internal/immich/immichfake"
)

// dieselbeConfig: anna's key; Immich has six named persons, Anna (40
// photos) the first, each with three unnamed faces near it (u0 closest to
// Anna, 1 photo): 18 pairs; the hourly run done. The household has Xaver,
// whom Immich does not know, and karten.
func dieselbeConfig(t *testing.T, karten ...string) (StartConfig, *immichfake.Server) {
	t.Helper()
	_, c := addressBook(t, append([]string{"x|Xaver||"}, karten...)...)
	fake := immichfake.New("key")
	t.Cleanup(fake.Close)
	for i, name := range []string{"Anna", "Ben", "Carla", "Dora", "Emil", "Frida"} {
		id := "p-" + strings.ToLower(name)
		fake.Person(id, name, "1", false, faceJPEG(t, color.RGBA{200, uint8(30 * i), 40, 255}))
		fake.Lage(id, 40-i, float64(100*i), 0, false)
		for j := range 3 {
			u := fmt.Sprint("u", 3*i+j)
			fake.Person(u, "", "1", false, faceJPEG(t, color.RGBA{40, uint8(10 * j), 40, 255}))
			fake.Lage(u, 3*i+j+1, float64(100*i+j+1), 0, false)
		}
	}
	g := &gesichter.Gesichter{Immich: &immich.Client{URL: fake.URL, Key: "key"}, Kontakte: c, Web: "https://photos.box.test", Dir: t.TempDir()}
	g.Auffrischen(t.Context())
	g.Vorschlagen(t.Context())
	return StartConfig{Contacts: c, Gesichter: g}, fake
}

// antworteBei posts an answer as user from Homes' own page to h at pfad.
func antworteBei(h http.Handler, pfad, user string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", pfad, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Remote-User", user)
	req.Header.Set("Remote-Email", user+"@box.test")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
