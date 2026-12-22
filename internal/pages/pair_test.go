package pages

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/devices"
)

// haus#6: the app opens <server>/pair-device in a Custom Tab after the person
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
	if !strings.Contains(body, "cloud.dopp.homes://setup?server="+url.QueryEscape("https://homes.example")+"&amp;token=homes_device_") {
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

// Onboarding 2026-11-30: the pairing page says where the pairing is
// removed again, where that viewer can: Box → Telefone is the admins'
// (adminOnly), so a family member is told the app's „Kopplung aufheben“.
func TestPairDeviceSaysWhereToRemoveItPerViewer(t *testing.T) {
	store, _ := devices.Open(t.TempDir())
	h := PairDevice(store, StartConfig{})
	for _, c := range []struct{ user, groups, want, not string }{
		{"anna", "family,admins", "Box → Telefone", "Kopplung aufheben"}, // the owner, an admin
		{"carola", "family", "„Kopplung aufheben“", "Box → Telefone"},    // another person
		{"ben", "admins", "Box → Telefone", "Kopplung aufheben"},         // an admin who is not the owner
	} {
		req := httptest.NewRequest("GET", "/pair-device", nil)
		req.Header.Set("Remote-User", c.user)
		req.Header.Set("Remote-Groups", c.groups)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		body := rec.Body.String()
		if rec.Code != 200 || !strings.Contains(body, c.want) || strings.Contains(body, c.not) {
			t.Errorf("%s: want %q, not %q:\n%s", c.user, c.want, c.not, body)
		}
	}
	// the Geräte page itself stays the admins': a family member is sent away
	req := httptest.NewRequest("GET", "/box/geraete", nil)
	req.Header.Set("Remote-User", "carola")
	req.Header.Set("Remote-Groups", "family")
	rec := httptest.NewRecorder()
	bewachtAdmin(Geraete(store, "https://homes.example", StartConfig{}))(rec, req)
	if rec.Code == 200 {
		t.Errorf("Box → Telefone opened for a family member: %d", rec.Code)
	}
}
