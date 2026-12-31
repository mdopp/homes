package pages

import (
	"net/http"
	"slices"
	"strings"
	"time"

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
	{"#einkauf", "Einkauf", `<path d="M5 6h15l-2 9H7zM5 6L4 3H2"/><circle cx=9 cy=20 r=1.2 /><circle cx=17 cy=20 r=1.2 />`},
	{"#rezepte", "Rezepte", `<path d="M5 19.5A2.5 2.5 0 0 1 7.5 17H19M7.5 3H19v18H7.5A2.5 2.5 0 0 1 5 18.5v-13A2.5 2.5 0 0 1 7.5 3z"/>`},
	{"#notizen", "Notizen", `<path d="M4 7h16M4 12h16M4 17h10"/>`},
	{"#hoeren", "Hören", `<path d="M4 14v-2a8 8 0 0 1 16 0v2M4.5 14H7v6H4.5zM17 14h2.5v6H17z"/>`},
	{"#wer", "Wer ist da", `<circle cx=12 cy=8 r=4 /><path d="M4 21a8 8 0 0 1 16 0"/>`},
	{"#tags", "NFC-Tags", `<rect x=4 y=4 width=16 height=16 rx=3 /><path d="M9 15V9l6 6V9"/>`},
	{"#gaeste", "Gäste", `<circle cx=9 cy=8 r=3.5 /><path d="M2.5 20a6.5 6.5 0 0 1 13 0M18 8v6M15 11h6"/>`},
	{"anzeigen", "Displays", `<rect x=3 y=4 width=18 height=13 rx=2 /><path d="M8 21h8M12 17v4"/>`},
}

const haNurAdmins = 6

// HAAlltag is the panel's first page.
func HAAlltag() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		nonce := frageNonce()
		w.Header().Set("Cache-Control", "no-store")
		// an episode's sound and a podcast's picture come from who publishes them, as on the phone
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self' https: http:; media-src 'self' https: http:; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'; connect-src 'self'; form-action 'none'; frame-ancestors 'self'; base-uri 'none'")
		b := gastKopf(texte.Von(r), nonce, "Homes")
		b.WriteString(haAlltagStil + `<header class=head id=kopf><a class=hz href="#" aria-label="Zurück zur Übersicht" hidden>` + haZurueck + `</a><h1 id=name>Homes</h1></header><main id=blatt><div id=karten></div><nav class=hk>`)
		for i, k := range haKacheln {
			if i < haNurAdmins || isAdmin(r) {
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
