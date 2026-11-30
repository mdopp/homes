package qr

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// testdata/qrcode.json is python-qrcode 8's codes for the same texts (byte
// mode, level M), each mask and the one it chose (mask -1), made apart from
// this package: QRCode(error_correction=M, border=0, mask_pattern=m) with
// QRData(text.encode(), MODE_8BIT_BYTE), make(fit=True). Its choice of mask
// is compared for the download address alone: its penalty count is not the
// standard's in every detail, and any mask makes a valid code.
type referenz struct {
	Text    string   `json:"text"`
	Mask    int      `json:"mask"`
	Version int      `json:"version"`
	Rows    []string `json:"rows"`
}

func TestTheCodesArePythonQrcodesModuleForModule(t *testing.T) {
	b, err := os.ReadFile("testdata/qrcode.json")
	if err != nil {
		t.Fatal(err)
	}
	var refs []referenz
	if err := json.Unmarshal(b, &refs); err != nil {
		t.Fatal(err)
	}
	versions := map[int]bool{}
	for _, r := range refs {
		if r.Mask < 0 && r.Text != refs[0].Text {
			continue
		}
		c, err := encode([]byte(r.Text), r.Mask)
		if err != nil {
			t.Fatalf("%q: %v", r.Text, err)
		}
		if c.Size != 17+4*r.Version || c.Size != len(r.Rows) {
			t.Fatalf("%q mask %d: size %d, python-qrcode's version %d", r.Text, r.Mask, c.Size, r.Version)
		}
		versions[r.Version] = true
		for y, row := range r.Rows {
			var got strings.Builder
			for x := 0; x < c.Size; x++ {
				got.WriteByte("01"[map[bool]int{true: 1}[c.Dark(x, y)]])
			}
			if got.String() != row {
				t.Fatalf("%q mask %d, row %d:\n got %s\nwant %s", r.Text, r.Mask, y, got.String(), row)
			}
		}
	}
	if len(versions) < 4 {
		t.Errorf("too few versions compared: %v", versions)
	}
}

func TestTooMuchOrNothingIsRefused(t *testing.T) {
	if _, err := Encode(""); err == nil {
		t.Error("nothing encoded")
	}
	if _, err := Encode(strings.Repeat("x", 214)); err == nil {
		t.Error("214 bytes in a version 10 code")
	}
	if c, err := Encode(strings.Repeat("x", 213)); err != nil || c.Size != 57 {
		t.Errorf("213 bytes: %v", err)
	}
}

// The SVG is black on white with the quiet zone, the label escaped.
func TestSVG(t *testing.T) {
	c, _ := Encode("HOMES")
	svg := c.SVG(`App "laden"`)
	for _, want := range []string{`viewBox="0 0 29 29"`, `fill="#fff"`, `fill="#000"`, `aria-label="App &quot;laden&quot;"`, "M4 4h1v1h-1z"} {
		if !strings.Contains(svg, want) {
			t.Errorf("no %s in %s", want, svg[:120])
		}
	}
}
