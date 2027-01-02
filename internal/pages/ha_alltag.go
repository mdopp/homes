package pages

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// The household's everyday in Home Assistant's menu (homes#702, step 2): one
// page, its parts behind the address' #, that asks what the phone's app asks.

const symbolStrich = ` viewBox="0 0 24 24" fill=none stroke=currentColor stroke-width=2 stroke-linecap=round stroke-linejoin=round aria-hidden=true>`

const haZurueck = `<svg width=24 height=24` + symbolStrich + `<path d="M15 5l-7 7 7 7"/></svg>`

// haKacheln are the start's tiles: address, name, picture; admins only from haNurAdmins on.
var haKacheln = [][3]string{
	{"#raeume", "Räume", `<path d="M9 18h6M10 21h4M12 3a6 6 0 0 0-4 10.5c.7.7 1 1.5 1 2.5h6c0-1 .3-1.8 1-2.5A6 6 0 0 0 12 3z"/>`},
	{"#fragen", "Fragen", `<path d="M4 5h16v11H9l-5 4z"/><path d="M8 9h8M8 12h5"/>`},
	{"#einkauf", "Einkauf", `<path d="M5 6h15l-2 9H7zM5 6L4 3H2"/><circle cx=9 cy=20 r=1.2 /><circle cx=17 cy=20 r=1.2 />`},
	{"#rezepte", "Rezepte", `<path d="M5 19.5A2.5 2.5 0 0 1 7.5 17H19M7.5 3H19v18H7.5A2.5 2.5 0 0 1 5 18.5v-13A2.5 2.5 0 0 1 7.5 3z"/>`},
	{"#notizen", "Notizen", `<path d="M4 7h16M4 12h16M4 17h10"/>`},
	{"#hoeren", "Hören", `<path d="M4 14v-2a8 8 0 0 1 16 0v2M4.5 14H7v6H4.5zM17 14h2.5v6H17z"/>`},
	{"#musik", "Musik", `<path d="M9 18V5l11-2v13"/><circle cx=6.5 cy=18 r=2.5 /><circle cx=17.5 cy=16 r=2.5 />`},
	{"#dokumente", "Dokumente", `<path d="M6 3h8l5 5v13H6zM14 3v5h5M9 13h7M9 17h7"/>`},
	{"#kontakte", "Kontakte", `<rect x=4 y=3 width=16 height=18 rx=2 /><circle cx=12 cy=10 r=2.5 /><path d="M8 17a4 4 0 0 1 8 0"/>`},
	{"#wer", "Wer ist da", `<circle cx=12 cy=8 r=4 /><path d="M4 21a8 8 0 0 1 16 0"/>`},
	{"#tags", "NFC-Tags", `<rect x=4 y=4 width=16 height=16 rx=3 /><path d="M9 15V9l6 6V9"/>`},
	{"#gaeste", "Gäste", `<circle cx=9 cy=8 r=3.5 /><path d="M2.5 20a6.5 6.5 0 0 1 13 0M18 8v6M15 11h6"/>`},
	{"#personen", "Personen", `<circle cx=9 cy=8 r=3.5 /><path d="M2.5 20a6.5 6.5 0 0 1 13 0M16 4.8a3.5 3.5 0 0 1 0 6.4M18 14a6.5 6.5 0 0 1 3.5 6"/>`},
	{"anzeigen", "Displays", `<rect x=3 y=4 width=18 height=13 rx=2 /><path d="M8 21h8M12 17v4"/>`},
	{"#dienste", "Dienste", `<path d="M9 3v5M15 3v5M6 8h12v3a6 6 0 0 1-12 0zM12 17v4"/>`},
}

const haNurAdmins = 11

// haMitDienst are the tiles that need a connected service, or Homes as the app.
var haMitDienst = map[string]bool{"#raeume": true, "#fragen": true, "#musik": true, "#dokumente": true, "#kontakte": true}

// haKindKacheln are a child's.
var haKindKacheln = map[string]bool{"#raeume": true, "#einkauf": true, "#hoeren": true, "#musik": true}

// HAAlltag is the panel's first page.
// da says which of haMitDienst's tiles have their service.
func HAAlltag(da map[string]bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		nonce := frageNonce()
		w.Header().Set("Cache-Control", "no-store")
		// an episode's sound and a podcast's picture come from who publishes them, as on the phone
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self' data: https: http:; media-src 'self' https: http:; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'; connect-src 'self'; form-action 'none'; frame-ancestors 'self'; base-uri 'none'")
		b := gastKopf(texte.Von(r), nonce, "Homes")
		b.WriteString(haAlltagStil + `<header class=head id=kopf><a class=hz href="#" aria-label="Zurück zur Übersicht" hidden>` + haZurueck + `</a><h1 id=name>Homes</h1></header><main id=blatt><div id=karten></div><nav class=hk>`)
		for i, k := range haKacheln {
			if (i < haNurAdmins || isAdmin(r)) && (!haMitDienst[k[0]] || da[k[0]]) && (haKindKacheln[k[0]] || !daheim.Begrenzt(r.Context())) {
				b.WriteString(`<a href="` + k[0] + `"><svg` + symbolStrich + k[2] + `</svg><span>` + k[1] + `</span></a>`)
			}
		}
		b.WriteString(`</nav></main><main id=teil hidden></main><p id=stand role=status aria-live=polite></p>` +
			`<section id=spieler hidden aria-label=Wiedergabe><b id=sptitel></b><audio id=ton controls preload=metadata></audio><div class=reihe><button type=button id=spz>30 s zurück</button><button type=button id=spv>30 s vor</button><button type=button id=spl>Lautsprecher</button></div><div id=spwo hidden></div></section>` +
			`<script nonce="` + nonce + `">` + haAlltagSkript + "</script>")
		writePage(w, http.StatusOK, b)
	}
}

// folgenMax is how many episodes of a podcast the page lists.
const folgenMax = 100

// HAFolgen is a podcast's episodes: the phone reads the feed itself, a
// browser may not. Only of one the person has.
func HAFolgen(cfg StartConfig) http.HandlerFunc {
	type folge struct {
		ID    string  `json:"id"`
		Titel string  `json:"titel"`
		Klang string  `json:"klang"`
		Am    string  `json:"am,omitempty"`
		Dauer float64 `json:"dauer,omitempty"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.Podcasts == nil {
			http.NotFound(w, r)
			return
		}
		feed := r.URL.Query().Get("feed")
		meine, err := cfg.Podcasts.Meine(r.Header.Get("Remote-User"))
		if err == nil && !slices.ContainsFunc(meine, func(a podcasts.Abo) bool { return a.Feed == feed }) {
			azFehler(w, http.StatusNotFound, "Diesen Podcast hast du nicht mehr.")
			return
		}
		var alle []podcasts.Folge
		var bild string
		if err == nil {
			alle, bild, err = cfg.Podcasts.Podcast(r.Context(), feed)
		}
		if err != nil {
			protokoll.Printf("homes: ha-app: episodes: %v", err)
			azFehler(w, http.StatusBadGateway, "Der Podcast antwortet gerade nicht. Versuch es gleich noch einmal.")
			return
		}
		out := []folge{}
		for _, f := range alle[:min(len(alle), folgenMax)] {
			z := folge{ID: f.ID, Titel: f.Titel, Klang: f.Klang, Dauer: f.Dauer}
			if !f.Am.IsZero() {
				z.Am = f.Am.Format(time.RFC3339)
			}
			out = append(out, z)
		}
		fdSagen(w, http.StatusOK, map[string]any{"folgen": out, "bild": bild, "mehr": len(alle) > folgenMax})
	}
}

// HAWer is where Home Assistant's persons are: at home, in one of its zones by
// name, or away. Never a position.
func HAWer(cfg StartConfig) http.HandlerFunc {
	type mensch struct {
		Name string `json:"name"`
		Wo   string `json:"wo"`
		Seit string `json:"seit,omitempty"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		states, err := cfg.HA.States(r.Context())
		if err != nil {
			protokoll.Printf("homes: ha-app: %v", err)
			azFehler(w, http.StatusServiceUnavailable, saysAnzeigeHaus)
			return
		}
		out := []mensch{}
		for _, s := range states {
			if !strings.HasPrefix(s.EntityID, "person.") {
				continue
			}
			m := mensch{Name: friendly(s), Seit: s.LastChanged}
			switch s.State {
			case "home":
				m.Wo = "Zu Hause"
			case "not_home":
				m.Wo = "Unterwegs"
			case "unknown", "unavailable", "":
				m.Wo = "Unbekannt: kein Gerät meldet sich"
			default:
				m.Wo = s.State
			}
			out = append(out, m)
		}
		slices.SortFunc(out, func(a, b mensch) int { return strings.Compare(a.Name, b.Name) })
		fdSagen(w, http.StatusOK, map[string]any{"leute": out})
	}
}

// HADienste is where an admin connects what the household already runs. neu
// starts Homes anew, which takes a second or two; the page waits for it.
func HADienste(dir string, neu func()) http.HandlerFunc {
	type dienst struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Wofuer   string `json:"wofuer"`
		Da       bool   `json:"da"`
		Adresse  string `json:"adresse,omitempty"`
		Gefunden string `json:"gefunden,omitempty"` // it runs on this machine, on this port
	}
	return func(w http.ResponseWriter, r *http.Request) {
		s, err := haapp.DiensteIn(dir)
		if err != nil {
			protokoll.Printf("homes: ha-app: reading the services: %v", err)
			azFehler(w, http.StatusServiceUnavailable, "Die Dienste lassen sich gerade nicht lesen.")
			return
		}
		if r.Method == http.MethodPost {
			var f struct{ Tun, ID, Adresse, Port, Web, Name, Passwort string }
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&f) != nil {
				azFehler(w, http.StatusBadRequest, saysAnzeigeNein)
				return
			}
			if f.Port != "" { // found on this machine: the page knows it only by its port
				f.Adresse = "http://" + net.JoinHostPort(haapp.Rechner, f.Port)
			}
			if f.Tun == "trennen" {
				err = s.Trennen(f.ID)
			} else {
				err = s.Verbinden(r.Context(), f.ID, f.Adresse, f.Web, strings.TrimSpace(f.Name), f.Passwort)
			}
			if err != nil {
				code, satz := http.StatusBadRequest, err.Error()
				if !errors.Is(err, haapp.ErrAdresse) && !errors.Is(err, haapp.ErrAnmeldung) && !errors.Is(err, haapp.ErrStumm) {
					protokoll.Printf("homes: %v", err)
					code, satz = http.StatusServiceUnavailable, "Das ließ sich nicht speichern. Versuch es gleich noch einmal."
				}
				azFehler(w, code, satz)
				return
			}
			neu()
			fdSagen(w, http.StatusOK, map[string]bool{"neustart": true})
			return
		}
		da, gefunden, out := s.Alle(), haapp.Suchen(r.Context(), haapp.Rechner), []dienst{}
		for _, a := range haapp.Arten {
			d, ok := da[a.ID]
			z := dienst{ID: a.ID, Name: a.Name, Wofuer: a.Wofuer, Da: ok, Adresse: d.Web}
			if u, err := url.Parse(gefunden[a.ID]); err == nil {
				z.Gefunden = u.Port()
			}
			out = append(out, z)
		}
		fdSagen(w, http.StatusOK, map[string]any{"dienste": out})
	}
}

// HAFragen passes a sentence to the assistant the household chose in Home
// Assistant. It may switch something, so it answers at home only; neither the
// sentence nor the answer is kept.
func HAFragen(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a, err := cfg.HA.Assistent(r.Context())
		if err != nil && !errors.Is(err, ha.ErrKeinAssistent) {
			protokoll.Printf("homes: ha-app: the assistant: %v", err)
			azFehler(w, http.StatusServiceUnavailable, "Home Assistant antwortet gerade nicht. Versuch es gleich noch einmal.")
			return
		}
		if r.Method != http.MethodPost {
			fdSagen(w, http.StatusOK, map[string]string{"name": a.Name})
			return
		}
		var f struct{ Text, Gespraech string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&f) != nil || strings.TrimSpace(f.Text) == "" || len(f.Text) > 4000 || len(f.Gespraech) > 200 {
			azFehler(w, http.StatusBadRequest, "Schreib kurz, was du wissen möchtest.")
			return
		}
		if a.ID == "" {
			azFehler(w, http.StatusConflict, "In Home Assistant ist noch kein Sprachassistent eingerichtet.")
			return
		}
		satz, weiter, err := cfg.HA.Fragen(r.Context(), a, strings.TrimSpace(f.Text), f.Gespraech)
		switch {
		case errors.Is(err, daheim.ErrDraussen):
			azFehler(w, http.StatusConflict, "Fragen geht nur zu Hause im WLAN: Der Assistent kann auch schalten.")
		case err != nil || satz == "":
			protokoll.Printf("homes: ha-app: the assistant gave no answer: %v", err)
			azFehler(w, http.StatusServiceUnavailable, "Der Assistent hat nicht geantwortet. Versuch es gleich noch einmal.")
		default:
			fdSagen(w, http.StatusOK, map[string]string{"antwort": satz, "gespraech": weiter})
		}
	}
}
