package pages

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/notify"
	"github.com/mdopp/homes/internal/notify/notifyfake"
	"github.com/mdopp/homes/internal/warten"
)

// Merge, rename, delete, split (owner 2026-11-30): one change per card that changes, everyone in it
// once; a name that cannot be one, a group too few, another person's: refused in words, nothing sent.
func TestSeiteAppGruppenAendern(t *testing.T) {
	merge := url.Values{"tun": {"zusammenlegen"}, "g": {"Renegades", "TFC", "TFC ORGA"}, "name": {"Renegades"}}
	for _, c := range []struct {
		name, seite string
		mit         url.Values
		satz, will  string
	}{
		{"merged", "", merge, "", "gi: TFC>, TFC ORGA> | t: renegades>, >Renegades | v: TFC>, >Renegades"},
		{"into a new name", "", url.Values{"tun": {"zusammenlegen"}, "g": {"Kita", "TFC ORGA"}, "name": {""}, "name-neu": {"  Die   Truppe "}}, "", "gi: TFC ORGA>, >Die Truppe | t: Kita>, >Die Truppe"},
		{"one alone", "", url.Values{"tun": {"zusammenlegen"}, "g": {"TFC"}, "name": {"X"}}, "Hake mindestens zwei Gruppen an", ""},
		{"the phone's own name", "", url.Values{"tun": {"zusammenlegen"}, "g": merge["g"], "name-neu": {"my contacts"}}, "„my contacts“ ist eine Gruppe deines Telefons selbst.", ""},
		{"renamed", "Renegades", url.Values{"tun": {"umbenennen"}, "gruppe": {"Renegades"}, "name": {"Kicker"}}, "", "gi: Renegades>, >Kicker | t: renegades>, >Kicker | u: Renegades>, >Kicker"},
		{"too long", "Renegades", url.Values{"tun": {"umbenennen"}, "gruppe": {"Renegades"}, "name": {strings.Repeat("x", 61)}}, "Der Name der Gruppe ist zu lang", ""},
		{"nothing changes", "Kita", url.Values{"tun": {"umbenennen"}, "gruppe": {"Kita"}, "name": {"Kita"}}, "Da ändert sich nichts – es ist schon so.", ""},
		{"deleted", "TFC", url.Values{"tun": {"loeschen"}, "gruppe": {"TFC"}}, "", "gi: TFC> | v: TFC>"},
		{"split: nobody", "Renegades", url.Values{"tun": {"neu"}, "gruppe": {"Renegades"}, "neu": {"Kicker"}}, "Hake zuerst an, wen es betrifft.", ""},
		{"split", "Renegades", url.Values{"tun": {"neu"}, "gruppe": {"Renegades"}, "neu": {"Kicker"}, "raus": {"1"}, "uid": {"gi", "t", "v", "x"}}, "", "gi: Renegades>, >Kicker | t: renegades>, >Kicker"},
		{"into another too", "Renegades", url.Values{"tun": {"andere"}, "gruppe": {"Renegades"}, "andere": {"Kita"}, "uid": {"gi", "t", "u"}}, "", "gi: >Kita | u: >Kita"},
		{"someone added", "TFC", url.Values{"tun": {"dazu"}, "gruppe": {"TFC"}, "uid": {"b", "gi"}}, "", "b: >TFC"},
	} {
		cfg := gruppenCfg(t)
		code, a, body := seiteRuf(t, cfg, "anna", seiteGruppen, c.seite, c.mit)
		if (code == http.StatusOK) != (c.will != "") || gruppenWartet(cfg, "anna") != c.will || c.will != "" && a.Satz == "" || !strings.Contains(body, c.satz) {
			t.Errorf("%s: %d %q\n%s", c.name, code, gruppenWartet(cfg, "anna"), body)
		}
		for _, wer := range []string{"ben", "carla"} { // none of theirs
			if seiteRuf(t, cfg, wer, seiteGruppen, c.seite, c.mit); gruppenWartet(cfg, wer) != "" {
				t.Errorf("%s: %s changed %s", c.name, wer, gruppenWartet(cfg, wer))
			}
		}
		if gruppenWartet(cfg, "anna") != c.will {
			t.Errorf("%s: another person changed anna's: %s", c.name, gruppenWartet(cfg, "anna"))
		}
	}
}

// „Ist das …?“ (owner 2026-11-08): Ja merges and says so, Nein takes the picture out of Immich;
// nothing before an answer, a second one finds nothing, anyone else neither sees nor answers.
func TestSeiteAppIstDas(t *testing.T) {
	cfg, fake := istConfig(t)
	mama, tina := url.Values{"kontakt": {"privat/m"}, "b": {"u1"}, "antwort": {"ja"}}, url.Values{"kontakt": {"privat/t"}, "b": {"p-ben"}, "antwort": {"nein"}}
	_, _, body := seiteRuf(t, cfg, "anna", seiteGesichter, "", nil)
	mustContain(t, body, "Ist das Mama?", "Ist das Tina?", "Ja, das ist Mama", "Kein Foto von Mama")
	if code, _, body := seiteRuf(t, cfg, "ben", seiteGesichter, "", mama); code != http.StatusGone || strings.Contains(body, "Mama") || len(fake.Merges()) != 0 || len(fake.Fotos()) != 2 {
		t.Fatalf("ben: %d %s %v", code, body, fake.Merges())
	}
	if code, _, _ := seiteRuf(t, cfg, "anna", seiteGesichter, "", url.Values{"kontakt": {"privat/m"}, "b": {"u1"}, "antwort": {"spaeter"}}); code != http.StatusConflict {
		t.Errorf("later, for a picture: %d", code)
	}
	_, a, _ := seiteRuf(t, cfg, "anna", seiteGesichter, "", mama)
	mustContain(t, a.Satz, "Zusammengeführt: Die Fotos gehören jetzt zu Mama.")
	if len(fake.Merges()) != 1 || fake.Merges()[0][0] != "u1" {
		t.Fatalf("%v", fake.Merges())
	}
	_, a, body = seiteRuf(t, cfg, "anna", seiteGesichter, "", tina)
	mustContain(t, a.Satz, "Homes hat das Bild aus Immich genommen und fragt nach dieser Person nicht wieder.")
	mustNotContain(t, body, "Ist das Tina?")
	if len(fake.Fotos()) != 1 {
		t.Fatalf("after Nein: %v", fake.Fotos())
	}
	if code, _, body := seiteRuf(t, cfg, "anna", seiteGesichter, "", tina); code != http.StatusConflict || !strings.Contains(body, "Diesen Vorschlag gibt es nicht mehr.") {
		t.Errorf("answered twice: %d %s", code, body)
	}
}

// „Dieselbe Person?“ merges in Immich and names a missing permission; „Wer ist das?“ names a face,
// wants a name, keeps an unknown one away (owner 2026-11-09); nobody but the key's owner does either.
func TestSeiteAppGesichterAntworten(t *testing.T) {
	cfg, fake := dieselbeConfig(t)
	cfg.Gesichter.Merke("anna", "anna@box.test")
	if err := cfg.Gesichter.Abgleichen(t.Context()); err != nil {
		t.Fatal(err)
	}
	sagt := func(person string, mit url.Values, will string) {
		t.Helper()
		if _, _, body := seiteRuf(t, cfg, person, seiteGesichter, "", mit); !strings.Contains(body, will) {
			t.Errorf("%s %v lacks %q:\n%s", person, mit, will, trimRunes(body, 300))
		}
	}
	paar := func(a, b, antwort string) url.Values { return url.Values{"a": {a}, "b": {b}, "antwort": {antwort}} }
	wer := func(id, name, antwort string) url.Values {
		return url.Values{"wer": {id}, "name": {name}, "antwort": {antwort}}
	}
	sagt("anna", nil, "Wer ist das?")
	sagt("ben", paar("p-anna", "u0", "ja"), "fehler")
	sagt("ben", wer("u15", "Zoe", "ja"), "fehler")
	if len(fake.Merges()) != 0 || fake.ID("Zoe") != "" {
		t.Fatal("ben changed Immich")
	}
	sagt("anna", paar("p-anna", "u0", "ja"), "Zusammengeführt: Die Fotos gehören jetzt zu Anna.")
	if fmt.Sprint(fake.Merges()) != "[[p-anna u0]]" {
		t.Fatalf("%v", fake.Merges())
	}
	sagt("anna", paar("u0", "p-anna", "nein"), "Diesen Vorschlag gibt es nicht mehr.")
	sagt("anna", paar("p-ben", "u3", "nein"), "Gemerkt: Nach diesen beiden fragt Homes nicht wieder.")
	sagt("anna", wer("u17", "  Yvonne ", "ja"), "Gespeichert: Das Gesicht heißt in Immich jetzt Yvonne.")
	sagt("anna", wer("u16", " ", "ja"), "Der Name fehlt.")
	sagt("anna", wer("u16", "Egal", "nein"), "Gemerkt: Nach diesem Gesicht fragt Homes nicht wieder.")
	sagt("anna", wer("u16", "Zoe", "ja"), "Diesen Vorschlag gibt es nicht mehr.")
	if fake.ID("Yvonne") != "u17" || fake.ID("Egal")+fake.ID("Zoe") != "" {
		t.Errorf("named: %q %q %q", fake.ID("Yvonne"), fake.ID("Egal"), fake.ID("Zoe"))
	}
	fake.Ohne = []string{"person.merge"}
	cfg.Gesichter.Vorschlagen(t.Context())
	p := cfg.Gesichter.Paare()[0]
	sagt("anna", paar(p.A.ID, p.B.ID, "ja"), "fehlt diese Berechtigung: person.merge")
	if len(fake.Merges()) != 1 {
		t.Error("merged without the permission")
	}
}

// The archive's suggestion answered in the app is told to the archive; „Weiß ich nicht“ too.
func TestSeiteAppArchivAntwort(t *testing.T) {
	for _, antwort := range []string{"ja", "nein", "spaeter", "weissnicht"} {
		a := &archivV2{whatsapp: "1", text: "WhatsApp-Nachrichten gesichert", offen: true}
		cfg, _, _ := archivConfig(t, a)
		cfg.Plugins.Lesen(t.Context(), "anna")
		_, seite, _ := seiteRuf(t, cfg, "anna", seiteWer, "", nil)
		mit := knopfVon(t, seite, "Weiß ich nicht").Mit
		mit.Set("antwort", antwort)
		if code, _, _ := seiteRuf(t, cfg, "ben", seiteWer, "", mit); code == http.StatusOK {
			t.Errorf("ben answered %s", antwort)
		}
		if code, an, body := seiteRuf(t, cfg, "anna", seiteWer, "", mit); code != http.StatusOK || an.Satz == "" {
			t.Errorf("%s: %d %s", antwort, code, body)
		}
	}
}

// Only a task's own may put it off, reject or tick it; Laib slow or refusing is a sentence.
func TestFuerDichAppAufgaben(t *testing.T) {
	cfg, lf, _, _ := fuerDichCfg(t)
	cfg.Einrichtung = &einrichten.Quellen{Module: modulListe(t), Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"clara"}, true }}}
	tun := func(person, was string, id int) (int, string) {
		body, _ := json.Marshal(map[string]any{"tun": was, "id": id})
		rec := httptest.NewRecorder()
		FuerDichApp(cfg)(rec, httptest.NewRequest("POST", "/napi/fuer-dich", strings.NewReader(string(body))), person)
		return rec.Code, rec.Body.String()
	}
	for _, c := range []struct {
		person, tun string
		id, code    int
		says        string
	}{
		{"ben", "nicht", 1, 403, saysSpaeterAdmins}, {"ben", "erledigt", 1, 403, saysSpaeterAdmins},
		{"clara", "spaeter", 7, 409, saysSpaeterWeg}, {"clara", "nicht", 6, 409, saysSpaeterWeg},
		{"clara", "spaeter", 1, 200, ""}, {"ben", "nicht", 5, 200, ""}, {"ben", "erledigt", 7, 200, ""}, {"ben", "loeschen", 7, 400, ""},
	} {
		if code, body := tun(c.person, c.tun, c.id); code != c.code || !strings.Contains(body, c.says) {
			t.Errorf("%s %s #%d → %d %s", c.person, c.tun, c.id, code, body)
		}
	}
	if !slices.Equal(lf.Erledigt, []int{7}) {
		t.Errorf("ticked: %v", lf.Erledigt)
	}
	lf.Kaputt = true
	if code, _ := tun("anna", "spaeter", 6); code != http.StatusConflict {
		t.Errorf("refused → %d", code)
	}
	slow := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(300 * time.Millisecond):
		}
	}))
	defer slow.Close()
	was := aufgabeWait
	aufgabeWait = 50 * time.Millisecond
	defer func() { aufgabeWait = was }()
	cfg.Laib = &laib.Client{URL: slow.URL, Token: "t"}
	if code, body := tun("anna", "spaeter", 6); code != http.StatusBadGateway || !strings.Contains(body, saysAufgabeDown) {
		t.Errorf("timed out → %d %s", code, body)
	}
}

// Who said a name waits: sees and switches nothing until an admin says yes; who invited is told.
func TestGastWartetAufDasJa(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	cfg.Wartet = &warten.Quellen{Gaeste: cfg.Gaeste, HomesURL: "https://www.box.test"}
	cfg.Einrichtung = &einrichten.Quellen{Module: modulListe(t), Admins: &einrichten.Admins{Liste: func() ([]string, bool) { return []string{"anna"}, true }}}
	nf := notifyfake.New("k")
	defer nf.Close()
	cfg.Notify, cfg.PublicURL = &notify.Client{URL: nf.URL(), Key: nf.Key}, "https://www.box.test"
	h := Gast(cfg)
	rec := gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, url.Values{"name": {"Mia"}}, map[string]string{"Cookie": keinKeks})
	c := rec.Result().Cookies()[0]
	e, p, _ := cfg.Gaeste.Gast(c.Value)
	mia, wer := c.Name+"="+c.Value, e.ID+"."+p.ID
	for i := 0; i < 100 && len(nf.Sent()) == 0; i++ { // sent beside the answer
		time.Sleep(20 * time.Millisecond)
	}
	mustContain(t, strings.Join(nf.Sent(), "|"), "anna", "Mia möchte als Gast", "https://www.box.test/fuer-dich")
	schalten := url.Values{"geraet": {"light.flur"}, "tun": {"light.turn_on"}}
	for _, m := range []string{"GET", "POST"} {
		body := gastReq(t, h, m, GastPrefix+token, zuhauseIP, schalten, map[string]string{"Cookie": mia, "Accept-Language": "de"}).Body.String()
		mustContain(t, body, "Hallo Mia", "Deine Gastgeber lassen dich gleich rein.")
		mustNotContain(t, body, "Küchenlicht")
	}
	if len(fake.Calls()) != 0 {
		t.Fatalf("switched before the yes: %v", calls(fake))
	}
	ruf := func(person, body string) (int, string) {
		r := httptest.NewRequest("GET", "/napi/fuer-dich", nil)
		if body != "" {
			r = httptest.NewRequest("POST", "/napi/fuer-dich", strings.NewReader(body))
		}
		rec := httptest.NewRecorder()
		FuerDichApp(cfg)(rec, r, person)
		return rec.Code, rec.Body.String()
	}
	_, anna := ruf("anna", "")
	mustContain(t, anna, "Mia möchte als Gast rein", "Reinlassen", "Ablehnen")
	_, ben := ruf("ben", "")
	mustNotContain(t, ben, "Mia")
	ja := `{"tun":"herein","name":"` + wer + `"}`
	if code, _ := ruf("ben", ja); code != http.StatusForbidden {
		t.Errorf("no admin lets a guest in: %d", code)
	}
	if code, body := ruf("anna", ja); code != http.StatusOK {
		t.Fatalf("%d %s", code, body)
	}
	if rec := gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, schalten, map[string]string{"Cookie": mia}); rec.Code != http.StatusSeeOther || len(fake.Calls()) != 1 {
		t.Errorf("after the yes: %d %v", rec.Code, calls(fake))
	}
}
