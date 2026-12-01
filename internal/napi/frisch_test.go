package napi

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
)

// Owner 2026-12-01 (frisch vor dem Schreiben): before the phone writes a correction it sends the
// contact's card as it is now. Homes puts it into the mirror and answers what is still right to
// write; the name the phone has changed meanwhile is not in it, it waits as a conflict. Only the
// device's person's correction; a broken card or another contact's is refused in words.
func TestKorrekturFrischVorDemSchreiben(t *testing.T) {
	fake := davfake.New("homes", "pw")
	t.Cleanup(fake.Close)
	fake.AddAddressBook("/anna/handy-kontakte/", "Handy-Kontakte")
	dav := &caldav.Client{URL: fake.URL, User: "homes", Password: "pw"}
	alt := "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:k1\r\nFN:Hans Meier\r\nN:Meier;Hans;;;\r\nORG:Bäckerei Berg\r\nX-HOMES-NAMENSZEILE:7;0\r\nEND:VCARD\r\n"
	cards, _ := caldav.SplitCards(alt)
	if _, err := dav.Mirror(t.Context(), "/anna/handy-kontakte/", "Handy-Kontakte", cards); err != nil {
		t.Fatal(err)
	}
	store := &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	v := namen.Name{Vorname: "Hans", Nachname: "Meier", Anzeige: "Hans Meier", Zeile: 7, Version: "0"}
	n := namen.Name{Vorname: "Hans", Nachname: "Meyer"}
	ct := caldav.Contact{UID: "k1", Name: "Hans Meier", Teile: v, Company: "Bäckerei Berg"}
	f, err := store.FuersTelefon("anna", ct, []kontaktantwort.Aenderung{
		{Art: kontaktantwort.ArtName, Vorher: v.Text(), Nachher: n.Text(), VorherTeile: &v, NachherTeile: &n},
		{Art: "position", Nachher: "Bäcker"},
	})
	if err != nil {
		t.Fatal(err)
	}
	people := map[string]string{"anna1": "anna", "ben1": "ben"}
	h := Handler(Config{Validate: StaticValidator([]string{"anna1", "ben1"}), Haushalt: haushalt.Config{Contacts: dav},
		Antworten: store, Whoami: func(b string) (string, bool) { p, ok := people[b]; return p, ok }})
	call := func(bearer, path, body string) (int, string) {
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+bearer)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	jetzt := strings.NewReplacer("Meier", "Maier", "7;0", "7;1").Replace(alt)
	body, _ := json.Marshal(map[string]string{"karte": jetzt})
	pfad := "/napi/kontakte/korrekturen/" + f.ID + "/frisch"
	if code, _ := call("ben1", pfad, string(body)); code != 404 {
		t.Errorf("ben's device checks anna's: %d", code)
	}
	for _, kaputt := range []string{`{"karte":"BEGIN:VCARD"}`, `nicht json`, `{"karte":""}`} {
		if code, said := call("anna1", pfad, kaputt); code != 400 || !strings.Contains(said, "nicht lesbar") {
			t.Errorf("%s: %d %s", kaputt, code, said)
		}
	}
	andere, _ := json.Marshal(map[string]string{"karte": strings.Replace(jetzt, "UID:k1", "UID:k2", 1)})
	if code, said := call("anna1", pfad, string(andere)); code != 409 || !strings.Contains(said, "nicht die dieses Kontakts") {
		t.Errorf("another contact's card: %d %s", code, said)
	}
	code, said := call("anna1", pfad, string(body))
	if code != 200 {
		t.Fatalf("frisch: %d %s", code, said)
	}
	var got struct {
		Korrektur struct {
			ID          string `json:"id"`
			Aenderungen []struct {
				Nr  int    `json:"nr"`
				Art string `json:"art"`
			} `json:"aenderungen"`
		} `json:"korrektur"`
	}
	if json.Unmarshal([]byte(said), &got); got.Korrektur.ID != f.ID || len(got.Korrektur.Aenderungen) != 1 || got.Korrektur.Aenderungen[0].Art != "position" || got.Korrektur.Aenderungen[0].Nr != 1 {
		t.Fatalf("what is still to write: %s", said)
	}
	if st := fake.Objects()["/anna/handy-kontakte/"+caldav.CardHref("k1")]; !strings.Contains(st, "N:Maier;Hans;;;\r\n") {
		t.Errorf("the mirror has the fresh card:\n%s", st)
	}
	if k := store.Konflikte("anna", "k1"); len(k) != 1 {
		t.Errorf("the name waits as a conflict: %v", k)
	}
	if st := store.KarteHolen("anna", "k1"); !st.Frisch {
		t.Errorf("the card counts as fresh: %+v", st)
	}
	if code, _ := call("anna1", "/napi/kontakte/korrekturen/nix/frisch", string(body)); code != 404 {
		t.Errorf("nothing waits: %d", code)
	}
}

// Owner 2026-12-01: a contact's page opened asks the phone for that one card — a karte frame {uid}
// on the streams of the viewer's devices only, and false when none listens; the card it sends goes
// into the mirror and the page is told.
func TestKarteFrameUndKarte(t *testing.T) {
	fake := davfake.New("homes", "pw")
	t.Cleanup(fake.Close)
	fake.AddAddressBook("/anna/handy-kontakte/", "Handy-Kontakte")
	dav := &caldav.Client{URL: fake.URL, User: "homes", Password: "pw"}
	store := &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	people := map[string]string{"anna1": "anna", "ben1": "ben"}
	h := Handler(Config{Validate: StaticValidator([]string{"anna1", "ben1"}), Haushalt: haushalt.Config{Contacts: dav},
		Antworten: store, Whoami: func(b string) (string, bool) { p, ok := people[b]; return p, ok }})
	srv := httptest.NewServer(h)
	defer srv.Close()
	if st := store.KarteHolen("anna", "k1"); st.Gefragt {
		t.Fatal("no device listens: nothing asked")
	}
	resp, anna := stream(t, srv.URL, "anna1")
	defer resp.Body.Close()
	respB, ben := stream(t, srv.URL, "ben1")
	defer respB.Body.Close()
	time.Sleep(50 * time.Millisecond)
	store.KarteHolen("anna", "x") // within its wait: no second ask of "k1" below is mixed with this one
	if st := store.KarteHolen("anna", "k1"); !st.Gefragt {
		t.Fatal("anna's phone listens: asked")
	}
	frames := func(lines <-chan string) []string {
		var out []string
		deadline := time.After(150 * time.Millisecond)
		for {
			select {
			case l := <-lines:
				if l != "" && l[0] != ':' {
					out = append(out, l)
				}
			case <-deadline:
				return out
			}
		}
	}
	if got := frames(anna); len(got) != 4 || got[2] != "event: karte" || got[3] != `data: {"uid":"k1"}` {
		t.Errorf("anna's stream: %q", got)
	}
	if got := frames(ben); len(got) != 0 {
		t.Errorf("ben hears anna's: %q", got)
	}
	var told []string
	store.KartenBeobachten(func(wer, uid string) { told = append(told, wer+"/"+uid) })
	karte, _ := json.Marshal(map[string]string{"karte": "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:k1\r\nFN:Hans Maier\r\nN:Maier;Hans;;;\r\nEND:VCARD\r\n"})
	req := httptest.NewRequest("POST", "/napi/kontakte/karte", strings.NewReader(string(karte)))
	req.Header.Set("Authorization", "Bearer anna1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || len(told) != 1 || told[0] != "anna/k1" || !strings.Contains(fake.Objects()["/anna/handy-kontakte/"+caldav.CardHref("k1")], "N:Maier;Hans;;;") {
		t.Fatalf("the card: %d %s %v", rec.Code, rec.Body.String(), told)
	}
	if fake.Objects()["/ben/handy-kontakte/"+caldav.CardHref("k1")] != "" {
		t.Error("into another's mirror")
	}
}
