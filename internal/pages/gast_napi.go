package pages

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/radio"
	"github.com/mdopp/homes/internal/sammlung"
	"github.com/mdopp/homes/internal/texte"
)

// The app's own screens for a guest (owner 2026-12-26: „sie soll die gleiche
// sein“, homes ADR 0007 §11): below a guest's address the app asks what it
// asks for the family, /gast/<token>/napi/…, and is answered in the same
// shapes, cut to the invitation. gastWege is all there is: a path that is not
// in it is not there for a guest, whatever /napi has.

const (
	gastNapiWeg = "napi/"
	// the app asks more than the page: every cover is a request
	gastNapiPro, gastNapiTakt = 400, 100 * time.Millisecond
)

// gastFrage is one request of a guest who is in.
type gastFrage struct {
	cfg StartConfig
	d   *gastDrossel
	e   gast.Einladung
	p   gast.Person
	sp  texte.Sprache
}

// errNichtGast: not the guest's, said as if it were not there.
var errNichtGast = errors.New("not the guest's")

type gastWeg = func(g gastFrage, w http.ResponseWriter, r *http.Request) error

var gastWege = map[string]gastWeg{
	"GET /napi/assistent": func(_ gastFrage, w http.ResponseWriter, r *http.Request) error { napi.Assistent(w, r); return nil },
	"GET /napi/start":     func(_ gastFrage, w http.ResponseWriter, r *http.Request) error { napi.Start(w, r); return nil },
	"GET /napi/kann":      gastFrage.kann,
	"GET /napi/jetzt": func(_ gastFrage, w http.ResponseWriter, _ *http.Request) error { // what matters in the house is the family's
		napi.Sag(w, map[string]any{"gut": true, "zeilen": []string{}})
		return nil
	},
	"GET /napi/box/home": func(_ gastFrage, w http.ResponseWriter, _ *http.Request) error { // how the box is, too: the app's claim stays neutral
		napi.Sag(w, map[string]any{"gut": false})
		return nil
	},
	"GET /napi/portal/favorites": gastFrage.favoriten,
	"GET /napi/portal/state":     gastFrage.stand,
	"GET /napi/geraete":          gastFrage.geraete,
	"POST /napi/geraete":         gastFrage.stern,
	"POST /napi/ha/call":         gastFrage.schalten,

	"GET /napi/dateien":           gastFrage.dateien,
	"GET /napi/dateien/{name}":    gastFrage.datei,
	"PUT /napi/dateien/{name}":    gastFrage.ablegen,
	"DELETE /napi/dateien/{name}": gastFrage.dateiWeg,
	"GET /napi/fotos":             gastFrage.fotos,

	"GET /napi/hoeren/podcasts":                    gastFrage.podcasts,
	"GET /napi/hoeren/radio":                       gastFrage.radio,
	"GET /napi/hoeren/ueber":                       gastFrage.ueber,
	"GET /napi/hoeren/lautsprecher":                gastFrage.boxen,
	"POST /napi/hoeren/lautsprecher":               gastFrage.adresseSpielen,
	"POST /napi/hoeren/lautsprecher/steuern":       gastFrage.adresseSteuern,
	"POST /napi/hoeren/lautsprecher/holen":         gastFrage.adresseHolen,
	"GET /napi/hoeren/musik":                       gastFrage.musik,
	"GET /napi/hoeren/musik/lied/{id}":             gastFrage.lied,
	"GET /napi/hoeren/musik/bild/{id}":             gastFrage.bild,
	"GET /napi/hoeren/musik/welle/{id}":            gastFrage.welle,
	"GET /napi/hoeren/musik/text/{id}":             gastFrage.text,
	"POST /napi/hoeren/musik/playlist":             gastFrage.playlist,
	"GET /napi/hoeren/musik/lautsprecher":          gastFrage.boxen,
	"POST /napi/hoeren/musik/lautsprecher":         gastFrage.musikSpielen,
	"POST /napi/hoeren/musik/lautsprecher/steuern": gastFrage.musikSteuern,
}

type gastFrageKey struct{}

// gastNapi answers /gast/<token>/napi/…: at home only, only a guest who is in.
func gastNapi(cfg StartConfig, d *gastDrossel) func(w http.ResponseWriter, r *http.Request, token string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", napi.NoSuchPath)
	for muster, f := range gastWege {
		mux.HandleFunc(muster, func(w http.ResponseWriter, r *http.Request) {
			g := r.Context().Value(gastFrageKey{}).(gastFrage)
			switch err := f(g, w, r); {
			case err == nil:
			case errors.Is(err, errNichtGast):
				napi.Fehler(w, http.StatusNotFound, g.sp.T("gast.nicht"))
			default:
				napi.MusikFehler(w, r, err)
			}
		})
	}
	return func(w http.ResponseWriter, r *http.Request, token string) {
		sp := texte.Von(r)
		if !d.darf("i "+anschluss(clientIP(r)), gastNapiPro, gastNapiTakt) {
			w.Header().Set("Retry-After", "10")
			napi.Fehler(w, http.StatusTooManyRequests, sp.T("gast.zu-viele"))
			return
		}
		if gastZu(r) {
			napi.Fehler(w, http.StatusForbidden, sp.T("gast.wlan"))
			return
		}
		if cfg.HA == nil || cfg.Gaeste == nil {
			napi.NoSuchPath(w, r)
			return
		}
		e, p, err := gastHier(cfg.Gaeste, r, token)
		if err != nil { // no name, no yes yet, thrown out, over: the app asks the page why
			napi.Fehler(w, http.StatusUnauthorized, sp.T("gast.raus"))
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if herkunft(r) == andere {
				napi.Fehler(w, http.StatusForbidden, sp.T("gast.nicht"))
				return
			}
			if r.Method != http.MethodPut { // a file of theirs, as big as their folder takes
				r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
			}
		}
		r2 := r.Clone(context.WithValue(daheim.NachAdresse(r), gastFrageKey{}, gastFrage{cfg, d, e, p, sp})) // at home only, and only what the invitation names
		r2.URL.Path, r2.URL.RawPath = "/"+strings.TrimPrefix(r.URL.Path, gastPfad(r, token)+"/"), ""
		mux.ServeHTTP(w, r2)
	}
}

// kann names what the invitation has: no module, no share target, no gear;
// „Hören“ and its rows only with music and a speaker for it.
func (g gastFrage) kann(w http.ResponseWriter, r *http.Request) error {
	k := (&modul.Liste{}).Kann(modul.Wuensche{})
	k.Module, k.AppVersion = []modul.KannEins{}, g.cfg.AppVersion.Neueste()
	reihe := func(id, icon, ort string, wort texte.ID) {
		k.Bereiche = append(k.Bereiche, modul.BereichJSON{ID: id, Name: g.sp.T(wort), Icon: icon, Ort: ort})
	}
	reg, _ := g.cfg.HA.CachedRegistry(r.Context())
	if boxen, ss := g.cfg.GastMusik.auswahl(r.Context(), reg, g.e); len(boxen) > 0 || g.e.Fern != nil && !g.e.Musik.Leer() { // a friend hears on their own phone
		reihe("hoeren", "hoeren", "kachel", "bereich.hoeren")
		if g.e.Musik.Lieder() {
			reihe("musik", "musik", "hoeren", "modul.musik")
		}
		if g.e.Musik.Podcasts {
			reihe("podcasts", "podcasts", "hoeren", "gast.podcasts")
		}
		if len(ss) > 0 {
			reihe("radio", "podcasts", "hoeren", "gast.musik.radio")
		}
	}
	if f := g.e.Fern; f != nil {
		if f.Fotos && g.cfg.Immich != nil {
			reihe("fotos", "fotos", "kachel", "gast.fotos")
		}
		if f.Ordner && g.cfg.Freunde != nil {
			reihe("dateien", "netzlaufwerk", "kachel", "gast.ordner")
		}
	}
	napi.SagKann(w, r, k)
	return nil
}

// --- the things ------------------------------------------------------------

// dinge are the invitation's things by room (gastDinge), as Homes shows them.
func (g gastFrage) dinge(r *http.Request) ([]gastRaumDinge, ha.Registry, bool) {
	states, err := g.cfg.HA.States(r.Context())
	reg, ok := g.cfg.HA.CachedRegistry(r.Context())
	if err != nil || !ok {
		return nil, reg, false
	}
	return gastDinge(g.cfg.allAsSeen(states), reg, g.e), reg, true
}

// favoriten are the guest's own (gast.Buch.Favoriten), until they changed any what the inviter
// pinned, in their order, cut to the invitation; without any of it the invitation's things as they are listed.
func (g gastFrage) favoriten(w http.ResponseWriter, r *http.Request) error {
	raeume, reg, ok := g.dinge(r)
	if !ok {
		napi.Refuse(w, http.StatusBadGateway, "ha_unavailable")
		return nil
	}
	gewaehlt, err := g.vorn(raeume, reg)
	if err != nil {
		return err
	}
	napi.Sag(w, map[string]any{"ok": true, "favorites": g.karten(gewaehlt, reg)})
	return nil
}

// vorn are the things on the guest's start.
func (g gastFrage) vorn(raeume []gastRaumDinge, reg ha.Registry) ([]ha.State, error) {
	var alle, gewaehlt []ha.State
	for _, d := range raeume {
		alle = append(alle, d.dinge...)
	}
	ids, eigen, err := g.cfg.Gaeste.Favoriten(g.p.ID)
	if err != nil {
		return nil, err
	}
	if !eigen && g.cfg.Favorites != nil {
		ids, err = g.cfg.Favorites.For(g.e.Von)
		logErrs("gast", map[string]error{"favorites": err})
	}
	for _, id := range ids {
		i := slices.IndexFunc(alle, func(s ha.State) bool {
			return s.EntityID == id || reg.Twins[id] != "" && reg.Twins[id] == reg.Twins[s.EntityID] && strings.HasPrefix(id, "media_player.") && strings.HasPrefix(s.EntityID, "media_player.")
		})
		if i >= 0 && !slices.ContainsFunc(gewaehlt, func(s ha.State) bool { return s.EntityID == alle[i].EntityID }) {
			gewaehlt = append(gewaehlt, alle[i])
		}
	}
	if len(gewaehlt) == 0 && !eigen {
		gewaehlt = alle
	}
	return gewaehlt, nil
}

// stern puts a thing of the invitation on the guest's own start or takes it off, as the family's
// POST /napi/geraete does for them; „alle aus“ is not the guest's.
func (g gastFrage) stern(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Tun      string `json:"tun"`
		EntityID string `json:"entity_id"`
		An       bool   `json:"an"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		napi.Refuse(w, http.StatusBadRequest, "bad_json")
		return nil
	}
	if in.Tun != "stern" {
		return errNichtGast
	}
	if !g.takt(w, "f "+g.p.ID, gastSchaltPro) {
		return nil
	}
	raeume, reg, ok := g.dinge(r)
	if !ok {
		napi.Refuse(w, http.StatusBadGateway, "ha_unavailable")
		return nil
	}
	if !slices.ContainsFunc(raeume, func(d gastRaumDinge) bool {
		return slices.ContainsFunc(d.dinge, func(s ha.State) bool { return s.EntityID == in.EntityID })
	}) {
		return errNichtGast
	}
	da, err := g.vorn(raeume, reg)
	if err != nil {
		return err
	}
	switch err := g.cfg.Gaeste.FavoritSetzen(g.e.ID, g.p.ID, in.EntityID, in.An, kennungen(da)); {
	case errors.Is(err, favoriten.ErrFull):
		napi.Refuse(w, http.StatusConflict, "favorites_full")
	case errors.Is(err, gast.ErrWeg):
		return errNichtGast
	case err != nil:
		protokoll.Printf("homes: gast %s: pinning: %v", protokoll.Wort(g.e.ID), err)
		napi.Refuse(w, http.StatusInternalServerError, "favorites_unreadable")
	default:
		napi.Sag(w, map[string]any{"ok": true})
	}
	return nil
}

func kennungen(ss []ha.State) []string {
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		out = append(out, s.EntityID)
	}
	return out
}

func (g gastFrage) karten(dinge []ha.State, reg ha.Registry) []map[string]any {
	out := []map[string]any{}
	for _, s := range dinge {
		if c := napi.GastKarte(s, g.sp, reg.TempUnit, true); c != nil {
			out = append(out, c)
		}
	}
	return out
}

func (g gastFrage) stand(w http.ResponseWriter, r *http.Request) error {
	raeume, reg, ok := g.dinge(r)
	if !ok {
		napi.Refuse(w, http.StatusBadGateway, "ha_unavailable")
		return nil
	}
	for _, d := range raeume {
		for _, s := range d.dinge {
			if s.EntityID == r.URL.Query().Get("entity_id") {
				if ks := g.karten([]ha.State{s}, reg); len(ks) == 1 {
					napi.Sag(w, map[string]any{"ok": true, "card": ks[0]})
					return nil
				}
			}
		}
	}
	napi.Refuse(w, http.StatusNotFound, "unknown_entity")
	return nil
}

// geraete: every thing of the invitation by room; „alle aus“ is not the guest's.
func (g gastFrage) geraete(w http.ResponseWriter, r *http.Request) error {
	raeume, reg, ok := g.dinge(r)
	if !ok {
		napi.Refuse(w, http.StatusBadGateway, "ha_unavailable")
		return nil
	}
	da, err := g.vorn(raeume, reg)
	if err != nil {
		return err
	}
	stern, out := kennungen(da), []map[string]any{}
	for _, d := range raeume {
		if ks := g.karten(d.dinge, reg); len(ks) > 0 {
			for _, k := range ks {
				id, _ := k["entity_id"].(string)
				k["stern"] = slices.Contains(stern, id)
			}
			out = append(out, map[string]any{"room": roomTitle(d.raum), "cards": ks})
		}
	}
	napi.Sag(w, map[string]any{"ok": true, "lichter": 0, "raeume": out})
	return nil
}

// schalten is a tap, a level or a colour: gastTun's rule, never with a confirmation. What
// is not the guest's is a 404: a 403 would have the app ask „wirklich?“.
func (g gastFrage) schalten(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		EntityID string         `json:"entity_id"`
		Service  string         `json:"service"`
		Data     map[string]any `json:"data"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		napi.Refuse(w, http.StatusBadRequest, "bad_json")
		return nil
	}
	if !g.takt(w, "e "+g.e.ID, gastSchaltPro) {
		return nil
	}
	if !gast.Daten(in.Service, in.Data) {
		napi.Refuse(w, http.StatusNotFound, g.sp.T("gast.nicht"))
		return nil
	}
	if d, dienst, _ := strings.Cut(in.Service, "."); dienst == "toggle" && (d == "light" || d == "switch") && ha.EntityRE.MatchString(in.EntityID) {
		s, err := g.cfg.HA.State(r.Context(), in.EntityID)
		if err != nil {
			napi.Refuse(w, http.StatusBadGateway, "ha_unavailable")
			return nil
		}
		in.Service = d + map[bool]string{true: ".turn_off", false: ".turn_on"}[s.State == "on"]
	}
	code, was := gastTun(r, g.cfg, g.e, g.p, in.EntityID, in.Service, in.Data)
	if was != "" {
		if code == http.StatusForbidden {
			code = http.StatusNotFound
		}
		napi.Refuse(w, code, g.sp.T(was))
		return nil
	}
	napi.Sag(w, map[string]any{"ok": true})
	return nil
}

// takt: not too much at once from one invitation; false: said so.
func (g gastFrage) takt(w http.ResponseWriter, wer string, pro float64) bool {
	if g.d.darf(wer, pro, gastSchaltTakt) {
		return true
	}
	w.Header().Set("Retry-After", "10")
	napi.Fehler(w, http.StatusTooManyRequests, g.sp.T("gast.zu-viele"))
	return false
}

// --- the music -------------------------------------------------------------

func (g gastFrage) radio(w http.ResponseWriter, r *http.Request) error {
	ss := []radio.Sender{}
	if g.cfg.GastMusik != nil && g.e.Musik.Radio {
		ss = append(ss, g.cfg.GastMusik.sender(r.Context())...)
	}
	napi.Sag(w, map[string]any{"sender": ss})
	return nil
}

// ueber is who a band is and what a station plays, where the guest was given music at all.
func (g gastFrage) ueber(w http.ResponseWriter, r *http.Request) error {
	m := g.cfg.GastMusik
	if m == nil || m.Ueber == nil || !(g.e.Musik.Radio || g.e.Musik.Alles || len(g.e.Musik.Listen) > 0) {
		return errNichtGast
	}
	return napi.SagUeber(w, r, m.Ueber, m.Radio)
}

// podcasts are the inviter's subscriptions as they are now: which, never how
// far anybody heard. The app reads the feeds itself, as for the family.
func (g gastFrage) podcasts(w http.ResponseWriter, _ *http.Request) error {
	if !g.e.Musik.Podcasts {
		return errNichtGast
	}
	napi.SagPodcasts(w, g.cfg.GastMusik.podcasts(g.e.Von))
	return nil
}

// adresse says as what the guest may have url played: a station of the
// house or an episode of the inviter's podcasts.
func (g gastFrage) adresse(r *http.Request, url string) (tun string, err error) {
	m := g.cfg.GastMusik
	if g.e.Musik.Radio && slices.ContainsFunc(m.sender(r.Context()), func(s radio.Sender) bool { return s.URL == url }) {
		return gastSender, nil
	}
	if g.e.Musik.Podcasts && m.Pods != nil {
		switch da, err := m.Pods.HatFolge(r.Context(), g.e.Von, url); {
		case err != nil:
			return "", err
		case da:
			return gastFolge, nil
		}
	}
	return "", errNichtGast
}

func (g gastFrage) meineBoxen(r *http.Request) ([]player.Box, error) {
	if g.cfg.GastMusik == nil || g.e.Musik.Leer() {
		return nil, nil
	}
	reg, _ := g.cfg.HA.CachedRegistry(r.Context())
	bs, err := g.cfg.GastMusik.boxen(r.Context(), reg, g.e)
	if err != nil {
		return nil, napi.AusHaus(err)
	}
	return bs, nil
}

func (g gastFrage) boxen(w http.ResponseWriter, r *http.Request) error {
	bs, err := g.meineBoxen(r)
	if err == nil {
		napi.SagBoxen(w, bs)
	}
	return err
}

// hatBox: may the guest play on box, as the invitation is now?
func (g gastFrage) hatBox(r *http.Request, box string) error {
	bs, err := g.meineBoxen(r)
	if err == nil && !slices.ContainsFunc(bs, func(b player.Box) bool { return b.ID == box }) {
		return errNichtGast
	}
	return err
}

func (g gastFrage) musik(w http.ResponseWriter, r *http.Request) error {
	c, err := g.cfg.GastMusik.musik(r.Context(), g.e)
	if err != nil {
		return err
	}
	if g.e.Musik.Lieder() && len(c.alles.Lieder) == 0 {
		return sammlung.ErrLiest
	}
	eigene, err := g.eigene(c)
	if err != nil {
		return err
	}
	c.alles.Playlists = append(slices.Clone(c.alles.Playlists), eigene...) // c is kept: not its own list
	return napi.SagSammlung(w, r, c.alles)
}

// hatLied: is each a song the invitation lets hear?
func (g gastFrage) hatLied(r *http.Request, ids ...string) error {
	c, err := g.cfg.GastMusik.musik(r.Context(), g.e)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if !c.lieder[id] {
			return errNichtGast
		}
	}
	return nil
}

func (g gastFrage) bild(w http.ResponseWriter, r *http.Request) error {
	gastBild(w, r, g.cfg, g.e, r.PathValue("id"))
	return nil
}

// lied is a song's sound for the guest's own phone (owner 2026-12-26).
func (g gastFrage) lied(w http.ResponseWriter, r *http.Request) error {
	if err := g.hatLied(r, r.PathValue("id")); err != nil {
		return err
	}
	if g.cfg.GastMusik.Ton == nil {
		return errNichtGast
	}
	res, err := g.cfg.GastMusik.Ton(r.Context(), r.PathValue("id"), r.URL.Query().Get("klein") != "", r.Header.Get("Range"))
	if err == nil {
		napi.SagTon(w, res)
	}
	return err
}

func (g gastFrage) welle(w http.ResponseWriter, r *http.Request) error {
	if err := g.hatLied(r, r.PathValue("id")); err != nil {
		return err
	}
	if g.cfg.GastMusik.Welle == nil {
		return errNichtGast
	}
	b, err := g.cfg.GastMusik.Welle(r.Context(), r.PathValue("id"))
	if err == nil {
		napi.SagWelle(w, b)
	}
	return err
}

func (g gastFrage) text(w http.ResponseWriter, r *http.Request) error {
	if err := g.hatLied(r, r.PathValue("id")); err != nil {
		return err
	}
	if g.cfg.GastMusik.Text == nil {
		return errNichtGast
	}
	zs, err := g.cfg.GastMusik.Text(r.Context(), r.PathValue("id"))
	if err == nil {
		napi.Sag(w, map[string]any{"zeilen": zs})
	}
	return err
}

// gastAuftrag is a body of the speakers' paths.
type gastAuftrag struct {
	EntityID string   `json:"entity_id"`
	URL      string   `json:"url"`
	Lieder   []string `json:"lieder"`
	Sekunden float64  `json:"sekunden"`
	Was      string   `json:"was"`
	Wert     float64  `json:"wert"`
	player.Worte
}

// auftrag reads one for a speaker of the guest's; nil without an error: said.
func (g gastFrage) auftrag(w http.ResponseWriter, r *http.Request, startet bool) (*gastAuftrag, error) {
	var in gastAuftrag
	if json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in) != nil {
		return nil, errNichtGast
	}
	if startet && !g.takt(w, "e "+g.e.ID, gastSchaltPro) {
		return nil, nil
	}
	return &in, g.hatBox(r, in.EntityID)
}

// spielt is after a start: noted by the invitation, never what.
func (g gastFrage) spielt(box, kontext string, l gastLauf) {
	g.cfg.GastMusik.merken(box, l)
	protokoll.Printf("homes: gast %s (%q) played %s on %s", protokoll.Wort(g.e.ID), g.e.Name, protokoll.Wort(l.tun), box)
	g.cfg.Witness.Saw("gast-"+g.e.ID, "music_assistant.play_media", box, kontext)
	if err := g.cfg.Gaeste.Benutzt(g.e.ID, g.p.ID); err != nil {
		protokoll.Printf("homes: gast %s: counting the music: %v", protokoll.Wort(g.e.ID), err)
	}
}

func (g gastFrage) adresseSpielen(w http.ResponseWriter, r *http.Request) error {
	in, err := g.auftrag(w, r, true)
	if in == nil || err != nil {
		return err
	}
	tun, err := g.adresse(r, in.URL)
	if errors.Is(err, errNichtGast) {
		return err
	}
	if err != nil {
		napi.Fehler(w, http.StatusBadGateway, g.sp.T("hoeren.box-weg"))
		return nil
	}
	if tun == gastSender {
		in.Sekunden = 0
	}
	sprung, kontext, err := g.cfg.GastMusik.Boxen.Spielen(r.Context(), in.EntityID, in.URL, in.Sekunden, in.Worte)
	if err != nil {
		return napi.AusHaus(err)
	}
	g.spielt(in.EntityID, kontext, gastLauf{einladung: g.e.ID, tun: tun, wert: in.URL})
	napi.Sag(w, map[string]any{"sprung": sprung})
	return nil
}

func (g gastFrage) musikSpielen(w http.ResponseWriter, r *http.Request) error {
	in, err := g.auftrag(w, r, true)
	if in == nil || err != nil {
		return err
	}
	in.Lieder = in.Lieder[:min(len(in.Lieder), gastLieder)]
	if err := g.hatLied(r, in.Lieder...); err != nil || len(in.Lieder) == 0 {
		return cmp.Or(err, errNichtGast)
	}
	m := g.cfg.GastMusik
	d, kontext, err := m.Boxen.MusikSpielen(r.Context(), in.EntityID, in.Lieder, in.Sekunden)
	if err != nil {
		return napi.AusHaus(err)
	}
	g.spielt(in.EntityID, kontext, gastLauf{einladung: g.e.ID, tun: gastListe, lieder: m.Lieder(r.Context(), in.Lieder)})
	napi.Sag(w, d)
	return nil
}

// adresseSteuern and musikSteuern steer what this invitation started; anything
// else on that speaker is said as nothing („da“ false).
func (g gastFrage) adresseSteuern(w http.ResponseWriter, r *http.Request) error {
	return g.steuern(w, r, func(l gastLauf, in *gastAuftrag) bool { return l.tun != gastListe && l.wert == in.URL })
}

// adresseHolen: the station or episode goes on on the phone; the speaker stops when it is
// this invitation's, and is otherwise left alone.
func (g gastFrage) adresseHolen(w http.ResponseWriter, r *http.Request) error {
	in, err := g.auftrag(w, r, false)
	if in == nil || err != nil {
		return err
	}
	out := map[string]any{"ok": true}
	if l, meins := g.cfg.GastMusik.lauf(g.e, in.EntityID); meins && l.tun != gastListe && l.wert == in.URL {
		sekunden, da, kontext, err := g.cfg.GastMusik.Boxen.Holen(r.Context(), in.EntityID, in.URL)
		if err != nil {
			return napi.AusHaus(err)
		}
		if kontext != "" {
			g.cfg.Witness.Saw("gast-"+g.e.ID, "media_player.media_stop", in.EntityID, kontext)
		}
		if da && l.tun == gastFolge {
			out["sekunden"] = sekunden
		}
	}
	napi.Sag(w, out)
	return nil
}

func (g gastFrage) musikSteuern(w http.ResponseWriter, r *http.Request) error {
	return g.steuern(w, r, func(l gastLauf, _ *gastAuftrag) bool { return l.tun == gastListe })
}

func (g gastFrage) steuern(w http.ResponseWriter, r *http.Request, das func(gastLauf, *gastAuftrag) bool) error {
	in, err := g.auftrag(w, r, false)
	if in == nil || err != nil {
		return err
	}
	l, meins := g.cfg.GastMusik.lauf(g.e, in.EntityID)
	if !meins || !das(l, in) {
		napi.Sag(w, player.MusikDort{})
		return nil
	}
	d, _, kontext, err := g.cfg.GastMusik.tun(r.Context(), l, in.EntityID, in.Was, in.Wert)
	if err != nil {
		return napi.AusHaus(err)
	}
	if !d.Da {
		d = player.MusikDort{}
	}
	if kontext != "" {
		g.cfg.Witness.Saw("gast-"+g.e.ID, "media_player."+in.Was, in.EntityID, kontext)
	}
	napi.Sag(w, d)
	return nil
}
