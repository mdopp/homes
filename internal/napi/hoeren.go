package napi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/radio"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/ueber"
)

// hoerenAPI is the app's player (owner 2026-12-24, ADR 0001 §17): what the
// device's person subscribed to and where they stopped; the audiobooks and
// their files from the household's folder, never a path of it; an episode
// on a speaker at home. The episodes themselves the phone loads from the
// publisher. Every answer is that person's alone.
type hoerenAPI struct {
	stellen *player.Service
	pods    *podcasts.Service
	boxen   *player.Lautsprecher // nil: no Home Assistant
	mit     *player.Mitschrift   // nil: only the phone keeps the place
	radio   *radio.Service       // nil: no folder of stations
	witness *schalter.Witness
	ueber   *ueber.Service // nil: nobody is asked
	whoami  func(bearer string) (string, bool)
}

// dateiRoute sends a whole audio file; how long that takes is the phone's line.
const dateiRoute = "GET /napi/hoeren/buecher/{id}/datei/{datei}"

func (h hoerenAPI) routes(gs gruppen) {
	add := jePerson(gs, "podcasts", h.whoami, hoerenFehler)
	add("GET /napi/hoeren/podcasts", h.podcasts)
	add("POST /napi/hoeren/podcasts", h.abonnieren)
	add("GET /napi/hoeren/podcasts/suche", h.podcastSuchen)
	add("GET /napi/hoeren/podcasts/bild", h.podcastBild)
	add("POST /napi/hoeren/podcasts/beenden", h.beenden)
	add("POST /napi/hoeren/stelle", h.stelle)
	add("GET /napi/hoeren/buecher", h.buecher)
	add("GET /napi/hoeren/buecher/{id}", h.buch)
	add("GET /napi/hoeren/buecher/{id}/bild", h.bild)
	add(dateiRoute, h.datei)
	if h.ueber != nil {
		add("GET /napi/hoeren/ueber", h.wer)
	}
	if h.radio != nil {
		add("GET /napi/hoeren/radio", h.sender)
		add("GET /napi/hoeren/radio/suche", h.senderSuchen)
		add("POST /napi/hoeren/radio", h.senderDazu)
		add("POST /napi/hoeren/radio/weg", h.senderWeg)
	}
	if h.boxen != nil {
		add("GET /napi/hoeren/lautsprecher", alltag(h.lautsprecher))
		add("POST /napi/hoeren/lautsprecher", alltag(h.spielen))
		add("POST /napi/hoeren/lautsprecher/holen", alltag(h.holen))
		add("POST /napi/hoeren/lautsprecher/steuern", alltag(h.steuern))
	}
}

// wer says who a band or an author is and what a station of the house plays;
// {}: nothing certain is known; nobody answered now: 503, asked again next time.
func (h hoerenAPI) wer(w http.ResponseWriter, r *http.Request, _ string) error {
	return SagUeber(w, r, h.ueber, h.radio)
}

const saysUeberSpaeter = "Das weiß Homes gerade nicht. Beim nächsten Öffnen fragt es wieder."

// SagUeber is that answer, for the family and for a guest.
func SagUeber(w http.ResponseWriter, r *http.Request, u *ueber.Service, sr *radio.Service) error {
	q := r.URL.Query()
	band, autor, sender := q.Get("band"), q.Get("autor"), q.Get("sender")
	if len(band)+len(autor) > 200 {
		return errAnfrage
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	var e ueber.Eintrag
	var err error
	switch {
	case band != "":
		e, err = u.Band(ctx, band)
	case autor != "":
		e, err = u.Autor(ctx, autor)
	case sender != "" && sr != nil:
		if d, da := sr.Einer(ctx, sender); da {
			e, err = u.Sender(ctx, d.Name, d.Web)
		}
	default:
		return errAnfrage
	}
	if err != nil {
		protokoll.Printf("homes: ueber: %v", err)
		if e.Text == "" { // not {}: the phone would keep for days that there is nothing
			fehler(w, http.StatusServiceUnavailable, saysUeberSpaeter)
			return nil
		}
	}
	writeJSON(w, e)
	return nil
}

type personRoute = func(w http.ResponseWriter, r *http.Request, person string) error

// jePerson adds the module's routes that answer only a device's person.
func jePerson(gs gruppen, modul string, whoami func(string) (string, bool), sagen func(http.ResponseWriter, *http.Request, error)) func(string, personRoute) {
	return func(muster string, f personRoute) {
		gs.add(modul, muster, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			person := personOf(r, whoami)
			if !validPerson(person) {
				fehler(w, http.StatusForbidden, saysNoPerson)
				return
			}
			if err := f(w, r, person); err != nil {
				sagen(w, r, err)
			}
		})
	}
}

// errAnfrage is a body the app never sends.
var errAnfrage = protokoll.Errorf("Das hat Homes nicht verstanden.")

// errHaus marks what Home Assistant did not do; anything else unknown is
// the box's own.
type errHaus struct{ error }

func hoerenFehler(w http.ResponseWriter, r *http.Request, err error) {
	ablehnung(r, err)
	var haus errHaus
	switch code := player.Bekannt(err); {
	case code != 0:
		fehler(w, code, err.Error())
	case errors.Is(err, errAnfrage), podcasts.Bekannt(err), radio.Bekannt(err):
		fehler(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, buecher.ErrKeinBuch):
		fehler(w, http.StatusNotFound, err.Error())
	case errors.Is(err, daheim.ErrDraussen): // the answer is draussen's
	default:
		wort := texte.ID("hoeren.box-weg")
		if errors.As(err, &haus) {
			wort = "hoeren.haus-weg"
		}
		fehler(w, http.StatusBadGateway, texte.Von(r).T(wort))
	}
}

// ablehnung logs why the player's order was not done: the phone shows it for
// a moment only (owner 2026-12-27: „Aber auch so kann ich nicht wechseln...“).
func ablehnung(r *http.Request, err error) {
	protokoll.Printf("homes: hoeren: %s: %v", protokoll.Wort(r.Pattern), err)
}

func liesKoerper(r *http.Request, in any) error {
	if json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(in) != nil {
		return errAnfrage
	}
	return nil
}

// podcasts: the person's subscriptions and where they stopped in episodes;
// what they stopped in a podcast they left waits for their return.
func (h hoerenAPI) podcasts(w http.ResponseWriter, _ *http.Request, person string) error {
	abos, err := h.pods.Meine(person)
	if err != nil {
		return err
	}
	stellen, err := h.stellen.Folgen(person)
	if err != nil {
		return err
	}
	meine := []player.Stelle{}
	hat := map[string]bool{}
	for _, a := range abos {
		hat[a.Feed] = true
	}
	for _, s := range stellen {
		if hat[s.Feed] {
			meine = append(meine, s)
		}
	}
	sagPodcasts(w, abos, meine)
	return nil
}

func sagPodcasts(w http.ResponseWriter, abos []podcasts.Abo, stellen []player.Stelle) {
	ps := []map[string]string{}
	for _, a := range abos {
		ps = append(ps, map[string]string{"feed": a.Feed, "titel": a.Title})
	}
	writeJSON(w, map[string]any{"podcasts": ps, "stellen": stellen})
}

func (h hoerenAPI) abonnieren(w http.ResponseWriter, r *http.Request, person string) error {
	var in struct {
		Link string `json:"link"`
	}
	if err := liesKoerper(r, &in); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
	defer cancel()
	res, err := h.pods.Abonnieren(ctx, person, in.Link)
	if err != nil {
		return err
	}
	writeJSON(w, map[string]any{"titel": res.Title, "satz": res.Satz, "schon": res.Schon})
	return nil
}

func (h hoerenAPI) podcastSuchen(w http.ResponseWriter, r *http.Request, person string) error {
	gefunden, err := h.pods.Suchen(r.Context(), person, r.URL.Query().Get("q"))
	if err == nil {
		writeJSON(w, map[string]any{"treffer": gefunden})
	}
	return err
}

// podcastBild is the picture of a hit: Homes fetches it, the phone asks no directory.
func (h hoerenAPI) podcastBild(w http.ResponseWriter, r *http.Request, _ string) error {
	art, raw, err := h.pods.BildVon(r.Context(), r.URL.Query().Get("i"))
	if err == nil {
		w.Header().Set("Content-Type", art)
		w.Write(raw)
	}
	return err
}

func (h hoerenAPI) beenden(w http.ResponseWriter, r *http.Request, person string) error {
	var in struct {
		Feed string `json:"feed"`
	}
	if err := liesKoerper(r, &in); err != nil {
		return err
	}
	satz, err := h.pods.Beenden(r.Context(), person, in.Feed)
	if err != nil {
		return err
	}
	writeJSON(w, map[string]any{"satz": satz})
	return nil
}

// stelle keeps where the person stopped and answers what stands, which may
// be another phone's later one.
func (h hoerenAPI) stelle(w http.ResponseWriter, r *http.Request, person string) error {
	var in player.Stelle
	if err := liesKoerper(r, &in); err != nil {
		return err
	}
	s, err := h.stellen.Merken(person, in)
	if err == nil {
		writeJSON(w, map[string]any{"stelle": s})
	}
	return err
}

func buchZeile(b buecher.Buch) map[string]any {
	return map[string]any{"id": b.ID, "titel": b.Titel, "autor": b.Autor, "dauer": b.Dauer, "groesse": b.Groesse, "dazu_ms": b.DazuMs}
}

func (h hoerenAPI) buecher(w http.ResponseWriter, _ *http.Request, person string) error {
	bs, err := h.stellen.Buecher(person)
	if err != nil {
		return err
	}
	rows := []map[string]any{}
	for _, b := range bs {
		z := buchZeile(b.Buch)
		if b.Stelle != nil {
			z["stelle"] = b.Stelle
		}
		rows = append(rows, z)
	}
	writeJSON(w, map[string]any{"buecher": rows})
	return nil
}

func (h hoerenAPI) buch(w http.ResponseWriter, r *http.Request, _ string) error {
	b, err := h.stellen.Eines(r.PathValue("id"))
	if err != nil {
		return err
	}
	dateien := []map[string]any{}
	for _, d := range b.Dateien {
		dateien = append(dateien, map[string]any{"id": d.ID, "dauer": d.Dauer, "groesse": d.Groesse})
	}
	z := buchZeile(b)
	z["dateien"], z["kapitel"] = dateien, append([]buecher.Kapitel{}, b.Kapitel...)
	writeJSON(w, z)
	return nil
}

// bild is a book's cover, made small.
func (h hoerenAPI) bild(w http.ResponseWriter, r *http.Request, _ string) error {
	if h.stellen.Regal == nil {
		return buecher.ErrKeinBuch
	}
	b, err := h.stellen.Regal.Titelbild(r.PathValue("id"))
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Write(b)
	return nil
}

// datei sends one audio file of a book, or the range of it asked for, so a
// broken download goes on where it stopped.
func (h hoerenAPI) datei(w http.ResponseWriter, r *http.Request, _ string) error {
	if h.stellen.Regal == nil {
		return buecher.ErrKeinBuch
	}
	f, art, err := h.stellen.Regal.Datei(r.PathValue("id"), r.PathValue("datei"))
	if err != nil {
		return err
	}
	defer f.Close()
	i, err := f.Stat()
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", art)
	w.Header().Set("ETag", fmt.Sprintf(`"%x-%x"`, i.ModTime().UnixNano(), i.Size()))
	http.ServeContent(w, r, "", i.ModTime(), f)
	return nil
}

// tonWeiter passes a sound's answer on, or the range of it asked for, so a
// broken download goes on where it stopped.
func tonWeiter(w http.ResponseWriter, res *http.Response) {
	defer res.Body.Close()
	for _, k := range []string{"Content-Length", "Content-Range", "Accept-Ranges", "ETag", "Last-Modified"} {
		if v := res.Header.Get(k); v != "" {
			w.Header().Set(k, v)
		}
	}
	art := res.Header.Get("Content-Type")
	if !strings.HasPrefix(art, "audio/") && !strings.HasPrefix(art, "video/mp4") {
		art = "application/octet-stream"
	}
	w.Header().Set("Content-Type", art)
	w.WriteHeader(res.StatusCode)
	io.Copy(w, res.Body) // the phone asks for the rest when it breaks off
}

// --- the house's radio stations ---

// sender are the house's stations, everybody's alike.
func (h hoerenAPI) sender(w http.ResponseWriter, r *http.Request, _ string) error {
	alle, err := h.radio.Alle(r.Context())
	if err == nil {
		writeJSON(w, map[string]any{"sender": alle})
	}
	return err
}

func (h hoerenAPI) senderSuchen(w http.ResponseWriter, r *http.Request, _ string) error {
	gefunden, err := h.radio.Suchen(r.Context(), r.URL.Query().Get("q"))
	if err == nil {
		writeJSON(w, map[string]any{"sender": gefunden})
	}
	return err
}

func (h hoerenAPI) senderDazu(w http.ResponseWriter, r *http.Request, person string) error {
	var in radio.Sender
	if err := liesKoerper(r, &in); err != nil {
		return err
	}
	satz, err := h.radio.Dazu(r.Context(), in)
	if err == nil {
		protokoll.Printf("homes: radio: %s added a station", person)
		writeJSON(w, map[string]any{"satz": satz})
	}
	return err
}

func (h hoerenAPI) senderWeg(w http.ResponseWriter, r *http.Request, person string) error {
	var in radio.Sender
	if err := liesKoerper(r, &in); err != nil {
		return err
	}
	err := h.radio.Weg(in.URL)
	if err == nil {
		protokoll.Printf("homes: radio: %s took a station out", person)
		writeJSON(w, map[string]any{"ok": true})
	}
	return err
}

// --- a speaker at home ---

// lautsprecher are the speakers to choose from; only at home, where one can play.
func (h hoerenAPI) lautsprecher(w http.ResponseWriter, r *http.Request, _ string) error {
	return boxen(w, r, h.boxen.Alle)
}

func boxen(w http.ResponseWriter, r *http.Request, welche func(context.Context) ([]player.Box, error)) error {
	if err := daheim.Hier(r.Context()); err != nil {
		return err
	}
	alle, err := welche(r.Context())
	if err != nil {
		return errHaus{err}
	}
	sagBoxen(w, slices.DeleteFunc(alle, func(b player.Box) bool { return daheim.Sieht(r.Context(), b.ID) != nil }))
	return nil
}

func sagBoxen(w http.ResponseWriter, alle []player.Box) {
	rows := []map[string]any{}
	for _, b := range alle {
		rows = append(rows, map[string]any{"entity_id": b.ID, "name": b.Name, "raum": b.Raum, "spielt": b.Spielt, "weg": b.Weg, "google": b.Google})
	}
	writeJSON(w, map[string]any{"lautsprecher": rows})
}

// Lautsprecher are the house's speakers; nil without Home Assistant.
func (c Config) Lautsprecher() *player.Lautsprecher {
	if c.HA == nil {
		return nil
	}
	l := &player.Lautsprecher{HA: c.HA}
	if c.Hoeren != nil {
		l.Buch = c.Hoeren.Eines
	}
	if c.Haushalt.Podcasts != nil {
		l.Fetch = c.Haushalt.Podcasts.Fetch
	}
	if c.Radio != nil {
		l.Sender = c.Radio.Ist
	}
	return l
}

type aufBox struct {
	EntityID string  `json:"entity_id"`
	URL      string  `json:"url"`
	Sekunden float64 `json:"sekunden"`
	Was      string  `json:"was"`
	Wert     float64 `json:"wert"`
	player.Worte
}

func (h hoerenAPI) spielen(w http.ResponseWriter, r *http.Request, person string) error {
	var in aufBox
	if err := liesDaheim(r, &in); err != nil {
		return err
	}
	sprung, kontext, err := h.boxen.Spielen(r.Context(), in.EntityID, in.URL, in.Sekunden, in.Worte)
	if err != nil {
		return ausHaus(err)
	}
	h.boxen.Gestartet(r.Context(), in.EntityID, gross(person))
	h.mitschreiben(r.Context(), in, sprung, person)
	h.witness.Saw(person, "media_player.play_media", in.EntityID, kontext)
	writeJSON(w, map[string]any{"sprung": sprung})
	return nil
}

// mitschreiben keeps person's place while the speaker plays, also when their phone sleeps.
func (h hoerenAPI) mitschreiben(ctx context.Context, in aufBox, sprung, person string) {
	if h.mit == nil || sprung == player.SprungNein {
		return
	}
	st := player.Stelle{Titel: in.Titel}
	if id, buch := strings.CutPrefix(in.URL, player.BuchAdresse("")); buch {
		st.Buch = id
		if b, err := h.stellen.Eines(id); err == nil {
			st.Dauer = b.Dauer
		}
	} else if f, feed, da := h.pods.Welche(person, in.URL); da {
		st.Feed, st.Folge, st.Titel = feed, f.ID, f.Titel
	} else {
		return // a station, or nothing of theirs
	}
	h.mit.Folgen(ctx, in.EntityID, in.URL, person, st)
}

// holen takes the episode back to the phone: the speaker stops, sekunden is
// how far it was; absent when it says none or plays something else by now.
func (h hoerenAPI) holen(w http.ResponseWriter, r *http.Request, person string) error {
	var in aufBox
	if err := liesDaheim(r, &in); err != nil {
		return err
	}
	sekunden, da, kontext, err := h.boxen.Holen(r.Context(), in.EntityID, in.URL)
	if err != nil {
		return ausHaus(err)
	}
	if kontext != "" {
		h.witness.Saw(person, "media_player.media_stop", in.EntityID, kontext)
	}
	out := map[string]any{"ok": true}
	if da {
		out["sekunden"] = sekunden
	}
	writeJSON(w, out)
	return nil
}

// steuern does one thing to the episode on the speaker, or only looks.
func (h hoerenAPI) steuern(w http.ResponseWriter, r *http.Request, person string) error {
	return steuere(w, r, person, h.witness, func(in aufBox) (any, string, error) {
		return h.boxen.Steuern(r.Context(), in.EntityID, in.URL, in.Was, in.Wert)
	})
}

// steuere gives a speaker the order in the body and answers how it stands then.
func steuere(w http.ResponseWriter, r *http.Request, person string, zeuge *schalter.Witness, was func(aufBox) (any, string, error)) error {
	var in aufBox
	err := liesKoerper(r, &in)
	if err == nil && !(in.Was == "stand" && daheim.HatSchluessel(r.Context())) { // a look every few seconds wants no finger
		err = daheim.Hier(r.Context()) // which speaker, the order to Home Assistant says
	}
	if err != nil {
		return err
	}
	d, kontext, err := was(in)
	if err != nil {
		return ausHaus(err)
	}
	if kontext != "" {
		zeuge.Saw(person, "media_player."+in.Was, in.EntityID, kontext)
	}
	writeJSON(w, d)
	return nil
}

// liesDaheim is the body of what may only be done at home.
func liesDaheim(r *http.Request, in any) error {
	if err := daheim.Hier(r.Context()); err != nil {
		return err
	}
	if in == nil {
		return nil
	}
	return liesKoerper(r, in)
}

func ausHaus(err error) error {
	var he *ha.Error
	if player.Bekannt(err) == 0 && !errors.Is(err, daheim.ErrDraussen) || errors.As(err, &he) {
		return errHaus{err}
	}
	return err
}
