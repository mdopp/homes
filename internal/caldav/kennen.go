package caldav

import (
	"slices"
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
	labels := ueberLabels(props)
	for _, p := range props {
		if name := einzeilig(ueberName(p, labels)); name != "" && ct.Ueber == "" {
			ct.Ueber = name
		}
	}
}

// ueberLabels are Apple's labels of a card's lines: group → its label.
func ueberLabels(props []Prop) map[string]string {
	labels := map[string]string{}
	for _, p := range props {
		if g, n, ok := strings.Cut(p.Name, "."); ok && n == "X-ABLABEL" {
			labels[g] = strings.ToLower(UnescapeText(p.Value))
		}
	}
	return labels
}

// ueberName is the person a line says one met the card through, in any of the forms read; "" none.
func ueberName(p Prop, labels map[string]string) string {
	switch g, _, _ := strings.Cut(p.Name, "."); propName(p.Name) {
	case "RELATED":
		if istUeber(p) && !strings.HasPrefix(strings.ToLower(p.Value), "urn:") {
			return UnescapeText(p.Value)
		}
	case "X-ANDROID-CUSTOM":
		if ps := parts(p.Value); len(ps) > 2 && ps[0] == "vnd.android.cursor.item/relation" && strings.TrimSpace(ps[2]) == androidUeber {
			return ps[1]
		}
	case "X-ABRELATEDNAMES":
		if l := labels[g]; strings.Contains(l, "referred") || strings.Contains(l, "kennengelernt") {
			return UnescapeText(p.Value)
		}
	}
	return ""
}

// korrigiertUeber sets the card's Über from Alt to Neu ("" none) in the Homes app's form (field
// bug 2026-11-30, a mirror written as the phone did): only while the card says Alt, every line of
// another form taken away with it.
func korrigiertUeber(body []string, k Korrektur) ([]string, bool) {
	var props []Prop
	for _, l := range body {
		if p, ok := parseLine(l); ok {
			props = append(props, p)
		}
	}
	var ct Contact
	ct.kennenLesen(props)
	if !strings.EqualFold(ct.Ueber, einzeilig(k.Alt)) {
		return body, false
	}
	labels := ueberLabels(props)
	out := slices.DeleteFunc(slices.Clone(body), func(l string) bool {
		p, ok := parseLine(l)
		return ok && ueberName(p, labels) != ""
	})
	if neu := einzeilig(k.Neu); neu != "" {
		out = append(out, "RELATED;TYPE=x-referred-by;VALUE=text:"+EscapeText(neu))
	}
	return out, true
}
