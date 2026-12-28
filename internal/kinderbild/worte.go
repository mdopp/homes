package kinderbild

import (
	"strconv"
	"strings"
)

func zahl(n int) string { return strconv.Itoa(n) }

// umbruch breaks s at its spaces into lines of at most w.
func umbruch(s string, groesse float64, w int) []string {
	var out []string
	jetzt := ""
	for _, wort := range strings.Fields(s) {
		if jetzt != "" && breit(jetzt+" "+wort, groesse) > w {
			out, jetzt = append(out, kurz(jetzt, groesse, w)), wort
			continue
		}
		jetzt = strings.TrimSpace(jetzt + " " + wort)
	}
	return append(out, kurz(jetzt, groesse, w))
}
