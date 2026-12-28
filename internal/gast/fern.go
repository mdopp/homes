package gast

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"slices"
)

// Fern makes an invitation a friend's (owner 2026-12-28: „der nicht im Haus
// wohnt … nichts schalten darf, aber er soll Fotos nutzen und darf auch
// Dateien ablegen“; homes ADR 0012): it opens from anywhere, a folder of
// their own and Immich with it when ticked. The house stays what it is for
// every guest: seen and switched in its own Wi-Fi only (Draussen).
type Fern struct {
	Ordner bool `json:"ordner,omitempty"`
	Fotos  bool `json:"fotos,omitempty"`
}

// Draussen is what of e is there away from the house: no room, no thing, so
// no speaker either, and no song of the collection; the stations and the
// podcasts, which are on the internet anyway. Everything a guest asks is
// answered from the invitation, so nothing of the rest is even named: a lamp
// that is on says who is at home.
func (e Einladung) Draussen() Einladung {
	e.Raeume, e.Geraete = nil, nil
	e.Musik = Musik{Radio: e.Musik.Radio, Podcasts: e.Musik.Podcasts}
	return e
}

// Fotoschluessel is the capability in p's address for Immich's app, which can
// carry no key of Homes' own. It follows from the hash of p's token: kept
// nowhere, the same each time, and gone with p.
func (p Person) Fotoschluessel() string {
	m := hmac.New(sha256.New, []byte(p.Hash))
	m.Write([]byte("homes-fotos-1"))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// Fotos is the friend whose Fotoschluessel this is, let in and not sent out,
// of an invitation that still opens and has the photos; else ErrWeg.
func (b *Buch) Fotos(schluessel string) (Einladung, Person, error) {
	if len(schluessel) != 43 {
		return Einladung{}, Person{}, ErrWeg
	}
	all, err := b.Alle()
	if err != nil {
		return Einladung{}, Person{}, err
	}
	for _, e := range all {
		if e.Fern == nil || !e.Fern.Fotos || !e.Gilt(b.now()) {
			continue
		}
		i := slices.IndexFunc(e.Leute, func(p Person) bool {
			return p.Hash != "" && !p.Ja.IsZero() && p.Raus.IsZero() && hmac.Equal([]byte(p.Fotoschluessel()), []byte(schluessel))
		})
		if i >= 0 {
			return e, e.Leute[i], nil
		}
	}
	return Einladung{}, Person{}, ErrWeg
}

// NeuerFreund makes a friend's invitation: as Neu, and one that names nothing
// of the house is fine.
func (b *Buch) NeuerFreund(e Einladung) (string, Einladung, error) {
	if e.Fern == nil {
		return "", Einladung{}, errors.New("gast: a friend's invitation without Fern")
	}
	return b.neu(e)
}
