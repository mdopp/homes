package pages

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/gast"
)

// gaesteReq is an admin's (or, groups "family", a person's) request to Box → Gäste.
func gaesteReq(t *testing.T, h http.HandlerFunc, method string, form url.Values, groups string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, GaestePath, strings.NewReader(form.Encode()))
	req.Host = "www.box.test"
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Remote-Groups", groups)
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
	}
	rec := httptest.NewRecorder()
	bewachtAdmin(h)(rec, req)
	return rec
}

var gastLinkRE = regexp.MustCompile(`value="(https://www\.box\.test/gast/[A-Za-z0-9_-]{43})"`)

// Box → Gäste, für jede Sicht: der Admin sieht die Seite, wer nur zur
// Familie gehört, landet auf Start; ohne Home Assistant gibt es sie nicht.
func TestGaesteNurAdmins(t *testing.T) {
	_, cfg, _ := gastHaus(t)
	if rec := gaesteReq(t, Gaeste(cfg), "GET", nil, "family"); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/start" {
		t.Errorf("a person: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if rec := gaesteReq(t, Gaeste(cfg), "POST", url.Values{"geraet": {"light.flur"}}, "family"); rec.Code != http.StatusForbidden {
		t.Errorf("a person's post: %d", rec.Code)
	}
	rec := gaesteReq(t, Gaeste(cfg), "GET", nil, "family,admins")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Gast einladen") {
		t.Errorf("an admin: %d", rec.Code)
	}
	cfg.HA = nil
	if rec := gaesteReq(t, Gaeste(cfg), "GET", nil, "admins"); rec.Code != http.StatusNotFound {
		t.Errorf("without HA: %d", rec.Code)
	}
}

// Das Formular nennt je Raum „Alles in …“ und jedes Ding, das ein Gast
// haben darf; ein Tor, ein Schloss, eine Automation, Verstecktes nie.
func TestGaesteFormularZeigtNurGeeignetes(t *testing.T) {
	_, cfg, _ := gastHaus(t)
	_, body, _ := strings.Cut(gaesteReq(t, Gaeste(cfg), "GET", nil, "admins").Body.String(), "<h1>")
	for _, want := range []string{`name=raum value="Küche"`, "Alles in Küche, auch was später dazukommt", `name=geraet value="light.kueche"`, `name=geraet value="cover.kueche"`,
		`name=geraet value="media_player.radio"`, `name=geraet value="light.bad"`, "Bis ich sie beende", "type=date", "Einladung anlegen", `data-laeuft="Legt an …"`,
		"Oma", "gilt, bis du sie beendest", "1 Raum, 3 Geräte", "noch nicht benutzt", ">Beenden<"} {
		if !strings.Contains(body, want) {
			t.Errorf("no %q", want)
		}
	}
	for _, not := range []string{"cover.garage", "lock.haustuer", "automation.kueche", "light.versteckt"} {
		if strings.Contains(body, `value="`+not+`"`) {
			t.Errorf("offers %s", not)
		}
	}
}

// Anlegen zeigt den Link einmal, mit „Auf NFC-Anhänger schreiben“ (nur der Link); die Datei hält ihn
// nicht; der Link öffnet die Seite des Gasts; ein Neuladen zeigt ihn nicht mehr.
func TestGaesteAnlegenZeigtLinkEinmal(t *testing.T) {
	_, cfg, _ := gastHaus(t)
	h := Gaeste(cfg)
	rec := gaesteReq(t, h, "POST", url.Values{"name": {"Paul"}, "raum": {"Flur"}, "geraet": {"light.bad"}, "dauer": {"bis"}, "bis": {time.Now().AddDate(0, 0, 2).Format(time.DateOnly)}}, "admins")
	body := rec.Body.String()
	m := gastLinkRE.FindStringSubmatch(body)
	if rec.Code != http.StatusOK || m == nil || !strings.Contains(body, "Die Einladung für Paul ist fertig.") || !strings.Contains(body, "Auf NFC-Anhänger schreiben") ||
		!strings.Contains(body, "records:[{recordType:'url',data:l}]") || !strings.Contains(body, "NFC-Anhänger beschreiben geht mit Chrome auf Android.") ||
		!strings.Contains(body, "data-kopieren") || !strings.Contains(body, "Homes zeigt ihn nur jetzt") {
		t.Fatalf("%d\n%s", rec.Code, body)
	}
	raw, _ := os.ReadFile(cfg.Gaeste.Pfad)
	token := strings.TrimPrefix(m[1], "https://www.box.test/gast/")
	if strings.Contains(string(raw), token) {
		t.Fatal("the token is in the file")
	}
	mustContain(t, body, "<svg role=img", "QR-Code zum Link")
	gastDrin(t, cfg, token, "Paul")
	guest := gastReq(t, Gast(cfg), "GET", GastPrefix+token, zuhauseIP, nil, nil)
	if !strings.Contains(guest.Body.String(), "Hallo Paul") || !strings.Contains(guest.Body.String(), "Flurlampe oben") || !strings.Contains(guest.Body.String(), "Badlicht") ||
		strings.Contains(guest.Body.String(), "Küchenlicht") || !strings.Contains(guest.Body.String(), "Der Link gilt bis einschließlich") {
		t.Fatalf("the new link's page:\n%s", guest.Body)
	}
	again := gaesteReq(t, h, "GET", nil, "admins").Body.String()
	if gastLinkRE.MatchString(again) || !strings.Contains(again, "Paul") {
		t.Fatalf("the link again, or Paul missing:\n%s", again)
	}
}

// Beenden fragt erst; danach sagt die Seite es, der Link geht nicht mehr,
// die Zeile sagt „beendet am“ ohne Knopf.
func TestGaesteBeenden(t *testing.T) {
	_, cfg, token := gastHaus(t)
	h := Gaeste(cfg)
	all, _ := cfg.Gaeste.Alle()
	page := gaesteReq(t, h, "GET", nil, "admins").Body.String()
	if !strings.Contains(page, "Die Einladung für Oma beenden? Der Link geht dann sofort nicht mehr.") || !strings.Contains(page, `value="`+all[0].ID+`"`) {
		t.Fatalf("no question:\n%s", page)
	}
	rec := gaesteReq(t, h, "POST", url.Values{"geraet": {all[0].ID}, "tun": {"beenden"}, "bestaetigt": {"ja"}}, "admins")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Die Einladung für Oma ist beendet.") || !strings.Contains(rec.Body.String(), "beendet am") {
		t.Fatalf("%d\n%s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), `value="`+all[0].ID+`"`) {
		t.Error("an ended one still has its button")
	}
	if g := gastReq(t, Gast(cfg), "GET", GastPrefix+token, zuhauseIP, nil, nil); g.Code != http.StatusNotFound {
		t.Fatalf("the ended link: %d", g.Code)
	}
	if rec := gaesteReq(t, h, "POST", url.Values{"geraet": {"ffffffffffffffff"}, "tun": {"beenden"}}, "admins"); !strings.Contains(rec.Body.String(), "Diese Einladung gibt es nicht mehr.") {
		t.Fatalf("an unknown one: %s", rec.Body)
	}
}

// Was nicht passt, sagt die Seite in einem Satz, und das Formular bleibt,
// wie es geschickt wurde; eine fremde Seite darf nichts anlegen.
func TestGaesteFehler(t *testing.T) {
	_, cfg, _ := gastHaus(t)
	h := Gaeste(cfg)
	for _, c := range []struct {
		form url.Values
		says string
	}{
		{url.Values{"name": {"Leer"}, "dauer": {"immer"}}, "Wähl mindestens einen Raum oder ein Gerät aus."},
		{url.Values{"geraet": {"light.bad"}, "dauer": {"bis"}, "bis": {"2020-01-01"}}, "Wähl ein Datum ab heute."},
		{url.Values{"geraet": {"light.bad"}, "dauer": {"bis"}, "bis": {"morgen"}}, "Wähl ein Datum ab heute."},
		{url.Values{"name": {strings.Repeat("x", gast.NameLaenge+1)}, "geraet": {"light.bad"}, "dauer": {"immer"}}, "höchstens 40 Zeichen"},
	} {
		rec := gaesteReq(t, h, "POST", c.form, "admins")
		if !strings.Contains(rec.Body.String(), c.says) || gastLinkRE.MatchString(rec.Body.String()) {
			t.Errorf("%v: %s", c.form, rec.Body)
		}
	}
	rec := gaesteReq(t, h, "POST", url.Values{"name": {"Leer"}, "raum": {"Küche"}, "geraet": {"light.bad"}, "dauer": {"bis"}, "bis": {"2020-01-01"}}, "admins")
	for _, kept := range []string{`value="Leer"`, `value="Küche" checked`, `value="light.bad" checked`, `value="2020-01-01"`} {
		if !strings.Contains(rec.Body.String(), kept) {
			t.Errorf("not kept: %s", kept)
		}
	}
	req := httptest.NewRequest("POST", GaestePath, strings.NewReader(url.Values{"geraet": {"light.bad"}, "dauer": {"immer"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Remote-Groups", "admins")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	bewacht(h).ServeHTTP(w, req)
	if all, _ := cfg.Gaeste.Alle(); w.Code != http.StatusForbidden || len(all) != 1 {
		t.Fatalf("a cross-site post: %d, %d invitations", w.Code, len(all))
	}
}

// Box → Haushalt hat die Zeile „Gäste“ mit den offenen Einladungen.
func TestHaushaltZeigtGaeste(t *testing.T) {
	_, cfg, _ := gastHaus(t)
	if got := gaesteZeile(cfg.Gaeste, time.Now()); got != "1 Einladung offen" {
		t.Fatalf("%q", got)
	}
	all, _ := cfg.Gaeste.Alle()
	cfg.Gaeste.Beenden(all[0].ID)
	if got := gaesteZeile(cfg.Gaeste, time.Now()); got != "Licht für Gäste, mit einem Link" {
		t.Fatalf("%q", got)
	}
}
