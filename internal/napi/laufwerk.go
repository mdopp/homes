package napi

import (
	"crypto/rand"
	"errors"
	"net/http"
	"strings"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/samba"
	"github.com/mdopp/homes/internal/telefon"
	"github.com/mdopp/homes/internal/texte"
)

// laufwerk gives a paired phone its own account on the network drive (laib
// file-share, Ablauf L-216): the app opens „Meine Dateien“ and „Gemeinsam“
// with it, straight from the box, not through Homes. Each ask makes a new
// password, which Homes neither keeps nor logs. It is handed out only in the
// house or over the VPN (ADR 0009), as the drive itself is open only there.
type laufwerk struct {
	dir    *samba.Dir
	host   string
	geraet func(bearer string) (telefon.Geraet, bool)
}

// POST /napi/netzlaufwerk → {ok, server, benutzer, passwort}
func (l laufwerk) post(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !daheim.Zuhause(r) { // a finger does not help here: the drive is not open outside
		nurDaheim(w, r, raeume)
		return
	}
	b, _ := bearerOf(r)
	g, ok := l.geraet(b)
	if !ok || !validPerson(g.Person) {
		fehler(w, http.StatusForbidden, saysNoPerson)
		return
	}
	pw := rand.Text()
	konto, err := l.dir.SetPhone(strings.ToLower(g.Person), g.ID, pw)
	if err != nil {
		protokoll.Printf("homes: netzlaufwerk: phone %s of %s: %v", protokoll.Wort(g.ID), g.Person, err) // the error, never the password
		code, wort := http.StatusServiceUnavailable, texte.ID("laufwerk.weg")
		if errors.Is(err, samba.ErrNoPhones) || errors.Is(err, samba.ErrNoShare) {
			code, wort = http.StatusNotFound, "laufwerk.noch-nicht"
		}
		fehler(w, code, texte.Von(r).T(wort))
		return
	}
	writeJSON(w, map[string]any{"ok": true, "server": l.host, "benutzer": konto, "passwort": pw})
}
