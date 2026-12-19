package pages

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/plaetze"
)

const aktiveKarte = "select." + hafake.Deebot + "_aktive_karte"

// The way to delete Robert's map is an admin's (the owner, an admin who is
// not the owner), never another person's: a button that opens the
// confirmation, which names what goes — the map, the rooms' matching, the
// devices' places — and only its yes sends; in the setup, last, not on
// the map's page or in the edit mode.
func TestKarteLoeschenPerViewer(t *testing.T) {
	_, cfg, _ := geraeteHaus(t)
	for _, v := range []struct{ user, groups string }{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		_, karte, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath, v.user, v.groups)
		mustNotContain(t, karte, "id=karte-loeschen", "Karte löschen")
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1", v.user, v.groups)
		teil := abschnitt(t, body, "karte-loeschen")
		mustContain(t, teil, `<button type=button class="klappt zweit gefahr" aria-expanded=false aria-controls="karte-loeschen-`+robert+`">Karte löschen …</button>`,
			`<div id="karte-loeschen-`+robert+`" class=klappe hidden><p>Wenn du die Karte löschst, ist das weg:</p>`,
			`<li>die Karte, die Robert von der Wohnung gezeichnet hat</li>`, `<li>welcher seiner Räume zu welchem Raum des Hauses gehört</li>`,
			`<li>die Plätze der Geräte auf dieser Karte</li>`, `Beim nächsten Saugen fährt Robert die ganze Wohnung ab und zeichnet eine neue Karte.`,
			`<input type=hidden name=tun value=karte-loeschen><input type=hidden name=geraet value="`+robert+`"><input type=hidden name=karte value="422199614">`,
			`<button class=gefahr data-laeuft="löscht die Karte …">Ja, Karte löschen</button>`)
		before(t, body, "id=zuordnen", "id=karte-loeschen")
	}
	_, anna, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1", "anna", "family")
	mustNotContain(t, anna, "id=karte-loeschen", "tun value=karte-loeschen", "Karte löschen")
	_, ordnen, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?ordnen=1", "mdopp", "family,admins")
	mustNotContain(t, ordnen, "id=karte-loeschen", "tun value=karte-loeschen")
	req := httptest.NewRequest("GET", HauskartePath+"?einrichten=1", nil)
	req.Header.Set("Remote-User", "mdopp")
	req.Header.Set("Remote-Groups", "family,admins")
	req.Header.Set("Accept-Language", "en")
	rec := httptest.NewRecorder()
	Hauskarte(cfg).ServeHTTP(rec, req)
	mustContain(t, rec.Body.String(), "Delete map …", "the devices&#39; places on this map", "Yes, delete map")
}

// Why not now, instead of the button: he is cleaning; the map has a name
// (HA shows it by name, not its id); out of reach or no such select: nothing.
func TestKarteLoeschenNichtJetzt(t *testing.T) {
	fake, cfg, _ := geraeteHaus(t)
	page := func() string {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1", "mdopp", "family,admins")
		return body
	}
	vac := map[string]any{"friendly_name": "Robert", "supported_features": 13180.0 + 16384}
	fake.Set(robert, "cleaning", vac)
	mustContain(t, page(), `<p class=k id=karte-loeschen>Robert saugt gerade. Lösch seine Karte, wenn er wieder in der Station steht.</p>`)
	fake.Set(robert, "docked", vac)
	fake.Set(aktiveKarte, "Erdgeschoss", map[string]any{"options": []any{"Erdgeschoss"}})
	body := page()
	mustContain(t, body, `<p class=k id=karte-loeschen>Die Karte von Robert hat einen eigenen Namen`)
	mustNotContain(t, body, "tun value=karte-loeschen")
	fake.Set(aktiveKarte, "422199614", nil)
	fake.Set(robert, "unavailable", vac)
	mustNotContain(t, page(), "id=karte-loeschen", "tun value=karte-loeschen")
}

// Yes: the one command goes to HA — send_command setCachedMapInfo, act del,
// the map's id — the devices on that map are taken off it (another map's
// stay), and the page says Robert draws the map anew; no button again.
func TestKarteLoeschenJa(t *testing.T) {
	fake, cfg, store := geraeteHaus(t)
	if err := store.Setze("light.flur", plaetze.Platz{X: 0.5, Y: 0.5, Karte: "image.oben_karte"}); err != nil {
		t.Fatal(err)
	}
	rec := post(t, Hauskarte(cfg), HauskartePath, loeschForm("422199614"), "ben", map[string]string{"Remote-Groups": "admins"})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != HauskartePath+"?einrichten=1&karte-geloescht="+robert+"#karte-loeschen" {
		t.Fatalf("deleted: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	calls := fake.Calls()
	if len(calls) != 1 || calls[0].Domain != "vacuum" || calls[0].Service != "send_command" ||
		fmt.Sprint(calls[0].Data) != "map[command:setCachedMapInfo entity_id:"+robert+" params:map[act:del mid:422199614]]" {
		t.Fatalf("calls %+v", calls)
	}
	if ps, _ := store.Auf(karteID, "", true); len(ps) != 0 {
		t.Errorf("places left on the deleted map: %v", ps)
	}
	if ps, _ := store.Auf("image.oben_karte", "", true); len(ps) != 1 {
		t.Errorf("another map's places went too: %v", ps)
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?einrichten=1&karte-geloescht="+robert, "ben", "admins")
	mustContain(t, body, `<p class=k role=status id=karte-loeschen>Robert zeichnet die Karte beim nächsten Saugen neu.</p>`)
	mustNotContain(t, body, "Ja, Karte löschen")
}

// Refused, and HA hears nothing: not an admin, not from Homes' page, a map
// other than the page showed, another robot, Robert cleaning. HA not
// taking it, or not answering in time: said in a sentence, the places stay.
func TestKarteLoeschenNein(t *testing.T) {
	fake, cfg, store := geraeteHaus(t)
	admin := map[string]string{"Remote-Groups": "family,admins", "X-Homes-Skript": "1"}
	for _, c := range []struct {
		form   url.Values
		user   string
		hdr    map[string]string
		code   int
		saying string
	}{
		{loeschForm("422199614"), "anna", map[string]string{"Remote-Groups": "family"}, http.StatusForbidden, "löscht ein Admin"},
		{loeschForm("422199614"), "mdopp", map[string]string{"Remote-Groups": "family,admins", "Sec-Fetch-Site": "cross-site"}, http.StatusForbidden, "löscht ein Admin"},
		{loeschForm("1"), "mdopp", admin, http.StatusConflict, "Lade die Seite neu"},
		{loeschForm(""), "mdopp", admin, http.StatusConflict, "Lade die Seite neu"},
		{url.Values{"tun": {"karte-loeschen"}, "geraet": {"vacuum.anderer"}, "karte": {"422199614"}}, "mdopp", admin, http.StatusConflict, "Lade die Seite neu"},
		{url.Values{"tun": {"karte-loeschen"}, "geraet": {"light.kueche"}, "karte": {"422199614"}}, "mdopp", admin, http.StatusConflict, "Lade die Seite neu"},
	} {
		rec := post(t, Hauskarte(cfg), HauskartePath, c.form, c.user, c.hdr)
		if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.saying) {
			t.Errorf("%v as %s: %d %q", c.form, c.user, rec.Code, rec.Body)
		}
	}
	vac := map[string]any{"friendly_name": "Robert", "supported_features": 13180.0 + 16384}
	fake.Set(robert, "cleaning", vac)
	if rec := post(t, Hauskarte(cfg), HauskartePath, loeschForm("422199614"), "mdopp", admin); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Robert saugt gerade") {
		t.Errorf("cleaning: %d %q", rec.Code, rec.Body)
	}
	if n := len(fake.Calls()); n != 0 {
		t.Fatalf("a refused delete reached HA: %d calls", n)
	}
	fake.Set(robert, "docked", vac)

	fake.FailCalls(500)
	if rec := post(t, Hauskarte(cfg), HauskartePath, loeschForm("422199614"), "mdopp", admin); rec.Code != http.StatusBadGateway ||
		rec.Body.String() != "Home Assistant hat den Auftrag nicht angenommen, die Karte ist noch da. Versuch es später noch einmal.\n" {
		t.Errorf("HA refused: %d %q", rec.Code, rec.Body)
	}
	fake.FailCalls(0)

	defer func(d time.Duration) { karteLoeschenZeit = d }(karteLoeschenZeit)
	karteLoeschenZeit = time.Nanosecond // HA does not answer in time
	if rec := post(t, Hauskarte(cfg), HauskartePath, loeschForm("422199614"), "mdopp", admin); rec.Code != http.StatusGatewayTimeout ||
		!strings.Contains(rec.Body.String(), "Home Assistant hat nach 20 Sekunden nicht geantwortet. Ob die Karte gelöscht ist, ist nicht sicher") {
		t.Errorf("timed out: %d %q", rec.Code, rec.Body)
	}
	if ps, _ := store.Auf(karteID, "", true); len(ps) != 5 {
		t.Errorf("places changed though the map was not deleted: %v", ps)
	}
}

// The map deleted, but the places file does not write: said so, with the
// way to take them off by hand — never „done“.
func TestKarteLoeschenPlaetzeBleiben(t *testing.T) {
	fake, cfg, _ := geraeteHaus(t)
	dir := t.TempDir()
	cfg.Plaetze = plaetze.Open(dir)
	if err := os.WriteFile(filepath.Join(dir, plaetze.File), []byte("{kaputt"), 0o600); err != nil {
		t.Fatal(err)
	}
	rec := post(t, Hauskarte(cfg), HauskartePath, loeschForm("422199614"), "mdopp", map[string]string{"Remote-Groups": "family,admins", "X-Homes-Skript": "1"})
	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "Die Karte ist gelöscht, aber die Plätze der Geräte ließen sich nicht entfernen.") {
		t.Errorf("places not removed: %d %q", rec.Code, rec.Body)
	}
	if n := len(fake.Calls()); n != 1 {
		t.Errorf("calls: %d", n)
	}
}

func loeschForm(karte string) url.Values {
	return url.Values{"tun": {"karte-loeschen"}, "geraet": {robert}, "karte": {karte}}
}
