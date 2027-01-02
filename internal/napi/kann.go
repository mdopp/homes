package napi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// kannWait is how long /napi/kann waits for Laib's wishes; after it, the
// last known stand (or none) answers.
var kannWait = 3 * time.Second

// wishWait is how long a wish may take to be filed.
var wishWait = 20 * time.Second

// kann is GET /napi/kann (ADR 0001 §2, §10): what this box can do, for
// the app, behind the paired device's bearer like every /napi path. The
// answer carries an ETag; the same one in If-None-Match is a 304. Without
// a list (a test's Config) it is a path Homes does not serve.
func (c Config) kann(w http.ResponseWriter, r *http.Request) {
	if c.Module == nil {
		noSuchPath(w, r)
		return
	}
	k := c.kannMit(c.wuensche(r.Context()), texte.Von(r))
	uid, ok := c.uid(r)
	if ok && c.Eigen != nil { // the person's own (Dein Archiv, the Dokumente-Adresse): the ETag is theirs too
		c.Eigen(uid, &k)
	}
	admin := ok && c.Einrichtung.IstAdmin(uid)
	if admin && c.Laib != nil && !c.OhneAuftraege { // the Aufträge, an admin's only (laib ADR 0038 §4)
		k.MehrDazu("auftraege")
	}
	if admin && c.Gaeste != nil { // „Einladen“ on the app's Kontakte (homes ADR 0007 §8)
		k.MehrDazu("gaeste")
	}
	if admin && c.Anzeigen != nil { // „Displays“ (homes#637)
		k.MehrDazu("anzeigen")
	}
	if admin && c.Mitbewohner != nil { // „Mitbewohner“ on the app's Kontakte
		k.MehrDazu("mitbewohner")
	}
	if admin && c.Zertifikate != nil { // „Fotos von überall“ (ADR 0013)
		k.MehrDazu("zertifikate")
	}
	if admin && c.HomesSetup { // „Homes Setup“ behind the app's gear (ADR 0016)
		k.MehrDazu("homes-setup")
	}
	if c.HA != nil { // what plays in the house, room by room
		k.MehrDazu("laeuft")
	}
	if admin && c.Party != nil { // „Party“ below the speakers
		k.MehrDazu("party")
	}
	if c.AppsURL != "" { // the box's pages and apps, everyone's
		k.MehrDazu("apps")
		k.AppsURL = c.AppsURL + "/"
	}
	kind := ok && c.Kind != nil && c.Kind(uid) && !c.Einrichtung.IstAdmin(uid) // as the guard says it (pages.KindWache)
	if kind {
		k = k.FuerKind()
	}
	k.AppVersion, k.AppVorab = c.AppVersion.Neueste(), c.AppVersion.Vorab()
	k.Bereiche = c.Module.Bereiche(k, admin, func(wort string) string { return texte.Von(r).T(texte.ID(wort)) }) // the one list of areas (ADR 0001 §13)
	if kind {
		k.Bereiche = modul.KindBereiche(k.Bereiche)
	}
	sagKann(w, r, k)
}

func sagKann(w http.ResponseWriter, r *http.Request, k modul.Kann) {
	body, err := json.Marshal(k)
	if err != nil {
		fail(w, err)
		return
	}
	sum := sha256.Sum256(body)
	tag := `"` + hex.EncodeToString(sum[:8]) + `"`
	w.Header().Set("ETag", tag)
	w.Header().Set("Cache-Control", "no-cache")
	if r.Header.Get("If-None-Match") == tag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(append(body, '\n'))
}

// kannMit is the list with the wishes in sp (the phone's language, owner
// 2026-11-18): each title, and each trace beside its key.
func (c Config) kannMit(ws modul.Wuensche, sp texte.Sprache) modul.Kann {
	k := c.Module.Kann(ws)
	for i, e := range k.Module {
		if t := sp.Titel(e.Name); t != "modul."+e.Name {
			k.Module[i].Titel = t
		}
		if e.SpurID != "" {
			k.Module[i].Spur = sp.T(texte.ID("spur." + e.SpurID))
		}
	}
	return k
}

// wuensche are the modules' wishes as Laib knows them (laib#1038), within
// kannWait; an older Laib takes none, and then no trace offers a wish.
func (c Config) wuensche(ctx context.Context) modul.Wuensche {
	if c.Laib == nil {
		return modul.Wuensche{}
	}
	ctx, cancel := context.WithTimeout(ctx, kannWait)
	defer cancel()
	if geht, _ := c.Laib.NimmtWuensche(ctx); !geht {
		return modul.Wuensche{}
	}
	je, err := c.Laib.Wuensche(ctx, c.Module.Frage())
	if err != nil {
		protokoll.Printf("homes: kann: the wishes from Laib: %v", err)
	}
	return laib.ModulWuensche(je, true)
}

// anfordern is POST /napi/kann/anfordern {"modul": …} (ADR 0001 §10): a
// wish for an off module, for the device's person, filed with Laib; the
// answer is the module's entry with its new state. A wish already open
// files nothing and answers it.
func (c Config) anfordern(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Modul string `json:"modul"`
	}
	json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&in)
	var m modul.Modul
	ok := c.Module != nil
	if ok {
		m, ok = c.Module.Eins(in.Modul)
	}
	if !ok || m.An() || m.Abgeschaltet() { // on, or switched off on purpose: nothing to wish for
		answer(w, http.StatusNotFound, map[string]any{"ok": false, "reason": "not_found", "error": texte.Von(r).T(texte.AnfordernGibtsNicht)})
		return
	}
	ws := c.wuensche(r.Context())
	switch {
	case !ws.Geht:
		refuse(w, http.StatusServiceUnavailable, texte.Von(r).T(texte.AnfordernKeinLaib))
		return
	case m.Anfordern(ws):
		uid, _ := c.uid(r)
		ctx, cancel := context.WithTimeout(r.Context(), wishWait)
		_, err := c.Laib.Wuenschen(ctx, m.Name, m.Titel, uid)
		cancel()
		if err != nil {
			protokoll.Printf("homes: anfordern %s for %s: %v", protokoll.Wort(m.Name), uid, err)
			say, code := texte.AnfordernNicht, http.StatusBadGateway
			if errors.Is(err, context.DeadlineExceeded) {
				say, code = texte.AnfordernStumm, http.StatusGatewayTimeout
			}
			refuse(w, code, texte.Von(r).T(say))
			return
		}
		protokoll.Printf("homes: anfordern %s for %s", protokoll.Wort(m.Name), uid)
		ws = c.wuensche(r.Context())
	}
	for _, e := range c.kannMit(ws, texte.Von(r)).Module {
		if e.Name == m.Name {
			answer(w, http.StatusOK, e)
		}
	}
}
