package pages

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/einrichten"
)

// seiteRuf asks for (mit nil) or answers one of the app's asking pages as person.
func seiteRuf(t *testing.T, cfg StartConfig, person, art, name string, mit url.Values) (int, fdAntwort, string) {
	t.Helper()
	r := httptest.NewRequest("GET", "/napi/seite?"+url.Values{"art": {art}, "name": {name}}.Encode(), nil)
	if mit != nil {
		b, _ := json.Marshal(seitenFrage{Art: art, Name: name, Mit: mit})
		r = httptest.NewRequest("POST", "/napi/seite", strings.NewReader(string(b)))
	}
	rec := httptest.NewRecorder()
	SeiteApp(cfg)(rec, r, person)
	var out fdAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s: %v: %s", art, err, rec.Body.String())
	}
	return rec.Code, out, strings.NewReplacer(`\u003c`, "<", `\u003e`, ">", `\u0026`, "&").Replace(rec.Body.String())
}

// aufraeumenText is „Namen aufräumen“ in the app as person reads it, after answering mit: the
// sentence, each card's title („# “) and each row, „Titel: Text [Knopf]“.
func aufraeumenText(t *testing.T, cfg StartConfig, person string, mit url.Values) string {
	t.Helper()
	_, a, _ := seiteRuf(t, cfg, person, seiteAufraeumen, "", mit)
	b := strings.Builder{}
	b.WriteString(a.Satz + "\n")
	for _, k := range a.Karten {
		b.WriteString("# " + k.Titel + "\n")
		for _, z := range k.Zeilen {
			b.WriteString(z.Titel + ": " + strings.ReplaceAll(z.Text, "\n", " · "))
			for _, n := range z.Knoepfe {
				b.WriteString(" [" + n.Wort + "]")
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

// knopfVon is the first button with this word.
func knopfVon(t *testing.T, a fdAntwort, wort string) fdKnopf {
	t.Helper()
	for _, k := range a.Karten {
		for _, z := range k.Zeilen {
			for _, b := range z.Knoepfe {
				if b.Wort == wort {
					return b
				}
			}
		}
	}
	t.Fatalf("no button %q in %s", wort, appJSON(a))
	return fdKnopf{}
}

// What a person has not is gone, a page unknown or a body that is none is refused, all in words.
func TestSeiteAppWeg(t *testing.T) {
	for _, art := range []string{"", "nirgends", seiteFamilie, seiteScans, seiteGesichter, seiteTelefonbuch, seiteAufraeumen, seiteGruppen, seiteWer} {
		if code, _, body := seiteRuf(t, StartConfig{}, "anna", art, "", nil); code != http.StatusGone || !strings.Contains(body, "fehler") {
			t.Errorf("%q: %d %s", art, code, body)
		}
	}
	rec := httptest.NewRecorder()
	SeiteApp(StartConfig{})(rec, httptest.NewRequest("POST", "/napi/seite", strings.NewReader("{")), "anna")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("a broken body: %d", rec.Code)
	}
}

// Familie in the app, per viewer: Anna says who she is, enters Thomas and somebody new, takes a line
// away; Ben sees none of it.
func TestSeiteAppFamilie(t *testing.T) {
	cfg := familieConfig(t)
	_, a, body := seiteRuf(t, cfg, "anna", seiteFamilie, "", nil)
	mustContain(t, body, "Welche Karte bist du?", "haushalt/h-anna")
	k := knopfVon(t, a, "Das bin ich")
	k.Mit.Set("k", "haushalt/h-anna")
	code, a, body := seiteRuf(t, cfg, "anna", seiteFamilie, "", k.Mit)
	if code != http.StatusOK || a.Satz == "" {
		t.Fatalf("%d %s", code, body)
	}
	mustContain(t, body, "Noch steht niemand hier.", `"titel":"Jemanden eintragen","dazu":true`)
	k = knopfVon(t, a, "Beziehung eintragen")
	k.Mit.Set("k", "haushalt/h-t")
	k.Mit.Set("art", "geschwister")
	_, a, body = seiteRuf(t, cfg, "anna", seiteFamilie, "", k.Mit)
	mustContain(t, a.Satz, "Gespeichert")
	mustContain(t, body, "Deine Generation", `"titel":"Thomas Roth","text":"Geschwister"`)
	neu := url.Values{"tu": {"setzen"}, "neu": {"Uroma  Erna"}, "art": {"grosseltern"}, "y": k.Mit["y"]}
	_, a, body = seiteRuf(t, cfg, "anna", seiteFamilie, "", neu)
	mustContain(t, body, `"titel":"Großeltern"`, "Uroma Erna")
	erna := knopfVon(t, a, "Uroma Erna")
	if erna.Seite != seiteFamilie || erna.Name == "" {
		t.Fatalf("%+v", erna)
	}
	_, a, body = seiteRuf(t, cfg, "anna", seiteFamilie, erna.Name, nil)
	mustContain(t, body, `"titel":"Uroma Erna"`, "Für dich: Großeltern", "Anna Roth ansehen")
	weg := knopfVon(t, a, "Entfernen")
	if weg.Frage == "" {
		t.Error("a line goes without being asked")
	}
	if code, a, body = seiteRuf(t, cfg, "anna", seiteFamilie, erna.Name, weg.Mit); code != http.StatusOK || a.Satz == "" {
		t.Fatalf("%d %s", code, body)
	}
	if code, _, body = seiteRuf(t, cfg, "anna", seiteFamilie, "haushalt/h-t", url.Values{"tu": {"setzen"}}); code != http.StatusConflict {
		t.Errorf("no role chosen: %d %s", code, body)
	}
	_, _, body = seiteRuf(t, cfg, "ben", seiteFamilie, "", nil)
	mustContain(t, body, "Welche Karte bist du?")
	mustNotContain(t, body, "Erna")
}

// Wer ist wer? in the app: the reasons and both cards; an answer is said and its question goes; Ben cannot give Anna's.
func TestSeiteAppWerIstWer(t *testing.T) {
	cfg, _ := werIstWerConfig(t)
	_, a, body := seiteRuf(t, cfg, "anna", seiteWer, "", nil)
	mustContain(t, body, "Ist Thomas Roth im Adressbuch der Familie derselbe Mensch", "… 4567 · Hauptstr. 1, Ulm", "Gleich: der Name.")
	k := knopfVon(t, a, "Ja, derselbe")
	if code, _, _ := seiteRuf(t, cfg, "ben", seiteWer, "", k.Mit); code != http.StatusConflict {
		t.Errorf("ben answers anna's question: %d", code)
	}
	code, a, body := seiteRuf(t, cfg, "anna", seiteWer, "", k.Mit)
	if code != http.StatusOK || a.Satz == "" || strings.Contains(body, k.Mit.Get("frage")) {
		t.Fatalf("%d %s", code, body)
	}
}

// The archive's suggestions in the app are its owner's alone, taken and refused there.
func TestSeiteAppArchiv(t *testing.T) {
	a := &archivV2{whatsapp: "1", text: "WhatsApp-Nachrichten gesichert", offen: true}
	cfg, _, _ := archivConfig(t, a)
	cfg.Plugins.Lesen(context.Background(), "anna")
	_, _, body := seiteRuf(t, cfg, "anna", seiteWer, "", nil)
	mustContain(t, body, "Vorschläge aus deinem Archiv", "Ist Thomas Roth Partner/in von Anna Roth?", "Warum? Im Archiv ansehen")
	_, seite, body := seiteRuf(t, cfg, "anna", seiteTelefonbuch, "", nil)
	mustContain(t, body, "Thomas Roth: in die Gruppe", "aus einer gemeinsamen Gruppe")
	if code, _, _ := seiteRuf(t, cfg, "ben", seiteTelefonbuch, "", nil); code != http.StatusGone {
		t.Errorf("ben: %d", code)
	}
	if code, _, _ := seiteRuf(t, cfg, "anna", seiteTelefonbuch, "", url.Values{"tu": {"nehmen"}}); code != http.StatusConflict {
		t.Errorf("nothing chosen: %d", code)
	}
	if code, an, body := seiteRuf(t, cfg, "anna", seiteTelefonbuch, "", knopfVon(t, seite, "Übernehmen").Mit); code != http.StatusOK || an.Satz == "" {
		t.Errorf("%d %s", code, body)
	}
}

// Names in the app: each suggestion with what changes; taken, changed or left; what waits for the phone says so.
func TestSeiteAppAufraeumen(t *testing.T) {
	cfg := anpassenCfg(t)
	_, a, body := seiteRuf(t, cfg, "anna", seiteAufraeumen, "", nil)
	mustContain(t, body, "Alexander Block", "Alexander Ginten", `"name":"vorname"`)
	k := knopfVon(t, a, "Anpassen")
	uid := k.Mit.Get("uid")
	if len(k.Felder) == 0 || uid == "" {
		t.Fatalf("%+v", k)
	}
	k.Mit.Set("vorname", "Alex")
	k.Mit.Set("nachname", "Neu")
	code, a, body := seiteRuf(t, cfg, "anna", seiteAufraeumen, "", k.Mit)
	if code != http.StatusOK || a.Satz == "" || !strings.Contains(annaWartet(cfg, uid), "Alex") {
		t.Fatalf("%d %s\n%s", code, annaWartet(cfg, uid), body)
	}
	if code, _, _ := seiteRuf(t, cfg, "ben", seiteAufraeumen, "", url.Values{"aufraeumen": {"passt"}, "uid": {"gi"}}); code != http.StatusConflict {
		t.Errorf("ben tidies anna's: %d", code)
	}
}

// Groups in the app: the list, one group, someone out of it, a group merged; an impossible order is refused in words.
func TestSeiteAppGruppen(t *testing.T) {
	cfg := kennenCfg(t)
	kennenPut(t, cfg, "s1", "UID:s1\r\nFN:Sara Sport\r\nCATEGORIES:Sport,Kita\r\n")
	_, a, body := seiteRuf(t, cfg, "anna", seiteGruppen, "", nil)
	mustContain(t, body, `"titel":"Kita"`, `"titel":"Sport"`, "Gruppen zusammenlegen")
	if k := knopfVon(t, a, "Sport"); k.Seite != seiteGruppen || k.Name != "Sport" {
		t.Fatalf("%+v", k)
	}
	_, a, body = seiteRuf(t, cfg, "anna", seiteGruppen, "Sport", nil)
	mustContain(t, body, "Sara Sport", "Thomas Kita", `"zurueck":true`)
	code, an, body := seiteRuf(t, cfg, "anna", seiteGruppen, "Sport", url.Values{"tun": {"entfernen"}, "gruppe": {"Sport"}, "uid": {"s1"}})
	if code != http.StatusOK || an.Satz == "" || annaWartet(cfg, "s1") == "" {
		t.Fatalf("%d %s", code, body)
	}
	if code, _, body := seiteRuf(t, cfg, "anna", seiteGruppen, "", url.Values{"tun": {"zusammenlegen"}, "g": {"Kita"}, "name-neu": {"X"}}); code != http.StatusConflict {
		t.Errorf("one group merged: %d %s", code, body)
	}
	_, _, body = seiteRuf(t, cfg, "ben", seiteGruppen, "", nil)
	mustNotContain(t, body, "Kita")
	_ = a
}

// Faces in the app are the key owner's alone; the pictures come along, an answer is kept, a name can be typed.
func TestSeiteAppGesichter(t *testing.T) {
	cfg, _ := dieselbeConfig(t)
	cfg.Gesichter.Merke("anna", "anna@box.test") // a page seen signed in: whose key it is
	person := ""
	for _, p := range []string{"anna", "ben", "carla"} {
		if code, _, _ := seiteRuf(t, cfg, p, seiteGesichter, "", nil); code == http.StatusOK {
			person += p
		}
	}
	if person != "anna" {
		t.Fatalf("the faces are shown to %q", person)
	}
	_, a, body := seiteRuf(t, cfg, "anna", seiteGesichter, "", nil)
	mustContain(t, body, `"bilder":["`, "Ja, dieselbe")
	if n := len(a.Karten[0].Zeilen); n < 2 || n > dieselbeJeSeite+1 {
		t.Errorf("%d rows", n)
	}
	k := knopfVon(t, a, "Nein")
	if code, an, body := seiteRuf(t, cfg, "anna", seiteGesichter, "", k.Mit); code != http.StatusOK || an.Satz == "" {
		t.Errorf("%d %s", code, body)
	}
	if code, _, _ := seiteRuf(t, cfg, "anna", seiteGesichter, "", url.Values{"a": {"x"}}); code != http.StatusConflict {
		t.Errorf("no answer: %d", code)
	}
}

// Whose scan is this? is the admins' alone, in the app too.
func TestSeiteAppScans(t *testing.T) {
	z, cfg := zuordnenCfg()
	if code, _, _ := seiteRuf(t, cfg, "anna", seiteScans, "", nil); code != http.StatusGone {
		t.Fatalf("not an admin: %d", code)
	}
	cfg.Einrichtung = &einrichten.Quellen{Admins: einrichten.OpenAdmins(t.TempDir())}
	cfg.Einrichtung.SahAdmin("anna", true)
	_, a, body := seiteRuf(t, cfg, "anna", seiteScans, "", nil)
	mustContain(t, body, "Von Praxis Dr. Muster", "2 Seiten", "Haushalt (die ganze Familie)")
	_, a, body = seiteRuf(t, cfg, "anna", seiteScans, "", knopfVon(t, a, "Ben").Mit)
	mustContain(t, body, "Geht an: Ben", "Gemerkt.")
	if len(z.gegeben) != 1 || z.gegeben[0] != "ben von anna" || a.Satz == "" {
		t.Errorf("%v", z.gegeben)
	}
	if code, _, _ := seiteRuf(t, cfg, "anna", seiteScans, "", url.Values{"id": {"7"}, "zeichen": {"alt"}, "an": {"ben"}}); code != http.StatusConflict {
		t.Errorf("an old list: %d", code)
	}
}
