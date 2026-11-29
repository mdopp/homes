package caldav

import (
	"net/url"
	"slices"
	"strings"
)

// Nicknames and gamer tags (owner 2026-11-29: „Spitznamen … Oder
// Gamer-Tags (zusätzlich). … Können also auch mehrere pro Person sein.“).
//
// NICKNAME is a list (RFC 6350 §6.2.3): every NICKNAME line of a card is
// read, each split at its unescaped commas. Homes writes one line, each
// value escaped, so a comma inside a nickname stays inside it.
//
// A gamer tag or a profile is a name on a platform. vCard 4.0 has IMPP for
// a URI (xmpp:, skype:, sip:), but none of the platforms the family means
// (Plattformen) has a URI that names a handle: Steam's and Discord's name a
// numeric id. So Homes writes every one in a single form, Apple's
// X-SOCIALPROFILE;TYPE=<platform>:<name> (Apple's Contacts read it, a
// CardDAV server keeps it as it is). It reads both forms: X-SOCIALPROFILE
// (its TYPE the platform; X-USER the name, where Apple wrote a URL as the
// value) and IMPP (X-SERVICE-TYPE, else the URI's scheme, the platform;
// the rest the name).

// Profil is one gamer tag or profile: the platform it is on, and the name there.
type Profil struct {
	Plattform, Name string
}

// Plattformen are the platforms the form suggests (owner 2026-11-29); any other may be typed.
var Plattformen = []string{"Discord", "Steam", "Xbox", "PlayStation", "Nintendo", "Epic", "Battle.net", "Twitch", "Instagram", "TikTok"}

// plattformNamen are the platforms Homes knows by another spelling: what
// another program writes (lower case) → how Homes writes it.
var plattformNamen = func() map[string]string {
	m := map[string]string{"xmpp": "XMPP", "jabber": "XMPP", "skype": "Skype", "sip": "SIP", "aim": "AIM", "icq": "ICQ", "ymsgr": "Yahoo",
		"msnim": "MSN", "irc": "IRC", "twitter": "Twitter", "facebook": "Facebook", "linkedin": "LinkedIn", "mastodon": "Mastodon",
		"youtube": "YouTube", "reddit": "Reddit", "snapchat": "Snapchat", "github": "GitHub", "battlenet": "Battle.net",
		"epic games": "Epic", "epicgames": "Epic", "psn": "PlayStation", "xbox live": "Xbox", "nintendo switch": "Nintendo"}
	for _, p := range Plattformen {
		m[strings.ToLower(p)] = p
	}
	return m
}()

// Plattform is a platform's name as Homes writes it: on one line, without
// what would end or split a vCard parameter (" ; : , = \) or a control character, a
// known one in its own spelling (steam → Steam).
func Plattform(s string) string {
	s = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`";:,=\`, r) {
			return ' '
		}
		return r
	}, s)), " ")
	if p, ok := plattformNamen[strings.ToLower(s)]; ok {
		return p
	}
	return s
}

// Gleich says whether p and q are one profile: the same platform and name, case aside.
func (p Profil) Gleich(q Profil) bool {
	return strings.EqualFold(Plattform(p.Plattform), Plattform(q.Plattform)) && strings.EqualFold(einzeilig(p.Name), einzeilig(q.Name))
}

// Line is the profile's content line, "" without a name.
func (p Profil) Line() string {
	name := einzeilig(p.Name)
	if name == "" {
		return ""
	}
	if pl := Plattform(p.Plattform); pl != "" {
		return "X-SOCIALPROFILE;TYPE=" + pl + ":" + EscapeText(name)
	}
	return "X-SOCIALPROFILE:" + EscapeText(name)
}

// einzeilig is s trimmed, on one line.
func einzeilig(s string) string { return strings.Join(strings.Fields(s), " ") }

// profilVon reads an X-SOCIALPROFILE or IMPP line; false when it names no one.
func profilVon(p Prop) (Profil, bool) {
	var out Profil
	switch propName(p.Name) {
	case "X-SOCIALPROFILE":
		typ, _, _ := strings.Cut(p.Params["TYPE"], ",")
		out = Profil{Plattform: typ, Name: UnescapeText(p.Value)}
		if u := p.Params["X-USER"]; strings.TrimSpace(u) != "" {
			out.Name = u
		}
	case "IMPP":
		scheme, rest, ok := strings.Cut(UnescapeText(p.Value), ":")
		if !ok {
			scheme, rest = "", scheme
		}
		if n, err := url.PathUnescape(strings.TrimPrefix(rest, "//")); err == nil {
			rest = n
		}
		out = Profil{Plattform: scheme, Name: rest}
		if s := p.Params["X-SERVICE-TYPE"]; strings.TrimSpace(s) != "" {
			out.Plattform = s
		}
	default:
		return Profil{}, false
	}
	out.Plattform, out.Name = Plattform(out.Plattform), einzeilig(out.Name)
	return out, out.Name != ""
}

// spitz reads a NICKNAME, X-SOCIALPROFILE or IMPP line into ct.
func (ct *Contact) spitz(p Prop) {
	if propName(p.Name) == "NICKNAME" {
		ct.Nicknames = addNicknames(ct.Nicknames, listParts(p.Value)...)
	} else if pr, ok := profilVon(p); ok && !slices.ContainsFunc(ct.Profile, pr.Gleich) {
		ct.Profile = append(ct.Profile, pr)
	}
}

// addNicknames is have with each of vs, trimmed and on one line, that it lacks (case aside).
func addNicknames(have []string, vs ...string) []string {
	for _, v := range vs {
		if v = einzeilig(v); v != "" && !slices.ContainsFunc(have, func(h string) bool { return strings.EqualFold(h, v) }) {
			have = append(have, v)
		}
	}
	return have
}

// listValue is a list's value (NICKNAME, CATEGORIES): its values that are not blank, each escaped.
func listValue(vs []string) string {
	var out []string
	for _, v := range vs {
		if strings.TrimSpace(v) != "" {
			out = append(out, EscapeText(v))
		}
	}
	return strings.Join(out, ",")
}

// nicknameLine is the NICKNAME line of ns, "" when it has none.
func nicknameLine(ns []string) string {
	if v := listValue(addNicknames(nil, ns...)); v != "" {
		return "NICKNAME:" + v
	}
	return ""
}

// korrigiertListe adds neu to the list prop (NICKNAME, CATEGORIES) or takes alt out of it, one
// value of the list, every other value and line kept; one there already, or gone already, counts as
// written. A new value goes into the first line of prop, else a new line.
func korrigiertListe(body []string, prop, alt, neu string) ([]string, bool) {
	if (alt == "") == (neu == "") {
		return body, false
	}
	wert := alt + neu
	gleich := func(c string) bool { return strings.EqualFold(strings.TrimSpace(c), wert) }
	hat := func(p Prop) bool { return slices.ContainsFunc(listParts(p.Value), gleich) }
	if neu != "" {
		if find(body, prop, hat) >= 0 {
			return body, true
		}
		i := find(body, prop, alle)
		if i < 0 {
			return append(body, prop+":"+EscapeText(neu)), true
		}
		p, _ := parseLine(body[i])
		return withValue(body, i, listValue(append(listParts(p.Value), neu))), true
	}
	for i := find(body, prop, hat); i >= 0; i = find(body, prop, hat) {
		p, _ := parseLine(body[i])
		if v := listValue(slices.DeleteFunc(listParts(p.Value), gleich)); v != "" {
			body = withValue(body, i, v)
		} else {
			body = append(body[:i:i], body[i+1:]...)
		}
	}
	return body, true
}

// korrigiertProfil takes the profile Alt on the platform Art away (each line that names it,
// X-SOCIALPROFILE or IMPP) and adds Neu on it, unless the card has it; one gone already, or there
// already, counts as written.
func korrigiertProfil(body []string, k Korrektur) ([]string, bool) {
	alt, neu := Profil{k.Art, k.Alt}, Profil{k.Art, k.Neu}
	if einzeilig(alt.Name) == "" && einzeilig(neu.Name) == "" {
		return body, false
	}
	von := func(q Profil) int {
		ist := func(p Prop) bool { x, ok := profilVon(p); return ok && x.Gleich(q) }
		return max(find(body, "X-SOCIALPROFILE", ist), find(body, "IMPP", ist))
	}
	for i := von(alt); einzeilig(alt.Name) != "" && i >= 0; i = von(alt) {
		body = append(body[:i:i], body[i+1:]...)
	}
	if einzeilig(neu.Name) != "" && von(neu) < 0 {
		body = append(body, neu.Line())
	}
	return body, true
}
