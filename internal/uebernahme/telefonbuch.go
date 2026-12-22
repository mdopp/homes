package uebernahme

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/mdopp/homes/internal/caldav"
	gruppen "github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/protokoll"
)

// Fürs Telefonbuch (owner 2026-11-29; laib docs/DATA.md flow 32): a group, „Kennengelernt über“ or
// a Zusatz the person took in their own open archive for one of their own phone contacts, posted
// at their tap as Pfad's lines are (archiv apps/archiv/telefonbuch.go), with the same checks:
//
//	d = base64url(JSON {"person", "am", "nonce", "zeilen": [{"uid", "name", "art", "vorher", "nachher"}]}), no padding
//	s = base64url(HMAC-SHA256(<that person's archive secret>, "archiv-telefonbuch-1." + d)), no padding
//
// A line changes one card of that person's own Handy-Kontakte only (never a household card, never
// another's): a decided correction for their phones (Store.FuersTelefon), which the phone writes.
// Rückgängig (owner 2026-11-29: the phone undoes it) is the line with vorher and nachher swapped:
// the reverse of a change Homes sent for that card is taken as it is, the phone writes it after.
const (
	TelefonbuchPfad    = "/intern/telefonbuch"
	telefonbuchVersion = "archiv-telefonbuch-1."
	TelefonbuchZeilen  = 200 // the most lines of one packet
)

// How a line ended; the archive keeps it as taken on Angenommen and Schon.
const (
	Angenommen = "angenommen" // kept for the person's phones
	Schon      = "schon"      // the card has it already (or the phone never wrote what is taken back)
	Weg        = "weg"        // no card of the person's own with that UID
	Ungueltig  = "ungueltig"  // an unknown kind, a group or Zusatz the forms refuse, an Über naming none of the person's contacts
	Geaendert  = "geaendert"  // vorher is not what the card says now
	Wartet     = "wartet"     // a change of that kind (a group: that group) waits for the phone already
	Fehler     = "fehler"     // not kept; nothing was for that card
)

// TelefonbuchZeile is one change: Art kontaktantwort.ArtGruppe (Vorher "" adds Nachher, Nachher ""
// takes Vorher away), ArtUeber or ArtZusatz (Vorher → Nachher). Name is the archive's own word.
type TelefonbuchZeile struct {
	UID     string `json:"uid"`
	Name    string `json:"name"`
	Art     string `json:"art"`
	Vorher  string `json:"vorher"`
	Nachher string `json:"nachher"`
}

// TelefonbuchStand is how one line ended.
type TelefonbuchStand struct {
	UID   string `json:"uid"`
	Art   string `json:"art"`
	Stand string `json:"stand"`
}

// Telefonbuch is Homes' end of TelefonbuchPfad, as Empfang is of Pfad.
type Telefonbuch struct {
	Geheim   map[string]string
	Kontakte *caldav.Client
	Handy    *kontaktantwort.Store
	Now      func() time.Time
	Seit     time.Time // Homes' start
	einmal
}

// ServeHTTP takes one packet: 200 {"ok":true,"zeilen":[{"uid","art","stand"}]}, else {"ok":false,"grund"}.
func (t *Telefonbuch) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	nein := func(code int, grund string) { antworten(w, code, map[string]any{"ok": false, "grund": grund}) }
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var p struct {
		Person, Nonce string
		Am            time.Time
		Zeilen        []TelefonbuchZeile
	}
	now := t.Now()
	if r.Method != http.MethodPost {
		nein(http.StatusMethodNotAllowed, "nur POST")
		return
	} else if !echt(r.PostFormValue("d"), r.PostFormValue("s"), telefonbuchVersion, t.Geheim, now, &p) || len(p.Zeilen) == 0 {
		nein(http.StatusUnauthorized, "kein gültiges Paket des Archivs")
		return
	} else if len(p.Zeilen) > TelefonbuchZeilen {
		nein(http.StatusRequestEntityTooLarge, "höchstens 200 Zeilen in einem Paket")
		return
	} else if !t.neu(p.Nonce, p.Am, t.Seit, now) {
		nein(http.StatusConflict, "dieses Paket wurde schon genommen")
		return
	}
	st, err := t.Nehmen(r.Context(), p.Person, p.Zeilen)
	if err != nil {
		protokoll.Printf("homes: telefonbuch: %s's phone contacts not read: %v", p.Person, err)
		nein(http.StatusBadGateway, "Homes erreicht das Adressbuch gerade nicht")
		return
	}
	antworten(w, http.StatusOK, map[string]any{"ok": true, "zeilen": st})
}

// Nehmen judges zs against wer's own phone contacts and keeps the accepted
// ones: a packet's lines, or what she took on Homes' own Fürs Telefonbuch
// page from her archive's live suggestions (ADR 0005 §2).
func (t *Telefonbuch) Nehmen(ctx context.Context, wer string, zs []TelefonbuchZeile) ([]TelefonbuchStand, error) {
	eigene, err := kontaktantwort.Eigene(ctx, t.Kontakte, wer)
	if err != nil {
		return nil, err
	}
	return t.nehmen(wer, zs, eigene), nil
}

// nehmen judges each line against wer's own cards and keeps the accepted ones, one correction a card.
func (t *Telefonbuch) nehmen(wer string, zs []TelefonbuchZeile, eigene []caldav.Contact) []TelefonbuchStand {
	wartet, out, je := t.Handy.FuersHandy(wer), make([]TelefonbuchStand, len(zs)), map[int][]int{}
	for i, z := range zs {
		out[i] = TelefonbuchStand{z.UID, z.Art, Weg}
		if j := slices.IndexFunc(eigene, func(c caldav.Contact) bool { return c.UID != "" && c.UID == z.UID }); j >= 0 {
			if out[i].Stand = t.stand(wer, z, eigene[j], eigene, wartet); out[i].Stand == Angenommen {
				je[j] = append(je[j], i)
			}
		}
	}
	for j, is := range je {
		var as []kontaktantwort.Aenderung
		for _, i := range is {
			a := kontaktantwort.Aenderung{Art: zs[i].Art, Vorher: zs[i].Vorher, Nachher: zs[i].Nachher}
			if a.Art == kontaktantwort.ArtZusatz { // the name's suffix: one change of the name 1:1 (Namen-Entwurf 2026-11-30)
				a = kontaktantwort.ZusatzAenderung(eigene[j], zs[i].Nachher)
			}
			as = append(as, a)
		}
		if _, err := t.Handy.FuersTelefon(wer, eigene[j], as); err != nil {
			protokoll.Printf("homes: telefonbuch: a correction for %s not kept: %v", wer, err)
			for _, i := range is {
				out[i].Stand = Fehler
			}
		}
	}
	return out
}

// stand is how z ends for wer's card ct (all: their cards; wartet: what waits for their phone).
func (t *Telefonbuch) stand(wer string, z TelefonbuchZeile, ct caldav.Contact, all []caldav.Contact, wartet []kontaktantwort.Frage) string {
	if !gueltig(z, ct, all) {
		return Ungueltig
	}
	if z.Art == kontaktantwort.ArtZusatz && z.Vorher != z.Nachher && !kontaktantwort.NamenAnsTelefon { // Schutz 2026-11-30: not kept
		return Fehler
	}
	switch t.Handy.Gesandt(wer, ct.UID, func(a kontaktantwort.Aenderung) bool { return gleich(a, z.Art, z.Nachher, z.Vorher) }) {
	case kontaktantwort.Angenommen, kontaktantwort.Uebernommen: // Rückgängig of what Homes sent: the phone undoes it
		return Angenommen
	case kontaktantwort.Uebersprungen: // the phone never wrote it
		return Schon
	}
	for _, f := range wartet {
		if f.UID == ct.UID && slices.ContainsFunc(f.Aenderungen, func(a kontaktantwort.Aenderung) bool {
			return a.Stand == kontaktantwort.Angenommen && (a.Art == z.Art || alsName(a, z.Art)) && (z.Art != kontaktantwort.ArtGruppe || strings.EqualFold(a.Vorher+a.Nachher, z.Vorher+z.Nachher))
		}) {
			return Wartet
		}
	}
	jetzt := map[string]string{kontaktantwort.ArtUeber: ct.Ueber, kontaktantwort.ArtZusatz: ct.Suffix}[z.Art]
	switch gruppe := z.Art == kontaktantwort.ArtGruppe; {
	case gruppe && z.Vorher == "" && gruppen.InGruppe(ct, z.Nachher), !gruppe && jetzt == z.Nachher:
		return Schon
	case gruppe && z.Vorher != "" && !gruppen.InGruppe(ct, z.Vorher), !gruppe && jetzt != z.Vorher:
		return Geaendert
	}
	return Angenommen
}

// gueltig says whether z can be a change of ct: a group Homes' form takes, added or taken away; a
// Zusatz of its form; an Über naming one of the person's other contacts, or none.
func gueltig(z TelefonbuchZeile, ct caldav.Contact, all []caldav.Contact) bool {
	for _, v := range []string{z.Vorher, z.Nachher} {
		if v != strings.TrimSpace(v) || strings.ContainsFunc(v, unicode.IsControl) || strings.ContainsAny(v, "<>\"") {
			return false
		}
	}
	switch z.Art {
	case kontaktantwort.ArtGruppe:
		_, nein := gruppen.GruppeKorrektur(z.Nachher, z.Vorher)
		return (z.Vorher == "") != (z.Nachher == "") && nein == ""
	case kontaktantwort.ArtZusatz:
		return kontaktantwort.Zusatzform(z.Nachher)
	case kontaktantwort.ArtUeber:
		return z.Nachher == "" || slices.ContainsFunc(all, func(o caldav.Contact) bool { return o.UID != ct.UID && strings.TrimSpace(o.Name) == z.Nachher })
	}
	return false
}

// gleich says whether a is the change art vorher → nachher (a group by its name, in any case; a
// Zusatz as the suffix of a name 1:1, Namen-Entwurf 2026-11-30).
func gleich(a kontaktantwort.Aenderung, art, vorher, nachher string) bool {
	switch {
	case art == kontaktantwort.ArtGruppe:
		return a.Art == art && strings.EqualFold(a.Vorher, vorher) && strings.EqualFold(a.Nachher, nachher)
	case alsName(a, art):
		return a.VorherTeile.Suffix == vorher && a.NachherTeile.Suffix == nachher
	}
	return a.Art == art && a.Vorher == vorher && a.Nachher == nachher
}

// alsName says whether a carries a Zusatz (art) as the suffix of a name 1:1.
func alsName(a kontaktantwort.Aenderung, art string) bool {
	return art == kontaktantwort.ArtZusatz && a.Art == kontaktantwort.ArtName && a.VorherTeile != nil && a.NachherTeile != nil && a.VorherTeile.Suffix != a.NachherTeile.Suffix
}
