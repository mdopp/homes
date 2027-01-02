package pages

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"rsc.io/qr"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
)

// Who is who in Home Assistant's app (homes#702, the rights of a person): an
// admin says it, and HAPerson holds every request of the panel to it.

// haKind are the parts of the panel a child has: their rooms, the shopping
// list, and what they hear themselves.
var haKind = []string{"", "/raeume", "/folgen", "/napi/einkauf", "/napi/hoeren"}

func haKindDarf(pfad string) bool {
	return slices.ContainsFunc(haKind, func(k string) bool { return pfad == k || k != "" && strings.HasPrefix(pfad, k+"/") })
}

// HAPerson lets a request through as the person may: on the house only from
// home, and a child's only to what is theirs, their rooms alone.
func HAPerson(cfg StartConfig, menschen *haapp.Menschen, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = r.WithContext(daheim.NachAdresse(r))
		if !isAdmin(r) {
			m, err := menschen.Wer(r.Header.Get("Remote-User"))
			if err != nil {
				protokoll.Printf("homes: ha-app: who this is: %v", err)
				azFehler(w, http.StatusServiceUnavailable, "Homes weiß gerade nicht, was du hier darfst. Sag bitte einem Admin Bescheid.")
				return
			}
			if m.Art == haapp.Kind {
				if !haKindDarf(strings.TrimPrefix(r.URL.Path, haapp.Pfad)) {
					azFehler(w, http.StatusForbidden, "Das gehört nicht zu deinem Zugang.")
					return
				}
				r = r.WithContext(daheim.Nur(r.Context(), haGrenze(r.Context(), cfg, m.Raeume)))
			}
		}
		next.ServeHTTP(w, r)
	})
}

// haGrenze is what a person with these rooms may act on: what a guest invited
// to them may, so no door, no garage, no lock. What cannot be looked up is not theirs.
func haGrenze(ctx context.Context, cfg StartConfig, raeume []string) daheim.Grenze {
	ctx = context.WithoutCancel(ctx) // a sleep timer asks again at its end
	var mu sync.Mutex
	var da map[string]ha.State
	var bis time.Time
	return func(id string) bool {
		if strings.HasPrefix(id, "todo.") { // the household's shopping list is everybody's, and no device
			return true
		}
		mu.Lock()
		defer mu.Unlock()
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if time.Now().After(bis) { // one look for a list of things
			states, err := cfg.HA.States(ctx)
			if err != nil {
				return false
			}
			da, bis = map[string]ha.State{}, time.Now().Add(5*time.Second)
			for _, s := range states {
				da[s.EntityID] = s
			}
		}
		s, gibt := da[id]
		reg, ok := cfg.HA.CachedRegistry(ctx)
		return ok && gibt && haDarin(s, reg, raeume)
	}
}

// haDarin: the thing is in one of the rooms, or a speaker known a second way is.
func haDarin(s ha.State, reg ha.Registry, raeume []string) bool {
	if gastSieht(s, reg, gast.Einladung{Raeume: raeume}) {
		return true
	}
	t := reg.Twins[s.EntityID]
	if _, gruppe := s.Attributes["entity_id"].([]any); gruppe || t == "" || reg.Rooms[s.EntityID] != "" || reg.Hidden[s.EntityID] || !strings.HasPrefix(s.EntityID, "media_player.") {
		return false
	}
	for id, z := range reg.Twins {
		if z == t && slices.Contains(raeume, reg.Rooms[id]) && strings.HasPrefix(id, "media_player.") {
			return true
		}
	}
	return false
}

type haSchalter struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Art   string `json:"art"` // light, switch, cover
	An    bool   `json:"an"`
	Stand string `json:"stand"`
	Hell  *int   `json:"hell,omitempty"` // per cent, for a lamp that can
}

type haRaum struct {
	Name  string       `json:"name"`
	Dinge []haSchalter `json:"dinge"`
}

// HARaeume is the lamps, blinds and sockets by room, a child's rooms only for
// a child, and with a POST one of them switched.
func HARaeume(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var f struct {
				ID, Tun string
				Data    map[string]any
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&f) != nil {
				azFehler(w, http.StatusBadRequest, saysAnzeigeNein)
				return
			}
			if code, satz := haSchalten(r, cfg, f.ID, f.Tun, f.Data); code != 0 {
				azFehler(w, code, satz)
				return
			}
			time.Sleep(300 * time.Millisecond) // Home Assistant's own word on it, where it is quick
		}
		states, err := cfg.HA.States(r.Context())
		reg, ok := cfg.HA.CachedRegistry(r.Context())
		if err != nil || !ok {
			protokoll.Printf("homes: ha-app: the rooms: %v", err)
			azFehler(w, http.StatusServiceUnavailable, saysAnzeigeHaus)
			return
		}
		fdSagen(w, http.StatusOK, map[string]any{"raeume": haRaeumeVon(r, states, reg), "daheim": daheim.Zuhause(r)})
	}
}

func haRaeumeVon(r *http.Request, states []ha.State, reg ha.Registry) []haRaum {
	alles := gast.Einladung{Raeume: slices.Collect(maps.Values(reg.Rooms))}
	for _, s := range states {
		if reg.Rooms[s.EntityID] == "" {
			alles.Geraete = append(alles.Geraete, s.EntityID)
		}
	}
	out := []haRaum{}
	for _, d := range gastDinge(states, reg, alles) {
		z := haRaum{Name: cmp.Or(d.raum, "Ohne Raum")}
		for _, s := range d.dinge {
			art, _, _ := strings.Cut(s.EntityID, ".")
			if art == "media_player" || daheim.Sieht(r.Context(), s.EntityID) != nil { // speakers are under „Hören“
				continue
			}
			g := haSchalter{ID: s.EntityID, Name: friendly(s), Art: art, An: s.State == "on", Stand: geraetewort.Text(texte.Von(r), s, "")}
			if m, _ := s.Attributes["supported_color_modes"].([]any); art == "light" && len(m) > 0 && m[0] != "onoff" {
				h, _ := number(s.Attributes["brightness"])
				p := int(math.Round(h / 2.55))
				g.Hell = &p
			}
			z.Dinge = append(z.Dinge, g)
		}
		if len(z.Dinge) > 0 {
			out = append(out, z)
		}
	}
	return out
}

// haSchalten does do with data to id, as the guest's page knows it; 0: done.
func haSchalten(r *http.Request, cfg StartConfig, id, do string, data map[string]any) (int, string) {
	domain, _, _ := strings.Cut(do, ".")
	if !gast.Darf[do] || !gast.Daten(do, data) || domain == "media_player" || !strings.HasPrefix(id, domain+".") {
		return http.StatusBadRequest, saysAnzeigeNein
	}
	call, _ := cfg.asHA(id, do, 0)
	said, err := schalter.Do(r.Context(), cfg.HA, id, call, data, false)
	var no *schalter.Refusal
	switch {
	case err == nil:
		cfg.Witness.Saw(r.Header.Get("Remote-User"), do, id, said)
		return 0, ""
	case errors.Is(err, daheim.ErrDraussen):
		return http.StatusConflict, "Schalten geht nur zu Hause im WLAN."
	case errors.Is(err, daheim.ErrGrenze):
		return http.StatusForbidden, "Das gehört nicht zu deinen Räumen."
	case errors.As(err, &no):
		return no.Code, "Das geht nur in Home Assistant selbst."
	}
	protokoll.Printf("homes: ha-app: %s on %s: %v", protokoll.Wort(do), id, err)
	return http.StatusBadGateway, saysAnzeigeHaus
}

type haMensch struct {
	ID     string   `json:"id,omitempty"`
	Konto  string   `json:"konto,omitempty"`
	Name   string   `json:"name"`
	Art    string   `json:"art"` // admin, familie, kind
	Raeume []string `json:"raeume"`
}

// HAPersonen is where an admin says who is who, and lets in by a link who has
// no account in Home Assistant.
func HAPersonen(cfg StartConfig, menschen *haapp.Menschen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		konten, err := cfg.HA.Konten(r.Context())
		reg, ok := cfg.HA.CachedRegistry(r.Context())
		if err != nil || !ok {
			protokoll.Printf("homes: ha-app: the accounts: %v", err)
			azFehler(w, http.StatusServiceUnavailable, saysAnzeigeHaus)
			return
		}
		raeume := slices.Compact(slices.Sorted(maps.Values(reg.Rooms)))
		raeume = slices.DeleteFunc(raeume, func(s string) bool { return s == "" })
		out := map[string]any{"alle": raeume}
		if r.Method == http.MethodPost {
			code, satz := haPersonTun(w, r, menschen, konten, raeume, out)
			if code != 0 {
				azFehler(w, code, satz)
				return
			}
		}
		l, err := menschen.Alle()
		if err != nil {
			protokoll.Printf("homes: %v", err)
			azFehler(w, http.StatusServiceUnavailable, "Die Liste der Personen lässt sich nicht lesen. Bis dahin kommen nur Admins hinein.")
			return
		}
		leute := []haMensch{}
		for _, k := range konten {
			m := haMensch{Konto: k.Login, Name: k.Name, Art: haapp.Familie, Raeume: []string{}}
			if i := slices.IndexFunc(l, func(x haapp.Mensch) bool { return x.Konto == k.Login }); i >= 0 {
				m.Art, m.Raeume = l[i].Art, append(m.Raeume, l[i].Raeume...)
			}
			if k.Admin {
				m.Art, m.Raeume = "admin", []string{}
			}
			leute = append(leute, m)
		}
		for _, x := range l {
			if x.Konto == "" {
				leute = append(leute, haMensch{ID: x.ID, Name: x.Name, Art: x.Art, Raeume: append([]string{}, x.Raeume...)})
			}
		}
		out["leute"] = leute
		fdSagen(w, http.StatusOK, out)
	}
}

func haPersonTun(w http.ResponseWriter, r *http.Request, menschen *haapp.Menschen, konten []ha.Konto, raeume []string, out map[string]any) (int, string) {
	var f struct {
		Tun, ID, Konto, Name, Art, Wo string
		Raeume                        []string
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&f) != nil ||
		slices.ContainsFunc(f.Raeume, func(x string) bool { return !slices.Contains(raeume, x) }) {
		return http.StatusBadRequest, saysAnzeigeNein
	}
	var err error
	token := ""
	switch f.Tun {
	case "setzen":
		if f.Konto != "" {
			i := slices.IndexFunc(konten, func(k ha.Konto) bool { return k.Login == f.Konto })
			if i < 0 || konten[i].Admin {
				return http.StatusBadRequest, "Ein Admin von Home Assistant darf immer alles. Ändere das dort unter Personen."
			}
			f.Name = gekuerzt(konten[i].Name)
		}
		err = menschen.Setzen(f.ID, f.Konto, f.Name, f.Art, f.Raeume)
	case "neu":
		token, err = menschen.Neu(f.Name, f.Art, f.Raeume)
	case "link":
		token, err = menschen.NeuerLink(f.ID)
	case "weg":
		err = menschen.Weg(f.ID)
	default:
		return http.StatusBadRequest, saysAnzeigeNein
	}
	switch {
	case errors.Is(err, haapp.ErrMensch), errors.Is(err, haapp.ErrMenschForm), errors.Is(err, haapp.ErrMenschVoll):
		return http.StatusBadRequest, err.Error()
	case err != nil:
		protokoll.Printf("homes: ha-app: keeping a person: %v", err)
		return http.StatusServiceUnavailable, "Das ließ sich nicht speichern. Versuch es gleich noch einmal."
	}
	if token == "" {
		return 0, ""
	}
	if f.Wo == "" || strings.ContainsAny(f.Wo, "/?#@ ") {
		return http.StatusBadRequest, saysAnzeigeNein
	}
	link := "http://" + net.JoinHostPort(strings.Trim(f.Wo, "[]"), haapp.HausPort) + haapp.IchPfad + token
	out["link"] = link
	if c, err := qr.Encode(link, qr.M); err == nil {
		out["qr"] = "data:image/png;base64," + base64.StdEncoding.EncodeToString(c.PNG())
	}
	return 0, ""
}

// gekuerzt is an account's name as Homes keeps it, which Home Assistant does not limit.
func gekuerzt(s string) string {
	z := []rune(strings.Join(strings.Fields(s), " "))
	return string(z[:min(len(z), 40)])
}
