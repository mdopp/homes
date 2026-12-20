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
	"strconv"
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

// blatt is the sheet with id, up to the next sheet.
func blatt(t *testing.T, body, id string) string {
	t.Helper()
	i := strings.Index(body, `<div popover id="`+id+`"`)
	if i < 0 {
		t.Fatalf("no sheet %s on the page:\n%s", id, body)
	}
	rest := body[i+1:]
	if j := strings.Index(rest, `<div popover id=`); j >= 0 {
		rest = rest[:j]
	}
	return rest
}

// The photos are an admin's, the plan everyone's to see: the owner and
// an admin who is not the owner see each room's photos in its sheet (the
// Erdgeschoss': Flur and Küche, not the Obergeschoss' Bad), the plan in
// the edit mode, the JSON and the pictures; another person sees the
// floor's plan picture (a layer of the map) but no photo, no „Foto
// machen“, and is refused the JSON, a photo and a change.
func TestHauskarteBilderPerViewer(t *testing.T) {
	_, cfg, store := etagenHaus(t)
	id, err := store.FotoSetzen("kueche", testJPEG(t, 40, 30), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.GrundrissSetzen("eg", testJPEG(t, 40, 30), time.Now()); err != nil {
		t.Fatal(err)
	}
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", v.user, v.groups)
		_, setup, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&etage=eg", v.user, v.groups)
		code, _, _ := familyPageAs(t, HauskarteBilder, cfg, "GET", HauskarteDatenPath, v.user, v.groups)
		fcode, _, _ := familyPageAs(t, HauskarteBilder, cfg, "GET", raumFotoPfad+"/kueche/"+id+".klein.jpg", v.user, v.groups)
		gcode, _, _ := familyPageAs(t, HauskarteBilder, cfg, "GET", grundrissPfad+"/eg.jpg", v.user, v.groups)
		post := bildPost(t, cfg, raumFotoPfad, url.Values{"raum": {"kueche"}, "etage": {"eg"}}, testJPEG(t, 40, 30), v.user, v.groups)
		gpost := bildPost(t, cfg, grundrissPfad, url.Values{"tun": {"weg"}, "etage": {"og"}}, nil, v.user, v.groups)
		if gcode != http.StatusOK {
			t.Errorf("%s: the plan %d", v.user, gcode)
		}
		if !v.admin {
			mustNotContain(t, body+setup, "id=grundriss", "<section class=raum-fotos", "Grundriss hinzufügen", "Foto machen", id)
			if code != http.StatusForbidden || fcode != http.StatusForbidden || post.Code != http.StatusForbidden || gpost.Code != http.StatusForbidden {
				t.Errorf("%s: daten %d, photo %d, post %d, plan's post %d", v.user, code, fcode, post.Code, gpost.Code)
			}
			continue
		}
		mustContain(t, abschnitt(t, setup, "grundriss"), `<h2>Grundriss</h2>`, `action=/hauskarte/grundriss><input type=hidden name=etage value="eg"><input type=hidden name=ordnen value="1"><label class=knopf>Grundriss ändern<input type=file name=datei required data-bild accept="image/*,application/pdf"`)
		kueche := blatt(t, body, "raum-kueche")
		mustContain(t, kueche, `<section class=raum-fotos><h3>Fotos</h3>`, `<img src="/hauskarte/foto/kueche/`+id+`.klein.jpg" alt="Foto von Küche" loading=lazy>`, `accept="image/*" capture=environment`,
			`<input type=hidden name=etage value="eg"><input type=hidden name=raum value="kueche">`)
		mustContain(t, blatt(t, body, "raum-flur"), `<section class=raum-fotos><h3>Fotos</h3><div class=fotos></div>`)
		mustNotContain(t, body, `id="raum-bad"`, "Kinderzimmer")
		if code != http.StatusOK || fcode != http.StatusOK || post.Code != http.StatusSeeOther {
			t.Errorf("%s: daten %d, photo %d, post %d %s", v.user, code, fcode, post.Code, post.Body)
		}
	}
}

// An admin adds the floor's plan: kept as a JPEG of at most 2048 pixels
// without the file's EXIF, said „Grundriss gespeichert.“, not yet on
// Robert's map; laid on it by hand (the map under the plan half seen
// through, the fine buttons, Spiegeln, Abbrechen back to the edit mode),
// starting fitted; the similarity kept as sent, turned over, and the plan
// drawn over the map with the segment „Grundriss“, for everyone, turned
// over there too; the page laid again starts where it lies; in the JSON;
// then removed.
func TestGrundrissHochladenAusrichtenEntfernen(t *testing.T) {
	_, cfg, store := etagenHaus(t)
	admin := "family,admins"
	rec := bildPost(t, cfg, grundrissPfad, url.Values{"etage": {"eg"}, "ordnen": {"1"}}, testJPEG(t, 4000, 2000), "mdopp", admin)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath+"?etage=eg&gemacht=grundriss&ordnen=1#grundriss" {
		t.Fatalf("upload: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	c, b := groesse(t, store.GrundrissPfad("eg"))
	if c.Width != 2048 || c.Height != 1024 || bytes.Contains(b, []byte("Exif")) || bytes.Contains(b, []byte("GPS")) {
		t.Errorf("kept %dx%d, EXIF %v", c.Width, c.Height, bytes.Contains(b, []byte("Exif")))
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&etage=eg&gemacht=grundriss", "mdopp", admin)
	mustContain(t, body, `<h2>Karte bearbeiten</h2><p class=k role=status>Grundriss gespeichert.</p>`)
	teil := abschnitt(t, body, "grundriss")
	mustContain(t, teil, `<img class=grundriss-bild src="/hauskarte/grundriss/eg.jpg?v=`,
		`alt="Grundriss der Etage Erdgeschoss"`, "Der Grundriss liegt noch nicht auf der Karte von Robert.", `href="/hauskarte?ausrichten=1&amp;etage=eg">Auf die Karte legen</a>`,
		"Grundriss ändern", `data-frage="Den Grundriss dieser Etage entfernen?"`)
	mustNotContain(t, body, "ebene grundriss", ">Grundriss</button>")
	_, view, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", "anna", "family")
	mustNotContain(t, view, ">Grundriss</button>") // not on the map before it lies on it

	_, seite, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&ausrichten=1", "mdopp", admin)
	teil = abschnitt(t, seite, "ausrichten")
	mustContain(t, teil, "Zieh den Grundriss mit einem Finger, bis er auf der Karte von Robert liegt.", `<div class=ausrichten-feld data-h="0.5" data-ohne-karte="Die Karte von Robert lädt gerade nicht. Lade die Seite neu.">`,
		`<img class=ausrichten-karte src="/raeume/`+robert+`/karte`, `<img class=ausrichten-plan src="/hauskarte/grundriss/eg.jpg?v=`,
		`<span>Karte deutlicher</span><input type=range min=10 max=90 step=5 value=50 aria-label="Grundriss deutlicher"><span>Grundriss deutlicher</span>`,
		`<button type=button class=zweit data-dreh=-1 aria-label="Um 1 Grad nach links drehen">↺ 1°</button>`, `aria-label="Um 1 Grad nach rechts drehen">↻ 1°</button>`,
		`aria-label="1 Prozent kleiner">− 1 %</button>`, `aria-label="1 Prozent größer">+ 1 %</button>`, `<button type=button class=zweit data-spiegeln aria-pressed=false>Spiegeln</button>`,
		`<input type=hidden name=karte value="422199614">`, `<input type=hidden name=spiegel value="">`, `<button disabled data-laeuft="Speichert …">Speichern</button>`,
		`<a class=abbrechen href="/hauskarte?ordnen=1&amp;etage=eg#grundriss">Abbrechen</a>`)
	mustNotContain(t, teil, "data-s=", "Tipp Punkt", "Neu anfangen")         // not laid yet: the page fits it itself
	mustNotContain(t, seite, "<div hidden data-auffrischen", "<div popover") // nothing swaps the page under the fingers

	// turned a quarter, half as large, over on its back, its corner at (0.25, 0.25) of the map's width
	lage := url.Values{"tun": {"ausrichten"}, "etage": {"eg"}, "sauger": {robert}, "karte": {"422199614"}, "seite": {"0.5"},
		"s": {"0.5"}, "w": {strconv.FormatFloat(math.Pi/2+4*math.Pi, 'f', -1, 64)}, "x": {"0.25"}, "y": {"0.25"}, "spiegel": {"1"}}
	if rec := bildPost(t, cfg, grundrissPfad, lage, nil, "ben", "admins"); rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "grundriss=1") {
		t.Fatalf("align: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	gs, _ := store.Grundrisse()
	a := gs["eg"].Ausrichtung
	if a == nil || a.Sauger != robert || a.Karte != "422199614" || a.S != 0.5 || math.Abs(a.W-math.Pi/2) > 1e-9 || a.X != 0.25 || a.Y != 0.25 || a.Seite != 0.5 || !a.Spiegel {
		t.Fatalf("alignment %+v", a)
	}
	_, seite, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&ausrichten=1", "mdopp", admin)
	mustContain(t, abschnitt(t, seite, "ausrichten"), `data-s="0.5" data-w="1.5707963267948966" data-x="0.25" data-y="0.25" data-spiegel="1"`)
	for _, v := range []struct{ user, groups string }{{"mdopp", admin}, {"anna", "family"}, {"ben", "admins"}} {
		_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&grundriss=1&gemacht=ausrichten", v.user, v.groups)
		mustContain(t, body, `<div class=ebenen><div class="ebene grundriss"><img src="/hauskarte/grundriss/eg.jpg?v=`, `style="transform:translate(25cqw,25cqw) rotate(1.5707963267948966rad) scale(0.5,-0.5)"`,
			`<form method=get action=/hauskarte><input type=hidden name=etage value="eg"><input type=hidden name=geraete value="aus"><input type=hidden name=grundriss value="1"><button aria-pressed=true data-laeuft="Geräte …">Geräte</button></form>`,
			`<form method=get action=/hauskarte><input type=hidden name=etage value="eg"><button aria-pressed=true data-laeuft="Grundriss …">Grundriss</button></form>`,
			"Gespeichert. Der Grundriss liegt jetzt auf der Karte.")
		mustNotContain(t, body, "Noch offen: Auf die Karte legen") // the step is done
		before(t, body, `class="ebene grundriss"`, `class="ebene wlan"`)
		_, ohne, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg", v.user, v.groups)
		mustContain(t, ohne, `<input type=hidden name=grundriss value="1"><button aria-pressed=false data-laeuft="Grundriss …">Grundriss</button>`)
		mustNotContain(t, ohne, `class="ebene grundriss"`)
	}
	_, setup, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&etage=eg", "mdopp", admin)
	mustContain(t, abschnitt(t, setup, "grundriss"), "Der Grundriss liegt auf der Karte von Robert.")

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

	if rec := bildPost(t, cfg, grundrissPfad, url.Values{"tun": {"weg"}, "etage": {"eg"}, "ordnen": {"1"}}, nil, "mdopp", admin); rec.Code != http.StatusSeeOther {
		t.Fatalf("remove: %d %s", rec.Code, rec.Body)
	}
	if _, err := os.Stat(store.GrundrissPfad("eg")); !os.IsNotExist(err) {
		t.Errorf("the plan's file stays: %v", err)
	}
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&etage=eg&gemacht=weg", "mdopp", admin)
	mustContain(t, body, "Grundriss entfernt.")
	mustContain(t, abschnitt(t, body, "grundriss"), "Grundriss hinzufügen")
	mustNotContain(t, body, `class="ebene grundriss"`)
}

// A floor no robot's loaded map is on keeps its plan without alignment
// and says so in the edit mode; no „Auf die Karte legen“ there or as the
// open step, and the alignment page is the floor as usual.
func TestGrundrissOhneKarte(t *testing.T) {
	_, cfg, _ := etagenHaus(t)
	if rec := bildPost(t, cfg, grundrissPfad, url.Values{"etage": {"og"}}, testPNG(300, 200), "mdopp", "admins"); rec.Code != http.StatusSeeOther {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body)
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=og&ausrichten=1", "mdopp", "admins")
	mustContain(t, body, "Für diese Etage gibt es noch keine Karte.")
	mustNotContain(t, body, "Auf die Karte legen", "id=ausrichten", "Grundriss hinzufügen", "Noch offen: Auf die Karte legen")
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1&etage=og", "mdopp", "admins")
	mustContain(t, abschnitt(t, body, "grundriss"), "Für diese Etage ist gerade keine Karte eines Saugroboters geladen. Der Grundriss ist gespeichert, aber nicht auf eine Karte gelegt.")
	mustNotContain(t, body, "Auf die Karte legen")
}

// Refused, each with its sentence, nothing kept: a PDF, a file that is no
// picture, none, one too large, a floor or room HA does not have, a lay
// no hand makes (no size, not a number, far off the map), a map other
// than the page showed, a floor without a plan, not from Homes' page.
func TestBilderNein(t *testing.T) {
	_, cfg, store := etagenHaus(t)
	lage := func(karte string, mehr ...string) url.Values {
		v := url.Values{"tun": {"ausrichten"}, "etage": {"eg"}, "sauger": {robert}, "karte": {karte}, "seite": {"0.6"}, "s": {"0.8"}, "w": {"0.1"}, "x": {"0.1"}, "y": {"0.05"}}
		for i := 0; i+1 < len(mehr); i += 2 {
			v.Set(mehr[i], mehr[i+1])
		}
		return v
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
		{"no plan", grundrissPfad, lage("422199614"), nil, http.StatusConflict, "hat sich inzwischen geändert"},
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
		{lage("andere"), http.StatusConflict, "hat sich inzwischen geändert"},
		{lage("422199614", "s", "0"), http.StatusConflict, "hat sich inzwischen geändert"},
		{lage("422199614", "s", "NaN"), http.StatusConflict, "hat sich inzwischen geändert"},
		{lage("422199614", "x", "Inf"), http.StatusConflict, "hat sich inzwischen geändert"},
		{lage("422199614", "x", "11"), http.StatusConflict, "hat sich inzwischen geändert"},
		{lage("422199614", "seite", ""), http.StatusConflict, "hat sich inzwischen geändert"},
		{lage("422199614", "w", "1e9"), http.StatusConflict, "hat sich inzwischen geändert"},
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
// room's sheet open; a full room is refused; deleting says „Foto gelöscht.“.
func TestRaumFotos(t *testing.T) {
	_, cfg, store := etagenHaus(t)
	rec := bildPost(t, cfg, raumFotoPfad, url.Values{"raum": {"kueche"}, "etage": {"eg"}}, testJPEG(t, 3000, 4000), "mdopp", "family,admins")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath+"?etage=eg&gemacht=foto&raum=kueche" {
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
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&gemacht=foto&raum=kueche", "ben", "admins")
	mustContain(t, blatt(t, body, "raum-kueche"), `id="raum-kueche" class=blatt data-offen>`, `<section class=raum-fotos><h3>Fotos</h3><p class=k role=status>Foto gespeichert.</p>`,
		`<a href="/hauskarte/foto/kueche/`+fs[0]+`.jpg">`, `<input type=hidden name=id value="`+fs[0]+`">`, `data-frage="Dieses Foto löschen?"`)
	mustNotContain(t, blatt(t, body, "raum-flur"), "Foto gespeichert.", "data-offen")
	mustNotContain(t, body, "Grundriss gespeichert.")
	for range plaetze.MaxFotos - 1 {
		if _, err := store.FotoSetzen("kueche", testPNG(4, 4), time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	if rec := bildPost(t, cfg, raumFotoPfad, url.Values{"raum": {"kueche"}}, testPNG(4, 4), "ben", "admins"); rec.Code != http.StatusConflict ||
		!strings.Contains(rec.Body.String(), "Für diesen Raum sind schon 30 Fotos da. Lösch erst eines.") {
		t.Errorf("full: %d %s", rec.Code, rec.Body)
	}
	rec = bildPost(t, cfg, raumFotoPfad, url.Values{"tun": {"weg"}, "raum": {"kueche"}, "etage": {"eg"}, "id": {fs[0]}}, nil, "ben", "admins")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath+"?etage=eg&gemacht=weg&raum=kueche" {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body)
	}
	if _, err := os.Stat(store.FotoPfad("kueche", fs[0], true)); !os.IsNotExist(err) {
		t.Errorf("thumbnail stays: %v", err)
	}
	_, body, _ = familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&gemacht=weg&raum=kueche", "ben", "admins")
	mustContain(t, blatt(t, body, "raum-kueche"), `<h3>Fotos</h3><p class=k role=status>Foto gelöscht.</p>`)
	if n := strings.Count(blatt(t, body, "raum-kueche"), "<figure>"); n != 29 {
		t.Errorf("29 photos left, the sheet shows %d", n)
	}
	mustNotContain(t, body, "Grundriss entfernt.")
	if code, _, _ := familyPageAs(t, HauskarteBilder, cfg, "GET", raumFotoPfad+"/kueche/"+fs[0]+".jpg", "ben", "admins"); code != http.StatusNotFound {
		t.Errorf("deleted photo served: %d", code)
	}
	if code, _, _ := familyPageAs(t, HauskarteBilder, cfg, "GET", raumFotoPfad+"/../plaetze.json", "ben", "admins"); code != http.StatusNotFound {
		t.Errorf("a path outside: %d", code)
	}
}
