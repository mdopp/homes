package pages

import (
	"context"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/stapel"
)

// Why the person who scanned a document does not open it (2026-12-22: „in
// Paperless finde ich das Dokument nicht“): said beside it, never a link
// that opens nothing.
var stapelHinweis = map[string]string{
	"wartet": "In Paperless noch nicht zu sehen, das Einsortieren dauert ein paar Minuten.",
	"fremd":  "Gehört einer anderen Person.",
}

// eigeneStapel fills the viewer's own household stacks where Homes' key
// sees fewer documents than were filed: those sorted to a person, or not
// sorted yet. Dokumente says what this person finds of them, the links of
// its „Scan fertig“. A „nur für mich“ stack stays as it is (ADR 0002), and
// where Dokumente does not answer the list stays Paperless' own.
func eigeneStapel(r *http.Request, cfg StartConfig, out []shownStack) []shownStack {
	person := r.Header.Get("Remote-User")
	fehlt := func(s shownStack) bool {
		return !stackPrivate(s.Stack) && s.Person == person && (s.gone || len(s.docs) < len(s.Dokumente) || s.list == "")
	}
	if cfg.Stapel == nil || !scanPerson.MatchString(person) || !slices.ContainsFunc(out, fehlt) {
		return out
	}
	ctx, cancel := context.WithTimeout(r.Context(), backendWait)
	defer cancel()
	meine, err := cfg.Stapel.Meine(ctx, person)
	if err != nil {
		protokoll.Printf("homes: dokumente page: the viewer's stacks: %v", err)
		return out
	}
	for i := range out {
		if docs := meine[out[i].Stapel]; fehlt(out[i]) && len(docs) > 0 {
			out[i].docs = meineDokumente(docs, out[i].Dokumente)
			out[i].gone = len(out[i].docs) == 0
		}
	}
	return out
}

// meineDokumente are the documents Dokumente names, less those gone, with its
// doubts about the split.
func meineDokumente(docs []stapel.Dokument, abgelegt []laib.StackDoc) []stackEntry {
	var out []stackEntry
	for i, d := range docs {
		if d.Wie == "weg" {
			continue
		}
		e := stackEntry{title: oneLine(d.Titel), hinweis: stapelHinweis[d.Wie]}
		if u, err := url.Parse(d.Link); err == nil && strings.HasPrefix(u.Path, "/documents/") {
			e.link = u.Path
		}
		if i < len(abgelegt) {
			e.pruefen = oneLine(abgelegt[i].Pruefen)
		}
		out = append(out, e)
	}
	return out
}
