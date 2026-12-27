package pages

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/plugin"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// The pages that ask something, as one screen of the app (owner 2026-12-27:
// „Müssen erst in die App: … Kontakte aufräumen und Familie. Auch gerne
// direkt“): Homes says the parts, the buttons and what a button asks for, the
// app only draws them. A button's Mit and what was filled in come back as the
// form of the page of the same, so the page's own functions answer it.
type (
	// fdFeld is one thing a button asks for: a line of text, with Wahl one of
	// them (Frei: or another, typed), with Viele any of them.
	fdFeld struct {
		Name    string   `json:"name"`
		Wort    string   `json:"wort,omitempty"`
		Wert    string   `json:"wert,omitempty"`
		Wahl    []fdWahl `json:"wahl,omitempty"`
		Viele   bool     `json:"viele,omitempty"`
		Frei    bool     `json:"frei,omitempty"`
		Hinweis string   `json:"hinweis,omitempty"`
	}
	fdWahl struct {
		Wert string `json:"wert"`
		Wort string `json:"wort"`
		An   bool   `json:"an,omitempty"`
	}
	seitenFrage struct {
		Art  string     `json:"art"`
		Name string     `json:"name"`
		Mit  url.Values `json:"mit"`
	}
	// seitenArt is one of them: tun reads the form, lesen draws what is there now.
	seitenArt struct {
		da    func(r *http.Request, cfg StartConfig) bool
		tun   func(r *http.Request, cfg StartConfig, name string) (said, problem string)
		lesen func(r *http.Request, cfg StartConfig, name string) fdAntwort
	}
)

// The names of the pages, as the app opens them.
const (
	seiteAufraeumen  = "aufraeumen"
	seiteGruppen     = "gruppen"
	seiteWer         = "wer-ist-wer"
	seiteGesichter   = "gesichter"
	seiteTelefonbuch = "telefonbuch"
	seiteScans       = "scans"
	seiteFamilie     = "familie"
)

func seitenArten() map[string]seitenArt {
	return map[string]seitenArt{
		seiteAufraeumen: {da: seiteEigene, tun: func(r *http.Request, cfg StartConfig, _ string) (string, string) { return aufraeumenPost(r, cfg) }, lesen: saAufraeumen},
		seiteGruppen:    {da: seiteEigene, tun: saGruppenTun, lesen: saGruppen},
		seiteWer:        {da: seiteMitFamilie, tun: saWerTun, lesen: saWer},
		seiteGesichter:  {da: privatEigen, tun: saGesichterTun, lesen: saGesichter},
		seiteTelefonbuch: {da: func(r *http.Request, cfg StartConfig) bool {
			return cfg.Archive[r.Header.Get("Remote-User")] && cfg.Plugins != nil
		},
			tun: saTelefonbuchTun, lesen: saTelefonbuch},
		seiteScans:   {da: func(r *http.Request, cfg StartConfig) bool { return cfg.Zuordnen != nil && isAdmin(r) }, tun: saScansTun, lesen: saScans},
		seiteFamilie: {da: seiteMitFamilie, tun: saFamilieTun, lesen: saFamilie},
	}
}

func seiteEigene(r *http.Request, cfg StartConfig) bool {
	return cfg.pruefenAn() && cfg.Contacts != nil && r.Header.Get("Remote-User") != ""
}

func seiteMitFamilie(r *http.Request, cfg StartConfig) bool {
	return cfg.Familie != nil && r.Header.Get("Remote-User") != ""
}

// SeiteApp answers GET /napi/seite?art=&name= and POST {art, name, mit}, for
// the device's person; what this person has not is gone (410), never named.
func SeiteApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	arten := seitenArten()
	return func(w http.ResponseWriter, r *http.Request, person string) {
		r = alsPerson(r, cfg, person)
		f := seitenFrage{Art: r.URL.Query().Get("art"), Name: r.URL.Query().Get("name")}
		if r.Method == http.MethodPost && json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&f) != nil {
			fdSagen(w, http.StatusBadRequest, map[string]string{"fehler": "Das geht hier nicht."})
			return
		}
		a, ok := arten[f.Art]
		if !ok || !a.da(r, cfg) {
			fdSagen(w, http.StatusGone, map[string]string{"fehler": "Das gibt es hier nicht."})
			return
		}
		r.PostForm = url.Values{}
		said := ""
		if r.Method == http.MethodPost {
			if f.Mit != nil {
				r.PostForm = f.Mit
			}
			r.Form = r.PostForm // read already: FormValue parses nothing any more
			var problem string
			if said, problem = a.tun(r, cfg, f.Name); problem != "" {
				fdSagen(w, http.StatusConflict, map[string]string{"fehler": problem})
				return
			}
		}
		out := a.lesen(r, cfg, f.Name)
		out.Satz = said
		if out.Karten == nil {
			out.Karten = []fdKarte{}
		}
		fdSagen(w, http.StatusOK, out)
	}
}

// saSagt is a page of one sentence.
func saSagt(titel, satz string) fdAntwort {
	return fdAntwort{Titel: titel, Karten: []fdKarte{{Zeilen: []fdZeile{{Text: satz}}}}}
}

func saKnopf(sp texte.Sprache, wort, laeuft texte.ID, mit ...string) fdKnopf {
	k := fdKnopf{Wort: sp.T(wort), Mit: url.Values{}}
	if laeuft != "" {
		k.Laeuft = sp.T(laeuft)
	}
	for i := 0; i+1 < len(mit); i += 2 {
		k.Mit.Add(mit[i], mit[i+1])
	}
	return k
}

func (k fdKnopf) haupt() fdKnopf { k.Haupt = true; return k }

func (k fdKnopf) fragt(fs ...fdFeld) fdKnopf { k.Felder = fs; return k }

// saSeite is a button that opens another of these pages.
func saSeite(wort, art, name string) fdKnopf { return fdKnopf{Wort: wort, Seite: art, Name: name} }

func saEigene(r *http.Request, cfg StartConfig) (all []caldav.Contact, err error) {
	fetch(r, func(ctx context.Context) { all, err = meineKontakte(ctx, cfg, r.Header.Get("Remote-User")) })
	if err != nil {
		protokoll.Printf("homes: seite: one's own contacts: %v", err)
	}
	return all, err
}

// --- Namen aufräumen ---

func saAufraeumen(r *http.Request, cfg StartConfig, _ string) fdAntwort {
	sp := texte.Von(r)
	out := fdAntwort{Titel: sp.T(texte.Aufraeumen)}
	all, err := saEigene(r, cfg)
	if err != nil {
		return saSagt(out.Titel, saysNoContacts)
	}
	vs, stand := aufraeumenVorschlaege(r, cfg, all)
	var gs []fdWahl
	for _, g := range haushalt.AlleGruppen(all) {
		gs = append(gs, fdWahl{Wert: g, Wort: g})
	}
	zeile := func(v kontaktantwort.Vorschlag, erledigt bool) fdZeile {
		z := fdZeile{Titel: kontaktName(v.Contact)}
		if stand[v.UID] == kontaktantwort.Angenommen && !erledigt {
			z.Text = sp.T(texte.AufraeumenWartet)
			return z
		}
		var was []string
		for _, f := range aufraeumenFelder(v) {
			if f.vorher != f.nachher {
				was = append(was, sp.T(artText[f.art])+": "+cmp.Or(f.nachher, "– (statt „"+f.vorher+"“)"))
			}
		}
		z.Text = strings.Join(was, "\n")
		wort := texte.AufraeumenDoch
		if !erledigt {
			wort = texte.AufraeumenAnpassen
			if stand[v.UID] == kontaktantwort.Uebersprungen {
				z.Text += "\n" + sp.T(texte.AufraeumenNicht)
			}
			z.Knoepfe = []fdKnopf{saKnopf(sp, texte.AufraeumenPasst, texte.KennenLaeuft, "aufraeumen", "passt", "uid", v.UID).haupt()}
		}
		z.Knoepfe = append(z.Knoepfe, saKnopf(sp, wort, texte.KennenLaeuft, "aufraeumen", "anpassen", "uid", v.UID).fragt(aufraeumenAnders(sp, v, gs)...))
		if !erledigt {
			z.Knoepfe = append(z.Knoepfe, saKnopf(sp, texte.AufraeumenLassen, texte.KennenLaeuft, "aufraeumen", "lassen", "uid", v.UID))
		}
		return z
	}
	oben := fdKarte{Zeilen: []fdZeile{{Text: sp.T(texte.AufraeumenWozu)}}}
	offen, gehalten, erledigt := fdKarte{}, fdKarte{}, fdKarte{Titel: "Erledigte", Zu: true}
	n := 0
	for _, v := range vs {
		offen.Zeilen = append(offen.Zeilen, zeile(v, false))
		if stand[v.UID] != kontaktantwort.Angenommen {
			n++
		}
	}
	for _, v := range aufraeumenGehalten(r, cfg, all) {
		ziel, _ := kontaktantwort.Ziel(kontaktantwort.TeileVon(v.Contact), v.Aenderungen())
		gehalten.Zeilen = append(gehalten.Zeilen, fdZeile{Titel: kontaktName(v.Contact), Text: kontaktantwort.HandFelder(ziel)})
	}
	for _, v := range aufraeumenErledigt(r, cfg, all) {
		erledigt.Zeilen = append(erledigt.Zeilen, zeile(v, true))
	}
	if n > 1 {
		oben.Zeilen = append(oben.Zeilen, fdZeile{Titel: sp.T(texte.AufraeumenAlle), Knoepfe: []fdKnopf{saKnopf(sp, texte.AufraeumenAlle, texte.KennenLaeuft, "alle-passt", "1").haupt()}})
	}
	if len(offen.Zeilen)+len(gehalten.Zeilen) == 0 {
		oben.Zeilen = []fdZeile{{Text: sp.T(texte.AufraeumenNichts)}}
	}
	out.Karten = []fdKarte{oben}
	if len(gehalten.Zeilen) > 0 {
		out.Karten = append(out.Karten, fdKarte{Zeilen: []fdZeile{{Text: fmt.Sprintf(sp.T(texte.NamenPauseAufraeumen), len(gehalten.Zeilen))}}}, gehalten)
	}
	for _, k := range []fdKarte{offen, erledigt} {
		if len(k.Zeilen) > 0 {
			out.Karten = append(out.Karten, k)
		}
	}
	return out
}

// aufraeumenAnders is what „Anpassen“ asks for, filled in with the suggestion.
func aufraeumenAnders(sp texte.Sprache, v kontaktantwort.Vorschlag, alle []fdWahl) []fdFeld {
	var gs []fdWahl
	nachher := v.GruppenNachher()
	for _, g := range nachher {
		gs = append(gs, fdWahl{Wert: g, Wort: g, An: true})
	}
	for _, g := range alle {
		if !slices.ContainsFunc(nachher, func(n string) bool { return strings.EqualFold(n, g.Wert) }) {
			gs = append(gs, g)
		}
	}
	fs := []fdFeld{{Name: "vorname", Wort: sp.T(texte.ArtVorname), Wert: v.Vorname}, {Name: "nachname", Wort: sp.T(texte.ArtNachname), Wert: v.Nachname},
		{Name: "zusatz", Wort: sp.T(texte.KennenZusatz), Wert: v.Zusatz}}
	if len(gs) > 0 {
		fs = append(fs, fdFeld{Name: "gruppe", Wort: sp.T(texte.AufraeumenGruppen), Wahl: gs, Viele: true})
	}
	return append(fs, fdFeld{Name: "gruppe-neu", Wort: sp.T(texte.GruppenNeueName)}, fdFeld{Name: "notiz", Wort: sp.T(texte.ArtNotiz), Wert: v.Notiz})
}

// --- Gruppen ---

// saGruppenAlle are one's own contacts as they will be: what waits for the phone applied.
func saGruppenAlle(r *http.Request, cfg StartConfig) ([]caldav.Contact, error) {
	all, err := saEigene(r, cfg)
	if err == nil {
		all = kontaktantwort.MitWartenden(all, cfg.Antworten.FuersHandy(r.Header.Get("Remote-User")))
	}
	return all, err
}

func saGruppenTun(r *http.Request, cfg StartConfig, _ string) (string, string) {
	sp := texte.Von(r)
	all, err := saGruppenAlle(r, cfg)
	if err != nil {
		return "", saysNoContacts
	}
	ziel, id, text := gruppenAendern(r, cfg, all)
	if ziel == "" {
		return "", cmp.Or(text, sp.T(id))
	}
	u, _ := url.Parse(ziel)
	n := len(cfg.Antworten.ImAuftrag(r.Header.Get("Remote-User"), u.Query().Get("auftrag")))
	return karten(sp, n) + " " + sp.T(texte.GruppenApp), ""
}

func saGruppen(r *http.Request, cfg StartConfig, name string) fdAntwort {
	sp := texte.Von(r)
	all, err := saGruppenAlle(r, cfg)
	if err != nil {
		return saSagt(sp.T(texte.GruppenTitel), saysNoContacts)
	}
	gs := kontaktantwort.Gruppenliste(all)
	if i := slices.IndexFunc(gs, func(g kontaktantwort.Gruppe) bool { return name != "" && strings.EqualFold(g.Name, name) }); i >= 0 {
		return saGruppe(sp, all, gs, gs[i])
	}
	if name != "" { // renamed, merged or deleted just now: the list has it under its new name
		return saSagt(name, sp.T(texte.GruppenGibtsNicht))
	}
	if len(gs) == 0 {
		return saSagt(sp.T(texte.GruppenTitel), sp.T(texte.GruppenVKeine))
	}
	oben := fdKarte{Zeilen: []fdZeile{{Text: sp.T(texte.GruppenWozu)}}}
	liste, wahl := fdKarte{}, []fdWahl{}
	for _, g := range gs {
		liste.Zeilen = append(liste.Zeilen, fdZeile{Titel: g.Name, Text: personen(sp, len(g.Mitglieder)), Knoepfe: []fdKnopf{saSeite(g.Name, seiteGruppen, g.Name)}})
		wahl = append(wahl, fdWahl{Wert: g.Name, Wort: g.Name + " · " + personen(sp, len(g.Mitglieder))})
	}
	out := fdAntwort{Titel: sp.T(texte.GruppenTitel), Karten: []fdKarte{oben, liste}}
	if len(gs) > 1 {
		out.Karten = append(out.Karten, fdKarte{Zeilen: []fdZeile{{Titel: sp.T(texte.GruppenZusammenTitel), Text: sp.T(texte.GruppenEinmal),
			Knoepfe: []fdKnopf{saKnopf(sp, texte.GruppenZusammenlegen, texte.KennenLaeuft, "tun", "zusammenlegen").haupt().fragt(
				fdFeld{Name: "g", Wort: sp.T(texte.GruppenZweiWaehlen), Wahl: wahl, Viele: true},
				fdFeld{Name: "name-neu", Wort: sp.T(texte.GruppenNameWaehlen), Wahl: namenWahl(gs, ""), Frei: true})}}}})
	}
	return out
}

func namenWahl(gs []kontaktantwort.Gruppe, ohne string) (out []fdWahl) {
	for _, g := range gs {
		if g.Name != ohne {
			out = append(out, fdWahl{Wert: g.Name, Wort: g.Name})
		}
	}
	return out
}

// saGruppe is one group: who is in it, and all that is done with it.
func saGruppe(sp texte.Sprache, all []caldav.Contact, gs []kontaktantwort.Gruppe, g kontaktantwort.Gruppe) fdAntwort {
	wer := func(ct caldav.Contact) string {
		return cmp.Or(oneLine(ct.Name), oneLine(ct.Org), "(ohne Namen)")
	}
	leute, drin, andere := fdKarte{Titel: sp.T(texte.GruppenWerDrin)}, []fdWahl{}, []fdWahl{}
	for _, ct := range g.Mitglieder {
		leute.Zeilen = append(leute.Zeilen, fdZeile{Titel: wer(ct), Text: oneLine(ct.Suffix), Knoepfe: []fdKnopf{
			{Wort: fmt.Sprintf(sp.T(texte.GruppeWeg), g.Name), Laeuft: sp.T(texte.KennenLaeuft), Mit: url.Values{"tun": {"entfernen"}, "gruppe": {g.Name}, "uid": {ct.UID}}}}})
		drin = append(drin, fdWahl{Wert: ct.UID, Wort: wer(ct)})
	}
	if len(leute.Zeilen) == 0 {
		leute.Zeilen = []fdZeile{{Text: sp.T(texte.GruppenVLeer)}}
	}
	for _, ct := range all {
		if ct.UID != "" && !ct.IsFirm() && !haushalt.InGruppe(ct, g.Name) {
			andere = append(andere, fdWahl{Wert: ct.UID, Wort: wer(ct)})
		}
	}
	slices.SortFunc(andere, func(a, b fdWahl) int { return cmp.Compare(strings.ToLower(a.Wort), strings.ToLower(b.Wort)) })
	tun := func(wort texte.ID, was string, fs ...fdFeld) fdZeile {
		return fdZeile{Titel: sp.T(wort), Knoepfe: []fdKnopf{saKnopf(sp, wort, texte.KennenLaeuft, "tun", was, "gruppe", g.Name).haupt().fragt(fs...)}}
	}
	machen := fdKarte{Zeilen: []fdZeile{tun(texte.GruppenDazuTitel, "dazu", fdFeld{Name: "uid", Wort: sp.T(texte.GruppenSuche), Wahl: andere, Viele: true})}}
	if len(drin) > 0 {
		machen.Zeilen = append(machen.Zeilen, tun(texte.GruppenTeilen, "neu", fdFeld{Name: "uid", Wort: sp.T(texte.GruppenWerDrin), Wahl: drin, Viele: true},
			fdFeld{Name: "neu", Wort: sp.T(texte.GruppenNeueName), Wahl: namenWahl(gs, g.Name), Frei: true},
			fdFeld{Name: "raus", Wahl: []fdWahl{{Wert: "1", Wort: sp.T(texte.GruppenAusDieser), An: true}}, Viele: true}))
	}
	weg := tun(texte.GruppenLoeschen, "loeschen")
	weg.Knoepfe[0].Frage = fmt.Sprintf(sp.T(texte.GruppenLoeschenFrage), g.Name, personen(sp, len(g.Mitglieder)))
	weg.Knoepfe[0].Zurueck = true
	um := tun(texte.GruppenUmbenennen, "umbenennen", fdFeld{Name: "name", Wort: sp.T(texte.GruppenNeuerName), Wert: g.Name})
	um.Knoepfe[0].Zurueck = true
	machen.Zeilen = append(machen.Zeilen, um, weg)
	return fdAntwort{Titel: g.Name, Karten: []fdKarte{leute, machen}}
}

// --- Wem gehört dieser Scan? ---

func saScansTun(r *http.Request, cfg StartConfig, _ string) (string, string) {
	id, _ := strconv.Atoi(r.PostForm.Get("id"))
	if cfg.Zuordnen.Antworte(id, r.PostForm.Get("zeichen"), r.PostForm.Get("an"), r.Header.Get("Remote-User")) != nil {
		return "", "Das ging nicht: die Liste hat sich inzwischen geändert. Bitte noch einmal wählen."
	}
	return "Gemerkt. Dokumente gibt es beim nächsten Durchgang weiter, spätestens in einer Stunde.", ""
}

func saScans(_ *http.Request, cfg StartConfig, _ string) fdAntwort {
	offen, personen := cfg.Zuordnen.Stand()
	if len(offen) == 0 {
		return saSagt("Wem gehört dieser Scan?", "Gerade wartet nichts.")
	}
	alle := append(slices.Clone(personen), Person{"haushalt", "Haushalt (die ganze Familie)"})
	liste := fdKarte{}
	for _, s := range offen {
		z := fdZeile{Titel: "Von " + cmp.Or(s.Absender, "unbekanntem Absender"), Text: s.Datum + " · " + texte.Anzahl(s.Seiten, "Seite", "Seiten") + " · eingegangen " + s.Seit}
		for _, p := range alle {
			if p.Login == s.An {
				z.Text += "\nGeht an: " + p.Name
			}
			z.Knoepfe = append(z.Knoepfe, fdKnopf{Wort: p.Name, Laeuft: "Merkt …", Mit: url.Values{"id": {strconv.Itoa(s.ID)}, "zeichen": {s.Zeichen}, "an": {p.Login}}})
		}
		liste.Zeilen = append(liste.Zeilen, z)
	}
	return fdAntwort{Titel: "Wem gehört dieser Scan?", Karten: []fdKarte{
		{Zeilen: []fdZeile{{Text: "Dokumente konnte nicht erkennen, für wen diese Dokumente sind. Bis du antwortest, sieht sie niemand in der Familie."}}}, liste}}
}

// --- Dieselbe Person?, Ist das …?, Wer ist das? ---

func saGesichterTun(r *http.Request, cfg StartConfig, _ string) (string, string) {
	if f := r.PostForm; f.Get("wer") == "" && !slices.Contains([]string{"ja", "nein", map[bool]string{true: "keinfoto", false: "spaeter"}[f.Get("kontakt") != ""]}, f.Get("antwort")) {
		return "", "Das geht hier nicht."
	}
	said, problem, _ := immichAntwort(nil, r, cfg) // the owner's (da), and an answer there is: nothing written to w
	return said, problem
}

func saGesicht(s gesichter.Seite) string {
	t := []string{cmp.Or(s.Name, texte.T(texte.DieselbeOhneName))}
	if s.Fotos >= 0 {
		t[0] += " · " + texte.Anzahl(s.Fotos, "Foto", "Fotos")
	}
	jahre := ""
	if s.Von > 0 {
		jahre = strconv.Itoa(s.Von)
		if s.Bis > s.Von {
			jahre += "–" + strconv.Itoa(s.Bis)
		}
	}
	if orte := strings.Trim(strings.Join(s.Orte, ", ")+" · "+jahre, " ·"); orte != "" {
		t = append(t, fmt.Sprintf(texte.T(texte.DieselbeOrte), orte))
	}
	if len(s.Mit) > 0 {
		t = append(t, fmt.Sprintf(texte.T(texte.DieselbeMit), strings.Join(s.Mit, ", ")))
	}
	return strings.Join(t, "\n")
}

// saGesichter are the open questions about faces, those of one tap first.
func saGesichter(r *http.Request, cfg StartConfig, _ string) fdAntwort {
	sp := texte.Von(r)
	paare, fragen, wer := fdKarte{Titel: sp.T(texte.Dieselbe)}, fdKarte{Titel: sp.T(texte.IstDas)}, fdKarte{Titel: sp.T(texte.WerIstDas)}
	for _, p := range cfg.Gesichter.Paare() {
		if len(paare.Zeilen) == dieselbeJeSeite {
			break
		}
		paare.Zeilen = append(paare.Zeilen, fdZeile{Text: saGesicht(p.A) + "\n" + saGesicht(p.B), Bilder: saBilder(p.A.Bild, p.B.Bild), Knoepfe: []fdKnopf{
			saKnopf(sp, texte.DieselbeJa, texte.DieselbeJaLaeuft, "a", p.A.ID, "b", p.B.ID, "antwort", "ja").haupt(),
			saKnopf(sp, texte.DieselbeNein, texte.DieselbeNeinLaeuft, "a", p.A.ID, "b", p.B.ID, "antwort", "nein"),
			saKnopf(sp, texte.DieselbeSpaeter, texte.DieselbeSpaeterLauft, "a", p.A.ID, "b", p.B.ID, "antwort", "spaeter")}})
	}
	for _, f := range cfg.Gesichter.Fragen() {
		ja := saKnopf(sp, texte.IstDasJa, texte.DieselbeJaLaeuft, "kontakt", f.Key, "b", f.Person.ID, "antwort", "ja").haupt()
		kein := saKnopf(sp, texte.IstDasKeinFoto, texte.IstDasKeinFotoLaeuft, "kontakt", f.Key, "b", f.Person.ID, "antwort", "keinfoto")
		ja.Wort, kein.Wort = fmt.Sprintf(ja.Wort, f.Name), fmt.Sprintf(kein.Wort, f.Name)
		fragen.Zeilen = append(fragen.Zeilen, fdZeile{Titel: fmt.Sprintf(sp.T(texte.IstDasFrage), f.Name), Text: saGesicht(f.Person), Bilder: saBilder(f.Bild, f.Person.Bild),
			Knoepfe: []fdKnopf{ja, saKnopf(sp, texte.DieselbeNein, texte.DieselbeNeinLaeuft, "kontakt", f.Key, "b", f.Person.ID, "antwort", "nein"), kein}})
	}
	var namen []fdWahl
	for _, s := range cfg.Gesichter.Wer() {
		if namen == nil {
			namen = saNamen(r, cfg)
		}
		z := fdZeile{Text: saGesicht(s), Bilder: saBilder(append([][]byte{s.Bild}, ausschnitte(s)...)...)}
		if s.Vorschlag != "" {
			ja := saKnopf(sp, texte.WerVorschlagJa, texte.WerSpeichernLaeuft, "wer", s.ID, "name", s.Vorschlag, "antwort", "ja").haupt()
			ja.Wort = fmt.Sprintf(ja.Wort, s.Vorschlag)
			z.Text += "\n" + fmt.Sprintf(sp.T(texte.WerVorschlag), s.Vorschlag)
			z.Knoepfe = append(z.Knoepfe, ja)
		}
		nennen := saKnopf(sp, texte.WerIstDas, texte.WerSpeichernLaeuft, "wer", s.ID, "antwort", "ja").fragt(fdFeld{Name: "name", Wort: sp.T(texte.WerName), Wahl: namen, Frei: true})
		nennen.Wort, nennen.Haupt = "Namen eintragen", s.Vorschlag == ""
		kein := saKnopf(sp, texte.WerKeinMensch, texte.WerKeinMenschLauft, "wer", s.ID, "antwort", "kein")
		kein.Rueck = url.Values{"wer": {s.ID}, "antwort": {"zurueck"}}
		z.Knoepfe = append(z.Knoepfe, nennen, saKnopf(sp, texte.WerUnbekannt, texte.WerUnbekanntLauft, "wer", s.ID, "antwort", "nein"), kein)
		wer.Zeilen = append(wer.Zeilen, z)
	}
	out := fdAntwort{Titel: "Gesichter"}
	for _, k := range []struct {
		fdKarte
		wozu texte.ID
	}{{paare, texte.DieselbeHinweis}, {fragen, texte.IstDasHinweis}, {wer, texte.WerHinweis}} {
		if len(k.Zeilen) > 0 {
			out.Karten = append(out.Karten, fdKarte{Titel: k.Titel, Zeilen: append([]fdZeile{{Text: sp.T(k.wozu)}}, k.Zeilen...)})
		}
	}
	if len(out.Karten) == 0 {
		return saSagt(out.Titel, sp.T(texte.DieselbeLeer))
	}
	return out
}

func saBilder(bs ...[]byte) (out [][]byte) {
	for _, b := range bs {
		if gesichter.Gesehen(b) {
			out = append(out, b)
		}
	}
	return out
}

func ausschnitte(s gesichter.Seite) (out [][]byte) {
	for _, a := range s.Weitere {
		out = append(out, a.JPEG)
	}
	return out
}

// saNamen are the people a face may be: the household's and one's own, firms aside.
func saNamen(r *http.Request, cfg StartConfig) []fdWahl {
	out := []fdWahl{}
	for _, n := range werLeute(r, cfg) {
		out = append(out, fdWahl{Wert: n, Wort: n})
	}
	return out
}

// --- Fürs Telefonbuch ---

func saVorschlaege(r *http.Request, cfg StartConfig, art string) (vs []plugin.Vorschlag, err error) {
	fetch(r, func(ctx context.Context) { vs, err = cfg.Plugins.Vorschlaege(ctx, r.Header.Get("Remote-User"), art) })
	return vs, err
}

// saArchivZu is the archive that did not answer: closed, with the way to open it, or silent; nil it did.
func saArchivZu(r *http.Request, cfg StartConfig, err error) []fdZeile {
	switch {
	case err == nil:
		return nil
	case istZu(err):
		return []fdZeile{{Titel: "Dein Archiv ist zu", Text: "Öffne es, dann siehst du hier, was es vorschlägt.", Knoepfe: []fdKnopf{{Wort: "Archiv öffnen", Haupt: true, Link: cfg.ArchivURL + "/tresor"}}}}
	}
	protokoll.Printf("homes: archive live for %s: %v", r.Header.Get("Remote-User"), err)
	return []fdZeile{{Text: "Dein Archiv antwortet nicht. Versuch es gleich noch einmal."}}
}

func saTelefonbuchTun(r *http.Request, cfg StartConfig, _ string) (string, string) {
	vs, err := saVorschlaege(r, cfg, "telefonbuch")
	return telWorte(telNehmen(r, cfg, vs, err))
}

func saTelefonbuch(r *http.Request, cfg StartConfig, _ string) fdAntwort {
	const titel = "Fürs Telefonbuch"
	vs, err := saVorschlaege(r, cfg, "telefonbuch")
	if zu := saArchivZu(r, cfg, err); zu != nil {
		return fdAntwort{Titel: titel, Karten: []fdKarte{{Zeilen: zu}}}
	}
	if len(vs) == 0 {
		return saSagt(titel, "Gerade schlägt dein Archiv nichts fürs Telefonbuch vor.")
	}
	liste, ids := fdKarte{}, []string{}
	for _, v := range vs {
		liste.Zeilen = append(liste.Zeilen, fdZeile{Titel: telSatz(v), Text: archivQuelle[v.Quelle], Knoepfe: []fdKnopf{
			{Wort: "Übernehmen", Haupt: true, Laeuft: "Überträgt …", Mit: url.Values{"tu": {"nehmen"}, "id": {v.ID}}},
			{Wort: "Nicht vorschlagen", Laeuft: "Merkt es …", Mit: url.Values{"tu": {"nein"}, "id": {v.ID}}}}})
		ids = append(ids, v.ID)
	}
	oben := fdKarte{Zeilen: []fdZeile{{Text: "Aus deinem Archiv, nur für dich, solange es offen ist. Was du übernimmst, kommt auf dein Handy."}}}
	if len(ids) > 1 {
		oben.Zeilen = append(oben.Zeilen, fdZeile{Titel: "Alle übernehmen", Knoepfe: []fdKnopf{{Wort: "Alle übernehmen", Haupt: true, Laeuft: "Überträgt …", Mit: url.Values{"tu": {"nehmen"}, "id": ids}}}})
	}
	return fdAntwort{Titel: titel, Karten: []fdKarte{oben, liste}}
}
