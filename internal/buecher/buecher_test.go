package buecher_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/buecher/buecherfake"
)

func lege(t *testing.T, regal string, dateien map[string][]byte) {
	t.Helper()
	for name, b := range dateien {
		if err := buecherfake.Lege(regal, name, b); err != nil {
			t.Fatal(err)
		}
	}
}

// id3 is a tag of version 3 (UTF-16 texts) or 4 (UTF-8), its frames by name.
func id3(version byte, frames ...string) []byte {
	var body bytes.Buffer
	for i := 0; i < len(frames); i += 2 {
		inhalt := []byte("\x03" + frames[i+1])
		if frames[i] == "APIC" {
			inhalt = []byte("\x00image/png\x00\x03\x00" + frames[i+1])
		} else if version == 3 {
			inhalt = []byte{1, 0xFF, 0xFE}
			for _, r := range frames[i+1] {
				inhalt = binary.LittleEndian.AppendUint16(inhalt, uint16(r))
			}
		}
		body.WriteString(frames[i])
		if version == 4 {
			body.Write(ID3Zahl(len(inhalt)))
		} else {
			binary.Write(&body, binary.BigEndian, uint32(len(inhalt)))
		}
		body.Write([]byte{0, 0})
		body.Write(inhalt)
	}
	return append(append([]byte{'I', 'D', '3', version, 0, 0}, ID3Zahl(body.Len())...), body.Bytes()...)
}

func ID3Zahl(n int) []byte {
	return []byte{byte(n >> 21 & 127), byte(n >> 14 & 127), byte(n >> 7 & 127), byte(n & 127)}
}

func mit(tag, ton []byte) []byte { return append(append([]byte{}, tag...), ton...) }

func bild(t *testing.T, b, h int) string {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewGray(image.Rect(0, 0, b, h))); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func namen(b buecher.Buch) string {
	var ns []string
	for _, d := range b.Dateien {
		ns = append(ns, strings.TrimSuffix(d.Name, ".mp3"))
	}
	return strings.Join(ns, " ")
}

func nahe(a, b float64) bool { return math.Abs(a-b) < 0.5 }

func alle(t *testing.T, r *buecher.Regal) map[string]buecher.Buch {
	t.Helper()
	bs, err := r.Alle()
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]buecher.Buch{}
	for _, b := range bs {
		m[b.Ordner] = b
	}
	return m
}

// Where a book's words and its order come from: metadata.json before the
// tags before the folder; the files' own numbers before their names.
func TestWasEinBuchIst(t *testing.T) {
	regal := t.TempDir()
	ton := buecherfake.MP3(60, "")
	lege(t, regal, map[string][]byte{
		"A/Mit Worten/1.mp3": ton, "A/Mit Worten/2.mp3": ton,
		"A/Mit Worten/metadata.json": []byte(`{"title":"Der Titel","authors":["Eins","Zwei"],"chapters":[{"start":0,"title":"x"},{"start":30,"title":"y"}]}`),
		"B/Nur Namen/Teil 10.mp3":    ton, "B/Nur Namen/Teil 2.mp3": ton, "B/Nur Namen/Teil 1.mp3": ton, "B/Nur Namen/metadata.json": []byte("kein JSON"),
		"C/Reihe/007 - Der Band/b.mp3":   mit(id3(4, "TRCK", "1/2", "TIT2", "Anfang", "TALB", "Band sieben", "TPE1", "Eine Autorin"), ton),
		"C/Reihe/007 - Der Band/a.mp3":   mit(id3(3, "TRCK", "2", "TIT2", "Schluß"), ton),
		"C/Reihe/008 - Noch einer/a.mp3": mit(id3(3, "TRCK", "1"), ton), "C/Reihe/008 - Noch einer/b.mp3": mit(id3(3, "TRCK", "1"), ton),
		"D/kein Ton/a.txt": []byte("x"), "D/kaputt/a.mp3": []byte("das ist kein Ton"), ".papierkorb/x/a.mp3": ton, "lose.mp3": ton,
	})
	m := alle(t, buecher.Open(regal, t.TempDir()))
	if len(m) != 4 {
		t.Fatalf("%d books: %+v", len(m), m)
	}
	for o, want := range map[string]struct {
		titel, autor, dateien string
		kapitel               int
	}{
		"A/Mit Worten": {"Der Titel", "Eins, Zwei", "1 2", 2}, "B/Nur Namen": {"Nur Namen", "B", "Teil 1 Teil 2 Teil 10", 3},
		"C/Reihe/007 - Der Band": {"Band sieben", "Eine Autorin", "b a", 2}, "C/Reihe/008 - Noch einer": {"Noch einer", "Reihe", "a b", 2},
	} {
		b := m[o]
		if b.Titel != want.titel || b.Autor != want.autor || namen(b) != want.dateien || len(b.Kapitel) != want.kapitel || !nahe(b.Dauer, float64(60*len(b.Dateien))) || b.DazuMs == 0 {
			t.Errorf("%s: %q by %q, %s, %d chapters, %.1f s", o, b.Titel, b.Autor, namen(b), len(b.Kapitel), b.Dauer)
		}
	}
	if k := m["C/Reihe/007 - Der Band"].Kapitel[1]; k.Titel != "Schluß" || !nahe(k.Start, 60) {
		t.Errorf("a chapter: %+v", k)
	}
	if e := m["C/Reihe/007 - Der Band"].Erste(); e != "C/Reihe/007 - Der Band/b.mp3" {
		t.Errorf("Music Assistant's name: %s", e)
	}
}

// How long an MP3 plays: as it says, by its bit rate, frame by frame when
// that changes; an MP4 by its header.
func TestWieLangeEsDauert(t *testing.T) {
	rahmen := func(b2 byte, laenge int) []byte { return append([]byte{0xFF, 0xFB, b2, 0}, make([]byte, laenge-4)...) }
	fest, wechselnd := []byte{}, []byte{}
	for i := range 2000 {
		fest = append(fest, rahmen(0x90, 417)...)
		if i%2 == 0 {
			wechselnd = append(wechselnd, rahmen(0x90, 417)...)
		} else {
			wechselnd = append(wechselnd, rahmen(0xB0, 626)...) // 192 kbit/s
		}
	}
	mvhd := func(version byte) []byte {
		b := make([]byte, 116)
		binary.BigEndian.PutUint32(b, 116)
		copy(b[4:], "mvhd")
		b[8] = version
		if version == 1 {
			binary.BigEndian.PutUint32(b[28:], 1000)
			binary.BigEndian.PutUint64(b[32:], 90_000)
		} else {
			binary.BigEndian.PutUint32(b[20:], 1000)
			binary.BigEndian.PutUint32(b[24:], 90_000)
		}
		moov := append(binary.BigEndian.AppendUint32(nil, 124), "moov"...)
		return append(append([]byte("\x00\x00\x00\x20ftypM4B "+strings.Repeat("\x00", 20)), moov...), b...)
	}
	regal := t.TempDir()
	lege(t, regal, map[string][]byte{"x/fest/a.mp3": append(fest, "TAG"+strings.Repeat("x", 125)...), "x/wechselnd/a.mp3": append(wechselnd, "TAG"+strings.Repeat("x", 125)...),
		"x/gezaehlt/a.mp3": buecherfake.MP3(7200, ""), "x/m4b/a.m4b": mvhd(0), "x/m4b lang/a.m4b": mvhd(1)})
	m := alle(t, buecher.Open(regal, t.TempDir()))
	for o, want := range map[string]float64{"x/fest": 52.2, "x/wechselnd": 52.2, "x/gezaehlt": 7200, "x/m4b": 90, "x/m4b lang": 90} {
		if !nahe(m[o].Dauer, want) {
			t.Errorf("%s: %.2f s, want %.2f", o, m[o].Dauer, want)
		}
	}
}

// What was read is kept over a restart and read again only when it changed;
// a folder that is away is said, never an empty shelf.
func TestDasRegalAendertSich(t *testing.T) {
	regal, dir := t.TempDir(), t.TempDir()
	lege(t, regal, map[string][]byte{"A/Eins/1.mp3": buecherfake.MP3(60, "")})
	jetzt := time.Now()
	auf := func() *buecher.Regal {
		r := buecher.Open(regal, dir)
		r.Now = func() time.Time { return jetzt }
		return r
	}
	r := auf()
	id := alle(t, r)["A/Eins"].ID
	// the same file by name, size and time: what is kept counts
	p := filepath.Join(regal, "A/Eins/1.mp3")
	i, _ := os.Stat(p)
	os.WriteFile(p, bytes.Repeat([]byte("x"), int(i.Size())), 0o644)
	os.Chtimes(p, i.ModTime(), i.ModTime())
	if b := alle(t, auf())["A/Eins"]; b.ID != id || !nahe(b.Dauer, 60) {
		t.Errorf("after a restart: %+v", b)
	}
	lege(t, regal, map[string][]byte{"A/Eins/1.mp3": buecherfake.MP3(90, "neu"), "A/Zwei/1.mp3": buecherfake.MP3(60, "")})
	if len(alle(t, r)) != 1 {
		t.Error("looked again at once")
	}
	jetzt = jetzt.Add(time.Minute)
	if m := alle(t, r); len(m) != 2 || !nahe(m["A/Eins"].Dauer, 90) || m["A/Eins"].ID != id {
		t.Errorf("after a minute: %+v", m)
	}
	os.RemoveAll(filepath.Join(regal, "A/Zwei"))
	jetzt = jetzt.Add(time.Minute)
	if m := alle(t, r); len(m) != 1 {
		t.Errorf("a book gone: %+v", m)
	}
	os.RemoveAll(regal)
	jetzt = jetzt.Add(time.Minute)
	if _, err := r.Alle(); !errors.Is(err, buecher.ErrRegal) {
		t.Errorf("the folder away: %v", err)
	}
}

func TestDieBilder(t *testing.T) {
	regal := t.TempDir()
	ton := buecherfake.MP3(60, "")
	lege(t, regal, map[string][]byte{"A/Datei/a.mp3": ton, "A/Datei/andere.png": []byte(bild(t, 10, 10)), "A/Datei/cover.png": []byte(bild(t, 1600, 800)),
		"A/Im Ton/a.mp3": mit(id3(4, "TIT2", "x", "APIC", bild(t, 300, 200)), ton), "A/Ohne/a.mp3": ton, "A/Kein Bild/a.mp3": ton, "A/Kein Bild/cover.jpg": []byte("nichts")})
	r := buecher.Open(regal, t.TempDir())
	m := alle(t, r)
	for o, want := range map[string]image.Point{"A/Datei": {800, 400}, "A/Im Ton": {300, 200}} {
		b, err := r.Titelbild(m[o].ID)
		if c, e := jpeg.DecodeConfig(bytes.NewReader(b)); err != nil || e != nil || c.Width != want.X || c.Height != want.Y {
			t.Errorf("%s: %+v %v %v", o, c, err, e)
		}
	}
	for _, o := range []string{"A/Ohne", "A/Kein Bild"} {
		if _, err := r.Titelbild(m[o].ID); !errors.Is(err, buecher.ErrKeinBuch) {
			t.Errorf("%s: %v", o, err)
		}
	}
}

// Only a book's own audio is handed out; a link out of the folder is none.
func TestNurWasZumBuchGehoert(t *testing.T) {
	regal, draussen := t.TempDir(), t.TempDir()
	lege(t, draussen, map[string][]byte{"geheim.mp3": buecherfake.MP3(60, "geheim")})
	lege(t, regal, map[string][]byte{"A/Eins/1.mp3": buecherfake.MP3(60, "ton"), "A/Eins/metadata.json": []byte("{}")})
	if err := os.Symlink(filepath.Join(draussen, "geheim.mp3"), filepath.Join(regal, "A/Eins/2.mp3")); err != nil {
		t.Fatal(err)
	}
	r := buecher.Open(regal, t.TempDir())
	b := alle(t, r)["A/Eins"]
	if len(b.Dateien) != 1 {
		t.Fatalf("%+v", b.Dateien)
	}
	f, art, err := r.Datei(b.ID, b.Dateien[0].ID)
	if err != nil || art != "audio/mpeg" {
		t.Fatal(art, err)
	}
	defer f.Close()
	if c, _ := io.ReadAll(f); !bytes.HasSuffix(c, []byte("ton")) {
		t.Error("another file")
	}
	// swapped for a link after the look
	os.Remove(filepath.Join(regal, "A/Eins/1.mp3"))
	os.Symlink(filepath.Join(draussen, "geheim.mp3"), filepath.Join(regal, "A/Eins/1.mp3"))
	if _, _, err := r.Datei(b.ID, b.Dateien[0].ID); err == nil {
		t.Error("a file outside the folder was opened")
	}
	for _, id := range []string{"", "metadata.json", "../1.mp3"} {
		if _, _, err := r.Datei(b.ID, id); !errors.Is(err, buecher.ErrKeinBuch) {
			t.Errorf("%q: %v", id, err)
		}
	}
	if name, da, err := r.HatBuch("  eins", strings.TrimSpace); da || err != nil {
		t.Errorf("%q", name)
	}
	if name, da, _ := r.HatBuch("EINS", strings.ToLower); !da || name != "Eins" {
		t.Errorf("%q %v", name, da)
	}
}

func TestAFolderNobodyMadeIsEmptyOnlyWhereThatIsSaid(t *testing.T) {
	r := buecher.Open(filepath.Join(t.TempDir(), "hoerbuecher"), t.TempDir())
	if _, err := r.Alle(); !errors.Is(err, buecher.ErrRegal) {
		t.Errorf("a shelf that is gone says %v", err)
	}
	r.Leer = true
	if bs, err := r.Alle(); err != nil || len(bs) != 0 {
		t.Error(bs, err)
	}
	r = buecher.Open(string([]byte{'a', 0}), t.TempDir())
	r.Leer = true
	if _, err := r.Alle(); !errors.Is(err, buecher.ErrRegal) {
		t.Errorf("one that cannot be read says %v", err)
	}
}
