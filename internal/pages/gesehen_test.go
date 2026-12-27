package pages

import (
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abs"
	"github.com/mdopp/homes/internal/abs/absfake"
	"github.com/mdopp/homes/internal/gesehen"
)

// owner 2026-12-25: Hören has the person's own books from Audiobookshelf and
// how far; what was watched is the app's „Sehen“ and never here.
func TestHoerenZuletztGehoert(t *testing.T) {
	now := startNow(t)
	books := absfake.New("k")
	defer books.Close()
	books.Hoert("anna", "Krabat", 0.4, false, now.Add(-time.Hour))
	books.Hoert("anna", "Momo", 1, true, now.Add(-48*time.Hour))
	cfg := StartConfig{Gesehen: &gesehen.Service{Buecher: &abs.Client{URL: books.URL, Token: "k"}}, Loc: berlin(t), Now: func() time.Time { return now }, Module: modulListe(t, "gesehen")}
	_, body, _ := familyPage(t, HoerenSehen, cfg, "GET", HoerenSehenPath, "family")
	mustContain(t, body, "<h1>Hören</h1>", "Krabat <span class=k>Hörbuch · 40 % · heute", "Momo <span class=k>Hörbuch · zu Ende gehört · ")
	before(t, body, "Krabat", "Momo")
	_, body, _ = familyPageAs(t, HoerenSehen, cfg, "GET", HoerenSehenPath, "ben", "family,admins")
	mustContain(t, body, gesehen.SagtABSNoUser)
	mustNotContain(t, body, "Krabat")
}
