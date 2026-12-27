package main

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/samba"

	"github.com/mdopp/homes/internal/abs"
	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/paperless"
	"github.com/mdopp/homes/internal/texte"
)

// kern are the variables of what is always on and no module (ADR 0001 §1,
// §7): Laib, the proxy secret, the data folder, the address, the name and wake word, and
// the teaser on the domain itself (owner 2026-11-08): the box's public face, no module;
// the plugins Laib registers (homes ADR 0003): the core's contract, each plugin no module;
// the app's signing certificates for its App Link (ADR 0004 §5): the app's, no module.
// the phones' measurements for the Werkstatt (ADR 0006): the pairing's, no module;
// bote-notify, a message to one person (laib#1360): the teaser's, the contact links', the tags', the podcasts' and the music wishes', no module of its own.
var kern = []string{"HOMES_PLUGIN_", "HOMES_PLUGINKEY_", "LAIB_URL", "LAIB_TOKEN", "LAIB_PUBLIC_URL", "LAIB_DOMAIN", "HOMES_PROXY_SECRET", "HOMES_DATA", "HOMES_MESSEN_TOKEN",
	"HOMES_LISTEN", "HOMES_PUBLIC_URL", "HOMES_ASSISTANT", "HOMES_WAKEWORD", "HOMES_HAUSHALT_TOKEN", "HOMES_PHONE_COUNTRY", "HOMES_MODULE_AUS",
	"HOMES_TEASER_HOST", "HOMES_TEASER_PERSON", "HOMES_APP_SHA256", "HOMES_NOTIFY_URL", "HOMES_NOTIFY_KEY", "HOMES_APPS_URL"}

// radicale is what the Radicale modules read (one account, ADR 0001 §7).
var radicale = []string{"HOMES_RADICALE_URL", "HOMES_RADICALE_USER", "HOMES_RADICALE_PASSWORD"}

// bau is one module's decision: on, or off because its backend is
// missing (fehlt). An off module keeps its entries and offers: they are
// what its trace names (ADR 0001 §10), never served.
func bau(m modul.Modul, an bool, grund string) modul.Modul {
	m.Titel = texte.Titel(m.Name)                                                    // the one table of words (internal/texte)
	m.Nav = pages.Nav(m.Name)                                                        // its entries in the family's selection (ADR 0001 H6)
	m.Admins = m.Name == "werkstatt" || m.Name == "nutzung" || m.Name == "auftraege" // their trace is on the Box page (ADR 0001 §10)
	m.Oeffnen = modul.Oeffnen(m.Name)                                                // an app before /napi/kann's bereiche: its „Öffnen“ (owner 2026-11-07)
	if !an {
		m.Warum, m.Grund = modul.Fehlt, grund
	}
	return m
}

// katalog is Homes' areas (ADR 0001 §7) in catalog order, each on or off
// by what the box gave Homes: today's checks of each backend, made
// explicit.
func katalog(s site) []modul.Modul {
	hh, n, musicInbox := s.hh, s.napi, s.musik
	docs := s.docsMail != "" || n.UploadDir != "" || s.paperlessPublic != "" || hh.Documents != nil
	var dokApp modul.Angebot // no widget since 2026-11-27 (owner: „Kann ganz weg“)
	if n.UploadDir != "" {
		dokApp.Teilen = []string{"dokument"}
	}
	link := func(name, backend, dienst string, e *modul.Einrichtung, env ...string) modul.Modul { // a service Homes leads to
		return bau(modul.Modul{Name: name, Backend: backend, Einrichtung: e, Env: env}, s.dienste[backend] && e != nil, fmt.Sprintf(texte.T(texte.GrundDienst), dienst))
	}
	ms := []modul.Modul{
		bau(modul.Modul{Name: "geraete", Backend: "home-assistant",
			Env:   []string{"HOMES_HA_URL", "HOMES_HA_TOKEN", "HOMES_HA_PUBLIC_URL", "HOMES_COVER_INVERTED", "HOMES_BUMPER_URL", "HOMES_BUMPER_KEY", "HOMES_RUNDGANG_TOKEN"}, // Bumper: Robert's Wi-Fi, relayed to the Rundgang; the Rundgang: the house map (/hauskarte leads there) and its relay
			Start: []string{"im-haus", "meine-geraete"}, App: modul.Angebot{Widgets: []string{"geraet"}, Mehr: []string{"ausloeser"}}},                                       // Mehr → Auslöser: NFC tags and the charger (ADR 0004)
			n.HA != nil, "Auf dieser Box läuft kein Home Assistant."),
		bau(modul.Modul{Name: "energie", Backend: "home-assistant", Braucht: []string{"geraete"},
			Env: []string{"HOMES_ENERGY_FLOW", "HOMES_ENERGY_TOTALS", "HOMES_ENERGY_STATS"}}, // no widget since 2026-11-28 (owner): the app's tile opens /energie, reads /napi/portal/energy
			n.HA != nil, "Auf dieser Box läuft kein Home Assistant."),
		bau(modul.Modul{Name: "sprechen", Backend: "bote", Einrichtung: einrichten.App("Signal", "org.thoughtcrime.securesms", einrichten.Signal(s.boteSignal), "https://support.signal.org/hc/de/articles/360007318691", "schritt.signal"),
			Env: []string{"HOMES_BOTE_URL", "HOMES_BOTE_KEY", "HOMES_BOTE_UNTERWEGS_URL", "HOMES_BOTE_UNTERWEGS_KEY", "HOMES_STT_PROVIDER", "HOMES_STT_LANGUAGE", "HOMES_BOTE_SIGNAL"}},
			s.bote != nil, "Auf dieser Box läuft kein Bote."),
		bau(modul.Modul{Name: "kalender", Backend: "radicale", Standard: "caldav",
			Env: append([]string{"HOMES_RADICALE_CALENDAR", "HOMES_RADICALE_PUBLIC_URL"}, radicale...), Start: []string{"heute"}},
			hh.Calendar != nil, "Auf dieser Box läuft kein Radicale."),
		bau(modul.Modul{Name: "kontakte", Backend: "radicale", Standard: "carddav",
			Env: append([]string{"HOMES_RADICALE_ADDRESSBOOK", "HOMES_KONTAKT_URL", "HOMES_KONTAKT_LISTEN", "HOMES_NAMEN_ANS_TELEFON"}, radicale...),
			App: modul.Angebot{Sicherung: []string{"kontakte"}}},
			hh.Contacts != nil, "Auf dieser Box läuft kein Radicale."),
		bau(modul.Modul{Name: "familie", Backend: "radicale", Braucht: []string{"kontakte"}}, // her tree and relations (homes ADR 0005 §2)
			hh.Contacts != nil, "Auf dieser Box läuft kein Radicale."),
		bau(modul.Modul{Name: "konto", Backend: "radicale", Env: radicale,
			App: modul.Angebot{Konto: []string{"kontakte", "kalender"}}},
			n.Konto != nil, "Auf dieser Box läuft kein Radicale."),
		bau(modul.Modul{Name: "einkauf", Backend: "radicale", Env: radicale},
			hh.Einkauf != nil, "Auf dieser Box läuft kein Radicale."),
		bau(modul.Modul{Name: "notizen", Backend: "file-share",
			Env: []string{"HOMES_NOTES_DIR", "HOMES_QMD_URL", "HOMES_QMD_COLLECTION", "HOMES_LLM_URL", "HOMES_LLM_KEY", "HOMES_LLM_MODEL"},
			App: modul.Angebot{Teilen: []string{"merken"}}}, // no widget (owner 2026-11-27)
			hh.Notes != nil, "Auf dieser Box gibt es keinen Ordner für Notizen."),
		bau(modul.Modul{Name: "dokumente", Backend: "paperless",
			Env: []string{"HOMES_DOKUMENTE_URL", "HOMES_PAPERLESS_URL", "HOMES_PAPERLESS_TOKEN", "HOMES_PAPERLESS_PUBLIC_URL", "HOMES_PAPERLESS_LAN_ONLY",
				"HOMES_UPLOAD_DIR", "HOMES_DOCUMENTS_MAIL", "HOMES_DOCUMENTS_DIR", "HOMES_QMD_DOCUMENTS", "HOMES_VERTRAG_ARTEN"},
			App: dokApp},
			docs, "Auf dieser Box läuft kein Paperless."),
		bau(modul.Modul{Name: "musik", Backend: "beets",
			Env: []string{"HOMES_MUSIC_INBOX", "HOMES_JELLYFIN_URL", "HOMES_JELLYFIN_TOKEN", "HOMES_DISCOGS_KEY", "HOMES_DISCOGS_SECRET", "HOMES_LLM_VISION_MODEL", "HOMES_PARTY_URL", "HOMES_PARTY_KEY"},
			App: modul.Angebot{Teilen: strings.Fields(map[bool]string{true: "musik"}[musicInbox != ""])}}, // Teilen → Homes: POST /napi/musik
			musicInbox != "" || hh.Wuensche != nil, "Auf dieser Box gibt es keinen Musik-Eingang."),
		bau(modul.Modul{Name: "podcasts", Backend: "audiobookshelf", Env: []string{"HOMES_ABS_URL", "HOMES_ABS_TOKEN", "HOMES_RADIO_DIR"}}, // the app's setup is hoerbuecher's
			s.podcasts != nil, "Auf dieser Box läuft kein Audiobookshelf."),
		bau(modul.Modul{Name: "gesehen", Backend: "media",
			Env: []string{"HOMES_JELLYFIN_URL", "HOMES_JELLYFIN_KEY", "HOMES_JELLYFIN_TOKEN", "HOMES_ABS_URL", "HOMES_ABS_TOKEN"}},
			s.gesehen != nil, "Auf dieser Box laufen weder Jellyfin noch Audiobookshelf."),
		bau(modul.Modul{Name: "sicherung", Backend: "archiv",
			Env: []string{"HOMES_ARCHIV_DIR", "HOMES_ARCHIV_INTERN", "HOMES_ARCHIV_SECRET_"},
			App: modul.Angebot{Sicherung: []string{"whatsapp", "signal", "sms"}, Teilen: []string{"archiv"}, Mehr: []string{"daten-sichern"}}}, // Teilen → „Ins Archiv“: a Facebook or LinkedIn export, encrypted on the phone
			n.Sicherung != nil, "Auf dieser Box gibt es kein Archiv für Nachrichten."),
		bau(modul.Modul{Name: "standort", Backend: "reitti",
			Env: []string{"HOMES_REITTI_URL", "HOMES_REITTI_PUBLIC_URL"},
			App: modul.Angebot{Teilen: []string{"standort-import"}, Mehr: []string{"standortverlauf"}}},
			n.Reitti != nil, "Auf dieser Box läuft kein Reitti."),
		bau(modul.Modul{Name: "netzlaufwerk", Backend: "file-share",
			Env: []string{"HOMES_SAMBA_DIR", "HOMES_SAMBA_HOST"}},
			s.samba != nil, "Auf dieser Box gibt es kein Netzlaufwerk."),
		bau(modul.Modul{Name: "werkstatt", Env: []string{"HOMES_WERKSTATT_REPOS", "HOMES_GITHUB_API", "HOMES_WERKSTATT_ANMELDUNG_URL", "HOMES_WERKSTATT_ANMELDUNG_TOKEN"}},
			s.tickets != nil || s.anmeldung != nil, "Für diese Box sind weder Claude noch Tickets eingetragen."),
		bau(modul.Modul{Name: "auftraege", Backend: "bote", Env: []string{"HOMES_BRETT_URL", "HOMES_BRETT_KEY"}}, // the Auftragsbrett's cards in the app, admins only, through the Bote's door (laib ADR 0038 §4)
			n.Brett != nil, "Auf dieser Box läuft kein Bote."),
		bau(modul.Modul{Name: "nutzung", Backend: "usage-metrics",
			Env: []string{"HOMES_USAGE_URL", "HOMES_USAGE_TOKEN"}},
			s.usage != nil, "Auf dieser Box läuft kein usage-metrics."),
	}
	// what the box decides of the entries: Dokumente only with a way into the
	// archive (haus#68); Musik with the inbox; Platte erfassen (with Discogs)
	// and Discogs on their own only without one (owner 2026-10-26)
	nurWo(ms, "dokumente", func(modul.Eintrag) bool { return s.docsMail != "" || n.UploadDir != "" || s.paperlessPublic != "" })
	nurWo(ms, "musik", func(e modul.Eintrag) bool {
		switch {
		case e.Pfad == pages.MusikPath:
			return musicInbox != ""
		case musicInbox != "" || hh.Wuensche == nil:
			return false
		}
		return e.Pfad != pages.PlattePath || hh.Wuensche.Regale != nil
	})
	nurWo(ms, "gesehen", func(e modul.Eintrag) bool { return e.Pfad != pages.MixPath || s.mix != nil })
	if s.dienste == nil { // Laib has not said yet what runs: unknown is not missing, so they wait outside the list (dienstePflegen)
		return ms
	}
	// the box's apps Homes only leads to, on with their service (owner 2026-11-04: their setup is theirs)
	return append(ms,
		link("fotos", "immich", "Immich", einrichten.App("Immich", "app.alextran.immich", einrichten.Web("photos", s.domain), "https://immich.app/docs/features/mobile-app", "schritt.fotos", "schritt.fotos-sichern"),
			"HOMES_IMMICH_URL", "HOMES_IMMICH_KEY", "HOMES_IMMICH_PUBLIC_URL"), // a contact's Fotos, its face (owner 2026-11-05), a person per contact (2026-11-06)
		link("passwoerter", "vaultwarden", "Vaultwarden", einrichten.App("Bitwarden", "com.x8bit.bitwarden", einrichten.Web("vault", s.domain),
			"https://bitwarden.com/help/getting-started-mobile/", "schritt.tresor", "schritt.tresor-passwort")),
		link("filme", "media", "Jellyfin", einrichten.App("Jellyfin", "org.jellyfin.mobile", einrichten.Web("media", s.domain), "https://jellyfin.org/docs/general/clients/", "schritt.anmelden")),
		link("hoerbuecher", "audiobookshelf", "Audiobookshelf", einrichten.App("Audiobookshelf", "com.audiobookshelf.app", einrichten.Web("hoerbuecher", s.domain), "https://www.audiobookshelf.org/guides/", "schritt.anmelden")))
}

// nurWo keeps of a module's entries those the box has.
func nurWo(ms []modul.Modul, name string, hat func(modul.Eintrag) bool) {
	i := slices.IndexFunc(ms, func(m modul.Modul) bool { return m.Name == name })
	ms[i].Nav = slices.DeleteFunc(ms[i].Nav, func(e modul.Eintrag) bool { return !hat(e) })
}

// logModule builds the box's module list, switches off what
// HOMES_MODULE_AUS names, and logs it (ADR 0001): what this box can do,
// and why not. A broken catalog stops Homes.
func logModule(s *site) *modul.Liste {
	l, err := modul.Bauen(ausschalten(s, katalog(*s), os.Getenv("HOMES_MODULE_AUS")))
	if err != nil {
		protokoll.Fatalf("homes: %v", err)
	}
	protokoll.Printf("homes: %s", protokoll.Wort(l.String()))
	return l
}

// dienstePflegen keeps the link modules with the services Laib runs. At
// start Laib may not answer: whoever restarts Homes holds Laib's lock until
// Homes is healthy, so the first ask can time out. Until Laib answers it is
// asked again after erst, doubling to ten times that; then every spaeter,
// so a service added or removed later shows without a restart. An answer
// that changes the services builds the list anew from start (the site before
// HOMES_MODULE_AUS took its part out), in liste's place for every holder,
// and ticks off the wishes it fulfils.
func dienstePflegen(ctx context.Context, start site, liste *modul.Liste, erst, spaeter time.Duration) {
	for wait := time.Duration(0); ; {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		d := einrichten.Dienste(ctx, start.ops, 5*time.Second)
		if d == nil {
			wait = min(max(2*wait, erst), 10*erst)
			continue
		}
		if start.dienste == nil || !maps.Equal(d, start.dienste) {
			start.dienste = d
			s := start // ausschalten takes what it switches off out of its own copy
			liste.Setzen(logModule(&s))
			go schliesseWuensche(ctx, s.ops, liste, time.Minute)
		}
		wait = spaeter
	}
}

// schliesseWuensche ticks off, once Laib answers, the open wish of each
// module that is on (ADR 0001 §10, laib#1038): Homes closes it as the
// homes hand with no person, which Laib reads as umgesetzt. A Laib that
// takes no wish ends it; one that does not answer is asked again.
func schliesseWuensche(ctx context.Context, l *laib.Client, liste *modul.Liste, wait time.Duration) {
	for try := 0; try < 8; try++ {
		if try > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait << try):
			}
		}
		if geht, err := l.NimmtWuensche(ctx); !geht {
			if err == nil {
				return // an older Laib takes no wish: none to close
			}
			continue
		}
		je, err := l.Wuensche(ctx, liste.Frage())
		if err != nil {
			protokoll.Printf("homes: wishes of the modules on: %v", err)
			continue
		}
		for name, w := range je {
			if liste.An(name) && (w.Stand == "angefordert" || w.Stand == "wartet" || w.Stand == "eingerichtet") {
				if _, err := l.AufgabeErledigt(ctx, w.Aufgabe, ""); err != nil {
					protokoll.Printf("homes: closing the wish for %s (Box-Aufgabe #%d): %v", protokoll.Wort(name), w.Aufgabe, err)
				} else {
					protokoll.Printf("homes: %s is on: its wish (Box-Aufgabe #%d) is ticked off", protokoll.Wort(name), w.Aufgabe)
				}
			}
		}
		return
	}
}

// schaltbar are the modules HOMES_MODULE_AUS can switch off today (ADR 0001
// steps H3–H5: the leaf areas, each with its own paths and backend; the
// documents, the notes, the music and the lists; the calendar, the
// contacts and the account on the one Radicale connection), each with how
// its backend leaves the site: off, its field stays nil, so no page,
// route, tool or background work learns of it (ADR 0001 §1). The others
// follow in H6.
var schaltbar = map[string]func(*site){
	"werkstatt":    func(s *site) { s.tickets, s.anmeldung = nil, nil },
	"netzlaufwerk": func(s *site) { s.samba = nil },
	"podcasts":     func(s *site) { s.podcasts, s.hh.Podcasts, s.napi.Haushalt.Podcasts, s.napi.Hoeren = nil, nil, nil, nil },
	"gesehen":      func(s *site) { s.gesehen, s.mix = nil, nil },
	"standort":     func(s *site) { s.napi.Reitti = nil },
	"sicherung":    func(s *site) { s.napi.Sicherung = nil },
	// the Dokumente page's ways in, the app's upload, the doc widget and tools
	"dokumente": func(s *site) {
		s.haushalt(func(h *haushalt.Config) { h.Documents = nil })
		s.napi.UploadDir, s.docsMail, s.paperlessPublic = "", "", ""
	},
	// the folder, its search by meaning, the note widget, Merken and the tools
	"notizen": func(s *site) { s.haushalt(func(h *haushalt.Config) { h.Notes, h.Library = nil, nil }) },
	// the inbox, the wish list (a shared song is a note again), Discogs and Platte
	"musik": func(s *site) {
		s.musik, s.napi.Sammlung, s.napi.Party = "", nil, nil
		s.haushalt(func(h *haushalt.Config) { h.Wuensche = nil })
	},
	// the lists and their tools; the music wish list keeps its own (hh.Wuensche.Listen)
	"einkauf": func(s *site) { s.haushalt(func(h *haushalt.Config) { h.Einkauf = nil }) },
	// H5, one Radicale account: each module leaves only its own field, the
	// others keep theirs (Contacts and Konto are their own, not Calendar)
	"kalender": func(s *site) { s.haushalt(func(h *haushalt.Config) { h.Calendar = nil }) },
	"kontakte": func(s *site) { s.haushalt(func(h *haushalt.Config) { h.Contacts = nil }); s.kontaktURL = "" }, // and no public page
	"konto":    func(s *site) { s.napi.Konto = nil },
	"familie":  func(s *site) { s.familieAus = true }, // her book „Familie“ stays in Radicale, unread
	// H6: the house, its energy, the Sprechen field, the counts. With
	// geraete off Homes speaks no HA: the house paths, the microphone (HA's
	// speech-to-text) and the voice counts go; the event stream stays (core)
	"geraete":   func(s *site) { s.napi.HA, s.voice = nil, nil },
	"energie":   func(s *site) { s.napi.OhneEnergie = true },
	"sprechen":  func(s *site) { s.bote, s.napi.Bote, s.boteSignal = nil, nil, "" },
	"nutzung":   func(s *site) { s.usage, s.voice = nil, nil },
	"auftraege": func(s *site) { s.napi.OhneAuftraege = true },
	// the services Homes only leads to: off, their setup and task are gone, nothing else knew of them
	"fotos": func(*site) {}, "passwoerter": func(*site) {}, "filme": func(*site) {}, "hoerbuecher": func(*site) {},
}

// haushalt changes the Haushalt source's backends, the Bote's and
// napi's copy alike.
func (s *site) haushalt(f func(*haushalt.Config)) {
	f(&s.hh)
	f(&s.napi.Haushalt)
}

// ausschalten applies HOMES_MODULE_AUS, "podcasts,standort" (ADR 0001 §5):
// each module named that is on is marked aus and its backend taken out of
// s. A name Homes does not know, or cannot switch off yet, is logged and
// ignored, never fatal: Laib and Homes release apart.
func ausschalten(s *site, ms []modul.Modul, liste string) []modul.Modul {
	for i := range ms {
		ms[i].Schaltbar = schaltbar[ms[i].Name] != nil
	}
	for _, name := range strings.Split(liste, ",") {
		name = strings.TrimSpace(name)
		i := slices.IndexFunc(ms, func(m modul.Modul) bool { return m.Name == name })
		switch {
		case name == "" || i < 0 && s.dienste == nil: // a link module waits for Laib's answer (dienstePflegen)
		case i < 0:
			protokoll.Printf("homes: HOMES_MODULE_AUS: no module %q, ignored", protokoll.Wort(name))
		case ms[i].Warum == modul.Fehlt: // its backend is gone too: off wins, so it is never offered (owner 2026-11-07)
			ms[i].Warum, ms[i].Grund = modul.Aus, texte.T(texte.GrundAus)+" "+ms[i].Grund
		case schaltbar[name] == nil:
			protokoll.Printf("homes: HOMES_MODULE_AUS: %s cannot be switched off yet (ADR 0001 H6), it stays on", protokoll.Wort(name))
		case ms[i].An():
			ms[i].Warum, ms[i].Grund = modul.Aus, texte.T(texte.GrundAus)
			schaltbar[name](s)
		}
	}
	for i, m := range ms { // a module whose Braucht went off goes with it: energie with geraete
		for _, b := range m.Braucht {
			if j := slices.IndexFunc(ms, func(o modul.Modul) bool { return o.Name == b }); ms[i].An() && j >= 0 && !ms[j].An() {
				ms[i].Warum, ms[i].Grund = modul.Aus, fmt.Sprintf(texte.T(texte.GrundBraucht), ms[j].Titel)
				schaltbar[m.Name](s)
			}
		}
	}
	return ms
}

// startLeaf starts the modules' background work, only for those on: the
// podcasts' new episodes (haus#123), the backups' old parts (haus#207),
// the music wishes that arrived (laib#695).
func startLeaf(ctx context.Context, s site) {
	if s.hh.Wuensche != nil {
		go tickWishes(ctx, s.hh.Wuensche, s.notify)
	}
	if s.podcasts != nil {
		go tellNewEpisodes(ctx, s.podcasts, s.notify)
	}
	if s.mix != nil {
		go s.mix.Pflegen(ctx, time.Hour)
	}
	if s.napi.Sicherung != nil {
		go s.napi.Sicherung.Pflegen(nil) // parts untouched for a week go, now and daily
	}
}

// einrichtung is each person's setup tasks (owner 2026-11-04): the modules
// on, the Homes app (done once paired), what each module's service has
// seen of the person (gesehen), the ticks in HOMES_DATA, and the app's
// shortcuts this box has.
func einrichtung(s site, gekoppelt func(string) bool, gesehen map[string]func(context.Context, string) (bool, error)) *einrichten.Quellen {
	q := &einrichten.Quellen{Module: s.napi.Module, Haken: einrichten.Open(s.dataDir), Gekoppelt: gekoppelt, Adresse: s.publicURL, Ziele: map[string]string{},
		Admins: einrichten.OpenAdmins(s.dataDir), Gesehen: gesehen}
	if q.Admins != nil {
		q.Admins.Liste = samba.FromEnv().Admins // the household's own list (file-share's, from LLDAP); without it, a page visit
	}
	if n, err := q.Haken.Umbenennen("erkannt", einrichten.Gesehen); err != nil || n > 0 { // the word before 2026-12-11, once
		protokoll.Printf("homes: einrichtung: %d done tasks now %q: %v", n, protokoll.Wort(einrichten.Gesehen), err)
	}
	if s.publicURL != "" {
		q.HomesApp = &modul.Einrichtung{Web: s.publicURL, App: "Homes", Paket: app.Paket, Store: app.Quelle + "/releases/latest/download/app-release.apk",
			Anleitung: app.Quelle + "#readme", Schritte: []string{"schritt.homes-android", "schritt.homes", "schritt.homes-iphone"}}
	}
	if g := s.gesichter; g != nil { // the key owner's open questions in Immich, a task while there are any
		q.Immich = g.Offen
	}
	if s.hh.Einkauf != nil { // the app's launcher shortcuts: the shopping list, the timeline, the camera into Paperless
		q.Ziele["einkauf"] = s.publicURL + pages.EinkaufPath
	}
	if r := s.napi.Reitti; r != nil && pages.AppURL(r.PublicURL) != "" {
		q.Ziele["zeitleiste"] = pages.AppURL(r.PublicURL)
	}
	if s.napi.UploadDir != "" {
		q.Ziele["scannen"] = s.publicURL + "/napi/upload"
	}
	// the app's rows of Standortverlauf and Musik say where they stand, as Mehr does, and
	// Standortverlauf's tap opens the timeline itself once connected (owner 2026-11-08: „direkter“)
	seiten := pages.StartConfig{Reitti: s.napi.Reitti, PublicURL: s.publicURL, MusicInbox: s.musik, Loc: s.hh.Loc}
	if d := s.hh.Notes; d != nil && s.publicURL != "" { // the recipes after Notizen, under „Öffnen“, with how many (owner 2026-11-27)
		q.Nach = func(ctx context.Context, _, name string) []einrichten.NapiModul {
			if name != "notizen" {
				return nil
			}
			row := einrichten.NapiModul{Name: "rezepte", Titel: "Rezepte", Icon: "rezepte", Oeffnen: true, Web: s.publicURL + pages.RezeptePath, NurWeb: true}
			c, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
			if es, err := einkauf.Rezepte(c, d); err == nil {
				row.Anzahl, row.Stand = len(es), texte.Anzahl(len(es), "Rezept", "Rezepte")
			}
			return []einrichten.NapiModul{row}
		}
	}
	q.Bereiche = bereiche(s, q.IstAdmin) // the start screen's areas (homes-android#290)
	q.Zeile = func(person string, m modul.Modul) (ziel, stand string) {
		if pfad := map[string]string{"standort": pages.StandortPath, "musik": pages.MusikPath}[m.Name]; pfad != "" {
			ziel, stand = pages.Zeile(seiten, person, pfad)
		}
		return ziel, stand
	}
	return q
}

// geraeteGesehen are the modules' own checks (a task is only ever asked of
// a module that is on): Jellyfin's devices and Audiobookshelf's listening
// sessions, where Homes holds a key that may read every person's; Immich's
// phone-app sessions and the Bote's writers from Laib's checks, `laib status`'s
// „gesehen“ (laib DATA.md flow 40). Passwörter none: no second program reads
// Vaultwarden's database (owner 2026-12-11), so the person ticks it.
func geraeteGesehen(jf *jellyfin.Client, ab *abs.Client, l *laib.Client) map[string]func(context.Context, string) (bool, error) {
	out := map[string]func(context.Context, string) (bool, error){}
	if l != nil {
		out["fotos"], out["sprechen"] = l.GesehenVon("immich"), l.GesehenVon("bote")
	}
	if jf != nil {
		out["filme"] = jf.HatGeraet
	}
	if ab != nil {
		out["hoerbuecher"] = ab.HatGeraet
	}
	return out
}

// bereiche are the app's start screen's areas' lines for a person (homes-android#290), each read within 2 s, none while its
// backend is silent: ausloeser the tags and their last run, archiv the archive's own line, dokumente Paperless' week, energie the web tile's, auftraege the board (admins).
func bereiche(s site, admin func(string) bool) func(context.Context, string) map[string]string {
	return func(ctx context.Context, person string) map[string]string {
		out := map[string]string{}
		c, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		now, loc := time.Now(), cmp.Or(s.hh.Loc, time.Local)
		if t := s.napi.Tags; t != nil {
			if st := t.Stand(c, now, loc); st != "" {
				out["ausloeser"] = st
			}
		}
		for _, p := range s.plugins.Lesen(c, person) {
			if p.Plugin == "archiv" && p.Zeile != "" {
				out["archiv"] = p.Zeile
			}
		}
		if h := s.napi.HA; h != nil && !s.napi.OhneEnergie { // owner 2026-12-06: the Energie tile back in the app
			states, _ := h.States(c) // HA silent: no flow, no line
			out["energie"] = pages.EnergieKurz(c, pages.StartConfig{Energy: s.napi.Energy, HA: h, Loc: s.hh.Loc}, states)
		}
		if d := s.hh.Documents; d != nil {
			if docs, err := d.Recent(c, 50); err == nil {
				n := len(slices.DeleteFunc(docs, func(d paperless.Doc) bool { return now.Sub(d.Added) >= 7*24*time.Hour }))
				out["dokumente"] = map[bool]string{true: "nichts Neues diese Woche", false: strconv.Itoa(n) + " diese Woche"}[n == 0]
			}
		}
		if b := s.napi.Brett; b != nil && !s.napi.OhneAuftraege && admin(person) { // an admin's Werkstatt: what happens there
			if board, err := b.Board(c); err == nil {
				out["auftraege"] = board.Offen()
			}
		}
		return out
	}
}
