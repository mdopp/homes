package pages

import (
	"errors"
	"mime"
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ablage"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// FreundPrefix is a friend's address (homes ADR 0012): the guest's door below
// /napi/, which Laib lets past the login from anywhere. It opens only
// invitations with Fern, and away from the house only what gast.Draussen leaves.
const FreundPrefix = "/napi/gast/"

// FotosPrefix is a friend's Immich: /napi/fotos/<Fotoschluessel>, the server
// address their Immich app is given. Behind it is Immich's API alone, for one
// friend; Immich still asks for its own login, and its pages stay at home.
const FotosPrefix = "/napi/fotos/"

func gastVonFern(r *http.Request) bool { return strings.HasPrefix(r.URL.Path, FreundPrefix) }

// gastZu: this door is closed to where r comes from.
func gastZu(r *http.Request) bool { return !gastVonFern(r) && !daheim.Zuhause(r) }

// gastPfad is token's address at the door r came to.
func gastPfad(r *http.Request, token string) string {
	if gastVonFern(r) {
		return FreundPrefix + token
	}
	return GastPrefix + token
}

// gastHier is gastWer, cut to where the request comes from: at the friend's
// door an invitation without Fern is none, and away from the house nothing of
// it is left. Every answer to a guest is made from what this gives.
func gastHier(b *gast.Buch, r *http.Request, token string) (gast.Einladung, gast.Person, error) {
	e, p, err := gastWer(b, r, token)
	if gastVonFern(r) && e.Fern == nil && (err == nil || !errors.Is(err, gast.ErrWeg)) {
		return gast.Einladung{}, gast.Person{}, gast.ErrWeg
	}
	if !daheim.Zuhause(r) {
		e = e.Draussen()
	}
	return e, p, err
}

// gastFernAngebot is what the form offers for a friend.
func gastFernAngebot(cfg StartConfig, sp texte.Sprache) []gastWahl {
	out := []gastWahl{{"fern", "zugang", sp.T("gaeste.fern")}}
	if cfg.Freunde != nil {
		out = append(out, gastWahl{"fern", "ordner", sp.T("gaeste.ordner")})
	}
	if cfg.Immich != nil {
		out = append(out, gastWahl{"fern", "fotos", sp.T("gaeste.fotos")})
	}
	return out
}

// gastFern is it as ticked; a folder or the photos alone mean from anywhere too.
func gastFern(cfg StartConfig, f url.Values) *gast.Fern {
	if len(f["fern"]) == 0 {
		return nil
	}
	return &gast.Fern{Ordner: cfg.Freunde != nil && slices.Contains(f["fern"], "ordner"), Fotos: cfg.Immich != nil && slices.Contains(f["fern"], "fotos")}
}

// --- the folder ------------------------------------------------------------

func (g gastFrage) ordner() (*ablage.Ablage, error) {
	if g.e.Fern == nil || !g.e.Fern.Ordner || g.cfg.Freunde == nil {
		return nil, errNichtGast
	}
	return g.cfg.Freunde, nil
}

// ablageFehler says what the folder could not do; nil: said, or nothing wrong.
func (g gastFrage) ablageFehler(w http.ResponseWriter, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ablage.ErrWeg):
		napi.Fehler(w, http.StatusNotFound, g.sp.T("freund.datei.weg"))
	case errors.Is(err, ablage.ErrName):
		napi.Fehler(w, http.StatusBadRequest, g.sp.T("freund.datei.name"))
	case errors.Is(err, ablage.ErrVoll):
		napi.Fehler(w, http.StatusInsufficientStorage, g.sp.T("freund.datei.voll"))
	default:
		protokoll.Printf("homes: gast %s: the folder: %v", protokoll.Wort(g.e.ID), err)
		napi.Fehler(w, http.StatusInternalServerError, g.sp.T("freund.datei.nicht"))
	}
	return nil
}

func (g gastFrage) dateien(w http.ResponseWriter, _ *http.Request) error {
	a, err := g.ordner()
	if err != nil {
		return err
	}
	ds, frei, err := a.Liste(g.p.ID)
	if err != nil {
		return g.ablageFehler(w, err)
	}
	napi.Sag(w, map[string]any{"dateien": ds, "frei": frei})
	return nil
}

// ohneSkript: what a friend put here is shown by no browser as a page of
// Homes, whatever it is.
func ohneSkript(h http.Header) {
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
}

func (g gastFrage) datei(w http.ResponseWriter, r *http.Request) error {
	a, err := g.ordner()
	if err != nil {
		return err
	}
	f, err := a.Oeffnen(g.p.ID, r.PathValue("name"))
	if err != nil {
		return g.ablageFehler(w, err)
	}
	defer f.Close()
	i, err := f.Stat()
	if err != nil {
		return g.ablageFehler(w, err)
	}
	ohneSkript(w.Header())
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": i.Name()}))
	http.ServeContent(w, r, "", i.ModTime(), f)
	return nil
}

func (g gastFrage) ablegen(w http.ResponseWriter, r *http.Request) error {
	a, err := g.ordner()
	if err != nil {
		return err
	}
	name, err := a.Legen(g.p.ID, r.PathValue("name"), r.Body)
	if err != nil {
		return g.ablageFehler(w, err)
	}
	napi.Sag(w, map[string]any{"name": name})
	return nil
}

func (g gastFrage) dateiWeg(w http.ResponseWriter, r *http.Request) error {
	a, err := g.ordner()
	if err != nil {
		return err
	}
	if err := a.Weg(g.p.ID, r.PathValue("name")); err != nil {
		return g.ablageFehler(w, err)
	}
	napi.Sag(w, map[string]any{"ok": true})
	return nil
}

// --- the photos ------------------------------------------------------------

// fotos is the address for the friend's Immich app.
func (g gastFrage) fotos(w http.ResponseWriter, r *http.Request) error {
	if g.e.Fern == nil || !g.e.Fern.Fotos || g.cfg.Immich == nil {
		return errNichtGast
	}
	napi.Sag(w, map[string]any{"adresse": strings.TrimSuffix(gastBasis(g.cfg, r), "/") + FotosPrefix + g.p.Fotoschluessel()})
	return nil
}

// How often one friend may try to log in to Immich: a burst, then one each takt.
const fotosNeuPro, fotosNeuTakt = 10, time.Minute

// fotosZeit is how long one upload may take.
const fotosZeit = 6 * time.Hour

// fotosWeg says whether rest is Immich's API as its app asks it: never what
// administers Immich, nor the household's login. Immich's router does not
// tell cases apart, so neither does this.
func fotosWeg(rest string) bool {
	if rest == ".well-known/immich" {
		return true
	}
	k := strings.ToLower(rest)
	if !strings.HasPrefix(k, "api/") || path.Clean("/"+rest) != "/"+strings.TrimSuffix(rest, "/") {
		return false
	}
	for _, zu := range []string{"admin", "oauth", "system-config", "system-metadata", "jobs", "queues", "libraries", "api-keys"} {
		if t := strings.TrimPrefix(k, "api/"); t == zu || strings.HasPrefix(t, zu+"/") {
			return false
		}
	}
	return true
}

// Fotos passes a friend's Immich app on to Immich. The key in the address is
// the friend's (gast.Fotos) and ends with their invitation; one that is none
// learns nothing. The address is never logged: the key is in it.
func Fotos(cfg StartConfig) http.HandlerFunc {
	d := &gastDrossel{je: map[string]*eimer{}, now: time.Now}
	if cfg.Now != nil {
		d.now = cfg.Now
	}
	weiter := &httputil.ReverseProxy{
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(cfg.Immich)
			p.SetXForwarded()
		},
		FlushInterval: -1,
		ModifyResponse: func(a *http.Response) error {
			ohneSkript(a.Header)
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if r.Context().Err() == nil {
				protokoll.Printf("homes: a friend's photos: Immich did not answer")
			}
			w.WriteHeader(http.StatusBadGateway)
		},
	}
	return func(w http.ResponseWriter, r *http.Request) {
		schluessel, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, FotosPrefix), "/")
		nein := func(code int) {
			w.Header().Set("Retry-After", strconv.Itoa(60))
			http.Error(w, http.StatusText(code), code)
		}
		if !d.darf("i "+anschluss(clientIP(r)), 10*gastNapiPro, gastNapiTakt/10) {
			nein(http.StatusTooManyRequests)
			return
		}
		_, p, err := cfg.Gaeste.Fotos(schluessel)
		if err != nil || !fotosWeg(rest) {
			napi.NoSuchPath(w, r)
			return
		}
		if strings.EqualFold(strings.TrimSuffix(rest, "/"), "api/auth/login") && !d.darf("l "+p.ID, fotosNeuPro, fotosNeuTakt) {
			nein(http.StatusTooManyRequests)
			return
		}
		if r.Method != http.MethodGet && r.ContentLength != 0 {
			http.NewResponseController(w).SetReadDeadline(time.Now().Add(fotosZeit))
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path, r2.URL.RawPath = "/"+rest, ""
		weiter.ServeHTTP(w, r2)
	}
}
