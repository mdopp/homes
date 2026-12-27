package pages

import (
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/gesehen"
)

// gesehenKarte is one service's card: its rows, else why there are none.
func gesehenKarte(k gesehen.Karte) string {
	c := cards.Card{Title: k.Titel}
	if k.Satz != "" {
		c.Add(k.Satz, "")
	}
	for _, z := range k.Zeilen {
		c.Add(z.Titel, z.Text)
	}
	return c.HTML()
}
