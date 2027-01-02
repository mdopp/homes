package pages

import (
	"encoding/json"
	"html"
	"net/http"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// kindWege is all a child asks Homes for (ADR 0015): its rooms, the shopping
// list, what it hears itself, and what its phone needs to be paired. A new
// route is not a child's until it stands here (TestEinKindHatNurDieseWege).
var kindWege = []string{
	"GET /symbol/", "GET /abmelden", "GET /willkommen", "GET /pair-device", "POST /pair-device",
	"GET " + HAVerbindenPfad, "POST " + HAVerbindenPfad,
	"GET " + haapp.Pfad, "GET " + haapp.Pfad + "/folgen", "GET " + haapp.Pfad + "/raeume", "POST " + haapp.Pfad + "/raeume",

	"GET /napi/whoami", "GET /napi/kann", "GET /napi/start", "GET /napi/assistent", "GET /napi/box/home", "GET /napi/jetzt",
	"GET /napi/geraete", "POST /napi/geraete", "GET /napi/geraet", "POST /napi/ha/call",
	"GET /napi/portal/state", "GET /napi/portal/active", "GET /napi/portal/favorites", "GET /napi/portal/start/addable", "GET /napi/portal/events", "POST /napi/portal/watch",
}

// kindTeile are paths the app and Home Assistant's menu both have.
var kindTeile = []string{
	"GET /napi/einkauf", "POST /napi/einkauf", "POST /napi/einkauf/gesagt",
	"GET /napi/hoeren/podcasts", "POST /napi/hoeren/podcasts", "GET /napi/hoeren/podcasts/suche", "GET /napi/hoeren/podcasts/bild", "POST /napi/hoeren/podcasts/beenden",
	"POST /napi/hoeren/stelle", "GET /napi/hoeren/ueber",
	"GET /napi/hoeren/buecher", "GET /napi/hoeren/buecher/{id}", "GET /napi/hoeren/buecher/{id}/bild", "GET /napi/hoeren/buecher/{id}/datei/{datei}",
	"GET /napi/hoeren/lautsprecher", "POST /napi/hoeren/lautsprecher", "POST /napi/hoeren/lautsprecher/holen", "POST /napi/hoeren/lautsprecher/steuern",
	"GET /napi/hoeren/musik", "GET /napi/hoeren/musik/{was}/{id}", "GET /napi/hoeren/musik/lautsprecher", "POST /napi/hoeren/musik/{was}", "POST /napi/hoeren/musik/lautsprecher/steuern",
	"GET /napi/hoeren/radio", "GET /napi/hoeren/radio/suche",
}

// kindMux knows a child's paths as the real table does, its wildcards too.
func kindMux() *http.ServeMux {
	m, alle := http.NewServeMux(), slices.Concat(kindWege, kindTeile)
	for _, w := range kindTeile {
		alle = append(alle, strings.Replace(w, " ", " "+haapp.Pfad, 1))
	}
	for _, w := range alle {
		m.Handle(w, http.NotFoundHandler()) // asked only whether it is there, never served
	}
	return m
}

// KindWache holds every request of a child to what is a child's, before the
// guard of its class: the phone's (whoami says whose it is) and the browser's.
// An admin is none, whatever the list says. While the list cannot be read only
// admins come in.
func KindWache(cfg StartConfig, secret string, whoami func(bearer string) (string, bool)) func(k modul.Klasse, next http.Handler) http.Handler {
	erlaubt, inDerApp := kindMux(), seitenWache(secret, false, InDerApp(cfg, ""))
	return func(k modul.Klasse, next http.Handler) http.Handler {
		if cfg.KinderListe == nil || k != modul.Person && k != modul.Admin && k != modul.Geraet {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			login := kindLogin(k, r, whoami)
			if login == "" || cfg.Einrichtung.IstAdmin(login) || k != modul.Geraet && isAdmin(r) {
				next.ServeHTTP(w, r)
				return
			}
			raeume, kind, err := cfg.KinderListe.Wer(login)
			if err != nil {
				protokoll.Printf("homes: %v", err)
				kindNein(w, r, http.StatusServiceUnavailable, "kind.unlesbar")
				return
			}
			if !kind {
				next.ServeHTTP(w, r)
				return
			}
			_, muster := erlaubt.Handler(r)
			switch {
			case muster != "":
				next.ServeHTTP(w, r.WithContext(daheim.Kind(r.Context(), kindGrenze(r, cfg, raeume), daheim.Zuhause(r))))
			case k == modul.Geraet: // as a path this box does not have: the app leaves it out
				fdSagen(w, http.StatusNotFound, map[string]any{"ok": false, "reason": "not_found"})
			case r.Method == http.MethodGet && (r.URL.Path == "/" || r.URL.Path == "/start"):
				inDerApp.ServeHTTP(w, r)
			default:
				kindNein(w, r, http.StatusForbidden, "kind.nicht-dein")
			}
		})
	}
}

// kindLogin is who asks: the phone's person, or the browser's, whom the guard
// behind this one believes only with the proxy's secret.
func kindLogin(k modul.Klasse, r *http.Request, whoami func(bearer string) (string, bool)) string {
	if k != modul.Geraet {
		return r.Header.Get("Remote-User")
	}
	login := ""
	if b, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && whoami != nil {
		login, _ = whoami(b)
	}
	return login
}

// kindGrenze: what a guest invited to these rooms may act on, so no door, no
// garage and no lock; and the household's shopping list, which is no device.
func kindGrenze(r *http.Request, cfg StartConfig, raeume []string) daheim.Grenze {
	g := gastGrenze(r.Context(), cfg, gast.Einladung{Raeume: raeume})
	return func(id string) bool { return strings.HasPrefix(id, "todo.") || g(id) }
}

func kindNein(w http.ResponseWriter, r *http.Request, code int, wort texte.ID) {
	satz := texte.Von(r).T(wort)
	if strings.Contains(r.URL.Path, "/napi/") || r.Method != http.MethodGet {
		fdSagen(w, code, map[string]any{"ok": false, "error": satz, "fehler": satz})
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'self'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	w.Write([]byte(`<!doctype html><meta charset=utf-8><meta name=viewport content="width=device-width"><title>Homes</title><p>` + html.EscapeString(satz)))
}

// kindJSON is a person's „Familie oder Kind“ on the admins' page.
type kindJSON struct {
	Kind   bool     `json:"kind"`
	Raeume []string `json:"raeume"` // the rooms it switches
}

// kindRaeume are the rooms with something a child may switch; none while Home Assistant is silent.
func kindRaeume(r *http.Request, cfg StartConfig) []string {
	out := []string{}
	if cfg.HA == nil {
		return out
	}
	states, err := cfg.HA.States(r.Context())
	reg, ok := cfg.HA.CachedRegistry(r.Context())
	if err != nil || !ok {
		return out
	}
	for _, x := range gaesteRaeume(states, reg) {
		if x.name != "" {
			out = append(out, x.name)
		}
	}
	return out
}

// kindSetzen is the admins' choice for login, one of the household and no admin.
func kindSetzen(r *http.Request, cfg StartConfig, login string, body json.RawMessage) (texte.ID, int) {
	var k kindJSON
	if cfg.KinderListe == nil || json.Unmarshal(body, &k) != nil {
		return "mitbewohner.nein", http.StatusBadRequest
	}
	da := kindRaeume(r, cfg)
	if slices.ContainsFunc(k.Raeume, func(x string) bool { return !slices.Contains(da, x) }) {
		return "mitbewohner.nein", http.StatusBadRequest
	}
	if err := cfg.KinderListe.Setzen(login, k.Kind, k.Raeume); err != nil {
		protokoll.Printf("homes: %v", err)
		return "kind.nicht-gespeichert", http.StatusServiceUnavailable
	}
	protokoll.Printf("homes: kinder: a person is now a child: %t, rooms %d", k.Kind, len(k.Raeume))
	return "", 0
}
