package napi

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/protokoll"
)

// The Skills area of the app's Aufträge screen (laib ADR 0039 §6, the
// owner's sketch of 2026-12-06), admins only, app only like the Aufträge
// (laib ADR 0038 §4): Laib's skills read through the homes hand (one MCP
// call, `laib skill list`), said in the family's words. Homes never edits a
// skill and decides nothing: Bearbeiten, Ausprobieren and Neuer Skill each
// lay a card on the Auftragsbrett (as the Aufträge' own field does, through
// the board's door), and a change reaches the box as a proposal the owner
// approves in Laib's Inbox.

// skillAntwort is one skill in the app's words (homes-android
// auftraege/SkillsClient.kt).
type skillAntwort struct {
	Name         string   `json:"name"`
	Titel        string   `json:"titel"`
	Beschreibung string   `json:"beschreibung"`
	Art          string   `json:"art"`    // pflicht | grundsatz | wissen
	Quelle       string   `json:"quelle"` // laib | box
	Hand         string   `json:"hand"`
	Ausloeser    string   `json:"ausloeser"` // when it runs, German, lower case
	Kopf         string   `json:"kopf"`      // „Pflicht · samstags 10:00 · Hand: ops“
	Werkzeuge    []string `json:"werkzeuge"`
	Text         string   `json:"text"`   // Markdown
	Status       string   `json:"status"` // aktiv | ruht | verweigert
	Zuletzt      string   `json:"zuletzt"`
	Naechstes    string   `json:"naechstes"`
}

const (
	saysKeinLaibSkills = "Die Skills liest Homes bei Laib, und Laib ist für Homes nicht eingerichtet."
	saysLaibOhneSkills = "Laib zeigt Homes die Skills noch nicht: das kommt mit einem der nächsten Updates von Laib."
	saysLaibLangsam    = "Laib hat nicht rechtzeitig geantwortet. Versuch es gleich noch einmal."
	saysLaibWeg        = "Laib antwortet gerade nicht. Versuch es gleich noch einmal."
	saysSkillWeg       = "Diesen Skill gibt es nicht (mehr). Lade die Liste neu."
	saysProbeWeg       = "Diese Probe gibt es auf dem Brett nicht. Öffne sie neu."
	// fuehreMich is the Werkstatt's guide skill that leads the owner one question at a time (laib#1425).
	fuehreMich = "fuehre-mich"
	skillLane  = "qwen" // the box's lane first, as the Aufträge' own field (ADR 0038 §3)
)

// skillWait is how long a skill route may wait for Laib.
var skillWait = 20 * time.Second

var skillName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func (a *auftraege) skillRoutes(gs gruppen) {
	gs.add("auftraege", "GET /napi/skills", a.nur(a.skillListe))
	gs.add("auftraege", "POST /napi/skills/neu", a.nur(brettZeit(a.skillNeu)))
	gs.add("auftraege", "POST /napi/skills/{name}/bearbeiten", a.nur(brettZeit(a.skillBearbeiten)))
	gs.add("auftraege", "POST /napi/skills/{name}/ausprobieren", a.nur(brettZeit(a.skillProbe)))
}

// skills is Laib's list, or false after the answer in words.
func (a *auftraege) skills(w http.ResponseWriter, r *http.Request) ([]laib.Skill, bool) {
	if a.laib == nil {
		sagFehler(w, http.StatusServiceUnavailable, saysKeinLaibSkills)
		return nil, false
	}
	if list, ok := a.vorrat.liste(a.skillsHolen); ok {
		return list, true
	}
	ctx, cancel := context.WithTimeout(r.Context(), skillWait)
	defer cancel()
	list, err := a.skillsHolen(ctx)
	switch {
	case err == nil:
		a.vorrat.merken(list)
		return list, true
	case errors.Is(err, laib.ErrNoTool):
		sagFehler(w, http.StatusServiceUnavailable, saysLaibOhneSkills)
	case errors.Is(err, context.DeadlineExceeded):
		sagFehler(w, http.StatusGatewayTimeout, saysLaibLangsam)
	default:
		sagFehler(w, http.StatusBadGateway, saysLaibWeg)
	}
	protokoll.Printf("homes: skills: %v", err)
	return nil, false
}

// skillsHolen is Laib's list and the Werkstatt's knowledge, which is the text
// of the standing card „Wissen“ (laib#1462: Laib does not pass it on). A board
// that does not answer leaves the knowledge out, never the skills.
func (a *auftraege) skillsHolen(ctx context.Context) ([]laib.Skill, error) {
	list, err := a.laib.Skills(ctx)
	if err != nil {
		return nil, err
	}
	list = slices.DeleteFunc(list, func(s laib.Skill) bool { return s.Kind == "wissen" })
	text, err := a.brett.Wissen(ctx)
	if err != nil {
		protokoll.Printf("homes: skills: the knowledge: %v", err)
	}
	if text != "" {
		list = append(list, laib.Skill{Name: "wissen", Kind: "wissen", Source: "box", Status: "read", Body: text,
			Description: "Was die Werkstatt über den Besitzer und diese Box gelernt hat; geändert nur mit seinem Ja auf der Karte „Wissen“."})
	}
	return list, nil
}

// GET /napi/skills: {"skills": […]}, Pflichten first, then Grundsätze and Wissen, each by title.
func (a *auftraege) skillListe(w http.ResponseWriter, r *http.Request) {
	list, ok := a.skills(w, r)
	if !ok {
		return
	}
	out := make([]skillAntwort, 0, len(list))
	for _, s := range list {
		if skillName.MatchString(s.Name) {
			out = append(out, skillFuer(s, a.jetzt(), a.ort()))
		}
	}
	rang := map[string]int{"pflicht": 0, "grundsatz": 1, "wissen": 2}
	slices.SortStableFunc(out, func(x, y skillAntwort) int {
		return cmp.Or(cmp.Compare(rang[x.Art], rang[y.Art]), strings.Compare(strings.ToLower(x.Titel), strings.ToLower(y.Titel)))
	})
	sag(w, map[string]any{"skills": out})
}

// skill is the one named in the path among Laib's, and the list; false has answered.
func (a *auftraege) skill(w http.ResponseWriter, r *http.Request) (laib.Skill, []laib.Skill, bool) {
	name := r.PathValue("name")
	if !skillName.MatchString(name) {
		sagFehler(w, http.StatusNotFound, saysSkillWeg)
		return laib.Skill{}, nil, false
	}
	list, ok := a.skills(w, r)
	if !ok {
		return laib.Skill{}, nil, false
	}
	i := slices.IndexFunc(list, func(s laib.Skill) bool { return s.Name == name })
	if i < 0 { // a skill newer than the kept list: Laib's own answer once more
		if frisch, err := a.skillsHolen(r.Context()); err == nil {
			a.vorrat.merken(frisch)
			list, i = frisch, slices.IndexFunc(frisch, func(s laib.Skill) bool { return s.Name == name })
		}
	}
	if i < 0 {
		sagFehler(w, http.StatusNotFound, saysSkillWeg)
		return laib.Skill{}, nil, false
	}
	return list[i], list, true
}

// POST /napi/skills/{name}/bearbeiten {probe?}: a card „Skill bearbeiten: X“
// whose worker leads the owner through the change and ends with one
// proposal; from a trial, the probe card is named on it. {"id"}.
func (a *auftraege) skillBearbeiten(w http.ResponseWriter, r *http.Request) {
	var body struct{ Probe string }
	if err := json.NewDecoder(io.LimitReader(r.Body, auftragFeldGrenze)).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		sagFehler(w, http.StatusBadRequest, saysBrettNein)
		return
	}
	if body.Probe != "" && !brett.GueltigeID(body.Probe) {
		sagFehler(w, http.StatusNotFound, saysProbeWeg)
		return
	}
	s, list, ok := a.skill(w, r)
	if !ok {
		return
	}
	sk := skillFuer(s, a.jetzt(), a.ort())
	wunsch, probeText := "Ich möchte den Skill „"+sk.Titel+"“ ändern.", ""
	if body.Probe != "" {
		p, err := a.brett.Task(r.Context(), body.Probe)
		if err != nil {
			gescheitert(w, "skill probe lesen", err)
			return
		}
		wunsch, probeText = "Ich möchte in den Skill „"+sk.Titel+"“ übernehmen, was die Probe gezeigt hat.", probeErgebnis(p)
	}
	id, err := a.brett.Neu(r.Context(), "Skill bearbeiten: "+sk.Titel, brett.SkillKarte(wunsch, sk.Name, false, bearbeitenAuftrag(sk, body.Probe, probeText, list)), skillLane, false)
	if err != nil {
		gescheitert(w, "skill bearbeiten", err)
		return
	}
	sag(w, map[string]string{"id": id})
}

// POST /napi/skills/{name}/ausprobieren: a card „Probe: X“ with the skill
// loaded, marked a trial (laib ADR 0039 §6: its proposals change nothing). {"id"}.
func (a *auftraege) skillProbe(w http.ResponseWriter, r *http.Request) {
	s, _, ok := a.skill(w, r)
	if !ok {
		return
	}
	sk := skillFuer(s, a.jetzt(), a.ort())
	wunsch := "Spiel den Skill „" + sk.Titel + "“ an einem Beispiel durch."
	id, _, err := a.brett.Probe(r.Context(), "Probe: "+sk.Titel, brett.SkillKarte(wunsch, sk.Name, true, probeAuftrag(sk)), skillLane)
	if err != nil {
		gescheitert(w, "skill probe", err)
		return
	}
	sag(w, map[string]string{"id": id})
}

// POST /napi/skills/neu: a card „Neuer Skill“ whose worker asks the owner,
// one question at a time, and ends with one proposal: the folder and its
// hand. {"id"}.
func (a *auftraege) skillNeu(w http.ResponseWriter, r *http.Request) {
	list, ok := a.skills(w, r)
	if !ok {
		return
	}
	id, err := a.brett.Neu(r.Context(), "Neuer Skill", brett.SkillKarte("Ich möchte einen neuen Skill anlegen.", "", false, neuAuftrag(list)), skillLane, false)
	if err != nil {
		gescheitert(w, "skill neu", err)
		return
	}
	sag(w, map[string]string{"id": id})
}

func (a *auftraege) jetzt() time.Time {
	if a.now != nil {
		return a.now()
	}
	return time.Now()
}

func (a *auftraege) ort() *time.Location { return cmp.Or(a.loc, time.Local) }

// maxProbeText is how much of a trial's answers an edit card carries.
const maxProbeText = 6000

// probeErgebnis is what the trial's worker wrote, its last lines first kept.
func probeErgebnis(s brett.Show) string {
	var zeilen []string
	for _, e := range s.Karte().Verlauf {
		if e.Von == "arbeiter" && strings.TrimSpace(e.Text) != "" {
			zeilen = append(zeilen, strings.TrimSpace(e.Text))
		}
	}
	text := strings.Join(zeilen, "\n\n")
	if r := []rune(text); len(r) > maxProbeText {
		text = "… " + string(r[len(r)-maxProbeText:])
	}
	return text
}
