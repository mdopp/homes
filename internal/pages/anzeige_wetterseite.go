package pages

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/kinderbild"
	"github.com/mdopp/homes/internal/protokoll"
)

// What the weather will be, for a display's whole page (owner 2026-12-29:
// „nicht nur das jetzt sondern die entwicklung von heute / morgen / woche“).
type (
	azAusblick struct {
		Heute  []azStunde `json:"heute"`
		Morgen []azStunde `json:"morgen"`
		Tage   []azTag    `json:"tage"`
		Stumm  bool       `json:"stumm,omitempty"` // the forecast was not reached, or there is none
	}
	azStunde struct {
		Wann  string `json:"wann"` // the hour
		Art   string `json:"art"`
		Grad  string `json:"grad"`
		Regen string `json:"regen,omitempty"` // „2 mm“
	}
	azTag struct {
		Name string `json:"name"`
		Art  string `json:"art"`
		Von  int    `json:"von"`
		Bis  int    `json:"bis"`
	}
	haVorschau struct {
		haTag
		Regen float64 `json:"precipitation"`
	}
)

const (
	anzeigeWetterPfad = AnzeigePfad + "/wetter"
	anzeigeWartenPfad = AnzeigePfad + "/warten"
	wartenLang        = 25 * time.Second // shorter than any reader's patience
	spaltenHeute      = 5
	tageDanach        = 5
)

func vorschau(ctx context.Context, c *ha.Client, id, art string) ([]haVorschau, error) {
	var a map[string]struct {
		Forecast []haVorschau `json:"forecast"`
	}
	err := c.Frage(ctx, "weather", "get_forecasts", map[string]any{"entity_id": id, "type": art}, &a)
	return a[id].Forecast, err
}

func ausblick(ctx context.Context, cfg StartConfig) azAusblick {
	out := azAusblick{Heute: []azStunde{}, Morgen: []azStunde{}, Tage: []azTag{}}
	if cfg.HA == nil {
		out.Stumm = true
		return out
	}
	states, err := cfg.HA.States(ctx)
	id := wetterDienst(states)
	if err != nil || id == "" {
		out.Stumm = true
		return out
	}
	now, loc := cfg.clock()
	now = now.In(loc)
	stunden, errS := vorschau(ctx, cfg.HA, id, "hourly")
	tage, errT := vorschau(ctx, cfg.HA, id, "daily")
	logErrs("anzeige", map[string]error{"weather by the hour": errS, "weather by the day": errT})
	morgen := now.AddDate(0, 0, 1).Format(time.DateOnly)
	var heute []haVorschau
	for _, s := range stunden {
		s.Wann = s.Wann.In(loc)
		switch tag := s.Wann.Format(time.DateOnly); {
		case tag == now.Format(time.DateOnly) && s.Wann.After(now):
			heute = append(heute, s)
		case tag == morgen && s.Wann.Hour() >= 6 && s.Wann.Hour()%3 == 0:
			out.Morgen = append(out.Morgen, s.stunde())
		}
	}
	for i, weite := 0, max(1, (len(heute)+spaltenHeute-1)/spaltenHeute); i < len(heute); i += weite {
		out.Heute = append(out.Heute, heute[i].stunde())
	}
	for _, t := range tage {
		if wann := t.Wann.In(loc); wann.Format(time.DateOnly) > morgen && t.Bis != nil && len(out.Tage) < tageDanach {
			bis := *grad(*t.Bis)
			von := bis
			if t.Von != nil {
				von = *grad(*t.Von)
			}
			out.Tage = append(out.Tage, azTag{wochentage[wann.Weekday()], t.Art, von, bis})
		}
	}
	out.Stumm = len(out.Heute)+len(out.Morgen)+len(out.Tage) == 0
	return out
}

func (s haVorschau) stunde() azStunde {
	out := azStunde{Wann: strconv.Itoa(s.Wann.Hour()), Art: s.Art}
	if s.Bis != nil {
		out.Grad = gradWort(*grad(*s.Bis))
	}
	if s.Regen >= 0.1 {
		out.Regen = strings.Replace(fmt.Sprintf("%.1f mm", s.Regen), ".", ",", 1)
		if s.Regen >= 1 {
			out.Regen = fmt.Sprintf("%d mm", int(math.Round(s.Regen)))
		}
	}
	return out
}

func (a azAusblick) bild() (out kinderbild.RaumWetter) {
	if a.Stumm {
		out.Leer = "Die Vorhersage antwortet gerade nicht."
	}
	stunden := func(zs []azStunde) (out []kinderbild.RaumStunde) {
		for _, z := range zs {
			out = append(out, kinderbild.RaumStunde(z))
		}
		return out
	}
	out.Heute, out.Morgen = stunden(a.Heute), stunden(a.Morgen)
	for _, t := range a.Tage {
		out.Tage = append(out.Tage, kinderbild.RaumTag(t))
	}
	return out
}

func istWetter(s ha.State) bool {
	return strings.HasPrefix(s.EntityID, "weather.") && s.State != "unavailable" && s.State != "unknown"
}

func wetterDienst(states []ha.State) string {
	i := slices.IndexFunc(states, istWetter)
	if i < 0 {
		return ""
	}
	return states[i].EntityID
}

// anzeigeWarten answers when something is new since ?stand, or after a while: a display asks its page then.
func anzeigeWarten(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	stand, _ := strconv.ParseUint(r.URL.Query().Get("stand"), 10, 64)
	ctx, ende := context.WithTimeout(r.Context(), wartenLang)
	defer ende()
	fdSagen(w, http.StatusOK, map[string]uint64{"stand": cfg.Anzeigen.Warten(ctx, stand)})
}

// zeigtWas are what a voice device may have a display show, and for how long.
var zeigtWas = map[string]time.Duration{anzeige.Wetter: 15 * time.Second}

// zeigenEreignis is the event a spoken sentence fires (laib templates/home-assistant): {was, raum}.
const zeigenEreignis = "homes_zeigen"

// AnzeigenHorchen tells the waiting displays at once what is new in Home
// Assistant: a timer set by voice, a song, what a voice device was asked, and
// what a dark display wakes up for: somebody moves, or a lamp goes on or off
// (owner 2026-12-30: „30-60 sekunden bis der screen wieder da ist“).
// Without a display it listens to nothing. Until ctx ends.
func AnzeigenHorchen(ctx context.Context, h *ha.Client, s *anzeige.Store, pause time.Duration) {
	if h == nil || s == nil {
		return
	}
	war := map[string]string{} // what a timer list or a speaker said last; one goroutine at a time
	neu := func(z ha.State) {
		was := z.State
		switch art, _, _ := strings.Cut(z.EntityID, "."); art {
		case stimmeListe:
			was = z.LastUpdated
		case "media_player":
			titel, _ := z.Attributes["media_title"].(string)
			was += "\n" + titel
		case "light", "todo": // a list's state is how many lines are open
		case "binary_sensor":
			if klasse, _ := z.Attributes["device_class"].(string); !slices.Contains(jemandArten, klasse) {
				return
			}
			if was != "on" { // that nobody moves any more is no hurry
				war[z.EntityID] = was
				return
			}
		default:
			return
		}
		if war[z.EntityID] != was {
			war[z.EntityID] = was
			s.Geaendert()
		}
	}
	for ctx.Err() == nil {
		if len(s.Alle()) > 0 {
			err := h.Horchen(ctx, s.Geaendert, neu, zeigenEreignis, func(d map[string]any) {
				raum, _ := d["raum"].(string)
				was, _ := d["was"].(string)
				if dauer, da := zeigtWas[was]; da && raum != "" {
					s.Zeigen(raum, was, time.Now(), dauer)
				}
			})
			if ctx.Err() == nil {
				protokoll.Printf("homes: anzeige: Home Assistant's news: %v", err)
			}
		}
		select {
		case <-ctx.Done():
		case <-time.After(pause):
		}
	}
}
