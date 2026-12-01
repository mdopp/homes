package namen

import "strings"

// Name is one name exactly as the phone keeps it (Namen-Entwurf 2026-11-30, owner „Ja“: one model
// for every station): Android's StructuredName row, part for part, nothing folded, nothing read
// out of the display name. In a vCard N is „nachname;vorname;weitere;praefix;suffix“, FN the
// display name, the phonetic parts X-PHONETIC-FIRST-NAME, -MIDDLE-NAME and -LAST-NAME, and the row
// X-HOMES-NAMENSZEILE:<zeile>;<version> (the app's, so a correction names the row it was made
// against). The suffix is the owner's Zusatz („Kita“): never shown to the person asked. Values
// are kept as they came; Form is only how two are compared.
type Name struct {
	Praefix      string `json:"praefix,omitempty"`
	Vorname      string `json:"vorname"`
	Weitere      string `json:"weitere,omitempty"`
	Nachname     string `json:"nachname"`
	Suffix       string `json:"suffix,omitempty"`
	Anzeige      string `json:"anzeige"` // the row's display name; "" in a change: Android makes it of the parts
	PhonVorname  string `json:"phon_vorname,omitempty"`
	PhonWeitere  string `json:"phon_weitere,omitempty"`
	PhonNachname string `json:"phon_nachname,omitempty"`
	Zeile        int64  `json:"zeile,omitempty"`   // the phone's data row (Data._ID); 0 unknown
	Version      string `json:"version,omitempty"` // its DATA_VERSION when it was read
}

// Teile are the five parts in vCard N's order: nachname, vorname, weitere, praefix, suffix.
func (n Name) Teile() [5]string {
	return [5]string{n.Nachname, n.Vorname, n.Weitere, n.Praefix, n.Suffix}
}

// Leer says whether n has no part and no display name.
func (n Name) Leer() bool { return n.OhneTeile() && Form(n.Anzeige) == "" }

// OhneTeile says whether all five parts are empty.
func (n Name) OhneTeile() bool {
	t := n.Teile()
	return Form(strings.Join(t[:], "")) == ""
}

// ohneSuffix is the parts other than the suffix joined as a name is read: „Dr. Hans Peter Meier“.
func (n Name) ohneSuffix() string {
	return Form(n.Praefix + " " + n.Vorname + " " + n.Weitere + " " + n.Nachname)
}

// NurAnzeige says whether n is known by its display name alone (the plan's rule 2): no part, a
// part with a bracket without its other half, or parts that joined are not the display name (in
// Form; a suffix after it as Android writes it, „…, Jr.“, or in brackets, „… (Kita)“, aside).
// Nobody splits such a name: it is shown whole, and a change starts from empty fields.
func (n Name) NurAnzeige() bool {
	j, a, s := n.ohneSuffix(), Form(n.Anzeige), Form(n.Suffix)
	switch {
	case j == "":
		return true
	case n.halbeKlammer():
		return true
	case a == "", a == j:
		return false
	case s != "" && (a == j+", "+s || a == j+" ("+s+")" || a == j+" "+s):
		return false
	}
	return true
}

// halbeKlammer says whether one of n's parts has a bracket without its other half.
func (n Name) halbeKlammer() bool {
	for _, t := range n.Teile() {
		if Unpaarig(t) {
			return true
		}
	}
	return false
}

// Text is n as a page shows it to anyone: the display name when it is known by that alone, else
// its parts without the suffix (the owner's Zusatz is said apart, never inside the name).
func (n Name) Text() string {
	if n.NurAnzeige() {
		return Form(n.Anzeige)
	}
	return n.ohneSuffix()
}

// Gleich says whether a and b are one name: the five parts in Form. The display name, the phonetic
// parts and the row do not count.
func (a Name) Gleich(b Name) bool {
	ta, tb := a.Teile(), b.Teile()
	for i := range ta {
		if Form(ta[i]) != Form(tb[i]) {
			return false
		}
	}
	return true
}

// Unpaarig says whether s has a bracket without its other half.
func Unpaarig(s string) bool {
	for _, p := range [][2]rune{{'(', ')'}, {'[', ']'}} {
		tiefe := 0
		for _, r := range s {
			switch r {
			case p[0]:
				tiefe++
			case p[1]:
				tiefe--
			}
			if tiefe < 0 {
				return true
			}
		}
		if tiefe != 0 {
			return true
		}
	}
	return false
}
