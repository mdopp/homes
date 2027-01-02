package modul

import "slices"

// What a child's app is offered (homes ADR 0015): these modules and areas,
// and of everything else no trace, so there is nothing to wish for either.
var (
	kindModule   = []string{"geraete", "einkauf", "musik", "podcasts"}
	kindBereiche = []string{"start", "geraete", "einkauf", "hoeren", "musik", "podcasts", "homes"}
)

// FuerKind is k with a child's modules only.
func (k Kann) FuerKind() Kann {
	out := Kann{Version: k.Version, Kind: true, Module: []KannEins{}, App: Angebot{Widgets: []string{}, Teilen: []string{}, Konto: []string{}, Sicherung: []string{}, Mehr: []string{}}}
	for _, m := range k.Module {
		if m.An && slices.Contains(kindModule, m.Name) {
			m.Bietet = Angebot{}.plus(Angebot{Widgets: m.Bietet.Widgets})
			out.Module, out.App = append(out.Module, m), out.App.plus(m.Bietet)
		}
	}
	return out
}

// KindBereiche are those of a child among bs.
func KindBereiche(bs []BereichJSON) []BereichJSON {
	return slices.DeleteFunc(bs, func(b BereichJSON) bool { return !slices.Contains(kindBereiche, b.ID) })
}
