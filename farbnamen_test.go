package homes

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/mdopp/gestaltung"
)

// A page that names a colour or size the shared design does not have gets
// none, and nobody is told: every var(--…) is the design's or this program's.
func TestEveryDesignNameExists(t *testing.T) {
	setzt, nutzt := regexp.MustCompile(`(--[a-z][a-z0-9-]*)["']?\s*[:,]`), regexp.MustCompile(`var\((--[a-z0-9-]+)[^)]*\)`)
	gibt, wo := map[string]bool{}, map[string]string{}
	merke := func(s string) {
		for _, m := range setzt.FindAllStringSubmatch(nutzt.ReplaceAllString(s, ""), -1) {
			gibt[m[1]] = true
		}
	}
	merke(gestaltung.CSS)
	err := fs.WalkDir(os.DirFS("internal"), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		b, err := os.ReadFile("internal/" + p)
		merke(string(b))
		for _, m := range nutzt.FindAllStringSubmatch(string(b), -1) {
			wo[m[1]] = p
		}
		return err
	})
	if err != nil || len(wo) < 10 {
		t.Fatal("read:", err, len(wo))
	}
	for name, p := range wo {
		if !gibt[name] {
			t.Errorf("%s uses %s, which nobody defines", p, name)
		}
	}
}
