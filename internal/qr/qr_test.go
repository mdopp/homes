package qr

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

// golden is one case of testdata/python-qrcode.txt: another encoder's
// modules for the same text, version and mask.
type golden struct {
	text          string
	version, mask int
	rows          []string
}

func readGolden(t *testing.T) []golden {
	f, err := os.Open("testdata/python-qrcode.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []golden
	s := bufio.NewScanner(f)
	s.Buffer(nil, 1<<20)
	for s.Scan() {
		line := s.Text()
		switch {
		case strings.HasPrefix(line, "#") || line == "":
		case strings.Contains(line, "\t"):
			p := strings.Split(line, "\t")
			v, _ := strconv.Atoi(p[1])
			m, _ := strconv.Atoi(p[2])
			out = append(out, golden{text: p[0], version: v, mask: m})
		default:
			out[len(out)-1].rows = append(out[len(out)-1].rows, line)
		}
	}
	return out
}

func rows(c *Code) []string {
	var out []string
	for y := range c.Size {
		var b strings.Builder
		for x := range c.Size {
			b.WriteString(map[bool]string{true: "1", false: "0"}[c.modul[y][x]])
		}
		out = append(out, b.String())
	}
	return out
}

// Neu draws what an independent encoder draws, module for module: the
// smallest version, level M, its format and (from 7) version information,
// a version-10 symbol's 16-bit count, and the mask of the lowest penalty.
func TestNeuIsWhatAnotherEncoderDraws(t *testing.T) {
	gs := readGolden(t)
	if len(gs) != 3 {
		t.Fatalf("%d golden cases, want 3", len(gs))
	}
	for _, g := range gs {
		c, err := Neu(g.text)
		if err != nil {
			t.Fatal(err)
		}
		if c.version != g.version || c.Size != 4*g.version+17 {
			t.Errorf("%d bytes: version %d, size %d; want version %d", len(g.text), c.version, c.Size, g.version)
			continue
		}
		got := rows(c)
		for y := range got {
			if got[y] != g.rows[y] {
				t.Errorf("%d bytes, version %d: row %d\n got %s\nwant %s", len(g.text), g.version, y, got[y], g.rows[y])
				break
			}
		}
	}
}

// What version 10 at level M cannot hold is refused, the edge held.
func TestNeuRefusesWhatDoesNotFit(t *testing.T) {
	if _, err := Neu(strings.Repeat("y", 213)); err != nil {
		t.Fatalf("213 bytes fit version 10: %v", err)
	}
	if _, err := Neu(strings.Repeat("y", 214)); err != ErrZuLang {
		t.Fatalf("214 bytes: %v, want ErrZuLang", err)
	}
	c, err := Neu("")
	if err != nil || c.version != 1 {
		t.Fatalf("nothing is version 1: %v %v", c, err)
	}
}

// The SVG is black on white with four modules of quiet zone, its label
// escaped, and one run per row segment: a module there is dark, one beside it light.
func TestSVG(t *testing.T) {
	c, err := Neu("https://www.dopp.cloud/gast/abc")
	if err != nil {
		t.Fatal(err)
	}
	svg := c.SVG(`Code "für" <Oma>`)
	n := strconv.Itoa(c.Size + 8)
	for _, want := range []string{`viewBox="0 0 ` + n + " " + n + `"`, `fill="#fff"`, `fill="#000"`, `aria-label="Code &quot;für&quot; &lt;Oma&gt;"`, "M4 4h7v1h-7z"} {
		if !strings.Contains(svg, want) {
			t.Errorf("no %s in\n%s", want, svg)
		}
	}
	if strings.Contains(svg, "<Oma>") {
		t.Error("the label is not escaped")
	}
}
