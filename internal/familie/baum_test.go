package familie

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/netz"
)

// baumBox is neueBox with Anna's own card known, the phone's corrections,
// and a household family: Maria (Anna's mother) and her brother Peter
// (household cards, a line between them), Peter's son Thomas (h-t1).
func baumBox(t *testing.T) (*box, *kontaktantwort.Store) {
	t.Helper()
	b := neueBox(t)
	st := &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}
	b.f.Handy = st
	h := func(uid, fn, extra string) { b.dav.Put("/homes/haushalt-kontakte/"+uid+".vcf", karte(uid, fn, extra)) }
	h("h-maria", "Maria Roth", "RELATED;TYPE=sibling;X-HOMES-LABEL=Geschwister:urn:uuid:h-peter\r\nRELATED;TYPE=child;X-HOMES-LABEL=Kind:urn:uuid:h-anna\r\n")
	h("h-peter", "Peter Roth", "RELATED;TYPE=sibling:urn:uuid:h-maria\r\nRELATED;TYPE=kin;X-HOMES-LABEL=Kind:urn:uuid:h-t1\r\nRELATED;VALUE=text;TYPE=friend:Irgendwer\r\n")
	b.familie(t, "anna", "Anna Roth", "haushalt/h-anna")
	ks, _ := b.f.Karten(context.Background(), "anna")
	ks[0].Ich = true
	if _, err := b.f.Schreiben(context.Background(), "anna", ks[0]); err != nil {
		t.Fatal(err)
	}
	return b, st
}

func person(t *testing.T, bm Baum, key string) Person {
	t.Helper()
	p, ok := bm.Von(key)
	if !ok {
		t.Fatalf("no %s in %+v", key, bm.Personen)
	}
	return p
}

// The tree reads the household's lines (Homes' word first, else the
// TYPE; a line by name is none) and names everyone from her: Mutter/Vater,
// Onkel/Tante, Cousin/e, with their generation; the lines are each once.
func TestBaumAusDemHaushalt(t *testing.T) {
	b, _ := baumBox(t)
	bm, err := b.f.Lesen(context.Background(), "anna", "anna@box.test")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(bm.Ich, "familie/") {
		t.Fatalf("her node: %q", bm.Ich)
	}
	for key, want := range map[string]string{"haushalt/h-maria": "Mutter/Vater", "haushalt/h-peter": "Onkel/Tante", "haushalt/h-t1": "Cousin/e"} {
		if p := person(t, bm, key); p.Fuer != want || !p.Weg {
			t.Errorf("%s: %q (%v)", key, p.Fuer, p.Weg)
		}
	}
	if g := person(t, bm, "haushalt/h-maria").Gen; g != -1 {
		t.Errorf("Maria's generation %d", g)
	}
	if g := person(t, bm, "haushalt/h-t1").Gen; g != 0 {
		t.Errorf("Thomas' generation %d", g)
	}
	if n := len(bm.Linien); n != 3 {
		t.Errorf("lines: %+v", bm.Linien)
	}
	if person(t, bm, "haushalt/h-anna").Key != bm.Ich {
		t.Error("her household card is not her node")
	}
}

// The where-rule (laib DATA.md flow 20): two household cards → both
// household cards; someone without one → her book „Familie“ and, for a
// phone card, her phone; her own words → her phone only. The chain over
// others is read: „Partner/in von Thomas Roth (Cousin/e) · angeheiratet“,
// „Ex-Partner/in von Peter Roth (Onkel/Tante) · ehemals angeheiratet“.
func TestSetzenNachDemOrt(t *testing.T) {
	b, handy := baumBox(t)
	ctx := context.Background()
	wo, _, err := b.f.Setzen(ctx, "anna", "anna@box.test", "haushalt/h-t2", "haushalt/h-lena", Bogen{Rollen: []netz.Rolle{{Art: "freund"}}})
	if err != nil || strings.Join(wo, ",") != Haushalt {
		t.Fatalf("household pair: %v, %v", wo, err)
	}
	if !strings.Contains(b.dav.Objects()["/homes/haushalt-kontakte/h-lena.vcf"], "urn:uuid:h-t2") {
		t.Fatal("Lena's household card has no line to Thomas")
	}
	wo, sandra, err := b.f.Setzen(ctx, "anna", "anna@box.test", "neu:Sandra  Weber", "haushalt/h-t1",
		Bogen{Rollen: []netz.Rolle{{Art: "partner"}}, Ueber: []Ueber{{Rolle: netz.Rolle{Art: "freund"}, Von: "handy/p-lena"}}})
	if err != nil || strings.Join(wo, ",") != "familie,familie" || !strings.HasPrefix(sandra, "familie/") {
		t.Fatalf("Sandra: %v, %q, %v", wo, sandra, err)
	}
	if _, _, err := b.f.Setzen(ctx, "anna", "anna@box.test", "neu:Jutta", "haushalt/h-peter", Bogen{Rollen: []netz.Rolle{{Art: "partner", Ex: true}}}); err != nil {
		t.Fatal(err)
	}
	bm, _ := b.f.Lesen(ctx, "anna", "anna@box.test")
	if p := person(t, bm, sandra); p.Fuer != "Partner/in von Thomas Roth (Cousin/e) · angeheiratet" || p.Name != "Sandra Weber" {
		t.Errorf("Sandra for Anna: %+v", p)
	}
	jutta := bm.Personen[len(bm.Personen)-1]
	for _, p := range bm.Personen {
		if p.Name == "Jutta" {
			jutta = p
		}
	}
	if jutta.Fuer != "Ex-Partner/in von Peter Roth (Onkel/Tante) · ehemals angeheiratet" {
		t.Errorf("Jutta for Anna: %+v", jutta)
	}
	if fs := handy.FuersHandy("anna"); len(fs) != 1 || fs[0].UID != "p-lena" {
		t.Fatalf("her phone: %+v", fs)
	}
	if strings.Contains(b.dav.Objects()["/homes/haushalt-kontakte/h-t1.vcf"], "Sandra") {
		t.Fatal("a name reached a household card")
	}
	// her own words: only to her phone
	if _, _, err := b.f.Setzen(ctx, "anna", "anna@box.test", "handy/p-t2", "haushalt/h-t1", Bogen{Text: "aus dem Chor"}); err != nil {
		t.Fatal(err)
	}
	worte := 0 // on each end's phone card: Thomas (h-t1, linked to his phone card by his mobile) and the other Thomas
	for _, f := range handy.FuersHandy("anna") {
		if a := f.Aenderungen[0]; a.NachherArt == "andere" && a.NachherLabel == "aus dem Chor" {
			worte++
		}
	}
	if worte != 2 || strings.Contains(b.dav.Objects()["/homes/haushalt-kontakte/h-t1.vcf"], "Chor") {
		t.Fatalf("her words: %d on her phone", worte)
	}
	if _, _, err := b.f.Setzen(ctx, "anna", "anna@box.test", "haushalt/h-t2", "haushalt/h-lena", Bogen{Text: "Chor"}); !errors.Is(err, ErrNurHandy) {
		t.Fatalf("her words without a phone card: %v", err)
	}
	if err := b.f.Entfernen(ctx, "anna", "anna@box.test", sandra, "haushalt/h-t1"); err != nil {
		t.Fatal(err)
	}
	if bm, _ := b.f.Lesen(ctx, "anna", "anna@box.test"); len(bm.Zwischen(sandra, "haushalt/h-t1")) != 0 || person(t, bm, sandra).Fuer != "" {
		t.Fatal("Entfernen left the line")
	}
}

// What does not fit is refused before anything is written.
func TestSetzenPasstNicht(t *testing.T) {
	b, _ := baumBox(t)
	ctx := context.Background()
	for _, c := range []struct {
		b    Bogen
		want error
	}{
		{Bogen{Rollen: []netz.Rolle{{Art: "partner", Stief: true}}}, ErrPasstNicht},
		{Bogen{Rollen: []netz.Rolle{{Art: "geschwister", Halb: true, Ex: true}}}, ErrPasstNicht},
		{Bogen{Text: "<b>"}, ErrText},
		{Bogen{Text: strings.Repeat("x", 41)}, ErrText},
		{Bogen{}, ErrNichts},
	} {
		if _, _, err := b.f.Setzen(ctx, "anna", "anna@box.test", "haushalt/h-t2", "haushalt/h-lena", c.b); !errors.Is(err, c.want) {
			t.Errorf("%+v: %v", c.b, err)
		}
	}
	if _, _, err := b.f.Setzen(ctx, "anna", "anna@box.test", "haushalt/h-t2", "haushalt/h-t2", Bogen{Rollen: []netz.Rolle{{Art: "freund"}}}); !errors.Is(err, ErrWer) {
		t.Errorf("the same twice: %v", err)
	}
	if _, _, err := b.f.Setzen(ctx, "anna", "anna@box.test", "haushalt/weg", "haushalt/h-t2", Bogen{Rollen: []netz.Rolle{{Art: "freund"}}}); !errors.Is(err, ErrWer) {
		t.Errorf("a card not there: %v", err)
	}
}

// Ben's tree is Ben's: Anna's book „Familie“ (Sandra) is not in it.
func TestBaumNurDerEigene(t *testing.T) {
	b, _ := baumBox(t)
	ctx := context.Background()
	if _, _, err := b.f.Setzen(ctx, "anna", "anna@box.test", "neu:Sandra", "haushalt/h-t1", Bogen{Rollen: []netz.Rolle{{Art: "partner"}}}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"ben", "carla"} {
		bm, err := b.f.Lesen(ctx, p, p+"@box.test")
		if err != nil || bm.Ich != "" {
			t.Fatal(err, bm.Ich)
		}
		for _, q := range append(bm.Personen, bm.Waehlbar...) {
			if q.Name == "Sandra" || q.Name == "Anna Roth" && q.Buch() != Haushalt {
				t.Errorf("%s sees Anna's %+v", p, q)
			}
		}
	}
}
