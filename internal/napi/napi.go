// Package napi is the API the Homes app's widgets speak (mdopp/homes-android,
// its data/*.kt parsers; laib ADR 0022): whether all is well on the box
// (app.BoxPrefix/home, from Laib), the house paths and the event stream from Home
// Assistant (home.go, live.go, addable.go), the phone as a trigger
// (ausloeser.go, ADR 0004), the capture upload (upload.go), the phone's
// message backups (sicherung.go), the phone's contacts mirrored
// (kontakte.go), the household's shared contacts and calendars for the
// phone's Homes account (gemeinsam.go), its positions passed on to Reitti (standort.go), a link shared
// to the app kept as a note (merken.go) and the assistant's name. Every other /napi path is a JSON 404 (noSuchPath).
package napi

import (
	"cmp"
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/appversion"
	"github.com/mdopp/homes/internal/bote"
	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/energie"
	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/gesehen"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/messen"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/musik"
	"github.com/mdopp/homes/internal/notify"
	"github.com/mdopp/homes/internal/papierkorb"
	"github.com/mdopp/homes/internal/party"
	"github.com/mdopp/homes/internal/platte"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/radio"
	"github.com/mdopp/homes/internal/reitti"
	"github.com/mdopp/homes/internal/samba"
	"github.com/mdopp/homes/internal/sammlung"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/tagaktion"
	"github.com/mdopp/homes/internal/teilen"
	"github.com/mdopp/homes/internal/telefon"
	"github.com/mdopp/homes/internal/ueber"
	"github.com/mdopp/homes/internal/usage"
	"github.com/mdopp/homes/internal/warten"
)

// Validator says whether a bearer is a paired device.
type Validator func(ctx context.Context, bearer string) bool

// Config wires the handler.
type Config struct {
	Laib     *laib.Client // the homes hand: the box's status for /napi/box/home, wishes for /napi/kann
	Validate Validator
	Whoami   func(bearer string) (string, bool) // the paired devices: uid behind a bearer
	Witness  *schalter.Witness                  // who switched what (haus#89); nil: the log only
	// Tags: what an NFC tag does (ADR 0004 §4, §8): the scanner's actions,
	// a tag's automations and the wishes waiting for an admin; nil: every
	// tag reports to HA, nothing else
	Tags *tagaktion.Dienst
	// Telefone: each reporting phone a device in HA's mobile_app (ADR 0004
	// §7), Geraet the phone behind a bearer; nil: tags as the raw
	// tag_scanned, the charger as homes_laden only
	Telefone *telefon.Telefone
	Geraet   func(bearer string) (telefon.Geraet, bool)
	// Samba: the network drive (HOMES_SAMBA_DIR) and its address for a phone
	// (HOMES_SAMBA_HOST), which gets an account of its own (laufwerk.go); nil: no route
	Samba     *samba.Dir
	SambaHost string
	HA        *ha.Client    // Home Assistant for the house paths and the event stream (home.go, live.go); nil = 404
	Ping      time.Duration // the event stream's keepalive; 0 = 90s
	// SensorEvery: a sensor's card_state at most this often; 0 = 10s
	SensorEvery time.Duration
	Energy      energie.Map // the energy entities (energy.go); empty = by friendly name
	// OhneEnergie: energie is switched off (ADR 0001 H6) while HA stays for
	// the house paths: /napi/portal/energy is 404
	OhneEnergie bool
	// Favorites: each person's ☆ things, the app's start screen first
	// (/napi/portal/favorites); nil = an empty list
	Favorites *favoriten.Store
	// Now is the clock for today's energy (tests); nil = time.Now
	Now func() time.Time
	// Haushalt: the household's backends, for kontakte, gemeinsam and merken
	Haushalt haushalt.Config
	// UploadDir: where /napi/upload stores (upload.go), the share's Paperless
	// consume folder; "" = 404
	UploadDir      string
	DiscogsZurueck string           // Homes' page Discogs sends a person back to
	MusicInbox     string           // where POST /napi/musik stores (internal/musik), beets' inbox; "" = 404
	Gesehen        *gesehen.Service // what each person watched and heard; nil = 404
	// Sicherung: the message archives' inbox (sicherung.go, HOMES_ARCHIV_DIR,
	// haus#207); nil = every /napi/sicherung path answers 503 in words
	Sicherung *Sicherung
	// Reitti: the household's timeline, where /napi/standort passes the
	// app's points on with the person's token (standort.go, HOMES_REITTI_URL);
	// nil = /napi/standort answers 503 in words
	Reitti *reitti.Reitti
	// Konto: the household's shared contacts and calendars for the phone's
	// Homes account (gemeinsam.go, haus#218) and the live stream's frames
	// when they change; the Radicale account Haushalt's Calendar is on, its
	// own field so the account stays with the calendar off (ADR 0001 H5);
	// nil = /napi/gemeinsam answers 503 in words
	Konto *caldav.Client
	// Papierkorb: where a phone's delete in the Homes account goes, for
	// 30 days (haus#174); nil = such a delete answers 503 in words
	Papierkorb *papierkorb.Korb
	Antworten  *kontaktantwort.Store // Kontakt prüfen lassen: the phone's accepted corrections (owner 2026-11-07); nil: none
	KontaktURL string                // its public page (HOMES_KONTAKT_URL), the links /napi/kontakte/fragen makes; "": 503
	Teilen     *teilen.Store         // Kontakt austauschen's sessions, in memory, shared with the public page (owner 2026-11-28); nil: no route
	// SharedEvery: how often the live stream looks whether the household's
	// shared contacts and calendars changed (haus#223); 0 = 30 s
	SharedEvery time.Duration
	// Usage counts each paired phone's request by path (haus#50): which
	// widgets refresh how often, never which phone; nil counts nothing
	Usage *usage.Counter
	// Module: the box's areas (ADR 0001), GET /napi/kann; nil = 404
	Module *modul.Liste
	// Einrichtung: each person's setup tasks (einrichtung.go); nil = 404
	Einrichtung *einrichten.Quellen
	Eigen       func(uid string, k *modul.Kann) // what /napi/kann adds for the device's person: Dein Archiv, the Dokumente-Adresse
	// Brett: the Auftragsbrett's door in the bote pod (HOMES_BRETT_URL,
	// HOMES_BRETT_KEY; laib ADR 0038 §4); nil: no /napi/auftraege
	Brett *brett.Client
	// Wartet: where Homes reads what waits for a person (internal/warten),
	// the one count of /napi/jetzt and /napi/wartet; nil: nothing waits
	Wartet *warten.Quellen
	// FuerDich: „Für dich“ as the app's screen, the page's parts and buttons
	// (pages.FuerDichApp); nil: 404, the app opens the page
	FuerDich personHandler
	// Gaeste: „Einladen“ as the app's screen, admins only (pages.GaesteApp);
	// nil: 404, and no „gaeste“ in /napi/kann
	Gaeste personHandler
	// Anzeigen: the household's displays, admins only (pages.AnzeigenApp); nil: 404, and no „anzeigen“ in /napi/kann
	Anzeigen personHandler
	// Mitbewohner: who lives here and ending an access, admins only (pages.MitbewohnerApp); nil: 404, and no „mitbewohner“ in /napi/kann
	Kind        func(login string) bool // who is a child (ADR 0015): the app is offered only what is theirs; nil: nobody
	Mitbewohner personHandler
	// Zertifikate: the devices for the photos from anywhere, admins only (pages.ZertifikateApp, ADR 0013); nil: 404, and no „zertifikate“ in /napi/kann
	Zertifikate personHandler
	// HomesSetup: the page for new devices is on (ADR 0016); an admin's app gets its row
	HomesSetup bool
	// Notizen, Dokumente, Energie and Kontakte as the app's screens (pages.NotizenApp,
	// DokumenteApp, EnergieApp, KontakteApp); nil: no such path, the app opens the page
	Notizen, Dokumente, Energie, Kontakte personHandler
	// Listen: Einkauf's lists made and deleted; Wunsch: one music wish (pages.ListenApp, WunschApp)
	Listen, Wunsch personHandler
	// Seite is every page that asks something (pages.SeiteApp): names, groups, faces, Familie, scans
	Seite personHandler
	// Mix is „Musik für dich“ with „Was magst du?“, MixBild a band's picture (pages.MixApp)
	Mix, MixBild personHandler
	// Raeume: the page Geräte's rooms (pages.RaeumeApp); nil: 404, the app opens the page
	Raeume Aufteilung
	// Katalog: llama's models a card may work on (HOMES_LLM_URL's /models,
	// laib ADR 0038 amendment 2026-12-05); nil: a card can go to Claude only.
	Katalog *judge.Katalog
	// Hausmodell: the household model behind the proxy (HOMES_LLM_URL,
	// _MODEL, _KEY), which talks a card through in Besprechung (laib ADR
	// 0038, amendment 2026-12-05); nil: it says on the card that it cannot.
	Hausmodell *judge.Client
	// OhneAuftraege: the Aufträge are switched off (ADR 0001, laib ADR 0038):
	// no /napi/auftraege, no „auftraege“ in an admin's /napi/kann
	OhneAuftraege bool
	AppVersion    *appversion.Quelle // the app's newest release, /napi/kann's app_version; nil: not said
	AppsURL       string             // Laib's list of the box's pages (HOMES_APPS_URL, laib Ablauf L-164), /napi/kann's apps_url; "": no area „apps“
	// LaibURL: Laib's page (LAIB_PUBLIC_URL), where an Inbox entry is
	// decided: the „Zur Entscheidung“ of a card that talks one through
	LaibURL string
	// STT: Home Assistant's speech-to-text, the Aufträge' dictation; no provider, none
	STT ha.STT
	// Bote: the assistant behind the app's Sprechen tile (HOMES_BOTE_URL,
	// _KEY), as the web's Sprechen field; nil: no /napi/sprechen
	Bote *bote.Client
	// Notify: bote-notify, which tells a person the answer of a long Sprechen
	// turn they left (laib ADR 0022 §3); nil: it waits in the app
	Notify *notify.Client
	// Hoeren: where each person stopped listening, and the audiobooks (hoeren.go);
	// nil, or no Haushalt.Podcasts: no /napi/hoeren
	Hoeren *player.Service
	// Ueber: who a band, an author or a station is; nil, nobody is asked.
	Ueber *ueber.Service
	// Radio: the house's stations beside it; nil, none.
	Radio *radio.Service
	// Boxen are the house's speakers (Lautsprecher), one for the household
	// and its guests: it knows what was started where; nil: made here
	Boxen *player.Lautsprecher
	// Mit keeps a person's place while one of Boxen plays for them, for the
	// app and the displays; nil: nobody's is kept
	Mit *player.Mitschrift
	// Sammlung: the household's music in the app's player (musik_spieler.go); nil: no /napi/hoeren/musik
	Sammlung *sammlung.Service
	// Party: the door that opens Music Assistant's party for guests (party.go); nil: no /napi/hoeren/party
	Party *party.Client
	// Messen: what Laib's hands asked a phone to measure (ADR 0006), its
	// messung frame on the stream; nil = no /napi/messen
	Messen *messen.Store
	// Unterwegs: the phones that act from outside with their owner's finger
	// (unterwegs.go); nil: none does
	Unterwegs *Unterwegs
}

// refreshed is the event a /napi request counts as: its pattern's path,
// the wildcards left out ("GET /napi/ausloeser/tag/{tag}/neu" is
// napi.ausloeser.tag.neu), so no entity or name rides along.
func refreshed(pattern string) string {
	_, path, _ := strings.Cut(pattern, " ")
	var parts []string
	for _, p := range strings.Split(strings.TrimPrefix(path, "/napi/"), "/") {
		if p != "" && !strings.HasPrefix(p, "{") {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "napi." + strings.Join(parts, ".")
}

// Handler serves /napi/*: every route of Routen behind the paired device's
// bearer, mounted here and nowhere else.
func Handler(c Config) http.Handler {
	mux := http.NewServeMux()
	for _, r := range Routen(c) {
		mux.HandleFunc(r.Muster, c.nurGeraet(r.Handler))
	}
	return mux
}

// nurGeraet lets a paired device through and counts and times its request.
func (c Config) nurGeraet(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bearer, ok := bearerOf(r)
		if !ok || c.Validate == nil || !c.Validate(r.Context(), bearer) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		if r.Pattern != "/napi/" { // a path Homes does not serve is no widget's
			c.Usage.Count(refreshed(r.Pattern))
		}
		r = r.WithContext(daheim.NachAdresse(r)) // a token alone switches the house only from home (ADR 0009)
		if !daheim.Zuhause(r) {
			d := &draussen{ResponseWriter: w}
			if c.Unterwegs != nil { // a phone with keys signs what it does outside (ADR 0009 §8)
				r, d.aufgabe = c.Unterwegs.pruefen(r, bearer)
			}
			d.r = r
			defer d.schluss()
			w = d
		}
		start := time.Now()
		next.ServeHTTP(w, r)
		langsam(r.Pattern, time.Since(start))
	}
}

// Routen is every /napi route: the core's, then each module's (Gruppen).
func Routen(c Config) []modul.Route {
	var rs []modul.Route
	add := func(muster string, h http.HandlerFunc) {
		rs = append(rs, modul.Route{Muster: muster, Handler: h, Klasse: modul.Geraet})
	}
	add("GET /napi/assistent", Assistent)
	// whether all is well on the box, the app's start screen claim „Deinem
	// Zuhause geht es gut.“ (owner 2026-11-27): the one Box key the app reads
	add("GET "+app.BoxPrefix+"/home", func(w http.ResponseWriter, r *http.Request) {
		ready, rows, err := c.Laib.Status(r.Context())
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, map[string]any{"gut": laib.Gut(ready, rows)})
	})
	add("GET /napi/kann", c.kann)                 // what this box can do, for the app (ADR 0001 §2)
	add("POST /napi/kann/anfordern", c.anfordern) // a wish for what it cannot yet (§10)
	add("GET /napi/start", Start)                 // Start's sections in their one order (owner 2026-12-06)
	add("GET /napi/einrichtung", c.einrichtung)   // the person's modules and their setup tasks
	add("GET /napi/jetzt", jetzt{c}.get)          // what matters now, the app's live notification (owner 2026-12-07)
	add("GET /napi/fuer-dich", c.fuerDich)        // „Für dich“ as the app's screen (owner 2026-12-26)
	add("POST /napi/fuer-dich", c.fuerDich)       // a button of it
	add("GET /napi/gaeste", c.gaeste)             // guests' invitations, an admin's (homes ADR 0007 §8)
	add("GET /napi/zertifikate", c.zertifikate)   // the devices for the photos from anywhere, an admin's (ADR 0013)
	add("POST /napi/zertifikate", c.zertifikate)
	add("GET /napi/mitbewohner", c.mitbewohner)       // who lives here, an admin's
	add("POST /napi/mitbewohner", c.mitbewohner)      // asks Laib to end an access
	add("GET /napi/anzeigen", c.anzeigen)             // the displays, an admin's (homes#637)
	add("POST /napi/anzeigen", c.anzeigen)            // a code for a new one, its room, or away with it
	add("POST /napi/gaeste", c.gaeste)                // a new one, or a button of one
	add("GET /napi/wartet", c.wartet)                 // what waits for the person, the badge's items (owner 2026-12-11)
	add("POST /napi/einrichtung/apps", c.einrichtung) // the phone's installed apps tick theirs
	add("GET /napi/whoami", func(w http.ResponseWriter, r *http.Request) {
		uid, _ := c.uid(r)
		writeJSON(w, map[string]any{"uid": uid, "via": "homes"})
	})
	// the event stream is the core's (ADR 0001 H6): the house's frames with
	// Home Assistant, the account's gemeinsam frames with konto, pings always
	lv := newLive(c.HA, c.Ping, c.SensorEvery)
	if dav := c.Konto; dav != nil {
		lv.shared, lv.sharedEvery = dav.FamilyVersions, c.SharedEvery
	}
	if c.Wartet != nil {
		lv.wartet, lv.admin = c.Wartet.Kennung, c.Einrichtung.IstAdmin
	}
	if c.AppVersion != nil { // a newer app is there: every phone that listens asks what it is (owner 2026-12-27)
		c.AppVersion.Neu = func() { lv.out("version", nil, "") }
	}
	lv.whoami = c.Whoami    // a stream's person, for her korrektur and messung frames
	if c.Antworten != nil { // a correction of one's own contacts waiting for the phone: its frame (field bug 2026-11-29)
		c.Antworten.Beobachten(func(f kontaktantwort.Frage) {
			if f.WartetAufsHandy() {
				lv.korrekturOut(f.Wer, f.ID)
			}
		})
		c.Antworten.Rufen(lv.karteOut) // a contact's page opened: its card fresh from the phone (owner 2026-12-01)
	}
	if c.Messen != nil { // a request for the person's phone wakes the running app (ADR 0006 §5)
		c.Messen.Gemeldet = lv.messungOut
	}
	(&messenAPI{store: c.Messen, geraet: c.Geraet}).routes(add)
	c.Unterwegs.routes(add)
	add("GET /napi/portal/events", lv.events)
	if c.HA != nil { // what the stream watches, from Home Assistant
		add("POST /napi/portal/watch", lv.watch)
	}
	gs := Gruppen(c)
	for _, name := range slices.Sorted(maps.Keys(gs)) {
		rs = append(rs, gs[name]...)
	}
	add("/napi/", noSuchPath) // every other path, passed on to nobody; a device first, so a stranger cannot tell which backends are set
	return rs
}

// gruppen are the modules' /napi routes as they are built, by module name.
type gruppen map[string][]modul.Route

func (gs gruppen) add(name, muster string, h http.HandlerFunc) {
	gs[name] = append(gs[name], modul.Route{Muster: muster, Handler: h, Klasse: modul.Geraet})
}

// Gruppen are each module's /napi routes (ADR 0001 §1, homes#243), by
// module name; Handler puts them behind the paired device's bearer. Each
// is what its module serves with its backend set and, where a released
// app relies on it (§4), the answer without one: sicherung, standort,
// konto and kontakte answer 503 in words. HOMES_MODULE_AUS unsets an off
// module's backend, so its group is a box's without it.
func Gruppen(c Config) map[string][]modul.Route {
	gs := gruppen{}
	if c.HA != nil { // the house paths (geraete) and the energy picture (energie, unless it is off)
		h := &homeAPI{ha: c.HA, sources: c.Energy, witness: c.Witness, whoami: c.Whoami, favs: c.Favorites, loc: c.Haushalt.Loc, now: c.Now, teilen: c.Raeume}
		h.routes(gs)
		tags := c.Tags
		if tags == nil {
			tags = &tagaktion.Dienst{HA: c.HA}
		}
		(&ausloeser{ha: c.HA, uid: c.uid, tag: tags, admin: c.Einrichtung.IstAdmin, tel: c.Telefone, geraet: c.Geraet}).routes(gs) // the phone as a trigger (ADR 0004)
		if !c.OhneEnergie {
			gs.add("energie", "GET /napi/portal/energy", h.energy)
		}
	}
	if c.UploadDir != "" { // the camera capture into the consume folder
		newUploads(c.UploadDir).routes(gs, c.uid)
	}
	if c.Samba != nil && c.SambaHost != "" && c.Geraet != nil { // the phone's own account on the network drive
		gs.add("netzlaufwerk", "POST /napi/netzlaufwerk", laufwerk{c.Samba, c.SambaHost, c.Geraet}.post)
	}
	if l := c.Haushalt.Einkauf; l != nil { // the app's own shopping list, also without a net (owner 2026-12-24)
		(&einkaufAPI{liste: l, rezepte: c.Haushalt.Notes != nil, whoami: c.Whoami, ha: c.HA, stt: c.STT, modell: c.Hausmodell}).routes(gs)
		if d := c.Haushalt.Notes; d != nil {
			gs.add("einkauf", "GET /napi/rezepte", rezepte(d))
		}
	}
	var wuensche *wuenscheAPI
	if w := c.Haushalt.Wuensche; w != nil && c.MusicInbox != "" { // the one wish list of Hören and Sehen (owner 2026-12-24)
		wuensche = &wuenscheAPI{musik: w, filme: c.Gesehen, whoami: c.Whoami}
		wuensche.routes(gs)
	}
	if c.MusicInbox != "" { // Teilen → Homes: songs and ZIPs into beets' inbox (haus#107), for the device's person
		ein := &musik.Eingang{Dir: c.MusicInbox, Laib: c.Laib, Korb: c.Papierkorb, Loc: c.Haushalt.Loc, Now: c.Now}
		(&musikAPI{ein: ein, wuensche: wuensche, netz: c.Samba != nil, whoami: c.Whoami, admin: c.Einrichtung.IstAdmin}).routes(gs) // and the page Musik (owner 2026-12-24)
	}
	if hh := c.Haushalt; hh.Wuensche != nil && hh.Wuensche.Regale != nil { // Platte erfassen and one's Discogs in the app (owner 2026-12-24)
		(&platteAPI{erfassen: platte.Erfassen{Modell: hh.Judge, Wuensche: hh.Wuensche}, regale: hh.Wuensche.Regale, zurueck: c.DiscogsZurueck, whoami: c.Whoami}).routes(gs)
	}
	if c.Gesehen != nil { // „Sehen“ in the app (owner 2026-12-24, -25)
		(&gesehenAPI{svc: c.Gesehen, liste: wuensche, loc: c.Haushalt.Loc, now: c.Now, whoami: c.Whoami}).routes(gs)
	}
	c.Sicherung.routes(gs, c.Whoami)                 // the phone's message backups (haus#207)
	gs.add("notizen", "POST /napi/merken", c.merken) // Share → Homes (haus#120)
	c.seiten(gs)
	// the phone's contacts, mirrored into the person's Handy-Kontakte (laib ADR 0029)
	gs.add("kontakte", "POST /napi/kontakte", (&kontakte{dav: c.Haushalt.Contacts, whoami: c.Whoami, busy: map[string]bool{}, stand: c.Antworten}).post)
	(&korrekturen{store: c.Antworten, dav: c.Haushalt.Contacts, whoami: c.Whoami}).routes(gs)                                                                               // what the person took of their contacts' answers, for the phone
	(&fragen{dav: c.Haushalt.Contacts, store: c.Antworten, basis: c.KontaktURL, land: c.Haushalt.PhoneCountry, whoami: c.Whoami, admin: c.Einrichtung.IstAdmin}).routes(gs) // a shared vCard asked (2026-11-28)
	(&teilenAPI{store: c.Teilen, antworten: c.Antworten, dav: c.Haushalt.Contacts, basis: c.KontaktURL, land: c.Haushalt.PhoneCountry, whoami: c.Whoami}).routes(gs)        // Kontakt austauschen (2026-11-28)
	// the household's shared contacts and calendars for the phone's Homes account (haus#218)
	(&gemeinsam{dav: c.Konto, korb: c.Papierkorb, whoami: c.Whoami, hh: c.Haushalt, now: c.Now}).routes(gs)
	// the phone's positions, passed on to the person's Reitti (owner 2026-11-02)
	(&standort{r: c.Reitti, whoami: c.Whoami}).routes(gs)
	if c.Bote != nil { // the app's Sprechen tile: heard, then one sentence to the Bote (owner 2026-12-06)
		(&sprechen{bote: c.Bote, whoami: c.Whoami, ha: c.HA, stt: c.STT, usage: c.Usage, notify: c.Notify}).routes(gs)
	}
	boxen := c.Boxen
	if boxen == nil {
		boxen = c.Lautsprecher()
	}
	if boxen != nil && (c.Hoeren != nil || c.Sammlung != nil) { // what plays in the house (owner 2026-12-28)
		laeuftAPI{boxen: boxen, musik: c.Sammlung, witness: c.Witness, whoami: c.Whoami}.routes(gs)
	}
	if pods := c.Haushalt.Podcasts; pods != nil && c.Hoeren != nil { // the app's player (owner 2026-12-24)
		hoerenAPI{stellen: c.Hoeren, pods: pods, boxen: boxen, mit: c.Mit, witness: c.Witness, whoami: c.Whoami, radio: c.Radio, ueber: c.Ueber}.routes(gs)
	}
	if c.Sammlung != nil { // the music in it (owner 2026-12-25)
		spielerAPI{musik: c.Sammlung, boxen: boxen, witness: c.Witness, whoami: c.Whoami}.routes(gs)
	}
	if c.Party != nil { // the party on the speakers, an administrator's (owner 2026-12-27)
		partyAPI{tuer: c.Party, whoami: c.Whoami, admin: c.Einrichtung.IstAdmin}.routes(gs)
	}
	if c.Brett != nil && !c.OhneAuftraege { // the Auftragsbrett's cards for the admins (laib ADR 0038 §4), through its door, not Laib
		a := &auftraege{brett: c.Brett, whoami: c.Whoami, admin: c.Einrichtung.IstAdmin, ha: c.HA, stt: c.STT, katalog: c.Katalog, haus: c.Hausmodell, laufend: &schreibt{},
			laib: c.Laib, loc: c.Haushalt.Loc, now: c.Now}
		a.routes(gs)
		go a.runden()      // a card filed on Signal is talked through and started without the app (laib#1567)
		if c.Laib != nil { // an Inbox entry talked through on a card (laib#1429): read with the homes hand, filed through the door
			(&inboxGespraech{a: a, laib: c.Laib, laibURL: c.LaibURL}).routes(gs)
		}
	}
	return gs
}

// seiten are the app's own screens (owner 2026-12-26), while their area is on;
// without its handler a 404, the app opens the page.
func (c Config) seiten(gs gruppen) {
	add := func(name string, da bool, h personHandler, verben ...string) {
		for _, v := range verben {
			if da {
				gs.add(cmp.Or(map[string]string{"listen": "einkauf", "wunsch": "musik", "seite": "kontakte"}[name], name), v+" /napi/"+name, func(w http.ResponseWriter, r *http.Request) { c.seite(w, r, h) })
			}
		}
	}
	add("notizen", c.Haushalt.Notes != nil, c.Notizen, "GET", "POST")
	add("dokumente", c.UploadDir != "", c.Dokumente, "GET", "POST")
	add("energie", c.HA != nil && !c.OhneEnergie, c.Energie, "GET")
	add("listen", c.Haushalt.Einkauf != nil, c.Listen, "GET", "POST")
	add("wunsch", c.Haushalt.Wuensche != nil, c.Wunsch, "GET", "POST")
	add("seite", c.Haushalt.Contacts != nil, c.Seite, "GET", "POST")
	add("mix", c.Mix != nil, c.Mix, "GET", "POST")
	add("mix/bild", c.MixBild != nil, c.MixBild, "GET")
	add("kontakte", c.Haushalt.Contacts != nil, c.Kontakte, "GET") // POST is the phone's own book
	if c.Haushalt.Contacts != nil {
		gs.add("kontakte", "POST /napi/kontakte/tun", func(w http.ResponseWriter, r *http.Request) { c.seite(w, r, c.Kontakte) })
	}
}

// bearerOf is the token after the literal "Bearer "; anything else is none.
func bearerOf(r *http.Request) (string, bool) {
	b, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return b, ok && b != ""
}

// personOf is the person behind the request's device, "" without one.
func personOf(r *http.Request, whoami func(string) (string, bool)) string {
	if bearer, ok := bearerOf(r); ok && whoami != nil {
		p, _ := whoami(bearer)
		return p
	}
	return ""
}

// uid is the person behind the request's device; false without one.
func (c Config) uid(r *http.Request) (string, bool) {
	if bearer, ok := bearerOf(r); ok && c.Whoami != nil {
		return c.Whoami(bearer)
	}
	return "", false
}

// noSuchPath is the one 404 of /napi: a path Homes does not serve, or whose
// backend is not set. JSON, as every refusal the app parses.
func noSuchPath(w http.ResponseWriter, r *http.Request) {
	answer(w, http.StatusNotFound, map[string]any{"ok": false, "reason": "not_found"})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadGateway)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

// napiLangsam is how long a /napi answer may take before the box's log
// says so (owner 2026-12-07: „Stell sicher dass das UI responsive ist!“).
var napiLangsam = 300 * time.Millisecond

// langsam logs an answer slower than napiLangsam with its route and time;
// the event stream lasts as long as the app is open and is no answer, and a
// book's file as long as the phone's line takes.
func langsam(pattern string, d time.Duration) {
	if d > napiLangsam && pattern != "GET /napi/portal/events" && pattern != dateiRoute && pattern != liedRoute {
		protokoll.Printf("homes: napi slow: %s took %v", protokoll.Wort(pattern), d.Round(time.Millisecond))
	}
}
