package teilen

import (
	"strings"

	"github.com/mdopp/homes/internal/caldav"
)

// VCard is the released card as a vCard 3.0 for the guest's phone: only the fields k holds (the
// nicknames one NICKNAME, each tag an X-SOCIALPROFILE, caldav/profil.go),
// the name (or vorname, when the name is not released) always, as FN needs one, and N empty: the
// name is never split at its last space (Namen-Entwurf 2026-11-30). Every value is
// TEXT-escaped (a newline, ; , and \\ stay inside their property, a CR is dropped), the birthday
// was held to a day by pruefen, and each line is folded at 75 octets (RFC 6350 §3.2).
func (k Karte) VCard(vorname string) string {
	esc := caldav.EscapeText
	name := strings.TrimSpace(k.Name)
	if name == "" {
		name = strings.TrimSpace(vorname)
	}
	var b strings.Builder
	zeile := func(prop, v string) {
		if v = strings.TrimSpace(v); v != "" {
			caldav.Fold(&b, prop+":"+v)
		}
	}
	caldav.Fold(&b, "BEGIN:VCARD")
	caldav.Fold(&b, "VERSION:3.0")
	zeile("FN", esc(name))
	caldav.Fold(&b, "N:;;;;") // a name is one unit (Namen-Entwurf 2026-11-30): never split at a space; the guest's phone reads FN
	zeile("TEL;TYPE=CELL", esc(k.Mobil))
	zeile("TEL;TYPE=VOICE", esc(k.Telefon))
	zeile("EMAIL;TYPE=INTERNET", esc(k.Mail))
	if a := strings.TrimSpace(k.Adresse); a != "" {
		caldav.Fold(&b, "ADR:;;"+esc(strings.ReplaceAll(a, "\n", ", "))+";;;;")
	}
	zeile("BDAY", k.Geburtstag) // pruefen held it to a day
	zeile("ORG", esc(k.Firma))
	var nicks []string
	for _, n := range k.Spitznamen {
		nicks = append(nicks, esc(n))
	}
	zeile("NICKNAME", strings.Join(nicks, ","))
	for _, p := range k.Profile {
		if l := (caldav.Profil{Plattform: p.Plattform, Name: p.Name}).Line(); l != "" {
			caldav.Fold(&b, l)
		}
	}
	caldav.Fold(&b, "END:VCARD")
	return b.String()
}
