package pages

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/plaetze"
	"github.com/mdopp/homes/internal/sauger"
	"github.com/mdopp/homes/internal/texte"
)

// The Hauskarte's pictures (owner 2026-12-18: „Grundriss hinzufügen“ per
// floor, „Foto machen“ per room), an admin's, as the rest of the map's
// setup: a floor's plan, laid on the robot's map by hand (owner
// 2026-12-20: „beide halbtransparent … per Finger drehen, zoomen und an die
// richtige Stelle ziehen“; a similarity: scale, rotation, offset, perhaps
// turned over), then shown over the map with the chip „Grundriss“; each
// room's photos. Kept on the box (package plaetze); the house's 3D world
// reads them from /hauskarte/daten later. Room height and stairs are no
// field (owner: „Raum Höhe und Treppe wird man doch auf den Fotos
// sehen“): they come from the photos, until then raumHoehe.

const (
	grundrissPfad      = HauskartePath + "/grundriss"
	raumFotoPfad       = HauskartePath + "/foto"
	HauskarteDatenPath = HauskartePath + "/daten" // the JSON for the 3D world
	raumHoehe          = 2.5                      // metres, until the photos say
)

var (
	errPDF       = errors.New("a PDF")
	errGeaendert = errors.New("floor, room or map changed")
)

// HauskarteBilder is /hauskarte/…: a plan or a photo (…/grundriss/<floor>.jpg,
// …/foto/<room>/<id>[.klein].jpg), the JSON (…/daten), an admin's change
// (POST …/grundriss, …/foto). Each an admin's.
func HauskarteBilder(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		plan := r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, grundrissPfad+"/") // a floor's plan is a layer of everyone's map (owner 2026-12-19)
		if !isAdmin(r) && !plan || cfg.Plaetze == nil || cfg.HA == nil {
			http.Error(w, "Fotos der Räume sieht und ändert ein Admin, Grundrisse ändert er.", http.StatusForbidden)
			return
		}
		if r.URL.Path == erkennenPfad {
			hauskarteErkennen(w, r, cfg)
			return
		}
		if r.Method == http.MethodPost {
			bilderAendern(w, r, cfg)
			return
		}
		if !showOnly(w, r, "Die Hauskarte") {
			return
		}
		if r.URL.Path == HauskarteDatenPath {
			hauskarteDaten(w, r, cfg)
			return
		}
		pfad, teile := "", strings.Split(strings.TrimPrefix(r.URL.Path, HauskartePath+"/"), "/")
		if e, ok := strings.CutSuffix(teile[len(teile)-1], ".jpg"); ok && len(teile) == 2 && teile[0] == "grundriss" && plaetze.Name(e) {
			pfad = cfg.Plaetze.GrundrissPfad(e)
		} else if ok && len(teile) == 3 && teile[0] == "foto" {
			id, klein := strings.CutSuffix(e, ".klein")
			pfad = cfg.Plaetze.FotoPfad(teile[1], id, klein)
		}
		if pfad == "" {
			missing{http.StatusNotFound, saysNoSuchPage, "Nicht gefunden", HauskartePath, texte.Von(r).T(texte.Hauskarte)}.write(w, r, cfg)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "private, max-age=86400") // a photo's name never changes; a plan's address carries when it came
		http.ServeFile(w, r, pfad)
	}
}

// datenEtage is one floor in /hauskarte/daten: its plan (none: null) and
// where it is served, its rooms with their photos' ids.
type datenEtage struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Grundriss *plaetze.Grundriss `json:"grundriss"`
	Bild      string             `json:"bild,omitempty"`
	Raeume    []map[string]any   `json:"raeume"`
}

// hauskarteDaten is the pictures as the 3D world reads them: per floor in
// HA's order the plan and its alignment, per room its photos' ids (the
// photo at raumFotoPfad/<room>/<id>.jpg); the rooms of no floor last.
func hauskarteDaten(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	reg, ok := cfg.HA.CachedRegistry(ctx)
	gs, err := cfg.Plaetze.Grundrisse()
	if !ok || err != nil {
		log.Printf("homes: hauskarte daten: registry %v, plans %v", ok, err)
		http.Error(w, saysNoHouse, http.StatusServiceUnavailable)
		return
	}
	etagen := append([]ha.Floor{}, reg.Floors...)
	etagen = append(etagen, ha.Floor{})
	out := make([]datenEtage, 0, len(etagen))
	for _, f := range etagen {
		d := datenEtage{ID: f.ID, Name: f.Name, Raeume: []map[string]any{}}
		if g, ok := gs[f.ID]; ok {
			d.Grundriss, d.Bild = &g, grundrissBild(f.ID, g)
		}
		for _, id := range nachName(areaNamen(reg)) {
			if fl := reg.AreaFloors[id]; fl == f.ID || f.ID == "" && !(etagenBlick{reg: reg}).gibt(fl) {
				fotos, err := cfg.Plaetze.Fotos(id)
				if err != nil {
					log.Printf("homes: hauskarte daten: photos of %s: %v", id, err)
				}
				d.Raeume = append(d.Raeume, map[string]any{"id": id, "name": areaNamen(reg)[id], "fotos": append([]string{}, fotos...)})
			}
		}
		if f.ID != "" || len(d.Raeume) > 0 {
			out = append(out, d)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"raumhoehe_m": raumHoehe, "foto": raumFotoPfad + "/{raum}/{id}.jpg", "etagen": out})
}

// grundrissBild is where floor's plan is served, its address changing with each new one.
func grundrissBild(etage string, g plaetze.Grundriss) string {
	return grundrissPfad + "/" + etage + ".jpg?v=" + strconv.FormatInt(g.Stand.Unix(), 10)
}

// bilderAendern is an admin's change from Homes' own page: a plan (none,
// tun=weg, tun=ausrichten) or a photo (none, tun=weg); then the page
// again, saying what happened. Each refusal is a sentence: a PDF, a
// picture Homes cannot read, too large, a room full, a floor, room or map
// gone since the page was drawn, the file not written.
func bilderAendern(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	sp := texte.Von(r)
	if !fromHomes(r) {
		http.Error(w, "Grundrisse und Fotos ändert ein Admin, auf Homes' eigener Seite.", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, plaetze.BildBytes+64<<10)
	if err := r.ParseMultipartForm(plaetze.BildBytes + 64<<10); err != nil && !errors.Is(err, http.ErrNotMultipart) {
		http.Error(w, sp.T(texte.HauskarteBildGross), http.StatusRequestEntityTooLarge)
		return
	}
	var reg ha.Registry
	var ok bool
	fetch(r, func(ctx context.Context) { reg, ok = cfg.HA.CachedRegistry(ctx) })
	if !ok {
		http.Error(w, saysNoHouse, http.StatusServiceUnavailable)
		return
	}
	etage, raum, tun := r.FormValue("etage"), r.FormValue("raum"), r.FormValue("tun")
	ziel := url.Values{"etage": {etage}, "gemacht": {tun}}
	var err error
	switch {
	case r.URL.Path == grundrissPfad && tun != "weg" && !(etagenBlick{reg: reg}).gibt(etage),
		r.URL.Path == raumFotoPfad && tun != "weg" && areaNamen(reg)[raum] == "":
		err = errGeaendert
	case r.URL.Path == grundrissPfad && tun == "weg":
		err = cfg.Plaetze.GrundrissWeg(etage)
	case r.URL.Path == grundrissPfad && tun == "ausrichten":
		err = grundrissAusrichten(r, cfg, reg, etage)
		ziel.Set("grundriss", "1")
	case r.URL.Path == grundrissPfad:
		var b []byte
		if b, err = hochgeladen(r); err == nil {
			err = cfg.Plaetze.GrundrissSetzen(etage, b, cfg.jetzt())
		}
		ziel.Set("gemacht", "grundriss")
	case r.URL.Path == raumFotoPfad && tun == "weg":
		err = cfg.Plaetze.FotoWeg(raum, r.FormValue("id"))
		ziel.Set("raum", raum)
	case r.URL.Path == raumFotoPfad:
		var b []byte
		if b, err = hochgeladen(r); err == nil {
			_, err = cfg.Plaetze.FotoSetzen(raum, b, cfg.jetzt())
		}
		ziel.Set("gemacht", "foto")
		ziel.Set("raum", raum)
	default:
		http.NotFound(w, r)
		return
	}
	if code, satz := bildFehler(sp, err); code != 0 {
		log.Printf("homes: hauskarte %s %q floor %q room %q: %v", r.URL.Path, tun, etage, raum, err)
		http.Error(w, satz, code)
		return
	}
	log.Printf("homes: hauskarte %s %q floor %q room %q by %s", r.URL.Path, tun, etage, raum, r.Header.Get("Remote-User"))
	http.Redirect(w, r, hauskarteZurueck(r, ziel, "#grundriss"), http.StatusSeeOther)
}

// hochgeladen is the form's file „datei“; none, one too large or a PDF is an error.
func hochgeladen(r *http.Request) ([]byte, error) {
	f, _, err := r.FormFile("datei")
	if err != nil {
		return nil, kontaktantwort.ErrFoto
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, plaetze.BildBytes+1))
	switch {
	case err != nil || len(b) > plaetze.BildBytes:
		return nil, kontaktantwort.ErrFoto
	case bytes.HasPrefix(b, []byte("%PDF")):
		return nil, errPDF
	}
	return b, nil
}

// bildFehler is an error's status and the sentence a person reads; 0 for none.
func bildFehler(sp texte.Sprache, err error) (int, string) {
	switch {
	case err == nil:
		return 0, ""
	case errors.Is(err, errPDF):
		return http.StatusUnsupportedMediaType, sp.T(texte.HauskarteGrundrissPDF)
	case errors.Is(err, kontaktantwort.ErrFoto):
		return http.StatusUnsupportedMediaType, sp.T(texte.HauskarteBildUnlesbar)
	case errors.Is(err, plaetze.ErrFull):
		return http.StatusConflict, fmt.Sprintf(sp.T(texte.HauskarteFotoVoll), plaetze.MaxFotos)
	case errors.Is(err, errGeaendert), errors.Is(err, plaetze.ErrName), errors.Is(err, plaetze.ErrKeinGrundriss):
		return http.StatusConflict, sp.T(texte.HauskarteBildGeaendert)
	}
	return http.StatusBadGateway, sp.T(texte.HauskarteBildFehler)
}

// grundrissAusrichten keeps the alignment of etage's plan on the map the
// page showed (sauger, karte) as the page laid it: s, w, x, y and spiegel
// as plaetze.Ausrichtung has them, seite the map picture's height per
// width as it was shown. A value no hand could have made (no size, a
// place far off the map, not a number) is refused as a changed page.
func grundrissAusrichten(r *http.Request, cfg StartConfig, reg ha.Registry, etage string) error {
	var states []ha.State
	var err error
	fetch(r, func(ctx context.Context) { states, err = cfg.HA.States(ctx) })
	v, found := sauger.Of(texte.Von(r), states, reg, r.FormValue("sauger"), cfg.jetzt())
	gs, gerr := cfg.Plaetze.Grundrisse()
	if err != nil || gerr != nil {
		return errors.Join(err, gerr)
	}
	if _, hat := gs[etage]; !found || !hat || v.AktiveKarte.State != r.FormValue("karte") || !neueEtagen(reg, cfg.Plaetze, []sauger.Sauger{v}, etage).zeigt(v) {
		return errGeaendert
	}
	z := map[string]float64{}
	for _, n := range []string{"s", "w", "x", "y", "seite"} {
		f, ferr := strconv.ParseFloat(r.FormValue(n), 64)
		if ferr != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return errGeaendert
		}
		z[n] = f
	}
	if !(z["s"] > 0.01 && z["s"] < 100) || !(z["seite"] > 0.05 && z["seite"] < 20) || math.Abs(z["x"]) > 10 || math.Abs(z["y"]) > 10*z["seite"] || math.Abs(z["w"]) > 100 {
		return errGeaendert
	}
	return cfg.Plaetze.Ausrichten(etage, plaetze.Ausrichtung{Sauger: v.Vacuum.EntityID, Karte: v.AktiveKarte.State, S: z["s"], W: math.Remainder(z["w"], 2*math.Pi),
		X: z["x"], Y: z["y"], Seite: z["seite"], Spiegel: r.FormValue("spiegel") == "1"})
}

// etagenKarte is the robot whose loaded map is on the floor shown; false for none.
func etagenKarte(e etagenBlick, vs []sauger.Sauger) (sauger.Sauger, bool) {
	for _, v := range vs {
		if v.Karte != "" && e.zeigt(v) {
			return v, true
		}
	}
	return sauger.Sauger{}, false
}

// ausrichtungHier says a was made on one of the floor shown's maps.
func ausrichtungHier(e etagenBlick, vs []sauger.Sauger, a plaetze.Ausrichtung) bool {
	i := slices.IndexFunc(vs, func(v sauger.Sauger) bool { return v.Vacuum.EntityID == a.Sauger })
	return i >= 0 && e.von(vs[i], a.Karte) == e.etage
}

// liegtAuf says the plan g is aligned on v's loaded map.
func liegtAuf(g plaetze.Grundriss, v sauger.Sauger) bool {
	return g.Ausrichtung != nil && g.Ausrichtung.Sauger == v.Vacuum.EntityID && g.Ausrichtung.Karte == v.AktiveKarte.State
}

// grundrissTeil is the edit mode's floor plan: „Grundriss hinzufügen“, or
// the plan with whether it lies on the map, „Auf die Karte legen“,
// „Grundriss ändern“ and „Grundriss entfernen“.
func grundrissTeil(cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger) string {
	if e.etage == "" {
		return ""
	}
	esc := html.EscapeString
	gs, err := cfg.Plaetze.Grundrisse()
	if err != nil {
		log.Printf("homes: hauskarte: plans: %v", err)
	}
	g, hat := gs[e.etage]
	v, karte := etagenKarte(e, vs)
	var b strings.Builder
	b.WriteString(`<section class="karte grundriss" id=grundriss><h2>` + esc(sp.T(texte.HauskarteGrundriss)) + `</h2>`)
	felder := verborgen("etage", e.etage) + verborgen("ordnen", "1")
	if !hat {
		return b.String() + `<p class=k>` + esc(sp.T(texte.HauskarteGrundrissHinweis)) + `</p>` + bildForm(sp, grundrissPfad, texte.HauskarteGrundrissHinzu, felder, false) + `</section>`
	}
	b.WriteString(`<img class=grundriss-bild src="` + esc(grundrissBild(e.etage, g)) + `" alt="` + esc(fmt.Sprintf(sp.T(texte.HauskarteGrundrissAlt), e.name(e.etage))) + `">`)
	anders := g.Ausrichtung != nil && !ausrichtungHier(e, vs, *g.Ausrichtung)
	switch {
	case anders: // laid on a map that is not this floor's (owner 2026-12-18)
		b.WriteString(`<p class=k role=status>` + esc(fmt.Sprintf(sp.T(texte.HauskarteGrundrissAndereKarte), karteNennen(sp, g.Ausrichtung.Karte))) + `</p>`)
	case !karte:
		b.WriteString(`<p class=k>` + esc(sp.T(texte.HauskarteGrundrissOhneKarte)) + `</p>`)
	case liegtAuf(g, v):
		b.WriteString(`<p class=k>` + esc(fmt.Sprintf(sp.T(texte.HauskarteGrundrissLiegt), v.Name())) + `</p>`)
	default:
		b.WriteString(`<p class=k>` + esc(fmt.Sprintf(sp.T(texte.HauskarteGrundrissLose), v.Name())) + `</p>`)
	}
	if karte {
		b.WriteString(`<p><a class=knopf href="` + esc(HauskartePath+"?ausrichten=1&"+e.q()) + `">` + esc(sp.T(map[bool]texte.ID{true: texte.HauskarteNeuAusrichten, false: texte.HauskarteAusrichten}[anders])) + `</a></p>`)
	}
	b.WriteString(bildForm(sp, grundrissPfad, texte.HauskarteGrundrissAendern, felder, false) + `<form method=post action=` + grundrissPfad + ` data-frage="` +
		esc(sp.T(texte.HauskarteGrundrissFrage)) + `">` + felder + verborgen("tun", "weg") + `<button class="zweit gefahr" data-laeuft="` + esc(sp.T(texte.HauskarteLoescht)) + `">` +
		esc(sp.T(texte.HauskarteGrundrissEntfernen)) + `</button></form></section>`)
	return b.String()
}

// verborgen is a hidden field.
func verborgen(name, wert string) string {
	return `<input type=hidden name=` + name + ` value="` + html.EscapeString(wert) + `">`
}

// bildForm is a picture's upload: a button that opens the picker (the
// camera with kamera), the picture made smaller in the browser and sent
// at once (bilderSkript), „Lädt hoch …“ meanwhile.
func bildForm(sp texte.Sprache, action string, wort texte.ID, felder string, kamera bool) string {
	esc := html.EscapeString
	return `<form class=bild-laden method=post enctype=multipart/form-data action=` + action + `>` + felder + `<label class=knopf>` + esc(sp.T(wort)) +
		`<input type=file name=datei required data-bild accept="` + map[bool]string{true: `image/*" capture=environment`, false: `image/*,application/pdf"`}[kamera] +
		` data-pdf="` + esc(sp.T(texte.HauskarteGrundrissPDF)) + `" data-verkleinert="` + esc(sp.T(texte.HauskarteVerkleinert)) + `"></label><button hidden data-laeuft="` +
		esc(sp.T(texte.HauskarteLaedtHoch)) + `">` + esc(sp.T(texte.HauskarteHochladen)) + `</button><p class="k bild-stand" role=status></p></form>`
}

// grundrissAusrichtenTeil is laying the floor's plan on the robot's map
// by hand: the map underneath, the plan over it half seen through, one
// finger drags it, two scale and turn it (a mouse: drag, wheel, shift and
// wheel), fine buttons for a degree and a percent, „Spiegeln“; it starts
// where it lies on this map, else fitted into the map and centred. The
// values go with Speichern; Abbrechen is the edit mode again. Without a
// plan or a map on the floor, the floor as usual.
func grundrissAusrichtenTeil(r *http.Request, cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger, states []ha.State) (string, bool) {
	if r.URL.Query().Get("ausrichten") == "" || !isAdmin(r) || cfg.Plaetze == nil {
		return "", false
	}
	gs, _ := cfg.Plaetze.Grundrisse()
	g, hat := gs[e.etage]
	v, karte := etagenKarte(e, vs)
	if !hat || !karte || g.Breite < 1 {
		return "", false
	}
	esc := html.EscapeString
	start := ""
	if a := g.Ausrichtung; liegtAuf(g, v) {
		start = ` data-s="` + koord(a.S) + `" data-w="` + koord(a.W) + `" data-x="` + koord(a.X) + `" data-y="` + koord(a.Y) + `" data-spiegel="` + map[bool]string{true: "1"}[a.Spiegel] + `"`
	}
	fein := func(attr string, wort texte.ID, zeichen string) string {
		return `<button type=button class=zweit ` + attr + ` aria-label="` + esc(sp.T(wort)) + `">` + zeichen + `</button>`
	}
	var b strings.Builder
	b.WriteString(`<section class="karte ausrichten" id=ausrichten><h2>` + esc(sp.T(texte.HauskarteAusrichten)) + `</h2><p class=k>` +
		esc(fmt.Sprintf(sp.T(texte.HauskarteAusrichtenHinweis), v.Name())) + `</p><div class=ausrichten-feld data-h="` + koord(float64(g.Hoehe)/float64(g.Breite)) + `"` + start +
		` data-ohne-karte="` + esc(fmt.Sprintf(sp.T(texte.HauskarteAusrichtenOhneKarte), v.Name())) + `"><img class=ausrichten-karte src="` + esc(karteBild(v, states)) + `" alt="` +
		esc(fmt.Sprintf(sp.T(texte.SaugerKarteAlt), v.Name())) + `" draggable=false><img class=ausrichten-plan src="` + esc(grundrissBild(e.etage, g)) + `" alt="` +
		esc(fmt.Sprintf(sp.T(texte.HauskarteGrundrissAlt), e.name(e.etage))) + `" draggable=false hidden></div><label class=deckkraft><span>` + esc(sp.T(texte.HauskarteKarteDeutlicher)) +
		`</span><input type=range min=10 max=90 step=5 value=50 aria-label="` + esc(sp.T(texte.HauskarteGrundrissDeutlicher)) + `"><span>` + esc(sp.T(texte.HauskarteGrundrissDeutlicher)) +
		`</span></label><div class=fein>` + fein("data-dreh=-1", texte.HauskarteDrehenLinks, "↺ 1°") + fein("data-dreh=1", texte.HauskarteDrehenRechts, "↻ 1°") +
		fein("data-mass=-1", texte.HauskarteKleiner, "− 1 %") + fein("data-mass=1", texte.HauskarteGroesser, "+ 1 %") +
		`<button type=button class=zweit data-spiegeln aria-pressed=false>` + esc(sp.T(texte.HauskarteSpiegeln)) + `</button></div><p class=ausrichten-stand role=status></p><form method=post action=` + grundrissPfad + `>` +
		verborgen("tun", "ausrichten") + verborgen("etage", e.etage) + verborgen("sauger", v.Vacuum.EntityID) + verborgen("karte", v.AktiveKarte.State))
	for _, n := range []string{"s", "w", "x", "y", "seite", "spiegel"} {
		b.WriteString(verborgen(n, ""))
	}
	b.WriteString(`<div class=knoepfe><button disabled data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` + esc(sp.T(texte.RaeumeSpeichern)) + `</button><a class=abbrechen href="` +
		esc(e.pfad("ordnen=1")+"#grundriss") + `">` + esc(sp.T(texte.HauskarteAusrichtenAbbrechen)) + `</a></div></form></section>`)
	return b.String(), true
}

// grundrissEbene adds the plan to the map's layers when it lies on v's
// loaded map: its segment „Grundriss“, and while it is on, the plan placed by
// its alignment (in units of the layer's width: cqw).
func grundrissEbene(r *http.Request, cfg StartConfig, sp texte.Sprache, v sauger.Sauger, e etagenBlick, w wlanTeil) wlanTeil {
	gs, _ := cfg.Plaetze.Grundrisse()
	g, hat := gs[e.etage]
	if e.etage == "" || !hat || !liegtAuf(g, v) {
		return w
	}
	w.grundriss = true
	if a := g.Ausrichtung; r.URL.Query().Get("grundriss") != "" {
		w.plan = `<div class="ebene grundriss"><img src="` + html.EscapeString(grundrissBild(e.etage, g)) + `" alt="" style="transform:translate(` + koord(a.X*100) + `cqw,` +
			koord(a.Y*100) + `cqw) rotate(` + koord(a.W) + `rad) scale(` + koord(a.S) + `,` + koord(map[bool]float64{true: -a.S, false: a.S}[a.Spiegel]) + `)"></div>`
	}
	return w
}

// bilderSkript: a picture chosen is made at most 2048 pixels on its longer
// side, a JPEG, turned as the camera held it, and sent at once (a PDF is
// refused with its sentence); a map's tile taken at once, „Speichert …“
// meanwhile; laying the plan on the map (ausrichtenSkript).
const bilderSkript = `<script>(function(){document.querySelectorAll('input[data-bild]').forEach(function(i){i.addEventListener('change',function(){var f=i.form,st=f.querySelector('.bild-stand'),b=f.querySelector('button'),w=b.textContent,x=i.files&&i.files[0];
st.textContent='';st.classList.remove('bad');if(!x)return;if(/pdf$/i.test(x.type)||/\.pdf$/i.test(x.name)){i.value='';st.textContent=i.dataset.pdf;st.classList.add('bad');return}
b.hidden=false;b.disabled=true;b.textContent=i.dataset.verkleinert;function los(){b.disabled=false;b.textContent=w;f.requestSubmit()}if(!window.createImageBitmap||!window.DataTransfer)return los();
createImageBitmap(x,{imageOrientation:'from-image'}).then(function(bm){var k=Math.min(1,2048/Math.max(bm.width,bm.height)),c=document.createElement('canvas'),g;c.width=Math.max(1,Math.round(bm.width*k));c.height=Math.max(1,Math.round(bm.height*k));
g=c.getContext('2d');g.fillStyle='white';g.fillRect(0,0,c.width,c.height);g.drawImage(bm,0,0,c.width,c.height);return new Promise(function(ok){c.toBlob(ok,'image/jpeg',0.88)})})
.then(function(bl){if(!bl)return;var d=new DataTransfer();d.items.add(new File([bl],'bild.jpg',{type:'image/jpeg'}));i.files=d.files},function(){}).then(los)})});
document.querySelectorAll('input[data-nimmt]').forEach(function(i){i.addEventListener('change',function(){var st=i.form.querySelector('.bild-stand');if(st)st.textContent=i.dataset.nimmt;i.form.requestSubmit()})});
` + ausrichtenSkript + `})()</script>`

// ausrichtenSkript lays the plan on the map by hand. The plan's place is
// A·p + T on the map (p the plan's point in its widths, turned over to
// conj(p) with m; A = s·e^(iw); T = (x, y); all in the map's widths, the
// CSS transform of the plan's picture as wide as the map): a finger moves
// T, two fingers (or the wheel, with shift turning) take the similarity
// of their old pair to their new one, the fine buttons turn and scale
// about the plan's middle, Spiegeln turns it over left to right about its
// middle. Each change fills the form's fields and says itself to the
// console as [ausrichten] {ereignis, s, w, x, y, spiegel}.
const ausrichtenSkript = `var s=document.getElementById('ausrichten');if(!s)return;var feld=s.querySelector('.ausrichten-feld'),karte=feld.querySelector('.ausrichten-karte'),plan=feld.querySelector('.ausrichten-plan'),
f=s.querySelector('form'),ok=f.querySelector('button:not([type])'),st=s.querySelector('.ausrichten-stand'),spb=s.querySelector('[data-spiegeln]'),d=feld.dataset,h=+d.h,
z={s:+d.s,w:+d.w||0,x:+d.x||0,y:+d.y||0,m:d.spiegel==='1'},da=false,fs={};
function mal(a,b){return[a[0]*b[0]-a[1]*b[1],a[0]*b[1]+a[1]*b[0]]}function durch(a,b){var n=b[0]*b[0]+b[1]*b[1];return[(a[0]*b[0]+a[1]*b[1])/n,(a[1]*b[0]-a[0]*b[1])/n]}
function A(){return[z.s*Math.cos(z.w),z.s*Math.sin(z.w)]}function mitte(){return[A()[0]*0.5-A()[1]*(z.m?-h/2:h/2)+z.x,A()[1]*0.5+A()[0]*(z.m?-h/2:h/2)+z.y]}
function sag(e){console.debug('[ausrichten]',JSON.stringify({t:Date.now(),ereignis:e,s:+z.s.toFixed(6),w:+z.w.toFixed(6),x:+z.x.toFixed(6),y:+z.y.toFixed(6),spiegel:z.m}))}
function zeig(){plan.style.transform='translate('+z.x*100+'cqw,'+z.y*100+'cqw) rotate('+z.w+'rad) scale('+z.s+','+(z.m?-z.s:z.s)+')';spb.setAttribute('aria-pressed',z.m?'true':'false');
[['s',z.s],['w',z.w],['x',z.x],['y',z.y]].forEach(function(p){f.elements[p[0]].value=p[1].toFixed(6)});f.elements.spiegel.value=z.m?'1':''}
function um(a,c){var n=mal(A(),a),t=mal(a,[z.x-c[0],z.y-c[1]]);z.s=Math.hypot(n[0],n[1]);z.w=Math.atan2(n[1],n[0]);z.x=t[0]+c[0];z.y=t[1]+c[1];zeig()}
function los(){if(da)return;var seite=karte.clientHeight/karte.clientWidth;if(!(seite>0))return;da=true;f.elements.seite.value=seite.toFixed(6);
if(!(z.s>0)){z.s=Math.min(1,seite/h);z.w=0;z.m=false;z.x=(1-z.s)/2;z.y=(seite-z.s*h)/2}plan.hidden=false;zeig();ok.disabled=false;sag('start')}
if(karte.complete&&karte.naturalWidth)los();karte.addEventListener('load',los);karte.addEventListener('error',function(){st.textContent=d.ohneKarte;st.classList.add('bad');sag('ohne-karte')});
function pkt(e){var r=feld.getBoundingClientRect();return[(e.clientX-r.left)/r.width,(e.clientY-r.top)/r.width]}
feld.addEventListener('pointerdown',function(e){if(!da)return;e.preventDefault();try{feld.setPointerCapture(e.pointerId)}catch(_){}fs[e.pointerId]=pkt(e)});
feld.addEventListener('pointermove',function(e){var alt=fs[e.pointerId];if(!alt)return;var ids=Object.keys(fs),neu=pkt(e);if(ids.length===1){z.x+=neu[0]-alt[0];z.y+=neu[1]-alt[1];fs[e.pointerId]=neu;zeig();return}
var o=ids.slice(0,2).map(function(i){return fs[i]});fs[e.pointerId]=neu;var n=ids.slice(0,2).map(function(i){return fs[i]}),od=[o[1][0]-o[0][0],o[1][1]-o[0][1]];if(Math.hypot(od[0],od[1])<1e-4)return;
var a=durch([n[1][0]-n[0][0],n[1][1]-n[0][1]],od),t=mal(a,[z.x-o[0][0],z.y-o[0][1]]),q=mal(A(),a);z.s=Math.hypot(q[0],q[1]);z.w=Math.atan2(q[1],q[0]);z.x=t[0]+n[0][0];z.y=t[1]+n[0][1];zeig()});
['pointerup','pointercancel'].forEach(function(t){feld.addEventListener(t,function(e){if(!fs[e.pointerId])return;delete fs[e.pointerId];if(!Object.keys(fs).length)sag('geste')})});
feld.addEventListener('wheel',function(e){if(!da)return;e.preventDefault();var c=pkt(e),dl=e.deltaY||e.deltaX;um(e.shiftKey?[Math.cos(dl*0.002),Math.sin(dl*0.002)]:[Math.exp(-dl*0.001),0],c);sag(e.shiftKey?'drehen':'zoomen')},{passive:false});
s.querySelector('.deckkraft input').addEventListener('input',function(e){plan.style.opacity=e.target.value/100});
s.querySelectorAll('[data-dreh]').forEach(function(b){b.addEventListener('click',function(){var g=b.dataset.dreh*Math.PI/180;um([Math.cos(g),Math.sin(g)],mitte());sag('fein-drehen')})});
s.querySelectorAll('[data-mass]').forEach(function(b){b.addEventListener('click',function(){um([1+b.dataset.mass/100,0],mitte());sag('fein-mass')})});
spb.addEventListener('click',function(){var c=mitte();z.m=!z.m;z.w+=Math.PI;var k=mitte();z.x+=c[0]-k[0];z.y+=c[1]-k[1];zeig();sag('spiegeln')});`

// bilderStyle: the plan and the photos' thumbnails, the upload's button,
// the alignment's pictures and their numbered taps, the plan over the map.
const bilderStyle = `<style>.grundriss-bild{display:block;width:100%;max-height:50vh;object-fit:contain;border-radius:14px;background:var(--card);margin:0 0 10px}
.bild-laden{margin:10px 0}.bild-laden .knopf{display:inline-flex;align-items:center;min-height:48px;padding:0 18px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-weight:600;cursor:pointer}
.bild-laden input[type=file]{position:absolute;width:1px;height:1px;opacity:0}.bild-laden button{margin-left:8px}.bild-stand:empty{display:none}.bild-stand.bad{color:var(--bad)}
a.knopf{display:inline-flex;align-items:center;min-height:44px;padding:0 18px;border-radius:999px;background:var(--accent);color:var(--accent-ink);font-weight:600;text-decoration:none}
.raum{border-top:1px solid var(--edge);padding:8px 0}.raum summary{padding:10px 0;cursor:pointer}.raum .fotos{display:flex;flex-wrap:wrap;gap:10px}
.raum figure{margin:0;display:grid;gap:4px;justify-items:start}.raum figure img{width:120px;height:90px;object-fit:cover;border-radius:10px;background:var(--card)}.raum figure form{margin:0}
.ausrichten-feld{position:relative;overflow:hidden;container-type:inline-size;border-radius:14px;background:var(--card);touch-action:none;user-select:none;-webkit-user-select:none;cursor:grab;margin:0 0 12px}
.ausrichten-feld img{display:block;width:100%;height:auto;-webkit-user-drag:none}.ausrichten-feld .ausrichten-plan{position:absolute;left:0;top:0;opacity:.5;transform-origin:0 0;pointer-events:none}
.deckkraft{display:grid;grid-template-columns:auto 1fr auto;gap:8px;align-items:center;font-size:.85rem;color:var(--muted);margin:0 0 10px}.deckkraft input{width:100%;min-height:44px;accent-color:var(--accent)}
.ausrichten .fein{display:flex;flex-wrap:wrap;gap:8px;margin:0 0 12px}.ausrichten .fein button{min-height:48px;min-width:64px;font-variant-numeric:tabular-nums}.ausrichten .fein button[aria-pressed=true]{background:var(--accent);color:var(--accent-ink)}
.ausrichten .knoepfe{display:flex;gap:12px;align-items:center}.ausrichten a.abbrechen{display:inline-flex;align-items:center;min-height:48px;padding:0 18px;color:var(--accent);font-weight:600}
.ausrichten-stand{font-weight:600}.ausrichten-stand:empty{display:none}.ausrichten-stand.bad{color:var(--bad)}.hauskarte .ebene.grundriss{overflow:hidden;container-type:inline-size;border-radius:14px}.hauskarte .ebene.grundriss img{position:absolute;left:0;top:0;width:100%;height:auto;max-height:none;opacity:.55;transform-origin:0 0;background:none;border-radius:0}</style>`
