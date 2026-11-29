package pages

import (
	"context"
	"fmt"
	"html"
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

const familieBogenStyle = `<style>.bogen{margin:14px 0 0;padding:14px;border:1px solid var(--edge);border-radius:16px;background:var(--card)}.bogen legend{font-weight:600;padding:0 4px}.bogen .chips{display:flex;flex-wrap:wrap;gap:8px;margin:8px 0}
.bogen label.chip{display:inline-flex;align-items:center;gap:6px;min-height:44px;padding:0 12px;border:1px solid var(--edge);border-radius:999px;background:var(--bg)}.bogen label.chip:has(input:checked){border-color:var(--accent);background:var(--accent-soft)}
.bogen select,.bogen input[type=text],.bogen input:not([type]){display:block;width:100%;box-sizing:border-box;min-height:44px;margin:4px 0 8px;font:inherit;color:var(--ink);background:var(--bg);border:1px solid var(--edge);border-radius:10px;padding:0 12px}
.bogen details{margin:8px 0 0}.bogen .knoepfe{display:flex;flex-wrap:wrap;gap:8px;margin:12px 0 0}.bogen .knoepfe button{flex:1 1 auto}.fuer{margin:4px 0 0;color:var(--muted)}form.weg{display:inline}form.weg button{min-height:44px;background:none;color:var(--muted);text-decoration:underline;font-weight:400}</style>`

// FamiliePerson is the sheet and its posts: tu setzen | weg | weissnicht | spaeter.
func FamiliePerson(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		me, email := r.Header.Get("Remote-User"), r.Header.Get("Remote-Email")
		if cfg.Familie == nil || me == "" {
			http.Redirect(w, r, KontaktePath, http.StatusSeeOther)
			return
		}
		key := r.URL.Query().Get("k")
		if n := strings.Join(strings.Fields(r.URL.Query().Get("neu")), " "); n != "" {
			key = familie.Neu + n
		}
		problem := ""
		if r.Method == http.MethodPost {
			if !fromHomes(r) {
				http.Error(w, "Das geht nur von Homes' eigener Seite.", http.StatusForbidden)
				return
			}
			r.ParseForm()
			weiter, p := familiePost(r, cfg, me, email, key)
			if p == "" {
				http.Redirect(w, r, weiter, http.StatusSeeOther)
				return
			}
			problem = p
		} else if !showOnly(w, r, texte.Von(r).T(texte.FamilieTitel)) {
			return
		}
		var bm familie.Baum
		var err error
		fetch(r, func(ctx context.Context) { bm, err = cfg.Familie.Lesen(ctx, me, email) })
		writePage(w, http.StatusOK, familieBogenSeite(r, cfg, bm, err, key, problem))
	}
}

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

// familieBogenSeite is the sheet's page for the person at key.
func familieBogenSeite(r *http.Request, cfg StartConfig, bm familie.Baum, err error, key, problem string) *strings.Builder {
	sp, esc := texte.Von(r), html.EscapeString
	b := familyHead(r, cfg, sp.T(texte.FamilieTitel), "Familie")
	b.WriteString(familieStyle + familieBogenStyle + `<nav class=pfad><a href="` + FamiliePath + `">` + esc(sp.T(texte.FamilieTitel)) + `</a></nav>`)
	if err != nil {
		b.WriteString("<h1>" + esc(sp.T(texte.FamilieTitel)) + "</h1>" + gesagt("", problem) + gesagt("", sp.T(texte.WerIstWerNicht)))
		return b
	}
	p, ok := bm.Von(key)
	if name, neu := strings.CutPrefix(key, familie.Neu); neu {
		p, ok = familie.Person{Key: key, Name: name}, name != ""
	}
	if !ok {
		b.WriteString("<h1>" + esc(sp.T(texte.FamilieTitel)) + "</h1>" + gesagt("", sp.T(texte.FamilieWeg)))
		return b
	}
	b.WriteString("<h1>" + esc(p.Name) + "</h1>")
	if p.Key == bm.Ich {
		b.WriteString(`<p class=fuer>` + esc(sp.T(texte.FamilieDu)) + `</p>`)
	} else if p.Fuer != "" {
		b.WriteString(`<p class=fuer>` + esc(fmt.Sprintf(sp.T(texte.FamilieFuerDich), p.Fuer)) + `</p>`)
	}
	b.WriteString(gesagt(familieGesagt(r, r.URL.Query().Get("gesagt")), problem))
	b.WriteString(familieLinienVon(r, bm, p))
	if bm.Ich == "" && !strings.HasPrefix(key, familie.Neu) {
		b.WriteString(`<p class=k>` + esc(sp.T(texte.FamilieErstIch)) + ` <a href="` + FamiliePath + `">` + esc(sp.T(texte.FamilieTitel)) + `</a></p>`)
	}
	b.WriteString(familieBogen(r, cfg, bm, p))
	return b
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

// familieLinienVon are p's lines, each with Entfernen.
func familieLinienVon(r *http.Request, bm familie.Baum, p familie.Person) string {
	sp, esc := texte.Von(r), html.EscapeString
	var b strings.Builder
	for _, q := range bm.Personen {
		rs := bm.Zwischen(p.Key, q.Key)
		if q.Key == p.Key || len(rs) == 0 {
			continue
		}
		if b.Len() == 0 {
			b.WriteString(`<h2>` + esc(sp.T(texte.NetzBeziehungen)) + `</h2><ul class=linien>`)
		}
		fmt.Fprintf(&b, `<li>%s <form method=post class=weg action="%s"><input type=hidden name=tu value=weg><input type=hidden name=y value="%s"><button data-laeuft="%s">%s</button></form></li>`,
			esc(fmt.Sprintf(sp.T(texte.FamilieIstVon), kontaktnetz.Worte(rs), q.Name)), esc(personPfad(p.Key)), esc(q.Key), esc(sp.T(texte.FamilieEntferntLaeuft)), esc(sp.T(texte.FamilieEntfernen)))
	}
	if b.Len() > 0 {
		b.WriteString(`</ul>`)
	}
	return b.String()
}

// familieBogen is the sheet: whom to, the role, „Genauer“, „… von jemand
// anderem“, and the buttons.
func familieBogen(r *http.Request, cfg StartConfig, bm familie.Baum, p familie.Person) string {
	sp, esc := texte.Von(r), html.EscapeString
	laeuft := esc(sp.T(texte.WerIstWerLaeuft))
	wahl := func(name, gewaehlt string, neu bool) string {
		var o strings.Builder
		o.WriteString(`<select name=` + name + `>`)
		for _, q := range bm.Waehlbar {
			if q.Key != p.Key {
				o.WriteString(personOption(r, q, gewaehlt))
			}
		}
		if neu {
			o.WriteString(`<option value=neu>` + esc(sp.T(texte.FamilieNeuOption)) + `</option>`)
		} else {
			o.WriteString(`<option value="" selected>–</option>`)
		}
		return o.String() + `</select>`
	}
	rollen := func(leer string) string {
		o := `<option value="">` + esc(leer) + `</option>`
		for _, a := range kontaktnetz.Arten {
			if a != "expartner" {
				o += `<option value="` + a + `">` + esc(kontaktnetz.Kurz(a)) + `</option>`
			}
		}
		return o
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<form method=post action="%s" class=bogen><input type=hidden name=tu value=setzen><label>%s %s</label><input name=yneu maxlength=80 autocomplete=off placeholder="%s" aria-label="%s">`,
		esc(personPfad(p.Key)), esc(fmt.Sprintf(sp.T(texte.FamilieWieZu), p.Name)), wahl("y", bm.Ich, true), esc(sp.T(texte.FamilieNeuName)), esc(sp.T(texte.FamilieNeuName)))
	b.WriteString(`<fieldset><legend>` + esc(fmt.Sprintf(sp.T(texte.FamilieIst), p.Name)) + `</legend><div class=chips>`)
	for _, a := range familieChips {
		fmt.Fprintf(&b, `<label class=chip><input type=radio name=art value=%s> %s</label>`, a, esc(kontaktnetz.Kurz(a)))
	}
	fmt.Fprintf(&b, `</div><label>%s<select name=art_mehr>%s</select></label></fieldset>`, esc(sp.T(texte.FamilieAndereRolle)), rollen("–"))
	fmt.Fprintf(&b, `<details><summary>%s</summary><p class=k>%s</p><div class=chips><label class=chip><input type=checkbox name=ex value=1> %s</label><label class=chip><input type=checkbox name=stief value=1> %s</label><label class=chip><input type=checkbox name=halb value=1> %s</label></div>`,
		esc(sp.T(texte.FamilieGenauer)), esc(sp.T(texte.FamilieGenauerHinweis)), esc(sp.T(texte.FamilieFrueher)), esc(sp.T(texte.FamilieStief)), esc(sp.T(texte.FamilieHalb)))
	fmt.Fprintf(&b, `<label>%s<select name=auch>%s</select></label><label>%s<input name=text maxlength=%d autocomplete=off placeholder="%s"></label><p class=k>%s</p></details>`,
		esc(sp.T(texte.FamilieAuch)), rollen("–"), esc(sp.T(texte.FamilieAndere)), familie.TextGrenze, esc(sp.T(texte.FamilieAnderePlatz)), esc(sp.T(texte.FamilieNurHandy)))
	fmt.Fprintf(&b, `<details><summary>%s</summary>`, esc(fmt.Sprintf(sp.T(texte.FamilieVonJemand), p.Name)))
	for _, i := range []string{"1", "2"} {
		fmt.Fprintf(&b, `<label>%s<select name=ueber%s>%s</select></label><label class=chip><input type=checkbox name=ex%s value=1> %s</label><label>%s%s</label>`,
			esc(sp.T(texte.FamilieRolle)), i, rollen("–"), i, esc(sp.T(texte.FamilieFrueher)), esc(sp.T(texte.FamilieVonWem)), wahl("von"+i, "", false))
	}
	fmt.Fprintf(&b, `<p class=k>%s</p></details><div class=knoepfe><button data-laeuft="%s">%s</button><button name=tu value=weissnicht class=leise data-laeuft="%s">%s</button><button name=tu value=spaeter class=leise data-laeuft="%s">%s</button></div></form>`,
		esc(sp.T(texte.FamilieVonBeispiel)), laeuft, esc(sp.T(texte.FamilieSpeichern)), laeuft, esc(sp.T(texte.FamilieWeissNicht)), laeuft, esc(sp.T(texte.WerIstWerSpaeter)))
	if g := cfg.Familie.Gesagt(r.Header.Get("Remote-User"), p.Key, bm.Ich); g == "weissnicht" && bm.Ich != "" {
		b.WriteString(`<p class=k>` + esc(sp.T(texte.FamilieWeissNichtGesagt)) + `</p>`)
	}
	return b.String()
}
