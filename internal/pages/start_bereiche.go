package pages

import (
	"cmp"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/texte"
)

// Alles auf einen Blick on Start (owner 2026-12-06: „wie in der App“): every
// area this person can open on this box as a tile, in modul.Katalog's
// order, each with one line of where it stands — the line the app gets
// for it (/napi/einrichtung "bereiche": Dokumente, Dein Archiv), Mehr's
// old line (Musik, Podcasts, Discogs, Netzlaufwerk), a plugin's own, and
// what moved here from Start (Heute onto Kalender, the energy onto
// Energie, the box's backup onto Meine Daten, its red and yellow onto
// Box, after the page). There is no bar and no Mehr any more: this grid is the way to every
// area, and each page leads back to Start.

// saysTileStumm is a tile's line while its backend does not answer.
const saysTileStumm = "antwortet gerade nicht"

// kachelZeile is a tile's line and whether it wants attention (orange).
type kachelZeile struct {
	says string
	warn bool
}

// bereicheKarte is the grid; "" for a box with no area.
func bereicheKarte(r *http.Request, cfg StartConfig, s startDaten) string {
	es := eintraege(r, cfg, modul.Kachel)
	if len(es) == 0 {
		return ""
	}
	sp := texte.Von(r)
	var b strings.Builder
	b.WriteString(bereicheStyle + `<section class="karte bereiche" aria-labelledby=karte-bereiche><h2 id=karte-bereiche>` + html.EscapeString(sp.T(texte.StartBereiche)) + `</h2><ul class=raster>`)
	for _, e := range es {
		z := bereichZeile(r, cfg, s, e.Pfad)
		hoert := e.Pfad == "/sprechen" && cfg.Bote != nil && canHear(cfg) // the tile listens in place (owner 2026-12-06)
		b.WriteString(`<li><a href="` + html.EscapeString(e.Pfad) + `"` + map[bool]string{true: ` data-hoeren` + sprechenDaten()}[hoert] + `><svg viewBox="0 0 24 24" aria-hidden=true>` + e.Icon + `</svg><span class=name>` + html.EscapeString(navWortIn(sp, e.Titel)) + `</span>`)
		if z.says != "" {
			b.WriteString(`<small` + map[bool]string{true: ` class=warn`}[z.warn] + `>` + html.EscapeString(z.says) + `</small>`)
		}
		b.WriteString(`</a></li>`)
	}
	b.WriteString(`</ul></section>`)
	if strings.Contains(b.String(), "data-hoeren") {
		b.WriteString(sprechenScript)
	}
	return b.String()
}

// bereichZeile is the line of the area at pfad for this person; none where
// there is nothing cheap to say. Start never waits for Laib: the box's lines
// are from its status as kept.
func bereichZeile(r *http.Request, cfg StartConfig, s startDaten, pfad string) kachelZeile {
	switch pfad {
	case "/kalender":
		if s.evErr != nil || s.todoErr != nil { // in its log; the tile says it plainly
			return kachelZeile{says: saysTileStumm}
		}
		return kachelZeile{says: kalenderZeile(s)}
	case "/energie":
		if s.haErr == nil {
			return kachelZeile{says: EnergieKurz(r.Context(), cfg, s.states)}
		}
	case "/meine-daten":
		if s.kept != nil {
			return sicherungZeile(s.kept, s.now, s.loc)
		}
	case "/sprechen":
		return kachelZeile{says: fmt.Sprintf(texte.Von(r).T(texte.StartSprechen), assistent.Name())}
	case StandortPath:
		if user := r.Header.Get("Remote-User"); user != "" && cfg.Reitti != nil {
			_, stand := Zeile(cfg, user, pfad)
			return kachelZeile{says: stand}
		}
	}
	if id := bereichID(pfad); s.zeilen[id] != "" {
		return kachelZeile{says: s.zeilen[id]}
	}
	return kachelZeile{says: cmp.Or(pluginStart(r, cfg, pfad), bereichStand(r, cfg, pfad))}
}

// bereichID is the catalog's id of the area at pfad: the key of the app's lines.
func bereichID(pfad string) string {
	for _, b := range modul.Katalog {
		if b.Pfad == pfad {
			return b.ID
		}
	}
	return ""
}

// pluginStart is a plugin's line on its tile: its Start card's, else its
// own line (homes ADR 0003; owner 2026-12-06: the card moved onto the tile).
func pluginStart(r *http.Request, cfg StartConfig, pfad string) string {
	for _, s := range cfg.Plugins.Gemerkt(r.Header.Get("Remote-User")) {
		if s.Link == pfad && !s.Still && s.Start != nil && s.Start.Zeile != "" {
			return s.Start.Zeile
		}
	}
	return pluginZeile(r, cfg, pfad)
}

// sicherungZeile is the box's backup on the Meine Daten tile (owner 2026-12-06:
// the banner „Eure Daten sind seit 3 Tagen nicht gesichert.“ moved here),
// orange while it is not done or older than three days.
func sicherungZeile(kept *boxRead, now time.Time, loc *time.Location) kachelZeile {
	lb := kept.ready.LastBackup
	at, _ := time.Parse(time.RFC3339, lb.At)
	switch {
	case !lb.OK || lb.Repos < 1 || at.IsZero():
		return kachelZeile{"Noch nicht gesichert", true}
	case now.Sub(at) > 72*time.Hour:
		return kachelZeile{"Seit " + strconv.Itoa(int(now.Sub(at)/(24*time.Hour))) + " Tagen nicht gesichert", true}
	case lb.OnlyOnDataDisk || lb.Repos < 2: // haus#173: one place is not „gesichert“, the copy off the box is missing
		return kachelZeile{"Nur hier im Haus gesichert", false}
	}
	return kachelZeile{"Gesichert " + backupWords(at, now, loc), false}
}

// boxZeile is the admins' Box tile: its red and yellow, the services' and
// the findings', as /box counts them (owner 2026-12-06: „Box: 1 rot · 2
// gelb“ moved here from Braucht dich), orange with a red one. It comes
// with StartBoxPath, which reads the findings; Start does not wait for them.
func boxZeile(services []laib.Service, befunde laib.Befunde) kachelZeile {
	count := map[string]int{}
	notGreen(services, befunde, func(class string, _ *laib.Service, _ *laib.Finding) { count[class]++ })
	var says []string
	for _, class := range []string{"rot", "gelb"} {
		if count[class] > 0 {
			says = append(says, strconv.Itoa(count[class])+" "+class)
		}
	}
	return kachelZeile{strings.Join(says, " · "), count["rot"] > 0}
}

// bereicheStyle: three tiles a row, as the app's grid; four on a wider window.
const bereicheStyle = `<style>.karte.bereiche ul.raster{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:8px;background:none;border:0;border-radius:0}
.karte.bereiche .raster li{border:0;padding:0}.karte.bereiche .raster a{display:flex;flex-direction:column;align-items:center;justify-content:flex-start;gap:4px;height:100%;min-height:88px;padding:12px 6px;border-radius:16px;background:var(--card);color:var(--ink);text-decoration:none;text-align:center;font-size:.85rem;line-height:1.25}
.karte.bereiche .raster a::after{display:none}.karte.bereiche svg{width:24px;height:24px;fill:none;stroke:var(--accent);stroke-width:1.8;stroke-linecap:round;stroke-linejoin:round}
.karte.bereiche .name{font-weight:600;overflow-wrap:anywhere}.karte.bereiche small{display:block;color:var(--muted);font-size:.72rem;overflow-wrap:anywhere}.karte.bereiche small.warn{color:var(--warn);font-weight:600}
.karte.bereiche .raster a.an{background:var(--accent-soft)}.karte.bereiche .raster a.an svg{fill:var(--accent)}.karte.bereiche .raster a.an small{color:var(--accent);font-variant-numeric:tabular-nums}
@media (min-width:600px){.karte.bereiche ul.raster{grid-template-columns:repeat(4,minmax(0,1fr))}}</style>`
