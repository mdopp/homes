package pages

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"net/http"
	"slices"
	"time"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// PairDevice is where the app pairs itself (haus#6): after the person enters
// Homes' address, the app opens /pair-device?pruefsumme=… in a Custom Tab, where
// the browser's Authelia session is. GET only asks. POST redirects to the app's
// pair link with a one-time code, worth nothing without the secret the
// pruefsumme is of (Koppeln, ADR 0011); with entfernen it removes one of the
// person's own phones, listed below. An app from before the code names no
// pruefsumme and still gets its token in the link, until the old way ends (ADR 0011 §5).
func PairDevice(store *devices.Store, family StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Header.Get("Remote-User")
		if user == "" {
			http.Error(w, "kein Remote-User: diese Seite gehört hinter Authelia", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		r.ParseForm()
		pfad, summe := "/pair-device", r.Form.Get("pruefsumme")
		if r.Form.Has("pruefsumme") {
			if !devices.IstPruefsumme(summe) { // never the old way instead
				http.Error(w, texte.Von(r).T("koppeln.anfrage"), http.StatusBadRequest)
				return
			}
			pfad += "?pruefsumme=" + summe
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(adminHead(r, family, "Telefon koppeln").String() +
				"<h1>Dieses Telefon koppeln</h1><p>Die App bekommt einen eigenen Zugang, der " + html.EscapeString(user) + " gehört.</p>" +
				"<form method=post action=" + pfad + " data-ganz><input name=name placeholder='Name, z.B. Pixel von Anna'> <button data-laeuft='Koppelt …'>Koppeln</button></form>" + deineTelefone(r, store, user, pfad)))
			return
		}
		if id := r.Form.Get("entfernen"); id != "" { // one's own only; the admins' page removes any (geraete.go)
			if !slices.ContainsFunc(store.List(), func(d devices.Device) bool { return d.ID == id && d.UID == user }) || store.Revoke(id) != nil {
				http.Error(w, texte.Von(r).T("telefone.fremd"), http.StatusNotFound)
				return
			}
			http.Redirect(w, r, pfad, http.StatusSeeOther)
			return
		}
		fragment := ""
		if summe != "" {
			fragment = "code=" + store.Anbieten(r.Form.Get("name"), user, summe)
		} else {
			d, tok, err := store.Mint(r.Form.Get("name"), user)
			if err != nil {
				http.Error(w, familySentence("pair", err, texte.Von(r).T("koppeln.fehler")), http.StatusInternalServerError)
				return
			}
			protokoll.Printf("homes: pair: phone %s paired the old way, its token in the link", protokoll.Wort(d.ID))
			fragment = "token=" + tok + "&id=" + d.ID
		}
		// Location set by hand: the app's intent filter matches …://pair exactly.
		w.Header().Set("Location", app.Scheme+"://pair#"+fragment)
		w.WriteHeader(http.StatusFound)
	}
}

// KoppelnPath is where the app fetches its token. Without a login: the phone
// has none yet, and the code with its secret is what it shows.
const KoppelnPath = "/napi/koppeln"

// Koppeln is POST /napi/koppeln {code, geheimnis} → {token, id}: the token of
// a pairing its person confirmed, once, over HTTPS (ADR 0011). A refusal is
// {fehler}, one sentence the app shows. The app is no browser: what comes from
// a page, Homes' own included, is refused.
func Koppeln(store *devices.Store) http.HandlerFunc {
	d := &gastDrossel{je: map[string]*eimer{}, now: time.Now}
	return func(w http.ResponseWriter, r *http.Request) {
		nein := func(status int, wort texte.ID) {
			rundgangAntwort(w, status, map[string]string{"fehler": texte.Von(r).T(wort)})
		}
		if herkunft(r) != ungesagt {
			nein(http.StatusForbidden, "seite.fremd")
			return
		}
		if !d.darf(anschluss(clientIP(r)), 10, 6*time.Second) {
			nein(http.StatusTooManyRequests, "koppeln.viele")
			return
		}
		var in struct{ Code, Geheimnis string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in) != nil {
			nein(http.StatusBadRequest, "koppeln.anfrage")
			return
		}
		g, tok, err := store.Einloesen(in.Code, in.Geheimnis)
		switch {
		case errors.Is(err, devices.ErrCode):
			nein(http.StatusGone, "koppeln.vorbei")
		case err != nil:
			protokoll.Printf("homes: pair: %v", err)
			nein(http.StatusInternalServerError, "koppeln.fehler")
		default:
			rundgangAntwort(w, http.StatusOK, map[string]string{"token": tok, "id": g.ID})
		}
	}
}

// deineTelefone is the person's own paired phones, each with „Entfernen“; ""
// before the first.
func deineTelefone(r *http.Request, store *devices.Store, user, pfad string) string {
	zeilen := ""
	for _, d := range store.List() {
		if d.UID == user {
			zeilen += telefonZeile(r, d, pfad, "")
		}
	}
	if zeilen == "" {
		return ""
	}
	sp := texte.Von(r)
	return "<h2 id=telefone>" + sp.T("telefone.deine") + "</h2><p class=k>" + html.EscapeString(sp.T("telefone.wie")) + "</p><table>" + zeilen + "</table>"
}

// telefonZeile is one paired phone's row: its name, whose (wem, on the
// admins' page), since when and last seen, and „Entfernen“ posting to pfad.
func telefonZeile(r *http.Request, d devices.Device, pfad, wem string) string {
	sp := texte.Von(r)
	last := sp.T("telefone.nie")
	if !d.LastSeen.IsZero() {
		last = d.LastSeen.Local().Format("02.01. 15:04")
	}
	if wem != "" {
		wem += " · "
	}
	return "<tr><td>" + html.EscapeString(d.Name) + "</td><td class=k>" + html.EscapeString(wem+fmt.Sprintf(sp.T("telefone.zuletzt"), d.Created.Local().Format("02.01.2006"), last)) +
		"</td><td><form method=post action=" + pfad + ` data-frage="` + html.EscapeString(sp.T("telefone.frage")) + `"><input type=hidden name=entfernen value=` + d.ID + "><button data-laeuft='Entfernt …'>" + sp.T("telefone.entfernen") + "</button></form></td></tr>"
}
