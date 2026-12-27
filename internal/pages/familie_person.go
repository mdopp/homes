package pages

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/familie"
	kontaktnetz "github.com/mdopp/homes/internal/netz"
	"github.com/mdopp/homes/internal/texte"
)

// FamiliePersonPath is the relation sheet (homes ADR 0005 §2; ported from
// the archive's beziehung_seite.go): one person of the viewer's (?k=, a key
// of her cards, or ?neu=<name> for someone new), what she is for the
// viewer with the chain over others („Partner/in von Thomas (Cousin/e) ·
// angeheiratet“, read, never stored), her lines, and the sheet: a short
// role list, früher (Ex-) / Stief- / Halb- only where they fit, a second
// role, „Andere …“ (her own words, only to her phone), „… von jemand
// anderem“, „Weiß ich nicht“ and „Später“. Every field goes with the tap;
// what does not fit is said, and nothing is kept.
const FamiliePersonPath = FamiliePath + "/person"

// The kinds as chips (the rest in „Andere Rolle …“), family first.
var familieChips = []string{"partner", "eltern", "kind", "geschwister", "grosseltern", "enkel", "freund"}

// familiePost does the tap and says where to go then; problem, in
// German, when it did not go through.
func familiePost(r *http.Request, cfg StartConfig, me, email, x string) (weiter, problem string) {
	f, y := r.PostForm, r.PostForm.Get("y")
	if y == "neu" {
		y = familie.Neu + f.Get("yneu")
	}
	var err error
	gesagt := f.Get("tu")
	fetch(r, func(ctx context.Context) {
		switch gesagt {
		case "setzen":
			var wo []string
			wo, x, err = cfg.Familie.Setzen(ctx, me, email, x, y, bogenAus(f.Get, f["auch"]))
			gesagt = "setzen-" + strings.Join(wo, "-")
		case "weg":
			err = cfg.Familie.Entfernen(ctx, me, email, x, y)
		case "weissnicht":
			err = cfg.Familie.WeissNicht(ctx, me, email, x, y)
		case "spaeter":
			err = cfg.Familie.PaarSpaeter(ctx, me, email, x, y)
		default:
			err = familie.ErrNichts
		}
	})
	if p := familieFehler(r, gesagt, me, err); p != "" {
		return "", p
	}
	return personPfad(x) + "&gesagt=" + gesagt, ""
}

// bogenAus is the sheet's answer as the form says it: the kind (a chip or
// „Andere Rolle …“) with its modifiers, a second kind, her own words, and
// up to two lines „<Rolle> von <Name>“.
func bogenAus(get func(string) string, auch []string) familie.Bogen {
	ja := func(k string) bool { return get(k) == "1" }
	var b familie.Bogen
	if art := firstNonEmpty(get("art_mehr"), get("art")); art != "" {
		b.Rollen = append(b.Rollen, kontaktnetz.Rolle{Art: art, Ex: ja("ex"), Stief: ja("stief"), Halb: ja("halb")})
	}
	for _, a := range auch {
		if a != "" && !slices.ContainsFunc(b.Rollen, func(r kontaktnetz.Rolle) bool { return r.Art == a }) {
			b.Rollen = append(b.Rollen, kontaktnetz.Rolle{Art: a})
		}
	}
	b.Text = strings.Join(strings.Fields(get("text")), " ")
	for _, i := range []string{"1", "2"} {
		if art, von := get("ueber"+i), get("von"+i); art != "" || von != "" {
			b.Ueber = append(b.Ueber, familie.Ueber{Rolle: kontaktnetz.Rolle{Art: art, Ex: ja("ex" + i)}, Von: von})
		}
	}
	return b
}

func firstNonEmpty(s ...string) string {
	for _, x := range s {
		if x != "" {
			return x
		}
	}
	return ""
}

// familieGesagt is the sentence for a tap that went through.
func familieGesagt(r *http.Request, g string) string {
	sp := texte.Von(r)
	switch {
	case g == "":
		return ""
	case strings.HasPrefix(g, "setzen"):
		var wo []string
		for _, w := range strings.Split(strings.TrimPrefix(g, "setzen-"), "-") {
			if id, ok := map[string]texte.ID{familie.Haushalt: texte.FamilieInsHaushalt, "familie": texte.FamilieInsFamilie, familie.Handy: texte.FamilieAufsHandy}[w]; ok && !slices.Contains(wo, sp.T(id)) {
				wo = append(wo, sp.T(id))
			}
		}
		return sp.T(texte.FamilieGespeichert) + " " + strings.Join(wo, " ")
	}
	if id, ok := map[string]texte.ID{"weg": texte.FamilieEntfernt, "weissnicht": texte.FamilieWeissNichtGesagt, "spaeter": texte.WerIstWerSpaeterGesagt}[g]; ok {
		return sp.T(id)
	}
	return ""
}
