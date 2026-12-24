package musik

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/papierkorb"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Eingang is the music's inbox as the Musik page and the app show it: what is
// being sorted in, what beets kept back, and what a person may do with that.
type Eingang struct {
	Dir  string
	Laib *laib.Client     // whose status of beets says who uploaded what; nil: nothing of it
	Korb *papierkorb.Korb // where a deleted upload waits 30 days (haus#174); nil: gone at once
	Loc  *time.Location   // nil: the box's
	Now  func() time.Time // nil: time.Now
}

func (e *Eingang) clock() (time.Time, *time.Location) {
	now, loc := time.Now(), time.Local
	if e.Loc != nil {
		loc = e.Loc
	}
	if e.Now != nil {
		now = e.Now()
	}
	return now.In(loc), loc
}

// Where a file stands (Zeile.Stand).
const (
	Wartet = "wartet" // being sorted in, or about to
	Nicht  = "nicht"  // beets kept it back
	Fertig = "fertig" // in the music, within the last week
)

// Zeile is one file: where it stands, in the client's language. One kept
// back is named by Lauf and Name for Nochmal and Loeschen.
type Zeile struct {
	Stand    string `json:"stand"`
	Name     string `json:"name"`
	Text     string `json:"text"`
	Lauf     string `json:"lauf,omitempty"`
	Loeschen bool   `json:"loeschen,omitempty"` // this person may delete it
}

// Link is a way on from the music: the records, the wish list, Discogs.
type Link struct {
	Art   string `json:"art"`
	Titel string `json:"titel"`
	Text  string `json:"text,omitempty"` // what it brings
	Pfad  string `json:"pfad"`           // Homes' page
}

// beetsStand is what laib's status of beets says of the uploads sorted in (laib
// templates/beets README: letzte, the last 20, newest first).
type beetsStand struct {
	Letzte []struct {
		At      time.Time `json:"at"`
		Eingang string    `json:"eingang"`
		Titel   int       `json:"titel"`
		Alben   int       `json:"alben"`
		Von     string    `json:"von"`    // the uploader Homes named in its sidecar; "" without one
		Ordner  string    `json:"ordner"` // _nicht-importiert/<run> where what was kept back went
		Nicht   []struct {
			Datei string `json:"datei"` // relative to Ordner
		} `json:"nicht_importiert"`
	} `json:"letzte"`
}

// lesen is beets' own status from laib (nothing when laib does not say) and what it kept
// back. frisch asks laib now: who uploaded a file decides who may delete it.
func (e *Eingang) lesen(ctx context.Context, frisch bool) (st beetsStand, kept []Liegt) {
	if e.Laib != nil {
		lesen := e.Laib.Eigenes
		if frisch {
			lesen = e.Laib.EigenesFrisch
		}
		if own, err := lesen(ctx, "beets"); err != nil {
			protokoll.Printf("homes: musik: laib status beets: %v", err)
		} else if len(own) > 0 {
			json.Unmarshal(own, &st)
		}
	}
	kept = e.Zurueckgelegt()
	von := map[string]string{} // <run>/<upload> → who uploaded it, as beets' status names them
	for _, u := range st.Letzte {
		for _, n := range u.Nicht {
			top, _, _ := strings.Cut(n.Datei, "/")
			von[u.Ordner+"/"+top] = u.Von
		}
	}
	for i, k := range kept {
		kept[i].von = von[keptBack+"/"+k.Lauf+"/"+k.Name]
	}
	return st, kept
}

// InArbeit are the uploads at the inbox's top or in .in-arbeit/, not taken yet.
func (e *Eingang) InArbeit() (out []os.FileInfo) {
	for _, dir := range []string{"", ".in-arbeit/"} {
		es, _ := os.ReadDir(e.Dir + "/" + dir)
		for _, d := range es {
			if fi, err := d.Info(); err == nil && !strings.HasPrefix(d.Name(), ".") && d.Name() != keptBack {
				out = append(out, fi)
			}
		}
	}
	return out
}

// Zeilen are the files for person: being sorted in (it says when it takes long), not sorted
// in with when, from whom and why (owner 2026-11-05), and the last week's done.
func (e *Eingang) Zeilen(ctx context.Context, t texte.Sprache, person string, admin bool) []Zeile {
	st, kept := e.lesen(ctx, false)
	now, loc := e.clock()
	out := []Zeile{}
	for _, fi := range e.InArbeit() {
		text := t.T(texte.MusikWirdEinsortiert)
		if now.Sub(fi.ModTime()) > 10*time.Minute {
			text += " " + t.T(texte.MusikDauert)
		}
		out = append(out, Zeile{Stand: Wartet, Name: fi.Name(), Text: text})
	}
	for _, k := range kept {
		text := t.T(texte.MusikNicht)
		if !k.zeit.IsZero() {
			text += " · " + texte.Wann(k.zeit, now, loc)
		}
		if k.von != "" && k.von != Uploader(person) {
			text += " · von " + k.von
		}
		out = append(out, Zeile{Nicht, k.Name, strings.TrimSuffix(text+": "+k.grund, ": "), k.Lauf, k.darfLoeschen(person, admin)})
	}
	for i, u := range st.Letzte {
		if i == 5 || now.Sub(u.At) > 7*24*time.Hour {
			break
		}
		if u.Titel > 0 {
			what := texte.Anzahl(u.Titel, "Titel", "Titel")
			if u.Alben > 0 {
				what = texte.Anzahl(u.Alben, "Album", "Alben") + ", " + what
			}
			out = append(out, Zeile{Stand: Fertig, Name: u.Eingang, Text: fmt.Sprintf(t.T(texte.MusikFertig), what) + " · " + texte.Wann(u.At, now, loc)})
		}
	}
	return out
}

// Nein is why something with a file did not go: the answer's code and the sentence a person sees.
type Nein struct {
	Code int
	Satz string
}

func (n *Nein) Error() string { return n.Satz }

func nein(code int, satz string) error { return &Nein{code, satz} }

// Nochmal puts an upload beets kept back into the inbox again, under its own name (beside one
// there already), for who asked: the importer takes it in about a minute. A run left with
// only its GRUND.txt goes. The sentence says what was done.
func (e *Eingang) Nochmal(person, lauf, name string) (string, error) {
	root, err := e.liegend(lauf, name)
	if err != nil {
		return "", err
	}
	defer root.Close()
	from, to := keptBack+"/"+lauf+"/"+name, name
	for i := 2; ; i++ {
		if _, err := root.Lstat(to); errors.Is(err, fs.ErrNotExist) {
			break
		}
		ext := path.Ext(name)
		to = strings.TrimSuffix(name, ext) + " (" + strconv.Itoa(i) + ")" + ext
		if i > 99 {
			return "", nein(http.StatusConflict, "Diese Datei gibt es im Eingang schon zu oft.")
		}
	}
	if who := Uploader(person); who != "" {
		if f, err := root.OpenFile("._"+to+".von", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o664); err == nil {
			f.WriteString(who + "\n")
			f.Close()
		}
	}
	if err := root.Rename(from, to); err != nil {
		protokoll.Printf("homes: musik: again %s: %v", from, err)
		return "", nein(http.StatusInternalServerError, "Die Datei ließ sich nicht zurücklegen.")
	}
	tidyRun(root, lauf)
	protokoll.Printf("homes: musik: %s put %s back into the inbox", person, name)
	return "„" + name + "“ liegt wieder im Musik-Eingang. Die Box sortiert es in etwa einer Minute ein.", nil
}

// liegend is the inbox's folder, for the kept-back upload <lauf>/<name> that is there.
func (e *Eingang) liegend(lauf, name string) (*os.Root, error) {
	if !plainName(lauf) || !plainName(name) || name == "GRUND.txt" {
		return nil, nein(http.StatusBadRequest, "Diese Datei gibt es hier nicht.")
	}
	root, err := e.offen()
	if err != nil {
		return nil, err
	}
	if _, err := root.Lstat(keptBack + "/" + lauf + "/" + name); err != nil {
		root.Close()
		return nil, nein(http.StatusConflict, "Diese Datei liegt nicht mehr unter „Nicht übernommen“.")
	}
	return root, nil
}

func (e *Eingang) offen() (*os.Root, error) {
	root, err := os.OpenRoot(e.Dir)
	if err != nil {
		return nil, nein(http.StatusServiceUnavailable, "Der Musik-Eingang ist gerade nicht erreichbar.")
	}
	return root, nil
}

// Loeschen deletes the kept-back upload <lauf>/<name>, that one only (the owner,
// 2026-10-26: what can be put back can be deleted), for who uploaded it or an admin (owner
// 2026-11-05), decided on what laib says now: into the inbox's hidden Papierkorb for 30 days
// (haus#174; the importer never touches a dot folder), its run gone once only GRUND.txt is
// left. id brings it back (Zurueckholen); "" without a Papierkorb.
func (e *Eingang) Loeschen(ctx context.Context, person string, admin bool, lauf, name string) (satz, id string, err error) {
	root, err := e.liegend(lauf, name)
	if err != nil {
		return "", "", err
	}
	defer root.Close()
	k := Liegt{Lauf: lauf, Name: name}
	_, kept := e.lesen(ctx, true)
	for _, l := range kept {
		if l.Lauf == lauf && l.Name == name {
			k = l
		}
	}
	if !k.darfLoeschen(person, admin) {
		return "", "", nein(http.StatusForbidden, "Löschen kann das nur, wer es hochgeladen hat, oder ein Admin.")
	}
	from := keptBack + "/" + lauf + "/" + name
	if e.Korb != nil {
		var ein papierkorb.Eintrag
		if ein, err = e.Korb.Rein("musik", name, person, imKorb{Lauf: lauf, Name: name}); err == nil {
			root.MkdirAll(korb+"/"+ein.ID, 0o700)
			if err = root.Rename(from, korb+"/"+ein.ID+"/"+name); err != nil {
				e.Korb.Raus(ein.ID)
			}
		}
		id = ein.ID
	} else {
		err = root.RemoveAll(from)
	}
	if err != nil {
		protokoll.Printf("homes: musik: deleting %s: %v", from, err)
		return "", "", nein(http.StatusInternalServerError, "Die Datei ließ sich gerade nicht löschen; sie bleibt. Versuch es gleich noch einmal.")
	}
	tidyRun(root, lauf)
	protokoll.Printf("homes: musik: %s deleted %s", person, from)
	return "„" + name + "“ ist gelöscht.", id, nil
}

// korb is the inbox's hidden Papierkorb (haus#174): a dot folder, which
// the importer never touches; each deleted upload in <id>/ for 30 days.
const korb = ".papierkorb"

// imKorb is where a deleted kept-back upload came from.
type imKorb struct {
	Lauf string `json:"lauf"`
	Name string `json:"name"`
}

// Zurueckholen puts a deleted upload back among the files not sorted in, where it was.
func (e *Eingang) Zurueckholen(person, id string) (string, error) {
	var ein papierkorb.Eintrag
	var d imKorb
	err := papierkorb.ErrWeg
	if e.Korb != nil {
		if ein, err = e.Korb.Holen("musik", id); err == nil {
			err = json.Unmarshal(ein.Daten, &d)
		}
	}
	if err != nil || !plainName(d.Lauf) || !plainName(d.Name) {
		return "", nein(http.StatusConflict, papierkorb.ErrWeg.Error())
	}
	root, err := e.offen()
	if err != nil {
		return "", err
	}
	defer root.Close()
	root.MkdirAll(keptBack+"/"+d.Lauf, 0o755)
	if err := root.Rename(korb+"/"+ein.ID+"/"+d.Name, keptBack+"/"+d.Lauf+"/"+d.Name); err != nil {
		protokoll.Printf("homes: musik: zurück %s: %v", d.Name, err)
		return "", nein(http.StatusConflict, "„"+d.Name+"“ ließ sich gerade nicht zurückholen. Versuch es gleich noch einmal.")
	}
	root.Remove(korb + "/" + ein.ID)
	e.Korb.Raus(ein.ID)
	protokoll.Printf("homes: musik: %s put %s back", person, d.Name)
	return "„" + d.Name + "“ ist wieder da.", nil
}

// KorbLeeren lets go of what was deleted more than 30 days ago: the inbox's Papierkorb
// keeps a file only while its entry does (haus#174).
func (e *Eingang) KorbLeeren() {
	if e.Korb == nil {
		return
	}
	root, err := os.OpenRoot(e.Dir)
	if err != nil {
		return
	}
	defer root.Close()
	keep := map[string]bool{}
	for _, ein := range e.Korb.Liste("musik") {
		keep[ein.ID] = true
	}
	ds, _ := fs.ReadDir(root.FS(), korb)
	for _, d := range ds {
		if !keep[d.Name()] {
			root.RemoveAll(korb + "/" + d.Name())
		}
	}
}

// plainName is one path part, no folder, nothing hidden or leaving.
func plainName(s string) bool {
	return s != "" && s != "." && s != ".." && !strings.ContainsAny(s, "/\\\x00") && !strings.HasPrefix(s, ".") && len(s) <= 255
}

// keptBack is the importer's folder for what it did not take (laib
// templates/beets: _nicht-importiert/<Datum Uhrzeit>/, GRUND.txt beside).
const keptBack = "_nicht-importiert"

// Liegt is one upload beets kept back: where, its name, why.
type Liegt struct {
	Lauf, Name string
	grund      string
	zeit       time.Time // when beets put it there, from the run's name; zero when it names none
	von        string    // who uploaded it, when beets' status still says; "" when not known
}

// darfLoeschen: what was kept back is deleted by who uploaded it or an admin (owner
// 2026-11-05); when no one knows who uploaded it, by anyone who sees the page.
func (k Liegt) darfLoeschen(person string, admin bool) bool {
	return k.von == "" || k.von == Uploader(person) || admin
}

// Zurueckgelegt are the uploads beets kept back, the newest run first, at most 20, each with when
// (the run's name, the box's time) and the reason GRUND.txt names, in a family's words: a
// folder's files by their own reasons, many with the same one counted („keine Musikdatei
// (1.204 Dateien)“ for a Takeout shared by mistake).
func (e *Eingang) Zurueckgelegt() []Liegt {
	root, err := os.OpenRoot(e.Dir)
	if err != nil {
		return nil
	}
	defer root.Close()
	runs, err := fs.ReadDir(root.FS(), keptBack)
	if err != nil {
		return nil
	}
	_, loc := e.clock()
	sort.Slice(runs, func(i, j int) bool { return runs[i].Name() > runs[j].Name() })
	var out []Liegt
	for _, run := range runs {
		if !run.IsDir() || strings.HasPrefix(run.Name(), ".") {
			continue
		}
		reasons := map[string][]string{} // an upload's own reason, or its files' „<file>: <reason>“
		if b, err := fs.ReadFile(root.FS(), keptBack+"/"+run.Name()+"/GRUND.txt"); err == nil {
			for _, l := range strings.Split(string(b), "\n") {
				if n, g, ok := strings.Cut(l, ": "); ok {
					top, rest, sub := strings.Cut(strings.TrimSpace(n), "/")
					reasons[top] = append(reasons[top], map[bool]string{true: rest + ": "}[sub]+strings.TrimSpace(g))
				}
			}
		}
		zeit, _ := time.ParseInLocation("2006-01-02_15-04-05", run.Name(), loc)
		items, _ := fs.ReadDir(root.FS(), keptBack+"/"+run.Name())
		for _, it := range items {
			if it.Name() == "GRUND.txt" || strings.HasPrefix(it.Name(), ".") {
				continue
			}
			out = append(out, Liegt{Lauf: run.Name(), Name: it.Name(), grund: grundSatz(reasons[it.Name()]), zeit: zeit})
			if len(out) == 20 {
				return out
			}
		}
	}
	return out
}

// grundSatz is an upload's reasons as one line: up to three as they are, more with one
// reason as that reason and how many files it was, else the first three and how many more.
func grundSatz(gs []string) string {
	if len(gs) <= 3 {
		return strings.Join(gs, "; ")
	}
	_, first, _ := strings.Cut(gs[0], ": ")
	for _, g := range gs {
		if _, r, _ := strings.Cut(g, ": "); r != first {
			return strings.Join(gs[:3], "; ") + " und " + texte.Tausender(int64(len(gs)-3)) + " weitere"
		}
	}
	return first + " (" + texte.Anzahl(len(gs), "Datei", "Dateien") + ")"
}

// tidyRun removes a run of kept-back uploads left with only its GRUND.txt.
func tidyRun(root *os.Root, run string) {
	if rest, err := fs.ReadDir(root.FS(), keptBack+"/"+run); err == nil && (len(rest) == 0 || (len(rest) == 1 && rest[0].Name() == "GRUND.txt")) {
		root.Remove(keptBack + "/" + run + "/GRUND.txt")
		root.Remove(keptBack + "/" + run)
	}
}
