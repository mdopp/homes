package pages

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/gesehen"
)

// The household's shopping list (haus#118) and the other lists (haus#119):
// EinkaufPath a list (?liste=<id>, the household's Einkauf when none), a
// tap ticks a line off on every phone at once; EinkaufRezeptePath the
// ingredients of one or more recipes, for so many portions, to choose from
// before they go on a list.
const (
	EinkaufRezeptePath = "/einkauf/rezepte"
)

// ListeLive is what Live tells when a list changed: the page carries it,
// so it is fetched again. A token, not the list's name: every listener
// hears it, a person's own list is theirs alone.
func ListeLive(r caldav.ListRef) string {
	sum := sha256.Sum256([]byte("homes-liste:" + r.ID()))
	return "homes.liste." + hex.EncodeToString(sum[:6])
}

const (
	saysEinkaufHow   = "Die Liste des Haushalts. Ein Tipp hakt ab, auf allen Handys zugleich. Auf dem Handy auch als Aufgabenliste „Einkauf“ (über DAVx⁵)."
	saysListeHow     = "Eine Liste für den ganzen Haushalt. Ein Tipp hakt ab, auf allen Handys zugleich; auf dem Handy auch als Aufgabenliste."
	saysListeMine    = "Nur für dich: die anderen sehen sie nicht. Auf deinem Handy als Aufgabenliste in deinem eigenen Konto."
	saysEinkaufEmpty = "Die Liste ist leer. Schreib oben, was fehlt, oder nimm die Zutaten eines Rezepts."
	saysEinkaufDown  = "Die Liste lässt sich gerade nicht lesen: Radicale antwortet nicht."
	saysEinkaufWrite = "Das ließ sich gerade nicht speichern: Radicale antwortet nicht. Versuch es gleich noch einmal."
	saysEinkaufRace  = "Jemand hat die Liste gerade gleichzeitig geändert. Versuch es noch einmal."
	saysNoRecipes    = "Noch kein Rezept gemerkt. Ein Rezept merkst du dir unter Notizen mit „Aus Link merken“."
	saysNoList       = "Diese Liste gibt es nicht."
	saysListMade     = "Die Liste ist angelegt."
	saysListGone     = "Die Liste ist gelöscht."
	saysListBack     = "Die Liste ist wieder da, mit allen Zeilen."
)

// einkaufWait is how long a change may take before the page says so.
var einkaufWait = 20 * time.Second

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

// istWunsch: a wish list, which belongs to Hören, not to Einkauf
// (owner 2026-12-24).
func istWunsch(ref caldav.ListRef) bool { return ref == einkauf.MusikListe || ref == gesehen.Liste }

// germanDate is JJJJ-MM-TT as TT.MM.JJJJ; anything shorter as it is.
func germanDate(d string) string {
	if t, err := time.Parse("2006-01-02", d); err == nil {
		return t.Format("02.01.2006")
	}
	return d
}

// listen makes, deletes and brings back the lists of cfg.
func listen(cfg StartConfig) einkauf.Verwalten {
	return einkauf.Verwalten{Listen: cfg.Einkauf, Korb: cfg.Papierkorb}
}
