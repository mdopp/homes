package setup

import (
	"cmp"
	"regexp"
	"strings"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
)

// gruende are the ways a sign-in at Home Connect fails: what the extension says, a word for the log,
// and the sentence with the next step (owner 2027-01-02: „Das klappt nicht“, and nothing said why).
var gruende = [][3]string{
	{"State mismatch", "alte-adresse", "Diese Adresse gehört zu einer früheren Anmeldung. Tippe noch einmal auf „Verbinden“, melde dich an und nimm die Adresse, die danach kommt."},
	{"No authorization code", "ohne-code", "In der Adresse fehlt der hintere Teil. Tippe noch einmal auf „Verbinden“, melde dich an und kopiere sie ganz."},
	{"Token request failed", "abgewiesen", "Home Connect nimmt die Adresse nicht an. Sie gilt nur einmal und nur kurz: Tippe noch einmal auf „Verbinden“, melde dich an und füge sie gleich ein."},
	{"No appliances found", "kein-geraet", "Angemeldet, aber in diesem Konto ist kein Gerät. Nimm das Konto, mit dem das Gerät in der Home-Connect-App verbunden ist."},
	{"could not fetch any", "kein-schluessel", "Angemeldet, aber Home Connect gibt den Schlüssel deines Geräts nicht heraus. Versuch es später noch einmal."},
	{"paired appliances", "keine-liste", "Angemeldet, aber Home Connect gibt die Liste deiner Geräte nicht heraus. Versuch es später noch einmal."},
}

// woran is all of a reason the log may have: a status and the protocol's own word, never a code, a key or an appliance.
var woran = regexp.MustCompile(`\(\d{3}\)|invalid_(?:grant|client|request|scope)|unauthorized_client|access_denied`)

// gescheitert says why the sign-in ended, and writes it down.
func gescheitert(a ha.Ablauf) string {
	roh, _ := a.Worte["error"].(string)
	for _, g := range gruende {
		if strings.Contains(roh, g[0]) {
			protokoll.Printf("setup: home connect: %s %s", protokoll.Wort(g[1]), protokoll.Wort(strings.Join(woran.FindAllString(roh, 3), " ")))
			return g[2]
		}
	}
	satz := map[string]string{
		"all_setup":           "Alle Geräte aus deinem Konto sind schon verbunden.",
		"oauth_fetch_failed":  "Die Anmeldung hat nicht geklappt. Tippe noch einmal auf „Verbinden“.",
		"already_in_progress": "Home Assistant ist mit diesem Gerät schon beschäftigt. Tippe bei genau diesem Gerät noch einmal auf „Verbinden“.",
		"auth_failed":         "Das Gerät nimmt den Schlüssel nicht an. Verbinde es in der Home-Connect-App neu und versuch es dann noch einmal.",
	}[a.Grund]
	wort := "unbekannt"
	if satz != "" {
		wort = a.Grund
	}
	protokoll.Printf("setup: home connect: %s", protokoll.Wort(wort))
	return cmp.Or(satz, "Das hat nicht geklappt. Versuch es gleich noch einmal.")
}
