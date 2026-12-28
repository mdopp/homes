package pages

import (
	"cmp"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/paperless"
	"github.com/mdopp/homes/internal/texte"
)

// DokumenteSuchePath is a list of the household's documents in Homes
// (owner 2026-11-06: „ein Einstieg, bei dem ich meine Dokumente –
// Kategorien und Rechnungsnummern/Versicherungsart+Nr/gekaufte Produkte –
// von der Oberfläche suchbar habe“): by words (?q=), Bereich, type,
// person, or one of the shortcuts (?nur=versicherungen|garantie). A row
// opens the document in Paperless. With ?teil=1 only the list: the
// search field fetches it while typing, the page stays.
const DokumenteSuchePath = "/dokumente/suche"

// dokMax is how many rows a list shows.
const dokMax = 50

// dokSuche is what the list was asked for.
type dokSuche struct{ q, bereich, typ, person, nur string }

func dokSucheAus(r *http.Request) dokSuche {
	v := r.URL.Query()
	get := func(k string) string { return trimRunes(oneLine(v.Get(k)), 80) }
	s := dokSuche{get("q"), get("bereich"), get("typ"), get("person"), get("nur")}
	if s.nur != "versicherungen" && s.nur != "garantie" {
		s.nur = ""
	}
	return s
}

func (s dokSuche) filter(now time.Time) paperless.Filter {
	f := paperless.Filter{Text: s.q, Bereich: s.bereich, Person: s.person, Max: dokMax}
	if s.typ != "" {
		f.Typen = []string{s.typ}
	}
	switch s.nur {
	case "versicherungen": // owner 2026-11-06: Versicherungsschein or Vertrag, in the Bereich Versicherung
		f.Bereich, f.Typen = "Versicherung", paperless.VertragsArten
	case "garantie":
		f.GarantieAb = now
	}
	return f
}

// dokZeile is a row: its title, and the date, sender, type and its key
// field; an insurance by its kind, number and „kündbar bis“; a warranty
// by what was bought and until when.
func dokZeile(e paperless.Eintrag, nur string, loc *time.Location) (string, string) {
	f := e.Felder
	produkt, _, _ := strings.Cut(strings.TrimSpace(f["Produkte"]), "\n")
	nummer := ""
	for _, n := range []string{"Rechnungsnummer", "Versicherungsnummer", "Vertragsnummer", "Kundennummer"} {
		if v := f[n]; v != "" {
			nummer = fmt.Sprintf(texte.T(texte.ID("dok.nr."+n)), v)
			break
		}
	}
	title := cmp.Or(strings.TrimSpace(e.Title), "Dokument "+strconv.Itoa(e.ID))
	var parts []string
	switch nur {
	case "versicherungen":
		title = cmp.Or(produkt, title)
		parts = []string{cmp.Or(f["Anbieter"], e.Correspondent), nummer}
		if !e.KuendigenBis.IsZero() {
			parts = append(parts, fmt.Sprintf(texte.T("dok.kuendbar"), e.KuendigenBis.Format("02.01.2006")))
		} else if t := f["Nächster Kündigungstermin"]; t != "" {
			parts = append(parts, fmt.Sprintf(texte.T("dok.termin"), t))
		}
	case "garantie":
		title = cmp.Or(produkt, title)
		parts = []string{fmt.Sprintf(texte.T("dok.garantie.bis"), f["Garantie bis"]), e.Correspondent}
	default:
		day := ""
		if !e.Created.IsZero() {
			day = e.Created.In(loc).Format("02.01.2006")
		}
		parts = []string{day, e.Correspondent, e.Art, nummer}
		if v := f["Betrag"]; v != "" {
			parts = append(parts, v)
		}
		if v := f["Garantie bis"]; v != "" {
			parts = append(parts, fmt.Sprintf(texte.T("dok.garantie.bis"), v))
		}
	}
	var keep []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			keep = append(keep, p)
		}
	}
	return title, strings.Join(keep, " · ")
}
