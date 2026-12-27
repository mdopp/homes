package pages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/paperless"
	"github.com/mdopp/homes/internal/texte"
)

// Dokumente as the app's own screen (owner 2026-12-26): the documents filed
// last or found, what narrows them, and the scanner. A document itself opens
// in Paperless; one is put in by /napi/upload.
type (
	doAntwort struct {
		Dokumente []doZeile `json:"dokumente"`
		Suche     string    `json:"suche,omitempty"`   // what was typed
		Hinweis   string    `json:"hinweis,omitempty"` // why there is nothing, or no link
		Teile     []doTeil  `json:"teile,omitempty"`   // what narrows the list, unasked only
		Ablegen   bool      `json:"ablegen,omitempty"`
		Scan      *doScan   `json:"scan,omitempty"`
		Wege      []fdZeile `json:"wege,omitempty"` // an admin's scans nobody could be given (seite_app.go)
		Mail      []doMail  `json:"mail,omitempty"` // where a document is sent by mail; unasked only
		Satz      string    `json:"satz,omitempty"`
		Tut       string    `json:"tut,omitempty"` // the order given, and when: asked with them, the answer says what came of it
		Seit      int64     `json:"seit,omitempty"`
	}
	doZeile struct {
		Titel string `json:"titel"`
		Text  string `json:"text,omitempty"`
		Link  string `json:"link,omitempty"`
	}
	doMail struct {
		Text    string `json:"text"`
		Adresse string `json:"adresse"`
	}
	doTeil struct {
		Titel string   `json:"titel"`
		Wahl  []doWahl `json:"wahl"`
	}
	// doWahl asks again with Feld=Wert.
	doWahl struct {
		Wort string `json:"wort"`
		Feld string `json:"feld"`
		Wert string `json:"wert"`
	}
	doScan struct {
		Titel  string   `json:"titel"`
		Text   string   `json:"text,omitempty"`
		Laeuft bool     `json:"laeuft,omitempty"` // moves on by itself: ask again
		Tun    []doKnop `json:"tun,omitempty"`
		Eins   bool     `json:"eins,omitempty"` // a stack can be one document
	}
	doKnop struct {
		Wort string `json:"wort"`
		Tun  string `json:"tun"`
	}
	doFrage struct{ Tun, Fuer, Wie, Titel string }
)

const maxAppDokumente = 10

// DokumenteApp answers /napi/dokumente for the device's person: GET with
// the page's own q, bereich, typ, person, nur; POST an order to the scanner.
func DokumenteApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	return func(w http.ResponseWriter, r *http.Request, person string) {
		r = alsPerson(r, cfg, person)
		satz, tut := "", ""
		now, _ := cfg.clock()
		if r.Method == http.MethodPost {
			var f doFrage
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&f) != nil || !scanDoes[f.Tun] || cfg.Laib == nil {
				fdSagen(w, http.StatusBadRequest, map[string]string{"fehler": "Das geht hier nicht."})
				return
			}
			cfg.Usage.Count("scannen." + f.Tun)
			von, fuer := person, ""
			if !scanPerson.MatchString(von) {
				von = ""
			}
			if f.Tun == "start" && f.Fuer == "mich" {
				fuer = von
			}
			r.PostForm = url.Values{"wie": {f.Wie}, "titel": {f.Titel}} // as the page's form says it
			if code, say := passOn(r, cfg, f.Tun, von, fuer); say != "" {
				fdSagen(w, code, map[string]string{"fehler": say})
				return
			}
			satz = map[string]string{"abschliessen": "Wird abgelegt, wie es ist.", "verwerfen": "Verworfen."}[f.Tun]
			if stackOrder[f.Tun] {
				tut = f.Tun
				q := r.URL.Query()
				q.Set("tut", tut)
				q.Set("seit", fmt.Sprint(now.Unix()))
				r.URL.RawQuery = q.Encode()
			}
		}
		out := doListe(r, cfg)
		out.Satz = satz
		if tut != "" {
			out.Tut, out.Seit = tut, now.Unix()
		}
		fdSagen(w, http.StatusOK, out)
	}
}

func doListe(r *http.Request, cfg StartConfig) doAntwort {
	out := doAntwort{Dokumente: []doZeile{}, Ablegen: cfg.Ablage != nil}
	s := dokSucheAus(r)
	out.Suche = s.q
	alles := s == dokSuche{}
	if alles {
		out.Scan = scanApp(r, cfg, readScan(r, cfg))
		if seitenArten()[seiteScans].da(r, cfg) {
			if n := offeneScans(cfg.Zuordnen); n > 0 {
				out.Wege = []fdZeile{{Titel: "Wem gehört dieser Scan?", Text: texte.Anzahl(n, "Dokument wartet", "Dokumente warten"), Knoepfe: []fdKnopf{saSeite("Zuordnen", seiteScans, "")}}}
			}
		}
		if i := strings.LastIndex(cfg.DocumentsMail, "@"); i > 0 { // one's own first, as on the page
			out.Mail = []doMail{{"Deine Dokumente", strings.ToLower(r.Header.Get("Remote-User")) + "+doc" + cfg.DocumentsMail[i:]}, {"Für den Haushalt", cfg.DocumentsMail}}
		}
	}
	if cfg.Docs == nil {
		return out
	}
	jetzt, loc := cfg.clock()
	sp := texte.Von(r)
	opens := cfg.paperlessOpens(r)
	link := func(id int) string {
		if !opens {
			return ""
		}
		return cfg.Docs.Page(id)
	}
	var err error
	if alles {
		var docs []paperless.Doc
		var o *paperless.Ordnung
		var oErr error
		fetch(r, func(ctx context.Context) { docs, err = cfg.Docs.Recent(ctx, maxAppDokumente) }, func(ctx context.Context) { o, oErr = cfg.Docs.Ordnung(ctx) })
		logErrs("dokumente app", map[string]error{"order": oErr})
		for _, d := range docs {
			wann := ""
			if !d.Added.IsZero() {
				wann = "abgelegt " + dayWord(d.Added, jetzt, loc)
			}
			out.Dokumente = append(out.Dokumente, doZeile{summary(d.Title), strings.Trim(d.Correspondent+" · "+wann, " ·"), link(d.ID)})
		}
		if oErr == nil {
			out.Teile = doTeile(sp, o)
		}
	} else {
		var es []paperless.Eintrag
		fetch(r, func(ctx context.Context) { es, err = cfg.Docs.Finde(ctx, s.filter(jetzt)) })
		for _, e := range es {
			titel, text := dokZeile(e, s.nur, loc)
			out.Dokumente = append(out.Dokumente, doZeile{titel, text, link(e.ID)})
		}
	}
	logErrs("dokumente app", map[string]error{"paperless": err})
	switch {
	case err != nil:
		out.Hinweis = sp.T("dok.fehler")
	case len(out.Dokumente) == 0 && s.q != "":
		out.Hinweis = fmt.Sprintf(sp.T(texte.SucheKeine), s.q)
	case len(out.Dokumente) == 0:
		out.Hinweis = sp.T("dok.leer")
	case cfg.paperless().Set() && !opens:
		out.Hinweis = saysPaperlessLAN
	case len(out.Dokumente) == dokMax:
		out.Hinweis = fmt.Sprintf(sp.T("dok.mehr"), dokMax)
	}
	return out
}

func doTeile(sp texte.Sprache, o *paperless.Ordnung) (out []doTeil) {
	teil := func(titel string, w []doWahl) {
		if len(w) > 0 {
			out = append(out, doTeil{titel, w})
		}
	}
	teil("Schnell gefunden", []doWahl{{sp.T("dok.versicherungen"), "nur", "versicherungen"}, {sp.T("dok.garantie"), "nur", "garantie"}})
	var b, t, p []doWahl
	for _, g := range o.Bereiche {
		b = append(b, doWahl{fmt.Sprintf("%s (%d)", g.Name, g.Anzahl), "bereich", g.Name})
	}
	for _, g := range o.Typen {
		t = append(t, doWahl{fmt.Sprintf("%s (%d)", g.Name, g.Anzahl), "typ", g.Name})
	}
	for _, x := range o.Personen {
		p = append(p, doWahl{x, "person", x})
	}
	teil("Bereich", b)
	teil("Art", t)
	teil("Für wen", p)
	return out
}

// scanApp is the scanner as the page says it: its state and what can be
// ordered now. nil: no scanner here, or it is not set up (an admin does
// that on the page).
func scanApp(r *http.Request, cfg StartConfig, s scanning) *doScan {
	if !s.on || errors.Is(s.err, laib.ErrNoScan) || errors.Is(s.err, laib.ErrNoTool) {
		return nil
	}
	if s.err != nil {
		logErrs("dokumente app", map[string]error{"scan": s.err})
		return &doScan{Titel: saysScanSilent}
	}
	st := s.st
	if !st.Scanner {
		return nil
	}
	if s.order.stackWaits() {
		return &doScan{Titel: scanRuns[s.order.do], Laeuft: true}
	}
	out := &doScan{Laeuft: s.moving()}
	out.Titel, out.Text = scanState(st)
	switch {
	case s.order.refused != "":
		out.Text = s.order.refused
	case s.order.late:
		out.Text = saysStackLate
	}
	rest := st.Zustand == "wartet-auf-rest" || st.Einzug == "wartet-auf-rest"
	switch {
	case rest && notYours(r, st):
		out.Text = saysStackOthers
	case rest:
		out.Tun = []doKnop{{"Weiter", "weiter"}, {"Abschließen", "abschliessen"}, {"Verwerfen", "verwerfen"}}
	case st.Einzug == "frei", st.Einzug == "" && slices.Contains([]string{"bereit", "fertig", "fehler"}, st.Zustand):
		out.Tun = []doKnop{{"Stapel scannen", "start"}}
		out.Eins = st.Einzug == "frei" && cfg.Stapel != nil && slices.Contains(st.Kann, "wie")
	}
	return out
}
