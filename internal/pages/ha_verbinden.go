package pages

import (
	"errors"
	"html"
	"net/http"
	"net/url"
	"strings"

	"github.com/mdopp/homes/internal/haapp"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// HAVerbindenPfad is where a person, signed in to Homes, says that a user of
// Home Assistant is them (homes ADR 0014).
const HAVerbindenPfad = "/ha-verbinden"

// HAFremd answers who is nobody of Homes yet: a page asks for the one yes, in
// Homes itself, and goes on by itself after it.
func HAFremd(v *haapp.Verbunden, publicURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Remote-User-Id")
		if r.Method != http.MethodGet || r.URL.Path != "/" || id == "" {
			azFehler(w, http.StatusForbidden, "Homes weiß noch nicht, wer du bist. Öffne die Seite neu.")
			return
		}
		code, nonce := v.Code(id, oneLine(r.Header.Get("X-Remote-User-Display-Name"))), frageNonce()
		warum := "Dafür bestätigst du einmal, wer du bist. Danach geht es von allein."
		if r.Header.Get(haapp.Nummer) != "" && !v.Getrennt(r.Header.Get(haapp.Nummer)) { // signed in with the household's account: its list follows within minutes
			warum = "Du bist mit deinem Familienkonto angemeldet. Homes erkennt dich in ein paar Minuten von allein. Schneller geht es, wenn du es kurz bestätigst."
		}
		b := haKopf(w, r, nonce, "default-src 'none'; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'; connect-src 'self'; frame-ancestors 'self'; base-uri 'none'")
		b.WriteString(`<style>[data-schmal] .head{padding-left:48px}.los{display:inline-flex;align-items:center;min-height:var(--touch);padding:0 20px;border-radius:var(--radius-m);background:var(--accent);color:var(--accent-ink);font-weight:600;text-decoration:none}</style><header class=head><h1>Bist du das?</h1></header><main><p>Homes zeigt hier deine eigenen Notizen, Hörbücher und Kontakte. ` + warum + `</p>` +
			`<p><a class=los target=_blank rel=noopener href="` + html.EscapeString(strings.TrimRight(publicURL, "/")+HAVerbindenPfad+"?code="+url.QueryEscape(code)) + `">In Homes bestätigen</a></p>` +
			`<p id=stand role=status></p></main><script nonce="` + nonce + `">const s=setInterval(async()=>{try{const a=await fetch('napi/einkauf',{cache:'no-store'});if(a.status!==403){clearInterval(s);location.reload()}}catch(e){}},3000);` +
			`setTimeout(()=>{clearInterval(s);document.getElementById('stand').textContent='Das hat zu lange gedauert. Öffne die Seite neu, dann geht es noch einmal.'},6e5)</script>`)
		writePage(w, http.StatusOK, b)
	}
}

func haKopf(w http.ResponseWriter, r *http.Request, nonce, csp string) *strings.Builder {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", csp)
	return gastKopf(texte.Von(r), nonce, "Homes in Home Assistant")
}

// HAVerbinden is that yes, behind Homes' own login. Without a code it says
// whether the person is connected, and ends it.
func HAVerbinden(v *haapp.Verbunden) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wer, code := r.Header.Get("Remote-User"), r.FormValue("code")
		if r.Method == http.MethodPost {
			var err error
			if r.FormValue("tun") == "trennen" {
				err = v.Weg(wer)
			} else {
				err = v.Ja(code, wer)
			}
			switch {
			case errors.Is(err, haapp.ErrCode):
				haSagt(w, r, http.StatusGone, "Zu spät", "Die Anfrage ist abgelaufen. Öffne Homes in Home Assistant noch einmal.", "")
			case err != nil:
				protokoll.Printf("homes: ha: keeping who is who: %v", err)
				haSagt(w, r, http.StatusInternalServerError, "Nicht gespeichert", "Das hat gerade nicht geklappt. Versuch es gleich noch einmal.", "")
			case code == "":
				haSagt(w, r, http.StatusOK, "Getrennt", "Home Assistant zeigt deine Sachen aus Homes nicht mehr.", "")
			default:
				haSagt(w, r, http.StatusOK, "Fertig", "Du kannst diesen Tab schließen. In Home Assistant geht es von allein weiter.", "")
			}
			return
		}
		if code == "" {
			if v.Hat(wer) {
				haSagt(w, r, http.StatusOK, "Home Assistant kennt dich", "Dort siehst du deine eigenen Sachen aus Homes.", `<button name=tun value=trennen>Trennen</button>`)
			} else {
				haSagt(w, r, http.StatusOK, "Noch nicht verbunden", "Öffne in Home Assistant einen Punkt von Homes, zum Beispiel „Einkauf & Rezepte“. Dort geht es los.", "")
			}
			return
		}
		name, err := v.Zeig(code)
		if err != nil {
			haSagt(w, r, http.StatusGone, "Zu spät", "Die Anfrage ist abgelaufen. Öffne Homes in Home Assistant noch einmal.", "")
			return
		}
		haSagt(w, r, http.StatusOK, "Bist du das?", "In Home Assistant ist gerade „"+name+"“ angemeldet und möchte deine Sachen aus Homes sehen: Notizen, Hörbücher, Dokumente, Kontakte. Sag nur Ja, wenn du diese Seite eben selbst aus Home Assistant geöffnet hast. Hat dir jemand den Link geschickt, schließ sie einfach.",
			`<input type=hidden name=code value="`+html.EscapeString(code)+`"><button>Ja, das bin ich</button>`)
	}
}

// haSagt is one sentence and, with knopf, a form around it.
func haSagt(w http.ResponseWriter, r *http.Request, code int, titel, satz, knopf string) {
	b := haKopf(w, r, frageNonce(), "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	b.WriteString(`<header class=head><h1>` + html.EscapeString(titel) + `</h1></header><main><p>` + html.EscapeString(satz) + `</p>`)
	if knopf != "" {
		b.WriteString(`<form method=post action="` + HAVerbindenPfad + `">` + knopf + `</form>`)
	}
	b.WriteString(`</main>`)
	writePage(w, code, b)
}
