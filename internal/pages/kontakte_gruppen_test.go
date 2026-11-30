package pages

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// gruppenCfg is kennenCfg with groups that overlap (owner 2026-11-30: „Gruppen … mergen/splitten“):
// Renegades {Ginten, Thomas, Uwe}, TFC {Ginten, Vera}, TFC ORGA {Ginten}, Kita {Thomas}; „My
// Contacts“, the phone's own, on several. Ben's book has one group of his own.
func gruppenCfg(t *testing.T) StartConfig {
	cfg, dav := pruefenCfg(t)
	for name, card := range map[string]string{
		"gi": "UID:gi\r\nFN:Alexander Ginten\r\nN:Ginten;Alexander;;;Torwart\r\nCATEGORIES:Renegades,TFC,TFC ORGA,My Contacts\r\n",
		"t":  "UID:t\r\nFN:Thomas Kita\r\nN:Kita;Thomas;;;\r\nCATEGORIES:Kita,renegades\r\n",
		"u":  "UID:u\r\nFN:Uwe Ufer\r\nCATEGORIES:Renegades,My Contacts\r\n",
		"v":  "UID:v\r\nFN:Vera Vogel\r\nCATEGORIES:TFC\r\n",
		"b":  "UID:b\r\nFN:Björn Beispiel\r\nN:Beispiel;Björn;;;\r\n",
	} {
		dav.Put("/anna/handy-kontakte/"+name+".vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\n"+card+"END:VCARD\r\n")
	}
	dav.AddAddressBook("/ben/handy-kontakte/", "Handy-Kontakte")
	dav.Put("/ben/handy-kontakte/x.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:x\r\nFN:Xaver\r\nCATEGORIES:Bens Chor\r\nEND:VCARD\r\n")
	dav.AddAddressBook("/carla/handy-kontakte/", "Handy-Kontakte")
	return cfg
}

// gruppenPost posts form as wer; the page it led to (a redirect followed, as the browser does) and its address.
func gruppenPost(t *testing.T, cfg StartConfig, wer, gruppen string, form url.Values) (string, string) {
	t.Helper()
	rec := frag(KontakteGruppen(cfg), "POST", KontakteGruppenPath, wer, gruppen, form)
	if rec.Code != http.StatusSeeOther {
		return rec.Body.String(), ""
	}
	ziel := rec.Header().Get("Location")
	return frag(KontakteGruppen(cfg), "GET", ziel, wer, gruppen, nil).Body.String(), ziel
}

// gruppenWartet are wer's group changes waiting for the phone, uid: vorher>nachher, …, one card per answer.
func gruppenWartet(cfg StartConfig, wer string) string {
	var out []string
	for _, f := range cfg.Antworten.FuersHandy(wer) {
		var as []string
		for _, a := range f.Aenderungen {
			as = append(as, a.Vorher+">"+a.Nachher)
		}
		out = append(out, f.UID+": "+strings.Join(as, ", "))
	}
	return strings.Join(out, " | ")
}

// The list: her groups, the largest first, each with how many; the phone's own never. Per viewer:
// another person sees his own, an admin who is not the owner hers (none), never anna's.
func TestGruppenListeProPerson(t *testing.T) {
	cfg := gruppenCfg(t)
	body := frag(KontakteGruppen(cfg), "GET", KontakteGruppenPath, "anna", "family", nil).Body.String()
	mustContain(t, body, `<nav class=pfad aria-label="Wo du bist"><a href=/kontakte>Kontakte</a> › <a href="/kontakte/privat">Meine</a> › <span>Gruppen</span></nav>`, "<h1>Gruppen</h1>",
		`<input type=checkbox name=g value="Renegades" aria-label="„Renegades“ zum Zusammenlegen auswählen"></label><a href="/kontakte/gruppen?gruppe=Renegades"><b>Renegades</b><span class=k>3 Personen</span></a>`,
		`<b>TFC ORGA</b><span class=k>1 Person</span>`, `<button name=zusammen value=1 data-laeuft="Lädt …">Zusammenlegen</button>`)
	before(t, body, "<b>Renegades</b>", "<b>TFC</b>")
	before(t, body, "<b>TFC</b>", "<b>Kita</b>")
	mustNotContain(t, body, "My Contacts", "Bens Chor")
	body = frag(KontakteGruppen(cfg), "GET", KontakteGruppenPath, "ben", "family", nil).Body.String()
	mustContain(t, body, "<b>Bens Chor</b><span class=k>1 Person</span>")
	mustNotContain(t, body, "Renegades", "TFC")
	body = frag(KontakteGruppen(cfg), "GET", KontakteGruppenPath, "carla", "family,admins", nil).Body.String()
	mustContain(t, body, "Noch keine Gruppen.")
	mustNotContain(t, body, "Renegades", "Bens Chor")
	for _, wer := range []string{"ben", "carla"} {
		mustContain(t, frag(KontakteGruppen(cfg), "GET", KontakteGruppenPath+"?gruppe=Renegades", wer, "family,admins", nil).Body.String(), "Diese Gruppe gibt es nicht mehr.")
	}
	// the ways in: Meine Kontakte and Namen aufräumen
	link := `<p class=weiter-in><a href="/kontakte/gruppen">Gruppen</a></p>`
	mustContain(t, frag(MeineKontakte(cfg), "GET", MeineKontaktePath, "anna", "family", nil).Body.String(), link)
	mustContain(t, frag(MeineKontakte(cfg), "GET", MeineAufraeumenPath, "anna", "family", nil).Body.String(), link)
	// without the phone's way (no store) there is no page
	cfg.Antworten = nil
	if rec := frag(KontakteGruppen(cfg), "GET", KontakteGruppenPath, "anna", "family", nil); rec.Code != http.StatusSeeOther {
		t.Fatal(rec.Code)
	}
}

// Merge (owner 2026-11-30): tick, pick or type the name, the preview counts who ends up in it and
// who was in several; Zusammenlegen sends one change per card that changes, everyone in it once.
// Fewer than two, a name the phone uses itself, another person's: refused, said on the page.
func TestGruppenZusammenlegen(t *testing.T) {
	cfg := gruppenCfg(t)
	body := frag(KontakteGruppen(cfg), "GET", KontakteGruppenPath+"?zusammen=1&g=TFC&g=Renegades&g=TFC+ORGA", "anna", "family", nil).Body.String()
	mustContain(t, body, "<h1>Gruppen zusammenlegen</h1>", `<label class=wahl><input type=radio name=name value="Renegades" checked> Renegades</label>`,
		`<label class=wahl><input type=radio name=name value=""> Anderer Name</label>`, `<input name=name-neu maxlength=60`,
		`<p class=vorschau-zeile aria-live=polite>3 Gruppen → „<span class=ziel>Renegades</span>“, 4 Personen (1 doppelt)</p>`, `<button name=tun value=zusammenlegen`, gruppenVScript)
	mustContain(t, frag(KontakteGruppen(cfg), "GET", KontakteGruppenPath+"?zusammen=1&g=TFC", "anna", "family", nil).Body.String(), "Hake mindestens zwei Gruppen an")
	merge := url.Values{"tun": {"zusammenlegen"}, "g": {"Renegades", "TFC", "TFC ORGA"}, "name": {"Renegades"}}
	for _, v := range [][2]string{{"ben", "family"}, {"carla", "family,admins"}} { // none of theirs: nothing sent, anna's untouched
		mustContain(t, first(gruppenPost(t, cfg, v[0], v[1], merge)), "Hake mindestens zwei Gruppen an")
		if gruppenWartet(cfg, v[0])+gruppenWartet(cfg, "anna") != "" {
			t.Fatalf("%s: %s", v[0], gruppenWartet(cfg, "anna"))
		}
	}
	body, _ = gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"zusammenlegen"}, "g": merge["g"], "name-neu": {"my contacts"}})
	mustContain(t, body, "„my contacts“ ist eine Gruppe deines Telefons selbst.", `<h1>Gruppen zusammenlegen</h1>`) // back where she was
	body, ziel := gruppenPost(t, cfg, "anna", "family", merge)
	if !strings.HasPrefix(ziel, KontakteGruppenPath+"?auftrag=") || !strings.HasSuffix(ziel, "&gruppe=Renegades") {
		t.Fatal(ziel)
	}
	if got := gruppenWartet(cfg, "anna"); got != "gi: TFC>, TFC ORGA> | t: renegades>, >Renegades | v: TFC>, >Renegades" {
		t.Fatal(got)
	}
	mustContain(t, body, "<h1>Renegades</h1>", "3 Karten werden geändert – dein Telefon trägt es ein.", `<progress max=3 value=0></progress>`, "0 von 3 eingetragen.",
		`data-korrektur="homes.korrektur.`, `data-auffrischen=20 data-live=seite`, `<p class=k>4 Personen</p>`)
	if n := strings.Count(body, `name=uid value="gi"`); n != 1 { // in it once
		t.Fatalf("Ginten %d times", n)
	}
	// the list shows it as it will be, before the phone wrote it
	body = frag(KontakteGruppen(cfg), "GET", KontakteGruppenPath, "anna", "family", nil).Body.String()
	mustContain(t, body, "<b>Renegades</b><span class=k>4 Personen</span>")
	mustNotContain(t, body, "<b>TFC</b>", "<b>TFC ORGA</b>")
	// into a new name, typed
	cfg = gruppenCfg(t)
	gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"zusammenlegen"}, "g": {"Kita", "TFC ORGA"}, "name": {""}, "name-neu": {"  Die   Truppe "}})
	if got := gruppenWartet(cfg, "anna"); got != "gi: TFC ORGA>, >Die Truppe | t: Kita>, >Die Truppe" {
		t.Fatal(got)
	}
}

func first(a, _ string) string { return a }

// Rename and delete: each card in it changes, the contacts stay; a name that cannot be one is said.
func TestGruppeUmbenennenLoeschen(t *testing.T) {
	cfg := gruppenCfg(t)
	body := frag(KontakteGruppen(cfg), "GET", KontakteGruppenPath+"?gruppe=renegades", "anna", "family", nil).Body.String()
	mustContain(t, body, "<h1>Renegades</h1>", `<a href="/kontakte/privat">Meine</a> › <a href="/kontakte/gruppen">Gruppen</a> › <span>Renegades</span>`,
		`aria-controls=umbenennen>Umbenennen</button></div><div id=umbenennen class=klappe hidden>`, `<input name=name value="Renegades" maxlength=60`,
		`<li><label><input type=checkbox name=uid value="gi"><span><b>Alexander Ginten</b> <span class=k>Torwart</span></span></label></li>`,
		`<option>TFC</option>`, `<input type=checkbox name=raus value=1 checked> aus dieser entfernen`,
		`<li hidden><label><input type=checkbox name=uid value="v"><span><b>Vera Vogel</b></span></label></li>`,
		`aria-controls=loeschen>Gruppe löschen</button>`, `„Renegades“ löschen? Wer drin ist (3 Personen), bleibt in deinen Kontakten – nur die Gruppe geht.`)
	mustNotContain(t, body, `<option>Renegades</option>`, `<li hidden><label><input type=checkbox name=uid value="u">`)
	body, _ = gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"umbenennen"}, "gruppe": {"Renegades"}, "name": {strings.Repeat("x", 61)}})
	mustContain(t, body, "<h1>Renegades</h1>", "Der Name der Gruppe ist zu lang")
	body, ziel := gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"umbenennen"}, "gruppe": {"Renegades"}, "name": {"Kicker"}})
	mustContain(t, body, "<h1>Kicker</h1>", "3 Karten werden geändert")
	if !strings.HasSuffix(ziel, "&gruppe=Kicker") {
		t.Fatal(ziel)
	}
	if got := gruppenWartet(cfg, "anna"); got != "gi: Renegades>, >Kicker | t: renegades>, >Kicker | u: Renegades>, >Kicker" {
		t.Fatal(got)
	}
	mustContain(t, first(gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"umbenennen"}, "gruppe": {"Kicker"}, "name": {"Kicker"}})), "Da ändert sich nichts – es ist schon so.")
	body, ziel = gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"loeschen"}, "gruppe": {"TFC"}})
	if !strings.HasPrefix(ziel, KontakteGruppenPath+"?auftrag=") || strings.Contains(ziel, "gruppe=") {
		t.Fatal(ziel)
	}
	mustContain(t, body, "<h1>Gruppen</h1>", "2 Karten werden geändert")
	mustNotContain(t, body, "<b>TFC</b>")
	if got := gruppenWartet(cfg, "anna"); !strings.HasSuffix(got, " | gi: TFC> | v: TFC>") {
		t.Fatal(got)
	}
	// another person's group of the same name is not hers
	body, _ = gruppenPost(t, cfg, "ben", "family", url.Values{"tun": {"loeschen"}, "gruppe": {"Kita"}})
	mustContain(t, body, "Diese Gruppe gibt es nicht mehr.")
	if gruppenWartet(cfg, "ben") != "" {
		t.Fatal(gruppenWartet(cfg, "ben"))
	}
}

// Split and the members: the ticked out of it, into a new or another group (out of this one or,
// unticked, in both), someone added; nobody ticked is said; a card not hers is never touched.
func TestGruppeAufteilen(t *testing.T) {
	cfg := gruppenCfg(t)
	mustContain(t, first(gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"neu"}, "gruppe": {"Renegades"}, "neu": {"Kicker"}})), "Hake zuerst an, wen es betrifft.")
	body, ziel := gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"neu"}, "gruppe": {"Renegades"}, "neu": {"Kicker"}, "raus": {"1"}, "uid": {"gi", "t", "v", "x"}})
	if !strings.HasSuffix(ziel, "&gruppe=Renegades") {
		t.Fatal(ziel)
	}
	mustContain(t, body, "2 Karten werden geändert", "<p class=k>1 Person</p>")
	if got := gruppenWartet(cfg, "anna"); got != "gi: Renegades>, >Kicker | t: renegades>, >Kicker" {
		t.Fatal(got)
	}
	cfg = gruppenCfg(t)
	gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"andere"}, "gruppe": {"Renegades"}, "andere": {"Kita"}, "uid": {"gi", "t", "u"}})
	if got := gruppenWartet(cfg, "anna"); got != "gi: >Kita | u: >Kita" {
		t.Fatal(got)
	}
	cfg = gruppenCfg(t)
	gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"entfernen"}, "gruppe": {"TFC"}, "uid": {"v"}})
	gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"dazu"}, "gruppe": {"TFC"}, "uid": {"b", "gi"}})
	if got := gruppenWartet(cfg, "anna"); got != "v: TFC> | b: >TFC" {
		t.Fatal(got)
	}
	gruppenPost(t, cfg, "ben", "family", url.Values{"tun": {"dazu"}, "gruppe": {"Bens Chor"}, "uid": {"gi"}}) // anna's card, from ben
	if gruppenWartet(cfg, "ben") != "" {
		t.Fatal(gruppenWartet(cfg, "ben"))
	}
}

// Where the phone stands: waiting with its progress, done, or the cards it could not change by
// name with „Noch einmal senden“, which sends what is still to do of them; per viewer.
func TestGruppenStand(t *testing.T) {
	cfg := gruppenCfg(t)
	_, ziel := gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"zusammenlegen"}, "g": {"TFC", "Kita"}, "name": {"TFC"}})
	fs := cfg.Antworten.FuersHandy("anna")
	if len(fs) != 1 || fs[0].UID != "t" {
		t.Fatalf("%+v", fs)
	}
	for _, wer := range []string{"ben", "carla"} {
		mustNotContain(t, frag(KontakteGruppen(cfg), "GET", ziel, wer, "family,admins", nil).Body.String(), "Karte", `class="gut auftrag"`, `class="achtung auftrag"`)
	}
	mustContain(t, frag(KontakteGruppen(cfg), "GET", ziel, "anna", "family", nil).Body.String(), "1 Karte wird geändert – dein Telefon trägt es ein.")
	if _, err := cfg.Antworten.VomHandy(fs[0].ID, "anna", []int{0}, nil); err != nil { // out of Kita, not into TFC
		t.Fatal(err)
	}
	body := frag(KontakteGruppen(cfg), "GET", ziel, "anna", "family", nil).Body.String()
	mustContain(t, body, `<div class="achtung auftrag" role=alert><p>Diese konnte dein Telefon nicht ändern (1 von 1)`, `<li>Thomas Kita</li>`, `<button name=tun value=nochmal`)
	mustNotContain(t, body, "data-auffrischen=20", "Fertig")
	body, ziel = gruppenPost(t, cfg, "anna", "family", url.Values{"tun": {"nochmal"}, "auftrag": {fs[0].Auftrag}, "gruppe": {"TFC"}})
	mustContain(t, body, "1 Karte wird geändert")
	fs = cfg.Antworten.FuersHandy("anna")
	if got := gruppenWartet(cfg, "anna"); len(fs) != 1 || got != "t: >TFC" {
		t.Fatal(got)
	}
	cfg.Antworten.VomHandy(fs[0].ID, "anna", []int{0}, nil)
	body = frag(KontakteGruppen(cfg), "GET", ziel, "anna", "family", nil).Body.String()
	mustContain(t, body, `<div class="gut auftrag" role=status><span class=punkt></span><p>Fertig – dein Telefon hat 1 Karte geändert.</p></div>`)
	mustNotContain(t, body, "data-auffrischen=20", "role=alert")
	// Noch einmal from someone else: nothing of anna's
	mustContain(t, first(gruppenPost(t, cfg, "ben", "family", url.Values{"tun": {"nochmal"}, "auftrag": {fs[0].Auftrag}})), "Da ändert sich nichts")
}
