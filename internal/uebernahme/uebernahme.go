// Package uebernahme writes a relation the person answered in their own
// message archive (mdopp/archiv#27, homes ADR 0002) into the address
// books. The person's tap in their own open archive is their consent
// (owner 2026-11-10): the archive posts the line to Pfad at once, server to
// server, and its Rückgängig takes it back the same way (weg). It comes
// from the box (laib templates/archiv: ARCHIV_HOMES_INTERN, Homes' port on
// host.containers.internal), never through Caddy: a request that came
// through the public route (X-Homes-Proxy, a forwarded address or a
// login) is refused. The body (archiv apps/archiv/uebernahme.go, version 3; version 2 is still
// taken, the same without the fields of 3, until every archive sends 3):
//
//	d = base64url(JSON {"person", "am", "nonce", "weg"?, "zeilen": [{"x", "y", "art", "ex"?, "stief"?, "halb"?, "auch"?, "label"?}]}), no padding
//	s = base64url(HMAC-SHA256(<that person's archive secret>, "archiv-uebernahme-3." + d)), no padding
//
// Version 3 (owner 2026-11-29, „Beziehungen, die alles sagen können“): a
// line's kind carries its modifiers (ex: früher, stief, halb), auch the
// pair's further roles (decision 1: Cousine and Patin), each written with
// Homes' own German word beside the vCard TYPE (X-HOMES-LABEL, decision 11).
// A line of art andere carries the person's own words in label: her free
// text, or X's relation to her derived over others (decision 9, „Frau
// meines Cousins“). Such a line goes only to the person's own phone, on
// each end's phone card, never into the household book (decision 2); the
// household only ever gets Homes' words for the kinds.
//
// s is checked with the secret of the person d names (HOMES_ARCHIV_SECRET_
// <PERSON>): an archive writes only for its own person. am within gilt of
// now and not before Homes started, each nonce once: no old or replayed
// packet writes. Where a line goes (owner 2026-11-10: where the contact
// lives): both ends with a household card → both household cards, each
// naming the other by UID only; else → the person's own phone, on each end
// that is a phone contact, by name. A household card never gets a name.
package uebernahme

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/netz"
)

const (
	// Pfad is where the archive posts, on Homes' own port only.
	Pfad     = "/intern/uebernahme"
	version  = "archiv-uebernahme-3."
	version2 = "archiv-uebernahme-2."
	gilt     = 2 * time.Minute
	// Andere is a line of the person's own words (Label).
	Andere = "andere"
	// GrenzeLabel is the longest label: the person's text (the archive takes
	// 40) or a derived chain („Ex-Partner/in von Peter (Onkel/Tante)“).
	GrenzeLabel = 80
	// Haushalt and Handy are where a line goes.
	Haushalt = "haushalt"
	Handy    = "handy"
)

// Ende is one end of a line: its name and its cards' UIDs; Hand, in the
// move (ZielFamilie), a person the archive's person made by hand.
type Ende struct {
	Name     string `json:"name"`
	Haushalt string `json:"haushalt,omitempty"`
	Handy    string `json:"handy,omitempty"`
	Hand     string `json:"hand,omitempty"`
}

// Zeile is one relation: X is Art of Y (netz.Arten) with its modifiers,
// and Auch the pair's further roles; or, Art Andere, the person's words
// about the two in Label.
type Zeile struct {
	X Ende `json:"x"`
	Y Ende `json:"y"`
	netz.Rolle
	Auch  []netz.Rolle `json:"auch,omitempty"`
	Label string       `json:"label,omitempty"`
}

// gueltig: z is a kind with fitting modifiers (its further roles too), or
// the person's words: one line of at most GrenzeLabel characters, no markup.
func (z Zeile) gueltig() bool {
	if z.Art == Andere {
		l := strings.TrimSpace(z.Label)
		return l != "" && utf8.RuneCountInString(l) <= GrenzeLabel && len(z.Auch) == 0 && !z.Ex && !z.Stief && !z.Halb &&
			!strings.ContainsFunc(l, func(r rune) bool { return unicode.IsControl(r) || strings.ContainsRune(`<>"`, r) })
	}
	return z.Label == "" && z.Rolle.Gueltig() && !slices.ContainsFunc(z.Auch, func(r netz.Rolle) bool { return !r.Gueltig() })
}

// rollen are z's roles seen from Y's end (X is them of Y), or from X's.
func (z Zeile) rollen(vonX bool) []netz.Rolle {
	rs := append([]netz.Rolle{z.Rolle}, z.Auch...)
	for i := range rs {
		if vonX {
			rs[i] = rs[i].Gegen()
		}
	}
	return rs
}

// Paket is what the archive sent. Ziel ZielFamilie is the one-time move
// (homes ADR 0005 §6): her stated relations, the persons she made by hand
// and the „verstorben“ marks go into her book „Familie“ (Umzug, set by the
// wiring: internal/familie), as often as it comes, written once.
type Paket struct {
	Person   string    `json:"person"`
	Am       time.Time `json:"am"`
	Nonce    string    `json:"nonce"`
	Weg      bool      `json:"weg,omitempty"`
	Ziel     string    `json:"ziel,omitempty"`
	Zeilen   []Zeile   `json:"zeilen"`
	Personen []Person  `json:"personen,omitempty"`
}

// ZielFamilie is the move's target.
const ZielFamilie = "familie"

// Person is one person of the move: who, and „verstorben“ (Tot, a date or
// „true“ as the archive keeps it, written as DEATHDATE).
type Person struct {
	Ende
	Tot string `json:"tot,omitempty"`
}

// ErrUngueltig is a packet not signed for the person it names, out of
// time, or without a line Homes can write.
var ErrUngueltig = errors.New("uebernahme: kein gültiges Paket des Archivs")

// Lesen checks d and s with the secret of the person d names, at now.
func Lesen(d, s string, geheim map[string]string, now time.Time) (Paket, error) {
	var p Paket
	if !echt(d, s, version, geheim, now, &p) && !echt(d, s, version2, geheim, now, &p) {
		return Paket{}, ErrUngueltig
	}
	umzug := p.Ziel == ZielFamilie // the move names persons in no book (Hand); her own words do not move
	p.Zeilen = slices.DeleteFunc(p.Zeilen, func(z Zeile) bool { return !umzug && Wohin(z) == "" || !z.gueltig() || umzug && z.Art == Andere })
	if len(p.Zeilen) == 0 && (!umzug || len(p.Personen) == 0) || p.Ziel != "" && !umzug {
		return Paket{}, ErrUngueltig
	}
	return p, nil
}

// echt decodes d into p and says whether the archive of the person d names signed it: s over
// prefix + d with that person's secret, made within gilt of now, with a nonce.
func echt(d, s, prefix string, geheim map[string]string, now time.Time, p any) bool {
	var k struct { // what every packet names
		Person, Nonce string
		Am            time.Time
	}
	b, err := base64.RawURLEncoding.DecodeString(d)
	if err != nil || json.Unmarshal(b, &k) != nil || json.Unmarshal(b, p) != nil || k.Person == "" || geheim[k.Person] == "" {
		return false
	}
	m := hmac.New(sha256.New, []byte(geheim[k.Person]))
	m.Write([]byte(prefix + d))
	sig, err := base64.RawURLEncoding.DecodeString(s)
	return err == nil && hmac.Equal(sig, m.Sum(nil)) && len(k.Nonce) >= 16 && now.Sub(k.Am) <= gilt && k.Am.Sub(now) <= gilt/4
}

// abgewiesen is why r is refused before its packet is read (0: it is not): it came through the
// public route (X-Homes-Proxy, a forwarded address, a login), or it is no POST.
func abgewiesen(r *http.Request) (int, string) {
	switch {
	case r.Header.Get("X-Homes-Proxy") != "" || r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("X-Forwarded-Host") != "" || r.Header.Get("Remote-User") != "":
		return http.StatusForbidden, "nur von der Box, nicht über die öffentliche Route"
	case r.Method != http.MethodPost:
		return http.StatusMethodNotAllowed, "nur POST"
	}
	return 0, ""
}

// antworten writes the JSON answer v with code.
func antworten(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// Wohin is where z goes: Haushalt, Handy, "" nowhere. The person's own
// words go to her phone or nowhere (decision 2).
func Wohin(z Zeile) string {
	switch {
	case z.Art == Andere && (z.X.Handy != "" || z.Y.Handy != ""):
		return Handy
	case z.Art == Andere:
		return ""
	case z.X.Haushalt != "" && z.Y.Haushalt != "":
		return Haushalt
	case z.X.Handy != "" || z.Y.Handy != "":
		return Handy
	}
	return ""
}

// Schreiben writes z (weg: takes it back): into both household cards
// (kontakte), each with the TYPE of the first role and Homes' words for
// all, or through handy (the corrections the person's Homes app fetches)
// to wer's phone; each end gets the other, the roles seen from it. The
// person's words (Andere) are the same on both phone cards.
func Schreiben(ctx context.Context, kontakte *caldav.Client, handy *kontaktantwort.Store, wer string, z Zeile, weg bool) error {
	wohin := Wohin(z)
	if wohin == Haushalt && kontakte == nil || wohin == Handy && handy == nil {
		return ErrUngueltig
	}
	var errs []error
	for _, s := range []struct {
		auf, mit Ende
		vonX     bool
	}{{z.Y, z.X, false}, {z.X, z.Y, true}} {
		rs := z.rollen(s.vonX)
		switch {
		case wohin == Haushalt:
			wert := "urn:uuid:" + strings.TrimPrefix(s.mit.Haushalt, "urn:uuid:")
			ks := []caldav.Korrektur{{Prop: "RELATED", Alt: s.mit.Name}, // a line by name to the other goes
				{Prop: "RELATED", Alt: wert, Neu: wert, Art: rs[0].Typ(), Label: netz.Worte(rs)}}
			if weg {
				ks = []caldav.Korrektur{{Prop: "RELATED", Alt: wert}}
			}
			_, err := kontakte.CorrectShared(ctx, s.auf.Haushalt, ks)
			errs = append(errs, err)
		case s.auf.Handy != "":
			art, label := rs[0].Handy()
			switch {
			case weg: // no kind: the phone takes the relation away
				art, label = "", ""
			case z.Art == Andere:
				art, label = Andere, strings.TrimSpace(z.Label)
			case len(rs) > 1:
				label = netz.Worte(rs)
			}
			errs = append(errs, handy.Handy(wer, gesichter.HandyAenderung{UID: s.auf.Handy, AltVorname: s.auf.Name, Mit: s.mit.Name, Art: art, Label: label}))
		}
	}
	return errors.Join(errs...)
}

// Empfang is Homes' end of the archive's write (Pfad): each archive's
// secret by person, the household book and the phones' corrections.
type Empfang struct {
	Geheim   map[string]string
	Kontakte *caldav.Client
	Handy    *kontaktantwort.Store
	Now      func() time.Time
	Seit     time.Time // Homes' start: a packet made before it may have been taken already
	// Umzug writes the move (ZielFamilie) into her book; nil: Familie is off
	Umzug func(context.Context, Paket) (int, error)

	einmal
}

// ServeHTTP takes one packet and says how it ended, as JSON.
func (e *Empfang) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	antwort := func(code int, grund string) {
		antworten(w, code, map[string]any{"ok": code == http.StatusOK, "grund": grund})
	}
	if code, grund := abgewiesen(r); code != 0 {
		antwort(code, grund)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	now := e.Now()
	p, err := Lesen(r.PostFormValue("d"), r.PostFormValue("s"), e.Geheim, now)
	if err != nil {
		antwort(http.StatusUnauthorized, "kein gültiges Paket des Archivs")
		return
	}
	if !e.neu(p.Nonce, p.Am, e.Seit, now) {
		antwort(http.StatusConflict, "dieses Paket wurde schon genommen")
		return
	}
	if p.Ziel == ZielFamilie {
		e.umziehen(w, r, p)
		return
	}
	for _, z := range p.Zeilen {
		if err := Schreiben(r.Context(), e.Kontakte, e.Handy, p.Person, z, p.Weg); err != nil {
			log.Printf("homes: uebernahme: a line for %s not written: %v", p.Person, err)
			antwort(http.StatusBadGateway, "ins Adressbuch ließ sich nicht schreiben")
			return
		}
	}
	antwort(http.StatusOK, "")
}

// einmal is the nonces taken, each until its packet is out of time.
type einmal struct {
	mu      sync.Mutex
	gesehen map[string]time.Time
}

// neu takes nonce once; a packet made (am) before Homes started (seit) is not new.
func (e *einmal) neu(nonce string, am, seit, now time.Time) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.gesehen == nil {
		e.gesehen = map[string]time.Time{}
	}
	for n, bis := range e.gesehen {
		if now.After(bis) {
			delete(e.gesehen, n)
		}
	}
	if _, da := e.gesehen[nonce]; da || am.Before(seit) {
		return false
	}
	e.gesehen[nonce] = am.Add(gilt)
	return true
}

// umziehen writes the move and says how many of its parts were new.
func (e *Empfang) umziehen(w http.ResponseWriter, r *http.Request, p Paket) {
	if e.Umzug == nil || p.Weg {
		antworten(w, http.StatusNotImplemented, map[string]any{"ok": false, "grund": "Familie ist in Homes aus"})
		return
	}
	n, err := e.Umzug(r.Context(), p)
	if err != nil {
		log.Printf("homes: uebernahme: the move for %s not written: %v", p.Person, err)
		antworten(w, http.StatusBadGateway, map[string]any{"ok": false, "grund": "ins Adressbuch „Familie“ ließ sich nicht schreiben", "neu": n})
		return
	}
	antworten(w, http.StatusOK, map[string]any{"ok": true, "neu": n})
}
