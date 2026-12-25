package modul

import "slices"

// Wer is who may see an area.
type Wer uint8

const (
	Alle       Wer = iota // everyone who reaches the page
	Angemeldet            // someone signed in (a paired phone's person always is)
	NurAdmins             // the admins
)

// Bereich is one area of Homes as the family selects it (ADR 0001 §13,
// owner 2026-12-06): the web's and the app's „Alles auf einen Blick“ are
// built from the one Katalog, so both say the same name in the same order
// with the same picture.
type Bereich struct {
	ID    string // the stable key: /napi/kann "bereiche", the app's tile, /napi/einrichtung "bereiche"'s line. Never renamed.
	Wort  string // its name's internal/texte id, said in the reader's language
	Icon  string // its picture's key, the same on the web (pages) and in the app (a drawable)
	Modul string // the module that brings it; "" the core's, always there
	Ort   Ort    // Kachel: a tile of the web's Start; Nirgends: reached from another page, or the phone's own
	Pfad  string // its page in Homes; "" a screen only the phone has (NurTelefon)
	Wer   Wer
	// Mehr is the app key (/napi/kann "app" "mehr") it stands for: the
	// area is there only while the answer carries it (the person's own
	// archive, the admins' Aufträge, the geraete module's Auslöser)
	Mehr string
	App  bool // an app before 2026-12-23, which does not draw by Ort, shows it
}

// NurTelefon: a screen only the phone has (NFC, the contact exchange), no page in Homes.
func (b Bereich) NurTelefon() bool { return b.Pfad == "" }

// Katalog is every area in its one order. Start's tiles (Kachel) are the
// same on the web and in the app (owner 2026-12-23: „Gleiches sieht
// unterschiedlich aus … radikal einfach“): at most twelve, and a new area
// moves into one of them instead of becoming one more. What is heard and
// watched is behind one tile (HoerenSehen), what is seldom needed behind
// the gear (Zahnrad). App is what an app before that list drew; a newer
// one draws by Ort. Names follow one rule (owner 2026-12-06): „Geräte“ are
// Home Assistant's things, a paired phone is a „Telefon“.
var Katalog = []Bereich{
	{ID: "start", Wort: "nav.start", Icon: "start", Pfad: "/start"},
	{ID: "geraete", Wort: "modul.geraete", Icon: "geraete", Modul: "geraete", Pfad: "/raeume"},    // Start's „Deine Geräte“, „Alle →“, as in the app
	{ID: "aufgaben", Wort: "nav.aufgaben", Icon: "aufgaben", Pfad: "/fuer-dich", Wer: Angemeldet}, // Start's „Für dich“ row, only while something waits

	{ID: "einkauf", Wort: "modul.einkauf", Icon: "einkauf", Modul: "einkauf", Ort: Kachel, Pfad: "/einkauf"},
	{ID: "notizen", Wort: "modul.notizen", Icon: "notizen", Modul: "notizen", Ort: Kachel, Pfad: "/notizen"},
	{ID: "kontakte", Wort: "modul.kontakte", Icon: "kontakte", Modul: "kontakte", Ort: Kachel, Pfad: "/kontakte"},
	{ID: "dokumente", Wort: "modul.dokumente", Icon: "dokumente", Modul: "dokumente", Ort: Kachel, Pfad: "/dokumente", App: true},
	{ID: "netzlaufwerk", Wort: "bereich.dateien", Icon: "netzlaufwerk", Modul: "netzlaufwerk", Ort: Kachel, Pfad: "/netzlaufwerk", Wer: Angemeldet}, // the app opens the files themselves
	{ID: "hoeren", Wort: "bereich.hoeren", Icon: "hoeren", Ort: Kachel, Pfad: "/hoeren-sehen"},                                                      // only while one of its rows is there
	{ID: "gesehen", Wort: "bereich.sehen", Icon: "gesehen", Modul: "gesehen", Ort: Kachel, Pfad: "/gesehen", Wer: Angemeldet},                       // films and series, apart from what is heard (owner 2026-12-25)
	{ID: "energie", Wort: "modul.energie", Icon: "energie", Modul: "energie", Ort: Kachel, Pfad: "/energie", App: true},
	{ID: "archiv", Wort: "bereich.archiv", Icon: "archiv", Ort: Kachel, Pfad: "/meine-daten/archiv", Wer: Angemeldet, Mehr: "archiv", App: true}, // the person's archive itself, the web's and the app's
	{ID: "standort", Wort: "bereich.standort", Icon: "standort", Modul: "standort", Ort: Kachel, Pfad: "/standort", Wer: Angemeldet, App: true},
	{ID: "auftraege", Wort: "modul.auftraege", Icon: "auftraege", Modul: "auftraege", Ort: Kachel, Wer: NurAdmins, Mehr: "auftraege", App: true}, // the phone's own (laib ADR 0038 §4)

	{ID: "musik-fuer-dich", Wort: "bereich.musikmix", Icon: "musik", Modul: "gesehen", Ort: HoerenSehen, Pfad: "/musik-fuer-dich", Wer: Angemeldet}, // with Jellyfin's key only (cmd chooses)
	{ID: "musik", Wort: "modul.musik", Icon: "musik", Modul: "musik", Ort: HoerenSehen, Pfad: "/musik", App: true},
	// Platte erfassen and Discogs live on Musik (owner 2026-10-26); on their own only on a box without a music inbox (cmd chooses)
	{ID: "platte", Wort: "nav.platte", Icon: "platte", Modul: "musik", Ort: HoerenSehen, Pfad: "/platte"},
	{ID: "discogs", Wort: "bereich.discogs", Icon: "discogs", Modul: "musik", Ort: HoerenSehen, Pfad: "/discogs", Wer: Angemeldet},
	{ID: "podcasts", Wort: "modul.podcasts", Icon: "podcasts", Modul: "podcasts", Ort: HoerenSehen, Pfad: "/podcasts"},

	{ID: "meine-daten", Wort: "meine-daten.titel", Icon: "daten", Ort: Zahnrad, Pfad: "/meine-daten", Wer: Angemeldet},      // every source of the person's data, theirs only (homes#342)
	{ID: "kalender", Wort: "bereich.kalender", Icon: "kalender", Modul: "kalender", Ort: Zahnrad, Pfad: "/kalender"},        // the days are in the phone's own calendar (owner 2026-12-24); here they are managed
	{ID: "ausloeser", Wort: "bereich.ausloeser", Icon: "ausloeser", Modul: "geraete", Mehr: "ausloeser", App: true},         // the phone's own (ADR 0004), from the Werkstatt and „Alle Geräte“ (owner 2026-12-24)
	{ID: "austausch", Wort: "bereich.austausch", Icon: "austausch", App: true},                                              // the phone's own, opened from Kontakte
	{ID: "apps", Wort: "bereich.apps", Icon: "apps", Ort: Zahnrad, Pfad: "/apps", Wer: Angemeldet, Mehr: "apps", App: true}, // Laib's list of the box's pages (owner 2026-12-09): the app opens apps_url
	{ID: "box", Wort: "bereich.box", Icon: "box", Ort: Zahnrad, Pfad: "/box", Wer: NurAdmins},

	{ID: "familie", Wort: "modul.familie", Icon: "kontakte", Modul: "familie", Pfad: "/familie"},                               // a segment of Kontakte
	{ID: "fotos", Wort: "modul.fotos", Icon: "fotos", Modul: "fotos", Pfad: "/fotos"},                                          // leads to Immich; the task to connect it is „Wenn du mal Zeit hast“'s (owner 2026-12-24)
	{ID: "rezepte", Wort: "bereich.rezepte", Icon: "rezepte", Modul: "notizen", Pfad: "/rezepte", App: true},                   // Einkauf's second tab
	{ID: "daten-sichern", Wort: "modul.sicherung", Icon: "daten", Modul: "sicherung", Pfad: "/daten-sichern", Wer: Angemeldet}, // the doing, from Meine Daten and the phone
	{ID: "sprechen", Wort: "modul.sprechen", Icon: "sprechen", Modul: "sprechen", Pfad: "/sprechen", App: true},                // the microphone in Start's head, the web's and the app's
	{ID: "homes", Wort: "bereich.homes", Icon: "homes", Pfad: "/start", App: true},                                             // the app's way into Homes itself
}

// Start is Start's sections in their one order (owner 2026-12-06: the
// web's Start as clean as the app's): the web draws them so, and the app
// reads the same list (GET /napi/start). Each section is there only while
// it has something to say; Für dich, only while something waits, comes
// before the devices (owner 2026-12-23).
var Start = []string{"jetzt", "aufgaben", "geraete", "bereiche"}

// Rang is an area's place in Katalog, in tens: a plugin's entry sits
// between two (homes ADR 0003); 0 for an id not in it.
func Rang(id string) int {
	return (slices.IndexFunc(Katalog, func(b Bereich) bool { return b.ID == id }) + 1) * 10
}

// Oeffnen: an app that does not read /napi/kann's bereiche lists the
// module under „Öffnen“ (/napi/einrichtung "oeffnen", owner 2026-11-07):
// the area named after it is in the app and has a page (Dokumente, Musik,
// Standortverlauf, Energie, Sprechen).
func Oeffnen(modul string) bool {
	return slices.ContainsFunc(Katalog, func(b Bereich) bool { return b.Modul == modul && b.ID == modul && b.App && b.Pfad != "" })
}

// BereichJSON is one area as the app reads it (GET /napi/kann "bereiche"),
// in Katalog's order: those this box has on for the device's person.
type BereichJSON struct {
	ID         string `json:"id"`
	Name       string `json:"name"` // in the phone's language
	Icon       string `json:"icon"`
	Modul      string `json:"modul,omitempty"`
	Ort        string `json:"ort,omitempty"`  // kachel: a tile of Start; hoeren: a row of Hören; zahnrad: behind the gear; none: reached from another page
	Pfad       string `json:"pfad,omitempty"` // its page in Homes, under HOMES_PUBLIC_URL
	App        bool   `json:"app"`            // an app that does not draw by ort shows it
	NurTelefon bool   `json:"nur_telefon"`    // a screen of the app's own: an app that does not know the id leaves it out
}

var orte = map[Ort]string{Kachel: "kachel", HoerenSehen: "hoeren", Zahnrad: "zahnrad"}

// Bereiche are Katalog's areas this box has for a person (admin or not),
// with an app key in mehr only while k carries it; name says each area's
// name in the reader's language.
func (l *Liste) Bereiche(k Kann, admin bool, name func(wort string) string) []BereichJSON {
	out := []BereichJSON{}
	for _, b := range Katalog {
		if (b.Modul != "" && !l.An(b.Modul)) || (b.Wer == NurAdmins && !admin) || (b.Mehr != "" && !slices.Contains(k.App.Mehr, b.Mehr)) {
			continue
		}
		out = append(out, BereichJSON{ID: b.ID, Name: name(b.Wort), Icon: b.Icon, Modul: b.Modul, Ort: orte[b.Ort], Pfad: b.Pfad, App: b.App, NurTelefon: b.NurTelefon()})
	}
	if !slices.ContainsFunc(out, func(b BereichJSON) bool { return b.Ort == orte[HoerenSehen] }) { // no empty tile
		out = slices.DeleteFunc(out, func(b BereichJSON) bool { return b.ID == "hoeren" })
	}
	return out
}
