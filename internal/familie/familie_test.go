package familie

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/netz"
)

type box struct {
	dav   *davfake.Server
	f     *Familie
	jetzt time.Time
}

func karte(uid, fn, extra string) string {
	return "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:" + uid + "\r\nFN:" + fn + "\r\n" + extra + "END:VCARD\r\n"
}

// A household with two Thomas Roth (different mobiles), Lena Berg (a
// landline the family shares), Anna Roth (her own card, her address); on
// Anna's phone Thomas (his mobile), a Thomas Roth without a number, Lena;
// Ben's phone has its own cards.
func neueBox(t *testing.T) *box {
	t.Helper()
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	for _, b := range []string{"/homes/haushalt-kontakte/", "/anna/handy-kontakte/", "/ben/handy-kontakte/"} {
		dav.AddAddressBook(b, "Kontakte")
	}
	for _, p := range []string{"anna", "ben", "carla"} {
		dav.AddPrincipal(p)
	}
	h := func(uid, fn, extra string) { dav.Put("/homes/haushalt-kontakte/"+uid+".vcf", karte(uid, fn, extra)) }
	h("h-t1", "Thomas Roth", "TEL;TYPE=CELL:+49 151 1111111\r\n")
	h("h-t2", "Thomas Roth", "TEL;TYPE=CELL:0151 2222222\r\n")
	h("h-lena", "Lena Berg", "TEL:05121 99999\r\n")
	h("h-anna", "Anna Roth", "EMAIL:anna@box.test\r\nTEL;TYPE=CELL:0160 3333333\r\n")
	a := func(uid, fn, extra string) { dav.Put("/anna/handy-kontakte/"+uid+".vcf", karte(uid, fn, extra)) }
	a("p-t1", "Thomas", "TEL;TYPE=CELL:0151 1111111\r\n")
	a("p-t2", "Thomas Roth", "")
	a("p-lena", "Lena Berg", "TEL:05121 99999\r\n")
	a("p-anna", "Anna Roth", "TEL;TYPE=CELL:+49160 3333333\r\n")
	dav.Put("/ben/handy-kontakte/b1.vcf", karte("b1", "Thomas Roth", "TEL;TYPE=CELL:0151 1111111\r\n"))
	b := &box{dav: dav, jetzt: time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)}
	b.f = &Familie{Dav: &caldav.Client{URL: dav.URL, User: "homes", Password: "pw", Loc: time.UTC}, Dir: t.TempDir(), Now: func() time.Time { return b.jetzt }}
	return b
}

// familie writes a familie card into person's book, linked to keys.
func (b *box) familie(t *testing.T, person, name string, keys ...string) Karte {
	t.Helper()
	k := Karte{Name: name}
	for _, key := range keys {
		k.verlinken(key)
	}
	k, err := b.f.Schreiben(context.Background(), person, k)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func fragenText(st Stand) string {
	var out []string
	for _, q := range st.Fragen {
		out = append(out, q.Art+":"+q.Karte.Name+"="+q.Key+"("+strings.Join(q.Gruende, ",")+")")
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

func (b *box) karteVon(t *testing.T, person, uid string) Karte {
	t.Helper()
	ks, err := b.f.Karten(context.Background(), person)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range ks {
		if k.UID == uid {
			return k
		}
	}
	t.Fatalf("%s has no card %s: %+v", person, uid, ks)
	return Karte{}
}

// The plan's §7: a link is made by itself only on a unique mobile number
// or e-mail address with a fitting name; a name alone, or a landline the
// family shares, is asked; two Thomases stay two.
func TestAbgleichenVerknuepftNurSicheres(t *testing.T) {
	b := neueBox(t)
	ctx := context.Background()
	t1 := b.familie(t, "anna", "Thomas Roth", "handy/p-t1")
	t2 := b.familie(t, "anna", "Thomas Roth", "handy/p-t2")
	lena := b.familie(t, "anna", "Lena Berg", "handy/p-lena")
	st, err := b.f.Abgleichen(ctx, "anna", "anna@box.test")
	if err != nil {
		t.Fatal(err)
	}
	if st.Verknuepft != 1 || b.karteVon(t, "anna", t1.UID).Haushalt != "h-t1" {
		t.Fatalf("Thomas (his mobile) not linked to h-t1: %d, %+v", st.Verknuepft, b.karteVon(t, "anna", t1.UID))
	}
	if k := b.karteVon(t, "anna", t2.UID); k.Haushalt != "" {
		t.Fatalf("the Thomas without a number was linked by his name: %+v", k)
	}
	want := "dieselbe:Lena Berg=haushalt/h-lena(name) dieselbe:Thomas Roth=haushalt/h-t2(name) ich:=haushalt/h-anna(mail)"
	if got := fragenText(st); got != want {
		t.Fatalf("questions:\n got %s\nwant %s", got, want)
	}
	if k := b.karteVon(t, "anna", lena.UID); k.Haushalt != "" {
		t.Fatalf("a shared landline linked Lena: %+v", k)
	}
	// the next round: nothing new, the same questions
	if st, _ := b.f.Abgleichen(ctx, "anna", "anna@box.test"); st.Verknuepft != 0 || fragenText(st) != want {
		t.Fatalf("again: %d, %s", st.Verknuepft, fragenText(st))
	}
}

// Ja links, „Nein, zwei Menschen“ is kept and never asked again, Später
// puts it off for a week; „Bist das du?“'s Ja makes her own card from the
// household card, which then finds her phone card by her mobile.
func TestAntworten(t *testing.T) {
	b := neueBox(t)
	ctx := context.Background()
	t2 := b.familie(t, "anna", "Thomas Roth", "handy/p-t2")
	lena := b.familie(t, "anna", "Lena Berg", "handy/p-lena")
	st, _ := b.f.Abgleichen(ctx, "anna", "anna@box.test")
	id := func(key string) string {
		for _, q := range st.Fragen {
			if q.Key == key {
				return q.ID
			}
		}
		t.Fatalf("no question for %s: %s", key, fragenText(st))
		return ""
	}
	if _, err := b.f.Antworten(ctx, "anna", "anna@box.test", id("haushalt/h-lena"), Ja); err != nil {
		t.Fatal(err)
	}
	if k := b.karteVon(t, "anna", lena.UID); k.Haushalt != "h-lena" || !slices.Equal(k.Handy, []string{"p-lena"}) {
		t.Fatalf("Lena after Ja: %+v", k)
	}
	if _, err := b.f.Antworten(ctx, "anna", "anna@box.test", id("haushalt/h-lena"), Ja); !errors.Is(err, ErrFrageWeg) {
		t.Fatalf("answered twice: %v", err)
	}
	for _, h := range []string{"haushalt/h-t1", "haushalt/h-t2"} { // two household Thomases, neither is this one
		q, err := b.f.Antworten(ctx, "anna", "anna@box.test", id(h), Nein)
		if err != nil || q.Karte.UID != t2.UID {
			t.Fatal(q, err)
		}
	}
	if _, err := b.f.Antworten(ctx, "anna", "anna@box.test", id("haushalt/h-anna"), Spaeter); err != nil {
		t.Fatal(err)
	}
	if st, _ := b.f.Abgleichen(ctx, "anna", "anna@box.test"); fragenText(st) != "" {
		t.Fatalf("after Nein and Später: %s", fragenText(st))
	}
	b.jetzt = b.jetzt.Add(8 * 24 * time.Hour)
	st, _ = b.f.Abgleichen(ctx, "anna", "anna@box.test")
	if fragenText(st) != "ich:=haushalt/h-anna(mail)" {
		t.Fatalf("a week later: %s", fragenText(st))
	}
	if _, err := b.f.Antworten(ctx, "anna", "anna@box.test", id("haushalt/h-anna"), Ja); err != nil {
		t.Fatal(err)
	}
	st, _ = b.f.Abgleichen(ctx, "anna", "anna@box.test")
	ich, ok := karteVon(st.Karten, "haushalt/h-anna")
	if !ok || !ich.Ich || ich.Name != "Anna Roth" || !slices.Equal(ich.Handy, []string{"p-anna"}) || st.Verknuepft != 1 || fragenText(st) != "" {
		t.Fatalf("her own card: %+v, %d, %s", ich, st.Verknuepft, fragenText(st))
	}
	if !strings.Contains(b.dav.Objects()["/anna/privat-familie/"+caldav.CardHref(ich.UID)], "X-HOMES-ICH:TRUE") {
		t.Fatalf("her card's text: %s", b.dav.Objects()["/anna/privat-familie/"+caldav.CardHref(ich.UID)])
	}
}

// A phone card whose UID changed (Android's lookup key) is found again by
// its name and its mobile number; the old link goes.
func TestHandyKarteNeuGefunden(t *testing.T) {
	b := neueBox(t)
	ctx := context.Background()
	k := b.familie(t, "anna", "Lena Berg", "handy/alt-lena")
	k.Tel = []string{"0172 4444444"}
	b.dav.Put("/anna/handy-kontakte/neu-lena.vcf", karte("neu-lena", "Lena Berg", "TEL:+49 172 4444444\r\n"))
	ks, _ := b.f.Karten(ctx, "anna")
	ks[0].Tel = k.Tel
	if _, err := b.f.Schreiben(ctx, "anna", ks[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := b.f.Abgleichen(ctx, "anna", ""); err != nil {
		t.Fatal(err)
	}
	if got := b.karteVon(t, "anna", k.UID); !slices.Equal(got.Handy, []string{"neu-lena"}) {
		t.Fatalf("relinked: %+v", got)
	}
}

// Each person's book is her own (one test per viewer): Ben's round sees
// nothing of Anna's, an admin who is not Anna (carla) neither, and Homes'
// own account has no book.
func TestNurDieEigeneFamilie(t *testing.T) {
	b := neueBox(t)
	ctx := context.Background()
	b.familie(t, "anna", "Thomas Roth", "handy/p-t2")
	for _, p := range []string{"ben", "carla"} {
		st, err := b.f.Abgleichen(ctx, p, p+"@box.test")
		if err != nil || len(st.Karten) != 0 || fragenText(st) != "" {
			t.Fatalf("%s sees: %+v, %v", p, st, err)
		}
	}
	if _, err := b.f.Abgleichen(ctx, "homes", ""); !errors.Is(err, ErrKeinePerson) {
		t.Fatalf("Homes' own account: %v", err)
	}
	if _, err := b.f.Abgleichen(ctx, "../anna", ""); !errors.Is(err, ErrKeinePerson) {
		t.Fatalf("a path: %v", err)
	}
	if _, found, _ := b.f.Dav.BookCards(ctx, "/ben/privat-familie/"); found {
		t.Fatal("a round made Ben a book")
	}
}

// A calendar „Familie“ she made before holds the name: the book goes to
// privat-familienbuch, and the calendar stays a calendar.
func TestKalenderFamilieBleibt(t *testing.T) {
	b := neueBox(t)
	b.dav.AddCalendar("/anna/privat-familie/", "Familie")
	k := b.familie(t, "anna", "Uroma Erna")
	if _, ok := b.dav.Objects()["/anna/privat-familienbuch/"+caldav.CardHref(k.UID)]; !ok {
		t.Fatalf("the card is not in privat-familienbuch: %v", b.dav.AddressBooks())
	}
	if !slices.Contains(b.dav.Calendars(), "/anna/privat-familie/") {
		t.Fatal("the calendar is gone")
	}
	if ks, err := b.f.Karten(context.Background(), "anna"); err != nil || len(ks) != 1 || ks[0].Name != "Uroma Erna" {
		t.Fatalf("read back: %+v, %v", ks, err)
	}
}

// A card reads back as written: links, her own mark, the death date, the
// relations with their kind and modifier, and a line Homes does not know.
func TestKarteHinUndZurueck(t *testing.T) {
	k := Karte{UID: "urn:uuid:1", Name: "Peter Roth; sen.", Haushalt: "h1", Handy: []string{"p1", "p2"}, Ich: true, Tot: "2019-03-02",
		Tel: []string{"0151 1"}, Mail: []string{"p@x.test"}, Rel: []Rel{{Zu: "urn:uuid:2", Rolle: netz.Rolle{Art: "partner", Ex: true}}, {Zu: "urn:uuid:3", Rolle: netz.Rolle{Art: "eltern", Stief: true}}},
		rest: []string{"NOTE:von Hand"}}
	text := k.text(time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC))
	for _, l := range []string{"X-HOMES-KARTE:haushalt/h1", "X-HOMES-KARTE:handy/p2", "DEATHDATE:2019-03-02", "RELATED;TYPE=x-ex-partner;X-HOMES-ART=partner;X-HOMES-MOD=ex;X-HOMES-LABEL=Ex-Partner/in:urn:uuid:2"} {
		if !strings.Contains(strings.ReplaceAll(text, "\r\n ", ""), l) {
			t.Errorf("missing %q in\n%s", l, text)
		}
	}
	got, ok := lesen(text)
	got.url, got.etag = "", ""
	if !ok || got.Name != k.Name || got.Haushalt != "h1" || !slices.Equal(got.Handy, k.Handy) || !got.Ich || got.Tot != k.Tot ||
		!slices.Equal(got.Rel, k.Rel) || !slices.Equal(got.rest, k.rest) || !slices.Equal(got.Tel, k.Tel) {
		t.Fatalf("read back:\n%+v\n%+v", got, k)
	}
}
