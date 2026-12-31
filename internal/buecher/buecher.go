// Package buecher is the household's audiobooks, read from their folder
// itself (owner 2026-12-29: Audiobookshelf goes, „wenn wir dadurch das system
// verschlanken“): a folder with audio in it is a book. Its words come from
// the metadata.json beside the files (Audiobookshelf wrote it there), else
// from the files' tags and the folders' names. The folder is only read; what
// was read of it is kept in HOMES_DATA, and read again when its files change.
package buecher

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png" // a cover may be one
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/image/draw"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// File is the shelf's name in HOMES_DATA.
const File = "buecher.json"

// ErrKeinBuch is an id that is no audiobook of the box, or no file of it.
var ErrKeinBuch = protokoll.Errorf("Dieses Hörbuch gibt es auf der Box nicht mehr.")

// ErrRegal is a folder that cannot be read now: never „there are no books“.
var ErrRegal = protokoll.Errorf("An die Hörbücher kommt Homes gerade nicht heran. Versuch es gleich noch einmal.")

// arten are the audio files a book is made of, as they are sent.
var arten = map[string]string{".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".m4b": "audio/mp4", ".mp4": "audio/mp4"}

// Buch is one audiobook: its length in seconds, its size in bytes.
type Buch struct {
	ID       string    `json:"id"`
	Titel    string    `json:"titel"`
	Autor    string    `json:"autor"`
	Dauer    float64   `json:"dauer"`
	Groesse  int64     `json:"groesse"`
	DazuMs   int64     `json:"dazu_ms"` // when it came, Unix milliseconds
	Kapitel  []Kapitel `json:"kapitel"`
	Dateien  []Datei   `json:"dateien"` // in the order they are heard
	Ordner   string    `json:"ordner"`
	Reihe    string    `json:"reihe,omitempty"` // the series it says it is of
	Band     string    `json:"band,omitempty"`  // and its place there
	Merkmal  string    `json:"merkmal"`         // of its files: another one, and the book is read anew
	Bild     string    `json:"bild"`            // the picture's file; "" none
	BildAb   int64     `json:"bild_ab"`         // where it lies in an audio file
	BildLang int64     `json:"bild_lang"`
}

// Kapitel is a chapter: where it begins, in seconds over the whole book.
type Kapitel struct {
	Start float64 `json:"start"`
	Titel string  `json:"titel"`
}

// Datei is one of a book's audio files.
type Datei struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Dauer   float64 `json:"dauer"`
	Groesse int64   `json:"groesse"`
}

// Regal is the shelf: the books' folder, and what Homes keeps of them.
type Regal struct {
	Ordner string
	Now    func() time.Time // tests; nil: time.Now
	// Leer: a folder nobody made yet is an empty shelf, not one that does not
	// answer. Home Assistant's media folder is there before any book is.
	Leer bool
	// Aussen has a series' picture by its name, ErrKeinBild where it has none; nil: nobody is asked.
	Aussen func(ctx context.Context, name string) ([]byte, error)
	// AussenCover has a book's cover the same way.
	AussenCover func(ctx context.Context, b Buch) ([]byte, error)

	ablage  string
	mu      sync.Mutex
	buecher []Buch
	gelesen time.Time
	bild    sync.Mutex           // one cover made small at a time
	spaeter map[string]time.Time // Aussen did not answer: a series' picture is asked for again then
}

// frisch is how long a look at the folder holds.
const frisch = 30 * time.Second

// Open is the shelf over ordner, its memory in dir.
func Open(ordner, dir string) *Regal {
	r := &Regal{Ordner: ordner, ablage: filepath.Join(dir, File)}
	if b, err := os.ReadFile(r.ablage); err == nil {
		json.Unmarshal(b, &r.buecher) // unreadable: read from the folder again
	}
	return r
}

// FromEnv is the shelf over HOMES_HOERBUECHER_DIR; nil without it. leer is Regal.Leer.
func FromEnv(dir string, leer bool) *Regal {
	ordner := strings.TrimSpace(os.Getenv("HOMES_HOERBUECHER_DIR"))
	if ordner == "" {
		return nil
	}
	r := Open(ordner, dir)
	r.Leer = leer
	go r.Alle() // the first look reads every file's beginning
	return r
}

func (r *Regal) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

// Alle are the books by title. The first look at a new shelf reads every
// file's beginning; later only what changed.
func (r *Regal) Alle() ([]Buch, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.gelesen.IsZero() && r.now().Sub(r.gelesen) < frisch {
		return slices.Clone(r.buecher), nil
	}
	neu, anders, err := r.lesen()
	if r.Leer && errors.Is(err, fs.ErrNotExist) {
		neu, anders, err = nil, len(r.buecher) > 0, nil
	}
	if err != nil {
		protokoll.Printf("homes: buecher: %v", err)
		return nil, ErrRegal
	}
	r.buecher, r.gelesen = neu, r.now()
	if anders {
		rs, in := Reihen(neu), 0
		for _, x := range rs {
			in += len(x.Buecher)
		}
		protokoll.Printf("homes: buecher: %d books, %d of them in %d series", len(neu), in, len(rs))
		if err := jsonfile.Save(r.ablage, neu); err != nil {
			protokoll.Printf("homes: buecher: keeping the shelf: %v", err)
		}
	}
	return slices.Clone(neu), nil
}

// lesen looks through the folders; anders: something is not as it was kept.
func (r *Regal) lesen() (bs []Buch, anders bool, err error) {
	root, err := os.OpenRoot(r.Ordner)
	if err != nil {
		return nil, false, err
	}
	defer root.Close()
	alt := map[string]Buch{}
	for _, b := range r.buecher {
		alt[b.Ordner] = b
	}
	ordner := map[string][]fs.FileInfo{}
	err = fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == "." {
				return err
			}
			protokoll.Printf("homes: buecher: a folder cannot be read: %v", errors.Unwrap(err))
			return nil // the others can
		}
		if p != "." && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || path.Dir(p) == "." { // a file beside the folders is no book
			return nil
		}
		if i, err := d.Info(); err == nil {
			ordner[path.Dir(p)] = append(ordner[path.Dir(p)], i)
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	for o, dateien := range ordner {
		if !slices.ContainsFunc(dateien, istTon) {
			continue
		}
		m := merkmal(dateien)
		b, da := alt[o]
		if !da || b.Merkmal != m {
			b, anders = liesBuch(root, o, dateien), true
			b.Merkmal = m
		}
		if b.Dauer > 0 {
			bs = append(bs, b)
		} else if !da {
			protokoll.Printf("homes: buecher: a folder's audio has no length Homes can read")
		}
	}
	slices.SortFunc(bs, func(a, b Buch) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Titel), strings.ToLower(b.Titel)), cmp.Compare(a.Ordner, b.Ordner))
	})
	return bs, anders || len(bs) != len(alt), nil
}

func endung(name string) string { return strings.ToLower(path.Ext(name)) }

func istTon(i fs.FileInfo) bool { return arten[endung(i.Name())] != "" }

// kennung is a name's short id: nothing of the name is in an address.
func kennung(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:8])
}

func merkmal(dateien []fs.FileInfo) string {
	var sb strings.Builder
	sb.WriteString("2\n")       // what Homes reads of a book: another number, and every book is read anew
	for _, i := range dateien { // WalkDir gives them in one order
		sb.WriteString(i.Name() + "\x00" + i.ModTime().UTC().Format(time.RFC3339Nano) + "\x00" + strconv.FormatInt(i.Size(), 10) + "\n")
	}
	return kennung(sb.String())
}

// absWorte is what of Audiobookshelf's metadata.json Homes takes.
type absWorte struct {
	Title    string   `json:"title"`
	Authors  []string `json:"authors"`
	Series   []string `json:"series"`
	Chapters []struct {
		Start float64 `json:"start"`
		Title string  `json:"title"`
	} `json:"chapters"`
}

// liesBuch reads the folder o as a book.
func liesBuch(root *os.Root, o string, dateien []fs.FileInfo) Buch {
	b := Buch{ID: kennung(o), Ordner: o}
	type stueck struct {
		Datei
		tonInfo
	}
	var ss []stueck
	for _, i := range dateien {
		if !istTon(i) {
			if e := endung(i.Name()); (e == ".jpg" || e == ".jpeg" || e == ".png") && (b.Bild == "" || strings.HasPrefix(strings.ToLower(i.Name()), "cover")) {
				b.Bild = i.Name()
			}
			continue
		}
		f, err := root.Open(path.Join(o, i.Name()))
		if err != nil {
			protokoll.Printf("homes: buecher: a file cannot be read: %v", errors.Unwrap(err))
			continue
		}
		t := liesTon(f, i.Size(), endung(i.Name()))
		f.Close()
		if t.Dauer <= 0 {
			continue
		}
		ss = append(ss, stueck{Datei{ID: kennung(i.Name()), Name: i.Name(), Dauer: t.Dauer, Groesse: i.Size()}, t})
		if am := i.ModTime().UnixMilli(); b.DazuMs == 0 || am < b.DazuMs {
			b.DazuMs = am
		}
	}
	if len(ss) == 0 {
		return b
	}
	slices.SortFunc(ss, func(x, y stueck) int { return nachZahlen(x.Name, y.Name) })
	plaetze := map[[2]int]bool{}
	for _, s := range ss {
		if s.Stueck > 0 {
			plaetze[[2]int{s.CD, s.Stueck}] = true
		}
	}
	if len(plaetze) == len(ss) { // every file says its own place
		slices.SortStableFunc(ss, func(x, y stueck) int { return cmp.Or(cmp.Compare(x.CD, y.CD), cmp.Compare(x.Stueck, y.Stueck)) })
	}
	for _, s := range ss {
		b.Kapitel = append(b.Kapitel, Kapitel{b.Dauer, cmp.Or(s.Titel, strings.TrimSuffix(s.Name, path.Ext(s.Name)))})
		b.Dateien = append(b.Dateien, s.Datei)
		b.Dauer += s.Datei.Dauer
		b.Groesse += s.Groesse
		if b.Bild == "" && s.bildLaenge > 0 {
			b.Bild, b.BildAb, b.BildLang = s.Name, s.bildAb, s.bildLaenge
		}
	}
	if len(b.Kapitel) == 1 {
		b.Kapitel = nil
	}
	b.worte(root, ss[0].Album, ss[0].Von)
	return b
}

var bandRE = regexp.MustCompile(`^\d{1,4}\s*-\s*`) // "012 - " of a series

// worte gives the book its title, author and chapters.
func (b *Buch) worte(root *os.Root, album, von string) {
	var w absWorte
	if f, err := root.Open(path.Join(b.Ordner, "metadata.json")); err == nil {
		err = json.NewDecoder(io.LimitReader(f, 4<<20)).Decode(&w)
		f.Close()
		if err != nil {
			protokoll.Printf("homes: buecher: a metadata.json is none: %v", err)
		}
	}
	oben := path.Dir(b.Ordner)
	if oben == "." {
		oben = ""
	}
	b.Titel = cmp.Or(strings.TrimSpace(w.Title), album, bandRE.ReplaceAllString(path.Base(b.Ordner), ""), path.Base(b.Ordner))
	b.Autor = cmp.Or(strings.Join(w.Authors, ", "), von, path.Base(oben))
	if b.Autor == "." {
		b.Autor = ""
	}
	b.reihe(w.Series)
	if len(w.Chapters) > 1 {
		b.Kapitel = nil
		for _, k := range w.Chapters {
			b.Kapitel = append(b.Kapitel, Kapitel{k.Start, k.Title})
		}
	}
}

var zahlRE = regexp.MustCompile(`\d+|\D+`)

// nachZahlen compares names with their numbers as numbers: 2 before 10.
func nachZahlen(a, b string) int {
	x, y := zahlRE.FindAllString(strings.ToLower(a), -1), zahlRE.FindAllString(strings.ToLower(b), -1)
	for i := range min(len(x), len(y)) {
		p, q := x[i], y[i]
		if p[0] >= '0' && p[0] <= '9' && q[0] >= '0' && q[0] <= '9' {
			p, q = strings.TrimLeft(p, "0"), strings.TrimLeft(q, "0")
			if c := cmp.Compare(len(p), len(q)); c != 0 {
				return c
			}
		}
		if c := cmp.Compare(p, q); c != 0 {
			return c
		}
	}
	return cmp.Or(cmp.Compare(len(x), len(y)), cmp.Compare(a, b))
}

// Eines is one book; ErrKeinBuch for any other id.
func (r *Regal) Eines(id string) (Buch, error) {
	bs, err := r.Alle()
	if err != nil {
		return Buch{}, err
	}
	if i := slices.IndexFunc(bs, func(b Buch) bool { return b.ID == id }); i >= 0 {
		return bs[i], nil
	}
	return Buch{}, ErrKeinBuch
}

// Erste is the path of the book's first file in the folder: Music
// Assistant's name for the whole book.
func (b Buch) Erste() string { return path.Join(b.Ordner, b.Dateien[0].Name) }

// Datei opens an audio file of a book, and says its kind. The caller closes it.
func (r *Regal) Datei(buch, datei string) (*os.File, string, error) {
	b, err := r.Eines(buch)
	if err != nil {
		return nil, "", err
	}
	i := slices.IndexFunc(b.Dateien, func(d Datei) bool { return d.ID == datei })
	if i < 0 {
		return nil, "", ErrKeinBuch
	}
	f, err := r.oeffnen(b, b.Dateien[i].Name)
	return f, arten[endung(b.Dateien[i].Name)], err
}

func (r *Regal) oeffnen(b Buch, name string) (*os.File, error) {
	f, err := os.OpenInRoot(r.Ordner, path.Join(b.Ordner, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrKeinBuch
	}
	return f, err
}

const (
	bildBreite   = 800
	hoechstBild  = 24 << 20
	hoechstPixel = 50 << 20
)

// Titelbild is a book's cover as a JPEG, at most 800 wide; ErrKeinBild
// without one.
func (r *Regal) Titelbild(buch string) ([]byte, error) {
	b, err := r.Eines(buch)
	if err != nil {
		return nil, err
	}
	if b.Bild == "" {
		raw, _ := os.ReadFile(r.bildDatei("buch", b.ID)) // what BilderHolen found
		if len(raw) == 0 {
			return nil, ErrKeinBild
		}
		return bildKlein(raw)
	}
	f, err := r.oeffnen(b, b.Bild)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r.bild.Lock()
	defer r.bild.Unlock()
	var raw []byte
	if b.BildLang > 0 {
		raw, _ = io.ReadAll(io.NewSectionReader(f, b.BildAb, min(b.BildLang, hoechstBild)))
		raw = bildAus(raw)
	} else {
		raw, _ = io.ReadAll(io.LimitReader(f, hoechstBild))
	}
	return bildKlein(raw)
}

func bildKlein(raw []byte) ([]byte, error) {
	c, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || c.Width < 1 || c.Height < 1 || c.Width > hoechstPixel/c.Height {
		return nil, ErrKeinBild
	}
	m, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, ErrKeinBild
	}
	if c.Width > bildBreite {
		klein := image.NewRGBA(image.Rect(0, 0, bildBreite, max(1, c.Height*bildBreite/c.Width)))
		draw.ApproxBiLinear.Scale(klein, klein.Bounds(), m, m.Bounds(), draw.Src, nil)
		m = klein
	}
	var out bytes.Buffer
	err = jpeg.Encode(&out, m, &jpeg.Options{Quality: 85})
	return out.Bytes(), err
}

// HatBuch is the title of a book of the shelf that is the one asked for
// (compared plain), if there is one.
func (r *Regal) HatBuch(title string, plain func(string) string) (string, bool, error) {
	bs, err := r.Alle()
	for _, b := range bs {
		if plain(b.Titel) == plain(title) {
			return b.Titel, true, nil
		}
	}
	return "", false, err
}
