package pages

import (
	"context"
	"html"
	"net/http"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/gesehen"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/warten"
)

// Two lists behind Start (owner 2026-12-23, „radikal einfach“): Hören,
// what is heard behind one tile, and the gear, what is
// seldom needed — the person's own, the admins' apart, what this box
// lacks, and who is signed in. Both are modul.Katalog's rows at their Ort.
const (
	HoerenSehenPath = "/hoeren-sehen"
	ZahnradPath     = "/einstellungen"
)

// HoerenSehen is the page of „Hören“: Musik and Podcasts, each with where it
// stands, and what the person signed in heard last (owner 2026-12-25: what is
// watched has a tile of its own, Gesehen).
func HoerenSehen(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !showOnly(w, r, "Hören") {
			return
		}
		titel := texte.Von(r).T("bereich.hoeren")
		b := familyHead(r, cfg, titel)
		b.WriteString("<h1>" + html.EscapeString(titel) + "</h1>" + bereichListe(r, cfg, startDaten{}, "", eintraege(r, cfg, modul.HoerenSehen)))
		if person := r.Header.Get("Remote-User"); person != "" && cfg.Gesehen != nil && cfg.Gesehen.Buecher != nil {
			now, loc := cfg.clock()
			var k gesehen.Karte
			fetch(r, func(ctx context.Context) { k = cfg.Gesehen.Gehoert(ctx, person, now, loc) })
			b.WriteString(gesehenKarte(k))
		}
		writePage(w, http.StatusOK, b)
	}
}

// Zahnrad is the page behind Start's gear. The box's red and yellow come
// after the page, as on Start.
func Zahnrad(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !showOnly(w, r, "Die Einstellungen") {
			return
		}
		sp := texte.Von(r)
		b := familyHead(r, cfg, sp.T("zahnrad.titel"))
		b.WriteString("<h1>" + html.EscapeString(sp.T("zahnrad.titel")) + "</h1>")
		es := eintraege(r, cfg, modul.Zahnrad)
		if angemeldet(r) {
			es = append(es, modul.Eintrag{Titel: sp.T("zahnrad.zeit"), Pfad: warten.Pfad, Icon: iconAufgaben})
		}
		admins := func(e modul.Eintrag) bool { return e.Pfad == "/box" }
		s := startDaten{kept: boxGemerkt(cfg)}
		s.now, s.loc = cfg.clock()
		b.WriteString(bereichListe(r, cfg, s, "", slices.DeleteFunc(slices.Clone(es), admins)))
		if i := slices.IndexFunc(es, admins); i >= 0 {
			b.WriteString(bereichListe(r, cfg, s, sp.T("zahnrad.admins"), es[i:i+1]))
			if cfg.Laib != nil {
				b.WriteString(kachelScript + nachladen(StartBoxPath+"?nur=box", "", ""))
			}
		}
		b.WriteString(spurenKarte(r, cfg) + kontoZeile(r)) // what this box lacks, „Hier anfordern“ (ADR 0001 §10)
		writePage(w, http.StatusOK, b)
	}
}

// boxGemerkt is Laib's status as kept; nil without one.
func boxGemerkt(cfg StartConfig) *boxRead {
	if cfg.Laib == nil {
		return nil
	}
	if ready, services, err, ok := boxStatusFor(cfg.Laib).read(boxInline); ok && err == nil {
		return &boxRead{ready, services}
	}
	return nil
}

// bereichListe are areas as rows: picture, name, where each stands.
func bereichListe(r *http.Request, cfg StartConfig, s startDaten, titel string, es []modul.Eintrag) string {
	if len(es) == 0 {
		return ""
	}
	sp := texte.Von(r)
	var b strings.Builder
	b.WriteString(bereichListeStyle + `<section class="karte bereiche">`)
	if titel != "" {
		b.WriteString("<h2>" + html.EscapeString(titel) + "</h2>")
	}
	b.WriteString("<ul class=liste>")
	for _, e := range es {
		b.WriteString(`<li><svg viewBox="0 0 24 24" aria-hidden=true>` + e.Icon + `</svg><a href="` + html.EscapeString(e.Pfad) + `"><b>` + html.EscapeString(navWortIn(sp, e.Titel)) + `</b>`)
		if z := bereichZeile(r, cfg, s, e.Pfad); z.says != "" {
			b.WriteString(`<small` + map[bool]string{true: ` class=warn`}[z.warn] + `>` + html.EscapeString(z.says) + `</small>`)
		}
		b.WriteString("</a></li>")
	}
	return b.String() + "</ul></section>"
}

// kopfKnoepfe are the two round buttons in Start's head, as in the app: the
// microphone, which listens in place where Homes can hear (owner
// 2026-12-06, a tile until 2026-12-23), and the gear, orange while the
// backup behind it wants a look.
func kopfKnoepfe(r *http.Request, cfg StartConfig, s startDaten) string {
	sp := texte.Von(r)
	knopf := func(klasse, pfad, wort, daten, icon, innen string) string {
		return `<a class="` + klasse + `" href="` + pfad + `"` + daten + ` aria-label="` + html.EscapeString(wort) + `"><svg viewBox="0 0 24 24" aria-hidden=true>` + icon + `</svg>` + innen + `</a>`
	}
	mikro, script := "", ""
	if m, ok := cfg.Module.Eins("sprechen"); ok && m.An() {
		daten := ""
		if cfg.Bote != nil && canHear(cfg) {
			daten, script = " data-hoeren"+sprechenDaten(), sprechenScript
		}
		mikro = knopf("kopf mikro", "/sprechen", sp.T("modul.sprechen"), daten, iconSprechen, "<small></small>")
	}
	rad := "kopf rad"
	if s.kept != nil && sicherungZeile(s.kept, s.now, s.loc).warn {
		rad += " warn"
	}
	return kopfStyle + mikro + knopf(rad, ZahnradPath, sp.T("zahnrad.titel"), "", iconZahnrad, "") + script
}

const kopfStyle = `<style>.marke>div{flex:1;min-width:0}.marke .kopf{position:relative;display:flex;flex-direction:column;align-items:center;justify-content:center;min-width:44px;min-height:44px;border-radius:var(--radius-m);color:var(--muted);text-decoration:none}
.marke .kopf+.kopf{margin-left:-8px}.marke .kopf svg{width:26px;height:26px;fill:none;stroke:currentColor;stroke-width:1.8;stroke-linecap:round;stroke-linejoin:round}.marke .mikro{color:var(--accent)}.marke .kopf small{font-size:.72rem;max-width:7rem;text-align:center}.marke .kopf small:empty{display:none}
.marke .rad.warn::after{content:"";position:absolute;top:6px;right:6px;width:9px;height:9px;border-radius:50%;background:var(--warn)}</style>`

const bereichListeStyle = `<style>.bereiche .liste li{display:flex;align-items:center;gap:14px;min-height:56px}.bereiche .liste svg{width:24px;height:24px;flex:none;fill:none;stroke:var(--accent);stroke-width:1.8;stroke-linecap:round;stroke-linejoin:round}
.bereiche .liste a{flex:1;min-width:0}.bereiche .liste b{display:block;font-weight:600}.bereiche .liste small{display:block;color:var(--muted);font-size:.82rem}.bereiche .liste small.warn{color:var(--warn);font-weight:600}</style>`
