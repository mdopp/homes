package pages

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/devices"
)

// The app of before the code (ADR 0011 §5), until the old way ends. haus#6: it
// opens <server>/pair-device in a Custom Tab after the person
// enters the address; Authelia logs them in, they confirm, and the redirect
// to cloud.dopp.homes://pair#token=homes_device_… hands the token to the app
// (the new app's scheme and prefix, haus#26). A GET mints nothing.
func TestPairDeviceFromThePhone(t *testing.T) {
	store, err := devices.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := PairDevice(store, StartConfig{})
	req := httptest.NewRequest("GET", "/pair-device", nil)
	req.Header.Set("Remote-User", "anna")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "<form method=post") || len(store.List()) != 0 {
		t.Fatalf("GET shows a confirm form and mints nothing: %d %d\n%s", rec.Code, len(store.List()), rec.Body.String())
	}
	req = httptest.NewRequest("POST", "/pair-device", strings.NewReader("name=Pixel"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Remote-User", "anna")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	loc := rec.Header().Get("Location")
	if rec.Code != 302 || !strings.HasPrefix(loc, "cloud.dopp.homes://pair#token=homes_device_") || !strings.Contains(loc, "&id=") {
		t.Fatalf("POST redirects to the app with the token in the fragment: %d %q", rec.Code, loc)
	}
	list := store.List()
	if len(list) != 1 || list[0].UID != "anna" || list[0].Name != "Pixel" {
		t.Fatalf("one device for anna: %+v", list)
	}
	tok := strings.SplitN(strings.TrimPrefix(loc, "cloud.dopp.homes://pair#token="), "&", 2)[0]
	if d, ok := store.Lookup(tok); !ok || d.UID != "anna" {
		t.Fatal("the token in the redirect is the device's")
	}
	req = httptest.NewRequest("POST", "/pair-device", strings.NewReader("name=x"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 403 || len(store.List()) != 1 {
		t.Fatalf("without a Remote-User nothing is minted: %d", rec.Code)
	}
}

// haus#6: the Geräte page offers what works. The app registers only
// <scheme>://pair as a link; <scheme>://setup is QR content, so it is shown as
// text to put into a QR code, and the address to type into the app is named.
func TestGeraeteOffersWhatWorks(t *testing.T) {
	store, _ := devices.Open(t.TempDir())
	req := httptest.NewRequest("POST", "/box/geraete", strings.NewReader("name=Pixel"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Remote-User", "anna")
	req.Header.Set("Remote-Groups", "admins")
	rec := httptest.NewRecorder()
	Geraete(store, "https://homes.example", StartConfig{}).ServeHTTP(rec, req)
	body := rec.Body.String()
	if !strings.Contains(body, "cloud.dopp.homes://setup?server="+url.QueryEscape("https://homes.example")+"&amp;code=") || strings.Contains(body, "homes_device_") || len(store.List()) != 0 {
		t.Fatalf("the QR content is the new app's setup URI:\n%s", body)
	}
	if strings.Contains(body, `href="cloud.dopp.homes://setup`) {
		t.Fatalf("the setup URI is a link the app does not open:\n%s", body)
	}
	if !strings.Contains(body, "https://homes.example") || !strings.Contains(body, "QR") {
		t.Fatalf("the page names the address for the app and the QR content:\n%s", body)
	}
	// onboarding 2026-11-30: the QR's token is the admin's own, so it never invites one for another person's phone
	if !strings.Contains(body, "Er gehört dir (anna)") || strings.Contains(body, "Pixel von Martin") {
		t.Fatalf("the QR's access is said to be the admin's own:\n%s", body)
	}
}

// Everyone removes their own phones, on the page that pairs them: the owner
// of a phone sees and removes it; another person and an admin who is not the
// owner see theirs only, and cannot remove it here (the admins' page can).
func TestAPersonRemovesTheirOwnPhonePerViewer(t *testing.T) {
	store, _ := devices.Open(t.TempDir())
	h := bewacht(PairDevice(store, StartConfig{}))
	d, tok, _ := store.Mint("Annas Pixel", "anna")
	for _, c := range []struct{ user, groups string }{{"carola", "family"}, {"ben", "family,admins"}} {
		if body := frag(h, "GET", "/pair-device", c.user, c.groups, nil).Body.String(); strings.Contains(body, "Annas Pixel") || strings.Contains(body, "Deine Telefone") {
			t.Errorf("%s sees anna's phone:\n%s", c.user, body)
		}
		if rec := frag(h, "POST", "/pair-device", c.user, c.groups, url.Values{"entfernen": {d.ID}}); rec.Code != 404 || !store.Gibt(d.ID) {
			t.Errorf("%s removes anna's phone: %d", c.user, rec.Code)
		}
	}
	mustContain(t, frag(h, "GET", "/pair-device", "anna", "family", nil).Body.String(), "Deine Telefone", "Annas Pixel", "90 Tage", "name=entfernen value="+d.ID)
	if rec := frag(h, "POST", "/pair-device", "anna", "family", url.Values{"entfernen": {d.ID}}); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/pair-device" {
		t.Errorf("anna removes hers: %d %v", rec.Code, rec.Header())
	}
	if _, ok := store.Lookup(tok); ok {
		t.Error("the removed phone still gets in")
	}
}

// einloesen is the app at POST /napi/koppeln: the status and Homes' answer.
func einloesen(h http.Handler, code, geheimnis string, hdr ...string) (int, map[string]string) {
	b, _ := json.Marshal(map[string]string{"code": code, "geheimnis": geheimnis})
	req := httptest.NewRequest("POST", KoppelnPath, bytes.NewReader(b))
	for i := 0; i < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]string
	json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Header().Get("Cache-Control") != "no-store" {
		out["fehler"] = "the answer may be kept"
	}
	return rec.Code, out
}

// The new way, whole (ADR 0011): the app names its secret's fingerprint, the
// person confirms, the link carries a code and no token, and only the secret
// turns it into the person's token, once. Nothing of it is in the log.
func TestTheLinkCarriesACodeOnlyItsAppCanUse(t *testing.T) {
	var protokoll bytes.Buffer
	log.SetOutput(&protokoll)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	const geheimnis = "0123456789-0123456789-0123456789-0123456789"
	store, _ := devices.Open(t.TempDir())
	seite, app := bewacht(PairDevice(store, StartConfig{})), Koppeln(store)
	summe := devices.Pruefsumme(geheimnis)
	pfad := "/pair-device?pruefsumme=" + summe

	mustContain(t, frag(seite, "GET", pfad, "anna", "family", nil).Body.String(), "action="+pfad+" data-ganz>")
	rec := frag(seite, "POST", pfad, "anna", "family", url.Values{"name": {"Pixel"}})
	loc := rec.Header().Get("Location")
	code, ok := strings.CutPrefix(loc, "cloud.dopp.homes://pair#code=")
	if rec.Code != 302 || !ok || code == "" || strings.Contains(loc, "token") || strings.Contains(loc, "homes_device_") || len(store.List()) != 0 {
		t.Fatalf("the link: %d %q, %d devices", rec.Code, loc, len(store.List()))
	}
	if st, out := einloesen(app, code, "ein anderes"); st != 410 || out["token"] != "" || !strings.Contains(out["fehler"], "gilt nicht mehr") {
		t.Errorf("another app's secret: %d %v", st, out)
	}
	if st, out := einloesen(app, code, ""); st != 410 || out["token"] != "" {
		t.Errorf("no secret: %d %v", st, out)
	}
	st, out := einloesen(app, code, geheimnis)
	if d, ok := store.Lookup(out["token"]); st != 200 || !ok || d.UID != "anna" || d.Name != "Pixel" || d.ID != out["id"] {
		t.Fatalf("the app itself: %d %v", st, out)
	}
	if st, out := einloesen(app, code, geheimnis, "Accept-Language", "fr"); st != 410 || !strings.Contains(out["fehler"], "Recommence") {
		t.Errorf("a second time, in French: %d %v", st, out)
	}
	for _, geheim := range []string{code, geheimnis, summe, out["token"], "anna", "Pixel"} {
		if strings.Contains(protokoll.String(), geheim) {
			t.Errorf("the log tells %q:\n%s", geheim, protokoll.String())
		}
	}
}

// A fingerprint that is none is refused, and never paired the old way; a phone
// removed on the way keeps the pairing the app began.
func TestABrokenFingerprintIsNotTheOldWay(t *testing.T) {
	store, _ := devices.Open(t.TempDir())
	h := bewacht(PairDevice(store, StartConfig{}))
	form := map[string]url.Values{"POST": {"name": {"Pixel"}}}
	for _, s := range []string{"", "x", "%22%3E%3Cscript%3E"} {
		for _, m := range []string{"GET", "POST"} {
			if rec := frag(h, m, "/pair-device?pruefsumme="+s, "anna", "family", form[m]); rec.Code != 400 || rec.Header().Get("Location") != "" || !strings.Contains(rec.Body.String(), "noch einmal") {
				t.Errorf("%s %q: %d %s", m, s, rec.Code, rec.Body.String())
			}
		}
	}
	if len(store.List()) != 0 {
		t.Error("a device was made")
	}
	d, _, _ := store.Mint("Alt", "anna")
	pfad := "/pair-device?pruefsumme=" + devices.Pruefsumme("s")
	if rec := frag(h, "POST", pfad, "anna", "family", url.Values{"entfernen": {d.ID}}); rec.Header().Get("Location") != pfad {
		t.Errorf("after Entfernen: %q", rec.Header().Get("Location"))
	}
}

// No page asks for a token, whoever's; and one address tries only so often,
// while another still gets through.
func TestKoppelnIsTheAppsAloneAndLimited(t *testing.T) {
	store, _ := devices.Open(t.TempDir())
	h := Koppeln(store)
	code := store.Anbieten("", "anna", devices.Pruefsumme("s"))
	for _, hdr := range [][]string{{"Sec-Fetch-Site", "cross-site"}, {"Sec-Fetch-Site", "same-origin"}, {"Origin", "https://evil.example"}, {"Origin", "null"}} {
		if st, out := einloesen(h, code, "s", hdr...); st != 403 || out["token"] != "" || out["fehler"] == "" {
			t.Errorf("%v: %d %v", hdr, st, out)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", KoppelnPath, strings.NewReader("kein JSON")))
	if rec.Code != 400 {
		t.Errorf("no JSON: %d", rec.Code)
	}
	st, out := 0, map[string]string{}
	for range 11 {
		st, out = einloesen(h, "geraten", "s", "X-Forwarded-For", "203.0.113.7")
	}
	if st != 429 || !strings.Contains(out["fehler"], "Warte") {
		t.Errorf("the eleventh try: %d %v", st, out)
	}
	if st, _ := einloesen(h, code, "s", "X-Forwarded-For", "192.168.1.5"); st != 200 {
		t.Errorf("another address: %d", st)
	}
}
