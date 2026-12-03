package pages

import (
	"fmt"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/messen"
	"github.com/mdopp/homes/internal/texte"
)

// messungenPath is Box → Haushalt → „Messungen“ (homes ADR 0006 §6): what
// Laib's hands asked a phone to measure, the newest first — when, who
// asked, whose phone, what, its state and the summary the person saw.
const messungenPath = "/box/messungen"

// messungenZeilen is how many the page shows.
const messungenZeilen = 50

// messungenCard is the page's card; a request still waiting says until when.
func messungenCard(s *messen.Store, loc *time.Location) string {
	c := cards.Card{Title: texte.T("messungen.karte")}
	for _, a := range s.Letzte(messungenZeilen) {
		wer := a.An
		if a.GeraetName != "" {
			wer += " · " + a.GeraetName
		}
		teile := []string{a.Angelegt.In(loc).Format("02.01. 15:04"), wer, fmt.Sprintf(texte.T("messungen.von"), a.Von), texte.T(texte.ID("messungen." + a.Status))}
		switch {
		case a.Status == messen.Wartet:
			teile[3] = fmt.Sprintf(texte.T("messungen.wartet-bis"), a.Bis.In(loc).Format("15:04"))
		case a.Ergebnis != nil && a.Ergebnis.Fehler != "" && !a.Ergebnis.OK:
			teile = append(teile, a.Ergebnis.Zusammenfassung, a.Ergebnis.Fehler)
		case a.Ergebnis != nil:
			teile = append(teile, a.Ergebnis.Zusammenfassung)
		}
		c.Add(a.Beschreibung, strings.Join(teile, " · "))
	}
	if c.Empty() {
		c.Add(texte.T("messungen.leer"), "")
	}
	return c.HTML()
}
