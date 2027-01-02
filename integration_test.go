package homes

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"strings"
	"testing"
)

func TestTheExtensionIsWholeAndTheSameEveryTime(t *testing.T) {
	a, err := Integration()
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := Integration(); !bytes.Equal(a, b) {
		t.Error("two different ones of the same Homes")
	}
	z, err := gzip.NewReader(bytes.NewReader(a))
	if err != nil {
		t.Fatal(err)
	}
	da := map[string]bool{}
	for r := tar.NewReader(z); ; {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(h.Name, "custom_components/homes/") || strings.HasSuffix(h.Name, ".pyc") {
			t.Error(h.Name)
		}
		da[strings.TrimPrefix(h.Name, "custom_components/homes/")] = true
	}
	for _, f := range []string{"__init__.py", "manifest.json", "config_flow.py", "bruecke.py", "aussehen.py", "www/teil.js", "translations/de.json"} {
		if !da[f] {
			t.Error("without", f)
		}
	}
}
