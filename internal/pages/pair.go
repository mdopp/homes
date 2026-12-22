package pages

import (
	"fmt"
	"html"
	"net/http"
	"slices"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/texte"
)

// PairDevice is where the app pairs itself (haus#6): after the person enters
// Homes' address, the app opens /pair-device in a Custom Tab, where the
// browser's Authelia session is. GET only asks; a prefetch mints nothing.
// POST mints a device for the logged-in person and redirects to the app's
// pair link with the token in the fragment, which never reaches a proxy log;
// with entfernen it removes one of the person's own phones, listed below.
func PairDevice(store *devices.Store, family StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Header.Get("Remote-User")
		if user == "" {
			http.Error(w, "kein Remote-User: diese Seite gehört hinter Authelia", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodPost {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(adminHead(r, family, "Telefon koppeln").String() +
				"<h1>Dieses Telefon koppeln</h1><p>Die App bekommt einen eigenen Zugang, der " + html.EscapeString(user) + " gehört.</p>" +
				"<form method=post action=/pair-device data-ganz><input name=name placeholder='Name, z.B. Pixel von Anna'> <button data-laeuft='Koppelt …'>Koppeln</button></form>" + deineTelefone(r, store, user)))
			return
		}
		r.ParseForm()
		if id := r.Form.Get("entfernen"); id != "" { // one's own only; the admins' page removes any (geraete.go)
			if !slices.ContainsFunc(store.List(), func(d devices.Device) bool { return d.ID == id && d.UID == user }) || store.Revoke(id) != nil {
				http.Error(w, texte.Von(r).T("telefone.fremd"), http.StatusNotFound)
				return
			}
			http.Redirect(w, r, "/pair-device", http.StatusSeeOther)
			return
		}
		d, tok, err := store.Mint(r.Form.Get("name"), user)
		if err != nil {
			http.Error(w, familySentence("pair", err, "Die Kopplung ließ sich gerade nicht anlegen. Versuch es noch einmal."), http.StatusInternalServerError)
			return
		}
		// Location set by hand: the app's intent filter matches …://pair exactly.
		w.Header().Set("Location", app.Scheme+"://pair#token="+tok+"&id="+d.ID)
		w.WriteHeader(http.StatusFound)
	}
}

// deineTelefone is the person's own paired phones, each with „Entfernen“; ""
// before the first.
func deineTelefone(r *http.Request, store *devices.Store, user string) string {
	zeilen := ""
	for _, d := range store.List() {
		if d.UID == user {
			zeilen += telefonZeile(r, d, "/pair-device", "")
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
