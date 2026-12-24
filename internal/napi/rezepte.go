package napi

import (
	"context"
	"net/http"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/notes"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

type rezept struct {
	Titel     string   `json:"titel"`
	Portionen int      `json:"portionen,omitempty"`
	Zutaten   []string `json:"zutaten"`
	Pfad      string   `json:"pfad"` // the recipe's page
}

// rezepte is GET /napi/rezepte: the household's recipes, the newest first,
// each with its ingredients, so the app puts them on the list itself, also
// without a net (POST /napi/einkauf, dazu with the recipe as herkunft).
func rezepte(d *notes.Dir) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), einkaufFrist)
		defer cancel()
		all, err := einkauf.Rezepte(ctx, d)
		if err != nil {
			protokoll.Printf("homes: napi rezepte: %v", err)
			fehler(w, http.StatusServiceUnavailable, texte.Von(r).T("rezepte.stumm"))
			return
		}
		out := []rezept{}
		for _, e := range all {
			n, err := d.Read(ctx, e.Name)
			if err != nil { // deleted meanwhile
				continue
			}
			z := einkauf.AusNotiz(n)
			out = append(out, rezept{Titel: z.Titel, Portionen: z.Portionen, Zutaten: append([]string{}, z.Zutaten...), Pfad: cards.NotePage(e.Name)})
		}
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, map[string]any{"rezepte": out})
	}
}
