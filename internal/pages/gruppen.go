package pages

import (
	"net/http"

	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/modul"
)

// gruppen are the modules' pages as they are built, by module name.
type gruppen map[string][]modul.Route

func (gs gruppen) add(name, muster string, h http.HandlerFunc) {
	gs[name] = append(gs[name], modul.Route{Muster: muster, Handler: h, Klasse: modul.Person})
}

// app are a module's addresses whose screen is the app's alone (InDerApp).
func (gs gruppen) app(cfg StartConfig, name string, muster ...string) {
	for _, m := range muster {
		gs.add(name, m, InDerApp(cfg, name))
	}
}

func (gs gruppen) admin(name, muster string, h http.HandlerFunc) {
	gs[name] = append(gs[name], modul.Route{Muster: muster, Handler: h, Klasse: modul.Admin})
}

// Gruppen are each module's pages (ADR 0001 §1, homes#243), by module
// name; Homes mounts them behind the proxy secret with the core's (Start,
// Mehr, Box, Willkommen, …). Each is what its module serves with its
// backend set and, where a page says so, without one (notSet: „noch
// nicht eingerichtet“); HOMES_MODULE_AUS unsets an off module's backend,
// so its group is a box's without it. With einkauf off, the music wish
// list's page is musik's.
func Gruppen(cfg StartConfig) map[string][]modul.Route {
	gs := gruppen{}
	if cfg.HA != nil { // the word each speaker listens for, as it reports it (owner 2026-10-30)
		gs.add("geraete", AktivierungswortPath, Aktivierungswort(cfg))
	}
	if cfg.Tags != nil { // a tag's own page and the admins' answer to a wish (ADR 0004 §5, §8)
		gs.add("geraete", TagPath, Tag(cfg))
		gs.add("geraete", TagFreigabePath, TagFreigabe(cfg))
	}
	gs.app(cfg, "geraete", "/raeume")
	gs.add("geraete", AutomationenPath, Automationen(cfg)) // the house's automations, on and off (owner 2026-12-15)
	gs.add("geraete", HauskartePath, Hauskarte(cfg))       // the house map: a 302 to the Rundgang (ADR 0008)

	gs.add("geraete", cards.ThingPages, Ding(cfg))             // each thing's own page, which the widgets name (haus#28)
	gs.add("geraete", cards.SwitchPath, Schalten(cfg))         // a page's switch, the widgets' rule (haus#35)
	gs.add("geraete", DruckerPruefenPath, DruckerPruefen(cfg)) // a printer connected again and checked (owner 2026-11-14)
	if cfg.Gaeste != nil {
		gs.admin("geraete", GaestePath, Gaeste(cfg)) // Box → Gäste: a guest's link, admins (ADR 0007); the guest's page is not behind the proxy (cmd/homes)
	}
	if !cfg.OhneEnergie {
		gs.app(cfg, "energie", "/energie")
	}
	gs.add("sprechen", "/sprechen", Sprechen(cfg)) // the Sprechen field to the Bote, and its reply (haus#12)
	gs.add("sprechen", HoerenPath, Hoeren(cfg))    // the field's microphone, HA's speech-to-text (haus#63)
	gs.add("kalender", "/kalender", Kalender(cfg))
	gs.add("kalender", "/kalender/verwalten", KalenderVerwalten(cfg))     // Deine Kalender: hinzufügen, Farbe, Trennen (haus#66)
	gs.add("kalender", "/kalender/hinzufuegen", KalenderHinzufuegen(cfg)) // Google, ein Abo, ein neuer Kalender
	gs.add("kalender", "/kalender/aendern", KalenderAendern(cfg))         // one calendar's buttons
	gs.add("kalender", cards.ReminderPages, Erinnerung(cfg))
	gs.add("kontakte", cards.ContactPages, Kontakt(cfg))
	gs.add("kontakte", MeineKontaktePath+"/", MeineKontakte(cfg)) // …/<uid>/fotos
	gs.app(cfg, "kontakte", KontaktePath, MeineKontaktePath, KontakteGruppenPath, AufraeumenPath, DieselbePath, TelefonbuchPath)
	if cfg.Familie != nil {
		gs.app(cfg, "familie", FamiliePath, WerIstWerPath)
	}
	gs.add("kontakte", PruefenPath, Pruefen(cfg))     // Kontakt prüfen lassen: the link to a contact (owner 2026-11-07)
	gs.add("kontakte", AntwortenPath, Antworten(cfg)) // its answers, before → after, taken or not
	gs.add("kontakte", AntwortenPath+"/", Antworten(cfg))
	if cfg.Einkauf != nil || cfg.Wuensche != nil { // haus#118; with einkauf off, the music wish list only (ADR 0001 H4)
		name := "einkauf"
		if cfg.Einkauf == nil {
			name = "musik"
		}
		gs.app(cfg, name, EinkaufPath)
	}
	gs.app(cfg, "notizen", "/notizen", cards.NotePages, RezeptePath) // a note's own address too, as a message carries it
	gs.app(cfg, "dokumente", DokumentePath, ZuordnenPath)
	gs.add("dokumente", ScannenPath, Scannen(cfg))       // the scan orders to Laib (haus#76, laib#568)
	gs.add("dokumente", TrennblattPath, Trennblatt(cfg)) // separator sheets to print, PATCH T (haus#161)
	gs.add("dokumente", cards.DocumentPages, Dokument(cfg))
	if cfg.Discogs != nil {
		gs.add("musik", DiscogsZurueckPath, DiscogsZurueck(cfg)) // the browser's way back from Discogs; connecting is the app's
	}
	gs.add("auftraege", AuftragPath, Auftrag(cfg))                     // a card's link from Signal, led to the app (laib ADR 0038)
	gs.add("auftraege", AuftragBesprechenPath, AuftragBesprechen(cfg)) // „Mit der Box besprechen“ from Laib's Inbox, led to the app (laib#1429)
	gs.add("auftraege", NeuerAuftragPath, NeuerAuftrag(cfg))           // a link that files a card with its text, e.g. from the model test's page
	gs.app(cfg, "gesehen", MixPath)
	gs.add("sicherung", DatenPath, Nachrichten(cfg))           // what goes into the person's archive and how to switch it on (haus#207)
	gs.add("standort", StandortPath, Standort(cfg))            // the person's Reitti token for the app's Standortverlauf (owner 2026-11-02)
	gs.add("netzlaufwerk", "/netzlaufwerk", Netzlaufwerk(cfg)) // each person's network-drive password (haus#52)
	return gs
}
