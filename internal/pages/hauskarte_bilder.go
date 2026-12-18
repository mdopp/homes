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
// setup: a floor's plan, laid on the robot's map by two points tapped on
// the plan and the same two on the map (a similarity: scale, rotation,
// offset), then shown over the map with the chip „Grundriss“; each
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
	errZuNah     = errors.New("points too close")
)

// HauskarteBilder is /hauskarte/…: a plan or a photo (…/grundriss/<floor>.jpg,
// …/foto/<room>/<id>[.klein].jpg), the JSON (…/daten), an admin's change
// (POST …/grundriss, …/foto). Each an admin's.
func HauskarteBilder(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isAdmin(r) || cfg.Plaetze == nil || cfg.HA == nil {
			http.Error(w, "Grundrisse und Fotos der Räume sieht und ändert ein Admin.", http.StatusForbidden)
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
	http.Redirect(w, r, HauskartePath+"?"+ziel.Encode()+map[bool]string{true: "#raum-" + raum, false: "#grundriss"}[raum != ""], http.StatusSeeOther)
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
	case errors.Is(err, errZuNah):
		return http.StatusBadRequest, sp.T(texte.HauskarteAusrichtenZuNah)
	case errors.Is(err, errGeaendert), errors.Is(err, plaetze.ErrName), errors.Is(err, plaetze.ErrKeinGrundriss):
		return http.StatusConflict, sp.T(texte.HauskarteBildGeaendert)
	}
	return http.StatusBadGateway, sp.T(texte.HauskarteBildFehler)
}

// grundrissAusrichten keeps the alignment of etage's plan on the map the
// page showed (sauger, karte): the plan's points g1, g2 and the map's k1,
// k2 as fractions of each picture, seite the map picture's height per
// width as it was shown.
func grundrissAusrichten(r *http.Request, cfg StartConfig, reg ha.Registry, etage string) error {
	var states []ha.State
	var err error
	fetch(r, func(ctx context.Context) { states, err = cfg.HA.States(ctx) })
	v, found := sauger.Of(texte.Von(r), states, reg, r.FormValue("sauger"), cfg.jetzt())
	gs, gerr := cfg.Plaetze.Grundrisse()
	g, hat := gs[etage]
	seite, serr := strconv.ParseFloat(r.FormValue("seite"), 64)
	if err != nil || gerr != nil {
		return errors.Join(err, gerr)
	}
	if !found || !hat || v.AktiveKarte.State != r.FormValue("karte") || !neueEtagen(reg, cfg.Plaetze, []sauger.Sauger{v}, etage).zeigt(v) ||
		serr != nil || !(seite > 0.05 && seite < 20) || g.Breite < 1 {
		return errGeaendert
	}
	p := map[string]complex128{}
	for _, n := range []string{"g1", "g2", "k1", "k2"} {
		x, xerr := strconv.ParseFloat(r.FormValue(n+"x"), 64)
		y, yerr := strconv.ParseFloat(r.FormValue(n+"y"), 64)
		if xerr != nil || yerr != nil || !(x >= 0 && x <= 1 && y >= 0 && y <= 1) {
			return errGeaendert
		}
		p[n] = complex(x, y*map[bool]float64{true: float64(g.Hoehe) / float64(g.Breite), false: seite}[n[0] == 'g'])
	}
	a, ok := plaetze.NeueAusrichtung(p["g1"], p["g2"], p["k1"], p["k2"])
	if !ok {
		return errZuNah
	}
	a.Sauger, a.Karte, a.Seite = v.Vacuum.EntityID, v.AktiveKarte.State, seite
	return cfg.Plaetze.Ausrichten(etage, a)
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

// hauskarteBilder is an admin's part under the floor: its plan, then its
// rooms' photos.
func hauskarteBilder(r *http.Request, cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger) string {
	if !isAdmin(r) || cfg.Plaetze == nil {
		return ""
	}
	return grundrissTeil(r, cfg, sp, e, vs) + raumFotos(r, cfg, sp, e) + erkennenBilanz(cfg, sp) + bilderSkript
}

// grundrissTeil is the floor's plan: „Grundriss hinzufügen“, or the plan
// with whether it lies on the map, „Auf die Karte legen“, „Grundriss
// ändern“ and „Grundriss entfernen“; what was just done above them.
func grundrissTeil(r *http.Request, cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger) string {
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
	if t, ok := map[string]texte.ID{"grundriss": texte.HauskarteGrundrissGespeichert, "weg": texte.HauskarteGrundrissEntfernt, "ausrichten": texte.HauskarteAusgerichtet}[r.URL.Query().Get("gemacht")]; ok && r.URL.Query().Get("raum") == "" {
		b.WriteString(`<p class=k role=status>` + esc(sp.T(t)) + `</p>`)
	}
	felder := verborgen("etage", e.etage)
	if !hat {
		return b.String() + `<p class=k>` + esc(sp.T(texte.HauskarteGrundrissHinweis)) + `</p>` + bildForm(sp, grundrissPfad, texte.HauskarteGrundrissHinzu, felder, false) + `</section>`
	}
	b.WriteString(`<img class=grundriss-bild src="` + esc(grundrissBild(e.etage, g)) + `" alt="` + esc(fmt.Sprintf(sp.T(texte.HauskarteGrundrissAlt), etageName(e))) + `">`)
	anders := g.Ausrichtung != nil && !ausrichtungHier(e, vs, *g.Ausrichtung)
	switch {
	case anders: // laid on a map that is not this floor's (owner 2026-12-18)
		b.WriteString(`<p class=k role=status>` + esc(fmt.Sprintf(sp.T(texte.HauskarteGrundrissAndereKarte), fmt.Sprintf(sp.T(texte.HauskarteKarteName), g.Ausrichtung.Karte))) + `</p>`)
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

// etageName is the floor shown's name.
func etageName(e etagenBlick) string {
	for _, f := range e.reg.Floors {
		if f.ID == e.etage && f.Name != "" {
			return f.Name
		}
	}
	return e.etage
}

// raumFotos is each room of the floor shown, folded, with its photos'
// thumbnails, each with „Löschen“, and „Foto machen“; the room just
// changed open, saying what happened.
func raumFotos(r *http.Request, cfg StartConfig, sp texte.Sprache, e etagenBlick) string {
	esc, namen := html.EscapeString, e.namen()
	if len(namen) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(`<section class="karte raum-fotos" id=raumfotos><h2>` + esc(sp.T(texte.HauskarteRaumFotos)) + `</h2><p class=k>` + esc(sp.T(texte.HauskarteRaumFotosHinweis)) + `</p>`)
	for _, id := range nachName(namen) {
		fotos, err := cfg.Plaetze.Fotos(id)
		if err != nil {
			log.Printf("homes: hauskarte: photos of %s: %v", id, err)
		}
		hier := r.URL.Query().Get("raum") == id
		anzahl := map[int]string{0: sp.T(texte.HauskarteFotosKeins), 1: sp.T(texte.HauskarteFotosEins)}[len(fotos)]
		if len(fotos) > 1 {
			anzahl = fmt.Sprintf(sp.T(texte.HauskarteFotosN), len(fotos))
		}
		b.WriteString(`<details class=raum id="raum-` + esc(id) + `"` + map[bool]string{true: " open"}[hier] + `><summary><b>` + esc(namen[id]) + `</b> · ` + esc(anzahl) + map[bool]string{true: ` · <span class=erkennen-hin>` + esc(sp.T(texte.ErkennenKnopf)) + `</span>`}[len(fotos) > 0 && cfg.Erkennen != nil] + `</summary>`)
		if t, ok := map[string]texte.ID{"foto": texte.HauskarteFotoGespeichert, "weg": texte.HauskarteFotoGeloescht}[r.URL.Query().Get("gemacht")]; ok && hier {
			b.WriteString(`<p class=k role=status>` + esc(sp.T(t)) + `</p>`)
		}
		felder := verborgen("etage", e.etage) + verborgen("raum", id)
		b.WriteString(`<div class=fotos>`)
		for _, f := range fotos {
			pfad := raumFotoPfad + "/" + id + "/" + f
			b.WriteString(`<figure><a href="` + esc(pfad+".jpg") + `"><img src="` + esc(pfad+".klein.jpg") + `" alt="` + esc(fmt.Sprintf(sp.T(texte.HauskarteFotoAlt), namen[id])) +
				`" loading=lazy></a><form method=post action=` + raumFotoPfad + ` data-frage="` + esc(sp.T(texte.HauskarteFotoFrage)) + `">` + felder + verborgen("tun", "weg") + verborgen("id", f) +
				`<button class=zweit data-laeuft="` + esc(sp.T(texte.HauskarteLoescht)) + `">` + esc(sp.T(texte.HauskarteFotoLoeschen)) + `</button></form></figure>`)
		}
		b.WriteString(`</div>` + bildForm(sp, raumFotoPfad, texte.HauskarteFotoMachen, felder, true) + erkennenTeil(cfg, sp, e.etage, id, len(fotos)) + `</details>`)
	}
	return b.String() + `</section>`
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

// grundrissAusrichtenTeil is laying the floor's plan on the robot's map:
// the plan and the map one under the other, the next point to tap said
// above them, the four points sent with Speichern. Without a plan or a
// map on the floor, the floor as usual.
func grundrissAusrichtenTeil(r *http.Request, cfg StartConfig, sp texte.Sprache, e etagenBlick, vs []sauger.Sauger, states []ha.State) (string, bool) {
	if r.URL.Query().Get("ausrichten") == "" || !isAdmin(r) || cfg.Plaetze == nil {
		return "", false
	}
	gs, _ := cfg.Plaetze.Grundrisse()
	g, hat := gs[e.etage]
	v, karte := etagenKarte(e, vs)
	if !hat || !karte {
		return "", false
	}
	esc := html.EscapeString
	var b strings.Builder
	b.WriteString(`<section class="karte ausrichten" id=ausrichten><h2>` + esc(sp.T(texte.HauskarteAusrichten)) + `</h2><p class=k>` +
		esc(fmt.Sprintf(sp.T(texte.HauskarteAusrichtenHinweis), v.Name())) + `</p><p class=ausrichten-stand role=status`)
	for i, t := range []texte.ID{texte.HauskarteAusrichtenG1, texte.HauskarteAusrichtenG2, texte.HauskarteAusrichtenK1, texte.HauskarteAusrichtenK2, texte.HauskarteAusrichtenFertig} {
		b.WriteString(` data-` + strconv.Itoa(i) + `="` + esc(sp.T(t)) + `"`)
	}
	b.WriteString(`>` + esc(sp.T(texte.HauskarteAusrichtenG1)) + `</p><figure class=ausrichten-bild data-was=g><img src="` + esc(grundrissBild(e.etage, g)) + `" alt="` +
		esc(fmt.Sprintf(sp.T(texte.HauskarteGrundrissAlt), etageName(e))) + `" draggable=false></figure><figure class=ausrichten-bild data-was=k><img src="` +
		esc(karteBild(v, states)) + `" alt="` + esc(fmt.Sprintf(sp.T(texte.SaugerKarteAlt), v.Name())) + `" draggable=false></figure><form method=post action=` + grundrissPfad + `>` +
		verborgen("tun", "ausrichten") + verborgen("etage", e.etage) + verborgen("sauger", v.Vacuum.EntityID) + verborgen("karte", v.AktiveKarte.State) + verborgen("seite", ""))
	for _, n := range []string{"g1x", "g1y", "g2x", "g2y", "k1x", "k1y", "k2x", "k2y"} {
		b.WriteString(verborgen(n, ""))
	}
	b.WriteString(`<div class=knoepfe><button disabled data-laeuft="` + esc(sp.T(texte.RaeumeSpeichert)) + `">` + esc(sp.T(texte.RaeumeSpeichern)) + `</button><button type=button class=zweit data-neu>` +
		esc(sp.T(texte.HauskarteAusrichtenNeu)) + `</button></div></form><p><a href="` + esc(HauskartePath+"?"+e.q()+"#grundriss") + `">` + esc(sp.T(texte.HauskarteAusrichtenZurueck)) + `</a></p></section>`)
	return b.String(), true
}

// grundrissEbene adds the plan to the map's layers when it lies on v's
// loaded map: the chip „Grundriss“, and while it is on, the plan placed by
// its alignment (in units of the layer's width: cqw).
func grundrissEbene(r *http.Request, cfg StartConfig, sp texte.Sprache, v sauger.Sauger, e etagenBlick, w wlanTeil) wlanTeil {
	gs, _ := cfg.Plaetze.Grundrisse()
	g, hat := gs[e.etage]
	if e.etage == "" || !hat || !liegtAuf(g, v) {
		return w
	}
	an := r.URL.Query().Get("grundriss") != ""
	w.chip += ebenenChip(e, "grundriss", sp.T(texte.HauskarteGrundriss), sp.T(texte.HauskarteGrundriss), an)
	if a := g.Ausrichtung; an {
		w.plan = `<div class="ebene grundriss"><img src="` + html.EscapeString(grundrissBild(e.etage, g)) + `" alt="" style="transform:translate(` + koord(a.X*100) + `cqw,` +
			koord(a.Y*100) + `cqw) rotate(` + koord(a.W) + `rad) scale(` + koord(a.S) + `)"></div>`
	}
	return w
}

// bilderSkript: a picture chosen is made at most 2048 pixels on its longer
// side, a JPEG, turned as the camera held it, and sent at once (a PDF is
// refused with its sentence); laying the plan on the map takes the four
// taps in their order, a number where each was, Speichern once all four
// are there.
const bilderSkript = `<script>(function(){document.querySelectorAll('input[data-bild]').forEach(function(i){i.addEventListener('change',function(){var f=i.form,st=f.querySelector('.bild-stand'),b=f.querySelector('button'),w=b.textContent,x=i.files&&i.files[0];
st.textContent='';st.classList.remove('bad');if(!x)return;if(/pdf$/i.test(x.type)||/\.pdf$/i.test(x.name)){i.value='';st.textContent=i.dataset.pdf;st.classList.add('bad');return}
b.hidden=false;b.disabled=true;b.textContent=i.dataset.verkleinert;function los(){b.disabled=false;b.textContent=w;f.requestSubmit()}if(!window.createImageBitmap||!window.DataTransfer)return los();
createImageBitmap(x,{imageOrientation:'from-image'}).then(function(bm){var k=Math.min(1,2048/Math.max(bm.width,bm.height)),c=document.createElement('canvas'),g;c.width=Math.max(1,Math.round(bm.width*k));c.height=Math.max(1,Math.round(bm.height*k));
g=c.getContext('2d');g.fillStyle='white';g.fillRect(0,0,c.width,c.height);g.drawImage(bm,0,0,c.width,c.height);return new Promise(function(ok){c.toBlob(ok,'image/jpeg',0.88)})})
.then(function(bl){if(!bl)return;var d=new DataTransfer();d.items.add(new File([bl],'bild.jpg',{type:'image/jpeg'}));i.files=d.files},function(){}).then(los)})});
var s=document.getElementById('ausrichten');if(!s)return;var st=s.querySelector('.ausrichten-stand'),f=s.querySelector('form'),ok=f.querySelector('button:not([type])'),n=0,ord='ggkk';
function sag(){st.textContent=st.getAttribute('data-'+n)}
s.addEventListener('click',function(e){var fig=e.target.closest('.ausrichten-bild');if(!fig||n>3||fig.dataset.was!==ord[n])return;var r=fig.querySelector('img').getBoundingClientRect(),x=(e.clientX-r.left)/r.width,y=(e.clientY-r.top)/r.height;if(x<0||x>1||y<0||y>1)return;
var p=ord[n]+(n%2+1),m=document.createElement('span');f.elements[p+'x'].value=x.toFixed(5);f.elements[p+'y'].value=y.toFixed(5);if(ord[n]==='k')f.elements.seite.value=(r.height/r.width).toFixed(5);
m.className='marke';m.textContent=n%2+1;m.style.left=x*100+'%';m.style.top=y*100+'%';fig.appendChild(m);n++;ok.disabled=n<4;sag()});
s.querySelector('[data-neu]').addEventListener('click',function(){n=0;s.querySelectorAll('.marke').forEach(function(m){m.remove()});ok.disabled=true;sag()})})()</script>`

// bilderStyle: the plan and the photos' thumbnails, the upload's button,
// the alignment's pictures and their numbered taps, the plan over the map.
const bilderStyle = `<style>.grundriss-bild{display:block;width:100%;max-height:50vh;object-fit:contain;border-radius:14px;background:var(--card);margin:0 0 10px}
.bild-laden{margin:10px 0}.bild-laden .knopf{display:inline-flex;align-items:center;min-height:48px;padding:0 18px;border-radius:999px;background:var(--accent-soft);color:var(--accent);font-weight:600;cursor:pointer}
.bild-laden input[type=file]{position:absolute;width:1px;height:1px;opacity:0}.bild-laden button{margin-left:8px}.bild-stand:empty{display:none}.bild-stand.bad{color:var(--bad)}
a.knopf{display:inline-flex;align-items:center;min-height:44px;padding:0 18px;border-radius:999px;background:var(--accent);color:var(--accent-ink);font-weight:600;text-decoration:none}
.raum{border-top:1px solid var(--edge);padding:8px 0}.raum summary{padding:10px 0;cursor:pointer}.raum .fotos{display:flex;flex-wrap:wrap;gap:10px}
.raum figure{margin:0;display:grid;gap:4px;justify-items:start}.raum figure img{width:120px;height:90px;object-fit:cover;border-radius:10px;background:var(--card)}.raum figure form{margin:0}
.ausrichten-bild{position:relative;margin:0 0 14px;user-select:none;-webkit-user-select:none}.ausrichten-bild img{display:block;width:100%;height:auto;border-radius:14px;background:var(--card);cursor:crosshair}
.marke{position:absolute;transform:translate(-50%,-50%);width:28px;height:28px;border-radius:50%;background:var(--accent);color:var(--accent-ink);display:grid;place-items:center;font-weight:700;pointer-events:none}
.ausrichten-stand{font-weight:600}.hauskarte .ebene.grundriss{overflow:hidden;container-type:inline-size;border-radius:14px}.hauskarte .ebene.grundriss img{position:absolute;left:0;top:0;width:100%;height:auto;max-height:none;opacity:.55;transform-origin:0 0;background:none;border-radius:0}</style>`
