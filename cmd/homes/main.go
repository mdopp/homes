// Command homes is the family's surface for the Laib box (laib ADR 0014):
// pages for people, the API the Homes app's widgets speak (laib ADR 0022).
// The Box keys come from Laib, the house from Home Assistant, the tools from
// the Haushalt source.
package main

import (
	"context"
	"errors"
	"maps"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // the image is scratch: TZ needs the zone database inside the binary

	"github.com/mdopp/homes/internal/anzeige"
	"github.com/mdopp/homes/internal/appversion"
	"github.com/mdopp/homes/internal/charts"
	"github.com/mdopp/homes/internal/energie"
	"github.com/mdopp/homes/internal/papierkorb"
	"github.com/mdopp/homes/internal/party"
	"github.com/mdopp/homes/internal/plugin"
	"github.com/mdopp/homes/internal/protokoll"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/allein"
	"github.com/mdopp/homes/internal/ansicht"
	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/bote"
	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/bumper"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/deezer"
	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/discogs"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/familie"
	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/gesehen"
	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/kinder"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/listenbrainz"
	"github.com/mdopp/homes/internal/lrclib"
	"github.com/mdopp/homes/internal/messen"
	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/musicbrainz"
	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/netz"
	"github.com/mdopp/homes/internal/notify"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/radio"
	"github.com/mdopp/homes/internal/reitti"
	"github.com/mdopp/homes/internal/samba"
	"github.com/mdopp/homes/internal/sammlung"
	"github.com/mdopp/homes/internal/schalter"
	"github.com/mdopp/homes/internal/tagaktion"
	"github.com/mdopp/homes/internal/teilen"
	"github.com/mdopp/homes/internal/telefon"
	"github.com/mdopp/homes/internal/ueber"
	"github.com/mdopp/homes/internal/uebernahme"
	"github.com/mdopp/homes/internal/usage"
	"github.com/mdopp/homes/internal/warten"
	"github.com/mdopp/homes/internal/werkstatt"
	"github.com/mdopp/homes/internal/zertifikat"
	"github.com/mdopp/homes/internal/zugang"
)

var Version = "dev"

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// site is what the routes are built from; main reads it from the environment.
type site struct {
	familieAus  bool // HOMES_MODULE_AUS has familie: no tree, no sheet, no Wer ist wer?
	napi        napi.Config
	hh          haushalt.Config
	store       *devices.Store
	ops         *laib.Client
	proxySecret string
	laibURL     string
	publicURL   string
	tickets     *werkstatt.Tickets   // haus#15: the Werkstatt card; nil, no card
	anmeldung   *werkstatt.Anmeldung // laib#1561: Box → „Claude neu anmelden“; nil, none
	favorites   *favoriten.Store     // haus#12, haus#35: each person's things on Start, pinned with ☆
	bote        *bote.Client         // haus#12: the Sprechen field's Bote; nil, no field
	samba       *samba.Dir           // haus#52: the network drive's passwords; nil, no page
	sambaHost   string
	usage       *usage.Counter       // haus#50: what the family uses, anonymously; nil, nothing counted
	voice       *usage.Voice         // haus#50: the voice control's runs from HA; nil, not counted
	welcome     bool                 // haus#56: Start sends a device's first visit to /willkommen
	stt         pages.STT            // haus#63: the Sprechen field's microphone through HA's speech-to-text; no provider, no microphone
	haPublic    string               // haus#64: Home Assistant's public address, Geräte's "In Home Assistant öffnen"; empty, no link
	inverted    map[string]bool      // haus#64: covers wired the wrong way round, shown and set turned over
	weg         *warten.Weg          // what each person put away of „Wenn du mal Zeit hast“
	kinder      *pages.KinderSpieler // a display as a child's player; nil: no speakers
	anzeigen    *anzeige.Store       // the household's displays (homes#637); nil: the file is broken, said in the log
	zertifikate *zertifikat.Store    // the devices for the photos from anywhere (ADR 0013); nil without fotosTuer, and when the file is broken
	fotosTuer   string               // HOMES_FOTOS_TUER, https://photos.<domain>
	gaeste      *gast.Buch           // the guests' invitations (ADR 0007); served only with Home Assistant
	radicale    string               // haus#66: Radicale's public address, its web page and the phones' CalDAV addresses; empty, none
	views       *ansicht.Store       // haus#66: each person's calendar colours and hidden calendars
	dataDir     string               // Homes' data folder (HOMES_DATA): the Papierkorb (haus#174)
	// haus#68: the Dokumente page's mail address, Paperless's public address and whether it is LAN-only
	docsMail, paperlessPublic string
	paperlessLAN              bool
	podcasts                  *podcasts.Service            // haus#123: the family's podcasts; nil, no page
	mix                       *mix.Service                 // „Musik für dich“ (owner 2026-12-25); nil, no page
	gesehen                   *gesehen.Service             // haus#152: what each person watched and heard; nil, no page
	musik                     string                       // haus#107: the music inbox's folder (musicInbox); "", no Musik page
	boteSignal                string                       // haus#175: the house's Signal number (HOMES_BOTE_SIGNAL), sprechen's setup; "", none
	domain                    string                       // the box's domain, HOMES_PUBLIC_URL's after homes.: the services' addresses
	dienste                   map[string]bool              // the services Laib runs (dienstePflegen): the link modules; nil, Laib has not said yet
	archive                   map[string]napi.ArchivIntern // each person's message archive (HOMES_ARCHIV_INTERN): a contact's Nachrichten
	gesichter                 *gesichter.Gesichter         // Immich for the contacts (HOMES_IMMICH_*): Fotos, faces, a person per contact; nil, none
	netz                      *netz.Netz                   // the relations on a contact's page, from the phone books daily (owner 2026-11-09; the net itself is the archive's, ADR 0002); nil, none
	antworten                 *kontaktantwort.Store        // Kontakt prüfen lassen (owner 2026-11-07): the links and answers, in HOMES_DATA
	programm                  *pages.Programm              // the Kobo's, as the Containerfile put it into the image; nil, none
	kontaktURL                string                       // the public page's host (HOMES_KONTAKT_URL, https://<domain>); "", no links
	// the teaser on the domain itself (owner 2026-11-08): its Host on the public listener (HOMES_TEASER_HOST; "", none),
	// whom bote-notify tells of a request (HOMES_TEASER_PERSON, box.yml notify.person) and the requests, in HOMES_DATA
	teaserHost, teaserPerson string
	zugang                   *zugang.Store
	zuordnen                 *zuordnen        // „Wem gehört dieser Scan?“ (laib DATA.md gap 6); nil without the Haushalt bearer
	plugins                  *plugin.Plugins  // the programs Laib registered (homes ADR 0003, HOMES_PLUGIN_*), what Homes keeps of them in HOMES_DATA
	appSHA                   string           // the Homes app's signing certificates (HOMES_APP_SHA256): the App Link of a tag's address (ADR 0004 §5)
	messen                   *messen.Intern   // the Werkstatt's way to the phones' measurements (ADR 0006); nil without HOMES_MESSEN_TOKEN
	notify                   *notify.Client   // bote-notify (laib#1360): a message to one person; nil without the Bote
	alsApp                   bool             // on a bare Home Assistant, as its app (homes#702)
	haAusweis                *haapp.Ausweis   // lets the panel's pages ask /napi; nil without the app
	haWahl                   *haapp.Speicher  // what every display may show there
	haMenschen               *haapp.Menschen  // who is who there
	haVerbunden              *haapp.Verbunden // who of its users is whom, where Homes runs beside it (ADR 0014)
	kinderListe              *kinder.Buch     // who is a child, and its rooms (ADR 0015)
	rundgangToken            string           // the Rundgang's bearer (HOMES_RUNDGANG_TOKEN, laib-apps' rundgang template); "", no Rundgang
}

// aufstellen mounts rs behind s' proxy secret: the one place.
func aufstellen(s site, rs []modul.Route) http.Handler {
	mux := http.NewServeMux()
	kind := pages.KindWache(familyOf(s), s.proxySecret, s.napi.Whoami)
	for _, r := range rs {
		mux.Handle(r.Muster, kind(r.Klasse, pages.Bewacht(s.proxySecret, s.usage, r)))
	}
	return pages.Lesefrist(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { // each answer is in the client's language (owner 2026-11-18)
		w.Header().Add("Vary", "Accept-Language")
		mux.ServeHTTP(w, r)
	}))
}

// tabelle is every route Homes serves, with who may ask it: /napi for the
// app, the box's own programs, and the pages. Nothing is mounted anywhere
// else; testdata/routen_klassen.golden is the list (routen_test.go).
func tabelle(s site) []modul.Route {
	s.napi.Usage, s.napi.MusicInbox = s.usage, s.musik // the app's songs and ZIPs go where the Musik page looks (haus#107)
	s.napi.Gesehen = s.gesehen
	s.napi.Boxen = s.napi.Lautsprecher() // one for the app, the guest's page and the guest's app
	s.napi.Mit = player.NeueMitschrift(s.napi.Boxen, s.napi.Hoeren)
	if s.napi.Mit != nil { // a display as a child's player (homes#647): one, with its alarms
		s.kinder = &pages.KinderSpieler{Boxen: s.napi.Boxen, Pods: s.podcasts, Regal: s.napi.Hoeren.Regal, Mit: s.napi.Mit}
	}
	s.napi.DiscogsZurueck = strings.TrimRight(s.publicURL, "/") + pages.DiscogsZurueckPath
	// a contact's links in the phones' cards, the same as on its page (owner 2026-11-05)
	karte := pages.StartConfig{PublicURL: s.publicURL, PaperlessPublicURL: s.paperlessPublic, Gesichter: s.gesichter, Module: s.napi.Module}
	karte.Archive, karte.ArchivURL = archivOf(s)
	s.napi.Haushalt.Karte = pages.KontaktKarte(karte)
	s.napi.Raeume = pages.RaeumeApp()                // „Alle Geräte“ there too
	s.napi.FuerDich = pages.FuerDichApp(familyOf(s)) // „Für dich“ on the phone (owner 2026-12-26)
	f := familyOf(s)
	if f.Notes != nil { // the app's own screens (owner 2026-12-26)
		s.napi.Notizen = pages.NotizenApp(f)
	}
	if f.Docs != nil || f.Ablage != nil {
		s.napi.Dokumente = pages.DokumenteApp(f)
	}
	if f.Contacts != nil {
		s.napi.Kontakte, s.napi.Seite = pages.KontakteApp(f), pages.SeiteApp(f)
	}
	if f.Einkauf != nil {
		s.napi.Listen = pages.ListenApp(f)
	}
	if f.Wuensche != nil {
		s.napi.Wunsch = pages.WunschApp(f)
	}
	if f.Mix != nil {
		s.napi.Mix, s.napi.MixBild = pages.MixApp(f), pages.MixBildApp(f)
	}
	if f.HA != nil && !f.OhneEnergie {
		s.napi.Energie = pages.EnergieApp(f)
	}
	if f.Gaeste != nil && f.HA != nil {
		s.napi.Gaeste = pages.GaesteApp(f) // „Einladen“ (homes ADR 0007 §8)
	}
	if f.Anzeigen != nil {
		s.napi.Anzeigen = pages.AnzeigenApp(f)
	}
	if f.Samba != nil {
		s.napi.Mitbewohner = pages.MitbewohnerApp(f, s.store)
	}
	s.napi.Zertifikate = pages.ZertifikateApp(f)
	rs := append(seiten(s),
		modul.Route{Muster: "/napi/", Handler: napi.Handler(s.napi), Klasse: modul.Geraet},
		modul.Route{Muster: "POST " + pages.KoppelnPath, Handler: pages.Koppeln(s.store), Klasse: modul.Offen}, // a phone without a token yet: its one-time code and secret decide (ADR 0011)
		modul.Route{Muster: "/healthz", Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }), Klasse: modul.Offen},
		modul.Route{Muster: pages.AssetLinksPath, Handler: pages.AssetLinks(s.appSHA), Klasse: modul.Offen}) // a tag's address opens the app (ADR 0004 §5)
	rs = append(rs, haRouten(s, f)...)
	// The box's own programs, each with its key, on the host port: Laib publishes 8650 lan:false
	// (laib ADR 0012 §4), the firewall keeps the LAN out.
	intern := func(h http.Handler, muster ...string) {
		for _, m := range muster {
			rs = append(rs, modul.Route{Muster: m, Handler: h, Klasse: modul.Intern})
		}
	}
	intern(haushalt.Handler(s.hh), "/mcp/haushalt") // the Bote's bearer
	if len(s.archive) > 0 {                         // a relation the person answered in their own archive, posted by that archive (archiv#27)
		geheim := map[string]string{}
		for person, a := range s.archive {
			geheim[person] = a.Secret
		}
		empfang := &uebernahme.Empfang{Geheim: geheim, Kontakte: s.hh.Contacts, Handy: s.antworten, Now: time.Now, Seit: time.Now()}
		if f := familyOf(s).Familie; f != nil { // the archive's one-time move into her book „Familie“ (ADR 0005 §6)
			empfang.Umzug = f.Umzug
		}
		intern(empfang, uebernahme.Pfad)
		// Fürs Telefonbuch (owner 2026-11-29): the person's own phone contacts' groups, Über and Zusatz, the same way
		intern(&uebernahme.Telefonbuch{Geheim: geheim, Kontakte: s.hh.Contacts, Handy: s.antworten, Now: time.Now, Seit: time.Now()}, uebernahme.TelefonbuchPfad)
	}
	if s.zuordnen != nil { // what Dokumente could not give anyone (zuordnen.go)
		intern(s.zuordnen, zuordnenPfad)
	}
	if s.messen != nil { // the Werkstatt files a measurement and reads it back (ADR 0006)
		intern(s.messen, messen.Pfad, messen.Pfad+"/")
	}
	if s.rundgangToken != "" && s.napi.HA != nil { // the Rundgang asks for the house and switches (pages/rundgang.go)
		intern(pages.Rundgang(familyOf(s), s.rundgangToken), pages.RundgangPfad+".json", pages.RundgangPfad+"/")
	}
	if s.anzeigen != nil { // a display's page: its own key, at home only (homes#637)
		for _, m := range []string{pages.AnzeigePfad, pages.AnzeigePfad + "/"} {
			rs = append(rs, modul.Route{Muster: m, Handler: pages.Anzeige(f), Klasse: modul.Offen})
		}
	}
	rs = append(rs, zertifikatRouten(f)...)
	rs = append(append(append(rs, haVerbinden(s)...), haAlltag(s, f)...), homesSetup(s)...)
	if s.gaeste != nil && s.napi.HA != nil { // a guest's page (ADR 0007): Laib's route lets /gast/ past Authelia, at home only; the token and the address decide
		rs = append(rs, modul.Route{Muster: pages.GastPrefix, Klasse: modul.Offen,
			Handler: pages.Gast(pages.StartConfig{HA: s.napi.HA, Witness: s.napi.Witness, Gaeste: s.gaeste, GastMusik: gastMusikOf(s), Favorites: s.favorites, Inverted: s.inverted, Loc: s.hh.Loc, Notify: s.notify, PublicURL: s.publicURL, AlsHAApp: s.alsApp, AppVersion: s.napi.AppVersion, Programm: s.programm})})
	}
	return rs
}

// kontaktServer serves the one page without a login on its own listener
// (HOMES_KONTAKT_LISTEN, owner 2026-11-07): nothing but pages.KontaktServer
// is registered there, so no routing mistake on the public host reaches
// another Homes route. Unset (or no HOMES_KONTAKT_URL): no listener.
func kontaktServer(ctx context.Context, st site) {
	addr := os.Getenv("HOMES_KONTAKT_LISTEN")
	if addr == "" || st.kontaktURL == "" && st.teaserHost == "" {
		return
	}
	cfg := pages.StartConfig{Antworten: st.antworten, Teilen: st.napi.Teilen, DNS: net.DefaultResolver, PhoneCountry: st.hh.PhoneCountry, KontaktURL: st.kontaktURL,
		TeaserHost: st.teaserHost, TeaserPerson: st.teaserPerson, Zugang: st.zugang, Notify: st.notify, PublicURL: st.publicURL}
	srv := &http.Server{Addr: addr, Handler: pages.KontaktServer(cfg), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second,
		WriteTimeout: 20 * time.Second, MaxHeaderBytes: 8 << 10}
	go func() {
		<-ctx.Done()
		srv.Close()
	}()
	go func() {
		protokoll.Printf("homes: the contacts' page on %s for %s, nothing else there", protokoll.Wort(addr), protokoll.Wort(st.kontaktURL))
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			protokoll.Printf("homes: the contacts' page: %v", err)
		}
	}()
}

// familyOf is what the family's pages are built from: the backends the
// site has, and what Homes keeps itself.
func familyOf(s site) pages.StartConfig {
	// the family's pages (haus#12): each card only from a backend that is set; a
	// page whose backend is not set says what is missing (laib#418)
	family := pages.StartConfig{Auftraege: s.napi.Brett != nil && !s.napi.OhneAuftraege, Brett: s.napi.Brett, Podcasts: s.podcasts, Gesehen: s.gesehen, Mix: s.mix, Laib: s.ops, Witness: s.napi.Witness, LaibURL: s.laibURL, HA: s.napi.HA, Energy: s.napi.Energy, Calendar: s.hh.Calendar, Contacts: s.hh.Contacts,
		Notes: s.hh.Notes, Library: s.hh.Library, Judge: s.hh.Judge, Docs: s.hh.Documents, Stapel: s.hh.Stapel, Loc: s.hh.Loc, Favorites: s.favorites, Rundgang: s.rundgangToken != "", WLAN: bumper.FromEnv(), Bote: s.bote,
		Samba: s.samba, SambaHost: s.sambaHost, Usage: s.usage, PublicURL: s.publicURL, Welcome: s.welcome, STT: s.stt,
		HAPublicURL: s.haPublic, Inverted: s.inverted, RadicalePublicURL: s.radicale, Views: s.views,
		DocumentsMail: s.docsMail, PaperlessPublicURL: s.paperlessPublic, PaperlessLANOnly: s.paperlessLAN, Sicherung: s.napi.Sicherung,
		Reitti: s.napi.Reitti, Module: s.napi.Module, Einrichtung: s.napi.Einrichtung, PhoneCountry: s.hh.PhoneCountry, Gesichter: s.gesichter, Netz: s.netz, KinderListe: s.kinderListe}
	family.Archive, family.ArchivURL = archivOf(s)
	family.Antworten, family.DNS, family.KontaktURL, family.Plugins, family.AppsURL, family.AppVersion = s.antworten, net.DefaultResolver, s.kontaktURL, s.plugins, s.napi.AppsURL, s.napi.AppVersion
	if s.hh.Contacts != nil && !s.familieAus { // Familie, Wer ist wer? and the book „Familie“ (ADR 0005 §2, §5)
		family.Familie = &familie.Familie{Dav: s.hh.Contacts, Dir: s.dataDir, Land: s.hh.PhoneCountry, Handy: s.antworten}
	}
	family.Tags = s.napi.Tags // a tag's page and the wishes for its automations (ADR 0004 §5, §8)
	family.Zugang = s.zugang  // the teaser's access requests, for the admins' Start and /zugang (owner 2026-11-08)
	if s.napi.HA != nil {
		family.Gaeste, family.GastMusik = s.gaeste, gastMusikOf(s) // Box → Gäste (ADR 0007)
	}
	family.Anzeigen, family.AlsHAApp, family.HAWahl = s.anzeigen, s.alsApp, s.haWahl
	family.Programm = s.programm // the Kobo's
	family.Zertifikate, family.FotosTuer = s.zertifikate, s.fotosTuer
	family.Kinder = s.kinder
	family.Wartet, family.Weg = s.napi.Wartet, s.weg
	if s.zuordnen != nil {
		family.Zuordnen = s.zuordnen
	}
	// the lists, the music wish list and the shelf, before any page takes its copy of family
	family.Einkauf, family.Wuensche = s.hh.Einkauf, s.hh.Wuensche
	if s.hh.Wuensche != nil {
		family.Discogs = s.hh.Wuensche.Regale
	}
	family.OhneEnergie = s.napi.OhneEnergie
	family.Papierkorb = &papierkorb.Korb{Dir: s.dataDir} // haus#174: family deletes, for 30 days
	family.Daten = s.dataDir                             // the printers' last known addresses (owner 2026-11-14)
	family.MusicInbox = s.musik
	if family.MusicInbox != "" { // haus#107: the music inbox beets sorts in
		if fi, err := os.Stat(family.MusicInbox); err != nil || !fi.IsDir() {
			protokoll.Printf("homes: HOMES_MUSIC_INBOX %s is not a folder (yet): uploads answer 503 until it is", protokoll.Wort(family.MusicInbox))
		}
	}
	if s.napi.UploadDir != "" { // haus#68: the page's way into Paperless's inbox, the app's folder
		family.Ablage = napi.NewUploads(s.napi.UploadDir)
	}
	return family
}

// anzeigenOf are the household's displays kept in dir; nil when their file cannot be read.
func anzeigenOf(dir string) *anzeige.Store {
	s, err := anzeige.Open(dir)
	if err != nil {
		protokoll.Printf("homes: the displays: %v", err)
		return nil
	}
	return s
}

// zertifikatRouten: Caddy asks who may see the photos from anywhere, a new device fetches its certificate (ADR 0013).
func zertifikatRouten(f pages.StartConfig) []modul.Route {
	if f.Zertifikate == nil {
		return nil
	}
	h := pages.Zertifikat(f)
	return []modul.Route{{Muster: pages.ZertifikatPfad, Handler: h, Klasse: modul.Offen}, {Muster: pages.ZertifikatPfad + "/", Handler: h, Klasse: modul.Offen}}
}

// zertifikateOf are the devices for the photos from anywhere, kept in dir; nil without that door, and when their file cannot be read.
func zertifikateOf(dir, tuer string) *zertifikat.Store {
	if tuer == "" {
		return nil
	}
	s, err := zertifikat.Open(dir)
	if err != nil {
		protokoll.Printf("homes: the devices for the photos: %v", err)
		return nil
	}
	return s
}

// gastMusikOf is the music a guest may be given (ADR 0007 §2): the app's
// player's stations and playlists; nil without either.
func gastMusikOf(s site) *pages.GastMusik {
	if s.napi.HA == nil || s.napi.Radio == nil && s.napi.Sammlung == nil && s.podcasts == nil {
		return nil
	}
	m := &pages.GastMusik{Boxen: s.napi.Boxen, Radio: s.napi.Radio, Ueber: s.napi.Ueber, Pods: s.podcasts}
	if s.napi.Sammlung != nil {
		a := s.napi.Sammlung
		m.Listen, m.Alles, m.Lieder, m.Bild, m.Welle, m.Text, m.Ton = a.Listen, a.FuerGast, a.Stuecke, a.Bild, a.Welle, a.Text, a.Ton
	}
	return m
}

// archivOf is who has a message archive and where it opens: archiv.<domain>,
// one name for every person's (laib's archiv template); none with sicherung off.
func archivOf(s site) (map[string]bool, string) {
	if s.napi.Sicherung == nil || len(s.archive) == 0 {
		return nil, ""
	}
	wer := map[string]bool{}
	for person := range s.archive {
		wer[person] = true
	}
	return wer, einrichten.Web("archiv", s.domain)
}

// eigenOf is what /napi/kann adds for one person: „archiv“ with a message
// archive, as the pages' „Dein Archiv“; and with the household's documents
// address (HOMES_DOCUMENTS_MAIL, laib's PAPERLESS_MAIL_FILTER_TO)
// „dokumente-adresse“ and the person's own, <login>+doc+@<its domain>
// (owner 2026-11-10), which laib's templates/paperless files as theirs.
func eigenOf(s site) func(string, *modul.Kann) {
	archiv, _ := archivOf(s)
	_, domain, mail := strings.Cut(s.docsMail, "@")
	return func(uid string, k *modul.Kann) {
		if archiv[uid] {
			k.MehrDazu("archiv")
		}
		if login := strings.ToLower(uid); mail && adressLogin.MatchString(login) {
			k.MehrDazu("dokumente-adresse")
			k.DokumenteAdresse = login + "+doc+@" + domain
		}
	}
}

// regalVon is the audiobooks' shelf; a series or a book without a picture in its folder gets Deezer's.
func regalVon(dataDir string) *buecher.Regal {
	r := buecher.FromEnv(dataDir, haapp.An() || allein.An())
	if r == nil {
		return nil
	}
	d := deezer.New(abruf.Fetcher{})
	keins := func(raw []byte, err error) ([]byte, error) {
		if errors.Is(err, deezer.ErrKeines) {
			err = buecher.ErrKeinBild
		}
		return raw, err
	}
	r.Aussen = func(ctx context.Context, name string) ([]byte, error) { return keins(d.Bild(ctx, name)) }
	r.AussenCover = func(ctx context.Context, b buecher.Buch) ([]byte, error) {
		return keins(d.Cover(ctx, b.Reihe, b.Titel, b.Autor))
	}
	return r
}

// coverHolen finds the audiobooks' missing covers, one every two seconds.
func coverHolen(ctx context.Context, h *player.Service) {
	if h != nil {
		h.Regal.BilderHolen(ctx, 2*time.Second)
	}
}

// adressLogin is a login fit for an address, as laib's templates/paperless takes one.
var adressLogin = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,62}$`)

// seiten is the family's pages and the Box's.
func seiten(s site) []modul.Route {
	var rs []modul.Route
	mit := func(k modul.Klasse) func(string, http.HandlerFunc) {
		return func(muster string, h http.HandlerFunc) {
			rs = append(rs, modul.Route{Muster: muster, Handler: h, Klasse: k})
		}
	}
	person, admin := mit(modul.Person), mit(modul.Admin)
	family := familyOf(s)
	if s.napi.Einrichtung != nil { // the app's Für dich, the page's rows (homes#362)
		s.napi.Einrichtung.Liste = pages.AppListe(family)
	}
	start := pages.Start(family) // one: the page and its Braucht dich share laib's status (haus#67)
	person("/start", start)
	live := &pages.Live{HA: family.HA} // the pages' push: Home Assistant's changes and Homes' own
	person(pages.LivePath, live.ServeHTTP)
	if s.antworten != nil { // a correction on its way to the phone, and the phone's report (field bug 2026-11-29)
		s.antworten.Beobachten(func(f kontaktantwort.Frage) { live.Tell(pages.KorrekturLive(f.ID)) })
		s.antworten.KartenBeobachten(func(wer, uid string) { live.Tell(kontaktantwort.KarteLive(wer, uid)) }) // a contact's card fresh from the phone (owner 2026-12-01)
	}
	if s.gesehen != nil { // haus#152: the film and book wish list, told like the other lists
		s.gesehen.Changed = func(r caldav.ListRef) { live.Tell(pages.ListeLive(r)) }
	}
	if l := s.hh.Einkauf; l != nil || s.hh.Wuensche != nil { // haus#118: the list, ticked on one phone, fetched again on the others
		if l == nil { // einkauf off: the music wish list's lists are musik's own (ADR 0001 H4)
			l = s.hh.Wuensche.Listen
		}
		l.Changed = func(r caldav.ListRef) { live.Tell(pages.ListeLive(r)) }
	}
	gs := pages.Gruppen(family) // each module's pages (ADR 0001 §1, homes#243)
	for _, name := range slices.Sorted(maps.Keys(gs)) {
		rs = append(rs, gs[name]...)
	}
	person(pages.StartBoxPath, start)
	person(pages.HoerenSehenPath, pages.InDerApp(family, ""))
	person(pages.ZahnradPath, pages.Zahnrad(family))
	if f := einrichten.Web("photos", s.domain); f != "" { // the area „fotos“: Immich itself
		person("/fotos", http.RedirectHandler(f, http.StatusSeeOther).ServeHTTP)
	}
	person(pages.SpurenPath, start) // Start's traces of what the box lacks (ADR 0001 §10)
	person(pages.AnfordernPath, pages.Anfordern(family))
	person(pages.ModulPages, pages.ModulSeite(family))     // a module, admins: where a wish leads
	person(pages.MeineDatenPath, pages.MeineDaten(family)) // each source of the person's data and its last arrival (homes#342)
	person(pages.ArchivPath, pages.Archiv(family))         // her archive's card: published and live (ADR 0005 §8)
	person(pages.ArchivLivePath, pages.Archiv(family))
	eine := http.RedirectHandler(warten.Pfad, http.StatusFound).ServeHTTP // one place since 2026-12-22; old links, a phone's notification
	person("/wartet", eine)
	person("/aufgaben", eine)
	admin("/box/aufgaben", eine)
	admin(pages.ZugangPath, pages.Zugang(family))                   // the teaser's access requests, admins (owner 2026-11-08)
	person(warten.Pfad, pages.InDerApp(family, ""))                 // what is for the person to do: the app's screen
	person("/willkommen", pages.Willkommen(family))                 // hello and the next steps (haus#56)
	person(pages.EinrichtenPages, pages.Einrichten(family))         // a module's setup, ticked by hand (owner 2026-11-04)
	admin("/adresse", pages.Adresse(family))                        // the household's address (laib#561)
	admin("/adresse/vorschlagen", pages.AdresseVorschlagen(family)) // its form, a proposal to Laib
	person("/abmelden", pages.Abmelden(s.publicURL))                // Authelia's logout, back to Homes (haus#61)
	if a := s.napi.AppsURL; a != "" {                               // the area „apps“ for an app that does not read apps_url
		person("/apps", http.RedirectHandler(a+"/", http.StatusSeeOther).ServeHTTP)
	}
	person(pages.SymbolPath, pages.Symbol()) // the icon and the web app manifest (owner 2026-11-02)
	boxCfg := pages.BoxConfig{Laib: s.ops, LaibURL: s.laibURL, Tickets: s.tickets, Anmeldung: s.anmeldung, Family: family, Voice: s.voice, Devices: s.store, Origin: s.publicURL, Messen: s.napi.Messen}
	box := pages.BoxPage(boxCfg)
	admin("/box", box)
	admin(pages.ClaudePath, pages.ClaudeAnmelden(boxCfg)) // laib#1561, admins only
	admin("/box/einladen", pages.Einladen(boxCfg))        // the card "Person einladen" (haus#56)
	admin("/box/geraete", pages.Geraete(s.store, s.publicURL, family))
	person("/pair-device", pages.PairDevice(s.store, family)) // the app's own pairing path (haus#6)
	admin("/box/", box)
	person("/", pages.Elsewhere(family)) // "/" is Start; every path not served is a 404 with the way there
	return rs
}

// musicInboxMount is where laib's homes template mounts the music inbox
// (laib#639); Homes takes it when HOMES_MUSIC_INBOX names none.
const musicInboxMount = "/musik-eingang"

// musicInbox is the music inbox's folder: HOMES_MUSIC_INBOX, else the
// template's mount when it is there; "" without one.
func musicInbox() string {
	if d := os.Getenv("HOMES_MUSIC_INBOX"); d != "" {
		return d
	}
	if fi, err := os.Stat(musicInboxMount); err == nil && fi.IsDir() {
		return musicInboxMount
	}
	return ""
}

// tellNewEpisodes looks for new episodes every podcasts.Takt and tells each
// to who subscribed, through bote-notify (laib#1360) — only with it, so no
// episode is taken as told before anyone could be.
// tickWishes looks every wishEvery whether a wish on the music wish list
// has arrived in the music (with Jellyfin), moves it on and tells who
// wished it; and looks up again where a wish is that MusicBrainz did not
// answer for.
func tickWishes(ctx context.Context, w *einkauf.Wuensche, n *notify.Client) {
	t := time.NewTicker(wishEvery)
	defer t.Stop()
	for {
		if err := w.Nachsuchen(ctx); err != nil {
			protokoll.Printf("homes: musikwünsche: looking up again: %v", err)
		}
		done, err := w.Pruefen(ctx)
		if err != nil {
			protokoll.Printf("homes: musikwünsche: %v", err)
		}
		for _, d := range done {
			protokoll.Printf("homes: musikwunsch arrived for %q", d.Person)
			if d.Person == "" {
				continue
			}
			if err := n.Tell(ctx, d.Person, d.Satz); err != nil {
				protokoll.Printf("homes: musikwunsch: telling %s: %v", d.Person, err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// wishEvery is how often the music is asked for the wishes.
const wishEvery = 15 * time.Minute

func tellNewEpisodes(ctx context.Context, pods *podcasts.Service, n *notify.Client) {
	t := time.NewTicker(podcasts.Takt)
	defer t.Stop()
	said := false
	for {
		msgs, err := pods.Neue(ctx) // also for the voice, which plays the newest
		if err != nil {
			protokoll.Printf("homes: podcasts: looking for new episodes: %v", err)
		}
		for _, m := range msgs {
			if n == nil {
				break
			}
			if err := n.Tell(ctx, m.Person, m.Text); err != nil {
				protokoll.Printf("homes: podcasts: telling %s: %v", m.Person, err)
			}
		}
		if n == nil && !said {
			protokoll.Printf("homes: podcasts: no bote-notify (HOMES_NOTIFY_KEY): new episodes are not told")
			said = true
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// ensureHaushalt makes, in the household's one Radicale account, the
// collections of the modules that are on (ADR 0001 H5): the calendar for
// kalender and konto, the address book for kontakte and konto, the
// shopping list for einkauf (haus#118), the music wish list for musik;
// trying again with a growing pause while Radicale does not answer; done
// once they are there.
func ensureHaushalt(ctx context.Context, c *caldav.Client, l *modul.Liste) {
	var steps []func(context.Context) error
	if l.An("kalender") || l.An("konto") {
		steps = append(steps, c.EnsureCalendar)
	}
	if l.An("kontakte") || l.An("konto") {
		steps = append(steps, c.EnsureBook)
	}
	for _, list := range []struct {
		modul string
		ref   caldav.ListRef
		name  string
	}{{"einkauf", caldav.Einkauf, einkauf.Name}, {"musik", einkauf.MusikListe, einkauf.MusikName}} {
		if l.An(list.modul) {
			steps = append(steps, func(ctx context.Context) error { return c.EnsureList(ctx, list.ref, list.name) })
		}
	}
	wait := 10 * time.Second
	for len(steps) > 0 {
		tctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		var errs []error
		for _, step := range steps {
			errs = append(errs, step(tctx))
		}
		cancel()
		err := errors.Join(errs...)
		if err == nil {
			protokoll.Printf("homes: Haushalt: the collections of the modules on are there")
			return
		}
		protokoll.Printf("homes: Haushalt: making the collections: %v (again in %v)", err, wait)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		wait = min(wait*2, 10*time.Minute)
	}
}

func main() {
	if len(os.Args) > 1 { // a one-shot command, not the server
		os.Exit(command(context.Background(), os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
	}
	alsApp := haStart() // on a bare Home Assistant, without Laib (homes#702)
	ops := &laib.Client{URL: env("LAIB_URL", "http://host.containers.internal:5900"), Token: os.Getenv("LAIB_TOKEN")}
	proxySecret := geheimnis(ops.Token, alsApp)
	dataDir := env("HOMES_DATA", "/data")
	store, err := devices.Open(dataDir)
	if err != nil {
		protokoll.Fatalf("homes: devices: %v", err)
	}
	store.Fort = samba.FromEnv().Fort                                        // whose phones are refused: nobody's of the household any more, the module on or off
	assistent.Set(os.Getenv("HOMES_ASSISTANT"), os.Getenv("HOMES_WAKEWORD")) // box.yml assistant: and wakeword: (said); "Homes", "Okay Nabu" without
	cfg := napi.Config{Laib: ops, Witness: &schalter.Witness{Laib: ops}}     // who switched what (haus#89)
	cfg.Unterwegs = &napi.Unterwegs{Store: store}                            // a phone's finger outside the house (ADR 0009 §8)
	cfg.Whoami = func(b string) (string, bool) {
		d, ok := store.Lookup(b)
		return d.UID, ok
	}
	cfg.Validate = func(_ context.Context, b string) bool { _, ok := store.Lookup(b); return ok } // only phones paired through Homes, nothing old (laib ADR 0022 §4)
	verbunden := haVerbunden(dataDir)
	kinderBuch := kinder.In(dataDir)
	cfg.Kind = kinderBuch.Ist
	haAusweis := haPersonen(alsApp, verbunden, &cfg)
	// one favorites store for the pages' ☆ and the app's start screen
	cfg.Favorites = favoriten.Open(dataDir)
	if cfg.HA, err = ha.FromEnv(); err != nil { // the house paths and the event stream from HA; unset, 404
		protokoll.Fatalf("homes: %v", err)
	}
	nt := notify.FromEnv()                         // a message to one person, through bote-notify itself (laib#1360)
	cfg.Tags = tagDienst(cfg.HA, ops, nt, dataDir) // what a tag does (ADR 0004 §4, §8)
	if cfg.Energy, err = energie.FromEnv(); err != nil {
		protokoll.Fatalf("homes: %v", err)
	}
	// laib ADR 0017: the Haushalt MCP source; a tool only when its backend is set
	hh, err := haushalt.FromEnv()
	if err != nil {
		protokoll.Fatalf("homes: %v", err)
	}
	hh.Version = Version
	var pods *podcasts.Service
	if pods = podcasts.FromEnv(dataDir); pods != nil {
		hh.Podcasts, cfg.Hoeren, cfg.Radio = pods, player.Open(regalVon(dataDir), dataDir), radio.FromEnv()
	}
	gs := gesehenFromEnv(hh.Calendar, cfg.Hoeren)
	if hh.Calendar != nil {
		hh.Einkauf = einkauf.Open(hh.Calendar) // haus#118: the household's shopping list, haus/einkauf
		hh.Einkauf.Merken(dataDir)
		// a shared song goes on haus/liste-musik, with its stages and where it is (MusicBrainz)
		hh.Wuensche = &einkauf.Wuensche{Listen: hh.Einkauf, Dir: dataDir, MB: musicbrainz.New(hh.Fetcher)}
		if jf := jellyfin.FromEnv(); jf != nil { // laib#695: "hast du schon", and arrived wishes ticked off
			hh.Wuensche.Bib = jf
		}
		if app := discogs.AppFromEnv(); app != nil { // each person's own Discogs, through the household's app (laib#696)
			hh.Wuensche.Regale = &discogs.Regale{App: app, Dir: dataDir}
		}
	}
	wahl := haWahl(alsApp, dataDir)
	haEinkauf(alsApp, &hh, cfg.HA, wahl, dataDir)
	cfg.Haushalt = hh       // the same backends for /napi (kontakte, gemeinsam, merken)
	cfg.Konto = hh.Calendar // haus#218: the phone's Homes account, on the same Radicale account
	cfg.Papierkorb = &papierkorb.Korb{Dir: dataDir}
	// haus#10: the camera capture into the share's Paperless consume folder; unset, 404
	if cfg.UploadDir = os.Getenv("HOMES_UPLOAD_DIR"); cfg.UploadDir != "" {
		if fi, err := os.Stat(cfg.UploadDir); err != nil || !fi.IsDir() {
			protokoll.Printf("homes: HOMES_UPLOAD_DIR %s is not a folder (yet): uploads answer 503 until it is", protokoll.Wort(cfg.UploadDir))
		} else if err := napi.SweepUploads(cfg.UploadDir); err != nil { // parts a stopped Homes left staged
			protokoll.Printf("homes: HOMES_UPLOAD_DIR: sweeping staged parts: %v", err)
		}
	}
	// haus#207, laib ADR 0029: the message archives' inbox, one folder per
	// person, where the app's phone backups land; unset, /napi/sicherung is 503
	var archive map[string]napi.ArchivIntern
	if dir := os.Getenv("HOMES_ARCHIV_DIR"); dir != "" {
		cfg.Sicherung = napi.NewSicherung(dir, dataDir)
		// a new phone's restore (haus#209): each person's archive for the WhatsApp media,
		// HOMES_ARCHIV_INTERN and HOMES_ARCHIV_SECRET_<PERSON>; without them the media answer 503
		archive = napi.ArchivInternFromEnv(os.Getenv)
		cfg.Sicherung.SetArchive(archive)
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			protokoll.Printf("homes: HOMES_ARCHIV_DIR %s is not a folder (yet): backups answer 503 until it is", protokoll.Wort(dir))
		}
	}
	// the app's Standortverlauf (owner 2026-11-02): Reitti inside the box,
	// HOMES_REITTI_URL (http://host.containers.internal:<port>); unset, /napi/standort is 503
	cfg.Reitti = reitti.FromEnv(dataDir)
	haPublic := pages.AppURL(pages.OnDomain(os.Getenv("HOMES_HA_PUBLIC_URL"), os.Getenv("HOMES_PUBLIC_URL"))) // haus#64
	if haPublic == "" && os.Getenv("HOMES_HA_PUBLIC_URL") != "" {
		protokoll.Printf("homes: HOMES_HA_PUBLIC_URL %q is not an http(s) address: no link to Home Assistant", protokoll.Wort(os.Getenv("HOMES_HA_PUBLIC_URL")))
	}
	radicalePublic := pages.AppURL(pages.OnDomain(os.Getenv("HOMES_RADICALE_PUBLIC_URL"), os.Getenv("HOMES_PUBLIC_URL"))) // haus#66
	if radicalePublic == "" && os.Getenv("HOMES_RADICALE_PUBLIC_URL") != "" {
		protokoll.Printf("homes: HOMES_RADICALE_PUBLIC_URL %q is not an http(s) address: no link to Radicale, no addresses for the phone", protokoll.Wort(os.Getenv("HOMES_RADICALE_PUBLIC_URL")))
	}
	laibURL := env("LAIB_PUBLIC_URL", "https://laib."+env("LAIB_DOMAIN", "example"))
	cfg.AppsURL = pages.AppURL(os.Getenv("HOMES_APPS_URL"))          // laib Ablauf L-164
	cfg.LaibURL = laibURL                                            // „Zur Entscheidung“ on a card that talks an Inbox entry through (laib#1429)
	docsMail := pages.MailAddress(os.Getenv("HOMES_DOCUMENTS_MAIL")) // haus#68
	if docsMail == "" && os.Getenv("HOMES_DOCUMENTS_MAIL") != "" {
		protokoll.Printf("homes: HOMES_DOCUMENTS_MAIL %q is not one plain address: no mail button", os.Getenv("HOMES_DOCUMENTS_MAIL"))
	}
	paperlessPublic := pages.AppURL(pages.OnDomain(os.Getenv("HOMES_PAPERLESS_PUBLIC_URL"), os.Getenv("HOMES_PUBLIC_URL")))
	paperlessLAN, _ := strconv.ParseBool(os.Getenv("HOMES_PAPERLESS_LAN_ONLY"))
	b := bote.FromEnv() // the Sprechen field (haus#12): with the Bote's key only (laib#215)
	// haus#50: counted for usage-metrics, flushed every five minutes; the voice
	// from HA's Assist runs every minute, as HA keeps only the last ten
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	counter := usage.FromEnv(os.Getenv)
	var voice *usage.Voice
	if counter != nil && cfg.HA != nil {
		voice = &usage.Voice{HA: cfg.HA, Counter: counter, Since: time.Now(), Log: protokoll.Printf}
	}
	cfg.AppVersion = appversion.New(hh.Fetcher)
	mischer := mixFromEnv(hh.Fetcher, dataDir, hh.Loc)
	cfg.Ueber = ueberFromEnv(mischer, hh.Fetcher, dataDir)
	cfg.Sammlung, cfg.Party = sammlungFromEnv(mischer, hh.Fetcher, dataDir), party.FromEnv()
	st := site{napi: cfg, hh: hh, store: store, ops: ops, proxySecret: proxySecret, laibURL: laibURL,
		publicURL: os.Getenv("HOMES_PUBLIC_URL"), tickets: werkstatt.FromEnv(), anmeldung: werkstatt.AnmeldungFromEnv(), favorites: cfg.Favorites, bote: b, notify: nt, podcasts: pods, gesehen: gs, mix: mischer,
		samba: samba.FromEnv(), sambaHost: os.Getenv("HOMES_SAMBA_HOST"),
		usage: counter, voice: voice, welcome: true,
		stt:      pages.STT{Provider: os.Getenv("HOMES_STT_PROVIDER"), Language: env("HOMES_STT_LANGUAGE", "de")},
		haPublic: haPublic, inverted: pages.InvertedFromList(os.Getenv("HOMES_COVER_INVERTED")),
		radicale: radicalePublic, views: ansicht.Open(dataDir), dataDir: dataDir, kinderListe: kinderBuch,
		docsMail: docsMail, paperlessPublic: paperlessPublic, paperlessLAN: paperlessLAN, musik: musicInbox(), boteSignal: strings.TrimSpace(os.Getenv("HOMES_BOTE_SIGNAL")),
		domain: einrichten.Domain(os.Getenv("HOMES_PUBLIC_URL")), archive: archive, gesichter: gesichter.FromEnv(dataDir),
		antworten: &kontaktantwort.Store{Path: filepath.Join(dataDir, kontaktantwort.Datei)}, kontaktURL: os.Getenv("HOMES_KONTAKT_URL"),
		teaserHost: os.Getenv("HOMES_TEASER_HOST"), teaserPerson: os.Getenv("HOMES_TEASER_PERSON"), zugang: &zugang.Store{Path: filepath.Join(dataDir, zugang.Datei)},
		appSHA: os.Getenv("HOMES_APP_SHA256"), gaeste: gast.Oeffnen(dataDir), weg: warten.OpenWeg(dataDir), rundgangToken: os.Getenv("HOMES_RUNDGANG_TOKEN")}
	st.anzeigen, st.alsApp, st.haWahl, st.haAusweis, st.haMenschen = anzeigenOf(dataDir), alsApp, wahl, haAusweis, haMenschen(alsApp, dataDir)
	st.haVerbunden = verbunden
	st.fotosTuer = strings.TrimRight(os.Getenv("HOMES_FOTOS_TUER"), "/")
	st.zertifikate = zertifikateOf(dataDir, st.fotosTuer)
	st.napi.STT = st.stt                     // the Aufträge' dictation hears as the Sprechen field does
	st.napi.Bote = b                         // the app's Sprechen tile speaks to the Bote as the web's field
	st.napi.Brett = brett.FromEnv()          // the Aufträge: the board's door in the bote pod, not Laib (laib ADR 0038 §4)
	st.napi.Katalog = judge.KatalogFromEnv() // a card's model: llama's own list (laib ADR 0038, amendment 2026-12-05)
	st.napi.Hausmodell = judge.FromEnv()     // the Besprechung's household model (laib ADR 0038, amendment 2026-12-05)
	mitLease(b, st.napi.Hausmodell)
	st.napi.Notify = st.notify // a long Sprechen answer the person left, to their chat
	st.zuordnen = openZuordnen(filepath.Join(dataDir, "zuordnen.json"), hh.Token)
	st.plugins = plugin.Open(plugin.FromEnv(os.Environ()), filepath.Join(dataDir, "plugins.json"))
	st.napi.Antworten, st.napi.KontaktURL = st.antworten, st.kontaktURL // the phone's accepted corrections of its own contacts; the links it asks for
	st.napi.Teilen = &teilen.Store{}                                    // Kontakt austauschen: in memory only, a restart ends every session
	st.hh.Wessen = st.gesichter.Wessen                                  // handy_firmen: the Immich key owner's own phone contacts, nobody else's
	st.netz = netzVon(st.gesichter)                                     // the relations after each hourly run, the phone books read once a day (owner 2026-11-09)
	start := st                                                         // what the list is built from again once Laib says what runs (dienstePflegen)
	st.napi.Module = logModule(&st)                                     // HOMES_MODULE_AUS takes what it switches off out of st
	st.napi.Eigen = eigenOf(st)                                         // the app's „Dein Archiv“ and Dokumente-Adresse, once the modules are off as asked
	st.napi.Einrichtung = einrichtung(st, devices.Gekoppelt(store), geraeteGesehen(jellyfin.KeyFromEnv(), st.ops))
	umbenennenStart(ctx, umbenennen{dir: dataDir, konto: os.Getenv("HOMES_RADICALE_USER"), views: st.views, korb: &papierkorb.Korb{Dir: dataDir},
		karten: st.hh.Contacts, zaehler: counter}) // what is stored under Haus' names, once (laib#1021)
	messenAnschliessen(&st)
	tagsAnschliessen(ctx, st)
	st.napi.Wartet = wartenOf(st) // what waits for a person: one count for the badge, Start, /fuer-dich, the Box (owner 2026-12-11)
	telefoneAnschliessen(ctx, &st)
	// the counter stops only once the server has: a page is counted after
	// it is answered, so the last flush waits for the requests under way (#92)
	counting, stopCounting := context.WithCancel(context.Background())
	defer stopCounting()
	flushed := make(chan struct{})
	go func() { st.usage.Run(counting, 5*time.Minute); close(flushed) }()
	go st.voice.Run(ctx, time.Minute)
	go coverHolen(ctx, st.napi.Hoeren)
	go st.kinder.Wecken(ctx, familyOf(st))                                 // the alarm clocks of the children's displays
	go st.napi.Boxen.SenderHalten(ctx)                                     // a station that failed goes on when it delivers again
	go pages.AnzeigenHorchen(ctx, st.napi.HA, st.anzeigen, 10*time.Second) // a display learns at once what is new
	if hh.Calendar != nil {                                                // the collections there from the start (owner 2026-10-24), of the modules on
		go ensureHaushalt(ctx, hh.Calendar, st.napi.Module)
	}
	go quellenWegStart(ctx, st.hh.Contacts, dataDir) // once: the „Quelle:“ lines out of the firm cards (owner 2026-11-05)
	startLeaf(ctx, st)
	laufwerkAnschliessen(ctx, &st, samba.FromEnv(), time.Hour)
	go schliesseWuensche(ctx, ops, st.napi.Module, time.Minute) // a wish for what is on now is done (ADR 0001 §10)
	go dienstePflegen(ctx, start, st.napi.Module, 30*time.Second, time.Hour)
	go st.napi.AppVersion.Laufen(ctx, 5*time.Minute)
	go bandsVorholen(ctx, st.napi)
	go st.hh.Podcasts.Pruefen(ctx)
	go pages.AnzeigenLaden(ctx, familyOf(st), time.Minute)                      // a display's plug on and off, so its battery lasts
	go store.Pflegen(ctx, time.Hour)                                            // phones long away, or of someone gone, are forgotten
	go st.gaeste.Pflegen(ctx, time.Hour)                                        // what a guest kept goes with the invitation
	go st.plugins.Pflegen(ctx, 5*time.Minute)                                   // a plugin's tasks reach Homes while it is open, looked at or not
	go st.gesichter.Pflegen(ctx, time.Hour, st.hh.Contacts, st.antworten.Handy) // Immich hourly; its names to the owner's phone through the corrections its app writes
	st.programm = pages.KoboProgramm("/kobo.gz", "/kobo.tar")
	vorn, dort := haGetrennt(tabelle(st), alsApp)
	mux := aufstellen(st, vorn)
	haOeffnen(ctx, st, dort, store.Fort)
	addr := env("HOMES_LISTEN", "127.0.0.1:8650")
	haAssistent(ctx, alsApp, mux)
	addr, haus := haTueren(ctx, alsApp, proxySecret, addr, st.haMenschen, mux)
	mux = haAppBruecke(ctx, st, proxySecret, dataDir, mux, haus)
	protokoll.Printf("homes %s: listening on %s as %s, laib %s, home assistant %v, haushalt %d tools, memory library %v (tidy-up %v), uploads %q, the Bote %v, counting %v (voice %v), pages only behind the proxy secret", protokoll.Wort(Version), protokoll.Wort(addr), protokoll.Wort(assistent.Name()), protokoll.Wort(ops.URL), cfg.HA != nil, len(haushalt.Tools(hh)), hh.Library != nil, hh.Judge != nil, protokoll.Wort(cfg.UploadDir), b != nil, counter != nil, voice != nil)
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout: 3 * time.Minute} // longer than Caddy keeps a connection; no WriteTimeout: the live streams (Lesefrist is the bodies')
	kontaktServer(ctx, st) // Kontakt prüfen lassen's public page, on a listener of its own
	drained := make(chan struct{})
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shut) // waits for the requests under way
		close(drained)
	}()
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		protokoll.Fatalf("homes: %v", err)
	}
	<-drained
	stop()
	stopCounting()
	<-flushed // the last counts go out before Homes does
}

// gesehenFromEnv is Gesehen & Gehört's backends (haus#152): Jellyfin with
// its API key (HOMES_JELLYFIN_KEY, laib's media template mints it), the
// audiobooks from Homes' own player, the wish list on dav; nil when neither app is there.
func gesehenFromEnv(dav *caldav.Client, buch *player.Service) *gesehen.Service {
	g := &gesehen.Service{DAV: dav}
	if jf := jellyfin.KeyFromEnv(); jf != nil {
		g.Filme = jf
	}
	if buch != nil && buch.Regal != nil {
		g.Buecher = buch
	}
	if g.Filme == nil && g.Buecher == nil {
		return nil
	}
	return g
}

// mixFromEnv is „Musik für dich“: Jellyfin with its API key for what a
// person hears and their playlists, Homes' own music-only user for which
// folders are music; nil without both.
func mixFromEnv(f abruf.Fetcher, dir string, loc *time.Location) *mix.Service {
	key, eigen := jellyfin.KeyFromEnv(), jellyfin.FromEnv()
	if key == nil || eigen == nil {
		return nil
	}
	m := mix.Open(key, eigen.Musikordner, listenbrainz.New(f), musicbrainz.New(f), dir, loc)
	m.Liste = charts.New(f)
	return m
}

// ueberFromEnv says who a band, an author and a station is; bands by the
// ids of the household's music where there is one.
func ueberFromEnv(m *mix.Service, f abruf.Fetcher, dir string) *ueber.Service {
	var kennung func(context.Context, string) string
	if m != nil {
		kennung = m.Kennung
	}
	return ueber.Neu(f, kennung, filepath.Join(dir, "ueber.json"))
}

// bandsVorholen keeps who a band is known before somebody asks (owner
// 2026-12-28: „Am besten schon wenn wir Musik importieren“).
func bandsVorholen(ctx context.Context, c napi.Config) {
	if c.Sammlung != nil && c.Ueber != nil {
		c.Ueber.Vorholen(ctx, c.Sammlung.Baender, 10*time.Minute, 2*time.Second)
	}
}

// sammlungFromEnv is the music in the app's player, with the same two.
func sammlungFromEnv(m *mix.Service, f abruf.Fetcher, dir string) *sammlung.Service {
	key, eigen := jellyfin.KeyFromEnv(), jellyfin.FromEnv()
	if key == nil || eigen == nil {
		return nil
	}
	s := sammlung.Neu(key, eigen.Musikordner, m, dir)
	s.Worte = lrclib.New(f).Text
	s.Bereit()
	return s
}

// netzVon is the relations of g's key owner, read after each of g's
// background runs; nil without Immich.
func netzVon(g *gesichter.Gesichter) *netz.Netz {
	if g == nil {
		return nil
	}
	n := &netz.Netz{G: g}
	g.Danach = n.Rechnen
	return n
}

// tagsAnschliessen sends a wish for a tag's automation to the admins Homes
// saw, a new one to the Bote as the modules left it, and drops what waited
// too long (ADR 0004 §8).
func tagsAnschliessen(ctx context.Context, st site) {
	if t := st.napi.Tags; t != nil {
		t.Admins, t.Bote = st.napi.Einrichtung.AdminListe, st.bote
		go t.Pflegen(ctx, time.Hour)
	}
}

// telefoneAnschliessen makes each reporting phone a device in HA (ADR 0004
// §7): its registration from the paired device, removed when it is
// unpaired, and hourly what HA or the pairing lost meanwhile.
func telefoneAnschliessen(ctx context.Context, st *site) {
	if st.napi.HA == nil {
		return
	}
	t := &telefon.Telefone{HA: st.napi.HA, Dir: st.dataDir, Version: Version}
	st.napi.Telefone = t
	t.Wer = func(id string) string { // whose phone a scan's HA device is (ADR 0004 §9)
		l := st.store.List()
		if i := slices.IndexFunc(l, func(d devices.Device) bool { return d.ID == id }); i >= 0 {
			return l[i].UID
		}
		return ""
	}
	if st.napi.Tags != nil {
		st.napi.Tags.PersonVon = t.Person
	}
	st.napi.Geraet = func(b string) (telefon.Geraet, bool) {
		d, ok := st.store.Lookup(b)
		return telefon.Geraet{ID: d.ID, Name: d.Name, Person: d.UID}, ok
	}
	st.store.Weg = func(d devices.Device) {
		go func() {
			c, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
			defer cancel()
			if err := t.Entfernen(c, d.ID); err != nil {
				protokoll.Printf("homes: telefon: removing %s from Home Assistant: %v (again within the hour)", protokoll.Wort(telefon.DeviceID(d.ID)), err)
			}
		}()
	}
	go t.Pflegen(ctx, time.Hour, st.store.Gibt)
}

// tagDienst is what a tag does with HA (ADR 0004 §4, §8); nil without
// HA. A file Homes cannot read stops it rather than forget what the tags do.
func tagDienst(h *ha.Client, l *laib.Client, n *notify.Client, dir string) *tagaktion.Dienst {
	if h == nil {
		return nil
	}
	s, err := tagaktion.Open(dir)
	if err != nil {
		protokoll.Fatalf("homes: tag-aktionen: %v", err)
	}
	return &tagaktion.Dienst{HA: h, Laib: l, Notify: n, Store: s, Dir: dir, PublicURL: os.Getenv("HOMES_PUBLIC_URL")}
}

// mitLease lets the Bote's turns say „Lädt das Sprachmodell“ while the lease
// says the model loads (owner 2026-12-07); no Bote or no model, nothing.
func mitLease(b *bote.Client, j *judge.Client) {
	if b != nil && j != nil {
		b.Laedt = j.Laedt
		if b.Unterwegs != nil {
			b.Unterwegs.Laedt = j.Laedt
		}
	}
}

// wartenOf is where Homes reads what waits for a person (internal/warten):
// Laib's Inbox, the Auftragsbrett while the Aufträge are on, Homes' own
// requests.
func wartenOf(s site) *warten.Quellen {
	q := &warten.Quellen{Laib: s.napi.Laib, Zugang: s.zugang, Gaeste: s.gaeste, Tags: s.napi.Tags, HA: s.napi.HA, LaibURL: s.laibURL, HomesURL: s.publicURL}
	if !s.napi.OhneAuftraege {
		q.Brett = s.napi.Brett
	}
	return q
}
