package pages

import (
	"net/http"

	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/protokoll"
)

// The recipes behind a display's „Menü“ (owner 2026-12-28, homes#637): the
// household's, whole, so one is read while cooking also when the net is gone.
const anzeigeRezeptePfad = AnzeigePfad + "/rezepte"

type azRezept struct {
	Titel     string   `json:"titel"`
	Portionen int      `json:"portionen,omitempty"`
	Zutaten   []string `json:"zutaten"`
	Schritte  []string `json:"schritte"`
}

func anzeigeRezepte(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	out := []azRezept{}
	if cfg.Notes != nil {
		all, err := einkauf.Rezepte(r.Context(), cfg.Notes)
		if err != nil {
			protokoll.Printf("homes: anzeige: recipes: %v", err)
			azFehler(w, http.StatusServiceUnavailable, saysAnzeigeHaus)
			return
		}
		for _, e := range all {
			n, err := cfg.Notes.Read(r.Context(), e.Name)
			if err != nil { // deleted meanwhile
				continue
			}
			z := einkauf.AusNotiz(n)
			out = append(out, azRezept{z.Titel, z.Portionen, append([]string{}, z.Zutaten...), append([]string{}, z.Schritte...)})
		}
	}
	fdSagen(w, http.StatusOK, map[string]any{"rezepte": out})
}
