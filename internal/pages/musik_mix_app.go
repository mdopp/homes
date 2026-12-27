package pages

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/merken"
	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// „Musik für dich“ as a screen of the app (owner 2026-12-27: „Auch gerne
// direkt“): the mix, „Was magst du?“, bands to find, and one of them.
type (
	mixAntwort struct {
		Gefragt     bool      `json:"gefragt"` // false: „Was magst du?“ comes first
		An          bool      `json:"an"`      // renewed every Monday
		Lieder      int       `json:"lieder"`  // in the mix; 0: none yet
		Wann        string    `json:"wann,omitempty"`
		Bands       []mixEine `json:"bands"`
		Vorschlaege []mixEine `json:"vorschlaege"`
		Verlauf     string    `json:"verlauf,omitempty"` // what counts out of YouTube Music, „812 Lieder von 143 Bands“
		Band        *mixEine  `json:"band,omitempty"`    // the one asked for (?id=)
		Satz        string    `json:"satz,omitempty"`
	}
	mixEine struct {
		ID     string   `json:"id,omitempty"`
		Name   string   `json:"name"`
		Bild   string   `json:"bild,omitempty"` // for GET /napi/mix/bild?i=
		Mag    bool     `json:"mag,omitempty"`
		Da     bool     `json:"da,omitempty"` // in the household's music already
		Text   string   `json:"text,omitempty"`
		Lieder []string `json:"lieder,omitempty"`
		Wunsch bool     `json:"wunsch,omitempty"` // its songs may be wished
	}
	mixFrage struct {
		Tun, ID, Name string
		Lieder        json.RawMessage
	}
)

const (
	saysMixNein  = "Das geht hier nicht."
	saysMixKeine = "Diese Band steht nicht mehr unter deinen Vorschlägen."
	mixVerlaufMB = 8 << 20
)

// MixBildApp answers GET /napi/mix/bild?i=: a band's picture.
func MixBildApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	return func(w http.ResponseWriter, r *http.Request, person string) { mixBildZeigen(w, r, cfg, person) }
}

// MixApp answers GET /napi/mix (?id=: one suggested band) and POST {tun}:
// band (tap, name), mehr, suchen (name), verlauf (lieder), vergessen,
// mischen, aus, and of a suggested band ja, nein, wunsch (id, name: the song).
func MixApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	return func(w http.ResponseWriter, r *http.Request, person string) {
		ctx, cancel := context.WithTimeout(r.Context(), mixWait)
		defer cancel()
		f, satz := mixFrage{ID: r.URL.Query().Get("id")}, ""
		sagen := func(code int, problem string) { fdSagen(w, code, map[string]string{"fehler": problem}) }
		if r.Method == http.MethodPost {
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, mixVerlaufMB)).Decode(&f) != nil {
				sagen(http.StatusBadRequest, saysMixNein)
				return
			}
			code, done, problem := mixAppTun(ctx, cfg, person, f)
			if problem != "" {
				sagen(code, problem)
				return
			}
			satz = done
			if f.Tun != "wunsch" {
				f.ID = ""
			}
		}
		cfg.Mix.Richten(ctx, person)
		st, err := cfg.Mix.Von(person)
		if err == nil && !st.Gefragt && len(st.Bands) == 0 && r.Method != http.MethodPost {
			if problem := mixMehr(ctx, cfg, person); problem != "" {
				sagen(http.StatusServiceUnavailable, problem)
				return
			}
			st, err = cfg.Mix.Von(person)
		}
		if err != nil {
			protokoll.Printf("homes: mix: reading %s's: %v", person, err)
			sagen(http.StatusServiceUnavailable, saysMixSpeich)
			return
		}
		out := mixAppStand(ctx, r, cfg, person, st)
		out.Satz = satz
		if f.ID != "" {
			if out.Band = mixAppBand(ctx, cfg, st, f.ID); out.Band == nil {
				sagen(http.StatusGone, saysMixKeine)
				return
			}
		}
		fdSagen(w, http.StatusOK, out)
	}
}

func mixAppStand(ctx context.Context, r *http.Request, cfg StartConfig, person string, st mix.Stand) mixAntwort {
	bild := cfg.Mix.Bilder(ctx)
	now, loc := cfg.clock()
	out := mixAntwort{Gefragt: st.Gefragt, An: st.An, Lieder: len(st.Mix.Lieder), Bands: []mixEine{}, Vorschlaege: []mixEine{}, Verlauf: verlaufZahl(cfg, person)}
	if out.Lieder > 0 {
		out.Wann = "gemischt " + texte.Tag(st.Am, now, loc)
		if st.An {
			out.Wann = "neu am Montag, " + cfg.Mix.Naechster().In(loc).Format("2.1.")
		}
	}
	for _, b := range st.Bands {
		out.Bands = append(out.Bands, mixEine{Name: b.Name, Mag: b.Mag, Bild: bild(b.Name)})
	}
	if !st.Gefragt {
		return out
	}
	da, neu, err := cfg.Mix.Vorschlaege(ctx, st)
	if err != nil {
		protokoll.Printf("homes: mix: suggestions: %v", err)
	}
	for _, v := range append(da, neu...) {
		out.Vorschlaege = append(out.Vorschlaege, mixEine{ID: v.MBID, Name: v.Name, Bild: bild(v.Name), Da: v.Da, Text: weil(v)})
	}
	return out
}

// mixAppBand is one suggested band with its most-heard songs; nil when it is none of the person's.
func mixAppBand(ctx context.Context, cfg StartConfig, st mix.Stand, id string) *mixEine {
	v, ok := cfg.Mix.Einer(ctx, st, id)
	if !ok {
		return nil
	}
	lieder, err := cfg.Mix.Lieder(ctx, v.MBID)
	if err != nil {
		protokoll.Printf("homes: mix: a band's songs: %v", err)
	}
	return &mixEine{ID: v.MBID, Name: v.Name, Bild: cfg.Mix.Bilder(ctx)(v.Name), Da: v.Da, Lieder: lieder, Wunsch: !v.Da && cfg.Wuensche != nil,
		Text: "Passt zu " + strings.Join(v.Weil[:min(2, len(v.Weil))], " und ")}
}

// mixAppTun does it; problem says why not, code with it.
func mixAppTun(ctx context.Context, cfg StartConfig, person string, f mixFrage) (code int, done, problem string) {
	nicht := func(err error, satz string) (int, string, string) {
		protokoll.Printf("homes: mix: %s, %s: %v", person, protokoll.Wort(f.Tun), err)
		return http.StatusServiceUnavailable, "", satz
	}
	switch f.Tun {
	case "band":
		if err := cfg.Mix.Tippen(ctx, person, f.Name); err != nil {
			return nicht(err, saysMixSpeich)
		}
	case "mehr":
		problem = mixMehr(ctx, cfg, person)
		return http.StatusServiceUnavailable, "", problem
	case "suchen":
		name, err := cfg.Mix.Suchen(ctx, person, f.Name)
		if errors.Is(err, mix.ErrUnbekannt) {
			return http.StatusConflict, "", saysMixOhne
		} else if err != nil {
			return nicht(err, saysMixSuche)
		}
		done = "„" + name + "“ ist dabei."
	case "verlauf", "vergessen":
		code, done, problem = mixVerlauf(ctx, string(f.Lieder), cfg, person, f.Tun)
		if problem != "" && code == http.StatusOK {
			code = http.StatusConflict
		}
		return code, done, problem
	case "aus":
		if err := cfg.Mix.Aus(person); err != nil {
			return nicht(err, saysMixSpeich)
		}
		done = "Dein Mix wird nicht mehr erneuert. Er bleibt, wie er ist."
	case "mischen":
		return mixAppMischen(ctx, cfg, person, nicht)
	case "ja", "nein", "wunsch":
		return mixAppUrteil(ctx, cfg, person, f, nicht)
	default:
		return http.StatusBadRequest, "", saysMixNein
	}
	return http.StatusOK, done, ""
}

func mixAppMischen(ctx context.Context, cfg StartConfig, person string, nicht func(error, string) (int, string, string)) (int, string, string) {
	st, err := cfg.Mix.Mischen(ctx, person)
	switch {
	case errors.Is(err, mix.ErrNichts):
		return http.StatusConflict, "", saysMixNichts
	case errors.Is(err, jellyfin.ErrNoUser):
		return http.StatusConflict, "", saysMixKonto
	case err != nil:
		return nicht(err, saysMixDown)
	}
	protokoll.Printf("homes: mix: mixed for %s, %d songs", person, len(st.Mix.Lieder))
	return http.StatusOK, "Fertig: " + strconv.Itoa(len(st.Mix.Lieder)) + " Lieder in deinem Mix.", ""
}

func mixAppUrteil(ctx context.Context, cfg StartConfig, person string, f mixFrage, nicht func(error, string) (int, string, string)) (int, string, string) {
	st, err := cfg.Mix.Von(person)
	if err != nil {
		return nicht(err, saysMixSpeich)
	}
	v, ok := cfg.Mix.Einer(ctx, st, f.ID)
	if !ok {
		return http.StatusGone, "", saysMixKeine
	}
	if f.Tun != "wunsch" {
		if err := cfg.Mix.Urteil(ctx, person, v, f.Tun == "ja"); err != nil {
			return nicht(err, saysMixSpeich)
		}
		if f.Tun == "ja" {
			return http.StatusOK, "Gemerkt: mehr wie " + v.Name + ", ab dem nächsten Mix.", ""
		}
		return http.StatusOK, "Gemerkt: " + v.Name + " kommt nicht mehr.", ""
	}
	lieder, err := cfg.Mix.Lieder(ctx, v.MBID)
	if cfg.Wuensche == nil || err != nil || !slices.Contains(lieder, f.Name) {
		return nicht(err, saysMixWunsch)
	}
	g, err := cfg.Wuensche.Wuenschen(ctx, merken.Lied{Kuenstler: v.Name, Titel: f.Name}, person)
	if err != nil {
		return nicht(err, saysMixWunsch)
	}
	return http.StatusOK, g.Satz, ""
}
