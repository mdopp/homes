package napi

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/laib"
)

// The Skills area's words: what Laib says of a skill, in sentences a person
// who drops by understands. Laib's own words win where it sends them
// (kind, hand, body, trigger_text, last_run, next_run); before it does, the
// fields of today are said here.

// skillFuer is s in the app's words.
func skillFuer(s laib.Skill, now time.Time, loc *time.Location) skillAntwort {
	art := s.Kind
	if art != "grundsatz" && art != "wissen" {
		art = "pflicht" // before laib says kind, every skill it lists is the Operator's
	}
	quelle := map[string]string{"box": "box", "state": "box"}[s.Source]
	hand := s.Hand
	if hand == "" && art == "pflicht" {
		hand = "ops" // laib ADR 0039 §3: until the binding exists every Pflicht runs under ops
	}
	out := skillAntwort{
		Name: s.Name, Titel: brett.SkillTitel(s.Name), Beschreibung: strings.TrimSpace(s.Description),
		Art: art, Quelle: cmp.Or(quelle, "laib"), Hand: hand, Ausloeser: skillWann(s),
		Werkzeuge: append([]string{}, s.Tools...), Text: strings.TrimSpace(cmp.Or(s.Body, s.Prompt)),
		Status: cmp.Or(map[string]string{"paused": "ruht", "refused": "verweigert"}[s.Status], "aktiv"),
	}
	kopf := []string{map[string]string{"pflicht": "Pflicht", "grundsatz": "Grundsatz", "wissen": "Wissen"}[art]}
	if art == "pflicht" {
		kopf = append(kopf, out.Ausloeser)
	}
	switch {
	case hand != "":
		kopf = append(kopf, "Hand: "+hand)
	case out.Quelle == "laib":
		kopf = append(kopf, "Werkstatt")
	}
	if out.Quelle == "box" {
		kopf = append(kopf, "eigener Skill der Box")
	}
	if out.Status != "aktiv" {
		kopf = append(kopf, out.Status)
	}
	out.Kopf = strings.Join(kopf, " · ")
	if l := s.LastRun; l != nil {
		if at, err := time.Parse(time.RFC3339, l.At); err == nil {
			out.Zuletzt = "Zuletzt " + wann(at, now, loc)
			if r := strings.TrimSpace(l.Result); r != "" {
				out.Zuletzt += ": " + r
			}
		}
	}
	if at, err := time.Parse(time.RFC3339, s.NextRun); err == nil {
		out.Naechstes = "Nächstes Mal " + wann(at, now, loc)
	}
	return out
}

var wochentage = []string{"sonntags", "montags", "dienstags", "mittwochs", "donnerstags", "freitags", "samstags"}

// skillWann is when the skill runs, lower case: Laib's trigger_text, or its trigger said.
func skillWann(s laib.Skill) string {
	if t := strings.TrimSpace(s.TriggerText); t != "" {
		return t
	}
	t := s.Trigger
	platz := func(v string) (string, bool) {
		w, ok := map[string]string{"${REPORT_AT}": "zum Morgenbericht", "${TICK}": "bei jedem Durchgang"}[v]
		return w, ok
	}
	switch {
	case t.Pflicht != "":
		return cronWorte(t.Pflicht)
	case t.Weekly != "":
		tag, uhr, _ := strings.Cut(t.Weekly, " ")
		if i := slices.Index([]string{"So", "Mo", "Di", "Mi", "Do", "Fr", "Sa"}, tag); i >= 0 {
			return wochentage[i] + " " + uhr
		}
		return "wöchentlich " + t.Weekly
	case t.Daily != "":
		if w, ok := platz(t.Daily); ok {
			return w
		}
		return "täglich " + t.Daily
	case t.Every != "":
		if w, ok := platz(t.Every); ok {
			return w
		}
		if d, err := time.ParseDuration(t.Every); err == nil && d >= time.Minute {
			return "alle " + strconv.Itoa(int(d/time.Minute)) + " Minuten"
		}
		return "alle " + t.Every
	case t.Event == "red":
		return "wenn etwas rot wird"
	case t.Event != "":
		return "wenn „" + t.Event + "“ geschieht"
	}
	return "wenn die Beschreibung zur Aufgabe passt"
}

// cronWorte says a Pflicht's metadata.trigger (laib ADR 0039 §2): the
// common cron lines in words, any other as it is.
func cronWorte(c string) string {
	c = strings.TrimSpace(c)
	switch {
	case c == "takt":
		return "bei jedem Durchgang"
	case c == "ereignis: rot":
		return "wenn etwas rot wird"
	case strings.HasPrefix(c, "ereignis:"):
		return "wenn „" + strings.TrimSpace(strings.TrimPrefix(c, "ereignis:")) + "“ geschieht"
	}
	f := strings.Fields(c)
	if len(f) != 5 || f[2] != "*" || f[3] != "*" {
		return "nach dem Zeitplan „" + c + "“"
	}
	if n, ok := strings.CutPrefix(f[0], "*/"); ok && f[1] == "*" && f[4] == "*" {
		return "alle " + n + " Minuten"
	}
	m, errM := strconv.Atoi(f[0])
	h, errH := strconv.Atoi(f[1])
	if errM != nil || errH != nil || m > 59 || h > 23 {
		return "nach dem Zeitplan „" + c + "“"
	}
	uhr := fmt.Sprintf("%02d:%02d", h, m)
	switch d, err := strconv.Atoi(f[4]); {
	case f[4] == "*":
		return "täglich " + uhr
	case f[4] == "1-5":
		return "werktags " + uhr
	case err == nil && d >= 0 && d <= 7:
		return wochentage[d%7] + " " + uhr
	}
	return "nach dem Zeitplan „" + c + "“"
}

// wann is a time near now: „heute 05:30“, „gestern 05:30“, „morgen 10:00“, else „Samstag, 5.12., 10:00“.
func wann(t, now time.Time, loc *time.Location) string {
	t, now = t.In(loc), now.In(loc)
	tag := func(x time.Time) time.Time { y, m, d := x.Date(); return time.Date(y, m, d, 0, 0, 0, 0, loc) }
	uhr := t.Format("15:04")
	switch tag(t).Sub(tag(now)).Round(time.Hour) / (24 * time.Hour) {
	case 0:
		return "heute " + uhr
	case -1:
		return "gestern " + uhr
	case 1:
		return "morgen " + uhr
	}
	name := []string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}[t.Weekday()]
	return fmt.Sprintf("%s, %d.%d., %s", name, t.Day(), int(t.Month()), uhr)
}

// maxSkillText is how much of a skill's text a card carries; the board takes 20,000 characters.
const maxSkillText = 12000

// skillBlock is the skill as it is now, for the worker.
func skillBlock(sk skillAntwort) string {
	text := sk.Text
	if r := []rune(text); len(r) > maxSkillText {
		text = string(r[:maxSkillText]) + "\n\n… (gekürzt)"
	}
	werkzeuge := strings.Join(sk.Werkzeuge, ", ")
	if werkzeuge == "" {
		werkzeuge = "keine eigenen (die des Arbeiters)"
	}
	return "## Der Skill, wie er jetzt ist\n\n" +
		"- Name: " + sk.Name + "\n- " + sk.Kopf + "\n- Quelle: " + map[string]string{"laib": "kommt mit Laib", "box": "eigener Skill der Box"}[sk.Quelle] +
		"\n- Beschreibung: " + sk.Beschreibung + "\n- Wann: " + sk.Ausloeser + "\n- Werkzeuge: " + werkzeuge + "\n\n" + text
}

// fuehrung asks for the guide skill fuehre-mich, or says its way where the box has it not yet.
func fuehrung(list []laib.Skill) string {
	if slices.ContainsFunc(list, func(s laib.Skill) bool { return s.Name == fuehreMich }) {
		return "Führe den Besitzer mit dem Skill " + fuehreMich + ": eine Frage nach der anderen."
	}
	return "Führe den Besitzer Schritt für Schritt: eine Frage nach der anderen, jede mit zwei oder drei Antworten zur Wahl, " +
		"in einfachen Worten, die auch jemand versteht, der nur vorbeischaut (der Skill " + fuehreMich + " ist auf dieser Box noch nicht da)."
}

const keinSelbst = "Du änderst nichts selbst: geändert wird erst, wenn der Besitzer dem Vorschlag in Laibs Inbox zustimmt."

// bearbeitenAuftrag is the worker's part of „Skill bearbeiten: X“.
func bearbeitenAuftrag(sk skillAntwort, probe, probeText string, list []laib.Skill) string {
	ziel := "die geänderte Datei skills/" + sk.Name + "/SKILL.md"
	switch {
	case sk.Art != "pflicht" && sk.Quelle == "laib":
		ziel = "ein Wunsch an Laib (laib wish) mit Vorher und Nachher: dieser Grundsatz kommt mit Laib und wird dort geändert"
	case sk.Quelle == "laib":
		ziel += " als eigener Skill der Box; er ersetzt den mitgelieferten (laib ADR 0039 §7)"
	}
	b := "Der Besitzer will den Skill „" + sk.Titel + "“ ändern. " + fuehrung(list) + "\n" +
		"Zeig jede Änderung als Vorher und Nachher. Am Ende steht genau ein Vorschlag: " + ziel + ". " + keinSelbst + "\n"
	if probe != "" {
		b += "\n## Aus der Probe\n\nAnlass ist die Probe auf der Karte " + probe + " („Probe: " + sk.Titel + "“). " +
			"Schlag vor, was davon in den Skill gehört: wo sein Text unklar war oder zu einem falschen Ergebnis geführt hätte.\n"
		if probeText != "" {
			b += "\nWas die Probe ergab:\n\n" + probeText + "\n"
		}
	}
	return b + "\n" + skillBlock(sk)
}

// probeAuftrag is the worker's part of „Probe: X“.
func probeAuftrag(sk skillAntwort) string {
	return "Das ist eine Probe: spiel den Skill „" + sk.Titel + "“ so durch, als liefe er jetzt, mit dem, was du lesen kannst. " +
		"Lies, so viel du brauchst; ändere nichts und lege keinen Vorschlag an. Was der Skill vorschlagen würde, schreibst du hier auf die Karte und markierst es mit „(Probe)“.\n" +
		"Sag am Ende in einfachen Sätzen, was der Skill getan hätte und wo sein Text unklar war oder zu einem falschen Ergebnis geführt hätte. " +
		"Was davon in den Skill gehört, entscheidet der Besitzer danach auf einer eigenen Karte.\n\n" + skillBlock(sk)
}

// neuAuftrag is the worker's part of „Neuer Skill“.
func neuAuftrag(list []laib.Skill) string {
	var namen []string
	for _, s := range list {
		namen = append(namen, s.Name)
	}
	return "Der Besitzer will einen neuen Skill für die Box. " + fuehrung(list) + "\n" +
		"Kläre mit ihm: was der Skill tun soll und woran man merkt, dass er es gut gemacht hat; wann er läuft (zu einer Zeit, bei einem Ereignis, " +
		"oder nur, wenn eine Aufgabe zu seiner Beschreibung passt); welche Werkzeuge er braucht; und unter welcher Hand er läuft — aus den Händen, " +
		"die es auf der Box gibt (policy.yml). Eine Hand über propose braucht sein ausdrückliches Ja; destroy bekommt kein Skill.\n" +
		"Am Ende steht genau ein Vorschlag: der Ordner skills/<name>/ mit seiner SKILL.md (name, description, metadata.trigger, allowed-tools und der Text) " +
		"und die Bindung an die Hand in policy.yml (laib ADR 0039 §7). " + keinSelbst + "\n\n" +
		"Diese Skills gibt es schon: " + strings.Join(namen, ", ") + "."
}
