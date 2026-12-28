package pages

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/warten"
)

// fd is a word of the page in the reader's language.
func fd(r *http.Request) func(string) string {
	return func(id string) string { return texte.Von(r).T(texte.ID("fuer-dich." + id)) }
}

// spaeterTage is „Später“: one tap, four weeks.
const spaeterTage = 28

// zeitTeilen parts the rows into what is there now, in the page's order,
// and what the viewer put away.
func zeitTeilen(r *http.Request, cfg StartConfig, as []aufgabe) (zeit, weg []aufgabe) {
	now, _ := cfg.clock()
	fort := cfg.Weg.Von(r.Header.Get("Remote-User"), now)
	for _, a := range as {
		switch {
		case a.erledigt:
		case a.bis != "" || fort[a.schluessel()] != "":
			weg = append(weg, a)
		default:
			zeit = append(zeit, a)
		}
	}
	slices.SortStableFunc(zeit, func(a, b aufgabe) int { return a.rang() - b.rang() })
	return zeit, weg
}

// schuetzt are the words of what keeps the household's data: a second disk,
// a copy outside the house, the second factor.
var schuetzt = regexp.MustCompile(`(?i)sicherung|backup|festplatte|spiegel|wiederherstell|zweite[rn]? faktor|verschlüssel`)

// rang is a row's place in „Wenn du mal Zeit hast“: what protects the
// household's data first, an app's setup last.
func (a aufgabe) rang() int {
	switch {
	case schuetzt.MatchString(a.titel + " " + a.warum + " " + a.fertigWenn):
		return 0
	case a.modul != "":
		return 9
	}
	return a.art
}

// fuerDichLesen is the page's two parts for the viewer, what she put away,
// and a sentence for each source that did not answer.
func fuerDichLesen(r *http.Request, cfg StartConfig) (st warten.Stand, zeit, weg []aufgabe, stumm []string) {
	user, sp := r.Header.Get("Remote-User"), texte.Von(r)
	var l laibTeil
	var lerr error
	var pflege []warten.Eintrag
	reads := []func(context.Context){func(ctx context.Context) { cfg.Einrichtung.Pruefen(ctx, user) }, // a module's own check (Jellyfin)
		func(ctx context.Context) { st = cfg.Wartet.Fuer(ctx, sp, user, isAdmin(r)) }, func(context.Context) { l, lerr = aufgabenLesen(r, cfg, false) }}
	if isAdmin(r) {
		reads = append(reads, func(ctx context.Context) { pflege = cfg.Wartet.Pflege(ctx, sp) })
	}
	fetch(r, reads...)
	stumm = st.Stumm
	if lerr != nil && !errors.Is(lerr, laib.ErrNoTool) {
		stumm = append(stumm, sp.T(saysAufgabenNicht))
	}
	for _, p := range l.plugins {
		if p.Still {
			stumm = append(stumm, fmt.Sprintf(sp.T("fuer-dich.stumm.dienst"), p.Name))
		}
	}
	alle := aufgabenListe(r, cfg, l)
	for _, e := range pflege {
		alle = append(alle, aufgabe{titel: e.Titel, warum: e.Warum, href: e.Link, extern: fd(r)("ansehen"), art: artEinrichten, name: e.ID})
	}
	zeit, weg = zeitTeilen(r, cfg, alle)
	return st, zeit, weg, stumm
}

// schluessel names a row for „Später“ and „Nicht nötig“.
func (a aufgabe) schluessel() string {
	if a.modul != "" {
		return "modul-" + a.modul
	}
	return cmp.Or(a.name, a.titel)
}

// entscheidenWort is an item's one button, by where it leads.
var entscheidenWort = map[string]string{warten.Entscheidung: "oeffnen", warten.Frage: "antworten", warten.Pruefung: "ansehen", warten.Anfrage: "beantworten"}

// fuerDichTat does what a button of the page or the app says: a stuck card
// goes on or ends, a thing for another day is done, put off, put away or
// taken back. nein: why it did not, "" when it did.
func fuerDichTat(r *http.Request, cfg StartConfig, tun, name string, id int) (nein string, code int) {
	user := r.Header.Get("Remote-User")
	ctx, cancel := context.WithTimeout(r.Context(), aufgabeWait)
	defer cancel()
	var err error
	switch {
	case tun == "weiter" || tun == "beenden":
		if !isAdmin(r) || cfg.Wartet == nil || cfg.Wartet.Brett == nil {
			return texte.Von(r).T("seite.admins"), http.StatusForbidden
		}
		err = auftragTun(ctx, cfg.Wartet.Brett, name, tun)
	case tun == "herein" || tun == "hinaus":
		if !isAdmin(r) || cfg.Gaeste == nil {
			return texte.Von(r).T("seite.admins"), http.StatusForbidden
		}
		if _, err = gastTuer(r, cfg, tun, name); errors.Is(err, gast.ErrWeg) || errors.Is(err, gast.ErrVorbei) {
			return texte.Von(r).T("gaeste.fehler.fremd"), http.StatusNotFound
		}
	case !slices.Contains([]string{"spaeter", "nicht", "zurueck", "erledigt"}, tun), len(name) > 200, id <= 0 && (name == "" || tun == "erledigt" || cfg.Weg == nil), id > 0 && cfg.Laib == nil:
		return "Das geht hier nicht.", http.StatusBadRequest
	case id > 0:
		if nein, code := aufgabeDarf(ctx, cfg.Laib, id, user, isAdmin(r)); nein != "" {
			return nein, code
		}
		if err = laibTun(ctx, cfg, id, user, tun); err != nil {
			return aufgabeProblem(err)
		}
	default:
		now, _ := cfg.clock()
		err = cfg.Weg.Leg(user, name, map[string]string{"spaeter": now.AddDate(0, 0, spaeterTage).Format(time.DateOnly), "nicht": warten.Nie}[tun])
	}
	if err != nil {
		protokoll.Printf("homes: für dich: %s: %v", protokoll.Wort(tun), err)
		return fd(r)("fehler"), http.StatusBadGateway
	}
	return "", 0
}

// auftragTun sends a stuck card back to its worker, or takes it off the board.
func auftragTun(ctx context.Context, b *brett.Client, id, tun string) error {
	if tun == "beenden" {
		return b.Wegraeumen(ctx, id)
	}
	if err := b.Schreibe(ctx, id, "Versuch es weiter."); err != nil {
		return err
	}
	_, err := b.Stand(ctx, id, "ready")
	return err
}

// laibTun is a Laib task's tap, in Laib's own words: put off four weeks (or
// until today: back), rejected for good, done.
func laibTun(ctx context.Context, cfg StartConfig, id int, user, tun string) (err error) {
	now, _ := cfg.clock()
	switch tun {
	case "nicht":
		_, err = cfg.Laib.AufgabeAblehnen(ctx, id, user)
	case "erledigt":
		_, err = cfg.Laib.AufgabeErledigt(ctx, id, user)
	default:
		_, err = cfg.Laib.AufgabeSpaeter(ctx, id, now.AddDate(0, 0, map[string]int{"spaeter": spaeterTage}[tun]).Format(time.DateOnly), user)
	}
	return err
}

// fuerDichZeile is Start's one row: the number every surface says; ""
// while nothing waits (owner 2026-12-23: „sollte … ausgeblendet werden“).
// „Wenn du mal Zeit hast“ is behind the gear.
func fuerDichZeile(sp texte.Sprache, st warten.Stand) string {
	sagt, zahl := "", ""
	if len(st.Stumm) > 0 { // never „nichts“ over what was not read
		sagt = st.Stumm[0]
	}
	if st.Anzahl > 0 {
		sagt, zahl = st.Satz, `<span class="zahl dringend" data-anzahl>`+strconv.Itoa(st.Anzahl)+`</span>`
	}
	if sagt == "" {
		return ""
	}
	return aufgabenZeileStyle + `<a class="karte aufgaben-zeile" href=` + warten.Pfad + `><span class=was><b>` + html.EscapeString(sp.T(texte.NavAufgaben)) + `</b><span class=naechste>` + html.EscapeString(sagt) + `</span></span>` + zahl + `</a>`
}
