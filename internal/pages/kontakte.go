package pages

import (
	"net/url"
	"strings"
)

// KontaktePath is the household's address book as a list.
const KontaktePath = "/kontakte"

// The row's number or e-mail is a tap of its own above the row's link.
const kontakteStyle = `<style>ul.spitz{display:flex;flex-wrap:wrap;gap:6px;margin:-4px 0 12px;padding:0;list-style:none}ul.spitz .chip{padding:2px 10px;border-radius:var(--radius-s);background:var(--accent-soft);color:var(--accent);font-weight:600;font-size:.9rem}.kontakte li a.ruf{display:inline-block;position:relative;z-index:1;margin-top:2px;padding:4px 0;font-size:.9rem;color:var(--accent)}.kontakte li a.ruf::after{content:none}</style>`

// telHref is a card's number as a link: tel: and its digits, + and * alone, so nothing a contact
// typed adds to it. mailHref is an address as one: mailto: and the address percent-encoded where
// RFC 6068 wants it (a ? or # in it starts no cc, subject or body).
func telHref(p string) string {
	return "tel:" + strings.Map(func(r rune) rune {
		return map[bool]rune{true: r, false: -1}[r == '+' || r == '*' || r >= '0' && r <= '9']
	}, p)
}

func mailHref(m string) string { return "mailto:" + url.PathEscape(strings.TrimPrefix(m, "mailto:")) }
