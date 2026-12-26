package pages

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/discogs"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/musik"
	"github.com/mdopp/homes/internal/texte"
)

// Musik is managing the household's music (owner 2026-11-04: „Musik verwalten“, not what is
// playing; „nur Dateien darstellen, aber nichts Komplexes“): how music gets in — shared from
// the phone to Homes (POST /napi/musik), or laid into the inbox on the network drive — and
// one list of the files and what laib's importer (beets) made of them; then the records.
const MusikPath = "/musik"

// Musik is the page and its POSTs (tun=nochmal, loeschen, zurueckholen).
func Musik(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case cfg.MusicInbox == "" || r.URL.Path != MusikPath:
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/start", "Zur Startseite"}.write(w, r, cfg)
		case r.Method == http.MethodPost:
			musikTun(w, r, cfg)
		case showOnly(w, r, "Musik"):
			writeMusik(w, r, cfg, "", "")
		}
	}
}

// writeMusik is the page, with what was just done and its Rückgängig (haus#174): Hinzufügen
// with the files under it, Platten, and one's Discogs quiet at the end.
func writeMusik(w http.ResponseWriter, r *http.Request, cfg StartConfig, said, undo string) {
	ctx, cancel := context.WithTimeout(r.Context(), backendWait)
	defer cancel()
	cfg.eingang().KorbLeeren()
	b := familyHead(r, cfg, texte.Von(r).Titel("musik"))
	b.WriteString(musikStyle + keyHintStyle + "<h1>" + html.EscapeString(texte.Von(r).Titel("musik")) + "</h1>")
	if said != "" {
		b.WriteString("<div class=gut role=status><span class=punkt></span><p>" + html.EscapeString(said) + "</p>")
		if undo != "" {
			b.WriteString(musikUndoForm(undo))
		}
		b.WriteString("</div>")
	}
	b.WriteString(musikDazu(ctx, r, cfg) + musikPlatten(ctx, r, cfg))
	writePage(w, http.StatusOK, b)
}

// eingang is the music's inbox, the same for the page and the app (internal/musik).
func (cfg StartConfig) eingang() *musik.Eingang {
	return &musik.Eingang{Dir: cfg.MusicInbox, Laib: cfg.Laib, Korb: cfg.Papierkorb, Loc: cfg.Loc, Now: cfg.Now}
}

// musikDazu is Hinzufügen: how music gets in, from the phone and, with the network drive,
// from a computer at home; under it one list of the files: being sorted in (the page looks
// again every ten seconds meanwhile), not sorted in with beets' reason and „Noch einmal
// einsortieren“ and „Löschen“ on its row, and the last week's done.
func musikDazu(ctx context.Context, r *http.Request, cfg StartConfig) string {
	var b strings.Builder
	b.WriteString(`<section class="karte musik-dazu" aria-labelledby=m-h><h2 id=m-h>` + html.EscapeString(texte.Von(r).T(texte.MusikDazu)) +
		`</h2><div class=wie><p>` + html.EscapeString(texte.Von(r).T(texte.MusikHandy)) + `</p>`)
	if cfg.Samba != nil {
		b.WriteString(`<p>` + strings.Replace(html.EscapeString(texte.Von(r).T(texte.MusikComputer)), "Netzlaufwerk", `<a href=`+netzlaufwerkPath+`>Netzlaufwerk</a>`, 1) + `</p>`)
	}
	b.WriteString(`</div><ul class=musik-liste>`)
	wartet := false
	for _, z := range cfg.eingang().Zeilen(ctx, texte.Von(r), r.Header.Get("Remote-User"), isAdmin(r)) {
		wartet = wartet || z.Stand == musik.Wartet
		b.WriteString(`<li><span class="punkt ` + map[string]string{musik.Wartet: "gelb", musik.Nicht: "rot"}[z.Stand] + `"></span><div><span class=name>` + html.EscapeString(z.Name) + `</span><span class=k>` + html.EscapeString(z.Text) + `</span>`)
		if z.Stand == musik.Nicht { // owner 2026-11-05: the way out on its row
			hidden := `<input type=hidden name=lauf value="` + html.EscapeString(z.Lauf) + `"><input type=hidden name=name value="` + html.EscapeString(z.Name) + `">`
			b.WriteString(`<div class=musik-tun><form method=post action=` + MusikPath + `><input type=hidden name=tun value=nochmal>` + hidden + `<button data-laeuft="Legt zurück …">Noch einmal einsortieren</button></form>`)
			if z.Loeschen {
				b.WriteString(`<form method=post action=` + MusikPath + ` data-frage="„` + html.EscapeString(z.Name) + `“ endgültig löschen?"><input type=hidden name=tun value=loeschen>` + hidden + `<button class=weg data-laeuft="Löscht …">Löschen</button></form>`)
			}
			b.WriteString(`</div>`)
		}
		b.WriteString(`</div></li>`)
	}
	b.WriteString(`</ul>`)
	if wartet {
		b.WriteString(`<span hidden data-auffrischen=10></span>`)
	}
	b.WriteString(`</section>`)
	return b.String()
}

// musikTun does what a row's button asks (nochmal, loeschen, and its Rückgängig zurueckholen).
func musikTun(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	r.ParseForm()
	ctx, cancel := context.WithTimeout(r.Context(), backendWait)
	defer cancel()
	e, person := cfg.eingang(), r.Header.Get("Remote-User")
	var satz, undo string
	err := error(&musik.Nein{Code: http.StatusBadRequest, Satz: "Diese Datei gibt es hier nicht."})
	switch lauf, name := r.PostForm.Get("lauf"), r.PostForm.Get("name"); r.PostForm.Get("tun") {
	case "zurueckholen": // haus#174
		satz, err = e.Zurueckholen(person, r.PostForm.Get("id"))
	case "nochmal":
		satz, err = e.Nochmal(person, lauf, name)
	case "loeschen":
		satz, undo, err = e.Loeschen(ctx, person, isAdmin(r), lauf, name)
	}
	if n := (*musik.Nein)(nil); errors.As(err, &n) {
		http.Error(w, n.Satz, n.Code)
		return
	}
	writeMusik(w, r, cfg, satz, undo)
}

// The ways on from the music, by musik.Link.Art.
const (
	linkPlatte    = "platte"
	linkWuensche  = "wunschliste"
	linkVerbinden = "discogs-verbinden"
	linkVerbunden = "discogs"
)

// MusikLinks are the records' ways on for the person (owner 2026-10-26: Platte erfassen and
// Discogs belong under Musik; 2026-11-04: by whether one's Discogs is connected). Connected:
// Platte erfassen, and one's Discogs; not: the way to connect it and what it brings. The music
// wish list with its open wishes either way: it is Homes' own, Discogs only adds the wantlist.
func MusikLinks(ctx context.Context, cfg StartConfig, t texte.Sprache, person string) (out []musik.Link) {
	k, connected := discogs.Konto{}, false
	if cfg.Discogs != nil {
		k, connected = cfg.Discogs.Konto(person)
	}
	if connected {
		out = append(out, musik.Link{Art: linkPlatte, Titel: t.T(texte.MusikPlatteErfassen), Pfad: PlattePath})
	}
	if cfg.Wuensche != nil {
		wish := t.T(texte.MusikWunschliste)
		if items, err := cfg.Wuensche.Listen.Andere(einkauf.MusikListe).Lesen(ctx); err == nil {
			open := 0
			for _, it := range items {
				open += map[bool]int{false: 1}[it.Done]
			}
			wish += " · " + strconv.Itoa(open)
		}
		out = append(out, musik.Link{Art: linkWuensche, Titel: wish, Pfad: EinkaufPath + "?liste=" + einkauf.MusikListe.ID()})
	}
	if connected {
		out = append(out, musik.Link{Art: linkVerbunden, Titel: fmt.Sprintf(t.T(texte.MusikDiscogsVerbunden), k.Name), Pfad: DiscogsPath})
	} else if cfg.Discogs != nil {
		out = append(out, musik.Link{Art: linkVerbinden, Titel: t.T(texte.MusikDiscogsVerbinden), Text: t.T(texte.MusikDiscogsBringt), Pfad: DiscogsPath})
	}
	return out
}

// musikPlatten is Platten: [MusikLinks], one's connected Discogs quiet at the page's end;
// without the household's Discogs app, for an admin the way to its keys.
func musikPlatten(ctx context.Context, r *http.Request, cfg StartConfig) string {
	var in, ende string
	for _, l := range MusikLinks(ctx, cfg, texte.Von(r), r.Header.Get("Remote-User")) {
		titel, a := html.EscapeString(l.Titel), `<a href=`+l.Pfad+`>`
		switch l.Art {
		case linkPlatte:
			in += `<p class=wege><a class=knopf href=` + l.Pfad + `>` + titel + `</a></p>`
		case linkWuensche:
			in += `<p class=stand><a href="` + l.Pfad + `">` + titel + `</a></p>`
		case linkVerbinden:
			in += `<p class=ruhig><span class="punkt grau"></span><span>` + a + titel + `</a> – ` + html.EscapeString(l.Text) + `</span></p>`
		case linkVerbunden:
			ende = `<p class=ruhig><span class=punkt></span>` + a + titel + `</a></p>`
		}
	}
	if cfg.Discogs == nil && isAdmin(r) {
		in += keyHint(r, cfg, "Discogs", saysDiscogsEnables, publicBase(r, cfg)+MusikPath, discogsKeys)
	}
	if in == "" {
		return ""
	}
	return `<section class="karte musik-platten" aria-labelledby=m-p><h2 id=m-p>` + html.EscapeString(texte.Von(r).T(texte.MusikPlatten)) + `</h2>` + in + `</section>` + ende
}

// musikStyle: Start's tiles' look (homes-android#245) — no outlines, the card's colour, round
// corners — for the how and the files; a file's state in a dot and a quiet line.
const musikStyle = `<style>.musik-dazu .wie{padding:14px 16px;border-radius:var(--radius-m);background:var(--card)}.musik-dazu .wie p{margin:0}.musik-dazu .wie p+p{margin-top:8px}.musik-dazu .wie a{color:var(--accent)}
.karte ul.musik-liste{display:grid;gap:8px;margin:10px 0 0;background:none;border:0;border-radius:0}.karte .musik-liste li{display:flex;gap:10px;padding:12px 14px;border:0;border-radius:var(--radius-m);background:var(--card)}
.musik-liste li>div{min-width:0}.musik-liste .name{display:block;font-weight:600;overflow-wrap:anywhere}.punkt.rot{background:var(--bad)}.musik-liste .punkt:not(.gelb):not(.rot){background:var(--ok)}
.musik-tun{display:flex;flex-wrap:wrap;gap:8px;margin:10px 0 0}.musik-tun form{margin:0}.musik-tun .weg{background:var(--bad-soft);color:var(--bad)}
.musik-platten .stand{margin:12px 2px 0}.musik-platten .stand a{color:var(--accent)}.musik-platten .ruhig{margin:12px 2px 0}.musik-platten .ruhig a{color:var(--accent)}</style>`

func musikUndoForm(id string) string {
	return `<form method=post action=` + MusikPath + `><input type=hidden name=tun value=zurueckholen><input type=hidden name=id value=` + id +
		`><button data-laeuft="Holt zurück …">Rückgängig</button></form>`
}
