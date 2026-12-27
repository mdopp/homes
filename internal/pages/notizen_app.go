package pages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/library"
	"github.com/mdopp/homes/internal/markdown"
	"github.com/mdopp/homes/internal/notes"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Notizen and a recipe as the app's own screens (owner 2026-12-26): the
// household's notes, the newest or what a search finds; one of them to read
// and to write in; what the page's buttons do.
type (
	noListe struct {
		Notizen []noZeile `json:"notizen"`
		Suche   string    `json:"suche,omitempty"`   // what was asked for
		Hinweis string    `json:"hinweis,omitempty"` // how the search went, or why there is nothing
		Satz    string    `json:"satz,omitempty"`
		Korb    string    `json:"korb,omitempty"` // the note just deleted, for „Rückgängig“
		Tags    []string  `json:"tags,omitempty"` // those in use, the most used first; a search for #tag lists its notes
		Weg     []noWeg   `json:"weg,omitempty"`  // deleted in the last 30 days, to bring back
	}
	noZeile struct {
		Name  string `json:"name"`
		Titel string `json:"titel"`
		Text  string `json:"text,omitempty"` // when and what kind, or the passage found
		Art   string `json:"art,omitempty"`
	}
	noWeg struct {
		ID    string `json:"id"`
		Titel string `json:"titel"`
		Text  string `json:"text"` // until when
	}
	noNotiz struct {
		Name   string    `json:"name"`
		Titel  string    `json:"titel"`
		Art    string    `json:"art,omitempty"`
		Text   string    `json:"text"`  // as it is written, without its head
		HTML   string    `json:"html"`  // as it is read
		Stand  string    `json:"stand"` // goes back with a change
		Quelle string    `json:"quelle,omitempty"`
		Tags   []string  `json:"tags,omitempty"`
		Fest   string    `json:"fest,omitempty"` // why it cannot be changed here
		Rezept *noRezept `json:"rezept,omitempty"`
		Satz   string    `json:"satz,omitempty"`
	}
	noRezept struct {
		Portionen int      `json:"portionen,omitempty"`
		Zutaten   []string `json:"zutaten"`
	}
	noFrage struct {
		Tun, Name, Titel, Text, Stand, ID string
		Tags                              *string // as typed, „kochen, reisen“; none sent: they stay
	}
)

// maxAppNotizen is how many of the newest notes the app lists.
const maxAppNotizen = 40

const (
	saysNoteLang = "Die Notiz ist länger; hier steht ihr Anfang. Ändern geht nur über das Netzlaufwerk."
	saysNoteWeg  = "Diese Notiz gibt es nicht mehr."
	// a phone keeps the person's words in the field
	saysNoteAppChanged = "Inzwischen hat jemand diese Notiz geändert. Dein Text ist noch da: Kopiere, was fehlt, und öffne die Notiz neu."
	saysNoteAppNot     = "Das ließ sich gerade nicht speichern. Dein Text ist noch da; versuch es gleich noch einmal."
)

// NotizenApp answers /napi/notizen for the device's person: GET the list
// (?q=, ?art=) or one note (?name=); POST tun neu, speichern, loeschen,
// zurueckholen.
func NotizenApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	return func(w http.ResponseWriter, r *http.Request, person string) {
		r = alsPerson(r, cfg, person)
		nein := func(code int, say string) { fdSagen(w, code, map[string]string{"fehler": say}) }
		name, satz := r.URL.Query().Get("name"), ""
		if r.Method == http.MethodPost {
			var f noFrage
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2*notes.MaxText+8<<10)).Decode(&f) != nil {
				nein(http.StatusBadRequest, "Das geht hier nicht.")
				return
			}
			code, say := 0, ""
			switch f.Tun {
			case "neu":
				name, code, say = noteNeu(cfg, f, person)
				satz = "Gespeichert."
			case "speichern":
				code, say = noteSpeichern(r, cfg, f, person)
				name, satz = f.Name, "Gespeichert."
			case "zurueckholen":
				name, code, say = noteZurueck(cfg, f.ID, person)
				satz = "Wieder da."
			case "loeschen":
				var id string
				if id, code, say = noteWeg(r, cfg, f.Name, f.Stand, person); say == "" {
					out, _ := noteListe(r, cfg, "", "")
					out.Satz, out.Korb = "Gelöscht. 30 Tage lang lässt sie sich zurückholen.", id
					fdSagen(w, http.StatusOK, out)
					return
				}
			default:
				code, say = http.StatusBadRequest, "Das geht hier nicht."
			}
			if say != "" {
				nein(code, say)
				return
			}
		}
		if name == "" {
			q := trimRunes(strings.TrimSpace(r.URL.Query().Get("q")), maxQuery)
			out, err := noteListe(r, cfg, q, r.URL.Query().Get("art"))
			if err != nil {
				nein(http.StatusServiceUnavailable, saysNoNotes)
				return
			}
			fdSagen(w, http.StatusOK, out)
			return
		}
		var n notes.Note
		var err error
		fetch(r, func(ctx context.Context) { n, err = cfg.Notes.Read(ctx, name) })
		switch {
		case keineNotiz(err):
			nein(http.StatusGone, saysNoteWeg) // not 404: that is a Homes without this path
			return
		case err != nil:
			protokoll.Printf("homes: notizen app: %q: %v", name, err)
			nein(http.StatusServiceUnavailable, saysNoNotes)
			return
		}
		out := noteEine(n)
		out.Satz = satz
		fdSagen(w, http.StatusOK, out)
	}
}

func keineNotiz(err error) bool {
	return errors.Is(err, notes.ErrNotFound) || errors.Is(err, notes.ErrOutside) || errors.Is(err, notes.ErrHidden)
}

func noteEine(n notes.Note) noNotiz {
	_, body := notes.SplitKopf(n.Text)
	out := noNotiz{Name: n.Name, Titel: summary(n.Title), Art: n.Kopf.Art, Text: body, HTML: markdown.Render(body, n.Title),
		Stand: strconv.FormatInt(n.Changed.UnixNano(), 10), Tags: n.Kopf.Tags}
	if strings.HasPrefix(n.Kopf.Quelle, "https://") || strings.HasPrefix(n.Kopf.Quelle, "http://") {
		out.Quelle = n.Kopf.Quelle
	}
	if n.Truncated {
		out.Fest = saysNoteLang
	}
	if n.Kopf.Art == "rezept" {
		z := einkauf.AusNotiz(n)
		out.Rezept = &noRezept{Portionen: z.Portionen, Zutaten: append([]string{}, z.Zutaten...)}
	}
	return out
}

// noteListe are the newest notes, or those q finds; art: only of that kind.
func noteListe(r *http.Request, cfg StartConfig, q, art string) (noListe, error) {
	out := noListe{Notizen: []noZeile{}, Suche: q}
	now, loc := cfg.clock()
	tags := tagsGesucht(q)
	if q == "" || len(tags) > 0 {
		var es []notes.Entry
		var err error
		fetch(r, func(ctx context.Context) {
			if len(tags) > 0 {
				es, _, err = cfg.Notes.ByTags(ctx, tags, maxTagged)
			} else if art != "" {
				es, err = cfg.Notes.ByArt(ctx, art, 500)
			} else {
				es, err = cfg.Notes.Recent(ctx, maxAppNotizen)
			}
		})
		logErrs("notizen app", map[string]error{"notes": err})
		for _, e := range es {
			out.Notizen = append(out.Notizen, noZeile{e.Name, summary(e.Title), entryDetail(e, now, loc), e.Kopf.Art})
		}
		if len(es) == 0 && q != "" {
			out.Hinweis = fmt.Sprintf(texte.Von(r).T(texte.SucheKeine), q)
			return out, err
		}
		if q == "" && art == "" {
			noteDazu(r, cfg, &out)
		}
		if len(es) == 0 {
			out.Hinweis = "Hier ist noch nichts. Mit dem Plus oben schreibst du die erste Notiz."
		}
		return out, err
	}
	var res library.Found
	var err error
	fetch(r, func(ctx context.Context) { // no model reads along: the phone asks while one types
		res, err = library.Find(ctx, cfg.Library, library.Tidy{Wait: library.PageTidy}, cfg.Notes, nil, q, maxHits)
	})
	logErrs("notizen app", map[string]error{"search": err})
	for _, h := range res.Hits {
		if art != "" && h.Kopf.Art != art {
			continue
		}
		z := noZeile{Name: h.Name, Titel: summary(h.Title), Art: h.Kopf.Art}
		if len(h.Lines) > 0 {
			z.Text = h.Lines[0]
		}
		out.Notizen = append(out.Notizen, z)
	}
	switch {
	case len(out.Notizen) == 0:
		out.Hinweis = fmt.Sprintf(texte.Von(r).T(texte.SucheKeine), q)
	case res.NoMatch:
		out.Hinweis = saysNoMatch
	case res.Reduced:
		out.Hinweis = saysWordsOnly
	}
	return out, err
}

// tagsGesucht are the tags of a search that names only tags: „#kochen #reisen“.
func tagsGesucht(q string) []string {
	ws := strings.Fields(q)
	for _, w := range ws {
		if !strings.HasPrefix(w, "#") {
			return nil
		}
	}
	return notes.Tags(ws)
}

// noteDazu adds the tags in use and what was deleted.
func noteDazu(r *http.Request, cfg StartConfig, out *noListe) {
	var counts []notes.TagCount
	var err error
	fetch(r, func(ctx context.Context) { _, counts, err = cfg.Notes.ByTags(ctx, nil, 1) })
	logErrs("notizen app", map[string]error{"tags": err})
	for _, c := range counts {
		out.Tags = append(out.Tags, c.Tag)
	}
	if cfg.Papierkorb == nil {
		return
	}
	_, loc := cfg.clock()
	for _, e := range cfg.Papierkorb.Liste("notiz") {
		out.Weg = append(out.Weg, noWeg{e.ID, e.Name, "bis " + e.Bis().In(loc).Format("2.1.")})
	}
}

// kopfMit is the head with the tags as typed, everything else as it was.
func kopfMit(k notes.Kopf, tags *string) notes.Kopf {
	if tags == nil {
		return k
	}
	return k.Set(k.Art, notes.Tags(strings.FieldsFunc(*tags, func(r rune) bool { return r == ',' || r == '#' })))
}

func noteNeu(cfg StartConfig, f noFrage, who string) (name string, code int, say string) {
	title := oneLine(f.Titel)
	switch {
	case title == "":
		return "", http.StatusBadRequest, saysNoteNoTitle
	case len(f.Text) > notes.MaxText:
		return "", http.StatusBadRequest, saysNoteTooLong
	}
	name, err := cfg.Notes.CreateWith(title, f.Text, kopfMit(notes.Kopf{}, f.Tags))
	if err != nil {
		protokoll.Printf("homes: notizen app: new by %s: %v", who, err)
		return "", http.StatusServiceUnavailable, saysNoteAppNot
	}
	protokoll.Printf("homes: notizen: %s angelegt by %s", name, who)
	return name, 0, ""
}

// noteSpeichern writes the note's text, its head as it was.
func noteSpeichern(r *http.Request, cfg StartConfig, f noFrage, who string) (int, string) {
	ns, err := strconv.ParseInt(f.Stand, 10, 64)
	switch {
	case err != nil:
		return http.StatusBadRequest, "Das geht hier nicht."
	case len(f.Text) > notes.MaxText:
		return http.StatusBadRequest, saysNoteTooLong
	}
	var was notes.Note
	fetch(r, func(ctx context.Context) { was, err = cfg.Notes.Read(ctx, f.Name) })
	if err == nil && was.Truncated {
		return http.StatusConflict, saysNoteLang
	}
	if err == nil {
		err = cfg.Notes.Update(f.Name, kopfMit(was.Kopf, f.Tags).With(f.Text), time.Unix(0, ns))
	}
	switch {
	case err == nil:
		protokoll.Printf("homes: notizen: %s gespeichert by %s", f.Name, who)
		return 0, ""
	case errors.Is(err, notes.ErrChanged):
		return http.StatusConflict, saysNoteAppChanged
	case keineNotiz(err):
		return http.StatusConflict, saysNoteWeg
	}
	protokoll.Printf("homes: notizen app: %s by %s: %v", f.Name, who, err)
	return http.StatusServiceUnavailable, saysNoteAppNot
}
