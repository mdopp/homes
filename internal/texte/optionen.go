package texte

import "strings"

// optionen are the option words HA's integrations send that Homes says in
// the reader's words (a Deebot's fan speeds and water amounts, owner
// 2026-12-16); any other option stays as HA sends it.
var optionen = map[string]ID{"quiet": OptLeise, "normal": OptNormal, "max": OptStark, "max+": OptMaximal,
	"low": OptWenig, "medium": OptMittel, "high": OptViel, "ultrahigh": OptSehrViel}

// Option is one of a setting's options in sp's words.
func Option(sp Sprache, o string) string {
	if id, ok := optionen[strings.ToLower(o)]; ok {
		return sp.T(id)
	}
	return o
}
