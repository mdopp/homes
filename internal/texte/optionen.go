package texte

import "strings"

// optionen are the option words HA's integrations send that Homes says in
// the reader's words (a Deebot's fan speeds and water amounts, owner
// 2026-12-16); any other option stays as HA sends it.
var optionen = map[string]ID{"quiet": OptLeise, "normal": OptNormal, "max": OptStark, "max+": OptMaximal,
	"low": OptWenig, "medium": OptMittel, "high": OptViel, "ultrahigh": OptSehrViel,
	"unprotected": "opt.geht", "nooperationpossible": "opt.gesperrt", "protectedbysequence": "opt.tastenfolge",
	"slightly sensitive": OptWenig, "moderately sensitive": OptMittel, "very sensitive": "opt.sehr",
	"on": "opt.an", "off": "opt.aus", "previous": "opt.vorher", "last_state": "opt.vorher", "restore": "opt.vorher", "alert": "opt.melden"}

// einstNamen are the settings Home Assistant names for a technician, in the family's words (owner 2026-12-28: „Die
// Einstellungen sind anders als selbsterklärend“).
var einstNamen = map[string]ID{"local protection state": "einst.taster", "wiedereinschaltverhalten": "einst.stromausfall",
	"overheat alert": "einst.hitze", "overheat alert action": "einst.hitze-tun", "wake word sensitivity": "einst.hoert", "wake sound": "einst.ton", "mute": "einst.mikrofon"}

// EinstName is a setting's name in sp's words; HA's own where there is no better one.
func EinstName(sp Sprache, name string) string {
	if id, ok := einstNamen[strings.ToLower(name)]; ok {
		return sp.T(id)
	}
	return name
}

// Option is one of a setting's options in sp's words.
func Option(sp Sprache, o string) string {
	if id, ok := optionen[strings.ToLower(o)]; ok {
		return sp.T(id)
	}
	return o
}
