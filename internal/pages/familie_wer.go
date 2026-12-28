package pages

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/mdopp/homes/internal/familie"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// WerIstWerPath is „Wer ist wer?“ (homes ADR 0005 §5): the links between
// the viewer's book „Familie“ and her household's and her phone's cards
// that Homes did not make by itself, one question each — „Ist Thomas Roth
// auf deinem Handy derselbe wie Thomas Roth in deiner Familie?“ — with Ja,
// „Nein, zwei Menschen“ and Später, and „Bist das du?“ for her own card.
// Only the viewer's own: an admin sees hers, never another's.

// werIstWerAntwort passes the viewer's answer on, and says how it went.
func werIstWerAntwort(r *http.Request, cfg StartConfig, me, email string) (said, problem string) {
	sp, antwort := texte.Von(r), r.PostForm.Get("antwort")
	var q familie.Frage
	var err error
	fetch(r, func(ctx context.Context) {
		q, err = cfg.Familie.Antworten(ctx, me, email, r.PostForm.Get("frage"), antwort)
	})
	switch {
	case errors.Is(err, familie.ErrFrageWeg):
		return "", sp.T(texte.WerIstWerWeg)
	case err != nil:
		protokoll.Printf("homes: wer ist wer: %s antwortet %s: %v", me, antwort, err)
		return "", sp.T(texte.WerIstWerNichtGespeichert)
	case antwort == familie.Spaeter:
		return sp.T(texte.WerIstWerSpaeterGesagt), ""
	case antwort == familie.Nein:
		return fmt.Sprintf(sp.T(texte.WerIstWerNeinGesagt), q.Kandidat.Name), ""
	case q.Art == familie.FrageIch:
		return fmt.Sprintf(sp.T(texte.WerIstWerIchGesagt), q.Kandidat.Name), ""
	}
	return fmt.Sprintf(sp.T(texte.WerIstWerJaGesagt), q.Kandidat.Name, q.Karte.Name), ""
}
