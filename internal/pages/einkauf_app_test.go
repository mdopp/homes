package pages

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/merken"
	"github.com/mdopp/homes/internal/musicbrainz"
	"github.com/mdopp/homes/internal/papierkorb"
)

// kartenText is an answer as it is read: titles, texts, [buttons].
func kartenText(a fdAntwort) string {
	var b strings.Builder
	for _, k := range a.Karten {
		b.WriteString("# " + k.Titel + "\n")
		for _, z := range k.Zeilen {
			b.WriteString(z.Titel + ": " + z.Text)
			for _, x := range z.Knoepfe {
				b.WriteString(" [" + x.Wort + "]")
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

// Lists in the app (owner 2026-12-27): made, deleted after a question, brought
// back; another person's own is never seen, deleted or brought back.
func TestListenApp(t *testing.T) {
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	dav.AddPrincipal("anna")
	dav.AddPrincipal("ben")
	l := einkauf.Open(&caldav.Client{URL: dav.URL, User: "homes", Password: "pw"})
	l.Ensure(context.Background())
	now := time.Date(2026, 10, 28, 9, 0, 0, 0, time.UTC)
	h := ListenApp(StartConfig{Einkauf: l, Papierkorb: &papierkorb.Korb{Dir: t.TempDir(), Now: func() time.Time { return now }}, Loc: berlin(t)})
	ben := func(w http.ResponseWriter, r *http.Request, _ string) { h(w, r, "ben") }
	ruf := func(wer appSeite, body string, want int) fdAntwort {
		t.Helper()
		var a fdAntwort
		if code, roh := appRuf(t, wer, "/napi/listen", body, "", &a); code != want {
			t.Fatalf("%s → %d %s", body, code, roh)
		}
		return a
	}
	if s := kartenText(ruf(h, "", 200)); s != "# \nEinkauf: Für den Haushalt · 0 offen\n" {
		t.Errorf("at first:\n%s", s)
	}
	ruf(h, `{"tun":"neu","name":"Baumarkt","wert":"haushalt"}`, 200)
	a := ruf(h, `{"tun":"neu","name":" Geschenke  für Ben ","wert":"mich"}`, 200)
	if s := kartenText(a); a.Satz != saysListMade || !strings.Contains(s, "Baumarkt: Für den Haushalt · 0 offen [Liste löschen]") || !strings.Contains(s, "Geschenke für Ben: Nur für dich · 0 offen [Liste löschen]") {
		t.Errorf("%q:\n%s", a.Satz, s)
	}
	for body, code := range map[string]int{`{"tun":"neu","name":"Baumarkt"}`: 409, `{"tun":"neu","name":"  "}`: 400, `{"tun":"loeschen","name":"einkauf"}`: 400, `{"tun":"x"}`: 400, `{`: 400} {
		ruf(h, body, code)
	}
	if s := kartenText(ruf(ben, "", 200)); strings.Contains(s, "Geschenke") || !strings.Contains(s, "Baumarkt") {
		t.Errorf("ben sees:\n%s", s)
	}
	ruf(ben, `{"tun":"loeschen","name":"anna/liste-geschenke-fuer-ben"}`, 410)

	l.Andere(caldav.ListRef{Person: "anna", Slug: "liste-geschenke-fuer-ben"}).Dazu(context.Background(), []einkauf.Zeile{{Posten: einkauf.Parse("Buch")}})
	a = ruf(h, `{"tun":"loeschen","name":"anna/liste-geschenke-fuer-ben"}`, 200)
	if s := kartenText(a); a.Satz != saysListGone || !strings.Contains(s, "# Gelöscht, noch 30 Tage zurückzuholen\nGeschenke für Ben: 1 Zeile · bis 27.11. [Zurückholen]") {
		t.Fatalf("%q:\n%s", a.Satz, s)
	}
	id := a.Karten[1].Zeilen[0].Knoepfe[0].Name
	if len(ruf(ben, "", 200).Karten) != 1 {
		t.Error("ben sees what anna deleted")
	}
	ruf(ben, `{"tun":"zurueckholen","name":"`+id+`"}`, 409)
	if s := kartenText(ruf(h, `{"tun":"zurueckholen","name":"`+id+`"}`, 200)); !strings.Contains(s, "Geschenke für Ben: Nur für dich · 1 offen") {
		t.Errorf("back:\n%s", s)
	}
	dav.Close()
	ruf(h, "", 503)
}

// A music wish in the app: where it is to be had, and its steps to the end.
func TestWunschApp(t *testing.T) {
	l, _ := shoppingList(t)
	l.Changed = nil
	w := &einkauf.Wuensche{Listen: l, Dir: t.TempDir(), MB: fundFake{musicbrainz.Fund{Gefunden: true, Album: "Was mich umbringt", Datum: "2099-04-09", Kommt: true, Label: "Problembär",
		Links: []musicbrainz.Link{{Wo: "Bandcamp", Was: "Platte und Download", URL: "https://problembaer.bandcamp.com/"}}}}}
	w.Wuenschen(context.Background(), merken.Lied{Kuenstler: "Wanda", Titel: "Salbei", Link: "https://youtube.com/watch?v=x"}, "anna")
	items, _ := l.Andere(einkauf.MusikListe).Lesen(context.Background())
	uid := items[0].UID
	for i := 0; i < 400 && (w.Stand(uid).Fund == nil || w.Stand(uid).Sucht); i++ {
		time.Sleep(5 * time.Millisecond)
	}
	h := WunschApp(StartConfig{Einkauf: l, Wuensche: w})
	ruf := func(ziel, tun string, want int) (string, string) {
		t.Helper()
		var a fdAntwort
		body := ""
		if tun != "" {
			body = `{"tun":"` + tun + `","name":"` + ziel + `"}`
		}
		if code, roh := appRuf(t, h, "/napi/wunsch?name="+ziel, body, "", &a); code != want {
			t.Fatalf("%s %s → %d %s", ziel, tun, code, roh)
		}
		return a.Satz, kartenText(a)
	}
	hat := func(s string, want ...string) {
		t.Helper()
		for _, x := range want {
			if !strings.Contains(s, x) {
				t.Errorf("lacks %q:\n%s", x, s)
			}
		}
	}
	_, s := ruf(uid, "", 200)
	hat(s, "Wanda – Salbei: Erscheint am 09.04.2099 auf „Was mich umbringt“: vorbestellen · Label Problembär [Bestellt: Platte mit Download] [Bestellt: nur die Datei] [Neu suchen] [Abhaken]",
		"# Hier gibt es das\nBandcamp: Platte und Download [Öffnen]\nAnhören: ", "# Selbst suchen\nBandcamp: ")
	satz, s := ruf(uid, "bestellt-lp", 200)
	hat(satz, "ist bestellt, als Platte mit Download")
	hat(s, "Platte mit Download. [Datei ist da] [Platte ist da]")
	_, s = ruf(uid, "datei", 200)
	hat(s, "die Platte unterwegs seit")
	if strings.Contains(s, "[Datei ist da]") {
		t.Error("the file asked for again")
	}
	ruf(uid, "wantlist", 409) // no Discogs of anna's
	ruf(uid, "x", 400)
	ruf("gibtsnicht", "", 410)
	ruf("gibtsnicht", "platte", 410)
	_, s = ruf(uid, "platte", 200)
	hat(s, "Wanda – Salbei: Ist da und abgehakt.")
}
