package napi

import (
	"context"
	"net/http"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/protokoll"
)

const saysLaeuftNoch = "Dieser Auftrag läuft gerade. Halte ihn erst an, dann kannst du ihn wegräumen."

// aufraeumWait is how long the list may ask Laib about its „Besprechen“ cards.
var aufraeumWait = 5 * time.Second

// DELETE /napi/auftraege/{id} (owner 2026-12-07: „Wie werde ich alte wieder los?“, laib Ablauf L-154):
// the card archived through the door, never deleted (it stays under „Erledigt“); the app sends it after
// its few seconds of „Rückgängig“. {"id", "stand": "archiviert"}; a running card 409 in words.
func (a *auftraege) wegraeumen(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	switch err := a.brett.Wegraeumen(r.Context(), id); {
	case brett.Status(err) == http.StatusConflict:
		sagFehler(w, http.StatusConflict, saysLaeuftNoch)
	case err != nil:
		gescheitert(w, "wegraeumen", err)
	default:
		sag(w, map[string]string{"id": id, "stand": "archiviert"})
	}
}

// entschieden archives, in b too, each „Besprechen: #n“ card (laib#1429) whose Inbox entry is decided;
// one Laib cannot say now stays, as does a running one.
func (a *auftraege) entschieden(ctx context.Context, b *brett.Board) {
	if a.laib == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, aufraeumWait)
	defer cancel()
	for i := range b.Columns {
		for j := range b.Columns[i].Tasks {
			t := &b.Columns[i].Tasks[j]
			n := t.Inbox()
			if n == 0 || t.Status == "archived" || t.Status == "running" || t.Status == "done" {
				continue
			}
			if e, err := a.laib.InboxEintrag(ctx, n); err != nil || e.Status == "open" || e.Status == "" {
				continue
			} else if err := a.brett.Wegraeumen(ctx, t.ID); err != nil {
				protokoll.Printf("homes: auftraege: card %s of the decided entry #%d stays: %v", protokoll.Wort(t.ID), n, err)
				continue
			}
			t.Status = "archived"
		}
	}
}
