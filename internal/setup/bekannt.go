package setup

import (
	"cmp"
	"slices"
	"strings"
	"unicode"

	"github.com/mdopp/homes/internal/ha"
)

// da is something the house has already, as the page shows it.
type da struct {
	Name string `json:"name"`
	Raum string `json:"raum,omitempty"`
	Was  string `json:"was"` // what it can do by the way it is connected
}

// dienst is one way of connecting in words of everyday life. einmal: a house
// has one of these by its model; of lamps or plugs it may well have two alike.
type dienst struct {
	name, was string
	einmal    bool
}

var dienste = map[string]dienst{
	"androidtv_remote":     {"Fernbedienung für Android TV", "Den Fernseher ein- und ausschalten und bedienen.", true},
	"apple_tv":             {"AirPlay", "Musik über AirPlay, den Weg von iPhone und Mac.", true},
	"bluetooth":            {"Bluetooth", "Findet Geräte, die nur über Bluetooth senden, zum Beispiel kleine Thermometer.", true},
	"brother":              {"Brother-Drucker", "Zeigt Toner, Papier und ob er druckt.", true},
	"cast":                 {"Google Cast", "Musik und Bilder darauf abspielen, lauter und leiser.", true},
	"dlna_dmr":             {"DLNA", "Musik und Filme darauf abspielen, auf einem älteren Weg.", true},
	"dlna_dms":             {"DLNA-Mediathek", "Die Filme, Musik und Bilder, die dort liegen.", true},
	"esphome":              {"ESPHome", "Selbst gebaute Geräte und Sprachgeräte.", false},
	"fritz":                {"Fritzbox als Router", "Zeigt, welche Geräte im WLAN sind, wie schnell die Leitung ist und ob es Updates gibt.", true},
	"fritzbox":             {"Smart-Home-Teil der Fritzbox", "Steckdosen, Heizkörperregler und Lampen, die an der Fritzbox angemeldet sind.", true},
	"fritzbox_callmonitor": {"Anrufliste der Fritzbox", "Zeigt, wer gerade anruft.", true},
	"home_connect":         {"Home Connect", "Hausgeräte von Bosch, Siemens, Neff und Gaggenau, zum Beispiel wann die Spülmaschine fertig ist.", true},
	"homeconnect_ws":       {"Home Connect zu Hause", "Hausgeräte von Bosch, Siemens, Neff und Gaggenau, direkt im WLAN und ohne die Cloud des Herstellers. Du meldest dich einmal bei Home Connect an.", true},
	"homekit_controller":   {"HomeKit", "Ein Gerät, das auch mit Apple Home geht.", false},
	"hp_printer":           {"HP-Drucker", "Zeigt Tinte und ob er druckt.", true},
	"hue":                  {"Philips Hue", "Die Lampen und Schalter an dieser Hue Bridge.", true},
	"ipp":                  {"Drucker", "Zeigt Tinte und ob er druckt.", true},
	"matter":               {"Matter", "Ein Gerät mit dem gemeinsamen Standard Matter.", false},
	"mcp":                  {"Werkzeuge für den Sprachassistenten", "Was der Sprachassistent von Home Assistant hier fragen und tun kann.", true},
	"meross_lan":           {"Meross", "Steckdosen und Schalter von Meross.", false},
	"music_assistant":      {"Music Assistant", "Musik, Radio und Podcasts auf den Lautsprechern.", true},
	"samsungtv":            {"Samsung-Fernseher", "Den Fernseher ein- und ausschalten und bedienen.", true},
	"shelly":               {"Shelly", "Schalter und Steckdosen von Shelly.", false},
	"sonos":                {"Sonos", "Musik auf diesem Lautsprecher, lauter und leiser.", true},
	"spotify":              {"Spotify", "Zeigt und steuert, was bei Spotify läuft.", true},
	"thread":               {"Thread", "Das Funknetz, über das manche neuen Lampen und Sensoren reden.", true},
	"tplink":               {"TP-Link", "Steckdosen und Lampen von TP-Link, Tapo und Kasa.", false},
	"upnp":                 {"Internetanschluss", "Zeigt, wie viel gerade über die Leitung geht.", true},
}

// heisst is a way's name; one Setup does not know has Home Assistant's.
func heisst(d string) string {
	if x, ok := dienste[d]; ok {
		return x.name
	}
	d = strings.ReplaceAll(d, "_", " ")
	return strings.ToUpper(d[:min(1, len(d))]) + d[min(1, len(d)):]
}

func wasIst(d string) string {
	return cmp.Or(dienste[d].was, "Home Assistant kennt es unter dem Namen „"+heisst(d)+"“.")
}

const nichtsNeues = "Nichts. Es ist dasselbe Gerät, das sich ein zweites Mal meldet. Du kannst es ausblenden."

// schonDa is what the house has of a find already, and what the find would
// add. Two things are one when they are called the same on two ways, or are of
// one model where a house has one; a second plug like the first stays new.
func schonDa(f ha.Fund, name string, vorhanden []ha.Da, raeume map[string]string) (out []da, neu string) {
	gleicherWeg := false
	for _, v := range vorhanden {
		selbst := slices.Contains(v.Dienste, f.Dienst)
		if !slices.ContainsFunc(v.Namen, func(n string) bool {
			return !selbst && strings.EqualFold(n, name) || dienste[f.Dienst].einmal && gleichesModell(n, name)
		}) {
			continue
		}
		gleicherWeg = gleicherWeg || selbst
		for _, d := range v.Dienste {
			x := da{v.Namen[0], raeume[v.Raum], wasIst(d)}
			i := slices.IndexFunc(out, func(y da) bool { return y.Was == x.Was })
			if i < 0 {
				out = append(out, x)
			} else if x.Raum != "" { // the device itself says more than the way it is connected by
				out[i] = x
			}
		}
	}
	for i := len(out) - 1; i > 0; i-- { // one device on two ways is named once
		if v := &out[i-1]; v.Name == out[i].Name && v.Raum == out[i].Raum {
			v.Was += " " + out[i].Was
			out = slices.Delete(out, i, i+1)
		}
	}
	switch {
	case len(out) == 0:
		return nil, ""
	case gleicherWeg:
		return out, nichtsNeues
	}
	return out, wasIst(f.Dienst)
}

// gleichesModell: both names have a word with a number in common, like „5690“ or „3540“.
func gleichesModell(a, b string) bool {
	worte := func(s string) []string {
		return slices.DeleteFunc(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }),
			func(w string) bool { return len(w) < 3 || !strings.ContainsAny(w, "0123456789") })
	}
	in := worte(b)
	return slices.ContainsFunc(worte(a), func(w string) bool { return slices.Contains(in, w) })
}
