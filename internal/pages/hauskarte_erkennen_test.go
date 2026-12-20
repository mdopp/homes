package pages

import (
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/rundgang/rundgangfake"
)

// kuecheErkannt is the Küche as the Rundgang has it after a run: Inkling and Qwen answered; the sofa both saw,
// the shelf only Inkling, the bench under Inkling's name with Qwen's beside it, a Schreibtisch the owner renamed;
// the pendant is asked which lamp it is, the floor lamp linked by the Rundgang, the TV not switchable.
var kuecheErkannt = rundgang.Raum{
	Modelle: []rundgang.Modell{{Modell: "inkling-2-mini", Name: "Inkling 2 Mini", Sekunden: 12.4, HoeheM: 2.4, Sicherheit: "mittel", Dinge: 3, Tuer: true},
		{Modell: "qwen3.6-35b-a3b", Name: "Qwen 3.6", Sekunden: 30, HoeheM: 2.5, Dinge: 3}},
	Dinge: []rundgang.Ding{{Name: "Sofa", Groesse: "2,0×0,9×0,8", Wo: "links an der Wand", Von: []string{"Inkling 2 Mini", "Qwen 3.6"}, Sicher: true},
		{Name: "Regal", Groesse: "0,8×0,3×1,8", Wo: "rechts", Von: []string{"Inkling 2 Mini"}},
		{Name: "Holzbank", Auch: []string{"Sitzbank"}, Wo: "am Fenster", Von: []string{"Inkling 2 Mini", "Qwen 3.6"}, Sicher: true},
		{Name: "Esstisch", Auch: []string{"Schreibtisch"}, Von: []string{"Inkling 2 Mini", "Qwen 3.6"}, Sicher: true, Umbenannt: true},
		{Name: "Hängeleuchte über dem Esstisch", Von: []string{"Qwen 3.6"}}, {Name: "Stehlampe", Von: []string{"Qwen 3.6"}}, {Name: "Fernseher", Von: []string{"Qwen 3.6"}}},
	Verbindungen: []rundgang.Verbindung{
		{Ding: "Hängeleuchte über dem Esstisch", Art: "licht", Artikel: "die", Frage: true, Wahl: []rundgang.Kandidat{{ID: "light.decke", Name: "Deckenlicht"}, {ID: "light.kueche", Name: "Küchenlicht"}}},
		{Ding: "Stehlampe", Art: "licht", Artikel: "die", Geraet: "light.steh", GeraetName: "Stehlampe", Wahl: []rundgang.Kandidat{{ID: "light.steh", Name: "Stehlampe"}}},
		{Ding: "Fernseher", Art: "medien", Artikel: "der", Nicht: true}},
}

// erkennenHaus is etagenHaus with seven photos of the Küche and a fake Rundgang that has looked at it.
func erkennenHaus(t *testing.T) (StartConfig, *rundgangfake.Server) {
	t.Helper()
	_, cfg, store := etagenHaus(t)
	for range 7 {
		if _, err := store.FotoSetzen("kueche", testJPEG(t, 400, 300), time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	f := rundgangfake.New("rundgang-key")
	t.Cleanup(f.Close)
	f.Setze(rundgang.Sicht{ZeitMin: 4, Kann: true, Raeume: map[string]rundgang.Raum{"kueche": kuecheErkannt}})
	cfg.Rundgang = f.Client()
	return cfg, f
}

// erkennenPost is a POST from Homes' own page (or another site's), as user in groups.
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

// kuecheAls is the Küche's sheet as user sees it.
func kuecheAls(t *testing.T, cfg StartConfig, user, groups string) string {
	t.Helper()
	_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&raum=kueche", user, groups)
	return blatt(t, body, "raum-kueche")
}

// „Möbel erkennen“ is an admin's: the owner and an admin who is not the owner see the Rundgang's list in the
// sheet of a room with photos (the Küche, not the Flur) — sure, vermutet by whom, the other names, his own name —
// and what of it is which device; another person sees none of it and is refused a start and a word, as is a POST
// from another site. A start sends the newest six photos' ids; Homes asks no model.
func TestErkennenPerViewer(t *testing.T) {
	cfg, f := erkennenHaus(t)
	start := url.Values{"tun": {"start"}, "raum": {"kueche"}, "etage": {"eg"}}
	for _, v := range []struct{ user, groups string }{{"anna", "family"}, {"mdopp", "family,admins"}} {
		if rec := erkennenPost(t, cfg, start, v.user, v.groups, false); rec.Code != http.StatusForbidden {
			t.Errorf("%s from another site: %d", v.user, rec.Code)
		}
	}
	if rec := erkennenPost(t, cfg, start, "anna", "family", true); rec.Code != http.StatusForbidden {
		t.Fatalf("anna's start: %d", rec.Code)
	}
	if rec := erkennenPost(t, cfg, url.Values{"raum": {"kueche"}, "name": {"Regal"}, "urteil": {"ja"}}, "anna", "family", true); rec.Code != http.StatusForbidden {
		t.Errorf("anna's tick: %d", rec.Code)
	}
	if len(f.Starts()) != 0 || len(f.Worte()) != 0 {
		t.Fatalf("refused, yet sent: %v %v", f.Starts(), f.Worte())
	}
	for _, v := range []struct {
		user, groups string
		admin        bool
	}{{"mdopp", "family,admins", true}, {"anna", "family", false}, {"ben", "admins", true}} {
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&raum=kueche", v.user, v.groups)
		if !v.admin {
			mustNotContain(t, body, "Möbel erkennen", "Sofa", "<ul class=erkennen-dinge>", "Inkling", "Was davon schaltbar ist")
			continue
		}
		kueche := blatt(t, body, "raum-kueche")
		mustContain(t, kueche, `id="raum-kueche" class=blatt data-offen>`, `<button class=zweit data-laeuft="Startet …">Möbel erkennen</button>`,
			`<li><b>Inkling 2 Mini</b>: 3 Dinge in 12 s · Raumhöhe etwa 2,4 m (mittel) · Tür</li>`, `<li><b>Qwen 3.6</b>: 3 Dinge in 30 s · Raumhöhe etwa 2,5 m ()</li>`,
			`<li><b>Sofa</b> <span class="schild sicher">sicher</span> <span class=k>2,0×0,9×0,8 · links an der Wand</span>`,
			`<li><b>Regal</b> <span class=schild>vermutet: nur Inkling 2 Mini</span> <span class=k>0,8×0,3×1,8 · rechts</span>`,
			`<li><b>Holzbank</b> <span class="schild sicher">sicher</span> <span class=k>auch: Sitzbank · am Fenster</span>`,
			`<li><b>Esstisch</b> <span class="schild sicher">sicher</span> <span class=k>auch: Schreibtisch</span>`,
			`<input type=hidden name=name value="Regal"><input type=hidden name=urteil value="ja">`, `aria-pressed=false>stimmt</button>`, `aria-pressed=false>stimmt nicht</button>`,
			`<details class=umbenennen><summary>Umbenennen</summary><form method=post action=/hauskarte/erkennen><input type=hidden name=etage value="eg"><input type=hidden name=raum value="kueche"><input type=hidden name=tun value="umbenennen"><input type=hidden name=name value="Esstisch"><input name=neu maxlength=80 value="Esstisch" aria-label="Neuer Name"><button class=zweit data-laeuft="Speichert …">Speichern</button>`,
			`placeholder="Fehlt etwas? Zum Beispiel: Sofa"`,
			`<div class=verbinden><h4>Was davon schaltbar ist</h4>`, `<li class=frage><p>`+html.EscapeString("Welche Lampe ist die Hängeleuchte über dem Esstisch?")+`</p>`,
			`<input type=hidden name=name value="Hängeleuchte über dem Esstisch"><input type=hidden name=geraet value="light.decke"><button class=zweit aria-pressed=false data-laeuft="Speichert …">Deckenlicht</button>`,
			`<input type=hidden name=geraet value="keine"><button class=zweit aria-pressed=false data-laeuft="Speichert …">keine davon</button>`,
			`<li class=verbunden>Die Stehlampe ist „Stehlampe“. <span class=k>von Homes zugeordnet</span>`,
			`<li class=nicht>Der Fernseher ist nicht schaltbar. Mit einer smarten Steckdose ginge das.<form method=post action=/hauskarte/erkennen>`,
			`<input type=hidden name=still value="1"><button class=zweit data-laeuft="Speichert …">Ausblenden</button>`)
		mustNotContain(t, kueche, "Nur ein Modell", "<pre>", "erkennen-stand")
		mustNotContain(t, blatt(t, body, "raum-flur"), "Möbel erkennen") // the Flur has no photo
		mustContain(t, body, erkennenStyle, verbindenStyle)
		mustNotContain(t, body, "data-auffrischen=3 ")
	}
	rec := erkennenPost(t, cfg, start, "ben", "admins", true)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/hauskarte?etage=eg&raum=kueche" {
		t.Fatalf("start: %d %s %s", rec.Code, rec.Header().Get("Location"), rec.Body)
	}
	ids, _ := cfg.Plaetze.Fotos("kueche")
	if got := f.Starts(); len(got) != 1 || got[0] != `kueche ["`+strings.Join(ids[1:], `","`)+`"]` {
		t.Errorf("start sent %v, want the newest six of %v", got, ids)
	}
}

// Each word of the owner goes to the Rundgang as it was said — „stimmt“, „stimmt nicht“, a thing added, a new name,
// a device, „keine davon“, „Ausblenden“ — and the sheet opens again with what the Rundgang then has.
func TestErkennenWorte(t *testing.T) {
	cfg, f := erkennenHaus(t)
	k := func(felder url.Values) url.Values {
		felder.Set("raum", "kueche")
		felder.Set("etage", "eg")
		return felder
	}
	for _, felder := range []url.Values{k(url.Values{"name": {"Regal"}, "urteil": {"ja"}}), k(url.Values{"name": {"Sofa"}, "urteil": {"nein"}}), k(url.Values{"name": {"Teppich"}}),
		k(url.Values{"tun": {"umbenennen"}, "name": {"Holzbank"}, "neu": {"Sitzbank am Fenster"}}),
		k(url.Values{"tun": {"verbinden"}, "name": {"Hängeleuchte über dem Esstisch"}, "geraet": {"light.decke"}}),
		k(url.Values{"tun": {"verbinden"}, "name": {"Stehlampe"}, "geraet": {"keine"}}), k(url.Values{"tun": {"verbinden"}, "name": {"Fernseher"}, "still": {"1"}})} {
		if rec := erkennenPost(t, cfg, felder, "mdopp", "family,admins", true); rec.Code != http.StatusSeeOther {
			t.Errorf("%v: %d %s", felder, rec.Code, rec.Body)
		}
	}
	var got []string
	for _, w := range f.Worte() {
		got = append(got, w.Tun+":"+w.Name+":"+w.Urteil+w.Neu+w.Geraet)
	}
	want := "urteil:Regal:ja|urteil:Sofa:nein|dazu:Teppich:|umbenennen:Holzbank:Sitzbank am Fenster|verbinden:Hängeleuchte über dem Esstisch:light.decke|verbinden:Stehlampe:keine|ausblenden:Fernseher:"
	if strings.Join(got, "|") != want {
		t.Errorf("words:\n%s\nwant\n%s", strings.Join(got, "|"), want)
	}
	kueche := kuecheAls(t, cfg, "ben", "admins")
	mustContain(t, kueche, `<li class=nein><b>Sofa</b>  <span class=k>`, `<li><b>Regal</b> <span class="schild sicher">sicher</span>`,
		`<li><b>Teppich</b> <span class="schild sicher">von dir ergänzt</span>`, `<li><b>Sitzbank am Fenster</b> <span class="schild sicher">sicher</span> <span class=k>auch: Holzbank, Sitzbank · am Fenster</span>`,
		`<li class=verbunden>Die Hängeleuchte über dem Esstisch ist „Deckenlicht“. <span class=k>von dir zugeordnet</span><details><summary>Ändern</summary>`,
		`<input type=hidden name=geraet value="light.decke"><button class=zweit aria-pressed=true`, `aria-pressed=true>stimmt</button>`, `aria-pressed=true>stimmt nicht</button>`)
	mustNotContain(t, kueche, "Der Fernseher ist nicht schaltbar", "Welche Lampe")
	// the device he chose left the room: said, and asked again
	weg := kuecheErkannt
	weg.Verbindungen = []rundgang.Verbindung{{Ding: "Stehlampe", Art: "licht", Artikel: "die", Frage: true, Verloren: "light.weg", Wahl: []rundgang.Kandidat{{ID: "light.kueche", Name: "Küchenlicht"}}}}
	f.Setze(rundgang.Sicht{ZeitMin: 4, Kann: true, Raeume: map[string]rundgang.Raum{"kueche": weg}})
	mustContain(t, kuecheAls(t, cfg, "ben", "admins"), html.EscapeString("Das Gerät „light.weg“, das du gewählt hattest, ist in Home Assistant nicht mehr in diesem Raum."),
		`<li class=frage><p>Welche Lampe ist die Stehlampe?</p>`)
}

// What the Rundgang refuses is said in a sentence: a thing or room gone (the page was old), a device that is
// none, a name that is none, a second start, no model on the box, the Rundgang away; a room without photos
// cannot start one.
func TestErkennenAbgelehnt(t *testing.T) {
	cfg, f := erkennenHaus(t)
	for _, c := range []struct {
		felder url.Values
		code   int
		satz   string
	}{{url.Values{"raum": {"flur"}, "name": {"Sofa"}, "urteil": {"ja"}}, http.StatusConflict, "geändert"},
		{url.Values{"raum": {"kueche"}, "tun": {"verbinden"}, "name": {"Fernseher"}, "geraet": {"<script>"}}, http.StatusConflict, "geändert"},
		{url.Values{"raum": {"kueche"}, "tun": {"umbenennen"}, "name": {"Sofa"}, "neu": {"zwei\nZeilen"}}, http.StatusBadRequest, "höchstens 80 Zeichen"},
		{url.Values{"raum": {"flur"}, "tun": {"start"}}, http.StatusConflict, "geändert"}} {
		if rec := erkennenPost(t, cfg, c.felder, "mdopp", "admins", true); rec.Code != c.code || !strings.Contains(rec.Body.String(), c.satz) {
			t.Errorf("%v: %d %s", c.felder, rec.Code, rec.Body)
		}
	}
	start := url.Values{"tun": {"start"}, "raum": {"kueche"}, "etage": {"eg"}}
	f.Setze(rundgang.Sicht{ZeitMin: 4, Kann: true, Stand: &rundgang.Stand{Raum: "bad", Name: "Inkling 2 Mini", I: 1, N: 2, Fotos: 1}})
	if rec := erkennenPost(t, cfg, start, "mdopp", "admins", true); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Gerade schauen die Modelle schon Fotos an.") {
		t.Errorf("second start: %d %s", rec.Code, rec.Body)
	}
	f.Setze(rundgang.Sicht{ZeitMin: 4, Raeume: map[string]rundgang.Raum{"kueche": kuecheErkannt}})
	if rec := erkennenPost(t, cfg, start, "mdopp", "admins", true); rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "kein Bildmodell") {
		t.Errorf("no model: %d %s", rec.Code, rec.Body)
	}
	mustContain(t, kuecheAls(t, cfg, "mdopp", "admins"), "<li><b>Sofa</b>") // what was recognised stays
	f.Close()
	if rec := erkennenPost(t, cfg, start, "mdopp", "admins", true); rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "Der Rundgang antwortet gerade nicht") {
		t.Errorf("the Rundgang away: %d %s", rec.Code, rec.Body)
	}
	kueche := kuecheAls(t, cfg, "mdopp", "admins")
	mustContain(t, kueche, `<button class=zweit data-laeuft="Startet …">Möbel erkennen</button>`, `<p class=bad role=status>Der Rundgang antwortet gerade nicht, darum zeigt Homes hier nichts von „Möbel erkennen“.`)
	mustNotContain(t, kueche, "<li><b>Sofa</b>", "Was davon schaltbar ist")
	cfg.Rundgang = nil // no Rundgang on the box: no part, no door
	mustNotContain(t, kuecheAls(t, cfg, "mdopp", "admins"), "Möbel erkennen")
	if rec := erkennenPost(t, cfg, start, "mdopp", "admins", true); rec.Code != http.StatusForbidden {
		t.Errorf("without a Rundgang: %d", rec.Code)
	}
}

// While a run goes, the room says the step — loading, looking, once more, starting again, merging — and that the
// voice is slower, the button is off, the page fetches itself again every 3 s, and the list and the device part
// wait; another room's run leaves this room's list as it is. A model with no usable answer is said by name with
// why (its words behind „So hat das Modell geantwortet“), out of time with the minutes; with only one answering
// everything is vermutet, with neither the room says so.
func TestErkennenLaeuftUndScheitert(t *testing.T) {
	cfg, f := erkennenHaus(t)
	for _, c := range []struct {
		stand rundgang.Stand
		satz  string
	}{{rundgang.Stand{Name: "Inkling 2 Mini", I: 1, N: 2, Fotos: 6, Laedt: true}, "Inkling 2 Mini wird geladen … 1 von 2."},
		{rundgang.Stand{Name: "Inkling 2 Mini", I: 1, N: 2, Fotos: 6}, "Inkling 2 Mini schaut sich 6 Fotos an … 1 von 2."},
		{rundgang.Stand{Name: "Qwen 3.6", I: 2, N: 2, Fotos: 1}, "Qwen 3.6 schaut sich 1 Foto an … 2 von 2."},
		{rundgang.Stand{Name: "Qwen 3.6", I: 2, N: 2, Nochmal: true}, "Qwen 3.6 schaut noch einmal hin … 2 von 2."},
		{rundgang.Stand{Name: "Qwen 3.6", I: 2, N: 2, Laedt: true, Startet: true}, "Qwen 3.6 startet noch … neuer Versuch, 2 von 2."},
		{rundgang.Stand{Name: "Qwen 3.6", I: 2, N: 2, Ordnet: true}, "Qwen 3.6 legt zusammen, was beide Modelle verschieden genannt haben …"}} {
		c.stand.Raum = "kueche"
		f.Setze(rundgang.Sicht{ZeitMin: 4, Kann: true, Stand: &c.stand, Raeume: map[string]rundgang.Raum{"kueche": kuecheErkannt}})
		_, body, _ := familyPageAs(t, Hauskarte, cfg, "GET", HauskartePath+"?etage=eg&raum=kueche", "mdopp", "family,admins")
		kueche := blatt(t, body, "raum-kueche")
		mustContain(t, kueche, `<p class="k erkennen-stand" role=status>`+c.satz+` Die Sprache ist währenddessen etwas langsamer.</p>`, `<button class=zweit disabled data-laeuft="Startet …">Möbel erkennen</button>`)
		mustContain(t, body, `<div hidden data-auffrischen=3 data-live=seite></div>`)
		mustNotContain(t, kueche, "<ul class=erkennen-dinge>", "Was davon schaltbar ist")
	}
	f.Setze(rundgang.Sicht{ZeitMin: 4, Kann: true, Stand: &rundgang.Stand{Raum: "bad", Name: "Qwen 3.6", I: 2, N: 2}, Raeume: map[string]rundgang.Raum{"kueche": kuecheErkannt}})
	mustContain(t, kuecheAls(t, cfg, "mdopp", "family,admins"), `<button class=zweit data-laeuft="Startet …">Möbel erkennen</button>`, "<li><b>Sofa</b>", "Was davon schaltbar ist")
	nurInkling := rundgang.Raum{Modelle: []rundgang.Modell{kuecheErkannt.Modelle[0], {Modell: "qwen3.6-35b-a3b", Name: "Qwen 3.6", Fehler: "kaputt", Grund: "liste", Roh: "Ich sehe ein Sofa."}},
		Dinge: []rundgang.Ding{{Name: "Sofa", Von: []string{"Inkling 2 Mini"}}}}
	f.Setze(rundgang.Sicht{ZeitMin: 4, Kann: true, Raeume: map[string]rundgang.Raum{"kueche": nurInkling}})
	kueche := kuecheAls(t, cfg, "ben", "admins")
	mustContain(t, kueche, `<li class=bad><b>Qwen 3.6</b>: keine brauchbare Antwort (keine Liste), auch nicht beim zweiten Versuch; von ihm gibt es diesmal nichts.<details><summary>So hat das Modell geantwortet</summary><pre>Ich sehe ein Sofa.</pre></details></li>`,
		"Nur ein Modell hat geantwortet; darum ist alles nur vermutet.", `<li><b>Sofa</b> <span class=schild>vermutet: nur Inkling 2 Mini</span>`)
	mustNotContain(t, kueche, `schild sicher`)
	keines := rundgang.Raum{Modelle: []rundgang.Modell{{Modell: "inkling-2-mini", Name: "Inkling 2 Mini", Fehler: "kaputt", Grund: "fehler"}, {Modell: "qwen3.6-35b-a3b", Name: "Qwen 3.6", Fehler: "zeit"},
		{Modell: "x", Name: "Gemma", Fehler: "besetzt", Wer: "werkstatt"}, {Modell: "y", Name: "Inkling 3", Fehler: "fehlt"}, {Modell: "z", Name: "Qwen 4", Fehler: "kaputt", Grund: "laden"},
		{Modell: "w", Name: "Gemma 4", Fehler: "kaputt", Grund: "abgeschnitten", Roh: "{"}}}
	f.Setze(rundgang.Sicht{ZeitMin: 4, Kann: true, Raeume: map[string]rundgang.Raum{"kueche": keines}})
	mustContain(t, kuecheAls(t, cfg, "ben", "admins"), `<li class=bad><b>Inkling 2 Mini</b>: Das Modell hat mit einem Fehler geantwortet; von ihm gibt es diesmal nichts.</li>`,
		`<li class=bad><b>Qwen 3.6</b>: Keine Antwort innerhalb von 4 Min.; abgebrochen.</li>`, `<li class=bad><b>Gemma</b>: Die Grafikkarte nutzt gerade werkstatt; dieses Modell wurde übersprungen.`,
		`<li class=bad><b>Inkling 3</b>: Die Box bietet dieses Modell gerade nicht an; übersprungen.</li>`,
		`<li class=bad><b>Qwen 4</b>: Das Modell konnte nicht starten (die Grafikkarte war noch belegt). Versuch es gleich noch einmal.</li>`,
		`<li class=bad><b>Gemma 4</b>: keine brauchbare Antwort (zu lang, abgebrochen)`, "Keines der beiden Modelle hat diesmal eine brauchbare Antwort gegeben. Probier es später noch einmal.")
	f.Setze(rundgang.Sicht{ZeitMin: 4, Kann: true, Raeume: map[string]rundgang.Raum{}})
	mustContain(t, kuecheAls(t, cfg, "ben", "admins"), "Inkling 2 Mini und dann Qwen 3.6 schauen sich die Fotos dieses Raums an (höchstens die 6 neuesten).", "Die Fotos verlassen die Box nicht.")
}
