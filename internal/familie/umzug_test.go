package familie

import (
	"context"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/netz"
	"github.com/mdopp/homes/internal/uebernahme"
)

// The archive's one-time move (ADR 0005 §6): Uroma Hilde, made by hand,
// becomes a familie card (verstorben), her relation to Maria a line
// between their familie cards, a relation to a phone card goes onto the
// phone too, a household pair onto both household cards; sent twice, it
// writes nothing the second time. Ben's book gets nothing of Anna's.
func TestUmzugEinmal(t *testing.T) {
	b, handy := baumBox(t)
	ctx := context.Background()
	hilde := uebernahme.Ende{Name: "Hilde Roth", Hand: "hand:0a1b"}
	p := uebernahme.Paket{Person: "anna", Ziel: uebernahme.ZielFamilie,
		Personen: []uebernahme.Person{{Ende: hilde, Tot: "ja"}, {Ende: uebernahme.Ende{Name: "Lena Berg", Haushalt: "h-lena"}, Tot: "ja"}, {Ende: uebernahme.Ende{Name: "<b>", Hand: "hand:ff"}}},
		Zeilen: []uebernahme.Zeile{
			{X: hilde, Y: uebernahme.Ende{Name: "Maria Roth", Haushalt: "h-maria"}, Rolle: netz.Rolle{Art: "eltern"}},
			{X: uebernahme.Ende{Name: "Thomas Roth", Handy: "p-t2"}, Y: uebernahme.Ende{Name: "Anna Roth", Haushalt: "h-anna"}, Rolle: netz.Rolle{Art: "freund"}},
			{X: uebernahme.Ende{Name: "Thomas Roth", Haushalt: "h-t2"}, Y: uebernahme.Ende{Name: "Lena Berg", Haushalt: "h-lena"}, Rolle: netz.Rolle{Art: "partner"}},
		}}
	n, err := b.f.Umzug(ctx, p)
	if err != nil || n != 5 {
		t.Fatalf("the move: %d new, %v", n, err)
	}
	k := b.karteVon(t, "anna", handUID("anna", "hand:0a1b"))
	if k.Name != "Hilde Roth" || k.Tot != "unbekannt" {
		t.Fatalf("Hilde's card: %+v", k)
	}
	bm, _ := b.f.Lesen(ctx, "anna", "anna@box.test")
	if rs := bm.Zwischen(k.Key(), "haushalt/h-maria"); len(rs) != 1 || rs[0].Art != "eltern" {
		t.Fatalf("Hilde and Maria: %+v", rs)
	}
	if p, _ := bm.Von("haushalt/h-lena"); !p.Tot {
		t.Error("Lena is not marked")
	}
	if !strings.Contains(b.dav.Objects()["/homes/haushalt-kontakte/h-lena.vcf"], "urn:uuid:h-t2") {
		t.Error("the household pair is not on Lena's card")
	}
	if fs := handy.FuersHandy("anna"); len(fs) != 2 { // on Thomas' phone card and on hers
		t.Fatalf("her phone: %+v", fs)
	}
	for _, o := range b.dav.Objects() {
		if strings.Contains(o, "<b>") {
			t.Fatal("a name with markup was written")
		}
	}
	vorher := len(b.dav.Objects())
	if n, err := b.f.Umzug(ctx, p); err != nil || n != 0 || len(b.dav.Objects()) != vorher || len(handy.FuersHandy("anna")) != 2 {
		t.Fatalf("sent again: %d new, %v", n, err)
	}
	for path := range b.dav.Objects() { // signed by her archive for her (uebernahme.Lesen): her book only
		if strings.HasPrefix(path, "/ben/") && strings.Contains(path, "privat-familie") {
			t.Fatalf("Anna's move wrote into Ben's book: %s", path)
		}
	}
}
