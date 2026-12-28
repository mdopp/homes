package pages

import (
	"cmp"
	"errors"
	"fmt"
	"html"
	"mime"
	"net/http"
	"strings"

	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/zertifikat"
)

// The photos from anywhere (owner 2026-12-28, homes ADR 0013): Immich's own
// address asks each device for its certificate, and these are Homes' parts of
// it: Caddy's question, the page a new device fetches its file from, and the
// admins' list in the app.

const (
	// ZertifikatPfad is what Caddy asks before every request to that address
	// (forward_auth); below it are the pages to fetch a file.
	ZertifikatPfad = "/napi/zertifikat"
	// zertifikatKopf carries the SHA-256 of the certificate the device showed.
	// Caddy writes it itself and drops a client's own. Somebody asking here
	// directly learns only whether a fingerprint they know is on the list.
	zertifikatKopf = "X-Homes-Zertifikat"
)

const (
	saysZertNur  = "Geräte für die Fotos verwalten können nur die Admins der Box."
	saysZertName = "Gib dem Gerät einen Namen mit höchstens 40 Zeichen."
	saysZertVoll = "Mehr als 30 Geräte gehen nicht. Sperr erst eins, das du nicht mehr brauchst."
	saysZertWeg  = "Dieses Gerät steht nicht mehr in der Liste."
	saysZertHaus = "Das hat gerade nicht geklappt. Versuch es gleich noch einmal."
)

// Zertifikat answers Caddy and hands a new device its file, once.
func Zertifikat(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sp, nonce, h := texte.Von(r), frageNonce(), w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
		token, seite := strings.CutPrefix(r.URL.Path, ZertifikatPfad+"/")
		switch {
		case !seite:
			if cfg.Zertifikate.Erlaubt(r.Header.Get(zertifikatKopf)) {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			zertHinweis(w, sp, nonce, http.StatusForbidden, "zert.fremd", "zert.fremd.text")
		case r.Method == http.MethodGet: // a messenger's preview looks too: only the button uses the link up
			if g, err := cfg.Zertifikate.Zum(token); err != nil {
				zertHinweis(w, sp, nonce, http.StatusNotFound, "zert.alt", "zert.alt.text")
			} else {
				zertSeite(w, sp, nonce, cfg, g)
			}
		case r.Method == http.MethodPost:
			g, err := cfg.Zertifikate.Holen(token)
			if err != nil {
				if !errors.Is(err, zertifikat.ErrWeg) {
					protokoll.Printf("homes: zertifikat: %v", err)
				}
				zertHinweis(w, sp, nonce, http.StatusNotFound, "zert.alt", "zert.alt.text")
				return
			}
			h.Set("Content-Type", "application/x-pkcs12")
			h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": "Homes-Fotos.p12"}))
			w.Write(g.P12)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}
}

func zertHinweis(w http.ResponseWriter, sp texte.Sprache, nonce string, code int, titel, text texte.ID) {
	b := gastKopf(sp, nonce, sp.T(titel))
	b.WriteString(gastOben + "<h1>" + html.EscapeString(sp.T(titel)) + "</h1><p>" + html.EscapeString(sp.T(text)) + "</p>")
	writePage(w, code, b)
}

// zertSeite is one step after the other, for a PC and for a phone; the address stands there to be opened or copied.
func zertSeite(w http.ResponseWriter, sp texte.Sprache, nonce string, cfg StartConfig, g zertifikat.Geraet) {
	t := func(id texte.ID) string { return html.EscapeString(sp.T(id)) }
	b := gastKopf(sp, nonce, sp.T("zert.titel"))
	b.WriteString(gastOben + "<h1>" + t("zert.titel") + "</h1><p>" + html.EscapeString(fmt.Sprintf(sp.T("zert.wozu"), g.Name)) +
		"</p><form method=post><button class=primary>" + t("zert.laden") + "</button></form><p class=muted>" + t("zert.einmal") + "</p>")
	liste := func(titel texte.ID, ids ...texte.ID) {
		b.WriteString("<h2>" + t(titel) + "</h2><ol>")
		for _, id := range ids {
			b.WriteString("<li>" + t(id) + "</li>")
		}
		b.WriteString("</ol>")
	}
	liste("zert.pc", "zert.pc.1", "zert.pc.2", "zert.pc.3")
	liste("zert.handy", "zert.handy.1", "zert.handy.2", "zert.handy.3")
	tuer := html.EscapeString(cfg.FotosTuer)
	b.WriteString("<h2>" + t("zert.adresse") + `</h2><p><a href="` + tuer + `">` + tuer + "</a></p>")
	writePage(w, http.StatusOK, b)
}

type zertEintrag struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Seit    int64  `json:"seit"`
	Bis     int64  `json:"bis"`
	Gesehen int64  `json:"gesehen,omitempty"`
	Wartet  bool   `json:"wartet,omitempty"` // its file was not fetched yet
}

// zertListe is GET and POST /napi/zertifikate. Link and Passwort are a new device's, said this once.
type zertListe struct {
	Geraete  []zertEintrag `json:"geraete"`
	Adresse  string        `json:"adresse"`
	Link     string        `json:"link,omitempty"`
	Passwort string        `json:"passwort,omitempty"`
}

// ZertifikateApp is the admins' devices for the photos: {tun: neu, name} or {tun: sperren, id}; nil without that door.
func ZertifikateApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	if cfg.Zertifikate == nil {
		return nil
	}
	return func(w http.ResponseWriter, r *http.Request, person string) {
		var f struct{ Tun, ID, Name string }
		if !adminFragt(w, r, cfg, person, &f, saysZertNur, saysZertHaus) {
			return
		}
		out := zertListe{Geraete: []zertEintrag{}, Adresse: cfg.FotosTuer}
		if r.Method == http.MethodPost {
			var err error
			switch f.Tun {
			case "neu":
				var token string
				if token, out.Passwort, err = cfg.Zertifikate.Neu(person, f.Name); err == nil {
					out.Link = cmp.Or(strings.TrimRight(cfg.PublicURL, "/"), "https://"+r.Host) + ZertifikatPfad + "/" + token
				}
			case "sperren":
				err = cfg.Zertifikate.Sperren(f.ID)
			default:
				err = zertifikat.ErrWeg
			}
			if err != nil {
				zertNein(w, err)
				return
			}
		}
		for _, g := range cfg.Zertifikate.Alle() {
			e := zertEintrag{ID: g.ID, Name: g.Name, Seit: g.Seit.UnixMilli(), Bis: g.Bis.UnixMilli(), Wartet: g.Abholen != ""}
			if !g.Gesehen.IsZero() {
				e.Gesehen = g.Gesehen.UnixMilli()
			}
			out.Geraete = append(out.Geraete, e)
		}
		fdSagen(w, http.StatusOK, out)
	}
}

// zertAbsagen are the refusals an admin can do something about.
var zertAbsagen = []struct {
	err  error
	code int
	satz string
}{
	{zertifikat.ErrName, http.StatusBadRequest, saysZertName},
	{zertifikat.ErrVoll, http.StatusConflict, saysZertVoll},
	{zertifikat.ErrWeg, http.StatusGone, saysZertWeg},
}

func zertNein(w http.ResponseWriter, err error) {
	for _, a := range zertAbsagen {
		if errors.Is(err, a.err) {
			azFehler(w, a.code, a.satz)
			return
		}
	}
	protokoll.Printf("homes: zertifikat: %v", err)
	azFehler(w, http.StatusServiceUnavailable, saysZertHaus)
}
