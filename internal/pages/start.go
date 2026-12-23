package pages

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/geraetewort"
	"github.com/mdopp/homes/internal/notify"
	"github.com/mdopp/homes/internal/papierkorb"
	"github.com/mdopp/homes/internal/plugin"

	"github.com/mdopp/homes/internal/ansicht"
	"github.com/mdopp/homes/internal/bote"
	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/bumper"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/discogs"
	"github.com/mdopp/homes/internal/drucker"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/energie"
	"github.com/mdopp/homes/internal/erreichbar"
	"github.com/mdopp/homes/internal/familie"
	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/gesehen"
	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/napi"
	kontaktnetz "github.com/mdopp/homes/internal/netz"
	"github.com/mdopp/homes/internal/notes"
	"github.com/mdopp/homes/internal/paperless"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/qmd"
	"github.com/mdopp/homes/internal/reitti"
	"github.com/mdopp/homes/internal/samba"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/stapel"
	"github.com/mdopp/homes/internal/tagaktion"
	"github.com/mdopp/homes/internal/teilen"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/usage"
	"github.com/mdopp/homes/internal/warten"
	"github.com/mdopp/homes/internal/zugang"
)

// StartConfig is what the family's pages read (Start, Räume, Kalender,
// Notizen). A nil backend is not configured, and no page says anything
// about it.
type StartConfig struct {
	Laib      *laib.Client
	Notify    *notify.Client // bote-notify (laib#1360): the teaser's request and a contact link's answer told to one person; nil: logged, never sent
	Auftraege bool           // the Aufträge are on (laib ADR 0038): a card's link leads to the app
	Brett     *brett.Client  // the board's door, for /neuer-auftrag (a link that files a card); nil: none
	Module    *modul.Liste   // the box's areas (ADR 0001): Mehr's traces of what it lacks (§10); nil: none
	// Einrichtung: each person's setup tasks, one per module with its own app (owner 2026-11-04); nil: none
	Einrichtung *einrichten.Quellen
	Witness     *schalter.Witness // who switched what, into the log and Laib's journal (haus#89); nil: the log only
	Fetcher     abruf.Fetcher     // how Notizen fetches a page to keep (haus#117); the tests' allows their 127.0.0.1
	Podcasts    *podcasts.Service // the family's podcasts in Audiobookshelf (haus#123); nil: no page
	Gesehen     *gesehen.Service  // what each person watched and heard, and the film and book wish list (haus#152); nil: no page
	Einkauf     *einkauf.Liste    // the household's shopping list in Radicale (haus#118); nil: no page
	Wuensche    *einkauf.Wuensche // the music wish list (owner 2026-10-25); nil: a song link is a note
	Discogs     *discogs.Regale   // each person's records on Discogs, connected through the app (laib#696); nil: no Discogs
	Reitti      *reitti.Reitti    // the household's timeline, each person's token (Standortverlauf, owner 2026-11-02); nil: no page
	LaibURL     string            // where Rückgängig lives (the guarantees, admins only)
	AppsURL     string            // Laib's list of the box's pages and apps (HOMES_APPS_URL), Start's tile „Apps“; "": none
	HA          *ha.Client
	Energy      energie.Map // which sensors Energie reads (haus#12); empty: by friendly name
	// OhneEnergie: energie is switched off (ADR 0001 H6) while HA stays for
	// Geräte: no Energie tab, no energy line on Start
	OhneEnergie bool
	Calendar    *caldav.Client
	Contacts    *caldav.Client // a contact's page (haus#28)
	Notes       *notes.Dir
	Library     *qmd.Client       // Notizen's search by meaning (haus#13); nil: by words, said so
	Judge       *judge.Client     // the house model's tidy-up of Notizen's hits (haus#13); nil: none
	Stapel      *stapel.Client    // Dokumente, for a stack that is one document from the start; nil: no choice
	Docs        *paperless.Client // a document's page sends on to Paperless (haus#28)
	Favorites   *favoriten.Store  // each person's things on Start (laib ADR 0017), pinned with ☆ (haus#35)
	Rundgang    bool              // the Rundgang is on the box (HOMES_RUNDGANG_TOKEN): with AppsURL, /hauskarte leads to its map (ADR 0008)
	WLAN        *bumper.Client    // Robert's Wi-Fi from Bumper (bumper-wlan), relayed to the Rundgang (rundgang_sauger.go); nil: none
	Bote        *bote.Client      // the Sprechen field's (haus#12); nil: no field, no tab
	Tags        *tagaktion.Dienst // what an NFC tag does, its page and its wishes (ADR 0004 §5, §8); nil: no page
	Samba       *samba.Dir        // the network drive's passwords (haus#52, laib#296); nil: no page
	SambaHost   string            // the box's address in the house, shown as \\<host>\data; empty: no how-to
	Loc         *time.Location    // the house's time zone; default time.Local
	Now         func() time.Time  // for the tests; default time.Now
	// Probe asks whether a printer's own address answers on the network
	// (owner 2026-11-14); nil: erreichbar.Pruefe, the tests' a fake
	Probe func(ctx context.Context, host string) erreichbar.Antwort
	// Daten is HOMES_DATA, where drucker.json keeps each printer's address
	// as HA last said it; "": none kept (the demo)
	Daten     string
	Usage     *usage.Counter // what the family uses, anonymously (haus#50); nil: nothing counted
	PublicURL string         // Homes' own address, https://homes.<domain>
	Welcome   bool           // Start sends a person to Willkommen the first time a device opens it (haus#56)
	STT       STT            // the Sprechen field's microphone, HA's speech-to-text (haus#63); no provider: no microphone
	// HAPublicURL is Home Assistant's public address (HOMES_HA_PUBLIC_URL,
	// https://home.<domain>): Geräte's "In Home Assistant öffnen" (haus#64); empty: no link
	HAPublicURL string
	// Inverted are the covers wired the wrong way round (HOMES_COVER_INVERTED,
	// haus#64): Homes shows and sets them turned over, Hoch is HA's close
	Inverted map[string]bool
	// RadicalePublicURL is Radicale as phones reach it (HOMES_RADICALE_PUBLIC_URL,
	// https://caldav.<domain>, haus#66): its web page and each calendar's
	// address for the phone; empty: neither
	RadicalePublicURL string
	Views             *ansicht.Store // each person's colours and hidden calendars on Kalender (haus#66); nil: none
	// The Dokumente page (haus#68): the address mail is filed from
	// (HOMES_DOCUMENTS_MAIL; empty: no mail button), the way into
	// Paperless's inbox (HOMES_UPLOAD_DIR; nil: no upload), Paperless's
	// public address (HOMES_PAPERLESS_PUBLIC_URL; empty: no link) and
	// whether it opens only at home (HOMES_PAPERLESS_LAN_ONLY)
	DocumentsMail string
	Ablage        *napi.Uploads
	// Sicherung is the message archives' inbox (HOMES_ARCHIV_DIR, haus#207):
	// the page „Daten sichern“ reads the person's state from it; nil:
	// the page says the box has no archive
	Sicherung          *napi.Sicherung
	Papierkorb         *papierkorb.Korb // what the family deleted, for 30 days (haus#174); nil: deletes go at once
	MusicInbox         string           // laib's music inbox, which beets sorts in (haus#107); "": no Musik page
	PaperlessPublicURL string
	PaperlessLANOnly   bool
	// a contact's link to the viewer's message archive (owner 2026-11-05): the
	// persons who have one (HOMES_ARCHIV_INTERN), where it opens (archiv.<domain>,
	// the house's network only) and the house's calling code for its search
	Archive      map[string]bool
	ArchivURL    string
	PhoneCountry string
	// Gesichter is Immich for the contacts (owner 2026-11-05): their „Fotos“,
	// a face for a card without a picture, the suggestions; nil: none of it
	Gesichter *gesichter.Gesichter
	Netz      *kontaktnetz.Netz // „Wer steht wem nahe“, the key owner's (owner 2026-11-09); nil: none
	// Familie is each person's book „Familie“ and who is who across the
	// books (homes ADR 0005 §5); nil: no such page
	Familie *familie.Familie
	// Antworten is Kontakt prüfen lassen (owner 2026-11-07): the links and
	// the answers waiting for their review; DNS checks an answer's e-mail
	// domains (net.DefaultResolver). nil: no such pages
	Antworten  *kontaktantwort.Store
	DNS        kontaktantwort.Resolver
	KontaktURL string        // the page's own host, https://kontakt.<domain> (HOMES_KONTAKT_URL)
	Teilen     *teilen.Store // Kontakt austauschen's sessions, shared with /napi/teilen (owner 2026-11-28); nil: /t/ is 404
	Gaeste     *gast.Buch    // the guests' invitations (ADR 0007): Box → Gäste and /gast/<token>; nil: neither
	// The teaser on the domain itself (owner 2026-11-08): the Host the
	// public listener answers it on (HOMES_TEASER_HOST; "": no teaser, and
	// no Host check), the requests, and whom bote-notify tells of a new one
	// (HOMES_TEASER_PERSON, box.yml notify.person; "": nobody)
	TeaserHost   string
	TeaserPerson string
	Zugang       *zugang.Store
	// Wartet is what waits for a person (internal/warten), the one count of
	// Start's row, /fuer-dich, the Box page and the app's badge; nil: nothing
	Wartet   *warten.Quellen
	Weg      *warten.Weg // what each person put away of „Wenn du mal Zeit hast“; nil: nothing can be
	Zuordnen Zuordnen    // „Wem gehört dieser Scan?“ (laib DATA.md gap 6); nil, no page
	// Plugins are the programs Laib registered with Homes (homes ADR 0003,
	// HOMES_PLUGIN_*): their entry, Start card and tasks; nil, none
	Plugins *plugin.Plugins
}

// backendWait is how long a page waits for any one backend: a slow one
// is left out, the page still comes. A variable for the tests.
var backendWait = 4 * time.Second

const (
	maxGeraete = 12 // tiles in Deine Geräte
	horizon    = 14 // days ahead on Kalender
)

// What Start says when a part cannot do its job (haus#35); when one is empty, texte's start.* say it.
const saysNoSwitching = "Schalten geht im Moment nicht."

// marke is Start's head, the app's start screen in words and mark: the
// icon, the name and the claim (claim), so the page and the app are
// recognised as one (owner 2026-11-03).
var marke = func() string {
	svg, err := symbole.ReadFile("symbol/favicon.svg") // inline: no request, no login in the way
	if err != nil {
		panic(err)
	}
	s := strings.Replace(string(svg), `width="72" height="72"`, `width="52" height="52" aria-hidden="true"`, 1)
	s = strings.ReplaceAll(s, `"clip"`, `"marke-clip"`)
	s = strings.ReplaceAll(s, "url(#clip)", "url(#marke-clip)")
	return "<header class=marke>" + s + "<div><h1>Homes</h1><p class=claim>"
}()

// claimWort is the claim, „Deinem Zuhause geht es gut.“ only while the box is well (laib.Gut; owner 2026-11-27: never a lie).
func claimWort(sp texte.Sprache, gut bool) string {
	return sp.T(map[bool]texte.ID{true: texte.StartGut, false: texte.StartClaim}[gut])
}

// claim closes marke with it as kept; StartBoxPath's answer says it as Laib does now (data-claim), the script swaps it once,
// and a tile's line that came with it (data-kachel: the Box's red and yellow) takes its place on the tile.
func claim(sp texte.Sprache, gut bool, knoepfe string) string {
	return claimWort(sp, gut) + "</p></div>" + knoepfe + "</header>" + kachelScript
}

// kachelScript also marks the gear while what is behind it wants a look and no tile here can say it.
const kachelScript = "<script>(function(){function f(){var m=document.querySelector('[data-claim]'),c=document.querySelector('.marke .claim');if(m&&c){c.textContent=m.getAttribute('data-claim');m.remove()}" +
	"document.querySelectorAll('[data-kachel]').forEach(function(k){var a=document.querySelector('.bereiche a[href=\"'+k.getAttribute('data-kachel')+'\"]'),z=k.getAttribute('data-zeile');if(a){var s=a.querySelector('small');if(!z){if(s)s.remove()}else{if(!s)s=a.appendChild(document.createElement('small'));s.textContent=z;s.className=k.hasAttribute('data-warn')?'warn':''}}else if(k.hasAttribute('data-warn')){var g=document.querySelector('.marke .rad');if(g)g.classList.add('warn')}k.remove()})}f();if(!window.homesClaim&&window.MutationObserver){window.homesClaim=1;new MutationObserver(f).observe(document.documentElement,{childList:true,subtree:true})}})()</script>"

// Start is the family's page, as clean as the app's start screen (owner
// 2026-12-06: „Die Webseite sollte genau so clean werden.“): Homes' mark
// and the claim, then modul.Start's sections in their one order — Jetzt
// (at most two hints, each with ×, only while something wants attention),
// Deine Geräte (the app's order), Für dich (one line, only while
// something waits) and Alles auf einen Blick (a tile per area with one
// line of where it stands). In the head the microphone and the gear: what
// the box lacks and who is signed in are behind it (owner 2026-12-23). A section without anything to
// say is not there. A backend not configured is not mentioned; one not
// answering is one plain line, its error in the log.
func Start(cfg StartConfig) http.HandlerFunc {
	var box *boxStatus
	if cfg.Laib != nil {
		box = boxStatusFor(cfg.Laib)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case StartBoxPath: // Für dich with Laib's part, after the page (haus#67)
			startBox(w, r, cfg, box)
			return
		case SpurenPath: // the traces with Laib's wishes, after the page (ADR 0001 §10)
			spuren(w, r, cfg)
			return
		case "/start", "":
		default:
			Elsewhere(cfg)(w, r)
			return
		}
		if !showOnly(w, r, "Die Startseite") || firstVisit(w, r, cfg) {
			return
		}
		s := startLesen(r, cfg, box)
		b, sp := familyHead(r, cfg, "Homes"), texte.Von(r)
		b.WriteString(liveRefresh("alle", 120)) // lamps and players by push; the rest every two minutes
		b.WriteString(marke + claim(sp, s.kept != nil && laib.Gut(s.kept.ready, s.kept.services), kopfKnoepfe(r, cfg, s)))
		for _, a := range modul.Start {
			switch a {
			case "jetzt":
				b.WriteString(jetzt(r, cfg, s))
			case "geraete":
				if s.pins {
					b.WriteString(deineGeraete(sp, s.favs, s.favErr, s.states, s.haErr, s.reg, s.now, s.now.In(s.loc).Format("15:04")))
				}
				b.WriteString(werIstDa(sp, s.states, s.haErr, s.reg)) // the web's own, one quiet line (owner 2026-12-06)
			case "aufgaben":
				b.WriteString(aufgabenSpaeter(r, cfg))
			case "bereiche":
				b.WriteString(bereicheKarte(r, cfg, s))
			}
		}
		writePage(w, http.StatusOK, b)
	}
}

// startDaten is what Start read, each backend within backendWait.
type startDaten struct {
	now     time.Time
	loc     *time.Location
	kept    *boxRead // laib's status as kept, never waited for (haus#67); nil: none yet
	states  []ha.State
	haErr   error
	reg     ha.Registry
	events  []caldav.Event
	evErr   error
	todos   []caldav.Todo
	todoErr error
	pins    bool // the person's Deine Geräte can be shown
	favs    []string
	favErr  error
	zeilen  map[string]string // the areas' lines as the app gets them (/napi/einrichtung "bereiche")
}

// startLesen reads Start's backends side by side.
func startLesen(r *http.Request, cfg StartConfig, box *boxStatus) startDaten {
	var s startDaten
	s.now, s.loc = cfg.clock()
	var reads []func(context.Context)
	person := r.Header.Get("Remote-User")
	if box != nil {
		reads = append(reads, func(context.Context) {
			if ready, services, err, ok := box.read(boxInline); ok && err == nil {
				s.kept = &boxRead{ready, services}
			}
		})
	}
	if cfg.HA != nil {
		reads = append(reads,
			func(ctx context.Context) { s.states, s.haErr = cfg.HA.States(ctx) },
			// what HA hides stays hidden; until the registry has been read, nothing is
			func(ctx context.Context) { s.reg, _ = cfg.HA.CachedRegistry(ctx) })
	}
	if cfg.Calendar != nil {
		reads = append(reads,
			func(ctx context.Context) {
				s.events, s.evErr = cfg.Calendar.Events(ctx, s.now, endOfTomorrow(s.now, s.loc))
			},
			func(ctx context.Context) { s.todos, s.todoErr = cfg.Calendar.OpenTodos(ctx) })
	}
	s.pins = cfg.Favorites != nil && cfg.HA != nil && person != ""
	if s.pins {
		reads = append(reads, func(context.Context) { s.favs, s.favErr = cfg.Favorites.For(person) })
	}
	if cfg.Einrichtung != nil && cfg.Einrichtung.Bereiche != nil && person != "" {
		reads = append(reads, func(ctx context.Context) { s.zeilen = cfg.Einrichtung.Bereiche(ctx, person) })
	}
	fetch(r, reads...)
	s.states = cfg.allAsSeen(s.states) // a cover wired the wrong way round, turned over (haus#64)
	logErrs("start", map[string]error{"home assistant": s.haErr, "calendar": s.evErr, "reminders": s.todoErr, "favorites": s.favErr})
	return s
}

// werIstDa is who is home, one quiet line under Deine Geräte: the web's
// alone (owner 2026-12-06: „können wir auf der Webseite lassen“), not the
// app's; none without a person in HA or without HA.
func werIstDa(sp texte.Sprache, states []ha.State, haErr error, reg ha.Registry) string {
	if haErr != nil {
		return ""
	}
	persons := 0
	var home []string
	for _, s := range states {
		if strings.HasPrefix(s.EntityID, "person.") && shown(s, reg.Hidden) {
			persons++
			if s.State == "home" {
				home = append(home, friendly(s))
			}
		}
	}
	if persons == 0 {
		return ""
	}
	sort.Strings(home)
	says := map[bool]string{true: sp.T(texte.ImHausNiemand), false: fmt.Sprintf(sp.T(texte.ImHausDa), andIn(sp, home))}[len(home) == 0]
	return "<p class=\"ruhig wer-da\"><span class=\"punkt grau\"></span>" + html.EscapeString(says) + "</p>"
}

// pauseFeature is HA's MediaPlayerEntityFeature.PAUSE.
const pauseFeature = 1

// shown: not a group (an entity carrying an entity_id list, light groups
// too: its members count), and not hidden by HA.
func shown(s ha.State, hidden map[string]bool) bool {
	_, group := s.Attributes["entity_id"].([]any)
	return !group && !hidden[s.EntityID]
}

// litLamps are the lamps that are on, as Räume counts them; "Alle aus"
// turns off exactly these.
func litLamps(states []ha.State, hidden map[string]bool) []ha.State {
	var out []ha.State
	for _, s := range states {
		if strings.HasPrefix(s.EntityID, "light.") && s.State == "on" && shown(s, hidden) {
			out = append(out, s)
		}
	}
	return out
}

// andList is "Anna", "Anna und Ben", "Anna, Ben und Carla".
func andList(xs []string) string { return andIn("de", xs) }

// andIn is andList in sp: "Anna and Ben".
func andIn(sp texte.Sprache, xs []string) string {
	if len(xs) < 2 {
		return strings.Join(xs, "")
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " " + sp.T(texte.Und) + " " + xs[len(xs)-1]
}

// deineGeraete answers "where are my things?": the person's own as the
// app's tiles (kacheln), in the app's order (owner 2026-12-06): what needs a
// look, then what is on, then the rest, each in the person's order; only a
// thing of a card domain HA knows and does not hide. None says how to get one.
func deineGeraete(sp texte.Sprache, ids []string, err error, states []ha.State, haErr error, reg ha.Registry, now time.Time, stand string) string {
	c := cards.Card{Title: sp.T(texte.Geraete)}
	switch {
	case err != nil:
		c.Add(saysNoFavorites, "")
		return c.HTML()
	case haErr != nil && len(ids) > 0:
		c.Add(saysFavsUnseen, "")
		return c.HTML()
	case haErr != nil:
		c.Add(saysNoHouse+" "+saysNoSwitching, "")
		return c.HTML()
	}
	mine := meineGeraete(ids, states, reg)
	if len(mine) == 0 {
		c.AddLink(sp.T(texte.StartPinWie), "", "/raeume")
		return c.HTML()
	}
	slices.SortStableFunc(mine, func(a, b ha.State) int {
		return geraetRang(sp, a, states, reg, now) - geraetRang(sp, b, states, reg, now)
	})
	var ks []kachel
	for _, s := range mine[:min(len(mine), maxGeraete)] {
		ks = append(ks, geraetKachel(sp, s, states, reg, now))
	}
	return kachelnHTML(sp, ks, len(mine)-maxGeraete, stand)
}

// meineGeraete are the pinned things HA knows and shows, in the person's order.
func meineGeraete(ids []string, states []ha.State, reg ha.Registry) []ha.State {
	byID := make(map[string]ha.State, len(states))
	for _, s := range states {
		byID[s.EntityID] = s
	}
	var out []ha.State
	for _, id := range ids {
		s, ok := byID[id]
		domain, _, _ := strings.Cut(id, ".")
		if ok && cards.Domains[domain] && !reg.Hidden[id] {
			out = append(out, s)
		}
	}
	return out
}

// geraetRang is a thing's place in Deine Geräte, as the app's (Jetzt.ordnen):
// 0 it needs a look, 1 it is on, 2 the rest.
func geraetRang(sp texte.Sprache, s ha.State, states []ha.State, reg ha.Registry, now time.Time) int {
	switch {
	case geraetAchtung(sp, s, states, reg, now) != "":
		return 0
	case istAn[s.State]:
		return 1
	}
	return 2
}

// istAn are the states the app's tile counts as on (Card.isOn).
var istAn = map[string]bool{"on": true, "open": true, "opening": true, "heat": true, "cool": true, "auto": true, "heat_cool": true, "unlocked": true, "unlocking": true}

// geraetAchtung is why a thing needs a look, as /napi says it to the app:
// a printer's own words, else geraetewort's; "" for none, and for a
// printer that sleeps at now.
func geraetAchtung(sp texte.Sprache, s ha.State, states []ha.State, reg ha.Registry, now time.Time) string {
	if p, ok := drucker.Of(states, reg, s.EntityID); ok && p.Status.EntityID == s.EntityID {
		return p.Achtung(now)
	}
	return geraetewort.Achtung(sp, s)
}

// geraetKachel is a pinned thing's tile; a printer's says Geräte's words
// („bereit · Schwarz 12 %“, „schläft“, as the app's tile, owner 2026-11-14), not HA's „idle“.
func geraetKachel(sp texte.Sprache, s ha.State, states []ha.State, reg ha.Registry, now time.Time) kachel {
	k := neueKachel(sp, s, reg.TempUnit, "/start")
	if p, ok := drucker.Of(states, reg, s.EntityID); ok && p.Status.EntityID == s.EntityID {
		k.worte = p.Text(sp, now)
	}
	if k.domain == "vacuum" { // its battery and this run's area from its device (owner 2026-12-15)
		k = saugerKachel(sp, k, states, reg, now)
	}
	return k
}

// capital is the word with its first letter upper case: "an" → "An".
func capital(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// kalenderZeile is the Kalender tile's line (owner 2026-12-06: Heute
// moved onto the tile): the next of today's and tomorrow's appointments
// and due reminders, an overdue one first, „14:00 Zahnarzt Anna“; "" for none.
func kalenderZeile(s startDaten) string {
	type item struct {
		at   time.Time
		says string
	}
	var items []item
	for _, e := range s.events {
		when := zeit(e.Start, e.AllDay, s.now, s.loc)
		if !e.AllDay && e.Start.Before(s.now) {
			when = "jetzt"
		}
		items = append(items, item{e.Start, when + " " + summary(e.Summary)})
	}
	until := endOfTomorrow(s.now, s.loc)
	for _, t := range s.todos {
		if t.Due.IsZero() || !t.Due.Before(until) {
			continue
		}
		when := zeit(t.Due, t.DueAllDay, s.now, s.loc)
		if strings.HasPrefix(dueWords(t, s.now, s.loc), "überfällig") {
			when = "überfällig:"
		}
		items = append(items, item{t.Due, when + " " + summary(t.Summary)})
	}
	if len(items) == 0 {
		return ""
	}
	slices.SortStableFunc(items, func(a, b item) int { return a.at.Compare(b.at) })
	return items[0].says
}

// zeit is a line's time on the Kalender tile: 14:00 today, morgen 08:30, heute or
// morgen for a whole day.
func zeit(t time.Time, allDay bool, now time.Time, loc *time.Location) string {
	day := dayWord(t, now, loc)
	switch {
	case allDay && t.Before(now):
		return "heute"
	case allDay:
		return day
	case day == "heute":
		return t.In(loc).Format("15:04")
	}
	return day + " " + t.In(loc).Format("15:04")
}

// endOfTomorrow is the midnight after tomorrow, in loc: the Kalender tile's horizon.
func endOfTomorrow(now time.Time, loc *time.Location) time.Time {
	y, m, d := now.In(loc).Date()
	return time.Date(y, m, d+2, 0, 0, 0, 0, loc)
}

// saysNoSuchPage is what a path Homes does not serve says.
const saysNoSuchPage = "Diese Seite gibt es nicht."

// Elsewhere is "/" and every page path Homes does not serve (haus#12): "/"
// is Start; anything else is a 404 in the house's own frame, one plain
// line and the way to Start — never a blank error, never Start
// pretending all is well.
func Elsewhere(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/start", http.StatusFound)
			return
		}
		missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", "/start", "Zur Startseite"}.write(w, r, cfg)
	}
}

// isAdmin reads Authelia's Remote-Groups.
func isAdmin(r *http.Request) bool {
	return strings.Contains(","+r.Header.Get("Remote-Groups")+",", ",admins,")
}

func friendly(s ha.State) string {
	if n, _ := s.Attributes["friendly_name"].(string); oneLine(n) != "" {
		return trimRunes(oneLine(n), 60)
	}
	return s.EntityID
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func trimRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// summary is a calendar or note title for a row.
func summary(s string) string {
	if s = oneLine(s); s == "" {
		return "(ohne Titel)"
	}
	return trimRunes(s, 120)
}

// daysAgo is how many calendar days t lies before now, in loc: 0 today, 1
// yesterday, -1 tomorrow.
func daysAgo(t, now time.Time, loc *time.Location) int {
	y, m, d := t.In(loc).Date()
	ny, nm, nd := now.In(loc).Date()
	return int(time.Date(ny, nm, nd, 12, 0, 0, 0, time.UTC).Sub(time.Date(y, m, d, 12, 0, 0, 0, time.UTC)).Hours() / 24)
}

var (
	weekdays = [...]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}
	months   = [...]string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}
)

// dayWord says a day the family way, relative to now: heute, morgen,
// gestern, else "Fr 16.10.".
func dayWord(t, now time.Time, loc *time.Location) string {
	switch daysAgo(t, now, loc) {
	case 0:
		return "heute"
	case -1:
		return "morgen"
	case 1:
		return "gestern"
	}
	t = t.In(loc)
	return weekdays[t.Weekday()][:2] + " " + t.Format("02.01.")
}
