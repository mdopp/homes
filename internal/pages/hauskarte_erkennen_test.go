package pages

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/erkennen"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/judge/proxyfake"
)

const (
	erkanntInkling = "```json\n" + `{"dinge":[{"name":"Sofa","groesse":"2,0×0,9×0,8","wo":"links an der Wand"},{"name":"Regal","groesse":"0,8×0,3×1,8","wo":"rechts"},` +
		`{"name":"Holzbank"}],"tuer":true,"fenster":false,"treppe":false,"raumhoehe_m":2.4,"sicherheit":"mittel"}` + "\n```"
	erkanntQwen  = `Ich sehe: {"dinge":[{"name":"Sofas"},{"name":"Sitzbank","wo":"am Fenster"},{"name":"Stehlampe"}],"raumhoehe_m":2.5}`
	qwenSchleife = `{"dinge":[{"name":"Schrank"},{"name":"Schrank"},{"name":"Schrank"},{"name":"Schrank"},{"name":"Schrank"},{"name":"Schrank"}]}`
)

// erkennenHaus is etagenHaus with two photos of the Küche and a fake proxy that offers Inkling:
// Inkling sees a sofa, a shelf and a wooden bench; Qwen first repeats one cabinet, asked once
// more it sees the sofas, a bench and a lamp.
func erkennenHaus(t *testing.T) (StartConfig, *proxyfake.Server) {
	t.Helper()
	_, cfg, store := etagenHaus(t)
	for range 2 {
		if _, err := store.FotoSetzen("kueche", testJPEG(t, 1600, 1200), time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	f := proxyfake.New("qwen3.6-35b-a3b")
	t.Cleanup(f.Close)
	f.Modelle = proxyfake.KatalogMit("inkling-2-mini", "Inkling 2 Mini")
	f.Lease, f.Leihen = proxyfake.Lease{State: "none", Alias: "qwen3.6-35b-a3b"}, true
	f.ProModell = map[string]proxyfake.Antwort{"inkling-2-mini": {Content: erkanntInkling}, "qwen3.6-35b-a3b": {Content: qwenSchleife}}
	f.Antwortet = func(model string, body []byte) (proxyfake.Antwort, bool) {
		return proxyfake.Antwort{Content: erkanntQwen}, model == "qwen3.6-35b-a3b" && f.ProModell[model].Content == qwenSchleife && bytes.Contains(body, []byte("höchstens 30 Dinge"))
	}
	cfg.Erkennen = erkennen.Open(t.TempDir(), &judge.Client{URL: f.Base(), Model: "qwen3.6-35b-a3b", Key: "model-key"})
	cfg.Erkennen.Laden, cfg.Erkennen.Zeit, cfg.Erkennen.Takt, cfg.Erkennen.Ruhe = time.Second, 300*time.Millisecond, 10*time.Millisecond, 10*time.Millisecond
	return cfg, f
}

// erkennenPost is a probe's POST from Homes' own page (or another site's), as user in groups.
func erkennenPost(t *testing.T, cfg StartConfig, felder url.Values, user, groups string, homes bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("POST", erkennenPfad, strings.NewReader(felder.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", map[bool]string{true: "same-origin", false: "cross-site"}[homes])
	req.Header.Set("Remote-User", user)
	req.Header.Set("Remote-Groups", groups)
	rec := httptest.NewRecorder()
	HauskarteBilder(cfg).ServeHTTP(rec, req)
	return rec
}

func erkennenFertig(t *testing.T, cfg StartConfig) {
	t.Helper()
	for bis := time.Now().Add(20 * time.Second); cfg.Erkennen.Jetzt().Laeuft; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(bis) {
			t.Fatal("the run never ended")
		}
	}
}

// erkennenStart is an admin's start of the Küche's run, waited for.
func erkennenStart(t *testing.T, cfg StartConfig) {
	t.Helper()
	if rec := erkennenPost(t, cfg, url.Values{"tun": {"start"}, "raum": {"kueche"}, "etage": {"eg"}}, "ben", "admins", true); rec.Code != http.StatusSeeOther {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	erkennenFertig(t, cfg)
}

// kuecheAls is the Küche's sheet as user sees it.
func kuecheAls(t *testing.T, cfg StartConfig, user, groups string) string {
	t.Helper()
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&raum=kueche", user, groups)
	return blatt(t, body, "raum-kueche")
}

// „Möbel erkennen“ is an admin's: the owner and an admin who is not the owner see it in the sheet
// of a room with photos (the Küche, not the Flur), start it, see one list — what both models saw
// sure, under Inkling's name with Qwen's beside it, what one saw vermutet by whom — and correct it;
// another person sees none of it and is refused a start and a word, as is a POST from another site.
func TestErkennenPerViewer(t *testing.T) {
	cfg, f := erkennenHaus(t)
	start := url.Values{"tun": {"start"}, "raum": {"kueche"}, "etage": {"eg"}}
	for _, v := range []struct{ user, groups string }{{"anna", "family"}, {"mdopp", "family,admins"}} {
		if rec := erkennenPost(t, cfg, start, v.user, v.groups, false); rec.Code != http.StatusForbidden {
			t.Errorf("%s from another site: %d", v.user, rec.Code)
		}
	}
	if rec := erkennenPost(t, cfg, start, "anna", "family", true); rec.Code != http.StatusForbidden || cfg.Erkennen.Jetzt().Laeuft || len(f.Chats()) != 0 {
		t.Fatalf("anna's start: %d", rec.Code)
	}
	mustContain(t, kuecheAls(t, cfg, "mdopp", "family,admins"), `<button class=zweit data-laeuft="Startet …">Möbel erkennen</button>`,
		"Inkling 2 Mini und dann Qwen 3.6 schauen sich die Fotos dieses Raums an (höchstens die 6 neuesten).", "Die Fotos verlassen die Box nicht.")
	rec := erkennenPost(t, cfg, start, "mdopp", "family,admins", true)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/hauskarte?etage=eg&raum=kueche" {
		t.Fatalf("start: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	erkennenFertig(t, cfg)
	if c := f.Chats(); len(c) != 4 || bytes.Count(c[0].Body, []byte("data:image/jpeg;base64,")) != 2 || !bytes.Contains(c[3].Body, []byte(`Liste A:\n[1] Regal`)) {
		t.Fatalf("chats: %d", len(c))
	}
	tick := url.Values{"raum": {"kueche"}, "etage": {"eg"}, "name": {"Regal"}, "urteil": {"ja"}}
	if rec := erkennenPost(t, cfg, tick, "anna", "family", true); rec.Code != http.StatusForbidden {
		t.Errorf("anna's tick: %d", rec.Code)
	}
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&raum=kueche", v.user, v.groups)
		if !v.admin {
			mustNotContain(t, body, "Möbel erkennen", "Sofa", "<ul class=erkennen-dinge>", "Inkling")
			continue
		}
		kueche := blatt(t, body, "raum-kueche")
		mustContain(t, kueche, `id="raum-kueche" class=blatt data-offen>`, `<form method=post action=/hauskarte/erkennen>`,
			`<li><b>Inkling 2 Mini</b>: 3 Dinge in 0 s · Raumhöhe etwa 2,4 m (mittel) · Tür</li>`, `<li><b>Qwen 3.6</b>: 3 Dinge in 0 s · Raumhöhe etwa 2,5 m ()</li>`,
			`<li><b>Sofa</b> <span class="schild sicher">sicher</span> <span class=k>2,0×0,9×0,8 · links an der Wand</span>`,
			`<li><b>Regal</b> <span class=schild>vermutet: nur Inkling 2 Mini</span> <span class=k>0,8×0,3×1,8 · rechts</span>`,
			`<li><b>Holzbank</b> <span class="schild sicher">sicher</span> <span class=k>auch: Sitzbank · am Fenster</span>`,
			`<li><b>Stehlampe</b> <span class=schild>vermutet: nur Qwen 3.6</span>`, `<input type=hidden name=name value="Regal"><input type=hidden name=urteil value="ja">`,
			`aria-pressed=false>stimmt</button>`, `aria-pressed=false>stimmt nicht</button>`, `placeholder="Fehlt etwas? Zum Beispiel: Sofa"`)
		mustNotContain(t, kueche, "Nur ein Modell", "Schrank", "<pre>")
		mustNotContain(t, blatt(t, body, "raum-flur"), "Möbel erkennen") // the Flur has no photo
		mustContain(t, body, erkennenStyle)
		mustNotContain(t, body, "data-auffrischen=3 ")
	}
	for _, v := range [][2]string{{"mdopp", "family,admins"}, {"ben", "admins"}} {
		if rec := erkennenPost(t, cfg, tick, v[0], v[1], true); rec.Code != http.StatusSeeOther {
			t.Errorf("%s's tick: %d %s", v[0], rec.Code, rec.Body)
		}
	}
	for _, felder := range []url.Values{{"name": {"Teppich"}}, {"name": {"Sofa"}, "urteil": {"nein"}}} {
		felder.Set("raum", "kueche")
		if rec := erkennenPost(t, cfg, felder, "ben", "admins", true); rec.Code != http.StatusSeeOther {
			t.Errorf("ben: %d %s", rec.Code, rec.Body)
		}
	}
	kueche := kuecheAls(t, cfg, "mdopp", "family,admins")
	mustContain(t, kueche, `<li class=nein><b>Sofa</b>  <span class=k>`, `<li><b>Regal</b> <span class="schild sicher">sicher</span>`,
		`<li><b>Teppich</b> <span class="schild sicher">von dir ergänzt</span>`, `aria-pressed=true>stimmt</button>`, `aria-pressed=true>stimmt nicht</button>`)
	if f.Lease.Holder != "" {
		t.Errorf("lease left with %q", f.Lease.Holder)
	}
	// a word on a room never looked at, a word that is none: said, nothing kept
	for _, felder := range []url.Values{{"raum": {"flur"}, "name": {"Sofa"}, "urteil": {"ja"}}, {"raum": {"kueche"}, "name": {"Sofa"}, "urteil": {"vielleicht"}}} {
		if rec := erkennenPost(t, cfg, felder, "mdopp", "admins", true); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "geändert") {
			t.Errorf("stale word %v: %d %s", felder, rec.Code, rec.Body)
		}
	}
}

// Qwen broken twice is said by name with why, its words behind „So hat das Modell geantwortet“,
// and everything Inkling saw is vermutet; with neither answering the room says so.
func TestErkennenNurEinesKeines(t *testing.T) {
	cfg, f := erkennenHaus(t)
	f.ProModell["qwen3.6-35b-a3b"] = proxyfake.Antwort{Content: "Ich sehe ein Sofa."}
	erkennenStart(t, cfg)
	kueche := kuecheAls(t, cfg, "ben", "admins")
	mustContain(t, kueche, `<li class=bad><b>Qwen 3.6</b>: keine brauchbare Antwort (keine Liste), auch nicht beim zweiten Versuch; von ihm gibt es diesmal nichts.<details><summary>So hat das Modell geantwortet</summary><pre>Ich sehe ein Sofa.</pre></details></li>`,
		"Nur ein Modell hat geantwortet; darum ist alles nur vermutet.", `<li><b>Sofa</b> <span class=schild>vermutet: nur Inkling 2 Mini</span>`)
	mustNotContain(t, kueche, `schild sicher`)
	f.ProModell["inkling-2-mini"], f.ProModell["qwen3.6-35b-a3b"] = proxyfake.Antwort{Status: 500}, proxyfake.Antwort{Hang: 3 * time.Second}
	erkennenStart(t, cfg)
	kueche = kuecheAls(t, cfg, "ben", "admins")
	mustContain(t, kueche, `<li class=bad><b>Inkling 2 Mini</b>: Das Modell hat mit einem Fehler geantwortet; von ihm gibt es diesmal nichts.</li>`,
		`<li class=bad><b>Qwen 3.6</b>: Keine Antwort innerhalb von 1 Min.; abgebrochen.</li>`, "Keines der beiden Modelle hat diesmal eine brauchbare Antwort gegeben. Probier es später noch einmal.")
	mustNotContain(t, kueche, "Nur ein Modell", "<li><b>Sofa</b>")
	// the owner's word stays over the runs: added, it is there even with no model answering
	if rec := erkennenPost(t, cfg, url.Values{"raum": {"kueche"}, "name": {"Klavier"}}, "ben", "admins", true); rec.Code != http.StatusSeeOther {
		t.Fatalf("add: %d", rec.Code)
	}
	erkennenStart(t, cfg)
	kueche = kuecheAls(t, cfg, "ben", "admins")
	mustContain(t, kueche, `<li><b>Klavier</b> <span class="schild sicher">von dir ergänzt</span>`)
	mustNotContain(t, kueche, "Keines der beiden Modelle")
}

// While a run goes, the room says the step — each model, the retry — and that the voice is slower,
// the page fetches itself again every 3 s, and a second start is refused with a sentence; a room
// without photos cannot start one.
func TestErkennenLaeuft(t *testing.T) {
	cfg, f := erkennenHaus(t)
	cfg.Erkennen.Zeit = 10 * time.Second
	f.ProModell["inkling-2-mini"] = proxyfake.Antwort{Content: erkanntInkling, Hang: 2 * time.Second}
	f.Antwortet = func(model string, body []byte) (proxyfake.Antwort, bool) {
		if bytes.Contains(body, []byte("Liste A:")) { // stage 2, the household model merging what is left
			return proxyfake.Antwort{Content: `{"gruppen":[]}`, Hang: time.Second}, true
		}
		return proxyfake.Antwort{Content: erkanntQwen, Hang: 2 * time.Second}, model == "qwen3.6-35b-a3b" && bytes.Contains(body, []byte("höchstens 30 Dinge"))
	}
	admin := "family,admins"
	if rec := erkennenPost(t, cfg, url.Values{"tun": {"start"}, "raum": {"kueche"}, "etage": {"eg"}}, "mdopp", admin, true); rec.Code != http.StatusSeeOther {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	for cfg.Erkennen.Jetzt().Laedt {
		time.Sleep(2 * time.Millisecond)
	}
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&raum=kueche", "mdopp", admin)
	mustContain(t, body, `<p class="k erkennen-stand" role=status>Inkling 2 Mini schaut sich 2 Fotos an … 1 von 2. Die Sprache ist währenddessen etwas langsamer.</p>`, `<div hidden data-auffrischen=3 data-live=seite></div>`)
	mustContain(t, body, `<button class=zweit disabled data-laeuft="Startet …">Möbel erkennen</button>`)
	rec := erkennenPost(t, cfg, url.Values{"tun": {"start"}, "raum": {"kueche"}, "etage": {"eg"}}, "mdopp", admin, true)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Gerade schauen die Modelle schon Fotos an.") {
		t.Errorf("second start: %d %s", rec.Code, rec.Body)
	}
	for bis := time.Now().Add(5 * time.Second); !cfg.Erkennen.Jetzt().Nochmal && time.Now().Before(bis); {
		time.Sleep(2 * time.Millisecond)
	}
	mustContain(t, kuecheAls(t, cfg, "mdopp", admin), `<p class="k erkennen-stand" role=status>Qwen 3.6 schaut noch einmal hin … 2 von 2. Die Sprache ist währenddessen etwas langsamer.</p>`)
	for bis := time.Now().Add(5 * time.Second); !cfg.Erkennen.Jetzt().Ordnet && time.Now().Before(bis); {
		time.Sleep(2 * time.Millisecond)
	}
	mustContain(t, kuecheAls(t, cfg, "mdopp", admin), `<p class="k erkennen-stand" role=status>Qwen 3.6 legt zusammen, was beide Modelle verschieden genannt haben … Die Sprache ist währenddessen etwas langsamer.</p>`)
	erkennenFertig(t, cfg)
	rec = erkennenPost(t, cfg, url.Values{"tun": {"start"}, "raum": {"flur"}, "etage": {"eg"}}, "mdopp", admin, true)
	if rec.Code != http.StatusConflict || cfg.Erkennen.Jetzt().Laeuft {
		t.Errorf("start without photos: %d %s", rec.Code, rec.Body)
	}
}

// While a model loads, the step says so; one never loaded stops after Laden; a model the box does
// not offer is said as skipped.
func TestErkennenLaedt(t *testing.T) {
	cfg, f := erkennenHaus(t)
	f.Modelle = proxyfake.Katalog // no Inkling
	f.Lease = proxyfake.Lease{State: "preparing", Model: "shared", Alias: "qwen3.6-35b-a3b", Loading: true}
	cfg.Erkennen.Laden = 6 * time.Second
	if rec := erkennenPost(t, cfg, url.Values{"tun": {"start"}, "raum": {"kueche"}, "etage": {"eg"}}, "ben", "admins", true); rec.Code != http.StatusSeeOther {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	for bis := time.Now().Add(5 * time.Second); (cfg.Erkennen.Jetzt().I < 2 || !cfg.Erkennen.Jetzt().Laedt) && time.Now().Before(bis); {
		time.Sleep(2 * time.Millisecond)
	}
	mustContain(t, kuecheAls(t, cfg, "ben", "admins"), "Qwen 3.6 wird geladen … 2 von 2. Die Sprache ist währenddessen etwas langsamer.")
	erkennenFertig(t, cfg)
	mustContain(t, kuecheAls(t, cfg, "ben", "admins"), `<li class=bad><b>Inkling 2 Mini</b>: Die Box bietet dieses Modell gerade nicht an; übersprungen.</li>`,
		`<li class=bad><b>Qwen 3.6</b>: Keine Antwort innerhalb von 1 Min.; abgebrochen.</li>`)
}

// Qwen's load fails (the GPU still held): while it is asked again the step says it starts still;
// when it never starts, its line says so in a sentence, never the bare error, and only Inkling answered.
func TestErkennenStartetNicht(t *testing.T) {
	cfg, f := erkennenHaus(t)
	cfg.Erkennen.Laden, cfg.Erkennen.Pausen = 3*time.Second, []time.Duration{400 * time.Millisecond, 400 * time.Millisecond}
	f.ProModell["qwen3.6-35b-a3b"] = proxyfake.Antwort{Status: http.StatusInternalServerError, Text: "model name=qwen3.6-35b-a3b failed to load"}
	f.Antwortet = nil
	if rec := erkennenPost(t, cfg, url.Values{"tun": {"start"}, "raum": {"kueche"}, "etage": {"eg"}}, "mdopp", "family,admins", true); rec.Code != http.StatusSeeOther {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	for bis := time.Now().Add(5 * time.Second); !cfg.Erkennen.Jetzt().Startet && time.Now().Before(bis); {
		time.Sleep(2 * time.Millisecond)
	}
	mustContain(t, kuecheAls(t, cfg, "mdopp", "family,admins"), `<p class="k erkennen-stand" role=status>Qwen 3.6 startet noch … neuer Versuch, 2 von 2. Die Sprache ist währenddessen etwas langsamer.</p>`)
	erkennenFertig(t, cfg)
	kueche := kuecheAls(t, cfg, "mdopp", "family,admins")
	mustContain(t, kueche, `<li class=bad><b>Qwen 3.6</b>: Das Modell konnte nicht starten (die Grafikkarte war noch belegt). Versuch es gleich noch einmal.</li>`,
		"Nur ein Modell hat geantwortet")
	mustNotContain(t, kueche, "mit einem Fehler geantwortet")
}
