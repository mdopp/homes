package caldav

import (
	"strings"
)

// Kennengelernt über, bei, and the Zusatz (owner 2026-11-29): what the owner of a contact notes about
// a person, read from the phone's own contacts as its mirror has them.
//
//   - Über (Contact.Ueber) is the person one met them through: RELATED;TYPE=x-referred-by;VALUE=text
//     (what the Homes app sends for Android's Relation TYPE_REFERRED_BY; RFC 6350 allows an x-name
//     TYPE). Android's own export (X-ANDROID-CUSTOM:vnd.android.cursor.item/relation;<name>;11;…) and
//     Apple's (itemN.X-ABRELATEDNAMES with itemN.X-ABLabel „referred by“) are read too.
//   - Bei is the card's groups, CATEGORIES (Contact.Categories), the phone's contact groups.
//   - The Zusatz (Contact.Suffix) is N's fifth part, the honorific suffix: Android's
//     StructuredName.SUFFIX, so the family name stays the family name.

// ueberTypen are the RELATED TYPEs that say „referred by“.
var ueberTypen = []string{"x-referred-by", "referred-by", "referred_by", "x-referredby"}

// androidUeber is Android's Relation.TYPE_REFERRED_BY.
const androidUeber = "11" // ContactsContract.CommonDataKinds.Relation.TYPE_REFERRED_BY (13 is TYPE_SISTER)

// istUeber says whether a RELATED line is a „referred by“.
func istUeber(p Prop) bool {
	for _, t := range strings.Split(strings.ToLower(p.Params["TYPE"]), ",") {
		for _, u := range ueberTypen {
			if strings.TrimSpace(t) == u {
				return true
			}
		}
	}
	return false
}

// kennenLesen reads a card's Über from its lines (props, groups and all) into ct, the first one found.
func (ct *Contact) kennenLesen(props []Prop) {
	labels := map[string]string{} // Apple's: group → its label
	for _, p := range props {
		if g, n, ok := strings.Cut(p.Name, "."); ok && n == "X-ABLABEL" {
			labels[g] = strings.ToLower(UnescapeText(p.Value))
		}
	}
	for _, p := range props {
		name := ""
		switch g, _, _ := strings.Cut(p.Name, "."); propName(p.Name) {
		case "RELATED":
			if istUeber(p) && !strings.HasPrefix(strings.ToLower(p.Value), "urn:") {
				name = UnescapeText(p.Value)
			}
		case "X-ANDROID-CUSTOM":
			if ps := parts(p.Value); len(ps) > 2 && ps[0] == "vnd.android.cursor.item/relation" && strings.TrimSpace(ps[2]) == androidUeber {
				name = ps[1]
			}
		case "X-ABRELATEDNAMES":
			if l := labels[g]; strings.Contains(l, "referred") || strings.Contains(l, "kennengelernt") {
				name = UnescapeText(p.Value)
			}
		}
		if name = einzeilig(name); name != "" && ct.Ueber == "" {
			ct.Ueber = name
		}
	}
}
