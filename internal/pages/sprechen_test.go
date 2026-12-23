package pages

import (
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/bote"
	"github.com/mdopp/homes/internal/bote/botefake"
	"github.com/mdopp/homes/internal/brett"
)

func fakeBote(t *testing.T) (*botefake.Server, *bote.Client) {
	t.Helper()
	fake := botefake.New("k-bote-0123456789abcdef")
	t.Cleanup(fake.Close)
	return fake, &bote.Client{URL: fake.Base(), Key: fake.Key}
}

// talkPage is /sprechen as user sees it, from the one handler h, which
// holds the last exchange.
func talkPage(t *testing.T, h http.HandlerFunc, user string) (int, string, http.Header) {
	t.Helper()
	req := httptest.NewRequest("GET", "/sprechen", nil)
	if user != "" {
		req.Header.Set("Remote-User", user)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String(), rec.Header()
}

// say posts the Sprechen field as a browser on Homes' own page does.
func say(t *testing.T, h http.HandlerFunc, user, text string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	return post(t, h, "/sprechen", url.Values{"nachricht": {text}}, user, hdr)
}

// haus#12, owner 2026-11-07 („Die Möglichkeit des Chats soll bleiben!“),
// 2026-12-06 („wie im Web“, the app shows the same tile): Sprechen is a
// tile on Start, „Sag <assistant> …“, leading to /sprechen, where the
// field and its replies are; Start has no field of its own. Without the
// Bote there is no tile and no word about it.
func TestStartHasTheSprechenTile(t *testing.T) {
	named(t, "Ada")
	_, bc := fakeBote(t)
	l := modulListe(t, "sprechen")
	_, body := startPage(t, StartConfig{Bote: bc, Module: l}, "family")
	before(t, body, `<a class="kopf mikro" href="/sprechen" aria-label="Sprechen">`, `<a class="kopf rad"`)
	mustNotContain(t, body, "karte-bereiche") // the head's, no tile
	mustNotContain(t, body, "action=/sprechen", "name=nachricht", "rund mikro", "data-hoeren", "getUserMedia", "Bote", "Hermes", "8642")

	_, body = startPage(t, StartConfig{}, "family")
	mustNotContain(t, body, "/sprechen", "Sprechen", "Bote")
}

// /sprechen, where its reply comes back, leads back to Start like every
// page; its answers too.
func TestSprechenLeadsBackToStart(t *testing.T) {
	_, bc := fakeBote(t)
	nd := notesDir(t, map[string]time.Duration{"Einkaufsliste": time.Hour})
	cfg := StartConfig{Notes: nd, Bote: bc}
	_, body, _ := talkPage(t, Sprechen(cfg), "anna")
	mustContain(t, body, "<nav class=zurueck", "action=/sprechen", "name=nachricht")
	for _, rec := range []*httptest.ResponseRecorder{
		say(t, Sprechen(cfg), "anna", strings.Repeat("a", maxSay+1), nil), // too long
		say(t, Sprechen(StartConfig{Notes: nd}), "anna", "Hallo", nil),    // the Bote went
	} {
		mustContain(t, rec.Body.String(), "<title>Sprechen · Homes</title>", "<nav class=zurueck")
	}
}

// haus#12, haus#1: a sentence goes to the Bote as the person who wrote it
// (Remote-User, Remote-Name), and the reply comes back on /sprechen,
// plainly, under the assistant's name, after the person's own words. A
// reload sends nothing again (303). Each person sees only their own.
func TestSprechenRelaysAndShowsTheReply(t *testing.T) {
	named(t, "Ada")
	fake, bc := fakeBote(t)
	fake.Reply = "Das Licht im Flur ist an."
	h := Sprechen(StartConfig{Bote: bc})

	rec := say(t, h, "anna", "  Mach das Licht im Flur an ", map[string]string{"Remote-Name": "Anna Muster"})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/sprechen" {
		t.Fatalf("→ %d %q, want 303 /sprechen", rec.Code, rec.Header().Get("Location"))
	}
	seen := fake.Seen()
	if len(seen) != 1 || seen[0].SessionKey != "homes:anna" {
		t.Fatalf("the Bote saw %v", seen)
	}
	msgs := seen[0].Messages()
	if msgs[len(msgs)-1]["content"] != "Mach das Licht im Flur an" || !strings.Contains(msgs[0]["content"], "Anna Muster") {
		t.Fatalf("the Bote got %v", msgs)
	}

	code, body, _ := talkPage(t, h, "anna")
	if code != 200 {
		t.Fatalf("GET /sprechen → %d", code)
	}
	mustContain(t, body, "<title>Sprechen · Homes</title>", "<h1>Sprechen</h1>", "Mach das Licht im Flur an", "Das Licht im Flur ist an.",
		">Du<", ">Ada<", "action=/sprechen")
	before(t, body, "action=/sprechen", "Mach das Licht im Flur an")
	before(t, body, "Mach das Licht im Flur an", "Das Licht im Flur ist an.")
	if len(fake.Seen()) != 1 {
		t.Fatal("showing the page asked the Bote again")
	}

	_, body, _ = talkPage(t, h, "ben")
	mustNotContain(t, body, "Mach das Licht", "Das Licht im Flur ist an.")
	mustContain(t, body, "Ada", "action=/sprechen")
}

// The reply is the Bote's text, shown as text: markup in it, and in the
// person's own words, is escaped,
// a code block (a screen of text) keeps its lines in a box of its own,
// **bold** is bold, and nothing runs.
func TestSprechenShowsTheReplyAsText(t *testing.T) {
	fake, bc := fakeBote(t)
	fake.Reply = "Hier ist das **Menü**:\n\n```\nHAUS> 1 LICHT\n      2 HEIZUNG\n```\n<script>alert(1)</script> <a href=x>y</a>"
	h := Sprechen(StartConfig{Bote: bc})
	say(t, h, "anna", "Menü <i>bitte</i>", nil)
	_, body, _ := talkPage(t, h, "anna")
	mustContain(t, body, "Menü &lt;i&gt;bitte&lt;/i&gt;", "<strong>Menü</strong>", "<pre><code>HAUS&gt; 1 LICHT\n      2 HEIZUNG</code></pre>", "&lt;script&gt;alert(1)&lt;/script&gt;", "&lt;a href=x&gt;")
	mustNotContain(t, body, "<script>alert", "<a href=x>", "<i>", "```", "**")
}

// Only a person, only from Homes' own page (the #35 rule): no Remote-User,
// another site, or neither Sec-Fetch-Site nor Origin is refused, and the
// Bote hears nothing. Nothing but GET, HEAD and POST.
func TestSprechenOnlyFromHomes(t *testing.T) {
	fake, bc := fakeBote(t)
	h := Sprechen(StartConfig{Bote: bc})
	for _, c := range []struct {
		user string
		hdr  map[string]string
	}{
		{"", nil},
		{"anna", map[string]string{"Sec-Fetch-Site": "cross-site"}},
		{"anna", map[string]string{"Sec-Fetch-Site": "same-site"}},
		{"anna", map[string]string{"Sec-Fetch-Site": "", "Origin": "https://evil.test"}},
		{"anna", map[string]string{"Sec-Fetch-Site": ""}},
	} {
		if rec := say(t, h, c.user, "Mach alles aus", c.hdr); rec.Code != http.StatusForbidden {
			t.Errorf("%q %v → %d, want 403", c.user, c.hdr, rec.Code)
		}
	}
	if rec := say(t, h, "anna", "Hallo", map[string]string{"Sec-Fetch-Site": "", "Origin": "http://homes.box.test"}); rec.Code != http.StatusSeeOther {
		t.Errorf("an old browser on Homes' own origin → %d", rec.Code)
	}
	for _, m := range []string{"PUT", "DELETE", "PATCH"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(m, "/sprechen", nil))
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s → %d, want 405", m, rec.Code)
		}
	}
	if n := len(fake.Seen()); n != 1 {
		t.Fatalf("the Bote heard %d messages, want only the one from Homes' own origin", n)
	}
}

// An empty field sends nothing; one longer than the field takes is
// refused in a plain line, and sends nothing either.
func TestSprechenSendsNothingEmptyOrTooLong(t *testing.T) {
	fake, bc := fakeBote(t)
	h := Sprechen(StartConfig{Bote: bc})
	rec := say(t, h, "anna", "   ", nil)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/sprechen" {
		t.Fatalf("empty → %d %q", rec.Code, rec.Header().Get("Location"))
	}
	rec = say(t, h, "anna", strings.Repeat("ä", 1001), nil)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Das ist zu lang: höchstens 1000 Zeichen.") {
		t.Fatalf("too long → %d %s", rec.Code, rec.Body.String())
	}
	if n := len(fake.Seen()); n != 0 {
		t.Fatalf("the Bote heard %d messages", n)
	}
	if rec := say(t, h, "anna", strings.Repeat("ä", 1000), nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("1000 characters → %d", rec.Code)
	}
}

// A slow Bote does not hold the page forever: after boteWait the page
// says so in one plain line — and that it may still happen, so nobody
// sends it twice blindly. Never a reply, never an error.
func TestSprechenSaysASlowBotePlainly(t *testing.T) {
	named(t, "Ada")
	wait := boteWait
	boteWait = 200 * time.Millisecond
	defer func() { boteWait = wait }()
	fake, bc := fakeBote(t)
	fake.Hang = 5 * time.Second
	h := Sprechen(StartConfig{Bote: bc})
	start := time.Now()
	rec := say(t, h, "anna", "Wie wird das Wetter?", nil)
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("the page waited %s", d)
	}
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("→ %d", rec.Code)
	}
	_, body, _ := talkPage(t, h, "anna")
	mustContain(t, body, "Wie wird das Wetter?", "Ada hat nach zweieinhalb Minuten noch nicht geantwortet.", "bevor du es noch einmal schickst")
	mustNotContain(t, body, "Erledigt", ">Ada<") // Homes says it, not in the assistant's name
	mustNotLeak(t, body, "deadline", "context", "timeout", "Bote", "Hermes")
}

// A Bote that is down, refuses Homes' key or fails its run is one plain
// line: the assistant does not answer right now. Never its error, its
// address or its name, never a crash; the page is a 200.
func TestSprechenSaysABoteThatDoesNotAnswerPlainly(t *testing.T) {
	named(t, "Ada")
	failing, bc := fakeBote(t)
	failing.Status = 502
	closed := botefake.New("k")
	closed.Close()
	for what, c := range map[string]*bote.Client{
		"failed run":  bc,
		"wrong key":   {URL: failing.Base(), Key: "falsch-falsch-falsch"},
		"not there":   {URL: closed.Base(), Key: "k"},
		"empty reply": nil,
	} {
		if c == nil {
			empty, ec := fakeBote(t)
			empty.Reply = " "
			c = ec
		}
		h := Sprechen(StartConfig{Bote: c})
		if rec := say(t, h, "anna", "Hallo", nil); rec.Code != http.StatusSeeOther {
			t.Fatalf("%s → %d", what, rec.Code)
		}
		code, body, _ := talkPage(t, h, "anna")
		if code != 200 {
			t.Fatalf("%s: page %d", what, code)
		}
		mustContain(t, body, "Hallo", "Ada antwortet gerade nicht. Versuch es gleich noch einmal.")
		mustNotContain(t, body, ">Ada<")
		mustNotLeak(t, body, "502", "Agent run", "Invalid API key", "agent_incomplete", "Bote", "Hermes", "8642", "refused")
	}
}

// Without the Bote on the box: /sprechen says so in one sentence, like
// every page whose backend is not set (laib#418), and a post from a page
// still open from before says plainly that nobody answers — a 200, never a crash.
func TestSprechenWithoutTheBote(t *testing.T) {
	h := Sprechen(StartConfig{})
	code, body, hdr := talkPage(t, h, "anna")
	if code != http.StatusOK || hdr.Get("Location") != "" || !strings.Contains(body, "noch nicht eingerichtet") || strings.Contains(body, "<form") {
		t.Fatalf("GET → %d %q: want the sentence what is missing, no field\n%s", code, hdr.Get("Location"), body)
	}
	mustNotLeak(t, body, "Bote", "Hermes", "laib add")
	rec := say(t, h, "anna", "Hallo", nil)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Homes antwortet gerade nicht.") || !strings.Contains(rec.Body.String(), "href=/start") {
		t.Fatalf("POST → %d %s", rec.Code, rec.Body.String())
	}
}

// Before anything is said, the page is the field alone (owner 2026-12-06:
// Sprechen is simple, no explanation in front of it).
func TestSprechenEmptyIsTheFieldAlone(t *testing.T) {
	named(t, "Ada")
	_, bc := fakeBote(t)
	_, body, _ := talkPage(t, Sprechen(StartConfig{Bote: bc}), "anna")
	mustContain(t, body, "<h1>Sprechen</h1>", "name=nachricht")
	mustNotContain(t, body, "Was du hier schreibst", "Die Antwort erscheint hier", "class=gespraech")
}

// A person who leaves the page while the Bote thinks (the phone locks,
// the tab closes) does not stop what they asked for: Hermes runs the turn
// on anyway, so Homes waits on for the reply and keeps it — "antwortet
// nicht" would make them send it twice.
func TestSprechenKeepsTheReplyWhenThePageIsLeft(t *testing.T) {
	named(t, "Ada")
	fake, bc := fakeBote(t)
	fake.Reply = "Der Wecker steht auf sieben."
	fake.Hang = 300 * time.Millisecond
	h := Sprechen(StartConfig{Bote: bc})
	ctx, leave := context.WithCancel(context.Background())
	req := httptest.NewRequestWithContext(ctx, "POST", "/sprechen", strings.NewReader(url.Values{"nachricht": {"Weck mich um sieben"}}.Encode()))
	req.Host = "homes.box.test"
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Remote-User", "anna")
	time.AfterFunc(50*time.Millisecond, leave)
	bewacht(h)(httptest.NewRecorder(), req)
	_, body, _ := talkPage(t, h, "anna")
	mustContain(t, body, "Weck mich um sieben", ">Ada<", "Der Wecker steht auf sieben.")
	mustNotContain(t, withoutScripts(body), "antwortet gerade nicht")
}

// The Bote's key is Homes' alone: never on a page, never in the log —
// not when the Bote answers, not when it refuses or is not there.
func TestSprechenNeverShowsTheKey(t *testing.T) {
	var logged strings.Builder
	log.SetOutput(&logged)
	defer log.SetOutput(os.Stderr)
	fake, bc := fakeBote(t)
	closed := botefake.New(fake.Key)
	closed.Close()
	for _, status := range []int{0, 401, 502} {
		fake.Status = status
		for _, c := range []*bote.Client{bc, {URL: closed.Base(), Key: fake.Key}} {
			h := Sprechen(StartConfig{Bote: c})
			say(t, h, "anna", "Hallo", nil)
			_, body, _ := talkPage(t, h, "anna")
			_, start := startPage(t, StartConfig{Bote: c}, "family")
			for what, s := range map[string]string{"/sprechen": body, "Start": start} {
				if strings.Contains(s, fake.Key) {
					t.Fatalf("%s shows the key", what)
				}
			}
		}
	}
	if logged.Len() == 0 || strings.Contains(logged.String(), fake.Key) {
		t.Fatalf("the log (%d bytes) carries the key:\n%s", logged.Len(), logged.String())
	}
}

// The assistant's name is the house's to set, the reply the Bote's: both
// are text wherever they show — over the reply, in the line that says it
// does not answer, in what the field is for — and so is a code block the
// reply never closes. Two bold words are two, not one run.
func TestSprechenEscapesTheNameAndAnOpenBlock(t *testing.T) {
	named(t, "<b>J&J</b>")
	fake, bc := fakeBote(t)
	fake.Reply = "**eins** und **zwei**\n```\n<i>offen</i>"
	h := Sprechen(StartConfig{Bote: bc})
	_, body, _ := talkPage(t, h, "anna")
	mustContain(t, body, `data-wer="&lt;b&gt;J&amp;J&lt;/b&gt;"`)
	say(t, h, "anna", "Hallo", nil)
	_, body, _ = talkPage(t, h, "anna")
	mustContain(t, body, "<span class=wer>&lt;b&gt;J&amp;J&lt;/b&gt;</span>", "<strong>eins</strong> und <strong>zwei</strong>", "<pre><code>&lt;i&gt;offen&lt;/i&gt;</code></pre>")
	fake.Status = 502
	say(t, h, "anna", "Hallo", nil)
	_, body, _ = talkPage(t, h, "anna")
	mustContain(t, body, "<p class=keine>&lt;b&gt;J&amp;J&lt;/b&gt; antwortet gerade nicht.")
	mustNotContain(t, body, "<b>J", "<i>")
}

// A body over what the field can send is not read: refused plainly, and
// the Bote hears nothing.
func TestSprechenReadsNoHugeBody(t *testing.T) {
	fake, bc := fakeBote(t)
	h := Sprechen(StartConfig{Bote: bc})
	rec := say(t, h, "anna", strings.Repeat("a", 20<<10), nil)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Das Formular ist nicht lesbar.") {
		t.Fatalf("→ %d %s", rec.Code, rec.Body.String())
	}
	if n := len(fake.Seen()); n != 0 {
		t.Fatalf("the Bote heard %d messages", n)
	}
}

// The Bote's reply is Markdown, rendered as the app renders it (owner
// 2026-12-06: no raw ** and - in a bubble): headings, lists, bold, inline
// code, a link out — and still nothing that runs.
func TestSprechenRendersTheReplysMarkdown(t *testing.T) {
	fake, bc := fakeBote(t)
	fake.Reply = "## Stand\n\n- alles **grün**\n- `laib status`\n\n1. erst\n2. dann\n\n[Laib](https://laib.example) und [x](javascript:alert(1))"
	h := Sprechen(StartConfig{Bote: bc})
	say(t, h, "anna", "Wie steht es?", nil)
	_, body, _ := talkPage(t, h, "anna")
	mustContain(t, body, "<h3>Stand</h3>", "<ul><li>alles <strong>grün</strong></li><li><code>laib status</code></li></ul>",
		"<ol><li>erst</li><li>dann</li></ol>", `<a href="https://laib.example"`)
	mustNotContain(t, body, "**", "- alles", `href="javascript`)
}

// A reply that ends in the agreed line wahl: [...] (owner 2026-12-06)
// shows its choices as buttons and not the line; each posts its words as
// the person's next message, so a tap answers without typing, also
// without script. Anything else stays text.
func TestSprechenChoicesAreButtons(t *testing.T) {
	named(t, "Ada")
	fake, bc := fakeBote(t)
	fake.Reply = "Willst du das weiter untersuchen?\n\nwahl: [\"Weiter untersuchen\", \"Nur der \\\"Stand\\\"\"]\n"
	h := Sprechen(StartConfig{Bote: bc})
	say(t, h, "anna", "Läuft die Werkstatt?", nil)
	_, body, _ := talkPage(t, h, "anna")
	mustContain(t, body, "<form method=post action=/sprechen class=wahl data-ganz aria-label=Antworten>",
		`<button name=nachricht value="Weiter untersuchen">Weiter untersuchen</button>`,
		`<button name=nachricht value="Nur der &#34;Stand&#34;">Nur der &#34;Stand&#34;</button>`)
	mustNotContain(t, withoutScripts(body), "wahl:")
	fake.Reply = "Gut, ich untersuche weiter."
	say(t, h, "anna", "Weiter untersuchen", nil)
	_, body, _ = talkPage(t, h, "anna")
	mustContain(t, body, "Weiter untersuchen", "Gut, ich untersuche weiter.")
	mustNotContain(t, body, "class=wahl data-ganz")
	if got := fake.Seen()[len(fake.Seen())-1].Messages(); got[len(got)-1]["content"] != "Weiter untersuchen" {
		t.Errorf("the choice went as %v", got)
	}

	for reply, why := range map[string]string{
		"Eins?\nwahl: [\"nur eins\"]":                         "one choice is none",
		"Sechs?\nwahl: [\"1\",\"2\",\"3\",\"4\",\"5\",\"6\"]": "more than five",
		"Was?\nwahl: [\"a\", \"\"]":                           "an empty one",
		"Was?\nwahl: a oder b":                                "not a list",
		"wahl: [\"a\", \"b\"]\nund dann noch Text":            "not the last line",
	} {
		text, wahl := brett.WahlAus(reply)
		if wahl != nil || text != reply {
			t.Errorf("%s: %q → %q %v", why, reply, text, wahl)
		}
	}
	if text, wahl := brett.WahlAus("Was?\r\nWAHL: [\"a\",\"b\"]  \n\n"); text != "Was?" || len(wahl) != 2 {
		t.Errorf("WAHL in capitals, CRLF and trailing blank lines: %q %v", text, wahl)
	}
}

// Start's Sprechen tile listens in place where Homes can hear (owner
// 2026-12-06: tap and speak, no page in between): it carries the
// assistant's words for the script, which comes once, with the first
// time's hint. Without speech-to-text it is the link to /sprechen alone.
func TestStartsSprechenTileListensInPlace(t *testing.T) {
	named(t, "Ada")
	fake, hc := house(t)
	fake.SetSTT("stt.faster_whisper", "Licht an")
	_, bc := fakeBote(t)
	l := modulListe(t, "sprechen")
	stt := STT{Provider: "stt.faster_whisper", Language: "de"}
	_, body := startPage(t, StartConfig{Bote: bc, HA: hc, STT: stt, Module: l}, "family")
	mustContain(t, body, `<a class="kopf mikro" href="/sprechen" data-hoeren data-wer="Ada" data-denkt="Ada denkt nach …" aria-label="Sprechen">`, "getUserMedia",
		"Tippen, sprechen, noch einmal tippen.", jsString(HoerenPath), "'wird gesendet …'")
	if n := strings.Count(body, "var fail="); n != 1 {
		t.Errorf("the script %d times", n)
	}
	mustNotContain(t, body, "name=nachricht", "rund mikro")
	_, body = startPage(t, StartConfig{Bote: bc, HA: hc, Module: l}, "family")
	mustContain(t, body, `<a class="kopf mikro" href="/sprechen" aria-label="Sprechen">`)
	mustNotContain(t, body, "data-hoeren", "getUserMedia")
}
