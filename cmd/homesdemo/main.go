// Command homesdemo serves Homes' family pages against fakes: for the
// browser tests (e2e/) and to look at a page without a box. Home
// Assistant is hafake with a few lamps, a switch, a cover and a player,
// whose calls change their state as HA's do; the notes and the
// favourites are a temp folder. Every request is anna, in family and
// admins. Never for a box: there is no login and nothing is real.
//
// /demo/fehler?status=503 makes every switch fail (0: work again);
// /demo/setze?id=light.flur&state=on changes a state as if someone
// switched it elsewhere (&dimmbar=1: a lamp HA can dim); /demo/laib?ms=800&fehler=0 makes the demo's Laib
// answer its task list that slowly (or fail), and forgets the kept list.
package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"hash/fnv"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/bote"
	"github.com/mdopp/homes/internal/bote/botefake"
	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/discogs"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/plugin"

	"github.com/mdopp/homes/internal/abs"
	"github.com/mdopp/homes/internal/abs/absfake"
	"github.com/mdopp/homes/internal/ansicht"
	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/favoriten"
	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/gesehen"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
	"github.com/mdopp/homes/internal/listenbrainz"
	"github.com/mdopp/homes/internal/merken"
	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/notes"
	"github.com/mdopp/homes/internal/notify"
	"github.com/mdopp/homes/internal/notify/notifyfake"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/reitti"
	"github.com/mdopp/homes/internal/samba"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/warten"
	"github.com/mdopp/homes/internal/zugang"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8651", "where to listen")
	flag.Parse()

	fake := hafake.New("demo")
	defer fake.Close()
	fake.ApplyCalls(true)
	fake.SetRegistries(
		[]map[string]any{{"area_id": "flur", "name": "Flur", "floor_id": "eg"}, {"area_id": "kueche", "name": "Küche", "floor_id": "eg"}, {"area_id": "wohnzimmer", "name": "Wohnzimmer", "floor_id": "eg"},
			{"area_id": "buero", "name": "Büro", "floor_id": "og"}, {"area_id": "esszimmer", "name": "Esszimmer", "floor_id": "eg"}, {"area_id": "garage", "name": "Garage", "floor_id": "eg"},
			{"area_id": "waschkeller", "name": "Waschkeller", "floor_id": "keller"}, {"area_id": "garten", "name": "Garten", "floor_id": "draussen"}},
		nil,
		[]map[string]any{
			{"entity_id": "light.flur", "area_id": "flur"},
			{"entity_id": "light.kueche", "area_id": "kueche"},
			{"entity_id": "switch.kaffee", "area_id": "kueche"},
			{"entity_id": "cover.rollo", "area_id": "wohnzimmer"},
			{"entity_id": "media_player.wz", "area_id": "wohnzimmer", "platform": "music_assistant"},
			// Anna's favourites on Start, the app's preview of the tiles (homes-android#245)
			{"entity_id": "light.buero", "area_id": "buero"}, {"entity_id": "cover.esszimmer", "area_id": "esszimmer"},
			{"entity_id": "cover.wohnzimmer", "area_id": "wohnzimmer"}, {"entity_id": "cover.garage", "area_id": "garage"}, {"entity_id": "lock.haustuer", "area_id": "flur"},
			{"entity_id": "light.garten", "area_id": "garten"}, // Draußen, a floor with a lamp
			// a Voice PE still on another word: the Aktivierungswort page says Laib selects „Okay Nabu“ (owner 2026-10-30, 2026-12-04)
			{"entity_id": "select.voice_pe_aktivierungswort", "area_id": "kueche", "translation_key": "wake_word", "entity_category": "config"},
		})
	// HA's floors, as the Rundgang's relay names them: three and the garden outside
	fake.SetFloors([]map[string]any{{"floor_id": "og", "name": "Obergeschoss", "level": 1}, {"floor_id": "eg", "name": "Erdgeschoss", "level": 0},
		{"floor_id": "keller", "name": "Keller", "level": -1}, {"floor_id": "draussen", "name": "Draußen"}})
	fake.Set("select.voice_pe_aktivierungswort", "Hey Jarvis", map[string]any{"friendly_name": "Voice PE Aktivierungswort", "options": []string{"Okay Nabu", "Hey Jarvis"}})
	fake.Set("light.flur", "off", map[string]any{"friendly_name": "Flurlicht"})
	fake.Set("light.garten", "off", map[string]any{"friendly_name": "Gartenlicht"})
	fake.Set("light.kueche", "on", map[string]any{"friendly_name": "Küchenlicht", "brightness": 153, // a colour lamp: its sheet has the colour chips (owner 2026-12-09)
		"supported_color_modes": []string{"color_temp", "hs"}, "color_mode": "color_temp", "color_temp_kelvin": 4000})
	fake.Set("switch.kaffee", "off", map[string]any{"friendly_name": "Kaffeemaschine"})
	fake.Set("cover.rollo", "open", map[string]any{"friendly_name": "Rollo", "device_class": "shutter", "current_position": 60, "supported_features": 15.0})
	fake.Set("light.buero", "off", map[string]any{"friendly_name": "Bürolicht", "supported_color_modes": []string{"brightness"}})
	fake.Set("cover.esszimmer", "open", map[string]any{"friendly_name": "Esszimmerjalousien", "device_class": "blind", "current_position": 32, "supported_features": 15.0})
	fake.Set("cover.wohnzimmer", "open", map[string]any{"friendly_name": "Wohnzimmerjalousien", "device_class": "blind", "current_position": 15, "supported_features": 15.0})
	fake.Set("cover.garage", "closed", map[string]any{"friendly_name": "Garagentor Garage", "device_class": "garage", "supported_features": 3.0})
	fake.Set("lock.haustuer", "locked", map[string]any{"friendly_name": "Haustür", "supported_features": 1.0})
	power := func(name string) map[string]any {
		return map[string]any{"friendly_name": name, "device_class": "power", "unit_of_measurement": "W"}
	}
	fake.Set("sensor.pv", "3200", power("Aktuell erzeugter PV-Strom"))
	fake.Set("sensor.haus", "800", power("Aktueller Hausverbrauch"))
	fake.Set("sensor.netz", "-1600", power("Aktuelle Netz Leistung"))
	fake.Set("sensor.akku", "800", power("Aktuelle Akku Leistung"))
	fake.Set("sensor.akku_soc", "74", map[string]any{"friendly_name": "Akku-Füllstand in Prozent", "device_class": "battery", "unit_of_measurement": "%"})
	demoEnergyCounters(fake, time.Now())
	fake.Set("media_player.wz", "playing", map[string]any{"friendly_name": "Wohnzimmer", "media_title": "Abbey Road", "media_artist": "The Beatles",
		"volume_level": 0.3, "supported_features": 1.0 + 4 + 512 + 1024 + 16384})

	dir, err := os.MkdirTemp("", "homesdemo-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	os.WriteFile(filepath.Join(dir, favoriten.File), []byte(`{"anna": ["light.buero", "cover.esszimmer", "cover.wohnzimmer", "cover.garage", "light.kueche", "lock.haustuer", "vacuum.homeassistant_bumper_local"]}`), 0o600)
	notesDir := filepath.Join(dir, "notes")
	os.MkdirAll(notesDir, 0o755)
	os.WriteFile(filepath.Join(notesDir, "einkaufsliste.md"), []byte("# Einkaufsliste\n\nMilch\nBrot\n"), 0o644)
	// haus#182: a note with every element the renderer knows, for the phone layout gate
	os.WriteFile(filepath.Join(notesDir, "markdown.md"), []byte("# Markdown\n\nEin Absatz mit **fett**, *kursiv*, `code` und einem [Link](https://example.org/eine/sehr/lange/adresse/die/umbrechen/muss).\n\n"+
		"## Liste\n\n- eins\n  - eins a\n- zwei\n\n1. erst\n2. dann\n\n- [ ] offen\n- [x] erledigt\n\n> ein Zitat\n\n---\n\n```\nein Codeblock mit einer langen Zeile, die auf dem Handy nicht über den Rand darf\n```\n"), 0o644)
	os.MkdirAll(filepath.Join(notesDir, "rezepte"), 0o755)
	os.WriteFile(filepath.Join(notesDir, "rezepte", "lasagne.md"), []byte("---\nart: rezept\ntags: [kochen]\n---\n# Lasagne\n\n*Für 4 Portionen · 1 Std.*\n\n"+
		"## Zutaten\n\n- 500 g Hackfleisch\n- 2 Zwiebeln\n- 1 Dose Tomaten\n- 250 g Lasagneplatten\n\n## Zubereitung\n\n1. Soße kochen.\n2. Schichten und backen.\n"), 0o644)
	nd, err := notes.Open(notesDir)
	if err != nil {
		log.Fatal(err)
	}

	inbox := filepath.Join(dir, "musik-eingang")
	dav := davfake.New("homes", "demo")
	defer dav.Close()
	dav.AddCalendar("/homes/haushalt/", "Haushalt")
	dav.AddPrincipal("anna")
	demoTermine(dav, time.Now())
	absFake := absfake.New("demo")
	defer absFake.Close()
	pods := podcasts.Open(&abs.Client{URL: absFake.URL, Token: "demo"}, dir)
	pods.Fetch = abruf.Fetcher{AllowPrivate: true}
	cal := &caldav.Client{URL: dav.URL, User: "homes", Password: "demo", Loc: time.Local}
	list := einkauf.Open(cal)
	if err := list.Ensure(context.Background()); err != nil {
		log.Fatal(err)
	}
	if _, err := cal.MakeList(context.Background(), "", "baumarkt", "Baumarkt"); err != nil { // a named list beside it (haus#119)
		log.Fatal(err)
	}
	wishes := &einkauf.Wuensche{Listen: list, Dir: dir} // the music wish list with one wish, its stages kept
	if _, err := wishes.Wuenschen(context.Background(), merken.Lied{Kuenstler: "Wanda", Titel: "Salbei", Link: "https://youtube.com/watch?v=Ca7RfL4m744"}, "anna"); err != nil {
		log.Fatal(err)
	}
	// Anna's Discogs is connected (owner 2026-10-26: Platte erfassen on a phone is checked too); the app reaches no Discogs
	discogsKonto := func(an bool) {
		os.WriteFile(filepath.Join(dir, "discogs-konten.json"), []byte(map[bool]string{true: `{"anna":{"name":"anna","token":"t","secret":"s","seit":"2026-10-26T10:00:00Z"}}`, false: `{}`}[an]), 0o600)
	}
	discogsKonto(true)
	shelves := &discogs.Regale{App: &discogs.App{Key: "demo", Secret: "demo", Base: "http://127.0.0.1:1", Web: "https://www.discogs.test"}, Dir: dir}
	// haus#152: what Anna watched and heard, and the film and book wish list
	absFake.Hoert("anna", "Krabat", 0.4, false, time.Now().Add(-time.Hour))
	absFake.Hoert("anna", "Momo", 1, true, time.Now().Add(-50*time.Hour))
	seen := &gesehen.Service{Filme: demoFilme{}, Buecher: &abs.Client{URL: absFake.URL, Token: "demo"}, DAV: cal}
	live := &pages.Live{}
	cfg := pages.StartConfig{Gesehen: seen, Mix: mix.Open(demoMusik{}, func(context.Context) ([]string, error) { return []string{"m"}, nil }, demoMusik{}, demoMusik{}, dir, time.Local), Einkauf: list, Wuensche: wishes, Discogs: shelves, Podcasts: pods, HA: &ha.Client{URL: fake.URL, Token: "demo"}, Notes: nd, Favorites: favoriten.Open(dir), MusicInbox: inbox,
		Calendar: cal, Views: ansicht.Open(dir),
		RadicalePublicURL: "https://caldav.example", Fetcher: abruf.Fetcher{AllowPrivate: true}}
	// bote-notify (laib#1360): a teaser's request, a link's answer, a tag's wish told; the demo logs it
	sagt := notifyfake.New("demo")
	defer sagt.Close()
	cfg.Notify = &notify.Client{URL: sagt.URL(), Key: "demo"}
	// the box's apps (Laib's list, the Rundgang) as stand-in pages on the demo itself (appsDemo): the tile „Apps“, and /hauskarte's 302 (ADR 0008)
	cfg.AppsURL, cfg.Rundgang = "http://"+*addr+"/demo/apps", true
	// what the box lacks (ADR 0001 §10): Standortverlauf missing, Netzlaufwerk switched off, a wish to Laib
	cfg.Module = demoModule(false)
	// each module's setup a task for Anna (owner 2026-11-04): the Homes app, Audiobookshelf, Immich, Jellyfin; none ticked yet
	cfg.Einrichtung = &einrichten.Quellen{Module: cfg.Module, Haken: einrichten.Open(dir), HomesApp: einrichten.App("Homes", "cloud.dopp.homes", "https://homes.example",
		"https://github.com/mdopp/homes-android#readme", "schritt.homes-android", "schritt.homes", "schritt.homes-iphone"), Adresse: "https://homes.example"}
	cfg.Antworten = &kontaktantwort.Store{Path: filepath.Join(dir, kontaktantwort.Datei)}                   // Kontakt prüfen lassen's answers: a task on Für dich
	cfg.Antworten.Beobachten(func(f kontaktantwort.Frage) { live.Tell(pages.KorrekturLive(f.ID)) })         // the page follows the phone's report, as on the box
	cfg.Antworten.KartenBeobachten(func(wer, uid string) { live.Tell(kontaktantwort.KarteLive(wer, uid)) }) // and a card fresh from the phone (owner 2026-12-01)
	cfg.Gaeste = gast.Oeffnen(dir)                                                                          // Box → Gäste and a guest's page (ADR 0007); the demo is at home, 127.0.0.1
	cfg.GastMusik = demoGastMusik(cfg.HA, pods, dir)
	mux := http.NewServeMux()
	appsDemo(mux)
	mux.HandleFunc(pages.EinrichtenPages, pages.Einrichten(cfg))
	mux.HandleFunc(pages.GaestePath, pages.Gaeste(cfg))
	mux.HandleFunc(pages.GastPrefix, pages.Gast(cfg))
	mux.HandleFunc("/raeume", pages.Raeume(cfg))
	mux.HandleFunc(cards.ThingPages, pages.Ding(cfg))
	mux.HandleFunc(cards.SwitchPath, pages.Schalten(cfg))
	mux.HandleFunc("/energie", pages.Energie(cfg))
	mux.HandleFunc("/kalender", pages.Kalender(cfg))
	mux.HandleFunc("/kalender/verwalten", pages.KalenderVerwalten(cfg))
	mux.HandleFunc(pages.PlattePath, pages.Platte(cfg))
	mux.HandleFunc(pages.AktivierungswortPath, pages.Aktivierungswort(cfg))
	// haus#176: the phone layout gate covers these too
	upload := filepath.Join(dir, "upload")
	os.MkdirAll(upload, 0o755)
	doku := cfg
	doku.Ablage, doku.DocumentsMail, doku.Module = napi.NewUploads(upload), "dokumente@example.org", demoModule(true)
	doku.PaperlessPublicURL, doku.PaperlessLANOnly = "https://paperless.example", true // the archive's way in, at home only
	doku.Docs = demoPaperless()                                                        // the search, the Bereiche, Zuletzt abgelegt (owner 2026-11-06)
	doku.Zuordnen = &demoZuordnen{offen: []pages.Scan{{ID: 41, Zeichen: "z41", Absender: "Praxis Dr. Muster", Datum: "3. November 2026", Seiten: 2, Seit: "heute 09:14"}},
		personen: []pages.Person{{Login: "anna", Name: "Anna"}, {Login: "ben", Name: "Ben"}}} // laib DATA.md gap 6
	mux.HandleFunc("/dokumente", pages.Dokumente(doku))
	mux.HandleFunc(pages.ZuordnenPath, pages.ZuordnenSeite(doku))
	mux.HandleFunc(pages.DokumenteSuchePath, pages.DokumenteSuche(doku))
	mux.HandleFunc("/willkommen", pages.Willkommen(cfg))
	store, err := devices.Open(dir)
	if err == nil { // haus#172: pairing and removing a phone, end to end
		mux.HandleFunc("/box/geraete", pages.Geraete(store, "https://homes.example", cfg))
		mux.HandleFunc("/pair-device", pages.PairDevice(store, cfg))
		mux.HandleFunc("POST "+pages.KoppelnPath, pages.Koppeln(store))
	}
	mux.HandleFunc(pages.DiscogsPath, pages.Discogs(cfg))
	// Standortverlauf, Anna connected (owner 2026-11-04): her newest point came 20 minutes ago;
	// /demo/standort?punkte=0: none has come yet. The demo's Reitti takes nothing.
	reittiKonto := func(punkte bool) {
		k := reitti.Konto{Token: "demo", Seit: time.Now().Add(-26 * time.Hour)}
		if punkte {
			k.Zuletzt = time.Now().Add(-20 * time.Minute)
		}
		b, _ := json.Marshal(map[string]reitti.Konto{"anna": k})
		os.WriteFile(filepath.Join(dir, "reitti-konten.json"), b, 0o600)
	}
	reittiKonto(true)
	standort := cfg
	standort.Reitti = &reitti.Reitti{URL: "http://127.0.0.1:1", PublicURL: "https://reitti.example", Dir: dir}
	mux.HandleFunc(pages.StandortPath, pages.Standort(standort))
	mux.HandleFunc("/demo/standort", func(w http.ResponseWriter, r *http.Request) { reittiKonto(r.URL.Query().Get("punkte") != "0") })
	mux.HandleFunc("/notizen", pages.Notizen(cfg))
	mux.HandleFunc(pages.RezeptePath, pages.Rezepte(cfg)) // the household's recipes (owner 2026-11-27)
	mux.HandleFunc(cards.NotePages, pages.Notizen(cfg))
	// a Laib whose task list takes a while: Start's Aufgaben line fills
	// itself after the page (owner 2026-11-03)
	demoLaib := &laibFake{wishes: laibfake.New()}
	mux.Handle("/demo/laib/mcp", demoLaib)
	demoAufgaben(demoLaib.wishes)
	mitLaib := cfg
	mitLaib.Laib = &laib.Client{URL: "http://" + *addr + "/demo/laib", Token: "demo"}
	// What waits for Anna, one count for Start, /fuer-dich, the Box and /napi/jetzt (owner 2026-12-11): the
	// demo Laib's decision, the board's question and failed card (its card in Besprechung waits on nobody),
	// a wish for a tag's automation (below)
	brettDemo := brettfake.New()
	brettSrv := brettDemo.Server()
	defer brettSrv.Close()
	wartenDemo := &warten.Quellen{Gaeste: cfg.Gaeste, Laib: mitLaib.Laib, Brett: &brett.Client{URL: brettSrv.URL, Key: brettfake.Key}, HA: cfg.HA,
		LaibURL: "https://laib.example"} // Homes' own links relative: the demo is on its own address
	mitLaib.Wartet = wartenDemo
	// Start with the demo's Laib (owner 2026-11-07: Start as the box shows it, before and after):
	// Immich red, two yellow, a decision waiting; Anna is an admin
	start := mitLaib
	start.LaibURL = "https://laib.example" // and the tile „Apps“ from cfg.AppsURL (laib Ablauf L-164)
	// Sprechen, its tile on Start and its page, with a Bote and the microphone (owner 2026-11-07: the chat stays)
	boteFake := botefake.New("demo")
	defer boteFake.Close()
	start.Bote, start.STT = &bote.Client{URL: boteFake.Base(), Key: boteFake.Key}, pages.STT{Provider: "stt.demo", Language: "de"}
	fake.SetSTT("stt.demo", "Mach das Licht im Flur an")
	// /demo/bote?antwort=…: what the demo's assistant answers next (none: its usual line);
	// &recherche=1: it searches the web and reads two pages first, a step every 1.5 s (owner 2026-12-07)
	mux.HandleFunc("/demo/bote", func(w http.ResponseWriter, r *http.Request) {
		boteFake.SetReply(cmp.Or(r.URL.Query().Get("antwort"), "Erledigt: das Licht im Flur ist an."))
		boteFake.Tune(func(s *botefake.Server) {
			s.Werkzeuge, s.Schrittpause = nil, 0
			if r.URL.Query().Get("recherche") != "" {
				s.Werkzeuge, s.Schrittpause = []botefake.Werkzeug{{Tool: "mcp__ha__GetLiveContext"}, {Tool: "mcp__frage__frage", Label: "Höhe des K2"},
					{Tool: "web_extract", Label: "https://de.wikipedia.org/wiki/K2"}, {Tool: "web_extract", Label: "https://example.org"}}, 1500*time.Millisecond
			}
		})
	})
	mux.HandleFunc("/sprechen", pages.Sprechen(start))
	mux.HandleFunc(pages.HoerenPath, pages.Hoeren(start))
	mux.HandleFunc("/start", pages.Start(start))
	mux.HandleFunc(pages.StartBoxPath, pages.Start(start))
	mux.HandleFunc(pages.HoerenSehenPath, pages.HoerenSehen(start))
	mux.HandleFunc(pages.ZahnradPath, pages.Zahnrad(start))
	mux.HandleFunc(pages.SpurenPath, pages.Start(start))
	mux.HandleFunc(pages.AnfordernPath, pages.Anfordern(mitLaib))
	mux.HandleFunc(pages.ModulPages, pages.ModulSeite(mitLaib))
	// Zugangsanfragen (owner 2026-11-28): a spam request to refuse and Oma's; /demo/zugang starts over.
	// Only this page has the store: Start stays as the pictures show it.
	zug := start
	zug.Zugang = &zugang.Store{Path: filepath.Join(dir, zugang.Datei)}
	zugangDemo := func() {
		os.Remove(zug.Zugang.Path)
		zug.Zugang.Annehmen(zugang.Anfrage{Name: "Robertcox", Kontakt: "aveyekoha655@gmail.com", Nachricht: "Xin chào, tôi muốn biết giá của bạn."}, "192.168.178.66")
		zug.Zugang.Annehmen(zugang.Anfrage{Name: "Oma Hilde", Kontakt: "0711 445566", Nachricht: "Ich bin die Oma."}, "192.168.178.67")
	}
	zugangDemo()
	mux.HandleFunc(pages.ZugangPath, pages.Zugang(zug))
	mux.HandleFunc("/demo/zugang", func(w http.ResponseWriter, r *http.Request) { zugangDemo() })
	// Musik (owner 2026-11-04: „nur Dateien darstellen“): a file being sorted in, one done, one beets
	// kept back; /demo/musik?leer=1 empties the inbox and beets' status, ?discogs=0 is Anna without Discogs
	musikCfg := mitLaib
	musikCfg.Samba = &samba.Dir{Path: dir}
	mux.HandleFunc(pages.MusikPath, pages.Musik(musikCfg))
	mux.HandleFunc("/demo/musik", func(w http.ResponseWriter, r *http.Request) {
		demoLaib.wishes.Status("beets", laibfake.DemoBeets(inbox, time.Now(), r.URL.Query().Get("leer") == "1"))
		discogsKonto(r.URL.Query().Get("discogs") != "0")
	})
	demoLaib.wishes.Status("beets", laibfake.DemoBeets(inbox, time.Now(), false))
	seiten := mitLaib // Daten sichern, Netzlaufwerk, Box, Adresse (the tiles' pages)
	seiten.Reitti = standort.Reitti
	// Meine Daten (homes#342): Anna's archive fetched her mail just before each look at the page, so it
	// says „heute“ at any hour (at 00:30 „an hour ago“ was „gestern“)
	seiten.Archive, seiten.ArchivURL, seiten.DocumentsMail = map[string]bool{"anna": true}, "https://archiv.example", "dokumente@example.org"
	archivJetzt := func() {
		demoLaib.wishes.Status("archiv-anna", `{"letztes_paket":{"mail":{"am":"`+time.Now().UTC().Format(time.RFC3339)+`"}}}`)
	}
	archivJetzt()
	weitereSeiten(mux, seiten, dav, dir, store, archivJetzt)
	// Für dich as Anna, the owner and an admin, sees it (homes#362): the decision waiting, a key
	// the box waits for, the archive's questions, the household's task; ?nur=box the Box-Aufgaben
	aufgaben := start
	aufgaben.Archive, aufgaben.ArchivURL, aufgaben.PublicURL = seiten.Archive, seiten.ArchivURL, "https://homes.example"
	// Anna's archive is a plugin (homes ADR 0003): its two questions, the next one's text, handed over on the contract
	aufgaben.Plugins = plugin.Open([]plugin.Instance{{Plugin: "archiv", Person: "anna", URL: "http://" + *addr + "/demo/archiv", Key: "demo"}}, "")
	mux.HandleFunc("/demo/archiv"+plugin.Path2, http.NotFound) // a contract-1 archive: Homes falls back
	mux.HandleFunc("/demo/archiv"+plugin.Path, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"vertrag":1,"name":"Dein Archiv","icon":"archiv","link":"https://archiv.example/tresor","aufgaben":[` +
			`{"id":"fragen","titel":"Im Archiv: 2 Fragen offen","warum":"Als Nächstes: Wie steht Ben zu Clara?","link":"https://archiv.example/tresor"}]}`))
	})
	aufgaben.Tags = tagSeiten(mux, aufgaben, fake, dir) // a tag's page, a wish for its automation waits for an admin (ADR 0004 §8)
	saugerDemo(mux, cfg, fake)                          // the robot vacuum and the automations (owner 2026-12-15), after the tag's automations
	wartenDemo.Tags = aufgaben.Tags
	aufgaben.Gaeste, aufgaben.Wartet, aufgaben.Weg = cfg.Gaeste, wartenDemo, warten.OpenWeg(dir)
	var ruhig atomic.Bool // nothing for anyone (?lage=leer)
	ruhe := pages.StartConfig{Module: cfg.Module, Wartet: &warten.Quellen{}}
	voll, still := pages.FuerDich(aufgaben), pages.FuerDich(ruhe)
	mux.HandleFunc(warten.Pfad, func(w http.ResponseWriter, r *http.Request) {
		map[bool]http.HandlerFunc{false: voll, true: still}[ruhig.Load()](w, r)
	})
	for _, alt := range []string{"/wartet", "/aufgaben"} {
		mux.Handle(alt, http.RedirectHandler(warten.Pfad, http.StatusFound))
	}
	// /demo/fuer-dich: the owner's evening of 2026-12-22 (?lage=besitzer): two cards ask, no release waits, sixteen
	// things for another day; ?lage=leer nothing at all
	mux.HandleFunc("/demo/fuer-dich", func(w http.ResponseWriter, r *http.Request) {
		os.Remove(filepath.Join(dir, "fuer-dich.json"))
		brettDemo.Leeren()
		ohneInbox.Store(true)
		if ruhig.Store(r.URL.Query().Get("lage") == "leer"); !ruhig.Load() {
			demoLaib.wishes.Aufgaben(demoSechzehn(), []map[string]any{{"name": "OFFSITE_KEY", "dienst": "backup", "label": "Sicherung außer Haus: Zugang eintragen",
				"warum": "Ohne ihn liegen die Sicherungen nur zu Hause.", "link": "https://laib.example/schluessel?name=OFFSITE_KEY"}})
			brettDemo.Schreibt(brettDemo.Wissen(), "werkstatt", "Soll sich die Werkstatt merken, dass Diagramme immer von 0 bis 100 gehen?\nwahl: [\"Übernehmen\", \"Nein\"]")
			brettDemo.Schreibt(brettDemo.Karte("Kalender: Schulferien eintragen", "blocked"), "werkstatt",
				"Angehalten von der Werkstatt (16:40): seit 15:58 keine Änderung am Arbeitsstand, 14 gleiche Schritte hintereinander. Stand: Entwurf für 3 von 6 Ferien liegt auf der Karte.")
		}
		mitLaib.Laib.ForgetAufgaben()
	})
	mux.HandleFunc("/demo/wunsch", func(w http.ResponseWriter, r *http.Request) { // a wish moved on in Laib: wartet, abgelehnt, …
		demoLaib.wishes.Setze(r.URL.Query().Get("modul"), r.URL.Query().Get("stand"), "")
		mitLaib.Laib.ForgetWuensche()
	})
	mux.HandleFunc("/demo/laib", func(w http.ResponseWriter, r *http.Request) {
		ms, _ := strconv.Atoi(r.URL.Query().Get("ms"))
		demoLaib.set(time.Duration(ms)*time.Millisecond, r.URL.Query().Get("fehler") == "1")
		mitLaib.Laib.ForgetAufgaben()
		mitLaib.Laib.ForgetWuensche()
	})
	mux.HandleFunc("/demo/aufgaben", func(w http.ResponseWriter, r *http.Request) { // the tasks as at the start, none put off
		demoAufgaben(demoLaib.wishes)
		mitLaib.Laib.ForgetAufgaben()
	})
	mux.HandleFunc(pages.PodcastsPath, pages.Podcasts(cfg))
	mux.HandleFunc(pages.GesehenPath, pages.Gesehen(cfg))
	mux.HandleFunc(pages.MixPath, pages.MusikMix(cfg))
	mux.HandleFunc(pages.MixBildPath, pages.MusikMix(cfg))
	mux.HandleFunc("/demo/feed.xml", func(w http.ResponseWriter, r *http.Request) { // a podcast's feed; the fake ABS knows it by this address
		w.Header().Set("Content-Type", "application/rss+xml")
		w.Write([]byte(`<?xml version="1.0"?><rss version="2.0"><channel><title>Demo-Podcast</title></channel></rss>`))
	})
	mux.HandleFunc("/demo/rezept", func(w http.ResponseWriter, r *http.Request) { // a recipe page to keep, as Chefkoch marks one up
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<html><head><title>Kürbissuppe</title><script type="application/ld+json">{"@type":"Recipe","name":"Kürbissuppe",` +
			`"recipeYield":"4","totalTime":"PT40M","recipeIngredient":["1 Hokkaido","1 l Gemüsebrühe","200 ml Kokosmilch"],` +
			`"recipeInstructions":[{"@type":"HowToStep","text":"Kürbis würfeln."},{"@type":"HowToStep","text":"In Brühe kochen und pürieren."}]}</script></head><body></body></html>`))
	})
	live.HA = cfg.HA
	list.Changed = func(r caldav.ListRef) { live.Tell(pages.ListeLive(r)) }
	mux.Handle(pages.LivePath, live)
	mux.HandleFunc(pages.EinkaufPath, pages.Einkauf(cfg))
	mux.HandleFunc(pages.EinkaufRezeptePath, pages.Einkauf(cfg))
	mux.HandleFunc("/demo/fehler", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.URL.Query().Get("status"))
		fake.FailCalls(n)
	})
	mux.HandleFunc("/demo/setze", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		attrs := map[string]any{"friendly_name": q.Get("name")}
		if q.Get("dimmbar") != "" {
			attrs["supported_color_modes"] = []any{"brightness"}
		}
		fake.Change(q.Get("id"), q.Get("state"), attrs)
	})
	const secret = "demo" // the demo is its own proxy: the guard is before the pages here too
	bewacht := pages.Bewacht(secret, nil, modul.Route{Handler: mux, Klasse: modul.Person})
	anna := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("X-Homes-Proxy", secret)
		r.Header.Set("Remote-User", "anna")
		if r.Header.Get("X-Forwarded-For") == "" { // Caddy's word on the address, which Homes takes for home or outside (daheim); a test may send its own
			host, _, _ := net.SplitHostPort(r.RemoteAddr)
			r.Header.Set("X-Forwarded-For", host)
		}
		r.Header.Set("Remote-Email", "anna@example.org")
		r.Header.Set("Remote-Groups", "family,admins")
		if c, err := r.Cookie("wer"); err == nil && c.Value != "" { // another person, in the family only
			r.Header.Set("Remote-User", c.Value)
			r.Header.Set("Remote-Email", c.Value+"@example.org")
			r.Header.Set("Remote-Groups", "family")
		}
		if strings.HasPrefix(r.URL.Path, "/napi/") || strings.HasPrefix(r.URL.Path, "/demo/") || strings.HasPrefix(r.URL.Path, pages.GastPrefix) {
			mux.ServeHTTP(w, r)
			return
		}
		bewacht.ServeHTTP(w, r)
	})
	absFake.AddFeed("http://"+*addr+"/demo/feed.xml", "Demo-Podcast")
	srv := &http.Server{Addr: *addr, Handler: anna, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("homesdemo: http://%s/start (fakes only, not for a box)", *addr)
	log.Fatal(srv.ListenAndServe())
}

// demoMusik is a household's music for „Musik für dich“: made-up bands, some heard often.
type demoMusik struct{}

func (demoMusik) Gehoert(context.Context, string, string, int) (ls []jellyfin.Lied, _ error) {
	for i := range 45 {
		k := []string{"Die Leuchttürme", "Nordlicht", "Kaffee um drei", "The Paper Boats", "Lina Morgen", "Stadtrand", "Blue Harbour", "Viertel vor", "Moos", "Echo Valley", "Papierflieger", "Südwind", "Marlene, Onkel Oskar, Die Zwei vom Hafen & Donaudampfschifffahrtsorchester", "Glasperlen", "Night Tram"}[i%15]
		ls = append(ls, jellyfin.Lied{ID: strconv.Itoa(i), Titel: []string{"Erster Schnee", "Weit draußen", "Noch einmal"}[i/15], Kuenstler: k, KuenstlerID: k, Mal: 3 + i%5, Zuletzt: time.Now().AddDate(0, -(i % 10), 0)})
	}
	return ls, nil
}

func (demoMusik) AlleKuenstler(context.Context, string) (ks []jellyfin.Kuenstler, _ error) {
	ls, _ := demoMusik{}.Gehoert(context.Background(), "", "", 0)
	for _, l := range ls[:15] {
		ks = append(ks, jellyfin.Kuenstler{ID: l.KuenstlerID, Name: l.Kuenstler, MBID: l.Kuenstler})
	}
	for i := range ks {
		if i%3 != 2 { // some bands have no picture
			ks[i].Bild = ks[i].ID
		}
	}
	return ks, nil
}

// Bild is a made-up cover: two colours and a disc.
func (demoMusik) Bild(_ context.Context, id string) ([]byte, error) {
	h := fnv.New32a()
	h.Write([]byte(id))
	z := h.Sum32()
	img := image.NewRGBA(image.Rect(0, 0, 300, 300))
	for y := range 300 {
		for x := range 300 {
			c := color.RGBA{uint8(z), uint8(z >> 8), uint8(z >> 16), 255}
			if dx, dy := x-110-int(z>>24)/3, y-150; dx*dx+dy*dy < 6400 {
				c = color.RGBA{255 - c.R/2, 230 - c.G/2, 200 - c.B/2, 255}
			}
			img.Set(x, y, color.RGBA{c.R, c.G, uint8(int(c.B) * (300 - y/2) / 300), 255})
		}
	}
	var b bytes.Buffer
	err := jpeg.Encode(&b, img, nil)
	return b.Bytes(), err
}

func (demoMusik) Namen(context.Context, []string) (map[string][]string, error) { return nil, nil }

func (demoMusik) MeistGehoert(context.Context, string) ([]string, error) {
	return []string{"Lichter an", "Kein Weg zurück", "Halb so wild", "Montagmorgen", "Salz"}, nil
}

func (demoMusik) Titel(_ context.Context, ids []string) (map[string]string, error) {
	m := map[string]string{}
	for _, id := range ids {
		m[id] = id
	}
	return m, nil
}

func (demoMusik) Aehnlich(_ context.Context, mbid string) ([]listenbrainz.Band, error) {
	return []listenbrainz.Band{{MBID: mbid + "2", Name: "Freunde von " + mbid, Naehe: 1}, {MBID: "h", Name: "Hafenlicht", Naehe: 0.8}, {MBID: "s", Name: "Sommer 99", Naehe: 0.6}, {MBID: "Echo Valley", Name: "Echo Valley", Naehe: 0.5}, {MBID: "Südwind", Name: "Südwind", Naehe: 0.4}, {MBID: "z", Name: "Zimmer frei", Naehe: 0.3}}, nil
}

func (demoMusik) Band(_ context.Context, name string) (string, string, error) { return name, name, nil }

func (demoMusik) LiederVon(_ context.Context, _, _, k string, _ int) (ls []jellyfin.Lied, _ error) {
	for i, t := range []string{"Am Fluss", "Zwei Uhr früh", "Heimweg"} {
		ls = append(ls, jellyfin.Lied{ID: k + strconv.Itoa(i), Titel: t, Kuenstler: k, KuenstlerID: k})
	}
	return ls, nil
}

func (demoMusik) Fuellen(context.Context, string, string, string, []string) (string, error) {
	return "demo", nil
}

// demoFilme is Jellyfin's watch history for the demo: a series and a film,
// and Dune in the library.
type demoFilme struct{}

func (demoFilme) Geschaut(context.Context, string, int) ([]jellyfin.Gesehen, error) {
	return []jellyfin.Gesehen{{Name: "Dark", Serie: true, Folge: "S2E3 · Der Plan", Fertig: true, Zuletzt: time.Now().Add(-26 * time.Hour)},
		{Name: "Dune", Jahr: 2021, Fertig: true, Zuletzt: time.Now().Add(-75 * time.Hour)}}, nil
}

func (demoFilme) HatFilm(_ context.Context, name string) (string, bool, error) {
	return "Dune", namen.Plain(name) == "dune", nil
}

// demoEnergyCounters gives Energie its counters, as the fallback finds
// them by friendly name: what each added since local midnight (Heute),
// and HA's long-term statistics from last January on (the history), the
// sun by the season.
func demoEnergyCounters(fake *hafake.HA, now time.Time) {
	kwh := func(name string) map[string]any {
		return map[string]any{"friendly_name": name, "device_class": "energy", "unit_of_measurement": "kWh", "state_class": "total_increasing"}
	}
	y, m, d := now.Date()
	midnight := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	for _, c := range []struct {
		id, name     string
		total, today float64
		perDay       func(time.Time) float64
	}{
		{"sensor.pv_total", "PV Erzeugung", 5012.4, 8.2, func(t time.Time) float64 { return 2 + 14*sunOf(t) }},
		{"sensor.einsp_total", "Netzeinspeisung", 2306, 0.3, func(t time.Time) float64 { return 9 * sunOf(t) }},
		{"sensor.bezug_total", "Netzbezug", 1803.1, 2.0, func(t time.Time) float64 { return 5 - 4*sunOf(t) }},
		{"sensor.akku_laden", "Batterie laden", 700.5, 3.1, nil},
		{"sensor.akku_entladen", "Batterie entladen", 650.2, 2.4, nil},
	} {
		fake.Set(c.id, strconv.FormatFloat(c.total, 'f', 1, 64), kwh(c.name))
		fake.SetHistory(c.id, []map[string]any{{"state": strconv.FormatFloat(c.total-c.today, 'f', 1, 64), "last_changed": midnight.UTC().Format(time.RFC3339)}})
		if c.perDay == nil {
			continue
		}
		var pts []hafake.Stat
		for t := time.Date(y-1, time.January, 1, 0, 0, 0, 0, now.Location()); t.Before(midnight); t = t.AddDate(0, 0, 1) {
			pts = append(pts, hafake.Stat{Start: t.Add(12 * time.Hour), Change: c.perDay(t)})
		}
		for h := 0; h <= now.Hour(); h++ { // the hour now too: the chart always has one to tap
			pts = append(pts, hafake.Stat{Start: midnight.Add(time.Duration(h) * time.Hour), Change: c.today / float64(now.Hour()+1)})
		}
		fake.SetStatistics(c.id, pts)
	}
	demoEnergyHours(fake, midnight, now)
}

// demoEnergyHours is HA's energy dashboard for the demo: the battery's
// counters and three devices, each what it added in today's hours (the
// Energie page's chosen hour).
func demoEnergyHours(fake *hafake.HA, midnight, now time.Time) {
	fake.SetEnergyPrefs(map[string]any{
		"energy_sources": []any{map[string]any{"type": "battery", "stat_energy_from": "sensor.akku_entladen", "stat_energy_to": "sensor.akku_laden"}},
		"device_consumption": []any{map[string]any{"stat_consumption": "sensor.waermepumpe_energie", "name": "Wärmepumpe"},
			map[string]any{"stat_consumption": "sensor.trockner_energie", "name": "Trockner"}, map[string]any{"stat_consumption": "sensor.kuehlschrank_energie", "name": "Kühlschrank"}},
	})
	for _, c := range []struct {
		id   string
		each func(h int) float64
	}{
		{"sensor.akku_entladen", func(h int) float64 { return 0.1 * float64(h%3) }},
		{"sensor.akku_laden", func(h int) float64 { return 0.05 * float64(h%2) }},
		{"sensor.waermepumpe_energie", func(h int) float64 { return 0.1 + 0.05*float64(h%4) }},
		{"sensor.trockner_energie", func(h int) float64 { return 0.1 * float64(h%2) }},
		{"sensor.kuehlschrank_energie", func(int) float64 { return 0.03 }},
	} {
		var pts []hafake.Stat
		for h := 0; h <= now.Hour(); h++ {
			pts = append(pts, hafake.Stat{Start: midnight.Add(time.Duration(h) * time.Hour), Change: c.each(h)})
		}
		fake.SetStatistics(c.id, pts)
	}
}

// sunOf is how much the sun gives on a day, 0 in midwinter to 1 in midsummer.
func sunOf(t time.Time) float64 {
	return (1 - math.Cos(2*math.Pi*float64(t.YearDay()-10)/365)) / 2
}

// demoTermine are the household's days around now: a dentist and the
// bin tomorrow, a parcel to fetch today, a parents' evening in five days.
func demoTermine(dav *davfake.Server, now time.Time) {
	y, m, d := now.Date()
	at := func(days, h, min int) string {
		return time.Date(y, m, d+days, h, min, 0, 0, time.Local).UTC().Format("20060102T150405Z")
	}
	day := func(days int) string { return time.Date(y, m, d+days, 0, 0, 0, 0, time.Local).Format("20060102") }
	ev := func(uid, start, end, summary string) string {
		return "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VEVENT\r\nUID:" + uid + "\r\n" + start + "\r\n" + end + "\r\nSUMMARY:" + summary + "\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
	}
	dav.Put("/homes/haushalt/zahnarzt.ics", ev("zahnarzt", "DTSTART:"+at(1, 8, 30), "DTEND:"+at(1, 9, 30), "Zahnarzt Ben"))
	dav.Put("/homes/haushalt/muell.ics", ev("muell", "DTSTART;VALUE=DATE:"+day(1), "DTEND;VALUE=DATE:"+day(2), "Müll gelb"))
	dav.Put("/homes/haushalt/elternabend.ics", ev("elternabend", "DTSTART:"+at(5, 19, 0), "DTEND:"+at(5, 21, 0), "Elternabend Kita"))
	dav.Put("/homes/haushalt/paket.ics", "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nBEGIN:VTODO\r\nUID:paket\r\nSUMMARY:Paket abholen\r\nDUE;VALUE=DATE:"+day(0)+"\r\nEND:VTODO\r\nEND:VCALENDAR\r\n")
}

// laibFake is Laib's MCP for the demo: one task for everyone, after delay,
// and the modules' wishes (laibfake).
type laibFake struct {
	mu     sync.Mutex
	delay  time.Duration
	fail   bool
	wishes *laibfake.Laib
}

// demoModule is the demo's box: the modules its pages have, with their
// entries in the family's selection as the catalog gives them on a box
// with a music inbox (Musik, not Platte erfassen or Discogs on their own);
// no Reitti, and Netzlaufwerk switched off; Dokumente on its own page only,
// which has a way into the archive. The modules named in an are on all the same.
func demoModule(docs bool, an ...string) *modul.Liste {
	m := func(name, backend, warum, grund string) modul.Modul {
		if slices.Contains(an, name) {
			warum, grund = "", ""
		}
		nav := slices.DeleteFunc(pages.Nav(name), func(e modul.Eintrag) bool {
			return e.Pfad == pages.PlattePath || e.Pfad == pages.DiscogsPath || (e.Pfad == pages.DokumentePath && !docs)
		})
		e := map[string]*modul.Einrichtung{"podcasts": einrichten.App("Audiobookshelf", "com.audiobookshelf.app", "https://hoerbuecher.example", "https://www.audiobookshelf.org/guides/", "schritt.anmelden"),
			"fotos": einrichten.App("Immich", "app.alextran.immich", "https://photos.example", "https://immich.app/docs/features/mobile-app", "schritt.fotos", "schritt.fotos-sichern"),
			"filme": einrichten.App("Jellyfin", "org.jellyfin.mobile", "https://media.example", "https://jellyfin.org/docs/general/clients/", "schritt.anmelden")}[name]
		return modul.Modul{Name: name, Titel: texte.Titel(name), Backend: backend, Warum: warum, Grund: grund, Nav: nav, Einrichtung: e}
	}
	l, err := modul.Bauen([]modul.Modul{m("geraete", "home-assistant", "", ""), m("energie", "home-assistant", "", ""),
		m("kalender", "radicale", "", ""), m("kontakte", "radicale", "", ""), m("familie", "radicale", "", ""), m("einkauf", "radicale", "", ""), m("notizen", "file-share", "", ""),
		m("musik", "beets", "", ""), m("gesehen", "media", "", ""), m("dokumente", "paperless", "", ""),
		m("standort", "reitti", modul.Fehlt, "Auf dieser Box läuft kein Reitti."),
		m("podcasts", "audiobookshelf", "", ""), m("sprechen", "bote", "", ""), m("netzlaufwerk", "file-share", modul.Aus, "Auf dieser Box ausgeschaltet."),
		m("fotos", "immich", "", ""), m("filme", "media", "", "")})
	if err != nil {
		log.Fatal(err)
	}
	return l
}

func (f *laibFake) set(d time.Duration, fail bool) {
	f.mu.Lock()
	f.delay, f.fail = d, fail
	f.mu.Unlock()
}

func (f *laibFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Method string `json:"method"`
		Params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		} `json:"params"`
	}
	json.NewDecoder(r.Body).Decode(&req)
	if req.Method == "tools/list" {
		json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"tools": f.wishes.Tools()}})
		return
	}
	f.mu.Lock()
	delay, fail := f.delay, f.fail
	f.mu.Unlock()
	select {
	case <-time.After(delay):
	case <-r.Context().Done():
		return
	}
	if fail {
		http.Error(w, "laib is down", http.StatusBadGateway)
		return
	}
	if text, ok := boxAntwort(req.Params.Name, req.Params.Arguments); ok {
		json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []map[string]string{{"text": text}}}})
		return
	}
	if text, isErr, ok := f.wishes.Antwort(req.Params.Name, req.Params.Arguments); ok {
		json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []map[string]string{{"text": text}}, "isError": isErr}})
		return
	}
	text, isErr := "unknown tool "+req.Params.Name, true
	json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{"content": []map[string]string{{"text": text}}, "isError": isErr}})
}

// demoAufgaben are Laib's tasks in the demo: the household's with its
// page, the admins' with Laib's address in its line, and a key the box
// waits for; each can be put off (owner 2026-11-29).
func demoAufgaben(f *laibfake.Laib) {
	f.Aufgaben([]map[string]any{{"id": 8, "titel": "Homes-App koppeln", "warum": "Dann hast du das Haus auf dem Handy.", "fuer": "alle", "weg": map[string]any{"seite": "/willkommen"}},
		{"id": 2, "titel": "Wächter von außen einrichten", "warum": "Wie es geht: https://laib.example/hilfe/waechter", "fuer": "admins", "seit": "2026-11-01", "von": "claude"}},
		[]map[string]any{{"name": "DOKUMENTE_MAIL_PASSWORD_ANNA", "dienst": "archiv-anna", "label": "Dokumenten-Mails: Passwort des Postfachs",
			"warum": "Damit dein Archiv die Mails an anna+doc abholt.", "link": "https://laib.example/schluessel?name=DOKUMENTE_MAIL_PASSWORD_ANNA"}})
}

// demoSechzehn are Laib's tasks of that evening: the admins', the household's, Ben's own.
func demoSechzehn() (out []map[string]any) {
	for i, a := range [][4]string{
		{"admins", "Zweite Festplatte für die Sicherung anstecken", "Dann überlebt alles auch eine kaputte Platte.", ""},
		{"admins", "Wächter von außen einrichten", "Er meldet sich, wenn die Box ganz ausfällt.", ""},
		{"admins", "Router: Portfreigabe für das VPN prüfen", "Unterwegs kommt sonst niemand ins Heimnetz.", ""},
		{"admins", "Lautsprecher in der Küche neu aufspielen", "Er versteht dann „Okay Nabu“ besser.", ""},
		{"admins", "Drucker: Toner bestellen", "Schwarz steht bei 8 %.", ""},
		{"admins", "Alte Fotos vom USB-Stick übernehmen", "Der Stick steckt noch in der Box.", ""},
		{"alle", "Homes-App koppeln", "Dann hast du das Haus auf dem Handy.", "/willkommen"},
		{"person:ben", "Passwort für das Netzlaufwerk festlegen", "Damit du deine Dateien am Computer öffnen kannst.", "/netzlaufwerk"},
		{"alle", "Notfallkontakte eintragen", "Sie stehen dann auf jedem Handy der Familie.", "/kontakte"},
	} {
		t := map[string]any{"id": 20 + i, "titel": a[1], "warum": a[2], "fuer": a[0], "seit": "2026-11-20", "von": "laib"}
		if a[3] != "" {
			t["weg"] = map[string]any{"seite": a[3]}
		}
		out = append(out, t)
	}
	return out
}

// demoZuordnen is „Wem gehört dieser Scan?“ with one scan Dokumente could not give anyone.
type demoZuordnen struct {
	mu       sync.Mutex
	offen    []pages.Scan
	personen []pages.Person
}

func (z *demoZuordnen) Stand() ([]pages.Scan, []pages.Person) {
	z.mu.Lock()
	defer z.mu.Unlock()
	return slices.Clone(z.offen), z.personen
}

func (z *demoZuordnen) Antworte(id int, zeichen, an, von string) error {
	z.mu.Lock()
	defer z.mu.Unlock()
	for i, s := range z.offen {
		if s.ID == id && s.Zeichen == zeichen {
			z.offen[i].An = an
			return nil
		}
	}
	return errors.New("demo: no such scan")
}
