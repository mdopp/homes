package protokoll

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type status struct {
	Status int
	Sagt   string
}

func (s *status) Error() string { return fmt.Sprintf("HTTP %d: %s", s.Status, s.Sagt) }

// What the log shows and what it does not; the person still reads all of it.
func TestTheRule(t *testing.T) {
	Schluessel("test")
	var b bytes.Buffer
	log.SetOutput(&b)
	log.SetFlags(0)
	t.Cleanup(func() { log.SetOutput(os.Stderr); log.SetFlags(log.LstdFlags) })
	_, offen := os.Open("/notizen/Lasagne.md")
	_, netz := http.Get("http://127.0.0.1:1/suche?q=Lasagne")
	_, fremd := http.Get("http://lasagne.invalid/Lasagne")
	var js struct{ A int }
	jsonErr := json.Unmarshal([]byte(`{"Lasagne"`), &js)
	eigen := Errorf("Notizen: „%s“ gibt es schon: %w", "Lasagne", fs.ErrExist)
	m := zeichen("Lasagne")
	type name string
	for _, c := range []struct {
		format string
		args   []any
		want   string
	}{
		{"note %q by %s, %d bytes, %v, %.1f s", []any{"Lasagne", name("Lasagne"), 12, true, 1.5}, `note "` + m + `" by ` + m + `, 12 bytes, true, 1.5 s`},
		{"%s after %v", []any{Wort("merken"), 3 * time.Second}, "merken after 3s"},
		{"%v %v %v %s", []any{[]string{"Lasagne"}, map[string]int{"Lasagne": 1}, struct{ N string }{"Lasagne"}, ""}, "([]string) (map[string]int) (struct { N string }) –"},
		{"%v", []any{offen}, "open: no such file or directory"},
		{"%v", []any{netz}, "Get 127.0.0.1:1: dial tcp: connect: connection refused"},
		{"%v", []any{jsonErr}, "no JSON at byte 10"},
		{"%v", []any{eigen}, "Notizen: „" + m + "“ gibt es schon: file already exists"},
		{"%v", []any{Errorf("merken: %w", eigen)}, "merken: Notizen: „" + m + "“ gibt es schon: file already exists"},
		{"%v", []any{errors.Join(context.DeadlineExceeded, offen)}, "context deadline exceeded; open: no such file or directory"},
		{"%v", []any{&status{503, "Lasagne"}}, "*protokoll.status Status 503 " + zeichen("HTTP 503: Lasagne")},
		{"%v", []any{fmt.Errorf("Lasagne: %w", offen)}, "*fmt.wrapError: open: no such file or directory"},
		{"%v", []any{errors.New("Lasagne")}, "*errors.errorString " + m},
		{"%v", []any{error(nil)}, "<nil>"},
	} {
		b.Reset()
		Printf(c.format, c.args...)
		if got := strings.TrimSuffix(b.String(), "\n"); got != c.want {
			t.Errorf("%s\n got %s\nwant %s", c.format, got, c.want)
		}
	}
	if b.Reset(); fremd != nil {
		if Printf("%v", fremd); strings.Contains(strings.ToLower(b.String()), "lasagne") || !strings.HasPrefix(b.String(), "Get: dial tcp: the name") {
			t.Errorf("a page's address: %s", b.String())
		}
	}
	if eigen.Error() != "Notizen: „Lasagne“ gibt es schon: file already exists" || !errors.Is(eigen, fs.ErrExist) {
		t.Errorf("the person's words: %v", eigen)
	}
	var s *status
	if !errors.As(Errorf("ha: %w", &status{503, "x"}), &s) || s.Status != 503 {
		t.Error("an error inside is not found any more")
	}
	Schluessel("anders")
	anders := zeichen("Lasagne")
	Schluessel("test")
	if anders == m || zeichen("Lasagne") != m {
		t.Error("the mark hangs on the key, and is the same with the same key")
	}
}
