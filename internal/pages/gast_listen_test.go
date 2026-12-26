package pages

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/gast"
	"github.com/mdopp/homes/internal/jellyfin"
)

// gastListen are the guest's playlists as the app reads them: „name: songs“,
// with a + when the guest may change it.
func gastListen(g gastFrageAPI) (out []string) {
	g.t.Helper()
	_, o, rec := g.frag("GET", "/napi/hoeren/musik", "")
	ps, ok := o["playlists"].([]any)
	if !ok {
		g.t.Fatalf("the music: %d %s", rec.Code, rec.Body)
	}
	for _, p := range ps {
		m := p.(map[string]any)
		s := m["name"].(string) + ":"
		for _, l := range m["lieder"].([]any) {
			s += " " + l.(string)
		}
		if m["eigen"] == true {
			s += " +"
		}
		out = append(out, s)
	}
	return out
}

func lieder(o map[string]any) (out []string) {
	for _, l := range o["lieder"].([]any) {
		out = append(out, l.(map[string]any)["id"].(string))
	}
	return out
}

func (g gastFrageAPI) liste(will int, a map[string]any) string {
	g.t.Helper()
	raw, _ := json.Marshal(a)
	code, o, rec := g.frag("POST", "/napi/hoeren/musik/playlist", string(raw))
	if code != will {
		g.t.Fatalf("%s: %d %s, want %d", raw, code, rec.Body, will)
	}
	id, _ := o["id"].(string)
	return id
}

func dieSind(t *testing.T, was string, got []string, will ...string) {
	t.Helper()
	if !slices.Equal(got, will) {
		t.Errorf("%s: %q, want %q", was, got, will)
	}
}

// A guest makes, fills, orders, renames and deletes a playlist of their own;
// the invited one stays the inviter's, and another guest sees none of it.
func TestGastMachtEigenePlaylists(t *testing.T) {
	_, cfg, g, _ := gastAppHaus(t, alleMusik)
	id := g.liste(200, map[string]any{"was": "neu", "name": " Zum  Tanzen ", "lieder": []string{"l1"}})
	g.liste(200, map[string]any{"was": "dazu", "id": id, "lieder": []string{"l2", "l1"}})
	dieSind(t, "made", gastListen(g), "Sommerfest: l1 l2", "Zum Tanzen: l1 l2 +")
	g.liste(200, map[string]any{"was": "schieben", "id": id, "lied": "l2", "nach": 0})
	if neu := g.liste(200, map[string]any{"was": "nennen", "id": id, "name": "Später"}); neu != id {
		t.Errorf("renamed: %q", neu)
	}
	dieSind(t, "moved", gastListen(g), "Sommerfest: l1 l2", "Später: l2 l1 +")

	mia := g
	delete(gastKekse, g.token) // her phone knows nothing yet
	gastDrin(t, *cfg, g.token, "Mia")
	_, mia.wert, _ = strings.Cut(gastKekse[g.token], "=")
	dieSind(t, "another guest", gastListen(mia), "Sommerfest: l1 l2")
	mia.liste(404, map[string]any{"was": "weg", "id": id})

	g.liste(200, map[string]any{"was": "raus", "id": id, "lied": "l2"})
	dieSind(t, "one out", gastListen(g), "Sommerfest: l1 l2", "Später: l1 +")
	for name, c := range map[string]struct {
		will int
		a    map[string]any
	}{
		"a song outside":     {404, map[string]any{"was": "dazu", "id": id, "lieder": []string{"l3"}}},
		"one among good":     {404, map[string]any{"was": "neu", "name": "Neu", "lieder": []string{"l1", "l3"}}},
		"the inviter's":      {404, map[string]any{"was": "nennen", "id": "p1", "name": "Meins"}},
		"the inviter's gone": {404, map[string]any{"was": "weg", "id": "p1"}},
		"no name":            {400, map[string]any{"was": "neu", "name": "  "}},
		"a long name":        {400, map[string]any{"was": "neu", "name": strings.Repeat("a", 101)}},
		"no such change":     {400, map[string]any{"was": "alles", "id": id}},
	} {
		t.Run(name, func(t *testing.T) { g := g; g.t = t; g.liste(c.will, c.a) })
	}
	if got := g.liste(200, map[string]any{"was": "weg", "id": id}); got != "" {
		t.Errorf("deleted, and still called %q", got)
	}
	dieSind(t, "deleted", gastListen(g), "Sommerfest: l1 l2")

	_, _, nurRadio, _ := gastAppHaus(t, gast.Musik{Radio: true})
	nurRadio.liste(404, map[string]any{"was": "neu", "name": "Neu"})
	draussen := g
	draussen.ip = draussenIP
	draussen.liste(403, map[string]any{"was": "neu", "name": "Neu"})
}

func TestGastListenSindBegrenzt(t *testing.T) {
	_, _, g, _ := gastAppHaus(t, alleMusik)
	for range gast.EigeneZahl {
		g.liste(200, map[string]any{"was": "neu", "name": "Neu"})
	}
	code, o, rec := g.frag("POST", "/napi/hoeren/musik/playlist", `{"was":"neu","name":"Neu"}`)
	if code != http.StatusConflict || !strings.Contains(rec.Body.String(), "20 Playlists") {
		t.Errorf("one too many: %d %v", code, o)
	}
}

// mitSammlung lets the household have l1 to l4, of which anna's account does
// not see l4.
func mitSammlung(cfg *StartConfig) {
	cfg.GastMusik.Alles = func(_ context.Context, person string) (out []jellyfin.Stueck, _ error) {
		if person == "anna" {
			for _, id := range []string{"l1", "l2", "l3"} {
				out = append(out, jellyfin.Stueck{ID: id, Titel: "Lied " + id, AlbumID: "a" + id, Mal: 3, Zuletzt: 9, Herz: true})
			}
		}
		return out, nil
	}
}

// With the tick the guest has every song the inviter's account sees, and none
// of what is the inviter's own; without it the same house gives only the
// ticked playlist. Taken away, nothing is left at once.
func TestGastGanzeSammlung(t *testing.T) {
	_, cfg, g, _ := gastAppHaus(t, gast.Musik{Alles: true})
	mitSammlung(cfg)
	_, o, rec := g.frag("GET", "/napi/hoeren/musik", "")
	dieSind(t, "the songs", lieder(o), "l1", "l2", "l3")
	dieSind(t, "no playlist was ticked", gastListen(g))
	for _, not := range []string{`"mal"`, `"zuletzt_ms"`, `"herz":true`, `"mix"`, "Nur für mich", "Sommerfest"} {
		if strings.Contains(rec.Body.String(), not) {
			t.Errorf("a guest reads the inviter's %s", not)
		}
	}
	for weg, will := range map[string]int{"lied/l3": 200, "bild/al3": 200, "welle/l3": 200, "text/l3": 200, "lied/l4": 404, "bild/al4": 404, "bild/p2": 404} {
		if code, _, rec := g.frag("GET", "/napi/hoeren/musik/"+weg, ""); code != will {
			t.Errorf("%s: %d %s", weg, code, rec.Body)
		}
	}
	if _, o, rec := g.frag("GET", "/napi/kann", ""); !strings.Contains(rec.Body.String(), `"id":"musik"`) {
		t.Errorf("kann: %v", o)
	}
	g.liste(200, map[string]any{"was": "neu", "name": "Neu", "lieder": []string{"l3"}})
	dieSind(t, "own", gastListen(g), "Neu: l3 +")

	// the inviter's account sees l3 no longer: it is out of the guest's list too
	voll := cfg.GastMusik.Alles
	cfg.GastMusik.Alles = func(ctx context.Context, p string) ([]jellyfin.Stueck, error) {
		ls, err := voll(ctx, p)
		return ls[:2], err
	}
	cfg.GastMusik.mu.Lock()
	cfg.GastMusik.covers = nil // ten minutes later
	cfg.GastMusik.mu.Unlock()
	dieSind(t, "less seen", gastListen(g), "Neu: +")

	alle, _ := cfg.Gaeste.Alle()
	if _, err := cfg.Gaeste.Beenden(alle[0].ID); err != nil {
		t.Fatal(err)
	}
	for _, weg := range []string{"/napi/hoeren/musik", "/napi/hoeren/musik/lied/l1", "/napi/hoeren/musik/bild/al1"} {
		if code, _, _ := g.frag("GET", weg, ""); code != http.StatusUnauthorized {
			t.Errorf("%s after the end: %d", weg, code)
		}
	}
	if raw, _ := cfg.Gaeste.Listen(alle[0].Leute[0].ID); len(raw) != 0 {
		t.Errorf("the playlists outlive the invitation: %v", raw)
	}

	_, ohne, h, _ := gastAppHaus(t, alleMusik)
	mitSammlung(ohne)
	_, o, _ = h.frag("GET", "/napi/hoeren/musik", "")
	dieSind(t, "without the tick", lieder(o), "l1", "l2")
	if code, _, _ := h.frag("GET", "/napi/hoeren/musik/lied/l3", ""); code != http.StatusNotFound {
		t.Errorf("a song outside the ticked playlist: %d", code)
	}
}

// The form offers the collection unticked; only the tick writes it down.
func TestGastSammlungNurMitHaken(t *testing.T) {
	_, cfg, _, _ := gastMitMusik(t, alleMusik)
	mitSammlung(&cfg)
	seite := gastReq(t, Gaeste(cfg), "GET", GaestePath, zuhauseIP, nil, map[string]string{"Remote-User": "anna", "Remote-Groups": "admins", "Accept-Language": "de"}).Body.String()
	mustContain(t, seite, `name=musik value="alles"`, "Ganze Musiksammlung")
	mustNotContain(t, seite, `value="alles" checked`)
	m, _ := cfg.GastMusik.gewaehlt(context.Background(), "anna", url.Values{"musik": {"radio"}, "raum": {"Küche"}})
	n, _ := cfg.GastMusik.gewaehlt(context.Background(), "anna", url.Values{"musik": {"radio", "alles"}, "raum": {"Küche"}})
	if m.Alles || !m.Radio || !n.Alles || !n.Radio {
		t.Errorf("without %+v, with %+v", m, n)
	}
	if _, e, err := cfg.Gaeste.Neu("anna", "Oma", []string{"Küche"}, nil, n, time.Time{}); err != nil || !e.Musik.Alles {
		t.Errorf("kept: %+v %v", e, err)
	}
}
