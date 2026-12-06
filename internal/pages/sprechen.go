package pages

import (
	"encoding/json"
	"html"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/assistent"
	"github.com/mdopp/homes/internal/bote"
	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/markdown"
)

// boteWait is how long Sprechen waits for the Bote's first word (haus#63),
// boteTurn the whole turn: variables for the tests.
var boteWait, boteTurn = bote.ErstesWort, bote.GanzerZug

// beatEvery keeps the streamed answer's connection talking while the Bote
// thinks, so no proxy in between takes the quiet for a dead line.
var beatEvery = 15 * time.Second

// maxSay is how many characters one message may have, as the field takes them.
const maxSay = 1000

// What Sprechen says when there is no reply: the assistant's (ADR: it is
// the one who does not answer).
var saysDown, saysSlow, saysCut = assistent.Stumm, assistent.Langsam, assistent.Abgebrochen

// saysThinking is what the page shows at once while the Bote works (haus#63).
func saysThinking(name string) string { return name + " denkt nach …" }

const saysTooLong = "Das ist zu lang: höchstens 1000 Zeichen."

// sprechenField is the field (haus#12): one line and one round button,
// posting to Homes itself — the arrow with text, the microphone on an
// empty field when Homes can hear (haus#63), the stop square while it
// records (the app's input, owner 2026-12-06). Without script it is a
// plain form whose button is the arrow; with it, the post goes in the
// background, the sentence shows at once and the answer comes in pieces
// right there, under the assistant's name — which only this page says
// (haus#35); the field is named for a screen reader (owner 2026-11-07).
// Start has no field since 2026-12-06: its Sprechen tile listens in place.
func sprechenField(cfg StartConfig) string {
	var b strings.Builder
	b.WriteString(`<form method=post action=/sprechen class=sprechen data-ganz` + sprechenDaten() + `>`)
	b.WriteString(`<div class=zeile><input type=text id=nachricht name=nachricht maxlength=1000 required autocomplete=off enterkeyhint=send ` +
		`placeholder="Eine Frage oder eine Bitte" aria-label=Sprechen>`)
	if canHear(cfg) {
		b.WriteString(micButton)
	}
	b.WriteString(sendButton + "</div><p class=hinweis role=status aria-live=polite></p></form>")
	b.WriteString(sprechenScript)
	return b.String()
}

// sprechenDaten are the words the script says in the assistant's name.
func sprechenDaten() string {
	name := assistent.Name()
	return ` data-wer="` + html.EscapeString(name) + `" data-denkt="` + html.EscapeString(saysThinking(name)) + `"`
}

// sendButton is the field's round arrow: the one button while there is
// text (and always without script).
const sendButton = `<button class="rund senden" aria-label=Senden><svg viewBox="0 0 24 24" aria-hidden=true><path d="M5 12h13M13 6l6 6-6 6"/></svg></button>`

// exchange is a person's last message and what came back: the reply, the
// line that says why there is none, or both when the reply broke off.
type exchange struct {
	said, reply, line string
}

// talks holds each person's last exchange, in memory only: the page shows
// it after the post (303, so a reload sends nothing again). A restart
// forgets it; the Bote keeps its own history.
type talks struct {
	mu   sync.Mutex
	last map[string]exchange
}

func (t *talks) get(person string) (exchange, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	e, ok := t.last[person]
	return e, ok
}

func (t *talks) set(person string, e exchange) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.last[person] = e
}

// Sprechen is where the field posts, and the page its reply comes back on
// (haus#12, laib ADR 0016): the sentence goes to the Bote as the person
// Authelia names, the reply is shown as text under the assistant's name.
// Only a person, only from Homes' own page (fromHomes). Homes relays and
// decides nothing (haus#1): what needs a yes goes to Laib's inbox through
// the Bote, never through Homes. A post that accepts text/event-stream (the
// page's script) gets the reply in pieces as they come (haus#63); a plain
// form post waits for the whole and is sent back to the page (303).
func Sprechen(cfg StartConfig) http.HandlerFunc {
	t := &talks{last: map[string]exchange{}}
	return func(w http.ResponseWriter, r *http.Request) {
		person := r.Header.Get("Remote-User")
		switch r.Method {
		case http.MethodGet, http.MethodHead:
			if cfg.Bote == nil {
				notSet{"Sprechen geht hier noch nicht: " + assistent.Name() + " ist noch nicht eingerichtet.", "Für Admins: der Bote läuft nicht (laib add bote, mit einem Kanal; Homes bekommt BOTE_API_KEY)."}.write(w, r, cfg, "Sprechen")
				return
			}
			e, ok := t.get(person)
			b := familyHead(r, cfg, "Sprechen")               // no tab of its own: the field is Start's (haus#12)
			oben, unten := einrichtenHier(r, cfg, "sprechen") // Signal, while it is not set up (owner 2026-11-04)
			b.WriteString("<h1>Sprechen</h1>" + oben + sprechenField(cfg))
			if ok { // no explanation before the first (owner 2026-12-06: Sprechen is simple)
				b.WriteString(e.html())
			}
			b.WriteString(wakeLine(lookWake(r, cfg)) + unten) // and at the speaker: its wake word (owner 2026-10-30)
			writePage(w, http.StatusOK, b)
		case http.MethodPost:
			if !fromHomes(r) {
				http.Error(w, "Sprechen geht nur von Homes' eigener Seite.", http.StatusForbidden)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Das Formular ist nicht lesbar.", http.StatusBadRequest)
				return
			}
			text := strings.TrimSpace(r.PostForm.Get("nachricht"))
			switch {
			case text == "":
				http.Redirect(w, r, "/sprechen", http.StatusSeeOther)
				return
			case utf8.RuneCountInString(text) > maxSay:
				missing{http.StatusBadRequest, saysTooLong, "Sprechen", "/sprechen", "Zurück"}.write(w, r, cfg)
				return
			case cfg.Bote == nil: // a page still open from before the Bote went
				missing{http.StatusOK, saysDown(assistent.Name()), "Sprechen", "/start", "Zurück zu Start"}.write(w, r, cfg)
				return
			}
			cfg.Usage.Count("sprechen.senden") // that one was sent, never what (haus#50)
			if strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
				streamTurn(w, r, cfg, t, person, text)
				return
			}
			t.set(person, turn(r, cfg, person, text, nil))
			http.Redirect(w, r, "/sprechen", http.StatusSeeOther)
		default:
			w.Header().Set("Allow", "GET, HEAD, POST")
			http.Error(w, "Sprechen geht nur mit dem Feld auf der Seite.", http.StatusMethodNotAllowed)
		}
	}
}

// turn is one sentence to the Bote and what came back (bote.Zug): the
// reply, the line why there is none, or both when it broke off.
func turn(r *http.Request, cfg StartConfig, person, text string, piece func(string)) exchange {
	reply, aus := cfg.Bote.Zug(r.Context(), bote.Person{User: person, Name: r.Header.Get("Remote-Name")}, text, boteWait, boteTurn, piece)
	e := exchange{said: text, reply: reply}
	switch aus {
	case bote.Abgebrochen:
		e.line = saysCut(assistent.Name())
	case bote.Langsam:
		e.line = saysSlow(assistent.Name())
	case bote.Stumm:
		e.line = saysDown(assistent.Name())
	}
	return e
}

// streamTurn answers the page's script (haus#63): server-sent events, at
// once, so the page knows the sentence arrived; a beat while the Bote
// thinks; each piece of the reply as {"stueck":…}; and at the end
// {"fertig":…}, the exchange as the page shows it after a reload — the
// reply or, never silence, the line why there is none.
func streamTurn(w http.ResponseWriter, r *http.Request, cfg StartConfig, t *talks, person, text string) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	rc := http.NewResponseController(w)
	var mu sync.Mutex
	send := func(v any) {
		b, _ := json.Marshal(v)
		mu.Lock()
		defer mu.Unlock()
		w.Write([]byte("data: " + string(b) + "\n\n")) // a page that left: nobody reads it, the turn goes on
		rc.Flush()
	}
	send(map[string]bool{"angekommen": true})
	done := make(chan struct{})
	var beats sync.WaitGroup
	beats.Add(1)
	go func() {
		defer beats.Done()
		tick := time.NewTicker(beatEvery)
		defer tick.Stop()
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				mu.Lock()
				w.Write([]byte(": denkt\n\n"))
				rc.Flush()
				mu.Unlock()
			}
		}
	}()
	e := turn(r, cfg, person, text, func(s string) { send(map[string]string{"stueck": s}) })
	close(done)
	beats.Wait()
	t.set(person, e)
	send(map[string]string{"fertig": e.html()})
}

// html is the exchange: the person's words, then the assistant's reply
// under its name (Markdown, and its choices as buttons), and Homes' line
// why there is none (or why it stops) — not in the assistant's name, it
// did not say it.
func (e exchange) html() string {
	var b strings.Builder
	b.WriteString("<section class=gespraech aria-label=Gespräch><p class=frage><span class=wer>Du</span>" + html.EscapeString(e.said) + "</p>")
	if e.reply != "" {
		text, wahl := brett.WahlAus(e.reply) // the Werkstatt's agreed form (owner 2026-12-06)
		b.WriteString("<div class=antwort><span class=wer>" + html.EscapeString(assistent.Name()) + "</span>" + markdown.Render(text, "") + "</div>")
		if len(wahl) > 0 && e.line == "" {
			b.WriteString(wahlHTML(wahl))
		}
	}
	if e.line != "" {
		b.WriteString("<p class=keine>" + html.EscapeString(e.line) + "</p>")
	}
	b.WriteString("</section>")
	return b.String()
}

// wahlHTML are the choices as buttons of a form: a tap sends that choice
// as the person's next message (with script, in place; without, a post).
func wahlHTML(wahl []string) string {
	var b strings.Builder
	b.WriteString(`<form method=post action=/sprechen class=wahl data-ganz aria-label=Antworten>`)
	for _, w := range wahl {
		b.WriteString(`<button name=nachricht value="` + html.EscapeString(w) + `">` + html.EscapeString(w) + `</button>`)
	}
	b.WriteString(`</form>`)
	return b.String()
}
