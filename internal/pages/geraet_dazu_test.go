package pages

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/modul"
)

// koboTest ist das Programm eines Kobo, wie es im Abbild liegt: beide Dateien des Containerfiles.
func koboTest(t *testing.T) *Programm {
	t.Helper()
	d := t.TempDir()
	var gz, ta bytes.Buffer
	g := gzip.NewWriter(&gz)
	g.Write([]byte("das Programm"))
	g.Close()
	w := tar.NewWriter(&ta)
	w.WriteHeader(&tar.Header{Typeflag: tar.TypeDir, Name: "etc/", Mode: 0o755})
	for _, n := range []string{"etc/udev/rules.d/97-homes.rules", "usr/local/homes/start", "usr/local/homes/lauf"} {
		w.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: n, Size: int64(len(n)), Mode: 0o644})
		w.Write([]byte(n))
	}
	w.Close()
	os.WriteFile(filepath.Join(d, "gz"), gz.Bytes(), 0o600)
	os.WriteFile(filepath.Join(d, "tar"), ta.Bytes(), 0o600)
	return KoboProgramm(filepath.Join(d, "gz"), filepath.Join(d, "tar"))
}

// Die Seite für den PC gibt es nur zu Hause und nur, wenn Homes ein Programm
// hat; die Datei ist gebaut wie die von kobo/bauen.sh.
func TestKoboDazu(t *testing.T) {
	h := Gast(StartConfig{PublicURL: "https://www.example.org", Programm: koboTest(t)})
	seite, datei := GastPrefix+"kobo", GastPrefix+"kobo/KoboRoot.tgz"
	rec := gastReq(t, h, "GET", seite, zuhauseIP, nil, map[string]string{"Accept-Language": "de"})
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
	mustContain(t, rec.Body.String(), "Kobo einrichten", "Kobo Touch N905C", "Noch nicht", `"teil":"310"`, datei)
	if s := rec.Body.String(); strings.Count(s, "class=geht") != 1 || strings.Count(s, "class=noch") != 3 || !strings.Contains(s, "Kindle") {
		t.Error("what works and what does not is not seen before choosing")
	}
	for _, p := range []string{seite, datei} {
		if rec := gastReq(t, h, "GET", p, draussenIP, nil, nil); rec.Code != http.StatusForbidden {
			t.Errorf("%s from outside: %d", p, rec.Code)
		}
	}
	if (&Programm{}).neue() || (*Programm)(nil).neue() {
		t.Error("a page without a program to copy")
	}
	rec = gastReq(t, h, "GET", datei, zuhauseIP, nil, nil)
	z, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	da := map[string]string{}
	for r := tar.NewReader(z); ; {
		k, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		was, _ := io.ReadAll(r)
		if k.Uid != 0 || k.Gid != 0 {
			t.Errorf("%s is not root's", k.Name)
		}
		da[k.Name] = map[int64]string{0o755: "x ", 0o644: "- "}[k.Mode] + string(was)
	}
	for name, will := range map[string]string{"./etc/": "x ", "./etc/udev/rules.d/": "x ", "./usr/local/homes/": "x ", "./etc/udev/rules.d/97-homes.rules": "- etc/udev/rules.d/97-homes.rules",
		"./usr/local/homes/start": "x usr/local/homes/start", "./usr/local/homes/kobo": "x das Programm", "./usr/local/homes/server.txt": "- https://www.example.org\n"} {
		if da[name] != will {
			t.Errorf("%s: %q, want %q", name, da[name], will)
		}
	}
}

// Gäste und Displays stehen auf einer Seite: die Antwort hat beides, und was
// für Geräte gehen, nur wenn eines eingerichtet werden kann.
func TestGaesteUndDisplays(t *testing.T) {
	_, cfg, _ := gastHaus(t)
	var err error
	if cfg.Anzeigen, err = anzeige.Open(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	cfg.Einrichtung = &einrichten.Quellen{Module: &modul.Liste{}, Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"anna"}, true }}}
	code, _, _ := cfg.Anzeigen.Anbieten("anna")
	a, _, _ := cfg.Anzeigen.Einloesen(code)
	cfg.Anzeigen.Stellen(a.ID, "Küche")
	frage := func(c StartConfig) (out gaAntwort) {
		rec := httptest.NewRecorder()
		GaesteApp(c)(rec, httptest.NewRequest("GET", "/napi/gaeste", nil), "anna")
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Code != 200 {
			t.Fatalf("%d %v", rec.Code, err)
		}
		return out
	}
	d := frage(cfg).Displays
	if d == nil || len(d.Anzeigen) != 1 || d.Anzeigen[0].Raum != "Küche" || len(d.Raeume) == 0 || d.Modelle != nil || d.PC != "" {
		t.Fatalf("%+v", d)
	}
	cfg.Programm, cfg.PublicURL = koboTest(t), "https://www.example.org"
	d = frage(cfg).Displays
	if len(d.Modelle) != 4 || !d.Modelle[0].Geht || d.Modelle[1].Satz == "" || d.PC != "https://www.example.org/gast/kobo" {
		t.Errorf("%+v %s", d.Modelle, d.PC)
	}
	cfg.Anzeigen = nil
	if frage(cfg).Displays != nil {
		t.Error("displays where there are none")
	}
}
