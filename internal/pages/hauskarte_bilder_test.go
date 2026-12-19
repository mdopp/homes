package pages

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"math"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/plaetze"
)

// bildPost is an upload to the Hauskarte's pictures, from Homes' own page,
// as user in groups; datei nil sends no file.
func bildPost(t *testing.T, cfg StartConfig, target string, felder url.Values, datei []byte, user, groups string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, vs := range felder {
		for _, v := range vs {
			_ = mw.WriteField(k, v)
		}
	}
	if datei != nil {
		fw, _ := mw.CreateFormFile("datei", "bild")
		_, _ = fw.Write(datei)
	}
	_ = mw.Close()
	req := httptest.NewRequest("POST", target, &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Remote-User", user)
	req.Header.Set("Remote-Groups", groups)
	rec := httptest.NewRecorder()
	cfg.Now = func() time.Time { return time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC) }
	HauskarteBilder(cfg).ServeHTTP(rec, req)
	return rec
}

// testJPEG is a w×h photo whose file carries an EXIF block with a place.
func testJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	exif := append([]byte("Exif\x00\x00"), []byte("GPS 52.5200N 13.4050E")...)
	seg := append([]byte{0xFF, 0xE1, byte((len(exif) + 2) >> 8), byte(len(exif) + 2)}, exif...)
	return append(append(append([]byte{}, b.Bytes()[:2]...), seg...), b.Bytes()[2:]...)
}

func groesse(t *testing.T, path string) (image.Config, []byte) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	c, format, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || format != "jpeg" {
		t.Fatalf("%s: %v %s", path, err, format)
	}
	return c, b
}

// The plans and photos are an admin's: the owner and an admin who is not
// the owner see the floor's plan and its rooms' photos (the Erdgeschoss':
// Flur and Küche, not the Obergeschoss' Bad), the JSON and the pictures;
// another person sees none of it on the page, and is refused the JSON, a
// picture and a change.
func TestHauskarteBilderPerViewer(t *testing.T) {
	_, cfg, store := etagenHaus(t)
	id, err := store.FotoSetzen("kueche", testJPEG(t, 40, 30), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg", v.user, v.groups)
		code, _, _ := familyPageAs(t, HauskarteBilder, cfg, "GET", HauskarteDatenPath, v.user, v.groups)
		fcode, _, _ := familyPageAs(t, HauskarteBilder, cfg, "GET", raumFotoPfad+"/kueche/"+id+".klein.jpg", v.user, v.groups)
		post := bildPost(t, cfg, raumFotoPfad, url.Values{"raum": {"kueche"}, "etage": {"eg"}}, testJPEG(t, 40, 30), v.user, v.groups)
		if !v.admin {
			mustNotContain(t, body, "id=grundriss", "id=raumfotos", "Grundriss hinzufügen", "Foto machen", id)
			if code != http.StatusForbidden || fcode != http.StatusForbidden || post.Code != http.StatusForbidden {
				t.Errorf("%s: daten %d, photo %d, post %d", v.user, code, fcode, post.Code)
			}
			continue
		}
		mustContain(t, abschnitt(t, body, "grundriss"), `<h2>Grundriss</h2>`, `action=/hauskarte/grundriss><input type=hidden name=etage value="eg"><input type=hidden name=einrichten value="1"><label class=knopf>Grundriss hinzufügen<input type=file name=datei required data-bild accept="image/*,application/pdf"`)
		fotos := abschnitt(t, body, "raumfotos")
		mustContain(t, fotos, `<details class=raum id="raum-flur"><summary><b>Flur</b> · noch kein Foto</summary>`, `<summary><b>Küche</b> · `,
			`<img src="/hauskarte/foto/kueche/`+id+`.klein.jpg" alt="Foto von Küche" loading=lazy>`, `accept="image/*" capture=environment`, "2,5 m")
		mustNotContain(t, fotos, "Bad", "Kinderzimmer")
		if code != http.StatusOK || fcode != http.StatusOK || post.Code != http.StatusSeeOther {
			t.Errorf("%s: daten %d, photo %d, post %d %s", v.user, code, fcode, post.Code, post.Body)
		}
	}
}

// An admin adds the floor's plan: kept as a JPEG of at most 2048 pixels
// without the file's EXIF, said „Grundriss gespeichert.“, not yet on
// Robert's map; laid on it by two points on each, the similarity kept and
// the plan drawn over the map with the chip „Grundriss“; in the JSON; then
// removed.
func TestGrundrissHochladenAusrichtenEntfernen(t *testing.T) {
	_, cfg, store := etagenHaus(t)
	admin := "family,admins"
	rec := bildPost(t, cfg, grundrissPfad, url.Values{"etage": {"eg"}, "einrichten": {"1"}}, testJPEG(t, 4000, 2000), "mdopp", admin)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath+"?einrichten=1&etage=eg&gemacht=grundriss#grundriss" {
		t.Fatalf("upload: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	c, b := groesse(t, store.GrundrissPfad("eg"))
	if c.Width != 2048 || c.Height != 1024 || bytes.Contains(b, []byte("Exif")) || bytes.Contains(b, []byte("GPS")) {
		t.Errorf("kept %dx%d, EXIF %v", c.Width, c.Height, bytes.Contains(b, []byte("Exif")))
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg&gemacht=grundriss", "mdopp", admin)
	teil := abschnitt(t, body, "grundriss")
	mustContain(t, teil, `<p class=k role=status>Grundriss gespeichert.</p>`, `<img class=grundriss-bild src="/hauskarte/grundriss/eg.jpg?v=`,
		`alt="Grundriss der Etage Erdgeschoss"`, "Der Grundriss liegt noch nicht auf der Karte von Robert.", `href="/hauskarte?ausrichten=1&amp;etage=eg">Auf die Karte legen</a>`,
		"Grundriss ändern", `data-frage="Den Grundriss dieser Etage entfernen?"`)
	mustNotContain(t, body, "ebene grundriss", ">Grundriss</button>")

	_, seite, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&ausrichten=1", "mdopp", admin)
	mustContain(t, abschnitt(t, seite, "ausrichten"), `data-0="Tipp Punkt 1 auf dem Grundriss an."`, `<figure class=ausrichten-bild data-was=g><img src="/hauskarte/grundriss/eg.jpg?v=`,
		`<figure class=ausrichten-bild data-was=k><img src="/raeume/`+robert+`/karte`, `<input type=hidden name=karte value="422199614">`, `<button disabled data-laeuft="Speichert …">Speichern</button>`)
	mustNotContain(t, seite, "<div hidden data-auffrischen", "id=raumfotos") // nothing swaps the page under the taps

	// plan (0,0) and (1,0.5) – its full width – onto map (0.25,0.5) and (0.25,1.0) at seite 0.5: turned a quarter, half as large
	punkte := url.Values{"tun": {"ausrichten"}, "etage": {"eg"}, "sauger": {robert}, "karte": {"422199614"}, "seite": {"0.5"},
		"g1x": {"0"}, "g1y": {"0"}, "g2x": {"1"}, "g2y": {"1"}, "k1x": {"0.25"}, "k1y": {"0.5"}, "k2x": {"0.25"}, "k2y": {"1"}}
	if rec := bildPost(t, cfg, grundrissPfad, punkte, nil, "ben", "admins"); rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "grundriss=1") {
		t.Fatalf("align: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	gs, _ := store.Grundrisse()
	a := gs["eg"].Ausrichtung
	// plan units: (0,0) → (1,0.5); map units: (0.25,0.25) → (0.25,0.5): length √1.25 → 0.25, angle atan2(0.5,1) → 90°
	if a == nil || a.Sauger != robert || a.Karte != "422199614" || math.Abs(a.S-0.25/math.Sqrt(1.25)) > 1e-9 ||
		math.Abs(a.W-(math.Pi/2-math.Atan2(0.5, 1))) > 1e-9 || math.Abs(a.X-0.25) > 1e-9 || math.Abs(a.Y-0.25) > 1e-9 || a.Seite != 0.5 {
		t.Fatalf("alignment %+v", a)
	}
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&grundriss=1&gemacht=ausrichten", "mdopp", admin)
	mustContain(t, body, `<div class=ebenen><div class="ebene grundriss"><img src="/hauskarte/grundriss/eg.jpg?v=`, `cqw) rotate(`, `<button class=chip aria-pressed=true data-laeuft="Grundriss">Grundriss</button>`,
		"Der Grundriss liegt jetzt auf der Karte.")
	mustNotContain(t, body, "<b>Auf die Karte legen</b>") // the step is done
	before(t, body, `class="ebene grundriss"`, `class="ebene wlan"`)
	_, setup, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg", "mdopp", admin)
	mustContain(t, abschnitt(t, setup, "grundriss"), "Der Grundriss liegt auf der Karte von Robert.")
	_, ohne, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "mdopp", admin)
	mustContain(t, ohne, `<button class=chip aria-pressed=false data-laeuft="Grundriss">Grundriss</button>`)
	mustNotContain(t, ohne, `class="ebene grundriss"`)

	_, daten, _ := familyPageAs(t, HauskarteBilder, cfg, "GET", HauskarteDatenPath, "ben", "admins")
	var d struct {
		Hoehe  float64 `json:"raumhoehe_m"`
		Etagen []struct {
			ID        string             `json:"id"`
			Grundriss *plaetze.Grundriss `json:"grundriss"`
			Bild      string             `json:"bild"`
			Raeume    []struct {
				ID    string   `json:"id"`
				Fotos []string `json:"fotos"`
			} `json:"raeume"`
		} `json:"etagen"`
	}
	if err := json.Unmarshal([]byte(daten), &d); err != nil || d.Hoehe != 2.5 || len(d.Etagen) != 3 || d.Etagen[1].ID != "eg" || d.Etagen[1].Grundriss == nil ||
		d.Etagen[1].Grundriss.Ausrichtung == nil || d.Etagen[1].Grundriss.Breite != 2048 || !strings.HasPrefix(d.Etagen[1].Bild, "/hauskarte/grundriss/eg.jpg?v=") ||
		d.Etagen[0].Grundriss != nil || len(d.Etagen[1].Raeume) != 2 || d.Etagen[1].Raeume[0].ID != "flur" || d.Etagen[1].Raeume[0].Fotos == nil {
		t.Fatalf("daten %v: %s", err, daten)
	}

	if rec := bildPost(t, cfg, grundrissPfad, url.Values{"tun": {"weg"}, "etage": {"eg"}, "einrichten": {"1"}}, nil, "mdopp", admin); rec.Code != http.StatusSeeOther {
		t.Fatalf("remove: %d %s", rec.Code, rec.Body)
	}
	if _, err := os.Stat(store.GrundrissPfad("eg")); !os.IsNotExist(err) {
		t.Errorf("the plan's file stays: %v", err)
	}
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg&gemacht=weg", "mdopp", admin)
	mustContain(t, abschnitt(t, body, "grundriss"), "Grundriss entfernt.", "Grundriss hinzufügen")
	mustNotContain(t, body, `class="ebene grundriss"`)
}

// A floor no robot's loaded map is on keeps its plan without alignment
// and says so in the setup; no „Auf die Karte legen“ there or as the
// card's step, and the alignment page is the floor as usual.
func TestGrundrissOhneKarte(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	if rec := bildPost(t, cfg, grundrissPfad, url.Values{"etage": {"og"}}, testPNG(300, 200), "mdopp", "admins"); rec.Code != http.StatusSeeOther {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body)
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=og&ausrichten=1", "mdopp", "admins")
	mustContain(t, body, "Für diese Etage gibt es noch keine Karte.", "id=einrichten")
	mustNotContain(t, body, "Auf die Karte legen", "id=ausrichten", "Grundriss hinzufügen")
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=og", "mdopp", "admins")
	mustContain(t, abschnitt(t, body, "grundriss"), "Für diese Etage ist gerade keine Karte eines Saugroboters geladen. Der Grundriss ist gespeichert, aber nicht auf eine Karte gelegt.")
	mustNotContain(t, body, "Auf die Karte legen")
}

// Refused, each with its sentence, nothing kept: a PDF, a file that is no
// picture, none, one too large, a floor or room HA does not have, points
// too close, a map other than the page showed, a floor without a plan,
// not from Homes' page.
func TestBilderNein(t *testing.T) {
	_, cfg, store := etagenHaus(t)
	punkte := func(k1x, karte string) url.Values {
		return url.Values{"tun": {"ausrichten"}, "etage": {"eg"}, "sauger": {robert}, "karte": {karte}, "seite": {"0.6"},
			"g1x": {"0.1"}, "g1y": {"0.1"}, "g2x": {"0.9"}, "g2y": {"0.9"}, "k1x": {k1x}, "k1y": {"0.2"}, "k2x": {"0.21"}, "k2y": {"0.2"}}
	}
	for _, c := range []struct {
		name, target string
		felder       url.Values
		datei        []byte
		code         int
		satz         string
	}{
		{"pdf", grundrissPfad, url.Values{"etage": {"eg"}}, []byte("%PDF-1.7\n…"), http.StatusUnsupportedMediaType, "Ein PDF kann Homes nicht als Grundriss nehmen. Mach ein Foto vom Plan oder einen Screenshot der PDF-Seite und lade das hoch."},
		{"no picture", raumFotoPfad, url.Values{"raum": {"flur"}}, []byte("GIF89a…"), http.StatusUnsupportedMediaType, "Dieses Bild kann Homes nicht lesen. Nimm ein JPEG, PNG oder WebP, oder mach ein Foto."},
		{"no file", raumFotoPfad, url.Values{"raum": {"flur"}}, nil, http.StatusUnsupportedMediaType, "Dieses Bild kann Homes nicht lesen."},
		{"too large", raumFotoPfad, url.Values{"raum": {"flur"}}, bytes.Repeat([]byte{1}, plaetze.BildBytes+100<<10), http.StatusRequestEntityTooLarge, "Das Bild ist zu groß: höchstens 20 MB."},
		{"floor", grundrissPfad, url.Values{"etage": {"dach"}}, testPNG(10, 10), http.StatusConflict, "Die Etage, der Raum oder die Karte hat sich inzwischen geändert. Lade die Seite neu."},
		{"room", raumFotoPfad, url.Values{"raum": {"../plaetze"}}, testPNG(10, 10), http.StatusConflict, "hat sich inzwischen geändert"},
		{"no plan", grundrissPfad, punkte("0.8", "422199614"), nil, http.StatusConflict, "hat sich inzwischen geändert"},
	} {
		rec := bildPost(t, cfg, c.target, c.felder, c.datei, "ben", "admins")
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.satz) {
			t.Errorf("%s: %d %s", c.name, rec.Code, rec.Body)
		}
	}
	if fs, _ := store.Fotos("flur"); len(fs) != 0 {
		t.Errorf("kept: %v", fs)
	}
	if rec := bildPost(t, cfg, grundrissPfad, url.Values{"etage": {"eg"}}, testPNG(200, 100), "ben", "admins"); rec.Code != http.StatusSeeOther {
		t.Fatal(rec.Body)
	}
	for _, c := range []struct {
		felder url.Values
		code   int
		satz   string
	}{
		{punkte("0.2", "422199614"), http.StatusBadRequest, "Die zwei Punkte liegen zu nah beieinander."},
		{punkte("0.8", "andere"), http.StatusConflict, "hat sich inzwischen geändert"},
		{punkte("1.5", "422199614"), http.StatusConflict, "hat sich inzwischen geändert"},
	} {
		if rec := bildPost(t, cfg, grundrissPfad, c.felder, nil, "ben", "admins"); rec.Code != c.code || !strings.Contains(rec.Body.String(), c.satz) {
			t.Errorf("%v: %d %s", c.felder, rec.Code, rec.Body)
		}
	}
	if gs, _ := store.Grundrisse(); gs["eg"].Ausrichtung != nil {
		t.Errorf("aligned anyway: %+v", gs["eg"].Ausrichtung)
	}
	req := httptest.NewRequest("POST", grundrissPfad, strings.NewReader("tun=weg&etage=eg"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Remote-User", "ben")
	req.Header.Set("Remote-Groups", "admins")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	HauskarteBilder(cfg).ServeHTTP(rec, req)
	if gs, _ := store.Grundrisse(); rec.Code != http.StatusForbidden || len(gs) != 1 {
		t.Errorf("from elsewhere: %d, plans %v", rec.Code, gs)
	}
}

// A room's photo: kept at most 2048 pixels long with a 320-pixel
// thumbnail, without EXIF; the page says „Foto gespeichert.“ with the
// room open; a full room is refused; deleting says „Foto gelöscht.“.
func TestRaumFotos(t *testing.T) {
	_, cfg, store := etagenHaus(t)
	rec := bildPost(t, cfg, raumFotoPfad, url.Values{"raum": {"kueche"}, "etage": {"eg"}, "einrichten": {"1"}}, testJPEG(t, 3000, 4000), "mdopp", "family,admins")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath+"?einrichten=1&etage=eg&gemacht=foto&raum=kueche#raum-kueche" {
		t.Fatalf("upload: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	fs, _ := store.Fotos("kueche")
	if len(fs) != 1 || !strings.HasPrefix(fs[0], "20261218-100000-") {
		t.Fatalf("photos %v", fs)
	}
	gross, b := groesse(t, store.FotoPfad("kueche", fs[0], false))
	klein, _ := groesse(t, store.FotoPfad("kueche", fs[0], true))
	if gross.Width != 1536 || gross.Height != 2048 || klein.Height != 320 || bytes.Contains(b, []byte("GPS")) {
		t.Errorf("kept %dx%d, thumbnail %dx%d", gross.Width, gross.Height, klein.Width, klein.Height)
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg&gemacht=foto&raum=kueche", "ben", "admins")
	mustContain(t, body, `<details class=raum id="raum-kueche" open><summary><b>Küche</b> · 1 Foto</summary><p class=k role=status>Foto gespeichert.</p>`,
		`<a href="/hauskarte/foto/kueche/`+fs[0]+`.jpg">`, `<input type=hidden name=id value="`+fs[0]+`">`, `data-frage="Dieses Foto löschen?"`)
	mustNotContain(t, abschnitt(t, body, "grundriss"), "Foto gespeichert.", "Grundriss gespeichert.")
	for range plaetze.MaxFotos - 1 {
		if _, err := store.FotoSetzen("kueche", testPNG(4, 4), time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if rec := bildPost(t, cfg, raumFotoPfad, url.Values{"raum": {"kueche"}}, testPNG(4, 4), "ben", "admins"); rec.Code != http.StatusConflict ||
		!strings.Contains(rec.Body.String(), "Für diesen Raum sind schon 30 Fotos da. Lösch erst eines.") {
		t.Errorf("full: %d %s", rec.Code, rec.Body)
	}
	rec = bildPost(t, cfg, raumFotoPfad, url.Values{"tun": {"weg"}, "raum": {"kueche"}, "etage": {"eg"}, "id": {fs[0]}, "einrichten": {"1"}}, nil, "ben", "admins")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath+"?einrichten=1&etage=eg&gemacht=weg&raum=kueche#raum-kueche" {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if _, err := os.Stat(store.FotoPfad("kueche", fs[0], true)); !os.IsNotExist(err) {
		t.Errorf("thumbnail stays: %v", err)
	}
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&etage=eg&gemacht=weg&raum=kueche", "ben", "admins")
	mustContain(t, body, `<summary><b>Küche</b> · 29 Fotos</summary><p class=k role=status>Foto gelöscht.</p>`)
	if code, _, _ := familyPageAs(t, HauskarteBilder, cfg, "GET", raumFotoPfad+"/kueche/"+fs[0]+".jpg", "ben", "admins"); code != http.StatusNotFound {
		t.Errorf("deleted photo served: %d", code)
	}
	if code, _, _ := familyPageAs(t, HauskarteBilder, cfg, "GET", raumFotoPfad+"/../plaetze.json", "ben", "admins"); code != http.StatusNotFound {
		t.Errorf("a path outside: %d", code)
	}
}
