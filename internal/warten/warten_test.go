package warten

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/brett"
	"github.com/mdopp/homes/internal/brett/brettfake"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/laib/laibfake"
	"github.com/mdopp/homes/internal/zugang"
)

// quellen are a Laib with one open entry (#7) and one decided, the board's
// fake (a question, a failed card, one in Besprechung, one done, one
// archived) and an access request.
func quellen(t *testing.T) (*Quellen, *laibfake.Laib, *brettfake.Brett) {
	t.Helper()
	lf := laibfake.New()
	lf.Offen = []map[string]any{
		{"id": 7, "actor": "claude", "reason": "Seite weltraum veröffentlichen", "status": "open"},
		{"id": 6, "actor": "claude", "reason": "schon entschieden", "status": "applied"},
	}
	lsrv := lf.Server()
	t.Cleanup(lsrv.Close)
	bf := brettfake.New()
	bsrv := bf.Server()
	t.Cleanup(bsrv.Close)
	z := &zugang.Store{Path: filepath.Join(t.TempDir(), zugang.Datei)}
	if _, err := z.Annehmen(zugang.Anfrage{Name: "Oma Hilde", Kontakt: "0711 445566"}, "192.0.2.7"); err != nil {
		t.Fatal(err)
	}
	return &Quellen{Laib: &laib.Client{URL: lsrv.URL, Token: "homes"}, Brett: &brett.Client{URL: bsrv.URL, Key: brettfake.Key}, Zugang: z,
		LaibURL: "https://laib.example/", HomesURL: "https://homes.example"}, lf, bf
}

func folge(s Stand) string {
	var out []string
	for _, e := range s.Eintraege {
		out = append(out, e.Art+":"+e.ID)
	}
	return strings.Join(out, " ")
}

// Per viewer: the owner and an admin who is not the owner see the same
// items (the Inbox and the board are the admins'), in the list's order,
// each with the address that opens it; a family member sees nothing, and
// nobody is asked for her.
func TestFuerPerViewer(t *testing.T) {
	q, lf, bf := quellen(t)
	for _, p := range []string{"michael", "petra"} {
		s := q.Fuer(t.Context(), "de", p, true)
		if got := folge(s); got != "entscheidung:7 frage:"+brettfake.Frage+" fehler:"+brettfake.Gescheitert+" anfrage:zugang-"+mustOffen(t, q)[0].ID {
			t.Errorf("%s: %s", p, got)
		}
		if s.Anzahl != 4 || s.Satz != "1 Freigabe · 1 Auftrag fragt dich · 1 Auftrag kommt nicht weiter · 1 Anfrage" {
			t.Errorf("%s: %d %q", p, s.Anzahl, s.Satz)
		}
		if s.Eintraege[0].Link != "https://laib.example/inbox#7" || s.Eintraege[1].Link != "https://homes.example/auftraege/"+brettfake.Frage ||
			s.Eintraege[3].Link != "https://homes.example/zugang" {
			t.Errorf("%s: where each opens: %+v", p, s.Eintraege)
		}
		if s.Eintraege[0].Titel != "Seite weltraum veröffentlichen" || s.Eintraege[1].Warum == "" || s.Eintraege[2].Warum == "" {
			t.Errorf("%s: titles and why: %+v", p, s.Eintraege)
		}
		if s.Zahl(Entscheidung) != 1 || s.Zahl(Pruefung) != 0 {
			t.Errorf("%s: Zahl: %+v", p, s.Teile)
		}
	}
	vorher, gefragt := len(bf.Anfragen()), len(lf.Gefragt)
	if s := q.Fuer(t.Context(), "de", "anna", false); s.Anzahl != 0 || s.Satz != "" || len(s.Eintraege) != 0 || len(s.Teile) != 0 || s.Teile == nil || s.Eintraege == nil {
		t.Errorf("anna, family: %+v", s)
	}
	if len(bf.Anfragen()) != vorher || len(lf.Gefragt) != gefragt {
		t.Error("the board or Laib was asked for a family member")
	}
	if s := q.Fuer(t.Context(), "de", "", true); s.Anzahl != 0 {
		t.Errorf("nobody: %+v", s)
	}
	var keine *Quellen
	if s := keine.Fuer(t.Context(), "de", "michael", true); s.Anzahl != 0 || s.Eintraege == nil {
		t.Errorf("no sources: %+v", s)
	}
}

func mustOffen(t *testing.T, q *Quellen) []zugang.Anfrage {
	t.Helper()
	as, err := q.Zugang.Offen()
	if err != nil || len(as) == 0 {
		t.Fatal(as, err)
	}
	return as
}

// A card that talks Inbox entry #7 through and asks counts once, as the
// entry; once #7 is decided, the card is a question of its own.
func TestEinKartenGespraechZaehltEinmal(t *testing.T) {
	q, lf, bf := quellen(t)
	q.Zugang = nil
	id, err := q.Brett.Besprechen(t.Context(), 7, "Vorschlag #7 besprechen", "…")
	if err != nil {
		t.Fatal(err)
	}
	bf.Arbeitet(id, 1, nil)
	bf.Ende(id, "gescheitert", 2)
	if got := folge(q.Fuer(t.Context(), "de", "michael", true)); got != "entscheidung:7 frage:"+brettfake.Frage+" fehler:"+brettfake.Gescheitert {
		t.Errorf("the talk counted twice: %s", got)
	}
	lf.Offen = lf.Offen[1:]
	if got := folge(q.Fuer(t.Context(), "de", "michael", true)); !strings.Contains(got, id) {
		t.Errorf("entry decided, the card still waits: %s", got)
	}
}

// A source that does not answer is said, its items missing; the rest counts.
func TestStummeQuelle(t *testing.T) {
	q, _, bf := quellen(t)
	bf.Status = 502
	s := q.Fuer(t.Context(), "de", "michael", true)
	if s.Anzahl != 2 || len(s.Stumm) != 1 || s.Stumm[0] != "Das Auftragsbrett hat nicht geantwortet: was dort wartet, fehlt hier." {
		t.Errorf("board silent: %+v", s)
	}
	q.Laib = &laib.Client{URL: "http://127.0.0.1:1", Token: "x"}
	s = q.Fuer(t.Context(), "de", "michael", true)
	if s.Anzahl != 1 || len(s.Stumm) != 2 || s.Stumm[0] != "Laibs Inbox hat nicht geantwortet: was dort wartet, fehlt hier." {
		t.Errorf("both silent: %+v", s)
	}
}

// Nothing waits: 0, no sentence, no part, empty lists (never null).
func TestNichtsWartet(t *testing.T) {
	q, lf, bf := quellen(t)
	q.Zugang = nil
	lf.Offen = []map[string]any{}
	bf.Archiviere(brettfake.Frage)
	bf.Archiviere(brettfake.Gescheitert)
	s := q.Fuer(t.Context(), "de", "michael", true)
	if s.Anzahl != 0 || s.Satz != "" || len(s.Teile) != 0 || len(s.Eintraege) != 0 || s.Stumm != nil {
		t.Errorf("%+v", s)
	}
}

// The parts' words, one and more.
func TestZaehlen(t *testing.T) {
	s := zaehlen("de", Stand{Eintraege: []Eintrag{{Art: Frage}, {Art: Frage}, {Art: Pruefung}, {Art: Entscheidung}}})
	if s.Satz != "1 Freigabe · 2 Aufträge fragen dich · 1 Auftrag ist fertig zum Ansehen" || s.Anzahl != 4 {
		t.Errorf("%q %d", s.Satz, s.Anzahl)
	}
	if k := kurz(strings.Repeat("ab ", 100)); len([]rune(k)) > 160 || !strings.HasSuffix(k, "…") {
		t.Errorf("kurz: %d %q", len([]rune(k)), k)
	}
}

// The Werkstatt's standing card „Wissen“ is always blocked, to be talked
// to: it waits for him only while it asks him something (laib#1558: the
// Werkstatt's newest line ends with chips), never just for standing there.
func TestWissenWartetNurWennSieFragt(t *testing.T) {
	q, _, bf := quellen(t)
	id := bf.Wissen()
	vorher := q.Fuer(t.Context(), "de", "michael", true)
	if strings.Contains(folge(vorher), id) || vorher.Anzahl != 4 || vorher.Zahl(Frage) != 1 {
		t.Fatalf("the standing card waits while it asks nothing: %s", folge(vorher))
	}
	bf.Schreibt(id, "du", "Was weißt du über mich?")
	bf.Schreibt(id, "qwen", "Dass du kurze Antworten magst.")
	if s := q.Fuer(t.Context(), "de", "michael", true); strings.Contains(folge(s), id) {
		t.Errorf("a talk with the worker counts: %s", folge(s))
	}
	bf.Schreibt(id, "werkstatt", "1 von 1 · Neu gelernt\nSoll sich jeder Arbeiter das merken: „Kurze Antworten.“?\n"+
		"wahl: [\"Übernehmen\", \"Weglassen\", \"Ändern …\", \"Später weiter\"]")
	s := q.Fuer(t.Context(), "de", "michael", true)
	if s.Anzahl != 5 || s.Zahl(Frage) != 2 || !strings.Contains(folge(s), "frage:"+id) || !strings.Contains(s.Satz, "2 Aufträge fragen dich") {
		t.Errorf("its question does not count: %d %s %q", s.Anzahl, folge(s), s.Satz)
	}
	for _, e := range s.Eintraege {
		if e.ID == id && (e.Titel != "Wissen" || !strings.Contains(e.Warum, "Kurze Antworten") || e.Link != "https://homes.example/auftraege/"+id) {
			t.Errorf("its entry: %+v", e)
		}
	}
	bf.Schreibt(id, "werkstatt", "Übernommen: „Kurze Antworten.“.\nFertig, es ist nichts mehr offen.")
	if s := q.Fuer(t.Context(), "de", "michael", true); strings.Contains(folge(s), id) || s.Anzahl != 4 {
		t.Errorf("answered, it still waits: %s", folge(s))
	}
}
