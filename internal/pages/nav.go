package pages

import (
	"cmp"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/texte"
)

// The family's selection (ADR 0001 §13; owner 2026-12-06: „wie in der
// App“): Start's „Alles auf einen Blick“ is the way to every area, a tile
// each, built from modul.Katalog; there is no bar, no Haushalt pills and no
// Mehr, and every other page leads back to Start (zurueckZuStart). Each
// entry is the core's (kern) or a module's (Nav); a module's is there while
// the module is on. Every page is in exactly one place.

// The icons, 24×24, stroked.
const (
	iconGeraete      = `<rect x="4" y="4" width="7" height="7" rx="1.5"/><rect x="13" y="4" width="7" height="7" rx="1.5"/><rect x="4" y="13" width="7" height="7" rx="1.5"/><rect x="13" y="13" width="7" height="7" rx="1.5"/>`
	iconKalender     = `<rect x="4" y="5" width="16" height="15" rx="2"/><path d="M4 10h16M9 3v4M15 3v4"/>`
	iconKontakte     = `<circle cx="12" cy="8" r="4"/><path d="M4 20a8 6 0 0 1 16 0z"/>`
	iconEinkauf      = `<path d="M5 6h15l-2 9H7zM5 6L4 3H2"/><circle cx="9" cy="20" r="1.2"/><circle cx="17" cy="20" r="1.2"/>`
	iconNotizen      = `<path d="M4 7h16M4 12h16M4 17h10"/>`
	iconEnergie      = `<path d="M13 3L5 13.5h6L10 21l8-10.5h-6z"/>`
	iconDokumente    = `<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"/><path d="M14 3v5h5M9 13h6M9 17h6"/>`
	iconPlatte       = `<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="2.5"/>`
	iconDiscogs      = `<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>`
	iconPodcasts     = `<circle cx="12" cy="11" r="2"/><path d="M8.5 15a5 5 0 1 1 7 0M6 18a8.5 8.5 0 1 1 12 0M12 13v8"/>`
	iconSprechen     = `<rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5 11a7 7 0 0 0 14 0M12 18v3"/>`
	iconGesehen      = `<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/>`
	iconMusik        = `<path d="M9 18V5l11-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="17" cy="16" r="3"/>`
	iconDaten        = `<path d="M4 5h16v11H9l-5 4z"/><path d="M12 7.5v5M9.5 10L12 12.5 14.5 10"/>`
	iconStandort     = `<path d="M12 21s-6-5.5-6-11a6 6 0 0 1 12 0c0 5.5-6 11-6 11z"/><circle cx="12" cy="10" r="2.2"/>`
	iconNetzlaufwerk = `<path d="M3 6.5A1.5 1.5 0 0 1 4.5 5H9l2 2.5h8.5A1.5 1.5 0 0 1 21 9v8.5a1.5 1.5 0 0 1-1.5 1.5h-15A1.5 1.5 0 0 1 3 17.5z"/>`
	iconAufgaben     = `<path d="M9 11l2 2 4-4"/><rect x="4" y="4" width="16" height="16" rx="3"/>`
	iconArchiv       = `<rect x="3" y="4" width="18" height="5" rx="1.5"/><path d="M5 9v10a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V9M10 13h4"/>`
	iconApps         = `<rect x="4" y="4" width="16" height="16" rx="3"/><path d="M10 14l6-6M11 8h5v5"/>`
	iconZahnrad      = `<circle cx="12" cy="12" r="3.2"/><path d="M12 2.8v3M12 18.2v3M2.8 12h3M18.2 12h3M5.5 5.5l2.1 2.1M16.4 16.4l2.1 2.1M18.5 5.5l-2.1 2.1M7.6 16.4l-2.1 2.1"/><circle cx="12" cy="12" r="6.4"/>`
	iconBox          = `<rect x="3" y="7" width="18" height="12" rx="2"/><path d="M3 11h18M8 15h2"/>`
)

// bild is each area's picture by its icon key (modul.Katalog); an area
// the web shows no tile for (the phone's own) has none here.
var bild = map[string]string{"geraete": iconGeraete, "kalender": iconKalender, "kontakte": iconKontakte, "einkauf": iconEinkauf, "notizen": iconNotizen,
	"energie": iconEnergie, "dokumente": iconDokumente, "platte": iconPlatte, "discogs": iconDiscogs, "podcasts": iconPodcasts, "sprechen": iconSprechen,
	"fotos":   `<rect x="3" y="5" width="18" height="14" rx="2"/><circle cx="9" cy="10" r="1.8"/><path d="M4 18l5-5 4 4 3-3 4 4"/>`,
	"hoeren":  `<path d="M4 14v-2a8 8 0 0 1 16 0v2"/><rect x="3" y="14" width="4" height="6" rx="1.5"/><rect x="17" y="14" width="4" height="6" rx="1.5"/>`,
	"gesehen": iconGesehen, "musik": iconMusik, "daten": iconDaten, "standort": iconStandort, "netzlaufwerk": iconNetzlaufwerk, "aufgaben": iconAufgaben,
	"archiv": iconArchiv, "box": iconBox, "apps": iconApps}

// navWort is an entry's word by its German title, which stays the entry's
// key: the page it marks, its tab (owner 2026-11-18: the reader's language).
var navWort = func() map[string]texte.ID {
	m := map[string]texte.ID{}
	for _, b := range modul.Katalog {
		m[texte.T(texte.ID(b.Wort))] = texte.ID(b.Wort)
	}
	return m
}()

// navWortIn is a title in sp; a title without a word (a plugin's) as it is.
func navWortIn(sp texte.Sprache, titel string) string {
	if id, ok := navWort[titel]; ok {
		return sp.T(id)
	}
	return titel
}

// angemeldet: someone is signed in (Authelia names them).
func angemeldet(r *http.Request) bool { return r.Header.Get("Remote-User") != "" }

// eintrag is an area of modul.Katalog as the web lists it, for who may see it.
func eintrag(b modul.Bereich) modul.Eintrag {
	fuer := map[modul.Wer]func(*http.Request) bool{modul.Angemeldet: angemeldet, modul.NurAdmins: isAdmin}[b.Wer]
	return modul.Eintrag{Titel: texte.T(texte.ID(b.Wort)), Pfad: b.Pfad, Icon: bild[b.Icon], Ort: b.Ort, Rang: modul.Rang(b.ID), Fuer: fuer}
}

// Nav is a module's entries in the family's selection (ADR 0001 §1, §13):
// its areas in modul.Katalog that have a page; none for a module without one.
func Nav(name string) (out []modul.Eintrag) {
	for _, b := range modul.Katalog {
		if b.Modul == name && b.Pfad != "" {
			out = append(out, eintrag(b))
		}
	}
	return out
}

// kern are the core's entries (modul.Katalog's without a module that the
// web lists), who may see each by its Wer; one that stands for an app key
// (the archive, Apps) comes from what brings it.
func kern() (out []modul.Eintrag) {
	for _, b := range modul.Katalog {
		if b.Modul == "" && b.Ort != modul.Nirgends && b.Pfad != "" && b.Mehr == "" {
			out = append(out, eintrag(b))
		}
	}
	return out
}

// eintraege are the entries at o this person sees on this box: the
// core's, the viewer's plugins' (homes ADR 0003) and those of the modules
// on; without a module list, the core's and the plugins'.
func eintraege(r *http.Request, cfg StartConfig, o modul.Ort) []modul.Eintrag {
	es := append(kern(), pluginEintraege(r, cfg)...)
	if cfg.AppsURL != "" { // Laib's list of the box's pages and apps, on its own name (laib Ablauf L-164)
		es = append(es, modul.Eintrag{Titel: texte.T("bereich.apps"), Pfad: cfg.AppsURL + "/", Icon: iconApps, Ort: modul.Zahnrad, Rang: modul.Rang("apps"), Fuer: angemeldet})
	}
	if o == modul.Kachel && len(cfg.Module.Eintraege(r, modul.HoerenSehen, es...)) == 0 { // nothing to hear or watch: no empty tile
		es = slices.DeleteFunc(es, func(e modul.Eintrag) bool { return e.Pfad == HoerenSehenPath })
	}
	return cfg.Module.Eintraege(r, o, es...)
}

// zeichenFarbe is an area's colour in its sign (gestaltung ADR 0002, 7), as the app's KachelIcon; the rest is Homes' green.
var zeichenFarbe = map[string]string{
	"netzlaufwerk": "paper", "dokumente": "paper", "notizen": "paper", "archiv": "paper", "einkauf": "shop", "rezepte": "shop",
	"kontakte": "people", "familie": "people", "standort": "people", "gesehen": "watch", "hoeren": "listen",
	"musik-fuer-dich": "listen", "musik": "listen", "platte": "listen", "discogs": "listen", "podcasts": "listen",
}

// zurueckZuStart opens the head of every family page but Start (gestaltung
// ADR 0002, 1): the way back to Start, where every area is, and the area's
// sign; writePage puts the page's h1 beside it. From outside (a bookmark, an
// icon, a message) Homes' mark stands above it.
func zurueckZuStart(r *http.Request) string {
	b, start := bereichAn(r.URL.Path), html.EscapeString(texte.Von(r).T(texte.NavStart))
	gross, heim := "", ""
	if u, err := url.Parse(r.Referer()); err != nil || u.Host != r.Host {
		gross, heim = " large", `<span class=home aria-hidden=true>`+markeBild+`Homes</span>`
	}
	return `<header class="head` + gross + `">` + heim + `<nav class=zurueck aria-label="` + start + `"><a href=/start aria-label="` + start + `">←</a></nav>` +
		`<svg class="sign ` + zeichenFarbe[b.ID] + `" viewBox="0 0 24 24" aria-hidden=true>` + cmp.Or(bild[map[bool]string{true: "einkauf"}[b.ID == "rezepte"]], bild[b.Icon], iconZahnrad) + `</svg></header>`
}

// bereichAn is the area whose page, or a page below it, is at pfad; the longest match.
func bereichAn(pfad string) (b modul.Bereich) {
	for _, k := range modul.Katalog {
		if k.Pfad != "" && len(k.Pfad) > len(b.Pfad) && (pfad == k.Pfad || strings.HasPrefix(pfad, k.Pfad+"/")) {
			b = k
		}
	}
	return b
}

// kontoZeile is Start's last line, quiet: who is signed in and Abmelden,
// the way to another account (haus#61); none without a person.
func kontoZeile(r *http.Request) string {
	u := r.Header.Get("Remote-User")
	if u == "" {
		return ""
	}
	sp := texte.Von(r)
	return `<p class=konto>` + html.EscapeString(sp.T(texte.NavAngemeldet)) + ` <span class=wer>` + html.EscapeString(u) + `</span> · <a href=/abmelden>` +
		html.EscapeString(sp.T(texte.NavAbmelden)) + `</a></p>`
}
