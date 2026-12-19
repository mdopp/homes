package erkennen

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/judge/proxyfake"
)

// Inkling's and Qwen's answers for the kitchen on the box (2026-12-19), as they named things.
var (
	kuecheInkling = []string{"Küchenzeile/Arbeitsfläche", "Spüle", "Armatur", "Unterschränke/Schubladen", "Oberschränke", "Glasfront-Schrank", "Offene Regale",
		"Kochfeld", "Mikrowelle", "Einbau-Backofen/Mikrowelle", "Hochschränke", "Messerleiste", "Schreibtisch/Arbeitstisch", "Stuhl mit blauer Jacke", "grüner Stuhl",
		"Pinnwand", "Pendelleuchten", "Heizkörper", "Fenster", "Tür"}
	kuecheQwen = []string{"Küchenzeile (unterschränke + arbeitsplatte)", "Küchenschränke (oben)", "Backofen", "Mikrowelle", "Spüle", "Arbeitsplatte", "Schreibtisch",
		"Stuhl (blau)", "Stuhl (grün)", "Hängeleuchten (2 stück)", "Radiator", "Küchenmesserhalter", "Pinnwand", "Regal (offen, oben rechts)"}
)

// kuecheListe is the kitchen as the owner expects it (2026-12-19): one thing each, the other names beside it.
var kuecheListe = []string{
	"Küchenzeile/Arbeitsfläche sicher (Inkling+Qwen) auch Küchenzeile (unterschränke + arbeitsplatte)+Arbeitsplatte", "Spüle sicher (Inkling+Qwen)",
	"Armatur vermutet (Inkling)", "Unterschränke/Schubladen vermutet (Inkling)", "Oberschränke sicher (Inkling+Qwen) auch Küchenschränke (oben)",
	"Glasfront-Schrank vermutet (Inkling)", "Offene Regale sicher (Inkling+Qwen) auch Regal (offen, oben rechts)", "Kochfeld vermutet (Inkling)",
	"Mikrowelle sicher (Inkling+Qwen)", "Backofen sicher (Inkling+Qwen) auch Einbau-Backofen/Mikrowelle", "Hochschränke vermutet (Inkling)",
	"Messerleiste sicher (Inkling+Qwen) auch Küchenmesserhalter", "Schreibtisch sicher (Inkling+Qwen) auch Schreibtisch/Arbeitstisch",
	"Stuhl mit blauer Jacke sicher (Inkling+Qwen) auch Stuhl (blau)", "grüner Stuhl sicher (Inkling+Qwen) auch Stuhl (grün)", "Pinnwand sicher (Inkling+Qwen)",
	"Pendelleuchten sicher (Inkling+Qwen) auch Hängeleuchten (2 stück)", "Heizkörper sicher (Inkling+Qwen) auch Radiator", "Fenster vermutet (Inkling)", "Tür vermutet (Inkling)",
}

// mit is list with the lines of ersetzt (by their first word) in their place.
func mit(list []string, ersetzt ...string) string {
	out := slices.Clone(list)
	for _, e := range ersetzt {
		for i, z := range out {
			if strings.Fields(z)[0] == strings.Fields(e)[0] {
				out[i] = e
			}
		}
	}
	return strings.Join(out, ", ")
}

// Die Küche der Box, wie die beiden Modelle sie nannten: Stufe 1 allein (Klammern, „/“ und „+“,
// Synonyme, Farben, Mehrzahl) macht daraus genau die erwarteten Dinge, keins doppelt; was beide
// nannten, ist sicher, und die anderen Namen stehen daneben.
func TestKuecheStufe1(t *testing.T) {
	l := Liste([]Antwort{antwort(inkling, kuecheInkling...), antwort(haushalt, kuecheQwen...)})
	if got, want := zeilen(l), strings.Join(kuecheListe, ", "); got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
	for _, e := range l {
		if want := map[bool]int{true: 1}[len(e.Von) == 2]; e.Stufe != want {
			t.Errorf("%s: Stufe %d, want %d", e.Name, e.Stufe, want)
		}
	}
}

// kuecheZwei is the kitchen with two things Qwen names so that no rule of stage 1 can tell (a
// Wasserhahn is the Armatur, a Herd the Kochfeld): what is left, each model's apart.
var kuecheZwei = append(slices.Clone(kuecheQwen), "Wasserhahn", "Herd")

// kuecheReste are the lists stage 2 is given for kuecheZwei.
const kuecheReste = "Liste A:\n[1] Armatur\n[2] Unterschränke/Schubladen\n[3] Glasfront-Schrank\n[4] Kochfeld\n[5] Hochschränke\n[6] Fenster\n[7] Tür\n\n" +
	"Liste B:\n[1] Wasserhahn\n[2] Herd\n\n"

// richtig is the household model's right answer for kuecheReste.
const richtig = `{"gruppen":[{"name":"Armatur","aus":[1],"von":[1]},{"name":"Unterschränke/Schubladen","aus":[2],"von":[]},{"name":"Glasfront-Schrank","aus":[3],"von":[]},` +
	`{"name":"Kochfeld","aus":[4],"von":[2]},{"name":"Hochschränke","aus":[5],"von":[]},{"name":"Fenster","aus":[6],"von":[]},{"name":"Tür","aus":[7],"von":[]}]}`

// jsonDinge is a model's JSON answer naming namen.
func jsonDinge(namen []string) string {
	var ds []map[string]string
	for _, n := range namen {
		ds = append(ds, map[string]string{"name": n})
	}
	b, _ := json.Marshal(map[string]any{"dinge": ds})
	return string(b)
}

// kuecheLauf runs the kitchen with kuecheZwei, the household model answering stage 2 with zwei.
func kuecheLauf(t *testing.T, zwei proxyfake.Antwort) ([]Antwort, *proxyfake.Server) {
	t.Helper()
	p, f := probe(t)
	f.ProModell = map[string]proxyfake.Antwort{inkling: {Content: jsonDinge(kuecheInkling)}, haushalt: {Content: jsonDinge(kuecheZwei)}}
	f.Antwortet = func(m string, body []byte) (proxyfake.Antwort, bool) {
		return zwei, m == haushalt && bytes.Contains(body, []byte("Liste A:"))
	}
	return fertig(t, p, "kueche"), f
}

// Stufe 2: was Stufe 1 übrig lässt, legt das Haushaltsmodell zusammen — es bekommt nur die Dinge,
// die ein Modell allein nannte, je Modell eine Liste, ohne Fotos, als Haushaltsmodell (ohne Lease);
// seine Gruppen machen Armatur und Wasserhahn, Kochfeld und Herd zu je einem sicheren Ding, der Rest
// bleibt wie in Stufe 1.
func TestKuecheStufe2(t *testing.T) {
	stufe1 := Liste([]Antwort{antwort(inkling, kuecheInkling...), antwort(haushalt, kuecheZwei...)})
	if got, want := zeilen(stufe1), strings.Join(kuecheListe, ", ")+", Wasserhahn vermutet (Qwen), Herd vermutet (Qwen)"; got != want {
		t.Errorf("stage 1:\n got %s\nwant %s", got, want)
	}
	as, f := kuecheLauf(t, proxyfake.Antwort{Content: richtig})
	if len(as) != 3 || as[2].Modell != Zusammen || as[2].Name != "Qwen 3.6" || len(as[2].Gruppen) != 2 ||
		strings.Join(as[2].Gruppen[1].Namen, "+") != "Kochfeld+Herd" || as[2].Gruppen[1].Name != "Kochfeld" {
		t.Fatalf("answers: %+v", as)
	}
	want := mit(kuecheListe, "Armatur sicher (Inkling 2 Mini+Qwen 3.6) auch Wasserhahn", "Kochfeld sicher (Inkling 2 Mini+Qwen 3.6) auch Herd")
	want = strings.NewReplacer("(Inkling+Qwen)", "(Inkling 2 Mini+Qwen 3.6)", "(Inkling)", "(Inkling 2 Mini)").Replace(want)
	l := Liste(as)
	if got := zeilen(l); got != want {
		t.Errorf("stage 2:\n got %s\nwant %s", got, want)
	}
	if l[2].Stufe != 2 || l[7].Stufe != 2 || l[0].Stufe != 1 || l[3].Stufe != 0 {
		t.Errorf("stages: %+v %+v %+v %+v", l[2], l[7], l[0], l[3])
	}
	chats := f.Chats()
	var frage struct {
		Model          string
		Messages       []struct{ Role, Content string }
		ResponseFormat struct{ Type string } `json:"response_format"`
	}
	if err := json.Unmarshal(chats[len(chats)-1].Body, &frage); err != nil || len(chats) != 3 || frage.Model != haushalt || frage.ResponseFormat.Type != "json_schema" ||
		len(frage.Messages) != 2 || frage.Messages[0].Content != ordnenSystem || !strings.HasPrefix(frage.Messages[1].Content, kuecheReste) {
		t.Errorf("stage 2's question (%d chats): %s", len(chats), chats[len(chats)-1].Body)
	}
	if got := leases(f); len(got) != 2 || got[1] != "DELETE  homes" {
		t.Errorf("lease: %q: stage 2 takes none", got)
	}
}

// Eine Antwort des Haushaltsmodells, die nicht hält, wird nicht benutzt: Stufe 1 bleibt.
func TestOrdnenFaelltZurueck(t *testing.T) {
	a, b := []string{"Armatur", "Kochfeld", "Tür"}, []string{"Wasserhahn", "Herd"}
	gut := `{"gruppen":[{"name":"Armatur","aus":[1],"von":[1]},{"name":"Kochfeld","aus":[2],"von":[2]},{"name":"Tür","aus":[3],"von":[]}]}`
	if gs, grund := pruefen(gut, a, b); grund != "" || len(gs) != 2 || gs[0].Name != "Armatur" || strings.Join(gs[1].Namen, "+") != "Kochfeld+Herd" {
		t.Errorf("right answer: %+v %q", gs, grund)
	}
	if gs, grund := pruefen(strings.Replace(gut, `"Kochfeld"`, `"Kochfeld mit Herd"`, 1), a, b); grund != "" || gs[1].Name != "Kochfeld mit Herd" {
		t.Errorf("a plain merge of the names: %+v %q", gs, grund)
	}
	for name, roh := range map[string]string{
		"no JSON":            "Armatur und Wasserhahn sind dasselbe.",
		"a thing missing":    `{"gruppen":[{"name":"Armatur","aus":[1],"von":[1]},{"name":"Kochfeld","aus":[2],"von":[2]}]}`,
		"one twice":          strings.Replace(gut, `"aus":[3],"von":[]`, `"aus":[3],"von":[1]`, 1),
		"a number not there": strings.Replace(gut, `"aus":[3]`, `"aus":[4]`, 1),
		"zero":               strings.Replace(gut, `"aus":[3]`, `"aus":[0]`, 1),
		"two of one list":    `{"gruppen":[{"name":"Armatur","aus":[1,3],"von":[1]},{"name":"Kochfeld","aus":[2],"von":[2]}]}`,
		"a name invented":    strings.Replace(gut, `"Kochfeld"`, `"Kochstelle"`, 1),
		"an empty name":      strings.Replace(gut, `"Tür"`, `" "`, 1),
		"an empty group":     strings.Replace(gut, `]}`, `,{"name":"Tür","aus":[],"von":[]}]}`, 1),
	} {
		if gs, grund := pruefen(roh, a, b); grund == "" || gs != nil {
			t.Errorf("%s: %+v", name, gs)
		}
	}
	as, _ := kuecheLauf(t, proxyfake.Antwort{Content: strings.Replace(richtig, `"Kochfeld"`, `"Kochstelle"`, 1)})
	if len(as) != 2 || !strings.Contains(zeilen(Liste(as)), "Herd vermutet") {
		t.Errorf("a name invented: %+v", as)
	}
	p, f := probe(t)
	p.Zeit = 100 * time.Millisecond
	f.ProModell = map[string]proxyfake.Antwort{haushalt: {Content: richtig, Hang: time.Second}}
	alle := []Antwort{antwort(inkling, kuecheInkling...), antwort(haushalt, kuecheZwei...)}
	if _, ok := p.ordnen("kueche", "Qwen 3.6", alle); ok {
		t.Error("out of time: used")
	}
	f.Lease = proxyfake.Lease{State: "ready", Model: "full", Alias: "qwen3.8-27b", Holder: "werkstatt"}
	n := len(f.Chats())
	if _, ok := p.ordnen("kueche", "Qwen 3.6", alle); ok || len(f.Chats()) != n {
		t.Error("another model in place: asked")
	}
	if _, ok := p.ordnen("kueche", "Qwen 3.6", []Antwort{antwort(inkling, kuecheInkling...), antwort(haushalt, kuecheQwen...)}); ok || len(f.Chats()) != n {
		t.Error("only one model has things left: asked")
	}
}

// Das Wort des Besitzers bleibt am Ding, dessen Namen es trägt, auch wenn Stufe 2 Dinge zusammenlegt
// oder Stufe 1 ein Ding umbenennt: ein „stimmt“ auf dem Herd steht am Kochfeld, die Verbindung des
// Wasserhahns an der Armatur, ein „stimmt nicht“ auf dem neuen Namen hält über den nächsten Lauf.
func TestUrteileUeberStufen(t *testing.T) {
	hand := Antwort{Modell: Hand, Dinge: []Ding{{Name: "Herd", Urteil: "ja"}, {Name: "Wasserhahn", Geraet: "switch.wasser"}, {Name: "Tür", Urteil: "nein"},
		{Name: "Backofen", Urteil: "nein"}, {Name: "Hängeleuchten (2 stück)", Geraet: "light.ess"}, {Name: "Stuhl (blau)", Urteil: "ja"}}}
	z := Antwort{Modell: Zusammen, Gruppen: []Gruppe{{Name: "Armatur", Namen: []string{"Armatur", "Wasserhahn"}}, {Name: "Kochfeld", Namen: []string{"Kochfeld", "Herd"}}}}
	modelle := []Antwort{antwort(inkling, kuecheInkling...), antwort(haushalt, kuecheZwei...)}
	nach := map[string]Eintrag{}
	l := Liste(append(slices.Clone(modelle), z, hand))
	for _, e := range l {
		nach[e.Name] = e
	}
	if len(l) != len(kuecheListe) || nach["Kochfeld"].Urteil != "ja" || nach["Armatur"].Geraet != "switch.wasser" || nach["Tür"].Urteil != "nein" ||
		nach["Backofen"].Urteil != "nein" || nach["Pendelleuchten"].Geraet != "light.ess" || nach["Stuhl mit blauer Jacke"].Urteil != "ja" || nach["grüner Stuhl"].Urteil != "" {
		t.Errorf("after stage 2: %s %+v", zeilen(l), nach)
	}
	l = Liste(append(slices.Clone(modelle), hand)) // stage 2 not used this time: each word on the name it was given
	for _, e := range l {
		nach[e.Name] = e
	}
	if len(l) != len(kuecheListe)+2 || nach["Herd"].Urteil != "ja" || nach["Wasserhahn"].Geraet != "switch.wasser" || nach["Kochfeld"].Urteil != "" {
		t.Errorf("stage 1 only: %s", zeilen(l))
	}
	p, _ := probe(t)
	if err := p.aendern(func(all map[string][]Antwort) error { all["kueche"] = append(slices.Clone(modelle), z); return nil }); err != nil {
		t.Fatal(err)
	}
	for _, u := range [][2]string{{"Kochfeld", "nein"}, {"Herd", "ja"}} { // the owner's word on stage 2's name, then on a name it merged
		if err := p.Urteilen("kueche", u[0], u[1]); err != nil {
			t.Fatal(err)
		}
	}
	all, _ := p.Alle()
	for _, e := range Liste(all["kueche"]) {
		if e.Name == "Kochfeld" && e.Urteil != "ja" || e.Name == "Herd" {
			t.Errorf("the owner's last word: %+v", e)
		}
	}
}
