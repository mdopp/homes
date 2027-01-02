package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/protokoll"
)

// Homes in Home Assistant's own menu, where it runs beside it (ADR 0014).

// haSchluessel is Laib's secret for the two, "" without one: no door then, and no page of it.
func haSchluessel() string {
	if k := os.Getenv("HOMES_HA_BRUECKE_KEY"); len(k) >= 20 && os.Getenv("HOMES_HA_BRUECKE_LISTEN") != "" {
		return k
	}
	return ""
}

// haVerbunden is who is who there; nil without the door, or when the file cannot be read.
func haVerbunden(dir string) *haapp.Verbunden {
	if haSchluessel() == "" {
		return nil
	}
	v, err := haapp.VerbundenIn(dir, os.Getenv("HOMES_HA_KENNUNGEN"))
	if err != nil {
		protokoll.Printf("homes: ha: no entries in Home Assistant's menu, who is who cannot be read: %v", err)
		return nil
	}
	return v
}

// haPersonen lets these pages ask cfg as the person they are for; nil without
// the door, and then only a paired phone may.
func haPersonen(alsApp bool, v *haapp.Verbunden, cfg *napi.Config) *haapp.Ausweis {
	if !alsApp && v == nil {
		return nil
	}
	a, geraet, gilt := haapp.NeuerAusweis(), cfg.Whoami, cfg.Validate
	cfg.Whoami = func(b string) (string, bool) {
		if p, ok := a.Wer(b); ok {
			return p, true
		}
		return geraet(b)
	}
	cfg.Validate = func(ctx context.Context, b string) bool {
		_, ok := a.Wer(b)
		return ok || gilt(ctx, b)
	}
	return a
}

// haNapi is what the pages ask of the app's API; nothing else of it is behind
// Home Assistant: nothing an admin does, and nothing that acts on the house.
var haNapi = []string{
	"GET /napi/einkauf", "POST /napi/einkauf", "GET /napi/rezepte",
	"GET /napi/notizen", "POST /napi/notizen", "POST /napi/merken",
	"GET /napi/hoeren/podcasts", "POST /napi/hoeren/podcasts", "GET /napi/hoeren/podcasts/suche", "GET /napi/hoeren/podcasts/bild", "POST /napi/hoeren/podcasts/beenden",
	"POST /napi/hoeren/stelle", "GET /napi/hoeren/buecher", "GET /napi/hoeren/buecher/{id}", "GET /napi/hoeren/buecher/{id}/bild", "GET /napi/hoeren/buecher/{id}/datei/{datei}",
	"GET /napi/dokumente", "GET /napi/kontakte", "GET /napi/hoeren/musik", "GET /napi/hoeren/musik/lied/{id}", "GET /napi/hoeren/musik/bild/{id}",
}

// haAlltag are the pages behind that door: a person's, never an admin's.
func haAlltag(s site, f pages.StartConfig) []modul.Route {
	if s.haVerbunden == nil {
		return nil
	}
	rs := []modul.Route{
		{Muster: "GET " + haapp.Pfad, Handler: pages.HAAlltag(map[string]bool{"#raeume": f.HA != nil, "#musik": s.napi.Sammlung != nil, "#dokumente": f.Docs != nil, "#kontakte": f.Contacts != nil})},
		{Muster: "GET " + haapp.Pfad + "/folgen", Handler: pages.HAFolgen(f)},
	}
	if f.HA != nil {
		rs = append(rs, modul.Route{Muster: "GET " + haapp.Pfad + "/raeume", Handler: pages.HARaeume(f)}, modul.Route{Muster: "POST " + haapp.Pfad + "/raeume", Handler: pages.HARaeume(f)})
	}
	weiter := s.haAusweis.Weiter(napi.Handler(s.napi))
	for _, m := range haNapi {
		art, pfad, _ := strings.Cut(m, " ")
		rs = append(rs, modul.Route{Muster: art + " " + haapp.Pfad + pfad, Handler: weiter})
	}
	for i := range rs {
		rs[i].Klasse = modul.Person
	}
	return rs
}

// haGetrennt takes them out of the one table: behind Homes' own login they are not.
func haGetrennt(rs []modul.Route, alsApp bool) (vorn, dort []modul.Route) {
	if alsApp { // its own doors have them all
		return rs, nil
	}
	for _, r := range rs {
		if _, pfad, _ := strings.Cut(r.Muster, " "); pfad == haapp.Pfad || strings.HasPrefix(pfad, haapp.Pfad+"/") {
			dort = append(dort, r)
		} else {
			vorn = append(vorn, r)
		}
	}
	return vorn, dort
}

// haVerbinden is the one page of it behind Homes' own login.
func haVerbinden(s site) []modul.Route {
	if s.haVerbunden == nil {
		return nil
	}
	h := pages.HAVerbinden(s.haVerbunden)
	return []modul.Route{{Muster: "GET " + pages.HAVerbindenPfad, Handler: h, Klasse: modul.Person}, {Muster: "POST " + pages.HAVerbindenPfad, Handler: h, Klasse: modul.Person}}
}

// haMenue are the entries: by everyday life, and only what this house has. The
// archive and Laib keep their own doors, with the second factor.
func haMenue(s site) []haapp.Punkt {
	f := familyOf(s)
	var out []haapp.Punkt
	dazu := func(pfad, name, bild string, teile ...string) {
		if teile = slices.DeleteFunc(teile, func(t string) bool { return t == "" }); len(teile) > 0 {
			out = append(out, haapp.Punkt{Pfad: pfad, Name: name, Bild: bild, Teile: teile})
		}
	}
	wenn := func(da bool, teil string) string {
		if da {
			return teil
		}
		return ""
	}
	dazu("zuhause", "Zuhause", "mdi:home-outline", wenn(f.HA != nil, "raeume"))
	dazu("einkauf-rezepte", "Einkauf & Rezepte", "mdi:basket-outline", wenn(f.Einkauf != nil, "einkauf"), wenn(f.Einkauf != nil && f.Notes != nil, "rezepte"))
	dazu("hoeren", "Hören", "mdi:headphones", wenn(f.Podcasts != nil, "hoeren"), wenn(s.napi.Sammlung != nil, "musik"))
	dazu("notizen-dokumente", "Notizen & Dokumente", "mdi:file-document-outline", wenn(f.Notes != nil, "notizen"), wenn(f.Docs != nil, "dokumente"))
	dazu("kontakte", "Kontakte", "mdi:account-multiple-outline", wenn(f.Contacts != nil, "kontakte"))
	if web := einrichten.Web("media", s.domain); s.napi.Sammlung != nil && web != "" { // the collection is Jellyfin's
		out = append(out, haapp.Punkt{Pfad: "sehen", Name: "Sehen", Bild: "mdi:movie-open-outline", Link: web, Text: "Filme und Serien aus Jellyfin auf dieser Box. Es öffnet sich in einem neuen Tab und fragt dort, wer du bist."})
	}
	if s.gesichter != nil && s.gesichter.Web != "" {
		out = append(out, haapp.Punkt{Pfad: "fotos", Name: "Fotos", Bild: "mdi:image-multiple-outline", Link: s.gesichter.Web, Text: "Deine Fotos und Videos liegen in Immich auf dieser Box. Es öffnet sich in einem neuen Tab."})
	}
	if s.napi.Reitti != nil && s.napi.Reitti.PublicURL != "" {
		out = append(out, haapp.Punkt{Pfad: "standort", Name: "Wo ich war", Bild: "mdi:map-marker-path", Link: s.napi.Reitti.PublicURL, Text: "Deine Wege und Orte. Die Seite öffnet sich in einem neuen Tab und fragt dort, wer du bist."})
	}
	if len(f.Archive) > 0 && f.ArchivURL != "" {
		out = append(out, haapp.Punkt{Pfad: "archiv", Name: "Archiv", Bild: "mdi:archive-outline", Link: f.ArchivURL, Text: "Deine Nachrichten und Mails liegen verschlüsselt in deinem eigenen Archiv. Es öffnet sich in einem neuen Tab und fragt dort noch einmal, ob du es bist."})
	}
	if s.publicURL != "" && s.napi.Einrichtung != nil {
		pfad, text := pages.HaushaltPfad, "Personen und Gäste einladen, Telefone verbinden, die Adresse des Hauses."
		if len(homesSetup(s)) > 0 {
			pfad, text = setupPfad, "Neue Geräte verbinden und ihrem Raum geben, Personen und Gäste einladen."
		}
		out = append(out, haapp.Punkt{Pfad: "homes-setup", Name: "Homes Setup", Bild: "mdi:home-edit-outline", Link: strings.TrimRight(s.publicURL, "/") + pfad, Admin: true, Text: text + " Die Seite öffnet sich in einem neuen Tab und fragt dort, ob du Admin bist."})
	}
	if s.laibURL != "" {
		out = append(out, haapp.Punkt{Pfad: "laib", Name: "Laib", Bild: "mdi:bread-slice-outline", Link: s.laibURL, Admin: true, Text: "Laib hält die Box in Ordnung: Freigaben, Updates und Sicherungen. Die Seite öffnet sich in einem neuen Tab."})
	}
	return out
}

// haBruecke is the door; fort says whose account is gone.
func haBruecke(s site, key string, dort []modul.Route, fort func(login string) bool) (http.Handler, error) {
	paket, err := homes.Integration()
	if err != nil {
		return nil, err
	}
	s.proxySecret = rand.Text() // its own: what this door lets in is nobody at the other
	return haapp.Bruecke{Key: key, Secret: s.proxySecret, Menue: haMenue(s), Paket: paket, Fremd: pages.HAFremd(s.haVerbunden, s.publicURL), Weiter: aufstellen(s, dort),
		Wer: func(id, nummer string) string {
			if l := s.haVerbunden.Login(cmp.Or(id, "-"), nummer); l != "" && !fort(l) {
				return l
			}
			return ""
		}}, nil
}

// haOeffnen opens it on a port of its own until ctx ends.
func haOeffnen(ctx context.Context, s site, dort []modul.Route, fort func(login string) bool) {
	if s.haVerbunden == nil {
		return
	}
	h, err := haBruecke(s, haSchluessel(), dort, fort)
	if err != nil {
		protokoll.Printf("homes: ha: no entries in Home Assistant's menu: %v", err)
		return
	}
	srv := &http.Server{Addr: os.Getenv("HOMES_HA_BRUECKE_LISTEN"), Handler: h, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 3 * time.Minute}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	go func() {
		protokoll.Printf("homes: ha: the door for Home Assistant's menu is open")
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			protokoll.Printf("homes: ha: the door for Home Assistant's menu: %v", err)
		}
	}()
}
