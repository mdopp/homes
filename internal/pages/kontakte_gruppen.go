package pages

import (
	"cmp"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Gruppen (owner 2026-11-30: „Gruppen sollte man auch später anpassen und mergen/splitten
// können“): the groups of the viewer's own Handy-Kontakte, the largest first, the phone's own
// never among them. A group's page lists who is in it: rename it, take someone out, add someone,
// move or copy the ticked into a new or another group (split), delete it (the contacts stay).
// Ticked groups merge into one, after a preview. Each change goes to the phone as one correction
// per card that changes (kontaktantwort.Store.Auftrag); the page says how many, how far the phone
// is, and which cards it could not change, with „Noch einmal senden“. The groups are shown as they
// will be: what waits for the phone already applied.

// KontakteGruppenPath is Gruppen (owner 2026-11-30).

// gruppenURL is the page of group g ("" the list) showing the Auftrag id.
func gruppenURL(g, id string) string {
	q := url.Values{}
	if g != "" {
		q.Set("gruppe", g)
	}
	if id != "" {
		q.Set("auftrag", id)
	}
	if len(q) == 0 {
		return KontakteGruppenPath
	}
	return KontakteGruppenPath + "?" + q.Encode()
}

// personen is „1 Person“, „19 Personen“.
func personen(sp texte.Sprache, n int) string {
	return texte.Anzahl(n, sp.T(texte.GruppenPerson), sp.T(texte.GruppenPersonen))
}

// karten is „1 Karte wird geändert …“, „19 Karten werden geändert …“.
func karten(sp texte.Sprache, n int) string {
	if n == 1 {
		return sp.T(texte.GruppenWirdEine)
	}
	return fmt.Sprintf(sp.T(texte.GruppenWirdGeaendert), texte.Anzahl(n, sp.T(texte.GruppenKarte), sp.T(texte.GruppenKarten)))
}

// gruppenName is the name n as a group's, "" with why it cannot be one.
func gruppenName(sp texte.Sprache, n string) (string, string) {
	n = oneLine(n)
	if _, nein := haushalt.GruppeKorrektur(n, ""); nein != "" {
		return "", sp.T(nein)
	}
	if haushalt.Systemgruppe(n) {
		return "", fmt.Sprintf(sp.T(texte.GruppenSystem), n)
	}
	return n, ""
}

// gruppenAendern takes a change posted (tun); the page to go to with its Auftrag, or why not.
func gruppenAendern(r *http.Request, cfg StartConfig, all []caldav.Contact) (ziel string, nein texte.ID, neinText string) {
	sp, pf, wer := texte.Von(r), r.PostForm, r.Header.Get("Remote-User")
	gs := kontaktantwort.Gruppenliste(all)
	von := ""
	if i := slices.IndexFunc(gs, func(g kontaktantwort.Gruppe) bool { return strings.EqualFold(g.Name, oneLine(pf.Get("gruppe"))) }); i >= 0 {
		von = gs[i].Name
	}
	ticked := func(ct caldav.Contact) bool { return slices.Contains(pf["uid"], ct.UID) }
	var ks []kontaktantwort.Umgruppiert
	tun, nach := pf.Get("tun"), von
	switch {
	case tun == "nochmal":
		ks = kontaktantwort.Nochmal(all, cfg.Antworten.ImAuftrag(wer, pf.Get("auftrag")))
	case tun == "zusammenlegen":
		var gewaehlt []string
		for _, g := range gs {
			if slices.ContainsFunc(pf["g"], func(n string) bool { return strings.EqualFold(oneLine(n), g.Name) }) {
				gewaehlt = append(gewaehlt, g.Name)
			}
		}
		if len(gewaehlt) < 2 {
			return "", texte.GruppenZweiWaehlen, ""
		}
		n, warum := gruppenName(sp, cmp.Or(pf.Get("name"), pf.Get("name-neu"))) // a group ticked, or „Anderer Name“ and the one typed
		if warum != "" {
			return "", "", warum
		}
		ks, nach = kontaktantwort.Umgruppieren(all, kontaktantwort.InEiner(gewaehlt), gewaehlt, n), n
	case von == "":
		return "", texte.GruppenGibtsNicht, ""
	case tun == "umbenennen":
		n, warum := gruppenName(sp, pf.Get("name"))
		if warum != "" {
			return "", "", warum
		}
		ks, nach = kontaktantwort.Umgruppieren(all, kontaktantwort.InEiner([]string{von}), []string{von}, n), n
	case tun == "loeschen":
		ks, nach = kontaktantwort.Umgruppieren(all, kontaktantwort.InEiner([]string{von}), []string{von}, ""), ""
	case len(pf["uid"]) == 0:
		return "", texte.GruppenKeineAuswahl, ""
	case tun == "entfernen":
		ks = kontaktantwort.Umgruppieren(all, ticked, []string{von}, "")
	case tun == "dazu":
		ks = kontaktantwort.Umgruppieren(all, ticked, nil, von)
	case tun == "neu" || tun == "andere":
		n, warum := gruppenName(sp, pf.Get(tun))
		if warum != "" {
			return "", "", warum
		}
		weg := []string{von}
		if pf.Get("raus") == "" {
			weg = nil
		}
		ks = kontaktantwort.Umgruppieren(all, func(ct caldav.Contact) bool { return ticked(ct) && haushalt.InGruppe(ct, von) }, weg, n)
	default:
		return "", texte.GruppenFehler, ""
	}
	if len(ks) == 0 {
		return "", texte.GruppenSchonSo, ""
	}
	id, err := cfg.Antworten.Auftrag(wer, ks)
	if err != nil {
		protokoll.Printf("homes: gruppen: not kept: %v", err)
		return "", texte.GruppenFehler, ""
	}
	if tun == "nochmal" {
		nach = von
	}
	return gruppenURL(nach, id), "", ""
}
