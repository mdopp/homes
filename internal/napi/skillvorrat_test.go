package napi

import (
	"log"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// zeit is how long one request took, and its answer.
func zeit(t *testing.T, h http.Handler, path string) (time.Duration, int, string) {
	t.Helper()
	start := time.Now()
	code, body := raw(t, h, "GET", path, "devM", "")
	return time.Since(start), code, body
}

// The owner, 2026-12-07: „In der App auf Skills klicken dauert fast 10
// Sekunden“. With Laib slow (here 400 ms), only the very first request
// waits for it; the next answers from the kept list in under 100 ms.
func TestSkillsAnswerFromTheKeptList(t *testing.T) {
	_, lf, h := skillHaus(t, skillsHeute, nil)
	lf.Warte = 400 * time.Millisecond
	if d, code, _ := zeit(t, h, "/napi/skills"); code != 200 || d < lf.Warte {
		t.Fatalf("first: %d in %v; the check could not tell a kept list from Laib's", code, d)
	}
	if d, code, body := zeit(t, h, "/napi/skills"); code != 200 || d > 100*time.Millisecond || !strings.Contains(body, `"aktualisierung"`) {
		t.Errorf("second: %d in %v (%s)", code, d, body)
	}
}

// A list no longer fresh is answered at once and fetched anew behind the
// answer: the request after that shows Laib's new list.
func TestSkillsStaleListAnswersAndRefreshes(t *testing.T) {
	alt := skillFrisch
	skillFrisch = 0
	t.Cleanup(func() { skillFrisch = alt })
	_, lf, h := skillHaus(t, skillsHeute, nil)
	if _, code, _ := zeit(t, h, "/napi/skills"); code != 200 {
		t.Fatal(code)
	}
	lf.Skills = skillsNeu
	lf.Warte = 300 * time.Millisecond
	d, code, body := zeit(t, h, "/napi/skills")
	if code != 200 || d > 100*time.Millisecond || strings.Contains(body, `"giessen"`) {
		t.Errorf("stale: %d in %v, the kept list expected (%s)", code, d, body)
	}
	time.Sleep(600 * time.Millisecond) // the fetch behind it
	if _, _, body := zeit(t, h, "/napi/skills"); !strings.Contains(body, `"giessen"`) {
		t.Errorf("after the refresh, Laib's new list expected: %s", body)
	}
}

// Opening the Aufträge fetches the skills behind the list, so the Skills
// tab answers at once even the first time.
func TestAuftraegeWarmTheSkills(t *testing.T) {
	_, lf, h := skillHaus(t, skillsHeute, nil)
	lf.Warte = 300 * time.Millisecond
	if _, code, body := zeit(t, h, "/napi/auftraege"); code != 200 {
		t.Fatalf("auftraege: %d %s", code, body)
	}
	time.Sleep(600 * time.Millisecond)
	if d, code, _ := zeit(t, h, "/napi/skills"); code != 200 || d > 100*time.Millisecond {
		t.Errorf("skills after the Aufträge: %d in %v", code, d)
	}
}

// A skill newer than the kept list is found: Laib is asked once more
// before Homes says it does not exist.
func TestSkillNewerThanTheKeptList(t *testing.T) {
	bf, lf, h := skillHaus(t, skillsHeute, nil)
	if _, code, _ := zeit(t, h, "/napi/skills"); code != 200 {
		t.Fatal(code)
	}
	lf.Skills = skillsNeu
	code, body := raw(t, h, "POST", "/napi/skills/giessen/ausprobieren", "devM", `{}`)
	if code != 200 || len(bf.Anfragen()) == 0 {
		t.Errorf("giessen after the kept list: %d %s", code, body)
	}
}

// An answer slower than napiLangsam is logged with its route and time,
// so the box shows it; a quick one and the event stream are not.
func TestSlowNapiAnswerIsLogged(t *testing.T) {
	var buf strings.Builder
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	_, lf, h := skillHaus(t, skillsHeute, nil)
	lf.Warte = napiLangsam + 50*time.Millisecond
	zeit(t, h, "/napi/skills")
	if !strings.Contains(buf.String(), "homes: napi slow: GET /napi/skills took ") {
		t.Errorf("no line for a slow answer: %q", buf.String())
	}
	buf.Reset()
	zeit(t, h, "/napi/skills") // the kept list
	langsam("GET /napi/portal/events", time.Hour)
	if strings.Contains(buf.String(), "napi slow") {
		t.Errorf("a line for a quick answer or the stream: %q", buf.String())
	}
}
