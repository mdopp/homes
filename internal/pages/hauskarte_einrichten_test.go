package pages

import (
	"log"
	"os"
	"strings"
	"sync"
	"testing"
)

// logZeilen catches Homes' log for the test; each call is what it said since the last.
func logZeilen(t *testing.T) func() string {
	var mu sync.Mutex
	var b strings.Builder
	log.SetOutput(schreiber(func(p []byte) { mu.Lock(); b.Write(p); mu.Unlock() }))
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		s := b.String()
		b.Reset()
		return s
	}
}

type schreiber func([]byte)

func (f schreiber) Write(p []byte) (int, error) { f(p); return len(p), nil }

// A room's sheet (owner 2026-12-21: its photos and furniture are set up in
// the Rundgang): an admin's — the owner's, another admin's — ends in „Im
// Haus einrichten“, the Rundgang's tab Räume at that room; another person's
// has none, and none has Homes' photos, „Foto machen“ or „Möbel erkennen“;
// without the apps' address no one's.
func TestRaumBlattImHaus(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	link := `<p class=im-haus><a class=knopf href="https://apps.box.test/rundgang/?einrichten=raeume&amp;raum=flur">Im Haus einrichten</a></p>`
	for _, v := range []struct {
		user, groups string
		sieht        bool
	}{{"mdopp", "family,admins", true}, {"ben", "admins", true}, {"anna", "family", false}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&raum=flur", v.user, v.groups)
		mustContain(t, body, `<div popover id="raum-flur" class=blatt data-offen>`)
		mustNotContain(t, body, "raum-fotos", "Foto machen", "Möbel erkennen", "type=file", "/hauskarte/foto")
		if v.sieht {
			mustContain(t, body, link)
			before(t, body, `<div popover id="raum-flur"`, link)
			before(t, body, link, `<div popover id="raum-kueche"`)
		} else {
			mustNotContain(t, body, "class=im-haus", "einrichten=")
		}
	}
	cfg.AppsURL = ""
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&raum=flur", "mdopp", "family,admins")
	mustNotContain(t, body, "class=im-haus", "einrichten=")
}
