package protokoll

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"regexp"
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
}

// A name is quickly guessed, so its mark must not be computable: it hangs on
// a key every start makes anew, and that key is in no line.
func TestAMarkCannotBeGuessed(t *testing.T) {
	const kind = "PROTOKOLL_ZEICHEN"
	if os.Getenv(kind) != "" {
		log.SetOutput(os.Stdout)
		Printf("%s %s", "Oma", "Oma")
		os.Exit(0)
	}
	start := func() string {
		c := exec.Command(os.Args[0], "-test.run=^TestAMarkCannotBeGuessed$")
		c.Env = append(os.Environ(), kind+"=1")
		out, err := c.Output()
		m := regexp.MustCompile(`(#[0-9a-f]{8}) (#[0-9a-f]{8})`).FindStringSubmatch(string(out))
		if err != nil || m == nil || m[1] != m[2] {
			t.Fatalf("one start marks one name twice the same: %q %v", out, err)
		}
		return m[1]
	}
	a, b := start(), start()
	if a == b {
		t.Errorf("two starts mark „Oma“ the same, %s: the key is no random one", a)
	}
	plain, leer := sha256.Sum256([]byte("Oma")), hmac.New(sha256.New, nil)
	leer.Write([]byte("Oma"))
	for _, m := range []string{a, b, zeichen("Oma")} {
		if m == fmt.Sprintf("#%x", plain[:4]) || m == fmt.Sprintf("#%x", leer.Sum(nil)[:4]) {
			t.Errorf("%s is computed without a key", m)
		}
	}
	if len(schluessel) != 32 || bytes.Equal(schluessel, make([]byte, 32)) {
		t.Error("no key")
	}
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	Printf("%v %s %x", schluessel, string(schluessel), schluessel)
	for _, k := range []string{string(schluessel), fmt.Sprintf("%x", schluessel), fmt.Sprint(schluessel)} {
		if strings.Contains(buf.String(), k) {
			t.Error("the key itself is in the log")
		}
	}
}
