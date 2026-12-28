package pages

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/paperless"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/stapel"
	"github.com/mdopp/homes/internal/texte"
)

// ScannenPath is the scanner's page and where its buttons post (haus#76).
const ScannenPath = "/scannen"

// What Scannen says (haus#76, laib#568): the scan service's state in the
// family's words, never its error.
const (
	saysScanOld      = "Scannen geht auf dieser Box noch nicht: Laib kann es hier noch nicht."
	saysScanOldAd    = "Für Admins: Homes braucht Laib ab v0.20.0 und in policy.yml beim homes-Hand das Verb scan."
	saysScanKeiner   = "Hier ist noch kein Scanner eingerichtet. Ein Admin kann das auf dieser Seite tun."
	saysScanSilent   = "Der Scanner antwortet gerade nicht."
	saysScanNotDone  = "Das hat nicht geklappt: Der Scanner antwortet gerade nicht."
	saysScanUnset    = "Scannen ist auf dieser Box noch nicht eingerichtet. „Scannen einrichten“ legt einen Vorschlag in die Inbox; die Box richtet den Dienst ein, sobald du ihn freigibst."
	saysSetupHow     = "Ein Scanner am Server (USB) oder im Netz scannt Stapel direkt von hier. „Suchen“ findet ihn; sonst den Gerätenamen von Hand."
	saysFolderSetup  = "Ein Scanner, der in einen Netzwerkordner scannt, wird in seinem eigenen Menü eingerichtet:"
	saysNoStacks     = "Noch kein Stapel. Was gescannt ist, steht hier mit seinen Dokumenten."
	saysScanBusy     = "„Stapel scannen“ kommt wieder, sobald dieser Stapel in Paperless liegt."
	saysScanScanning = "„Stapel scannen“ kommt wieder, sobald der Scanner mit diesem Stapel durch ist; getrennt wird danach im Hintergrund."
	saysStackHow     = "Eine Datei ist ein Stapel; die Box trennt die Dokumente selbst, entfernt leere Seiten und legt alles in Paperless ab."
	saysAsked        = "Im Heimnetz wurden %d Geräte direkt gefragt."
	saysNotFound     = "Kein Scanner gefunden. Ist er an, am Server eingesteckt oder im selben Netz? Sonst unten den Gerätenamen von Hand eintragen, etwa epson2:net:192.168.178.87 für einen Scanner im Netz."
	saysOrderLate    = "Laib hat den Auftrag angenommen, aber nach %s kein Ergebnis gemeldet. Noch einmal versuchen; sonst weiß laib diag mehr."
	saysStackRefused = "Die Box hat den Stapel nicht angenommen; den Grund schickt sie dir als Nachricht."
	saysStackOthers  = "Am Scanner wartet ein Stapel, den jemand nur für sich begonnen hat: Weiter, Abschließen oder Verwerfen kann nur diese Person."
	saysStackLate    = "Der Scanner hat nach 30 Sekunden nicht angefangen. Liegt der Stapel im Einzug und ist der Scanner an? Konnte die Box den Stapel nicht annehmen, schickt sie dir den Grund als Nachricht. Dann noch einmal „Stapel scannen“."
	maxStacks        = 5
)

// scanDoes is what the page may order: a new stack, and after a jam on,
// finish with what is there, or drop it; an admin also sets the scanner up
// (haus#77, laib#571): search, check, a probe sheet. redo is the CLI's.
var scanDoes = map[string]bool{"start": true, "weiter": true, "abschliessen": true, "verwerfen": true}
var scanSetup = map[string]bool{"suchen": true, "pruefen": true, "probe": true}

// scanWaits is how long the page waits for a setup order's result before
// it says none came (haus#80): Laib only takes the order, the service
// writes the result into its status file.
// A stack order (haus#195) waits for the stack's own state: the scan
// writes scannt once the scanner has started, a second or two later.
var scanWaits = map[string]time.Duration{"suchen": time.Minute, "pruefen": 30 * time.Second, "probe": 2 * time.Minute,
	"start": 30 * time.Second, "weiter": 30 * time.Second}

// scanRuns is what the page says while a setup order runs, and what its
// button says the moment it is pressed.
var scanRuns = map[string]string{"suchen": "Sucht nach Scannern …", "pruefen": "Prüft den Scanner …", "probe": "Liest eine Probeseite …",
	"start": "Startet …", "weiter": "Scannt weiter …"}

// stackOrder is an order the page follows until the stack's own state is
// written (haus#195): the scan writes nothing before the scanner runs.
var stackOrder = map[string]bool{"start": true, "weiter": true}

// scanGeraet is a SANE device as laib#571 takes it (scanimage -L's name,
// nothing that could break the unit's line).
var scanGeraet = regexp.MustCompile(`^[a-z0-9_]+:[^"'\\\n\r%$]{1,120}$`)

// what the page says after „Einrichten“: a fixed sentence per outcome, so
// no device lands in the URL (adresse's way)
var scanSaid = map[string]string{
	"vorgeschlagen":  "Vorgeschlagen. Der Vorschlag liegt in Laibs Eingang, der Owner gibt ihn dort frei; dann richtet Laib den Scanner ein und prüft ihn von selbst.",
	"geraet":         "Diesen Gerätenamen nimmt Laib so nicht: etwa epson2:net:192.168.178.87, ohne Anführungszeichen, % und $.",
	"nicht-moeglich": "Das ging gerade nicht. Später noch einmal versuchen; sonst weiß laib diag mehr.",
}

// scanPerson is a name the scan service takes for its closing message
// (laib#568: box.yml people, lower case); another Remote-User gets the
// box's default.
var scanPerson = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

// Scannen is where the buttons post: one order to Laib (laib scan), then
// back to Dokumente (303, a reload sends nothing again). Only a person,
// only from Homes' own page; the closing message is for them. Homes orders
// a scan, it decides nothing about the box (haus#1).
func Scannen(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.Laib == nil {
			Elsewhere(cfg)(w, r)
			return
		}
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			writeScannen(w, r, cfg, http.StatusOK, "")
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "GET, HEAD, POST")
			http.Error(w, "Nur Anzeigen und die Knöpfe.", http.StatusMethodNotAllowed)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Das Formular ist nicht lesbar.", http.StatusBadRequest)
			return
		}
		do := r.PostForm.Get("tun")
		if do == "einrichten" {
			if adminOnly(w, r) {
				scanEinrichten(w, r, cfg)
			}
			return
		}
		if scanSetup[do] && !isAdmin(r) {
			http.Error(w, "Den Scanner richtet ein Admin ein.", http.StatusForbidden)
			return
		}
		if !scanDoes[do] && !scanSetup[do] {
			http.Error(w, "Das lässt sich hier nicht tun.", http.StatusBadRequest)
			return
		}
		cfg.Usage.Count("scannen." + do) // what was pressed, never by whom (haus#50)
		person := r.Header.Get("Remote-User")
		if !scanPerson.MatchString(person) {
			person = ""
		}
		fuer := ""
		if do == "start" && r.PostForm.Get("fuer") == "mich" && person != "" {
			fuer = person // only for them; the household's is the default and not sent
		}
		if code, say := passOn(r, cfg, do, person, fuer); say != "" {
			writeScannen(w, r, cfg, code, say)
			return
		}
		to := ScannenPath
		if stackOrder[do] { // the page shows Startet … until the scan writes the stack's state (haus#195)
			now, _ := cfg.clock()
			to += "?tut=" + do + "&seit=" + strconv.FormatInt(now.Unix(), 10)
		} else if scanSetup[do] { // the page waits for the result there (haus#80)
			now, _ := cfg.clock()
			to += "?tut=" + do + "&seit=" + strconv.FormatInt(now.Unix(), 10) + "#scanner"
		}
		http.Redirect(w, r, to, http.StatusSeeOther)
	}
}

// writeScannen is the scanner's page: its state and buttons, the last
// stacks, and for an admin its setup. Putting a document in, and finding
// one, is the app's (InDerApp).
func writeScannen(w http.ResponseWriter, r *http.Request, cfg StartConfig, code int, problem string) {
	scan := readScan(r, cfg)
	b := familyHead(r, cfg, "Scannen")
	if scan.moving() {
		b.WriteString(refreshEvery(scan.refresh())) // the scan moves on by itself; the page follows in place
	}
	b.WriteString(dokStyle + scanStyle + gekoppeltStyle + "<h1>Scannen</h1>" + gesagt("", problem) + scanSection(r, cfg, scan))
	writePage(w, code, b)
}

// passOn passes the order on, with the status and the sentence when it did not. A stack waiting for
// the rest is anyone's when it is the household's, its starter's alone when it is „nur für mich“, as
// its documents are, an admin's neither (the 2026-12-04 audit, laib#1368).
func passOn(r *http.Request, cfg StartConfig, do, person, fuer string) (int, string) {
	if do != "start" && scanDoes[do] {
		st, err := cfg.Laib.ScanStatus(r.Context())
		switch {
		case err != nil:
			protokoll.Printf("homes: scannen: whose stack waits: %v", err)
			return http.StatusBadGateway, saysScanNotDone
		case notYours(r, st):
			return http.StatusForbidden, saysStackOthers
		}
	}
	if do == "start" && r.PostForm.Get("wie") == "eins" && cfg.Stapel != nil && person != "" {
		// one document of the whole stack: Dokumente itself, Laib's order knows no such word
		w := stapel.Wunsch{Aktion: stapel.Start, Person: person, Wie: "eins", Titel: oneLine(r.PostForm.Get("titel"))}
		if fuer != "" {
			w.Fuer = "person"
		}
		if _, err := cfg.Stapel.Frage(r.Context(), w); err != nil {
			protokoll.Printf("homes: scannen: start, ein Dokument: %v", err)
			return http.StatusBadGateway, saysScanNotDone
		}
		return 0, ""
	}
	if _, err := cfg.Laib.ScanOrder(r.Context(), do, person, fuer); err != nil {
		protokoll.Printf("homes: scannen: %s: %v", do, err)
		return http.StatusBadGateway, saysScanNotDone
	}
	return 0, ""
}

// notYours is a stack waiting „nur für“ another than the viewer.
func notYours(r *http.Request, st laib.Scan) bool {
	return st.Fuer == "person" && !stackMine(r, laib.Stack{Fuer: st.Fuer, Person: st.Person})
}

// scanEinrichten proposes the scanner (laib#571), or without the service
// the service: one proposal, which Laib's dial and the owner decide; back
// to the page with a fixed sentence and the way to the inbox.
func scanEinrichten(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	say := func(key, nr string) {
		to := ScannenPath + "?gesagt=" + key
		if nr != "" {
			to += "&vorschlag=" + nr
		}
		http.Redirect(w, r, to+"#scanner", http.StatusSeeOther)
	}
	geraet := strings.TrimSpace(r.PostForm.Get("geraet"))
	if geraet != "" && !scanGeraet.MatchString(geraet) {
		say("geraet", "")
		return
	}
	p, err := cfg.Laib.ScanEinrichten(r.Context(), geraet)
	if err != nil {
		protokoll.Printf("homes: scannen: einrichten by %s: %v", r.Header.Get("Remote-User"), err)
		say("nicht-moeglich", "")
		return
	}
	protokoll.Printf("homes: scannen: einrichten by %s: Vorschlag #%d", r.Header.Get("Remote-User"), p.Proposal)
	nr := ""
	if p.Proposal > 0 {
		nr = strconv.Itoa(p.Proposal)
	}
	say("vorgeschlagen", nr)
}

// scanning is what Dokumente knows of the scan service: nothing (no
// Laib), its state, or why not; and the setup order just pressed.
type scanning struct {
	on    bool
	st    laib.Scan
	err   error
	order scanOrder
}

// scanOrder is an order the page follows until its result is in the
// status file or scanWaits has passed: a setup order (haus#80) or a stack's
// start or weiter (haus#195); do is "" for none.
type scanOrder struct {
	do      string
	done    bool
	late    bool
	refused string // the scan's reason for not taking a stack order (mdopp/dokumente#16)
}

// readScan asks Laib for the scan service's state; without a Laib, off.
func readScan(r *http.Request, cfg StartConfig) scanning {
	if cfg.Laib == nil {
		return scanning{}
	}
	s := scanning{on: true}
	fetch(r, func(ctx context.Context) { s.st, s.err = cfg.Laib.ScanStatus(ctx) })
	now, loc := cfg.clock()
	s.order = followOrder(r.URL.Query(), s.st, now, loc)
	return s
}

// followOrder reads ?tut=…&seit=… (the redirect after an order): done
// when the result the order writes is as new as the order, late when it
// is not and scanWaits has passed. A link older than ten minutes is none.
// A stack order is done once the scan writes a state of the stack after
// it — running, waiting for the rest, or failed with its reason; a fertig
// or bereit from before is the last stack's (haus#195). With the scan
// queue (mdopp/dokumente#14) the worker writes while the scanner rests, so
// a start is taken once a stack newer than the order is anywhere — at the
// scanner, in the queue, at the worker or already ended — and a weiter once
// the scanner no longer waits for the rest.
func followOrder(q url.Values, st laib.Scan, now time.Time, loc *time.Location) scanOrder {
	do := q.Get("tut")
	sec, err := strconv.ParseInt(q.Get("seit"), 10, 64)
	if !scanSetup[do] && !stackOrder[do] || err != nil {
		return scanOrder{}
	}
	since := time.Unix(sec, 0)
	if age := now.Sub(since); age < -time.Minute || age > 10*time.Minute {
		return scanOrder{}
	}
	newer := func(at string) bool {
		t, err := time.Parse(time.RFC3339, at)
		return err == nil && !t.Before(since)
	}
	o := scanOrder{do: do}
	switch do {
	case "suchen":
		o.done = st.Suche.Zustand != "läuft" && newer(st.Suche.At)
	case "start", "weiter":
		switch {
		case st.Einzug == "": // a Dokumente before the queue
			o.done = newer(st.At) && (busy(st.Zustand) || st.Zustand == "wartet-auf-rest" || st.Zustand == "fehler")
		case do == "start":
			o.done = newStack(st, since, loc)
		default:
			o.done = newer(st.At) && st.Einzug != "wartet-auf-rest"
		}
		// the scan says it read the order (mdopp/dokumente#16): refused with its reason, or taken
		if a := st.Auftrag; a.Aktion == do && newer(a.At) {
			if !a.Angenommen {
				o.done, o.refused = true, oneLine(a.Grund)
				if o.refused == "" {
					o.refused = saysStackRefused
				}
			}
		}
	default:
		o.done = newer(st.Pruefung.At)
	}
	o.late = !o.done && now.Sub(since) > scanWaits[do]
	return o
}

// stackLayout is a stack's id as Dokumente names it: when it began, in the
// box's local time (2026-10-29T17-07-46).
const stackLayout = "2006-01-02T15-04-05"

// stackTime is when a stack began, from its id; false for an id that is no time.
func stackTime(id string, loc *time.Location) (time.Time, bool) {
	t, err := time.ParseInLocation(stackLayout, id, loc)
	return t, err == nil
}

// newStack is a stack begun at since or later anywhere in the status: at
// the scanner, at the worker, in the queue, or ended.
func newStack(st laib.Scan, since time.Time, loc *time.Location) bool {
	ids := []string{}
	if st.Einzug != "frei" {
		ids = append(ids, st.Stapel)
	}
	if st.Trennt != nil {
		ids = append(ids, st.Trennt.Stapel)
	}
	for _, w := range st.Warten {
		ids = append(ids, w.Stapel)
	}
	for _, l := range st.Letzte {
		ids = append(ids, l.Stapel)
	}
	for _, id := range ids {
		if t, ok := stackTime(id, loc); ok && !t.Before(since) {
			return true
		}
	}
	return false
}

// waitWords is scanWaits in the page's words.
func waitWords(d time.Duration) string {
	switch {
	case d == time.Minute:
		return "einer Minute"
	case d%time.Minute == 0:
		return strconv.Itoa(int(d/time.Minute)) + " Minuten"
	}
	return strconv.Itoa(int(d/time.Second)) + " Sekunden"
}

// waiting is an order whose result has not come yet.
func (o scanOrder) waiting() bool { return o.do != "" && !o.done && !o.late }

// stackWaits is a stack's start or weiter not yet taken up by the scan.
func (o scanOrder) stackWaits() bool { return o.waiting() && stackOrder[o.do] }

// setup is the order if it is a setup order, else none.
func (o scanOrder) setup() scanOrder {
	if scanSetup[o.do] {
		return o
	}
	return scanOrder{}
}

// moving is a state that changes by itself: a stack in work, a search,
// a setup order whose result is still to come.
func (s scanning) moving() bool {
	return s.on && s.err == nil && (busy(s.st.Zustand) || s.st.Suche.Zustand == "läuft" || s.order.waiting())
}

// refresh is how soon the page looks again: soon while an admin waits for
// an order's result, calmer for a stack.
func (s scanning) refresh() int {
	if s.order.waiting() {
		return 2
	}
	return 5
}

// busy is a state that moves on by itself, without anyone's button.
func busy(zustand string) bool {
	return zustand == "scannt" || zustand == "trennt" || zustand == "legt-ab"
}

// scanState is the state in the family's words: a line and its detail.
func scanState(st laib.Scan) (string, string) {
	if st.Einzug == "frei" && busy(st.Zustand) { // the scanner rests while the worker splits (mdopp/dokumente#14)
		return "Bereit", "Der Scanner ist frei für den nächsten Stapel."
	}
	switch st.Zustand {
	case "bereit":
		return "Bereit", "Den Stapel in den Einzug legen."
	case "scannt":
		if st.Seite > 0 {
			return "Scannt", "Seite " + strconv.Itoa(st.Seite)
		}
		return "Scannt", ""
	case "wartet-auf-rest":
		if st.Blatt > 0 {
			n := strconv.Itoa(st.Blatt)
			return "Nach Blatt " + n + " abgebrochen", "Den Rest ab Blatt " + n + " einlegen, dann „Weiter“."
		}
		return "Abgebrochen", "Den Rest einlegen, dann „Weiter“."
	case "trennt":
		if n := pagesOf(st.Detail); n > 0 {
			return "Trennt die Dokumente", "Das Hausmodell liest " + strconv.Itoa(n) + " Seiten; das dauert ein paar Minuten."
		}
		return "Trennt die Dokumente", "Das Hausmodell liest die Seiten."
	case "legt-ab":
		return "Legt die Dokumente ab", ""
	case "fertig":
		return "Fertig", "Bereit für den nächsten Stapel."
	case "fehler":
		return "Der letzte Stapel ging schief", oneLine(st.Detail)
	}
	return oneLine(st.Detail), ""
}

// scanSection is the scanner's page (haus#76): the state,
// „Stapel scannen“ with a scanner and nothing running, after a jam
// Weiter, Abschließen and Verwerfen; the inbox folder; the last stacks,
// each document leading to Paperless where it opens. A box without the
// service says so and an admin sets it up; a Laib that cannot yet tells an admin.
func scanSection(r *http.Request, cfg StartConfig, s scanning) string {
	if !s.on {
		return ""
	}
	if (errors.Is(s.err, laib.ErrNoScan) || errors.Is(s.err, laib.ErrNoTool)) && !isAdmin(r) {
		return `<p>` + html.EscapeString(saysScanKeiner) + `</p>`
	}
	if errors.Is(s.err, laib.ErrNoScan) {
		return `<section class="weg scannen" id=scanner>` + scanSaying(r, cfg) + `<p class=k>` + html.EscapeString(saysScanUnset) + `</p>` +
			`<div class=knoepfe>` + scanButton("Scannen einrichten", "einrichten") + `</div>` + byHand("Mit diesem Scanner einrichten") + `</section>`
	}
	if errors.Is(s.err, laib.ErrNoTool) {
		return `<section class=weg><p class=k>` + html.EscapeString(saysScanOld+" "+saysScanOldAd) + `</p></section>`
	}
	var b strings.Builder
	b.WriteString(`<section class="weg scannen" id=scannen aria-live=polite>`)
	if s.err != nil {
		protokoll.Printf("homes: dokumente page: scan: %v", s.err)
		b.WriteString(`<p>` + html.EscapeString(saysScanSilent) + `</p></section>`)
		return b.String()
	}
	st := s.st
	if s.order.stackWaits() { // the button was pressed, the scan has not written yet: no second order (haus#195)
		b.WriteString(`<p class="zustand arbeitet" role=status>` + html.EscapeString(scanRuns[s.order.do]) + `</p>`)
	} else {
		text, detail := scanState(st)
		b.WriteString(`<p class=zustand><b>` + html.EscapeString(text) + `</b>`)
		if detail != "" {
			b.WriteString(` <span class=k>` + html.EscapeString(detail) + `</span>`)
		}
		b.WriteString(`</p>`)
	}
	if s.order.refused != "" { // where „Startet …“ was, at once (mdopp/dokumente#16)
		b.WriteString(`<div class=achtung role=alert><p>` + html.EscapeString(s.order.refused) + `</p></div>`)
	}
	if s.order.late && stackOrder[s.order.do] {
		b.WriteString(`<div class=achtung role=alert><p>` + html.EscapeString(saysStackLate) + `</p></div>`)
	}
	order := scanButton
	switch {
	case s.order.stackWaits():
	case (st.Zustand == "wartet-auf-rest" || st.Einzug == "wartet-auf-rest") && notYours(r, st):
		b.WriteString(`<p class=k>` + html.EscapeString(saysStackOthers) + `</p>`)
	case st.Zustand == "wartet-auf-rest" || st.Einzug == "wartet-auf-rest":
		b.WriteString(`<div class=knoepfe>` + order("Weiter", "weiter") + order("Abschließen", "abschliessen") + order("Verwerfen", "verwerfen") + `</div>`)
	case st.Scanner && st.Einzug == "frei": // the scanner is free while earlier stacks are split (mdopp/dokumente#14)
		b.WriteString(scanStart(r, cfg.Stapel != nil && slices.Contains(st.Kann, "wie")))
	case st.Scanner && st.Einzug == "" && (st.Zustand == "bereit" || st.Zustand == "fertig" || st.Zustand == "fehler"):
		b.WriteString(scanStart(r, false))
	case st.Scanner && st.Einzug == "scannt":
		b.WriteString(`<p class=k>` + html.EscapeString(saysScanScanning) + `</p>`)
	case st.Scanner && busy(st.Zustand): // owner 2026-10-27: where is the button? say when it comes back
		b.WriteString(`<p class=k>` + html.EscapeString(saysScanBusy) + `</p>`)
	}
	b.WriteString(scanQueue(cfg, st))
	eingang := st.Eingang
	if eingang == "" {
		eingang = "scan-eingang"
	}
	where := `\Gemeinsam\` + eingang + ` auf dem Netzlaufwerk`
	if cfg.SambaHost != "" {
		where = `\\` + cfg.SambaHost + `\Gemeinsam\` + eingang
	}
	b.WriteString(`<p class=k>Oder den Scanner in den Ordner <span class=adresse>` + html.EscapeString(where) + `</span> scannen lassen (nur zu Hause im WLAN). ` + html.EscapeString(saysStackHow) + `</p>`)
	b.WriteString(separators())
	b.WriteString(stacks(r, cfg, st.Letzte))
	b.WriteString(auswertung(r, cfg, st.Auswertung))
	if isAdmin(r) {
		b.WriteString(scannerSetup(r, cfg, st, s.order))
	}
	b.WriteString(`</section>`)
	return b.String()
}

// scanQueue is what the worker does behind the scanner (mdopp/dokumente#14),
// in the family's words: the stack being split or filed, with its page,
// and how many wait after it. Nothing while no stack is in work.
func scanQueue(cfg StartConfig, st laib.Scan) string {
	now, loc := cfg.clock()
	var b strings.Builder
	rest := st.Warten
	if a := st.Trennt; a != nil && a.Stapel != "" {
		say := "Wird getrennt: " + stackName(a.Stapel, now, loc)
		switch {
		case a.Schritt == "legt-ab":
			say = "Wird abgelegt: " + stackName(a.Stapel, now, loc)
		case a.Seite > 0 && a.Seiten > 0:
			say += ", Seite " + strconv.Itoa(a.Seite) + " von " + strconv.Itoa(a.Seiten)
		case strings.HasPrefix(a.Detail, "wartet auf das Modell"):
			say += ", wartet auf das Hausmodell"
		}
		b.WriteString(`<p class="arbeitet reihe">` + html.EscapeString(say) + stackWho(a.Person, a.Fuer) + `</p>`)
	} else if len(rest) > 0 { // in the queue, the worker not at it yet
		b.WriteString(`<p class="arbeitet reihe">` + html.EscapeString("Wird gleich getrennt: "+stackName(rest[0].Stapel, now, loc)) + stackWho(rest[0].Person, rest[0].Fuer) + `</p>`)
		rest = rest[1:]
	}
	if len(rest) > 0 {
		b.WriteString(`<p class="k reihe">` + html.EscapeString("Danach: "+strconv.Itoa(len(rest))+" Stapel") + `</p>`)
	}
	return b.String()
}

// stackName is a stack by when it began: „Stapel von 17:07“ today, with
// its day before; „ein Stapel“ for an id that is no time.
func stackName(id string, now time.Time, loc *time.Location) string {
	t, ok := stackTime(id, loc)
	if !ok {
		return "ein Stapel"
	}
	if y, m, d := now.In(loc).Date(); t.Year() == y && t.Month() == m && t.Day() == d {
		return "Stapel von " + t.Format("15:04")
	}
	return "Stapel vom " + dayWords(t, loc) + ", " + t.Format("15:04")
}

// stackWho is who started a stack and whether it is only theirs, as the
// last stacks say it; "" for no one.
func stackWho(person, fuer string) string {
	switch {
	case person == "":
		return ""
	case fuer == "person":
		return ` <span class=k>` + html.EscapeString("nur für "+capital(person)) + `</span>`
	}
	return ` <span class=k>` + html.EscapeString(capital(person)) + `</span>`
}

// einzelheiten is the raw error behind a sentence (laib#589), folded away
// under „Einzelheiten“ for an admin; "" for none.
func einzelheiten(raw string) string {
	if raw = oneLine(raw); raw == "" {
		return ""
	}
	return `<details class=k><summary>Einzelheiten</summary><p class=adresse>` + html.EscapeString(raw) + `</p></details>`
}

// scanStart is „Stapel scannen“ with whom the stack is for (owner
// 2026-10-28): the household's by default, or only the person's. The line
// says honestly what „nur für mich“ keeps: admins see every document. With
// wie, whether the stack is several documents or one, asked before instead
// of put right after; the browser keeps the person's last choice.
func scanStart(r *http.Request, wie bool) string {
	person := r.Header.Get("Remote-User")
	if !scanPerson.MatchString(person) { // no person to keep it for
		return `<div class=knoepfe>` + scanButton("Stapel scannen", "start") + `</div>`
	}
	return `<form method=post action=` + ScannenPath + ` class=scan-start><input type=hidden name=tun value=start>` +
		`<fieldset class=tagwahl><legend>Für wen?</legend><label class=tag><input type=radio name=fuer value=haushalt checked> Für den Haushalt</label>` +
		`<label class=tag><input type=radio name=fuer value=mich> Nur für mich</label></fieldset>` +
		`<p class=k>` + html.EscapeString(saysScanFuer) + `</p>` + scanWie(r, person, wie) + `<button data-laeuft="Startet …">Stapel scannen</button></form>`
}

// scanWie is the choice „Mehrere Dokumente“ or „Alles ein Dokument“, the
// second with an optional title; "" where Dokumente does not take it.
func scanWie(r *http.Request, person string, kann bool) string {
	if !kann {
		return ""
	}
	w := func(id texte.ID) string { return html.EscapeString(texte.Von(r).T(id)) }
	return `<fieldset class="tagwahl scan-wie" data-person="` + html.EscapeString(person) + `"><legend>` + w(texte.ScanWie) + `</legend>` +
		`<label class=tag><input type=radio name=wie value=mehrere checked> ` + w(texte.ScanMehrere) + `</label>` +
		`<label class=tag><input type=radio name=wie value=eins> ` + w(texte.ScanEins) + `</label>` +
		`<label class=scan-titel>` + w(texte.ScanTitel) + ` <input type=text name=titel maxlength=120 autocomplete=off></label></fieldset>` + scanWieScript
}

// scanWieScript keeps a person's last choice in their browser, as the
// stacks' folds are; never the title.
const scanWieScript = `<script>(function(){var f=document.querySelector('.scan-wie');if(!f)return;var k='homes.scan.wie.'+f.getAttribute('data-person');
try{if(localStorage.getItem(k)==='eins')f.querySelector('[value=eins]').checked=true}catch(e){}
f.addEventListener('change',function(e){if(e.target.name==='wie')try{localStorage.setItem(k,e.target.value)}catch(x){}})})()</script>`

// saysScanFuer is what „nur für mich“ keeps a document from, and what not.
const saysScanFuer = "„Nur für mich“ sehen die anderen in der Familie nicht. Wer die Box verwaltet (Admin), sieht trotzdem jedes Dokument."

// scanButton is one order's button, a POST to /scannen; homesScript turns
// a setup order's into „Sucht …“ the moment it is pressed.
func scanButton(label, do string) string {
	runs := ""
	if say := scanRuns[do]; say != "" {
		runs = ` data-laeuft="` + html.EscapeString(say) + `"`
	}
	return `<form method=post action=` + ScannenPath + `><input type=hidden name=tun value=` + do + `><button` + runs + `>` + html.EscapeString(label) + `</button></form>`
}

// byHand is the field for a device the search does not find.
func byHand(label string) string {
	return `<form method=post action=` + ScannenPath + ` class=von-hand><input type=hidden name=tun value=einrichten>` +
		`<label for=geraet>Adresse von Hand</label><input id=geraet type=text name=geraet required maxlength=128 autocomplete=off autocapitalize=none spellcheck=false placeholder="epson2:net:192.168.178.87">` +
		`<button>` + html.EscapeString(label) + `</button></form>`
}

// scanSaying is the sentence after „Einrichten“, with the way to the inbox.
func scanSaying(r *http.Request, cfg StartConfig) string {
	q := r.URL.Query()
	key := q.Get("gesagt")
	said := scanSaid[key]
	if said == "" {
		return ""
	}
	if key != "vorgeschlagen" {
		return `<div class=achtung role=alert><p>` + html.EscapeString(said) + `</p></div>`
	}
	if link := inboxLink(cfg.LaibURL, q.Get("vorschlag")); link != "" {
		return `<div class=gut role=status><span class=punkt></span><p>` + html.EscapeString(said) + ` ` + link + `</p></div>`
	}
	return `<div class=gut role=status><span class=punkt></span><p>` + html.EscapeString(said) + `</p></div>`
}

// scannerSetup is „Scanner einrichten“ for admins (haus#77, laib#571): the
// last check — „Scanner antwortet“ or why not — with Erneut prüfen and
// Probeseite; Scanner suchen and what it found, each with Diesen
// einrichten; a device by hand; and for a scanner that scans to a folder
// what goes into its own menu. Open while no scanner is set, a search
// runs, or just after an order.
func scannerSetup(r *http.Request, cfg StartConfig, st laib.Scan, o scanOrder) string {
	starting := o.stackWaits() // a stack about to run: no check or probe in between (haus#195)
	o = o.setup()
	var b strings.Builder
	open := ""
	if !st.Scanner || st.Suche.Zustand == "läuft" || r.URL.Query().Get("gesagt") != "" || o.do != "" {
		open = " open"
	}
	b.WriteString(`<details id=scanner class=einrichten` + open + `><summary>Scanner einrichten</summary>`)
	b.WriteString(scanSaying(r, cfg))
	b.WriteString(`<p class=k>` + html.EscapeString(saysSetupHow) + `</p>`)
	checked := o.done && (o.do == "pruefen" || o.do == "probe")
	if p := st.Pruefung; p.At != "" && !(o.waiting() && o.do != "suchen") {
		say, raw := oneLine(p.Detail), oneLine(p.Einzelheiten)
		if say == "" && p.OK {
			say = "Scanner antwortet"
		}
		role := ""
		if checked { // the answer to the button just pressed
			role = " role=status"
		}
		open := `<div class=gut` + role + `><span class=punkt></span><p>`
		if !p.OK {
			open = `<div class="achtung selbst"` + role + `><p>` // its own dot, in the warning's colour
		}
		b.WriteString(open + html.EscapeString(say))
		if p.Geraet != "" {
			b.WriteString(` <span class="k adresse">` + html.EscapeString(p.Geraet) + `</span>`)
		}
		b.WriteString(`</p>`)
		b.WriteString(einzelheiten(raw))
		b.WriteString(`</div>`)
	}
	switch {
	case o.waiting():
		b.WriteString(`<p class=arbeitet role=status>` + html.EscapeString(scanRuns[o.do]) + `</p>`)
	case o.late:
		b.WriteString(`<div class=achtung role=alert><p>` + html.EscapeString(fmt.Sprintf(saysOrderLate, waitWords(scanWaits[o.do]))) + `</p></div>`)
	}
	free := !busy(st.Zustand) && st.Zustand != "wartet-auf-rest" && !starting
	b.WriteString(`<div class=knoepfe>`)
	if st.Scanner && free && !o.waiting() {
		b.WriteString(scanButton("Erneut prüfen", "pruefen") + scanButton("Probeseite", "probe"))
	}
	if st.Suche.Zustand != "läuft" && !o.waiting() {
		b.WriteString(scanButton("Scanner suchen", "suchen"))
	}
	b.WriteString(`</div>`)
	searched := o.done && o.do == "suchen"
	nothing := false
	switch su := st.Suche; su.Zustand {
	case "läuft":
		if o.do != "suchen" {
			b.WriteString(`<p class=arbeitet role=status>` + html.EscapeString(scanRuns["suchen"]) + `</p>`)
		}
	case "fertig", "fehler":
		if o.waiting() && o.do == "suchen" {
			break // the last search's result is not this one's
		}
		if len(su.Funde) == 0 {
			nothing = true
			role := ""
			if searched {
				role = " role=alert"
			}
			say := saysNotFound
			if su.Zustand == "fehler" && oneLine(su.Detail) != "" { // fertig's detail says what saysNotFound says
				say = oneLine(su.Detail)
			}
			b.WriteString(`<div class="achtung selbst"` + role + `><p>` + html.EscapeString(say) + `</p>`)
			if su.Gefragt > 0 {
				b.WriteString(`<p>` + html.EscapeString(fmt.Sprintf(saysAsked, su.Gefragt)) + `</p>`)
			}
			b.WriteString(einzelheiten(su.Einzelheiten) + `</div>`)
			break
		}
		if len(su.Funde) > 0 {
			b.WriteString(`<ul class=funde>`)
			for _, f := range su.Funde {
				name := oneLine(f.Name)
				if name == "" {
					name = f.Geraet
				}
				b.WriteString(`<li><span>` + html.EscapeString(name) + ` <span class="k adresse">` + html.EscapeString(f.Geraet) + `</span></span>`)
				if scanGeraet.MatchString(f.Geraet) {
					b.WriteString(`<form method=post action=` + ScannenPath + `><input type=hidden name=tun value=einrichten><input type=hidden name=geraet value="` + html.EscapeString(f.Geraet) +
						`"><button aria-label="` + html.EscapeString(name+" einrichten") + `">Diesen einrichten</button></form>`)
				}
				b.WriteString(`</li>`)
			}
			b.WriteString(`</ul>`)
		}
		if d := oneLine(su.Detail); d != "" {
			b.WriteString(`<p class=k>` + html.EscapeString(d) + `</p>`)
		}
	}
	field := byHand("Einrichten")
	if nothing && searched { // nothing found: the field is the next step
		field = strings.Replace(field, `<input id=geraet `, `<input id=geraet autofocus `, 1)
	}
	b.WriteString(field)
	host := `\<box>`
	if cfg.SambaHost != "" {
		host = `\` + cfg.SambaHost
	}
	eingang := st.Eingang
	if eingang == "" {
		eingang = "scan-eingang"
	}
	b.WriteString(`<p class=k>` + html.EscapeString(saysFolderSetup) + `</p><ul class=k>` +
		`<li>Freigabe <span class=adresse>` + html.EscapeString(host+`\Gemeinsam`) + `</span>, Ordner <span class=adresse>` + html.EscapeString(eingang) + `</span></li>` +
		`<li>Benutzer und Passwort: ein Konto fürs <a href=` + netzlaufwerkPath + `>Netzlaufwerk</a></li></ul>`)
	b.WriteString(`</details>`)
	return b.String()
}

// stacks is the last stacks, newest first, each one line folded (haus#197):
// when, who, for whom, how many pages and documents, what came of it;
// opened, its documents, each a link to it in Paperless, and the whole
// stack as Paperless's own list. The newest is open; what a viewer opened
// or closed stays so for them (localStorage).
func stacks(r *http.Request, cfg StartConfig, all []laib.Stack) string {
	var b strings.Builder
	b.WriteString(`<h3>Letzte Stapel</h3>`)
	shown := eigeneStapel(r, cfg, shownStacks(r, cfg, all))
	if len(shown) == 0 {
		return b.String() + `<p class=k>` + html.EscapeString(saysNoStacks) + `</p>`
	}
	now, loc := cfg.clock()
	opens := cfg.paperlessOpens(r)
	b.WriteString(`<ul class=stapel>`)
	for i, s := range shown {
		open := ""
		if i == 0 && !s.gone {
			open = " open"
		}
		b.WriteString(`<li><details data-stapel="` + html.EscapeString(s.Stapel) + `"` + open + `><summary><b>` + html.EscapeString(s.line()) + `</b> <span class=k>` +
			html.EscapeString(stackDetail(s.Stack, s.hidden(), now, loc)) + `</span>`)
		if n := s.doubtful(); n > 0 { // seen folded too (mdopp/dokumente#12)
			b.WriteString(` <span class=zweifel>` + html.EscapeString(strconv.Itoa(n)+" bitte prüfen") + `</span>`)
		}
		b.WriteString(`</summary>`)
		if s.Ende == "nachholen" {
			if m := oneLine(strings.TrimPrefix(strings.TrimSpace(s.Meldung), "Scan wartet:")); m != "" {
				b.WriteString(`<p class=k>` + html.EscapeString(strings.TrimSpace(m)) + `</p>`)
			}
		}
		if isAdmin(r) {
			b.WriteString(einzelheiten(s.Einzelheiten))
		}
		if s.gone {
			b.WriteString(`<p class=k>` + html.EscapeString(saysStackGone) + `</p>`)
		} else if !s.mine && len(s.docs) == 0 && len(s.Dokumente) > 0 {
			b.WriteString(`<p class=k>` + html.EscapeString(saysStackReading) + `</p>`)
		}
		b.WriteString(s.mineNote(cfg, opens))
		b.WriteString(entries(cfg, s.docs, opens))
		if opens && s.list != "" && !s.hidden() {
			b.WriteString(`<p class=k><a href="` + html.EscapeString(cfg.paperless().href(s.list)) + `">Den ganzen Stapel in Paperless öffnen</a></p>`)
		}
		b.WriteString(`</details></li>`)
	}
	b.WriteString(`</ul>` + stackFoldScript)
	return b.String()
}

// entries are a stack's documents, each a link to it where Paperless
// opens, with the doubt about its split and why the viewer does not open it.
func entries(cfg StartConfig, docs []stackEntry, opens bool) string {
	if len(docs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<ul>`)
	for _, d := range docs {
		if opens && d.link != "" {
			b.WriteString(`<li><a href="` + html.EscapeString(cfg.paperless().href(d.link)) + `">` + html.EscapeString(d.title) + `</a>`)
		} else {
			b.WriteString(`<li>` + html.EscapeString(d.title))
		}
		if d.pruefen != "" { // the split is doubtful: say why, beside it (mdopp/dokumente#12)
			b.WriteString(` <span class=zweifel>` + html.EscapeString("Bitte prüfen: "+d.pruefen) + `</span>`)
		}
		if d.hinweis != "" {
			b.WriteString(` <span class=k>` + html.EscapeString(d.hinweis) + `</span>`)
		}
		b.WriteString(`</li>`)
	}
	return b.String() + `</ul>`
}

// saysStackGone is a household stack none of whose documents Homes sees:
// not sorted yet, deleted, or Dokumente's sorting gave it to a person (laib DATA.md gap 6).
// Never said of a „nur für mich“ stack.
const saysStackGone = "Davon ist für den Haushalt nichts in Paperless: noch nicht einsortiert, gelöscht, oder es gehört jemandem selbst."

// saysStackReading is a household stack whose documents Homes cannot name
// yet: Paperless reads them, or did not answer.
const saysStackReading = "Paperless liest sie gerade ein; gleich stehen sie hier."

// saysStackMine is the viewer's own „nur für mich“ stack: Homes' household
// key does not see its documents (laib DATA.md gap 6), Paperless shows them
// to their owner.
const saysStackMine = "Nur du siehst diese Dokumente, in Paperless mit deinem Konto. Homes zeigt sie nicht."

// stackFoldScript keeps what a viewer opened or closed, per stack, in
// their browser; it runs again after the page is fetched in place.
const stackFoldScript = `<script>(function(){var k='homes.stapel.';function get(n){try{return localStorage.getItem(k+n)}catch(e){return null}}
document.querySelectorAll('details[data-stapel]').forEach(function(d){var v=get(d.getAttribute('data-stapel'));if(v!==null)d.open=v==='1'});
if(window.homesStapel)return;window.homesStapel=1;document.addEventListener('toggle',function(e){var d=e.target;if(!d.getAttribute||!d.hasAttribute('data-stapel'))return;
try{localStorage.setItem(k+d.getAttribute('data-stapel'),d.open?'1':'0')}catch(x){}},true)})()</script>`

// shownStack is a stack as the page shows it: its documents as Paperless
// lists them by the field „Stapel“ (haus#197), or as Dokumente names them to
// the person who scanned them (scannen_meine.go); list is Paperless's own list of the stack ("":
// none); gone, Paperless no longer has any of its documents; mine, the
// viewer's own „nur für mich“ stack.
type shownStack struct {
	laib.Stack
	docs []stackEntry
	list string
	gone bool
	mine bool
}

// hidden is the viewer's own stack whose documents Homes does not see:
// they are the viewer's in Paperless, not gone (laib DATA.md gap 6).
func (s shownStack) hidden() bool { return s.mine && len(s.docs) == 0 }

// mineNote is the viewer's own stack Homes does not see: Paperless shows
// it to them, with the way there where Paperless opens; "" for any other.
func (s shownStack) mineNote(cfg StartConfig, opens bool) string {
	if !s.hidden() {
		return ""
	}
	out := `<p class=k>` + html.EscapeString(saysStackMine) + `</p>`
	if opens {
		out += `<p class=k><a href="` + html.EscapeString(cfg.paperless().href(s.list)) + `">In Paperless öffnen</a></p>`
	}
	return out
}

// stackPrivate is a „nur für mich“ stack: only its person's.
func stackPrivate(s laib.Stack) bool { return s.Fuer == "person" }

// stackMine is a „nur für mich“ stack of the viewer.
func stackMine(r *http.Request, s laib.Stack) bool {
	return stackPrivate(s) && s.Person != "" && strings.EqualFold(s.Person, r.Header.Get("Remote-User"))
}

// stackEntry is one document of a stack: its title, where it opens in
// Paperless (a path; "": nowhere), and why its split is doubtful ("": not).
// hinweis says why the viewer does not open it ("": they do).
type stackEntry struct{ title, link, pruefen, hinweis string }

// doubtful is how many of the stack's documents to check.
func (s shownStack) doubtful() int {
	n := 0
	for _, d := range s.docs {
		if d.pruefen != "" {
			n++
		}
	}
	if len(s.docs) == 0 && !s.hidden() { // not named yet
		for _, d := range s.Dokumente {
			if d.Pruefen != "" {
				n++
			}
		}
	}
	return n
}

// line is the stack's result in a few words.
func (s shownStack) line() string {
	if s.gone {
		return "Nichts für den Haushalt in Paperless"
	}
	if s.hidden() && (s.Ende == "fertig" || s.Ende == "wartet" || s.Ende == "") {
		if n := len(s.Dokumente); n > 0 { // Dokumente's own count, never its titles
			return "Nur für dich: " + texte.Anzahl(n, "Dokument", "Dokumente")
		}
		return "Nur für dich"
	}
	if len(s.docs) > 0 {
		return texte.Anzahl(len(s.docs), "Dokument", "Dokumente")
	}
	return stackLine(s.Stack)
}

// stackLine is a stack's result in a few words.
func stackLine(s laib.Stack) string {
	switch s.Ende {
	case "abgebrochen":
		return "Verworfen, nichts abgelegt"
	case "fehler":
		return "Ging schief"
	case "nachholen": // laib#831: the model failed mid-split; the service does it again by itself
		return "Wird nachgeholt"
	}
	switch n := len(s.Dokumente); n {
	case 0:
		return "Kein Dokument"
	case 1:
		return "1 Dokument"
	default:
		return strconv.Itoa(n) + " Dokumente"
	}
}

// stackDetail is when, from where, and how many pages; mine leaves out
// whose it is (the line says „Nur für dich“).
func stackDetail(s laib.Stack, mine bool, now time.Time, loc *time.Location) string {
	var parts []string
	if t, err := time.Parse(time.RFC3339, s.At); err == nil {
		t = t.In(loc)
		day := dayWords(t, loc)
		if y, m, d := now.In(loc).Date(); t.Year() == y && t.Month() == m && t.Day() == d {
			day = "heute"
		}
		parts = append(parts, day+", "+t.Format("15:04"))
	}
	switch s.Quelle {
	case "scanner":
		parts = append(parts, "vom Scanner")
	case "ordner":
		parts = append(parts, "aus dem Ordner")
	}
	switch { // who started it, and „nur für“ them (haus#197)
	case mine:
	case s.Fuer == "person" && s.Person != "":
		parts = append(parts, "nur für "+capital(s.Person))
	case s.Person != "":
		parts = append(parts, capital(s.Person))
	}
	if s.Seiten > 0 {
		p := strconv.Itoa(s.Seiten) + " Seiten"
		if s.Seiten == 1 {
			p = "1 Seite"
		}
		if s.Leer > 0 {
			p += ", " + strconv.Itoa(s.Leer) + " leer entfernt"
		}
		parts = append(parts, p)
	}
	if s.Ende == "fehler" && oneLine(s.Meldung) != "" {
		parts = append(parts, oneLine(s.Meldung))
	}
	return strings.Join(parts, " · ")
}

const scanStyle = `<style>.scannen .zustand{margin:10px 0 0}.scannen .knoepfe{display:flex;flex-wrap:wrap;gap:8px;margin:12px 0 0}.scannen .knoepfe button{margin:0;width:auto}
.scan-start .tagwahl{margin:8px 0 0}.scan-start .tagwahl legend{font-size:.85rem;color:var(--muted);margin-bottom:6px}.scan-start .tag{display:inline-flex;align-items:center;gap:6px;min-height:44px;padding:0 14px;background:var(--panel);border-radius:var(--radius-s);margin:0}.scan-start .tag:has(:checked){background:var(--accent-soft);color:var(--accent)}.scan-start .tagwahl{border:0;padding:0;display:flex;flex-wrap:wrap;gap:8px}
.scan-titel{flex-basis:100%;margin:4px 0 0}.scan-wie:has([value=mehrere]:checked) .scan-titel{display:none}
.trennblatt{display:flex;flex-wrap:wrap;align-items:end;gap:8px;margin:8px 0 0}.trennblatt label{width:100%}.trennblatt input{width:6em;margin:0}.trennblatt button{margin:0;width:auto}
.scannen h3{font-size:.85rem;margin:18px 0 0;color:var(--muted);font-weight:600}.stapel{margin:6px 0 0;padding:0;list-style:none}.stapel>li{padding:8px 0;border-top:1px solid var(--line)}
.stapel summary{cursor:pointer;min-height:44px;padding:6px 0}.stapel details>p{margin:4px 0 0}.stapel ul{margin:4px 0 0;padding-left:18px}.stapel li li{font-size:.9rem;overflow-wrap:anywhere}
.einrichten{margin:18px 0 0;padding:12px 0 0;border-top:1px solid var(--line)}.einrichten summary{cursor:pointer;font-weight:600;min-height:44px;display:flex;align-items:center}
.funde{margin:10px 0 0;padding:0;list-style:none}.funde li{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:8px;padding:8px 0;border-top:1px solid var(--line)}.funde button{margin:0;width:auto}
.einrichten ul.k{margin:6px 0 0;padding-left:18px;font-size:.85rem}.scannen .gut,.scannen .achtung{margin:10px 0 0}
.arbeitet{margin:12px 0 0;font-weight:600}.arbeitet::before{content:"";display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--accent);margin-right:8px;vertical-align:1px;animation:puls 1.2s ease-in-out infinite}
@keyframes puls{50%{opacity:.25}}@media (prefers-reduced-motion:reduce){.arbeitet::before{animation:none}}.scannen button:disabled{opacity:.6}
.scannen .reihe{margin:8px 0 0;overflow-wrap:anywhere}.scannen p.arbeitet.reihe{font-weight:400}.stapel .zweifel{color:var(--warn);font-weight:600;overflow-wrap:anywhere}.stapel li li .zweifel{display:block;font-size:.85rem}</style>`

var pagesRE = regexp.MustCompile(`(\d+) Seiten`)

// pagesOf is the page count in the service's detail („trennt 47 Seiten“), 0 for none.
func pagesOf(detail string) int {
	if m := pagesRE.FindStringSubmatch(detail); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

// shownStacks are the stacks as they stand now (owner 2026-10-27, haus#197:
// „nur noch Dokumente, die auch in Paperless existieren“): a stack filed
// again (redo) only once, its newest run; its documents as Paperless has
// them by the field „Stapel“ (Dokumente writes the stack's id there,
// mdopp/dokumente#15), so a document renamed, split or merged there is
// listed as it is now and one deleted is not. One whose documents Paperless
// all had (Dokumente knows their ids) and lists none of any more says so;
// one it is still reading says how many there are.
//
// A „nur für mich“ stack (ADR 0002) is shown only to its person, admins
// included: to another it is not there. Its documents only as Paperless
// lists them to Homes' household key (shared ones), never Dokumente's
// titles; none seen is „Nur für dich“ with the link into Paperless, never
// gone: only a household stack can be.
func shownStacks(r *http.Request, cfg StartConfig, all []laib.Stack) []shownStack {
	out := lastStacks(r, all)
	if cfg.Docs == nil {
		return out
	}
	ctx, cancel := context.WithTimeout(r.Context(), backendWait)
	defer cancel()
	field, err := cfg.Docs.ID(ctx, "custom_fields", "Stapel")
	if err != nil {
		protokoll.Printf("homes: dokumente page: Paperless' field Stapel: %v", err)
		return out
	}
	for i := range out {
		s := &out[i]
		if field != 0 && s.Stapel != "" && s.mine { // the viewer's own: Paperless' list of it, whatever Homes sees
			s.list = "/documents?" + paperless.FieldQuery(field, s.Stapel)
		}
		if field == 0 || s.Stapel == "" || len(s.Dokumente) == 0 {
			continue
		}
		docs, err := cfg.Docs.ByField(ctx, field, s.Stapel, 100)
		if err != nil {
			protokoll.Printf("homes: dokumente page: stack %s in Paperless: %v", s.Stapel, err)
			return out
		}
		if len(docs) == 0 {
			s.gone = !s.mine && !slices.ContainsFunc(s.Dokumente, func(d laib.StackDoc) bool { return d.ID == 0 })
			continue
		}
		s.fromPaperless(docs)
		s.list = "/documents?" + paperless.FieldQuery(field, s.Stapel)
	}
	return out
}

// lastStacks are the last maxStacks stacks the viewer may see, each once,
// its newest run; another person's „nur für mich“ not at all (ADR 0002).
func lastStacks(r *http.Request, all []laib.Stack) []shownStack {
	seen := map[string]bool{}
	var out []shownStack
	for _, s := range all { // newest first
		if s.Stapel != "" && seen[s.Stapel] || stackPrivate(s) && !stackMine(r, s) {
			continue
		}
		seen[s.Stapel] = true
		sh := shownStack{Stack: s, mine: stackPrivate(s), list: "/documents"}
		if !sh.mine {
			sh.list = ""
		}
		if out = append(out, sh); len(out) == maxStacks {
			break
		}
	}
	return out
}

// fromPaperless lists the stack as Paperless has it, with Dokumente's
// doubts put onto Paperless's documents.
func (s *shownStack) fromPaperless(docs []paperless.Doc) {
	doubt := map[int]string{}
	for _, d := range s.Dokumente {
		doubt[d.ID] = oneLine(d.Pruefen)
	}
	s.docs = nil
	for _, d := range docs {
		s.docs = append(s.docs, stackEntry{title: oneLine(d.Title), link: "/documents/" + strconv.Itoa(d.ID) + "/details", pruefen: doubt[d.ID]})
	}
}

// auswertung is what Dokumente last read from contracts and invoices
// (laib ADR 0028): its sentence and when; a run that failed says so, its
// raw lines folded away for an admin. Nothing before the first run.
func auswertung(r *http.Request, cfg StartConfig, a laib.ScanAuswertung) string {
	if a.Zustand == "" || oneLine(a.Detail) == "" {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<h3>Verträge und Rechnungen</h3><p`)
	if a.Zustand == "fehler" {
		b.WriteString(` class=fehler`)
	}
	b.WriteString(`>` + html.EscapeString(oneLine(a.Detail)))
	if t, err := time.Parse(time.RFC3339, a.At); err == nil && a.Zustand != "läuft" {
		now, loc := cfg.clock()
		t = t.In(loc)
		when := dayWords(t, loc)
		if y, m, d := now.In(loc).Date(); t.Year() == y && t.Month() == m && t.Day() == d {
			when = "heute"
		}
		b.WriteString(` <span class=k>` + html.EscapeString(when+", "+t.Format("15:04")) + `</span>`)
	}
	b.WriteString(`</p>`)
	if a.Zustand == "fehler" && isAdmin(r) {
		b.WriteString(einzelheiten(a.Einzelheiten))
	}
	return b.String()
}
