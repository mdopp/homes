package pages

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"

	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/podcasts"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/radio"
	"github.com/mdopp/homes/internal/texte"
	"github.com/mdopp/homes/internal/ueber"
)

// The music a guest chooses (owner 2026-12-26, homes ADR 0007 §2): a station
// of the house or a playlist the invitation names, on a speaker the
// invitation names. Nothing else of the collection is shown or played.

// What the guest's form asks for, next to gast.Darf's switches.
const (
	gastSender = "musik.sender"
	gastListe  = "musik.liste"
	gastFolge  = "musik.folge" // an episode; only the app starts one
	gastLieder = 200           // a speaker is given at once
)

// GastMusik is where it comes from. Radio may be nil: no stations; Listen
// (a person's playlists) too: none to pick.
type GastMusik struct {
	Boxen  *player.Lautsprecher
	Radio  *radio.Service
	Ueber  *ueber.Service    // nil: nobody is asked
	Pods   *podcasts.Service // nil: none to give
	Listen func(ctx context.Context, person string) ([]jellyfin.Playlist, error)
	Alles  func(ctx context.Context, person string) ([]jellyfin.Stueck, error) // every song the person's account sees; nil: not to be given
	Lieder func(ctx context.Context, ids []string) []jellyfin.Stueck           // the songs of a playlist; nil: the player says no song
	Bild   func(ctx context.Context, album string) ([]byte, error)             // a cover
	Welle  func(ctx context.Context, lied string) ([]byte, error)              // a song's loudness over its length
	Text   func(ctx context.Context, lied string) ([]jellyfin.Zeile, error)
	Ton    func(ctx context.Context, lied string, klein bool, bereich string) (*http.Response, error) // a song's sound, for the guest's own phone

	mu     sync.Mutex
	laeuft map[string]gastLauf  // by speaker
	covers map[string]gastCover // by invitation

	beginnt map[string]raumBeginn // by room: what its display asked for and does not play yet
	eigenes map[string]eigenes    // by person: what their own displays offer
}

// boxen are the speakers e lets the guest play on: invited themselves, or as
// the same device by another way (ha.Registry.Twins).
func (m *GastMusik) boxen(ctx context.Context, reg ha.Registry, e gast.Einladung) ([]player.Box, error) {
	alle, err := m.Boxen.MusikBoxen(ctx)
	return slices.DeleteFunc(alle, func(b player.Box) bool {
		if e.Erlaubt(b.ID, oneLine(b.Raum)) {
			return false
		}
		t := reg.Twins[b.ID]
		for id, z := range reg.Twins {
			if t != "" && z == t && strings.HasPrefix(id, "media_player.") && !reg.Hidden[id] && e.Erlaubt(id, oneLine(reg.Rooms[id])) {
				return false
			}
		}
		return true
	}), err
}

// sender are the house's stations; none that cannot be read.
func (m *GastMusik) sender(ctx context.Context) []radio.Sender {
	if m.Radio == nil {
		return nil
	}
	ss, err := m.Radio.Alle(ctx)
	logErrs("gast", map[string]error{"radio": err})
	return ss
}

// auswahl is what the guest may choose from: the speakers and the stations,
// the playlists being e's; no speaker without anything to play.
func (m *GastMusik) auswahl(ctx context.Context, reg ha.Registry, e gast.Einladung) (boxen []player.Box, ss []radio.Sender) {
	if m == nil || e.Musik.Leer() {
		return nil, nil
	}
	boxen, err := m.boxen(ctx, reg, e)
	logErrs("gast", map[string]error{"speakers": err})
	if e.Musik.Radio {
		ss = m.sender(ctx)
	}
	if len(ss) == 0 && !e.Musik.Lieder() && !e.Musik.Podcasts {
		return nil, nil
	}
	return boxen, ss
}

// podcasts are the ones person subscribed to; none that cannot be read.
func (m *GastMusik) podcasts(person string) []podcasts.Abo {
	if m == nil || m.Pods == nil {
		return nil
	}
	ps, err := m.Pods.Meine(person)
	logErrs("gaeste", map[string]error{"podcasts": err})
	return ps
}

// karte is the guest's choice, one closed part per speaker.
func (m *GastMusik) karte(ctx context.Context, sp texte.Sprache, reg ha.Registry, e gast.Einladung, path string) string {
	boxen, ss := m.auswahl(ctx, reg, e)
	if len(boxen) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<section class="karte gmusik"><h2>` + html.EscapeString(sp.T("gast.musik")) + `</h2>`)
	if e.Musik.Alles {
		b.WriteString(`<p class=k>` + html.EscapeString(sp.T("gast.musik.app")) + `</p>`)
	}
	if e.Musik.Podcasts {
		b.WriteString(`<p class=k>` + html.EscapeString(sp.T("gast.podcasts.app")) + `</p>`)
	}
	if len(ss)+len(e.Musik.Listen) == 0 {
		boxen = nil
	}
	for _, x := range boxen {
		b.WriteString(`<details><summary>` + html.EscapeString(fmt.Sprintf(sp.T("gast.musik.auf"), x.Name)) + `</summary>`)
		gruppe := func(titel texte.ID, tun string, n int, was func(int) (wert, name string)) {
			if n == 0 {
				return
			}
			b.WriteString(`<h3>` + html.EscapeString(sp.T(titel)) + `</h3><form method=post action="` + html.EscapeString(path) + `"><input type=hidden name=geraet value="` +
				html.EscapeString(x.ID) + `"><input type=hidden name=tun value=` + tun + `>`)
			for i := range n {
				wert, name := was(i)
				b.WriteString(`<button name=wert value="` + html.EscapeString(wert) + `" data-laeuft="` + html.EscapeString(sp.T("gast.musik.startet")) + `">` + html.EscapeString(name) + `</button>`)
			}
			b.WriteString(`</form>`)
		}
		gruppe("gast.musik.radio", gastSender, len(ss), func(i int) (string, string) { return ss[i].URL, ss[i].Name })
		gruppe("gast.musik.listen", gastListe, len(e.Musik.Listen), func(i int) (string, string) { return e.Musik.Listen[i].ID, e.Musik.Listen[i].Name })
		b.WriteString(`</details>`)
	}
	b.WriteString(`</section>`)
	return b.String()
}

// gastSpielen plays what the guest chose; the sentence to say when it did not ("": it plays).
func gastSpielen(r *http.Request, cfg StartConfig, e gast.Einladung, p gast.Person, box, tun, wert string) (int, texte.ID) {
	m, ctx := cfg.GastMusik, r.Context()
	if m == nil || tun == gastSender && !e.Musik.Radio ||
		tun == gastListe && !slices.ContainsFunc(e.Musik.Listen, func(l gast.Liste) bool { return l.ID == wert }) {
		return http.StatusForbidden, "gast.nicht"
	}
	reg, ok := cfg.HA.CachedRegistry(ctx)
	if !ok {
		return http.StatusBadGateway, "gast.fehler"
	}
	boxen, bErr := m.boxen(ctx, reg, e)
	switch {
	case bErr != nil:
		logErrs("gast", map[string]error{"speakers": bErr})
		return http.StatusBadGateway, "gast.fehler"
	case !slices.ContainsFunc(boxen, func(b player.Box) bool { return b.ID == box }):
		return http.StatusForbidden, "gast.nicht"
	}
	kontext, pErr := m.spielen(ctx, e, box, tun, wert)
	if pErr != nil {
		protokoll.Printf("homes: gast %s: %s on %s: %v", protokoll.Wort(e.ID), protokoll.Wort(tun), box, pErr)
		return http.StatusBadGateway, "gast.musik.nicht"
	}
	protokoll.Printf("homes: gast %s (%q) played %s on %s", protokoll.Wort(e.ID), e.Name, protokoll.Wort(tun), box) // not what
	cfg.Witness.Saw("gast-"+e.ID, "music_assistant.play_media", box, kontext)
	if err := cfg.Gaeste.Benutzt(e.ID, p.ID); err != nil {
		protokoll.Printf("homes: gast %s: counting the music: %v", protokoll.Wort(e.ID), err)
	}
	return 0, ""
}

var errGastWeg = errors.New("no longer there")

func (m *GastMusik) spielen(ctx context.Context, e gast.Einladung, box, tun, wert string) (kontext string, err error) {
	if tun == gastSender {
		if !slices.ContainsFunc(m.sender(ctx), func(s radio.Sender) bool { return s.URL == wert }) {
			return "", errGastWeg
		}
		if _, kontext, err = m.Boxen.Spielen(ctx, box, wert, 0, player.Worte{}); err == nil {
			m.Boxen.Gestartet(ctx, box, e.Name)
			m.merken(box, gastLauf{einladung: e.ID, tun: tun, wert: wert})
		}
		return kontext, err
	}
	if m.Listen == nil {
		return "", errGastWeg
	}
	ps, err := m.Listen(ctx, e.Von)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(ps, func(p jellyfin.Playlist) bool { return p.ID == wert })
	if i < 0 || len(ps[i].Lieder) == 0 {
		return "", errGastWeg
	}
	ids := ps[i].Lieder[:min(len(ps[i].Lieder), gastLieder)]
	if _, kontext, err = m.Boxen.MusikSpielen(ctx, box, ids, 0); err == nil && m.Lieder != nil {
		m.Boxen.Gestartet(ctx, box, e.Name)
		m.merken(box, gastLauf{einladung: e.ID, tun: tun, wert: wert, lieder: m.Lieder(ctx, ids)})
	}
	return kontext, err
}

// listen are the playlists person may hand to a guest: theirs with a song in it.
func (m *GastMusik) listen(ctx context.Context, person string) []jellyfin.Playlist {
	if m.Listen == nil {
		return nil
	}
	ps, err := m.Listen(ctx, person)
	logErrs("gaeste", map[string]error{"playlists": err})
	return slices.DeleteFunc(ps, func(p jellyfin.Playlist) bool { return len(p.Lieder) == 0 })
}

// gastWahl is one music choice of the invitation: the form's field, its value, its words.
type gastWahl struct {
	Feld string `json:"feld"`
	Wert string `json:"wert"`
	Text string `json:"text"`
}

// angebot is what person may let a guest choose.
func (m *GastMusik) angebot(ctx context.Context, sp texte.Sprache, person string) (out []gastWahl) {
	if m == nil {
		return nil
	}
	if m.Radio != nil {
		out = append(out, gastWahl{"musik", "radio", sp.T("gaeste.musik.radio")})
	}
	if m.Alles != nil {
		out = append(out, gastWahl{"musik", "alles", sp.T("gaeste.musik.alles")})
	}
	if len(m.podcasts(person)) > 0 {
		out = append(out, gastWahl{"musik", "podcasts", sp.T("gaeste.musik.podcasts")})
	}
	for _, p := range m.listen(ctx, person) {
		out = append(out, gastWahl{"liste", p.ID, fmt.Sprintf(sp.T("gaeste.musik.liste"), p.Name)})
	}
	return out
}

// wahl is the form's part „Welche Musik darf der Gast aussuchen?“; "" without any.
func (m *GastMusik) wahl(ctx context.Context, sp texte.Sprache, person string, form url.Values) string {
	var b strings.Builder
	for _, x := range m.angebot(ctx, sp, person) {
		an := map[bool]string{true: " checked"}[slices.Contains(form[x.Feld], x.Wert)]
		b.WriteString(`<label class=gwahl><input type=checkbox name=` + x.Feld + ` value="` + html.EscapeString(x.Wert) + `"` + an + `>` + html.EscapeString(x.Text) + `</label>`)
	}
	if b.Len() == 0 {
		return ""
	}
	return `<fieldset><legend>` + html.EscapeString(sp.T("gaeste.musik")) + `</legend><p class=k>` + html.EscapeString(sp.T("gaeste.musik.wo")) + `</p>` + b.String() + `</fieldset>`
}

// gewaehlt is the form's music for an invitation by person, or the sentence
// why not: a list that is not theirs, no speaker to play it on.
func (m *GastMusik) gewaehlt(ctx context.Context, person string, f url.Values) (gast.Musik, texte.ID) {
	var out gast.Musik
	if m == nil {
		return out, ""
	}
	out.Radio = m.Radio != nil && slices.Contains(f["musik"], "radio")
	out.Alles = m.Alles != nil && slices.Contains(f["musik"], "alles")
	out.Podcasts = slices.Contains(f["musik"], "podcasts") && len(m.podcasts(person)) > 0
	if ids := f["liste"]; len(ids) > 0 {
		for _, p := range m.listen(ctx, person) {
			if slices.Contains(ids, p.ID) {
				out.Listen = append(out.Listen, gast.Liste{ID: p.ID, Name: p.Name})
			}
		}
		if len(out.Listen) != len(ids) {
			return gast.Musik{}, "gaeste.fehler.liste"
		}
	}
	if out.Leer() {
		return out, ""
	}
	reg, _ := m.Boxen.HA.CachedRegistry(ctx)
	switch boxen, err := m.boxen(ctx, reg, gast.Einladung{Raeume: f["raum"], Geraete: f["geraet"]}); {
	case err != nil:
		return gast.Musik{}, "gaeste.ha-weg"
	case len(boxen) == 0:
		return gast.Musik{}, "gaeste.fehler.musik"
	}
	return out, ""
}
