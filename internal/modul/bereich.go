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
	App  bool // the app's „Alles auf einen Blick“ shows it
}

// NurTelefon: a screen only the phone has (NFC, the contact exchange), no page in Homes.
func (b Bereich) NurTelefon() bool { return b.Pfad == "" }

// Katalog is every area in its one order: the web's tiles and the app's,
// whose tiles (App) are exactly those it showed, in its order, Sprechen
// (owner 2026-12-06: the app is the reference; „Sprechen“ „wie im Web“) and Energie, back. Names follow one rule (owner 2026-12-06): „Geräte“ are Home
// Assistant's things, a paired phone is a „Telefon“; „Meine Daten“ is the
// area, „Daten sichern“ the phone's doing that fills it.
var Katalog = []Bereich{
	{ID: "start", Wort: "nav.start", Icon: "start", Pfad: "/start"},
	{ID: "geraete", Wort: "modul.geraete", Icon: "geraete", Modul: "geraete", Pfad: "/raeume"}, // Start's „Deine Geräte“, „Alle →“, as in the app
	{ID: "kalender", Wort: "modul.kalender", Icon: "kalender", Modul: "kalender", Ort: Kachel, Pfad: "/kalender"},
	{ID: "kontakte", Wort: "modul.kontakte", Icon: "kontakte", Modul: "kontakte", Ort: Kachel, Pfad: "/kontakte"},
	{ID: "familie", Wort: "modul.familie", Icon: "kontakte", Modul: "familie", Pfad: "/familie"}, // a segment of Kontakte
	{ID: "einkauf", Wort: "modul.einkauf", Icon: "einkauf", Modul: "einkauf", Ort: Kachel, Pfad: "/einkauf"},
	{ID: "notizen", Wort: "modul.notizen", Icon: "notizen", Modul: "notizen", Ort: Kachel, Pfad: "/notizen"},
	{ID: "rezepte", Wort: "bereich.rezepte", Icon: "rezepte", Modul: "notizen", Pfad: "/rezepte", App: true}, // reached from Notizen and Einkauf
	{ID: "dokumente", Wort: "modul.dokumente", Icon: "dokumente", Modul: "dokumente", Ort: Kachel, Pfad: "/dokumente", App: true},
	// Platte erfassen and Discogs live on Musik (owner 2026-10-26); on their own only on a box without a music inbox (cmd chooses)
	{ID: "platte", Wort: "nav.platte", Icon: "platte", Modul: "musik", Ort: Kachel, Pfad: "/platte"},
	{ID: "discogs", Wort: "bereich.discogs", Icon: "discogs", Modul: "musik", Ort: Kachel, Pfad: "/discogs", Wer: Angemeldet},
	{ID: "podcasts", Wort: "modul.podcasts", Icon: "podcasts", Modul: "podcasts", Ort: Kachel, Pfad: "/podcasts"},
	{ID: "gesehen", Wort: "modul.gesehen", Icon: "gesehen", Modul: "gesehen", Ort: Kachel, Pfad: "/gesehen", Wer: Angemeldet},
	{ID: "musik", Wort: "modul.musik", Icon: "musik", Modul: "musik", Ort: Kachel, Pfad: "/musik", App: true},
	{ID: "energie", Wort: "modul.energie", Icon: "energie", Modul: "energie", Ort: Kachel, Pfad: "/energie", App: true},        // owner 2026-12-06: „Die Energie Kachel gerne zurück.“
	{ID: "zusammen", Wort: "zusammen.titel", Icon: "zusammen", Ort: Kachel, Pfad: "/zusammen"},                                 // owner 2026-11-05
	{ID: "meine-daten", Wort: "meine-daten.titel", Icon: "daten", Ort: Kachel, Pfad: "/meine-daten", Wer: Angemeldet},          // every source of the person's data, theirs only (homes#342)
	{ID: "daten-sichern", Wort: "modul.sicherung", Icon: "daten", Modul: "sicherung", Pfad: "/daten-sichern", Wer: Angemeldet}, // the doing, from Meine Daten and the phone
	{ID: "standort", Wort: "modul.standort", Icon: "standort", Modul: "standort", Ort: Kachel, Pfad: "/standort", Wer: Angemeldet, App: true},
	{ID: "sprechen", Wort: "modul.sprechen", Icon: "sprechen", Modul: "sprechen", Ort: Kachel, Pfad: "/sprechen", App: true}, // owner 2026-12-06: a tile, on the web and in the app
	{ID: "netzlaufwerk", Wort: "modul.netzlaufwerk", Icon: "netzlaufwerk", Modul: "netzlaufwerk", Ort: Kachel, Pfad: "/netzlaufwerk", Wer: Angemeldet},
	{ID: "aufgaben", Wort: "nav.aufgaben", Icon: "aufgaben", Pfad: "/aufgaben", Wer: Angemeldet}, // Start's „Deine Aufgaben“ line, as in the app
	{ID: "box", Wort: "bereich.box", Icon: "box", Ort: Kachel, Pfad: "/box", Wer: NurAdmins},
	// the phone's own (ADR 0004, laib ADR 0038 §4, owner 2026-11-28)
	{ID: "ausloeser", Wort: "bereich.ausloeser", Icon: "ausloeser", Modul: "geraete", Mehr: "ausloeser", App: true},
	{ID: "auftraege", Wort: "modul.auftraege", Icon: "auftraege", Modul: "auftraege", Wer: NurAdmins, Mehr: "auftraege", App: true},
	{ID: "austausch", Wort: "bereich.austausch", Icon: "austausch", App: true},
	{ID: "archiv", Wort: "bereich.archiv", Icon: "archiv", Pfad: "/meine-daten/archiv", Wer: Angemeldet, Mehr: "archiv", App: true}, // the person's archive (its card on Meine Daten; the app opens the archive itself)
	{ID: "apps", Wort: "bereich.apps", Icon: "apps", Pfad: "/apps", Wer: Angemeldet, Mehr: "apps", App: true},                       // Laib's list of the box's pages (owner 2026-12-09): the app opens apps_url, the web its own tile
	{ID: "homes", Wort: "bereich.homes", Icon: "homes", Pfad: "/start", App: true},                                                  // the app's way into Homes itself
}

// Start is Start's sections in their one order (owner 2026-12-06: the
// web's Start as clean as the app's): the web draws them so, and the app
// reads the same list (GET /napi/start). Each section is there only while
// it has something to say; the app adds its own rows after the last (this
// phone, the widgets, its version).
var Start = []string{"jetzt", "geraete", "aufgaben", "bereiche", "spuren"}

// Rang is an area's place in Katalog, in tens: a plugin's entry sits
// between two (homes ADR 0003); 0 for an id not in it.
func Rang(id string) int {
	return (slices.IndexFunc(Katalog, func(b Bereich) bool { return b.ID == id }) + 1) * 10
}

// Oeffnen: an app that does not read /napi/kann's bereiche lists the
// module under „Öffnen“ (/napi/einrichtung "oeffnen", owner 2026-11-07):
// it has a tile in the app's overview and one on the web (Dokumente,
// Musik, Standortverlauf, Sprechen).
func Oeffnen(modul string) bool {
	return slices.ContainsFunc(Katalog, func(b Bereich) bool { return b.Modul == modul && b.App && b.Ort == Kachel })
}

// BereichJSON is one area as the app reads it (GET /napi/kann "bereiche"),
// in Katalog's order: those this box has on for the device's person.
type BereichJSON struct {
	ID         string `json:"id"`
	Name       string `json:"name"` // in the phone's language
	Icon       string `json:"icon"`
	Modul      string `json:"modul,omitempty"`
	Ort        string `json:"ort,omitempty"`  // kachel: a tile of the web's Start; none: reached from another page
	Pfad       string `json:"pfad,omitempty"` // its page in Homes, under HOMES_PUBLIC_URL
	App        bool   `json:"app"`            // the app's „Alles auf einen Blick“ shows it
	NurTelefon bool   `json:"nur_telefon"`    // a screen of the app's own: an app that does not know the id leaves it out
}

var orte = map[Ort]string{Kachel: "kachel"}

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
	return out
}
