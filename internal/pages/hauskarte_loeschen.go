package pages

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
)

// Deleting a robot's map (owner 2026-12-16: „Karte löschen“, so Robert
// maps the home afresh): an admin's, on the Hauskarte, behind a
// confirmation that says what goes — the map, the matching of its rooms
// to the house's, the devices' places on it. On yes Homes sends the
// command (schalter.KarteLoeschen), then takes the devices off that map
// (package plaetze); the page says „Robert zeichnet die Karte beim
// nächsten Saugen neu.“, or why not.

// karteLoeschenZeit is how long Homes waits for HA to take the command.
var karteLoeschenZeit = 20 * time.Second

// hauskarteLoeschenTeil is an admin's way to delete v's map, in his sheet: done (geloescht), a line why not now, or the button that opens
// the confirmation and its yes.
func hauskarteLoeschenTeil(sp texte.Sprache, v sauger.Sauger, geloescht bool) string {
	esc := html.EscapeString
	name := v.Name()
	switch {
	case geloescht:
		return `<p class=k role=status id=karte-loeschen>` + esc(fmt.Sprintf(sp.T(texte.KarteGeloescht), name)) + `</p>`
	case v.AktiveKarte.EntityID == "" || !v.Erreichbar():
		return ""
	case v.Laeuft():
		return `<p class=k id=karte-loeschen>` + esc(fmt.Sprintf(sp.T(texte.KarteLoeschenSaugt), name)) + `</p>`
	case v.KartenID() == "":
		return `<p class=k id=karte-loeschen>` + esc(fmt.Sprintf(sp.T(texte.KarteLoeschenBenannt), name)) + `</p>`
	}
	klappe := "karte-loeschen-" + v.Vacuum.EntityID
	return `<section class=hauskarte-loeschen id=karte-loeschen><button type=button class="klappt zweit gefahr" aria-expanded=false aria-controls="` + esc(klappe) + `">` +
		esc(sp.T(texte.KarteLoeschen)) + `</button><div id="` + esc(klappe) + `" class=klappe hidden><p>` + esc(sp.T(texte.KarteLoeschenWas)) + `</p><ul><li>` +
		esc(fmt.Sprintf(sp.T(texte.KarteLoeschenKarte), name)) + `</li><li>` + esc(sp.T(texte.KarteLoeschenRaeume)) + `</li><li>` + esc(sp.T(texte.KarteLoeschenPlaetze)) +
		`</li></ul><p class=k>` + esc(fmt.Sprintf(sp.T(texte.KarteLoeschenDanach), name)) + `</p><form method=post action=` + HauskartePath +
		`><input type=hidden name=tun value=karte-loeschen><input type=hidden name=geraet value="` + esc(v.Vacuum.EntityID) + `"><input type=hidden name=karte value="` +
		esc(v.KartenID()) + `"><button class=gefahr data-laeuft="` + esc(sp.T(texte.KarteLoeschtGerade)) + `">` + esc(sp.T(texte.KarteLoeschenJa)) + `</button></form></div></section>`
}

// hauskarteLoeschen deletes the map an admin confirmed (tun=karte-loeschen,
// geraet, karte: the map's id the page showed), from Homes' own page; then
// the page again, saying so. A robot or map other than the page showed, or
// one cleaning, is a 409; HA not taking the command a 502, not answering
// in time a 504, each with its sentence — the devices' places stay then.
// The places that go are those on the deleted map's floor.
func hauskarteLoeschen(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	if !fromHomes(r) || !isAdmin(r) {
		http.Error(w, "Die Karte des Saugroboters löscht ein Admin, auf Homes' eigener Seite.", http.StatusForbidden)
		return
	}
	sp, id := texte.Von(r), r.PostForm.Get("geraet")
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	states, err := cfg.HA.States(ctx)
	reg, ok := cfg.HA.CachedRegistry(ctx)
	if err != nil || !ok {
		http.Error(w, saysNoHouse, http.StatusServiceUnavailable)
		return
	}
	v, found := sauger.Of(sp, states, reg, id, cfg.jetzt())
	switch {
	case !found || v.KartenID() == "" || v.KartenID() != r.PostForm.Get("karte"):
		http.Error(w, "Die Karte hat sich inzwischen geändert. Lade die Seite neu.", http.StatusConflict)
		return
	case v.Laeuft():
		http.Error(w, fmt.Sprintf(sp.T(texte.KarteLoeschenSaugt), v.Name()), http.StatusConflict)
		return
	}
	cctx, ccancel := context.WithTimeout(ctx, karteLoeschenZeit)
	defer ccancel()
	if err := schalter.KarteLoeschen(cctx, cfg.HA, id, v.KartenID()); err != nil {
		log.Printf("homes: hauskarte %s: delete map %s: %v", id, v.KartenID(), err)
		if errors.Is(err, context.DeadlineExceeded) {
			http.Error(w, sp.T(texte.KarteLoeschenZuLange), http.StatusGatewayTimeout)
			return
		}
		http.Error(w, sp.T(texte.KarteLoeschenFehler), http.StatusBadGateway)
		return
	}
	log.Printf("homes: hauskarte %s: map %s deleted by %s", id, v.KartenID(), r.Header.Get("Remote-User"))
	if cfg.Plaetze != nil {
		if err := cfg.Plaetze.KarteWeg(id, v.KartenID()); err != nil { // the picture Homes kept of it (owner 2026-12-18)
			log.Printf("homes: hauskarte %s: kept picture of map %s: %v", id, v.KartenID(), err)
		}
	}
	etage, eigene := neueEtagen(reg, cfg.Plaetze, []sauger.Sauger{v}, "").platzEtage(v) // the floor of the map he has loaded; none for a map on no floor
	if cfg.Plaetze != nil && v.Karte != "" && (etage != "" || eigene) {
		if err := cfg.Plaetze.Leeren(v.Karte, etage, eigene); err != nil {
			log.Printf("homes: hauskarte %s: places on %s: %v", id, v.Karte, err)
			http.Error(w, sp.T(texte.KarteLoeschenPlatzWeg), http.StatusBadGateway)
			return
		}
	}
	http.Redirect(w, r, HauskartePath+"?"+url.Values{"karte-geloescht": {id}, "sauger": {id}}.Encode(), http.StatusSeeOther) // his sheet open, saying so
}
