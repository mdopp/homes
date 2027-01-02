package pages

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/hausgeraet"
	"github.com/mdopp/homes/internal/kinderbild"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// The household's displays (owner 2026-12-28, homes#637): below AnzeigePfad a
// display with its own key is answered, at home only, and nothing else of
// /napi knows that key. It shows what anybody in the kitchen may read: the
// household's calendar, the shopping list, what plays, the power, the lamps
// that are on, the room's timers. Nobody's own calendar, list or message.
const (
	AnzeigePfad     = "/napi/anzeige"
	anzeigeTermine  = 6
	anzeigeEinkauf  = 60
	saysAnzeigeWeg  = "Dieses Display ist abgemeldet. Zeig ihm in Homes am Handy einen neuen Code."
	saysAnzeigeDa   = "Das geht nur im WLAN zu Hause."
	saysAnzeigeCode = "Der Code gilt nicht mehr. Hol dir in Homes am Handy einen neuen."
	saysAnzeigeNein = "Das geht hier nicht."
	saysAnzeigeFort = "Das gibt es nicht mehr."
	saysAnzeigeVoll = "Mehr passen hier nicht hin."
	saysAnzeigeZeit = "Ein Timer läuft zwischen einer Sekunde und einem Tag."
	saysAnzeigeHaus = "Homes erreicht das gerade nicht. Versuch es gleich noch einmal."
	saysAnzeigeOft  = "Zu viele Versuche. Warte einen Moment."
)

type (
	azAntwort struct {
		Raum    string     `json:"raum"`             // "": not chosen yet
		Raeume  []string   `json:"raeume"`           // to choose from
		Jetzt   int64      `json:"jetzt"`            // Homes' clock in ms: the timers count against it, not the tablet's
		Heute   []azZeile  `json:"heute"`            //
		Morgen  []azZeile  `json:"morgen"`           //
		Einkauf []azDing   `json:"einkauf"`          // what is still to buy
		Laeuft  *azLaeuft  `json:"laeuft,omitempty"` // this room's, else what plays elsewhere
		Strom   *azStrom   `json:"strom,omitempty"`
		Wetter  *azWetter  `json:"wetter,omitempty"`
		Drinnen *int       `json:"drinnen,omitempty"` // degrees in the room
		An      []string   `json:"an"`                // the lamps that are on
		Timer   []azTimer  `json:"timer"`
		Ofen    *azOfen    `json:"ofen,omitempty"`    // the room's oven, while it has something to say
		Geraete []azGeraet `json:"geraete,omitempty"` // the room's lamps, blinds and plugs
		Jemand  *bool      `json:"jemand,omitempty"`  // somebody is in the room, by its motion or presence sensors; absent: it has none that answers
		Licht   bool       `json:"licht,omitempty"`   // a lamp of the room is on: whoever sits still is still there
		Stumm   []string   `json:"stumm,omitempty"`   // kalender, einkauf, haus: not reached, never shown as empty
		Bild    bool       `json:"bild,omitempty"`    // it is a child's player: the picture is what to show
		Zeigen  *azZeigen  `json:"zeigen,omitempty"`  // what the room's voice device was just asked, for a moment
		App     string     `json:"app,omitempty"`     // the app's newest version, for the display to get itself
	}
	// azOfen is what the bottom says of it: „noch 12 Min.“, „Backofen · 180 °C“.
	azOfen struct {
		Gross  string `json:"gross"`
		Klein  string `json:"klein,omitempty"`
		Fertig bool   `json:"fertig,omitempty"`
	}
	azZeigen struct {
		Was  string `json:"was"`  // wetter
		Rest int64  `json:"rest"` // ms
	}
	azZeile struct {
		Text  string `json:"text"`
		Wann  string `json:"wann"`
		Farbe string `json:"farbe,omitempty"`
	}
	azDing struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	}
	azLaeuft struct {
		Raum   string `json:"raum"`
		Titel  string `json:"titel"`
		Von    string `json:"von,omitempty"`
		Sender string `json:"sender,omitempty"` // the station whose song it is
		Box    string `json:"box,omitempty"`    // the speaker of a film, where the room has several; else the first of the choice
		Stufe  *int   `json:"stufe,omitempty"`  // how loud, in percent
		Spielt bool   `json:"spielt"`
		Hier   bool   `json:"hier,omitempty"`   // it is this room's speaker: the display may steer it
		Vor    bool   `json:"vor,omitempty"`    // there is a next song or chapter and one before
		Folge  bool   `json:"folge,omitempty"`  // …/folge has the chapters or songs
		Laut   bool   `json:"laut,omitempty"`   // it can be louder and quieter
		Wartet bool   `json:"wartet,omitempty"` // it was only just asked for, or did not begin: von says which
		Bild   string `json:"bild,omitempty"`   // changes with the cover, which is …/cover
		Film   bool   `json:"film,omitempty"`   // the television's, or another app's, and no music: no radio beside it
		dort   player.Raum
	}
	// azStrom in watts: grid above zero is bought, below it is fed in; the battery's percent.
	azStrom struct {
		Sonne *float64 `json:"sonne,omitempty"`
		Haus  *float64 `json:"haus,omitempty"`
		Netz  *float64 `json:"netz,omitempty"`
		Akku  *float64 `json:"akku,omitempty"`
	}
	azTimer struct {
		ID     string `json:"id"`
		Name   string `json:"name,omitempty"`
		Rest   int64  `json:"rest"` // ms left, below zero once it rang
		Steht  bool   `json:"steht"`
		Stimme bool   `json:"stimme,omitempty"` // the room's voice device keeps it, and rings: the display does not
		Stoppt bool   `json:"stoppt,omitempty"` // and „weg“ ends its ringing; without it only a word or its button does
	}
	azFrage struct {
		Tun      string    `json:"tun"` // raum, haken, drauf, timer, pause, weiter, mehr, weg, akku, musik, spielen
		ID       string    `json:"id"`
		Name     string    `json:"name"`
		Sekunden int       `json:"sekunden"`
		Prozent  int       `json:"prozent"`
		Kinder   *azKinder `json:"kinder"` // with kinder: what a child hears there; nil: a room's page again
	}
	// azEintrag is a display as the admins' list shows it.
	azEintrag struct {
		ID      string    `json:"id"`
		Raum    string    `json:"raum"`
		Dose    string    `json:"dose,omitempty"`    // the plug it charges on
		Fragen  bool      `json:"fragen,omitempty"`  // it has a room and nobody said its plug
		Akku    *int      `json:"akku,omitempty"`    // %
		Gesehen int64     `json:"gesehen,omitempty"` // ms, to the hour
		Kinder  *azKinder `json:"kinder,omitempty"`  // it is a child's player
		Gehoert string    `json:"gehoert,omitempty"` // whose it is, as in leute; none: everybody's
		Wem     string    `json:"wem,omitempty"`     // their name
	}
	// azDose is a switch a display may charge on, with its room.
	azDose struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Raum string `json:"raum,omitempty"`
	}
	azListe struct {
		Anzeigen []azEintrag  `json:"anzeigen"`
		Raeume   []string     `json:"raeume"`
		Stimmen  []azStimme   `json:"stimmen,omitempty"`  // the voice devices, and in which room each stands
		Leute    []azDing     `json:"leute"`              // whom the asking admin may give a display to
		Dosen    []azDose     `json:"dosen"`              // the switches one may charge on
		Vorsicht string       `json:"vorsicht,omitempty"` // what speaks against the plug asked about
		Auswahl  *azAuswahl   `json:"auswahl,omitempty"`  // what a child's player may be given, only when asked
		Link     string       `json:"link,omitempty"`     // for the QR code, only in the answer that makes it
		Zahl     string       `json:"zahl,omitempty"`     // six digits that do the same, for a display without a camera
		Modelle  []lesegeraet `json:"modelle,omitempty"`  // the e-readers somebody may have, none while Homes has no program for one
		PC       string       `json:"pc,omitempty"`       // the page for the computer one is plugged into
		Seite    string       `json:"seite,omitempty"`    // the same as a page: it hands out the app, and the app reads the code behind it
	}
)

func azFehler(w http.ResponseWriter, code int, satz string) {
	fdSagen(w, code, map[string]string{"fehler": satz})
}

// azNein says why a change was not made.
func azNein(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, anzeige.ErrWeg):
		azFehler(w, http.StatusGone, saysAnzeigeFort)
	case errors.Is(err, errKlingelt):
		azFehler(w, http.StatusConflict, errKlingelt.Error())
	case errors.Is(err, anzeige.ErrName):
		azFehler(w, http.StatusBadRequest, "Schreib einen Namen mit höchstens 40 Zeichen.")
	case errors.Is(err, anzeige.ErrVoll):
		azFehler(w, http.StatusConflict, saysAnzeigeVoll)
	case errors.Is(err, daheim.ErrDraussen):
		azFehler(w, http.StatusForbidden, saysAnzeigeDa)
	case errors.Is(err, player.ErrNichts), errors.Is(err, player.ErrKeinLautsprecher):
		azFehler(w, http.StatusConflict, err.Error())
	case errors.Is(err, anzeige.ErrDauer):
		azFehler(w, http.StatusBadRequest, saysAnzeigeZeit)
	default:
		protokoll.Printf("homes: anzeige: %v", err)
		azFehler(w, http.StatusServiceUnavailable, saysAnzeigeHaus)
	}
}

// anzeigeLesbar are the questions a display asks beside its page.
var anzeigeLesbar = map[string]func(http.ResponseWriter, *http.Request, StartConfig, anzeige.Anzeige){
	anzeigeHoerenPfad: func(w http.ResponseWriter, r *http.Request, cfg StartConfig, a anzeige.Anzeige) {
		fdSagen(w, http.StatusOK, hoerenLesen(r.Context(), cfg, a))
	},
	anzeigeWetterPfad: func(w http.ResponseWriter, r *http.Request, cfg StartConfig, _ anzeige.Anzeige) {
		fdSagen(w, http.StatusOK, ausblick(r.Context(), cfg))
	},
	anzeigeFolgePfad: func(w http.ResponseWriter, r *http.Request, cfg StartConfig, a anzeige.Anzeige) {
		fdSagen(w, http.StatusOK, anzeigeFolge(r.Context(), cfg, a.Raum))
	},
	programmPfad: programmSagen,
	anzeigeWartenPfad: func(w http.ResponseWriter, r *http.Request, cfg StartConfig, _ anzeige.Anzeige) {
		anzeigeWarten(w, r, cfg)
	},
	anzeigeVorratPfad: func(w http.ResponseWriter, r *http.Request, cfg StartConfig, _ anzeige.Anzeige) {
		vorratSagen(w, r, cfg)
	},
	anzeigeRezeptePfad: func(w http.ResponseWriter, r *http.Request, cfg StartConfig, _ anzeige.Anzeige) {
		anzeigeRezepte(w, r, cfg)
	},
}

// Anzeige answers a display: POST …/koppeln {code} → {token}, GET its page, POST a tap on it.
func Anzeige(cfg StartConfig) http.HandlerFunc {
	d, bilder := &gastDrossel{je: map[string]*eimer{}, now: time.Now}, &raumBilder{}
	return func(w http.ResponseWriter, r *http.Request) {
		if herkunft(r) != ungesagt { // the app is no browser
			azFehler(w, http.StatusForbidden, saysAnzeigeNein)
			return
		}
		if !daheim.Zuhause(r) {
			azFehler(w, http.StatusForbidden, saysAnzeigeDa)
			return
		}
		r = r.WithContext(daheim.NachAdresse(r)) // its speaker, and the room's voice device
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		if r.URL.Path == AnzeigePfad+"/koppeln" && r.Method == http.MethodPost {
			anzeigeKoppeln(w, r, cfg, d)
			return
		}
		key, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		a, ok := cfg.Anzeigen.Wer(key)
		switch {
		case !ok:
			azFehler(w, http.StatusUnauthorized, saysAnzeigeWeg)
		case r.URL.Path == kinderBildPfad || r.URL.Path == kinderTippPfad:
			cfg.Programm.nennen(w, r)
			wachSagen(r, a.ID)
			if cfg.Kinder != nil && a.Kinder != nil {
				cfg.Kinder.kinder(w, r, cfg, a)
			} else {
				bilder.raum(w, r, cfg, a)
			}
		case r.URL.Path == anzeigeCoverPfad && r.Method == http.MethodGet:
			bilder.covers.sagen(w, r, cfg, a.Raum)
		case anzeigeLesbar[r.URL.Path] != nil && r.Method == http.MethodGet:
			anzeigeLesbar[r.URL.Path](w, r, cfg, a)
		case r.URL.Path != AnzeigePfad:
			azFehler(w, http.StatusNotFound, saysAnzeigeNein)
		case r.Method == http.MethodGet:
			fdSagen(w, http.StatusOK, anzeigeLesen(r, cfg, a))
		case r.Method == http.MethodPost:
			var f azFrage
			if json.NewDecoder(r.Body).Decode(&f) != nil {
				azFehler(w, http.StatusBadRequest, saysAnzeigeNein)
				return
			}
			if err := anzeigeTat(r, cfg, a, f); err != nil {
				azNein(w, err)
				return
			}
			if f.Tun == "raum" {
				a.Raum = f.Name
			}
			fdSagen(w, http.StatusOK, anzeigeLesen(r, cfg, a))
		default:
			azFehler(w, http.StatusMethodNotAllowed, saysAnzeigeNein)
		}
	}
}

func anzeigeKoppeln(w http.ResponseWriter, r *http.Request, cfg StartConfig, d *gastDrossel) {
	if !d.darf(anschluss(clientIP(r)), 10, 6*time.Second) {
		azFehler(w, http.StatusTooManyRequests, saysAnzeigeOft)
		return
	}
	var in struct{ Code string }
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		azFehler(w, http.StatusBadRequest, saysAnzeigeNein)
		return
	}
	a, key, err := cfg.Anzeigen.Einloesen(in.Code)
	switch {
	case errors.Is(err, anzeige.ErrCode):
		azFehler(w, http.StatusGone, saysAnzeigeCode)
	case err != nil:
		azNein(w, err)
	default:
		protokoll.Printf("homes: anzeige: a new display is in, let in by %s", a.Von)
		fdSagen(w, http.StatusOK, map[string]string{"token": key, "id": a.ID})
	}
}

func anzeigeTat(r *http.Request, cfg StartConfig, a anzeige.Anzeige, f azFrage) error {
	um := time.Duration(f.Sekunden) * time.Second
	if f.Sekunden > 86400 || f.Sekunden < -86400 {
		return anzeige.ErrDauer
	}
	switch f.Tun {
	case "raum":
		if raeume, _ := anzeigeRaeume(r.Context(), cfg); !slices.Contains(raeume, f.Name) {
			return anzeige.ErrWeg
		}
		return cfg.Anzeigen.Stellen(a.ID, f.Name)
	case "haken":
		if cfg.Einkauf == nil {
			return anzeige.ErrWeg
		}
		return cfg.Einkauf.Haken(r.Context(), f.ID, true)
	case "drauf": // only what was bought before: whoever stands there writes nothing of their own
		vs, err := vorratLesen(r.Context(), cfg.Einkauf)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(vs, func(v kinderbild.Vorrat) bool { return v.Text == f.Name }) {
			return anzeige.ErrWeg
		}
		_, err = cfg.Einkauf.Dazu(r.Context(), []einkauf.Zeile{{Posten: einkauf.Parse(f.Name)}})
		return err
	case "musik":
		return musikTat(r.Context(), cfg, a.Raum, f.Name)
	case kinderbild.Springen:
		return folgeAb(r.Context(), cfg, a.Raum, f.ID)
	case kinderbild.Schalten:
		return anzeigeSchalten(r.Context(), cfg, a, f.ID)
	case "umziehen":
		_, err := raumUmziehen(r.Context(), cfg, a, f.ID)
		return err
	case "spielen":
		return raumSpielen(r.Context(), cfg, a, f.ID, f.Name)
	case "akku":
		if war, da := cfg.Anzeigen.Prozent(a.ID); !da || war != f.Prozent { // how fast it runs down (owner 2026-12-30)
			protokoll.Printf("homes: anzeige %s: battery %d", protokoll.Wort(a.ID), f.Prozent)
		}
		cfg.Anzeigen.Akku(a.ID, f.Prozent)
		return nil
	case "timer", "pause", "weiter", "mehr", "weg":
		return timerTat(r.Context(), cfg, a, f, um)
	}
	return anzeige.ErrWeg
}

// anzeigeRaeume are the house's rooms in Home Assistant.
func anzeigeRaeume(ctx context.Context, cfg StartConfig) ([]string, bool) {
	raeume := []string{}
	if cfg.HA == nil {
		return raeume, false
	}
	reg, ok := cfg.HA.CachedRegistry(ctx)
	for name := range reg.AreaIDs {
		raeume = append(raeume, name)
	}
	slices.Sort(raeume)
	return raeume, ok
}

func anzeigeLesen(r *http.Request, cfg StartConfig, a anzeige.Anzeige) azAntwort {
	now, loc := cfg.clock()
	out := azAntwort{Bild: cfg.Kinder != nil && a.Kinder != nil, Raum: a.Raum, Jetzt: now.UnixMilli(), Heute: []azZeile{}, Morgen: []azZeile{}, Einkauf: []azDing{}, An: []string{}, Timer: []azTimer{}, App: cfg.AppVersion.Vorab()}
	var kalErr, einErr, haErr, boxErr error
	fetch(r,
		func(ctx context.Context) { out.Raeume, _ = anzeigeRaeume(ctx, cfg) },
		func(ctx context.Context) { kalErr = out.kalender(ctx, cfg, now, loc) },
		func(ctx context.Context) { einErr = out.einkauf(ctx, cfg) },
		func(ctx context.Context) { haErr = out.haus(ctx, cfg, a.Raum, now.In(loc)) },
		func(ctx context.Context) { boxErr = out.laeuft(ctx, cfg, a.Raum) })
	logErrs("anzeige", map[string]error{"calendar": kalErr, "shopping": einErr, "home assistant": haErr, "speakers": boxErr})
	for _, x := range []struct {
		wort string
		err  error
	}{{"kalender", kalErr}, {"einkauf", einErr}, {"haus", cmp.Or(haErr, boxErr)}} {
		if x.err != nil {
			out.Stumm = append(out.Stumm, x.wort)
		}
	}
	if was, _, rest := cfg.Anzeigen.Zeigt(a.Raum, time.Now()); was != "" {
		out.Zeigen = &azZeigen{was, rest.Milliseconds()}
	}
	for _, t := range cfg.Anzeigen.Timer(a.Raum) {
		out.Timer = append(out.Timer, azTimer{ID: t.ID, Name: t.Name, Rest: t.Bleibt(now).Milliseconds(), Steht: t.Rest > 0})
	}
	slices.SortStableFunc(out.Timer, func(a, b azTimer) int { return cmp.Compare(a.Rest, b.Rest) })
	return out
}

// kalender is today and tomorrow from the household's calendars alone, never a person's own or their Google one.
func (out *azAntwort) kalender(ctx context.Context, cfg StartConfig, now time.Time, loc *time.Location) error {
	if cfg.Calendar == nil {
		return nil
	}
	heute := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	morgen, dann := heute.AddDate(0, 0, 1), heute.AddDate(0, 0, 2)
	es, err := cfg.Calendar.Events(ctx, heute, dann)
	if err != nil {
		return err
	}
	for _, e := range es {
		if !strings.EqualFold(e.CalendarName, caldav.WriteName) && !slices.Contains([]string{"haushalt", "familie", "abo"}, caldav.KindOf(e.Calendar)) {
			continue
		}
		if e.Start.Before(morgen) && (e.AllDay || e.End.Equal(e.Start) || e.End.After(now)) && len(out.Heute) < anzeigeTermine {
			out.Heute = append(out.Heute, azZeile{Text: summary(e.Summary), Wann: todaySpan(e, heute, morgen, loc)})
		}
		if e.End.After(morgen) || !e.Start.Before(morgen) {
			if len(out.Morgen) < anzeigeTermine {
				out.Morgen = append(out.Morgen, azZeile{Text: summary(e.Summary), Wann: todaySpan(e, morgen, dann, loc)})
			}
		}
	}
	return nil
}

func (out *azAntwort) einkauf(ctx context.Context, cfg StartConfig) error {
	if cfg.Einkauf == nil {
		return nil
	}
	zs, err := cfg.Einkauf.Lesen(ctx)
	for _, z := range zs {
		if !z.Done && len(out.Einkauf) < anzeigeEinkauf {
			out.Einkauf = append(out.Einkauf, azDing{z.UID, z.Summary})
		}
	}
	return err
}

func (out *azAntwort) haus(ctx context.Context, cfg StartConfig, raum string, now time.Time) error {
	if cfg.HA == nil {
		return nil
	}
	states, err := cfg.HA.States(ctx)
	if err != nil {
		return err
	}
	reg, _ := cfg.HA.CachedRegistry(ctx)
	for _, l := range litLamps(states, reg.Hidden) {
		out.An = append(out.An, friendly(l))
		out.Licht = out.Licht || raum != "" && reg.Rooms[l.EntityID] == raum
	}
	out.Jemand = anzeigeJemand(states, reg, raum)
	out.Drinnen = drinnen(states, reg, raum)
	out.Geraete = anzeigeGeraete(cfg, states, reg, raum)
	out.Ofen = anzeigeOfen(states, reg, raum, now)
	if s := stimmeIn(states, reg, raum); s != "" {
		ts, err := stimmeTimer(ctx, cfg.HA, s, now)
		if err != nil {
			return err
		}
		stoppt := klingelt(s, reg) != ""
		for _, t := range ts {
			t.Stoppt = stoppt
			out.Timer = append(out.Timer, t)
		}
	}
	if out.Wetter, err = anzeigeWetter(ctx, cfg.HA, states, reg, now); err != nil { // the rest of the page stands without it
		logErrs("anzeige", map[string]error{"weather": err})
	}
	if !cfg.OhneEnergie {
		out.Strom = anzeigeStrom(cfg, states)
	}
	return nil
}

// anzeigeOfen is the room's first oven or other appliance with something to say.
func anzeigeOfen(states []ha.State, reg ha.Registry, raum string, now time.Time) *azOfen {
	for _, g := range hausgeraet.Find(states, reg, now) {
		if gross, klein := g.Gross(texte.Waehle("")); raum != "" && g.Raum == raum && gross != "" {
			return &azOfen{gross, klein, g.Stand() == hausgeraet.Fertig}
		}
	}
	return nil
}

// jemandArten are the sensors that see somebody.
var jemandArten = []string{"motion", "occupancy", "presence"}

// anzeigeJemand says whether a motion or presence sensor of raum sees somebody; nil when none answers.
func anzeigeJemand(states []ha.State, reg ha.Registry, raum string) *bool {
	var da *bool
	for _, s := range states {
		art, _ := s.Attributes["device_class"].(string)
		if raum == "" || reg.Rooms[s.EntityID] != raum || !strings.HasPrefix(s.EntityID, "binary_sensor.") ||
			!slices.Contains(jemandArten, art) || s.State != "on" && s.State != "off" {
			continue
		}
		ja := s.State == "on" || da != nil && *da
		da = &ja
	}
	return da
}

// anzeigeStrom is the power now; nil when no sensor says a number.
func anzeigeStrom(cfg StartConfig, states []ha.State) *azStrom {
	var s azStrom
	legs, _, _ := cfg.Energy.Pick(states)
	for _, l := range legs {
		v, err := strconv.ParseFloat(l.State.State, 64)
		if err != nil {
			continue
		}
		if u, _ := l.State.Attributes["unit_of_measurement"].(string); strings.EqualFold(u, "kW") {
			v *= 1000
		}
		switch l.Key {
		case "pv":
			s.Sonne = &v
		case "house":
			s.Haus = &v
		case "grid":
			s.Netz = &v
		}
	}
	if p, _, ok := cfg.Energy.Charge(states); ok {
		s.Akku = &p
	}
	if s == (azStrom{}) {
		return nil
	}
	return &s
}

// AnzeigenApp answers GET and POST /napi/anzeigen for an admin's phone: the
// displays, a code for a new one, where one stands, and sending it away.
func AnzeigenApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	return func(w http.ResponseWriter, r *http.Request, person string) {
		var f azFrage
		if !adminFragt(w, r, cfg, person, &f, "Displays einrichten können nur die Admins der Box.", saysAnzeigeNein) {
			return
		}
		out := azListe{Dosen: anzeigeDosen(r.Context(), cfg)}
		out.Raeume, _ = anzeigeRaeume(r.Context(), cfg)
		if r.Method == http.MethodPost {
			if err := anzeigenTat(r, cfg, person, f, &out); err != nil {
				azNein(w, err)
				return
			}
			if f.Tun == "auswahl" {
				out.Auswahl = cfg.Kinder.auswahl(r.Context(), person, f.Name)
			}
			if _, code, ok := strings.Cut(out.Link, "&code="); ok { // behind the #: a browser never sends it
				out.Seite = cmp.Or(cfg.PublicURL, "https://"+r.Host) + GastPrefix + anzeigeSeite + "#" + code
			}
			if f.Tun == "pruefen" {
				out.Vorsicht = doseVorsicht(r.Context(), cfg, f.Name)
			}
		}
		out.fuellen(r, cfg, person)
		fdSagen(w, http.StatusOK, out)
	}
}

// fuellen is what stands on the page whatever was done.
func (l *azListe) fuellen(r *http.Request, cfg StartConfig, person string) {
	if cfg.HA != nil {
		if states, err := cfg.HA.States(r.Context()); err == nil { // else none is offered; the rest of the page stands
			reg, _ := cfg.HA.CachedRegistry(r.Context())
			l.Stimmen = stimmen(states, reg)
		}
	}
	l.Leute, l.Anzeigen = anzeigeLeute(cfg, person), []azEintrag{}
	for _, a := range cfg.Anzeigen.Alle() {
		l.Anzeigen = append(l.Anzeigen, azEintragVon(cfg, a))
	}
	if cfg.Programm.neue() {
		l.Modelle, l.PC = lesegeraete(texte.Von(r)), cmp.Or(cfg.PublicURL, "https://"+r.Host)+GastPrefix+koboSeite
	}
}

// adminFragt reads what an admin asks into f; false when it was refused: nobody else may (nur), and what cannot be read is not done (unklar).
func adminFragt(w http.ResponseWriter, r *http.Request, cfg StartConfig, person string, f any, nur, unklar string) bool {
	if !cfg.Einrichtung.IstAdmin(person) {
		azFehler(w, http.StatusForbidden, nur)
		return false
	}
	if r.Method == http.MethodPost && json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(f) != nil {
		azFehler(w, http.StatusBadRequest, unklar)
		return false
	}
	return true
}

// anzeigeWem is the name of whom a display belongs to.
func anzeigeWem(id string) string {
	if name, ohne := strings.CutPrefix(id, anzeige.OhneZugang); ohne {
		return name
	}
	return capital(id)
}

// anzeigeLeute are the asking admin and the people without an account. A
// display shows what its person hears to everybody in the room, so an admin
// gives it to themselves, and to nobody else who has an account.
func anzeigeLeute(cfg StartConfig, person string) []azDing {
	out := []azDing{{ID: person, Text: anzeigeWem(person)}}
	for _, a := range cfg.Anzeigen.Alle() {
		d := azDing{ID: a.Gehoert, Text: anzeigeWem(a.Gehoert)}
		if strings.HasPrefix(a.Gehoert, anzeige.OhneZugang) && !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	return out
}

// gehoertSetzen gives the display id to wem: the admin, a name without an account, or everybody ("").
func gehoertSetzen(cfg StartConfig, person, id, wem string) error {
	if name, ohne := strings.CutPrefix(wem, anzeige.OhneZugang); ohne {
		name = strings.Join(strings.Fields(name), " ")
		if name == "" || len([]rune(name)) > 40 || strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) {
			return anzeige.ErrName
		}
		for _, d := range anzeigeLeute(cfg, person)[1:] { // „max“ is the Max there is
			if strings.EqualFold(d.Text, name) {
				name = d.Text
			}
		}
		wem = anzeige.OhneZugang + name
	} else if wem != "" && wem != person {
		return anzeige.ErrWeg
	}
	return cfg.Anzeigen.Gehoeren(id, wem)
}

func azEintragVon(cfg StartConfig, a anzeige.Anzeige) azEintrag {
	e := azEintrag{ID: a.ID, Raum: a.Raum, Gehoert: a.Gehoert, Wem: anzeigeWem(a.Gehoert), Dose: a.Dose, Fragen: a.Raum != "" && !a.Gefragt}
	if p, ok := cfg.Anzeigen.Prozent(a.ID); ok {
		e.Akku = &p
	}
	if k := a.Kinder; k != nil {
		e.Kinder = &azKinder{k.Box, k.Laut, k.Dinge}
	}
	if !a.Gesehen.IsZero() {
		e.Gesehen = a.Gesehen.UnixMilli()
	}
	return e
}

// anzeigenTat does what an admin asked of the displays; a new one's link and number go into l.
func anzeigenTat(r *http.Request, cfg StartConfig, person string, f azFrage, l *azListe) error {
	switch f.Tun {
	case "neu":
		code, zahl, err := cfg.Anzeigen.Anbieten(person)
		if err != nil {
			return err
		}
		l.Zahl = zahl
		l.Link = app.Scheme + "://display?server=" + url.QueryEscape(cmp.Or(cfg.PublicURL, "https://"+r.Host)) + "&code=" + code
		return nil
	case "raum":
		if slices.Contains(l.Raeume, f.Name) {
			return cfg.Anzeigen.Stellen(f.ID, f.Name)
		}
	case "dose": // "": none any more
		if f.Name == "" || slices.ContainsFunc(l.Dosen, func(d azDose) bool { return d.ID == f.Name }) {
			return cfg.Anzeigen.Stecken(f.ID, f.Name)
		}
	case "gehoert": // "": everybody's
		return gehoertSetzen(cfg, person, f.ID, f.Name)
	case "stimme":
		return stimmeStellen(r.Context(), cfg, f.ID, f.Name)
	case "auswahl": // changes nothing
		if cfg.Kinder != nil {
			return nil
		}
	case "kinder":
		if cfg.Kinder != nil {
			return cfg.Kinder.waehlen(r.Context(), cfg.Anzeigen, person, f.ID, f.Kinder)
		}
	case "pruefen": // changes nothing; Vorsicht says what speaks against this plug
		return nil
	case "weg":
		return cfg.Anzeigen.Entfernen(f.ID)
	}
	return anzeige.ErrWeg
}
