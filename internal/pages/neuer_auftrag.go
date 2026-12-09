package pages

import (
	"context"
	"html"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// NeuerAuftragPath is a link that files a card with its text (the model
// test's „Darüber reden“, owner 2026-12-09: a task talked over with a
// model): ?text= fills the field, the admin files it with one tap, and the
// talk goes on in the Homes app. Not under /auftraege/: the app's App Link
// takes that prefix as a card's. A GET files nothing.
const NeuerAuftragPath = "/neuer-auftrag"

const (
	neuerAuftragGrenze = 4000 // the field's characters, as a link can carry them
	neuerAuftragTitel  = 80
	neuerAuftragWait   = 20 * time.Second
	saysNeuLeer        = "Schreib zuerst, worum es gehen soll: das Feld ist leer."
	saysNeuBrettWeg    = "Das Auftragsbrett antwortet gerade nicht, angelegt ist nichts. Versuch es in ein paar Minuten noch einmal – dein Text bleibt hier stehen."
)

// NeuerAuftrag is the page and its POST: admins only, with the Aufträge on.
func NeuerAuftrag(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case !cfg.Auftraege || cfg.Brett == nil:
			missing{http.StatusNotFound, "Aufträge gibt es auf dieser Box nicht.", "Aufträge", "/start", "Zum Start"}.write(w, r, cfg)
		case !isAdmin(r):
			missing{http.StatusForbidden, "Aufträge gibt es nur für die Admins der Box.", "Aufträge", "/start", "Zum Start"}.write(w, r, cfg)
		case r.Method == http.MethodPost:
			neuerAuftragAnlegen(w, r, cfg)
		default:
			neuerAuftragSeite(w, r, cfg, http.StatusOK, r.URL.Query().Get("text"), "")
		}
	}
}

// neuerAuftragAnlegen files the field's text in Besprechung, then says so
// with the way to the card; a problem keeps the text in the field.
func neuerAuftragAnlegen(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	if !fromHomes(r) {
		http.Error(w, "Aufträge anlegen geht nur von Homes' eigener Seite.", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4*neuerAuftragGrenze+1024)
	r.ParseForm()
	text := kuerzen(strings.TrimSpace(r.PostForm.Get("text")), neuerAuftragGrenze)
	if text == "" {
		neuerAuftragSeite(w, r, cfg, http.StatusBadRequest, "", saysNeuLeer)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), neuerAuftragWait)
	defer cancel()
	titel, _, _ := strings.Cut(text, "\n")
	id, err := cfg.Brett.NeuBesprechung(ctx, kuerzen(strings.Join(strings.Fields(titel), " "), neuerAuftragTitel), text)
	if err != nil {
		log.Printf("homes: neuer auftrag: %v", err)
		neuerAuftragSeite(w, r, cfg, http.StatusBadGateway, text, saysNeuBrettWeg)
		return
	}
	log.Printf("homes: neuer auftrag %s by %s", id, r.Header.Get("Remote-User"))
	b := familyHead(r, cfg, "Aufträge")
	b.WriteString(neuerAuftragStyle + "<h1>Auftrag angelegt</h1><p role=status>Die Karte liegt in der Besprechung. Die Box antwortet dir dort, sobald du sie öffnest.</p>" +
		`<p><a class=knopf href="` + html.EscapeString(strings.TrimRight(cfg.PublicURL, "/")+"/auftraege/"+id) + `">In der Homes-App öffnen</a></p>`)
	writePage(w, http.StatusOK, b)
}

// neuerAuftragSeite is the field with text, and problem above it when there is one.
func neuerAuftragSeite(w http.ResponseWriter, r *http.Request, cfg StartConfig, code int, text, problem string) {
	b := familyHead(r, cfg, "Aufträge")
	b.WriteString(neuerAuftragStyle + `<h1>Neuer Auftrag</h1>`)
	if problem != "" {
		b.WriteString(`<p class=problem role=alert>` + html.EscapeString(problem) + `</p>`)
	}
	b.WriteString(`<form class=neuauftrag method=post action=` + NeuerAuftragPath + `><label for=text>Worum soll es gehen?</label>` +
		`<textarea id=text name=text maxlength=` + strconv.Itoa(neuerAuftragGrenze) + `>` + html.EscapeString(kuerzen(text, neuerAuftragGrenze)) + `</textarea>` +
		`<button data-laeuft="Legt an …">Auftrag anlegen</button></form>` +
		`<p>Die Karte kommt in die Besprechung: die Box antwortet dir, und weiter geht das Gespräch in der Homes-App.</p>`)
	writePage(w, code, b)
}

const neuerAuftragStyle = `<style>.neuauftrag textarea{width:100%;min-height:14rem;padding:10px 14px;line-height:1.45;resize:vertical}.neuauftrag button{margin:12px 0 0;min-height:44px}.neuauftrag button:disabled{opacity:.6}` +
	`.problem{padding:12px 14px;background:var(--bad-soft);border-radius:14px}a.knopf{display:inline-flex;align-items:center;min-height:44px;padding:0 18px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-weight:600;text-decoration:none}</style>`

// kuerzen cuts s to n characters, with „…“ where it cut.
func kuerzen(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}
