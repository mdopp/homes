// Package ablage is a friend's own folder (owner 2026-12-28: „darf auch
// Dateien ablegen (eigener Ordner)“; homes ADR 0012): files in one flat
// folder per person below HOMES_FREUNDE_DIR, up to Platz each. The folder is
// named by the person's id, and a file is reached through os.Root only, so no
// name leads out of it.
package ablage

import (
	"cmp"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/mdopp/homes/internal/protokoll"
)

// Platz is what one friend may keep, Viele how many files.
const (
	Platz = 20 << 30
	Viele = 5000
)

var (
	ErrWeg  = protokoll.Errorf("ablage: no such file")
	ErrName = protokoll.Errorf("ablage: a name that is none")
	ErrVoll = protokoll.Errorf("ablage: the folder is full")
)

// Ablage is the friends' folders.
type Ablage struct {
	Dir   string
	Platz int64 // 0: Platz
}

// FromEnv is the folders of HOMES_FREUNDE_DIR; nil without it.
func FromEnv() *Ablage {
	d := os.Getenv("HOMES_FREUNDE_DIR")
	if d == "" {
		return nil
	}
	return &Ablage{Dir: d}
}

// Datei is one file.
type Datei struct {
	Name    string    `json:"name"`
	Groesse int64     `json:"groesse"`
	Am      time.Time `json:"am"`
}

var werRE = regexp.MustCompile(`^[0-9a-f]{16}$`) // gast.Person.ID

// teil begins a file that is still arriving.
const teil = ".teil-"

// name says whether n can be a file's: one that every phone and computer takes.
func name(n string) bool {
	return n != "" && len(n) <= 200 && !strings.HasPrefix(n, ".") && strings.TrimSpace(n) == n &&
		!strings.ContainsAny(n, `/\:*?"<>|`) && !strings.ContainsFunc(n, unicode.IsControl) && strings.ToValidUTF8(n, "") == n
}

func (a *Ablage) ordner(wer string) (*os.Root, error) {
	if !werRE.MatchString(wer) {
		return nil, ErrName
	}
	d := filepath.Join(a.Dir, wer)
	if err := os.Mkdir(d, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	return os.OpenRoot(d)
}

// Liste is what wer has, the newest first, and how much room is left.
func (a *Ablage) Liste(wer string) (ds []Datei, frei int64, err error) {
	r, err := a.ordner(wer)
	if err != nil {
		return nil, 0, err
	}
	defer r.Close()
	return a.liste(r)
}

func (a *Ablage) liste(r *os.Root) (ds []Datei, frei int64, err error) {
	es, err := fs.ReadDir(r.FS(), ".")
	if err != nil {
		return nil, 0, err
	}
	frei, ds = cmp.Or(a.Platz, Platz), []Datei{}
	for _, e := range es {
		i, err := e.Info()
		if err != nil || !i.Mode().IsRegular() {
			continue
		}
		frei -= i.Size()
		if name(i.Name()) {
			ds = append(ds, Datei{i.Name(), i.Size(), i.ModTime().UTC()})
		}
	}
	slices.SortFunc(ds, func(x, y Datei) int { return cmp.Or(y.Am.Compare(x.Am), strings.Compare(x.Name, y.Name)) })
	return ds, max(frei, 0), nil
}

// Legen puts what in holds into wer's folder as n, whole or not at all; a name
// that is taken gets a number. It says the name it has.
func (a *Ablage) Legen(wer, n string, in io.Reader) (string, error) {
	if !name(n) {
		return "", ErrName
	}
	r, err := a.ordner(wer)
	if err != nil {
		return "", err
	}
	defer r.Close()
	ds, frei, err := a.liste(r)
	if err != nil {
		return "", err
	}
	if len(ds) >= Viele {
		return "", ErrVoll
	}
	tmp := teil + time.Now().UTC().Format("20060102T150405.000000000")
	f, err := r.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	defer r.Remove(tmp) // gone already once it has its name
	da, err := io.Copy(f, io.LimitReader(in, frei+1))
	if err == nil && da > frei {
		err = ErrVoll
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return "", err
	}
	stamm, art := strings.TrimSuffix(n, filepath.Ext(n)), filepath.Ext(n)
	for i := 2; slices.ContainsFunc(ds, func(d Datei) bool { return strings.EqualFold(d.Name, n) }); i++ {
		n = stamm + " (" + strconv.Itoa(i) + ")" + art
	}
	return n, r.Rename(tmp, n)
}

// Oeffnen is wer's file n.
func (a *Ablage) Oeffnen(wer, n string) (*os.File, error) {
	r, err := a.ordner(wer)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	if !name(n) {
		return nil, ErrWeg
	}
	f, err := r.Open(n)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrWeg
	}
	return f, err
}

// Weg deletes wer's file n.
func (a *Ablage) Weg(wer, n string) error {
	r, err := a.ordner(wer)
	if err != nil {
		return err
	}
	defer r.Close()
	if !name(n) {
		return ErrWeg
	}
	if err := r.Remove(n); errors.Is(err, fs.ErrNotExist) {
		return ErrWeg
	} else if err != nil {
		return err
	}
	return nil
}
