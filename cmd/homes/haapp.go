package main

import (
	"context"
	"crypto/rand"
	"net/http"
	"os"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/protokoll"
)

// haStart says whether Homes runs as Home Assistant's app, and then takes its
// place there before anything reads the environment.
func haStart() bool {
	if !haapp.An() {
		return false
	}
	haUmgebung = os.Environ()
	haapp.Umgebung()
	return true
}

// haUmgebung is what the Supervisor started Homes with.
var haUmgebung []string

// haNeustart runs Homes anew in its place, a moment after the answer is out:
// what is connected is read at the start, as under Laib.
func haNeustart() {
	time.AfterFunc(time.Second, func() {
		ich, err := os.Executable()
		if err == nil {
			err = syscall.Exec(ich, os.Args, haUmgebung)
		}
		protokoll.Fatalf("homes: ha-app: starting anew: %v", err) // the Supervisor's watchdog does it then
	})
}

// geheimnis is what the proxy before Homes proves itself with. Without it, or
// without Laib's token, Homes does not start; as Home Assistant's app it has
// neither, and the panel's door, in this very program, gets a word of its own.
func geheimnis(laib string, alsApp bool) string {
	if alsApp {
		return rand.Text()
	}
	if laib == "" {
		protokoll.Fatalf("homes: LAIB_TOKEN is required (minted on laib add homes as the homes hand)")
	}
	s := os.Getenv("HOMES_PROXY_SECRET")
	if s == "" {
		protokoll.Fatalf("homes: HOMES_PROXY_SECRET is required — Caddy sends it as X-Homes-Proxy, nothing else may reach the pages (ADR 0012 §3)")
	}
	return s
}

// haEinkauf takes Home Assistant's shopping list, also beside a Radicale: it is the one the voice knows.
func haEinkauf(alsApp bool, hh *haushalt.Config, c *ha.Client, wahl *haapp.Speicher, dir string) {
	if alsApp && c != nil {
		hh.Einkauf = einkauf.AusHA(c, func() string { return wahl.Wahl().Einkaufsliste })
		hh.Einkauf.Merken(dir)
	}
}

// haWahl is what the household chose in the panel; nil without the app.
func haWahl(alsApp bool, dir string) *haapp.Speicher {
	if !alsApp {
		return nil
	}
	s, err := haapp.Oeffnen(dir)
	if err != nil { // the displays work without it, and the next choice replaces it
		protokoll.Printf("homes: ha-app: reading the choice: %v", err)
	}
	return s
}

// haMenschen is who is who there; nil without the app.
func haMenschen(alsApp bool, dir string) *haapp.Menschen {
	if !alsApp {
		return nil
	}
	return haapp.MenschenIn(dir)
}

// haRouten are the pages only Homes as Home Assistant's app has.
func haRouten(s site, f pages.StartConfig) []modul.Route {
	if s.haNeben {
		s.haMenschen = haapp.MenschenIn(s.dataDir) // nobody has a limit there: the file is the app's
	}
	if !s.alsApp && !s.haNeben || f.Anzeigen == nil {
		return nil
	}
	displays, wahl := pages.HADisplays(f), pages.HAWahl(f)
	rs := []modul.Route{
		{Muster: "GET " + haapp.Pfad, Handler: pages.HAAlltag(map[string]bool{"#musik": s.napi.Sammlung != nil, "#dokumente": f.Docs != nil, "#kontakte": f.Contacts != nil}), Klasse: modul.Person},
		{Muster: "GET " + haapp.Pfad + "/folgen", Handler: pages.HAFolgen(f), Klasse: modul.Person},
		{Muster: "GET " + haapp.Pfad + "/wer", Handler: pages.HAWer(f), Klasse: modul.Person},
		{Muster: "GET " + haapp.Pfad + "/fragen", Handler: pages.HAFragen(f), Klasse: modul.Person},
		{Muster: "POST " + haapp.Pfad + "/fragen", Handler: pages.HAFragen(f), Klasse: modul.Person},
		{Muster: "GET " + haapp.Pfad + "/dienste", Handler: pages.HADienste(s.dataDir, haNeustart), Klasse: modul.Admin},
		{Muster: "POST " + haapp.Pfad + "/dienste", Handler: pages.HADienste(s.dataDir, haNeustart), Klasse: modul.Admin},
		{Muster: "GET " + haapp.Pfad + "/anzeigen", Handler: pages.HAPanel(), Klasse: modul.Admin},
		{Muster: "GET " + haapp.Pfad + "/displays", Handler: displays, Klasse: modul.Admin},
		{Muster: "POST " + haapp.Pfad + "/displays", Handler: displays, Klasse: modul.Admin},
		{Muster: "GET " + haapp.Pfad + "/wahl", Handler: wahl, Klasse: modul.Admin},
		{Muster: "POST " + haapp.Pfad + "/wahl", Handler: wahl, Klasse: modul.Admin},
		{Muster: "GET " + haapp.Pfad + "/qr.png", Handler: http.HandlerFunc(pages.HAQR), Klasse: modul.Admin},
		{Muster: "GET " + pages.DisplayPfad, Handler: http.HandlerFunc(pages.Display), Klasse: modul.Offen},
	}
	rs = append(rs,
		modul.Route{Muster: "GET " + haapp.Pfad + "/raeume", Handler: pages.HARaeume(f), Klasse: modul.Person},
		modul.Route{Muster: "POST " + haapp.Pfad + "/raeume", Handler: pages.HARaeume(f), Klasse: modul.Person},
		modul.Route{Muster: "GET " + haapp.Pfad + "/personen", Handler: pages.HAPersonen(f, s.haMenschen), Klasse: modul.Admin},
		modul.Route{Muster: "POST " + haapp.Pfad + "/personen", Handler: pages.HAPersonen(f, s.haMenschen), Klasse: modul.Admin})
	weiter := s.haAusweis.Weiter(napi.Handler(s.napi))
	for _, m := range haNapi {
		art, pfad, _ := strings.Cut(m, " ")
		rs = append(rs, modul.Route{Muster: art + " " + haapp.Pfad + pfad, Klasse: modul.Person, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			f.Einrichtung.SahAdmin(r.Header.Get("Remote-User"), slices.Contains(strings.Split(r.Header.Get("Remote-Groups"), ","), "admins")) // the guests are an admin's
			weiter(w, r)
		})})
	}
	for i := range rs {
		if rs[i].Klasse == modul.Person { // who it is decides, in one place for all of them
			rs[i].Handler = pages.HAPerson(f, s.haMenschen, rs[i].Handler)
		}
	}
	return rs
}

// haNapi is what the panel's pages ask of the app's API; nothing else of it
// is behind Home Assistant.
var haNapi = []string{
	"GET /napi/einkauf", "POST /napi/einkauf", "GET /napi/rezepte",
	"GET /napi/notizen", "POST /napi/notizen", "POST /napi/merken",
	"GET /napi/hoeren/podcasts", "POST /napi/hoeren/podcasts", "GET /napi/hoeren/podcasts/suche", "GET /napi/hoeren/podcasts/bild", "POST /napi/hoeren/podcasts/beenden",
	"POST /napi/hoeren/stelle", "GET /napi/hoeren/buecher", "GET /napi/hoeren/buecher/{id}", "GET /napi/hoeren/buecher/{id}/bild", "GET /napi/hoeren/buecher/{id}/datei/{datei}",
	"GET /napi/hoeren/lautsprecher", "POST /napi/hoeren/lautsprecher", "POST /napi/hoeren/lautsprecher/holen", "POST /napi/hoeren/lautsprecher/steuern",
	"GET /napi/dokumente", "GET /napi/kontakte", "GET /napi/hoeren/musik", "GET /napi/hoeren/musik/lied/{id}", "GET /napi/hoeren/musik/bild/{id}",
	"GET /napi/hoeren/musik/lautsprecher", "POST /napi/hoeren/musik/lautsprecher", "POST /napi/hoeren/musik/lautsprecher/steuern",
	"GET /napi/ausloeser/tags", "POST /napi/ausloeser/tag", "DELETE /napi/ausloeser/tag/{tag}",
	"GET /napi/fuer-dich", "POST /napi/fuer-dich", "GET /napi/gaeste", "POST /napi/gaeste",
}

// haTueren are where Homes listens and to what: as Home Assistant's app it
// opens the panel's door until ctx ends and gives back the house's.
func haTueren(ctx context.Context, alsApp bool, secret, addr string, menschen *haapp.Menschen, mux http.Handler) (string, http.Handler) {
	if !alsApp {
		return addr, mux
	}
	srv := &http.Server{Addr: ":" + haapp.TuerPort, Handler: haapp.Tuer(secret, mux), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 3 * time.Minute}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	go func() {
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			protokoll.Fatalf("homes: ha-app: the panel: %v", err)
		}
	}()
	return ":" + haapp.HausPort, haapp.Haus(secret, menschen, mux)
}

// haAssistent opens the assistant's door and tells Home Assistant of it, which
// then offers it to an admin; until that yes nobody uses it.
func haAssistent(ctx context.Context, alsApp bool, mux http.Handler) {
	if !alsApp {
		return
	}
	haTuer(ctx, haapp.AssistentPort, haapp.NurAssistent(mux))
	go haapp.Melden(ctx, "mcp", haapp.AssistentPort+haapp.AssistentPfad, os.Getenv("HOMES_HAUSHALT_TOKEN"))
}

// haBruecke opens the door of Homes' own integration, which shows its parts in
// Home Assistant's menu. Not among the app's ports: Home Assistant reaches it,
// the network does not.
func haBruecke(ctx context.Context, st site, secret, dir string, mux http.Handler, nebenan []modul.Route) {
	if !st.alsApp {
		haNebenan(ctx, st, nebenan)
		return
	}
	key, err := haapp.Schluessel(dir, "ha-integration")
	if err != nil { // the one entry „Homes“ works without it
		protokoll.Printf("homes: ha-app: the integration's key: %v", err)
		return
	}
	haTuer(ctx, haapp.BrueckePort, haapp.Bruecke(key, secret, haMenue(st), mux))
	go haapp.Melden(ctx, "homes", haapp.BrueckePort, key)
}

// haNebenan is the same door where Homes runs beside Home Assistant, under
// Laib: HOMES_HA_BRUECKE_KEY is Laib's secret for the two. It has pages of its
// own, the everyday ones of a person; what admins do stays behind the login of
// Homes itself, with its second factor from outside. Home Assistant says who
// somebody is only by a name both know: who has none there is nobody here.
func haNebenan(ctx context.Context, st site, rs []modul.Route) {
	if st.haNeben {
		haTuer(ctx, os.Getenv("HOMES_HA_BRUECKE_PORT"), haNeben(os.Getenv("HOMES_HA_BRUECKE_KEY"), st, rs))
	}
}

// haNebenAn: Laib gave Homes and Home Assistant a key for the menu, and a port.
func haNebenAn(alsApp bool) bool {
	return !alsApp && len(os.Getenv("HOMES_HA_BRUECKE_KEY")) >= 20 && os.Getenv("HOMES_HA_BRUECKE_PORT") != ""
}

// haGetrennt takes the pages for Home Assistant's menu out of rs where Homes
// runs beside it: they are behind their own door, and only a person's.
func haGetrennt(st site, rs []modul.Route) (vorne, nebenan []modul.Route) {
	if !st.haNeben {
		return rs, nil
	}
	for _, r := range rs {
		switch _, pfad, _ := strings.Cut(r.Muster, " "); {
		case pfad == pages.DisplayPfad: // the app's alone
		case pfad != haapp.Pfad && !strings.HasPrefix(pfad, haapp.Pfad+"/"):
			vorne = append(vorne, r)
		case r.Klasse == modul.Person:
			nebenan = append(nebenan, r)
		}
	}
	return vorne, nebenan
}

func haNeben(key string, st site, rs []modul.Route) http.Handler {
	st.proxySecret = rand.Text() // its own: what this door lets in is nobody at the other
	tuer := haapp.Bruecke(key, st.proxySecret, haMenue(st), aufstellen(st, rs))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Remote-User-Name") == "" && r.URL.Path != "/bereit" {
			http.Error(w, "Home Assistant kennt dich hier nur ohne deinen Namen im Haus. Melde dich dort einmal mit deinem Familienkonto an.", http.StatusForbidden)
			return
		}
		r.Header.Del("X-Remote-User-Groups") // no admin by this way
		tuer.ServeHTTP(w, r)
	})
}

// haMenue are the entries of Home Assistant's menu: by everyday life, and only
// what this house has. The archive and Laib keep their own doors, with the
// second factor.
func haMenue(st site) []haapp.Punkt {
	f := familyOf(st)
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
	dazu("einkauf-rezepte", "Einkauf & Rezepte", "mdi:basket-outline", wenn(f.Einkauf != nil, "einkauf"), wenn(f.Notes != nil, "rezepte"))
	dazu("hoeren", "Hören", "mdi:headphones", wenn(f.Podcasts != nil, "hoeren"), wenn(st.napi.Sammlung != nil, "musik"))
	dazu("notizen-dokumente", "Notizen & Dokumente", "mdi:file-document-outline", wenn(f.Notes != nil, "notizen"), wenn(f.Docs != nil, "dokumente"))
	dazu("kontakte", "Kontakte", "mdi:account-multiple-outline", wenn(f.Contacts != nil, "kontakte"))
	if st.haNeben && len(f.Archive) > 0 && f.ArchivURL != "" {
		out = append(out, haapp.Punkt{Pfad: "archiv", Name: "Archiv", Bild: "mdi:archive-outline", Link: f.ArchivURL, Text: "Deine Nachrichten und Mails liegen verschlüsselt in deinem eigenen Archiv. Es öffnet sich in einem neuen Tab und fragt dort noch einmal, ob du es bist."})
	}
	if st.haNeben && f.LaibURL != "" {
		out = append(out, haapp.Punkt{Pfad: "laib", Name: "Laib", Bild: "mdi:bread-slice-outline", Link: f.LaibURL, Admin: true, Text: "Laib hält die Box in Ordnung: Freigaben, Updates und Sicherungen. Die Seite öffnet sich in einem neuen Tab."})
	}
	return out
}

// haTuer serves h on port until ctx ends; the pages and displays work without it.
func haTuer(ctx context.Context, port string, h http.Handler) {
	srv := &http.Server{Addr: ":" + port, Handler: h, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 3 * time.Minute}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	go func() {
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			protokoll.Printf("homes: ha-app: the door on %s: %v", port, err)
		}
	}()
}

// haPersonen lets the panel's pages ask cfg as whoever is signed in to Home
// Assistant; nil without the app or its menu, and then only a paired phone may.
func haPersonen(alsApp bool, cfg *napi.Config) *haapp.Ausweis {
	if !alsApp && !haNebenAn(alsApp) {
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
