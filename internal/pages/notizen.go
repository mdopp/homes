package pages

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/papierkorb"
	"github.com/mdopp/homes/internal/protokoll"

	"github.com/mdopp/homes/internal/notes"
)

const (
	maxHits   = 20  // search hits on the page; the notes package caps what it reads
	maxNewest = 10  // notes under Zuletzt geändert
	maxQuery  = 200 // characters of a search
)

const (
	saysNoteNoTitle  = "Bitte einen Titel eintragen."
	saysNoteTooLong  = "Die Notiz ist zu lang: höchstens 100 KB, für Längeres ist Paperless da."
	saysNoteChanged  = "Inzwischen hat jemand diese Notiz geändert. Oben steht, was jetzt gespeichert ist, unten dein Text: übernimm, was fehlt, und speichere noch einmal."
	saysNoteNotSaved = "Das ließ sich gerade nicht speichern. Dein Text steht noch unten; versuch es gleich noch einmal."
)

// maxTagged is how many notes a tag filter lists.
const maxTagged = 50

// entryDetail is a listed note's kind, tags and when it changed.
func entryDetail(n notes.Entry, now time.Time, loc *time.Location) string {
	var parts []string
	if n.Kopf.Art != "" {
		parts = append(parts, notes.ArtName(n.Kopf.Art))
	}
	if len(n.Kopf.Tags) > 0 {
		parts = append(parts, "#"+strings.Join(n.Kopf.Tags, " #"))
	}
	parts = append(parts, "geändert "+dayWord(n.Changed, now, loc)+" "+n.Changed.In(loc).Format("15:04"))
	return strings.Join(parts, " · ")
}

// notizImKorb is a deleted note in the Papierkorb (haus#183): its name and
// its file as it was.
type notizImKorb struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// noteWeg puts the note ref, as it was at stand, into the Papierkorb and
// says its id there; else the status and the sentence why it stays.
func noteWeg(r *http.Request, cfg StartConfig, ref, stand, who string) (id string, code int, say string) {
	if cfg.Papierkorb == nil {
		return "", http.StatusBadRequest, "Notizen löschen geht auf dieser Box nicht."
	}
	ns, err := strconv.ParseInt(stand, 10, 64)
	if err != nil {
		return "", http.StatusBadRequest, "Das Formular ist nicht vollständig."
	}
	var n notes.Note
	fetch(r, func(ctx context.Context) { n, err = cfg.Notes.Read(ctx, ref) })
	if err != nil || n.Truncated {
		return "", http.StatusConflict, "Diese Notiz gibt es nicht mehr."
	}
	content, err := cfg.Notes.Delete(n.Name, time.Unix(0, ns))
	switch {
	case errors.Is(err, notes.ErrChanged):
		return "", http.StatusConflict, "Inzwischen hat jemand diese Notiz geändert; sie bleibt. Lade die Seite neu und sieh sie dir an, bevor du sie löschst."
	case errors.Is(err, notes.ErrNotFound):
		return "", http.StatusConflict, "Diese Notiz gibt es nicht mehr."
	case err != nil:
		protokoll.Printf("homes: notizen: delete %s by %s: %v", n.Name, who, err)
		return "", http.StatusServiceUnavailable, "Die Notiz ließ sich gerade nicht löschen; sie bleibt. Versuch es gleich noch einmal."
	}
	e, kerr := cfg.Papierkorb.Rein("notiz", summary(n.Title), who, notizImKorb{Name: n.Name, Text: string(content)})
	if kerr != nil { // the file is gone already: put it back rather than lose it
		cfg.Notes.PutNew(n.Name, content)
		protokoll.Printf("homes: notizen: papierkorb: %v", kerr)
		return "", http.StatusServiceUnavailable, "Die Notiz ließ sich gerade nicht in den Papierkorb legen; sie bleibt. Versuch es gleich noch einmal."
	}
	protokoll.Printf("homes: notizen: %s deleted by %s", n.Name, who)
	return e.ID, 0, ""
}

// noteZurueck takes the note id out of the Papierkorb and says its name;
// else the status and the sentence why it stays there.
func noteZurueck(cfg StartConfig, id, who string) (name string, code int, say string) {
	var d notizImKorb
	err := papierkorb.ErrWeg
	var e papierkorb.Eintrag
	if cfg.Papierkorb != nil {
		if e, err = cfg.Papierkorb.Holen("notiz", id); err == nil {
			err = json.Unmarshal(e.Daten, &d)
		}
	}
	if err != nil {
		return "", http.StatusConflict, papierkorb.ErrWeg.Error()
	}
	made, err := cfg.Notes.PutNew(d.Name, []byte(d.Text))
	switch {
	case err != nil:
		protokoll.Printf("homes: notizen: back %s by %s: %v", d.Name, who, err)
		return "", http.StatusServiceUnavailable, "Die Notiz ließ sich gerade nicht zurückholen. Versuch es gleich noch einmal; sie bleibt im Papierkorb."
	case !made:
		return "", http.StatusConflict, "Unter diesem Namen gibt es inzwischen eine neue Notiz; die alte bleibt im Papierkorb."
	}
	cfg.Papierkorb.Raus(e.ID)
	protokoll.Printf("homes: notizen: %s back by %s", d.Name, who)
	return d.Name, 0, ""
}
