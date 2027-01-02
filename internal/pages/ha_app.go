package pages

import (
	"context"
	"encoding/json"
	"html"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"rsc.io/qr"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Homes as an app of Home Assistant (homes#702): the panel in its menu, and a
// display that is any browser. Without Laib and without the phone's app the
// panel is where an admin lets a display in and says where it stands.

// DisplayPfad is the page that is a display: whatever has a browser.
const DisplayPfad = "/display"

// HAPanel is the page of the displays, an admin's. It asks and changes through displays beside it.
func HAPanel() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		nonce := frageNonce()
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'; connect-src 'self'; form-action 'none'; frame-ancestors 'self'; base-uri 'none'")
		zurueck := "./"
		if r.URL.Query().Get("von") == "setup" {
			zurueck = "setup/"
		}
		b := gastKopf(texte.Von(r), nonce, "Homes")
		b.WriteString(haPanelStil + `<header class=head><a class=hz href="` + zurueck + `" aria-label="Zurück">` + haZurueck + `</a><h1>Displays</h1></header>`)
		j, _ := json.Marshal(map[string]string{"port": haapp.HausPort, "pfad": DisplayPfad})
		b.WriteString(haPanelSeite + `<script nonce="` + nonce + `">const W=` + string(j) + ";" + haPanelSkript + "</script>")
		writePage(w, http.StatusOK, b)
	}
}

// HADisplays answers the panel as /napi/anzeigen answers the phone.
func HADisplays(cfg StartConfig) http.HandlerFunc {
	app := AnzeigenApp(cfg)
	return func(w http.ResponseWriter, r *http.Request) {
		person := r.Header.Get("Remote-User")
		cfg.Einrichtung.SahAdmin(person, isAdmin(r)) // the route is an admin's; what is asked below looks here
		app(w, r, person)
		if r.Method == http.MethodPost { // the display shows its room at once, or that it was sent away
			cfg.Anzeigen.Geaendert()
		}
	}
}

type haDing struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Darin bool   `json:"darin"`
}

// HAWahl is what every display may show: the calendars and the shopping list
// of Home Assistant to choose from, and with a POST the choice.
func HAWahl(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		states, err := cfg.HA.States(r.Context())
		if err != nil {
			protokoll.Printf("homes: ha-app: %v", err)
			azFehler(w, http.StatusServiceUnavailable, saysAnzeigeHaus)
			return
		}
		namen := map[string]string{}
		for _, s := range states {
			if art, _, _ := strings.Cut(s.EntityID, "."); art == "calendar" || art == "todo" {
				namen[s.EntityID] = friendly(s)
			}
		}
		if r.Method == http.MethodPost {
			var neu haapp.Wahl
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&neu) != nil ||
				slices.ContainsFunc(neu.Kalender, func(k string) bool { return !strings.HasPrefix(k, "calendar.") || namen[k] == "" }) ||
				neu.Einkaufsliste != "" && (!strings.HasPrefix(neu.Einkaufsliste, "todo.") || namen[neu.Einkaufsliste] == "") {
				azFehler(w, http.StatusBadRequest, saysAnzeigeNein)
				return
			}
			if err := cfg.HAWahl.Setzen(neu); err != nil {
				protokoll.Printf("homes: ha-app: keeping the choice: %v", err)
				azFehler(w, http.StatusServiceUnavailable, "Das ließ sich nicht speichern. Versuch es gleich noch einmal.")
				return
			}
			cfg.Anzeigen.Geaendert()
		}
		jetzt := cfg.HAWahl.Wahl()
		out := struct {
			Kalender []haDing `json:"kalender"`
			Listen   []haDing `json:"listen"`
		}{[]haDing{}, []haDing{}}
		for _, id := range slices.Sorted(maps.Keys(namen)) {
			if strings.HasPrefix(id, "todo.") {
				out.Listen = append(out.Listen, haDing{id, namen[id], id == jetzt.Einkaufsliste || jetzt.Einkaufsliste == "" && len(out.Listen) == 0})
			} else {
				out.Kalender = append(out.Kalender, haDing{id, namen[id], slices.Contains(jetzt.Kalender, id)})
			}
		}
		fdSagen(w, http.StatusOK, out)
	}
}

// HAQR is the way to a new display as a QR code: ?wo=<host> and ?zahl=<digits>.
func HAQR(w http.ResponseWriter, r *http.Request) {
	wo, zahl := r.URL.Query().Get("wo"), r.URL.Query().Get("zahl")
	if strings.ContainsAny(wo, "/?#@ ") || wo == "" || len(zahl) != 6 || strings.Trim(zahl, "0123456789") != "" {
		http.Error(w, saysAnzeigeNein, http.StatusBadRequest)
		return
	}
	c, err := qr.Encode("http://"+net.JoinHostPort(strings.Trim(wo, "[]"), haapp.HausPort)+DisplayPfad+"#"+zahl, qr.M)
	if err != nil {
		http.Error(w, saysAnzeigeNein, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(c.PNG())
}

// adresseHier is Homes' address as the asking device reaches it. An e-reader
// finds no name that ends in .local, so in the house's network it gets the
// number behind it.
func (cfg StartConfig) adresseHier(r *http.Request) string {
	if cfg.PublicURL != "" {
		return cfg.PublicURL
	}
	if !cfg.AlsHAApp {
		return "https://" + r.Host
	}
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		return "http://" + r.Host
	}
	if strings.HasSuffix(host, ".local") {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		ips, _ := net.DefaultResolver.LookupHost(ctx, host)
		for _, ip := range ips {
			if a, err := netip.ParseAddr(ip); err == nil && a.Is4() && a.IsPrivate() {
				host = ip
				break
			}
		}
	}
	return "http://" + net.JoinHostPort(host, port)
}

// Display is the page that is a display: it takes the number from the panel,
// keeps its key in this browser, shows Homes' picture and says where it was
// touched, as an e-reader does.
func Display(w http.ResponseWriter, r *http.Request) {
	nonce := frageNonce()
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", "default-src 'none'; img-src blob:; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'; connect-src 'self'; form-action 'none'; frame-ancestors 'none'; base-uri 'none'")
	j, _ := json.Marshal(map[string]string{"api": AnzeigePfad, "vor": anzeige.Vorsatz})
	w.Write([]byte(`<!doctype html><html lang=de><meta charset=utf-8><meta name=viewport content="width=device-width,initial-scale=1,viewport-fit=cover"><title>Homes</title>` +
		frame + displayStil + `<main id=neu hidden><h1>Homes</h1><p>` + html.EscapeString("Öffne in Home Assistant links im Menü „Homes“, tippe auf „Neues Display“ und schreib die Zahl hier hinein.") +
		`</p><p><input id=zahl inputmode=numeric autocomplete=off maxlength=6 aria-label="Zahl aus Homes"></p><p><button id=los type=button>Verbinden</button></p></main>` +
		`<img id=bild alt="Homes" hidden><p id=sagt role=status aria-live=polite></p><script nonce="` + nonce + `">const W=` + string(j) + ";" + displaySkript + "</script>"))
}
