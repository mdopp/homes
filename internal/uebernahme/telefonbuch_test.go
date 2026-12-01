package uebernahme

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/kontaktantwort"
)

// telefonbuchPaket is the archive's packet (archiv apps/archiv/telefonbuch.go), for the tests.
type telefonbuchPaket struct {
	Person string             `json:"person"`
	Am     time.Time          `json:"am"`
	Nonce  string             `json:"nonce"`
	Zeilen []TelefonbuchZeile `json:"zeilen"`
}

func signierenTelefonbuch(secret string, p telefonbuchPaket) (d, s string) {
	b, _ := json.Marshal(p)
	d = base64.RawURLEncoding.EncodeToString(b)
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("archiv-telefonbuch-1." + d))
	return d, base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

type telefonbuchTest struct {
	t        *Telefonbuch
	an       *kontaktantwort.Store
	jetzt    time.Time
	nonces   int
	gemeldet []string // whose corrections the store told (the live korrektur frame's source)
}

func neuesTelefonbuch(t *testing.T) *telefonbuchTest {
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	karte := func(buch, uid, fn, extra string) {
		dav.Put(buch+uid+".vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:"+uid+"\r\nFN:"+fn+"\r\n"+extra+"END:VCARD\r\n")
	}
	for _, b := range []string{"/anna/handy-kontakte/", "/ben/handy-kontakte/", "/admin/handy-kontakte/", "/homes/haushalt-kontakte/"} {
		dav.AddAddressBook(b, "Kontakte")
	}
	karte("/anna/handy-kontakte/", "t1", "Thomas Müller", "N:Müller;Thomas;;;\r\nCATEGORIES:Firma2\r\n")
	karte("/anna/handy-kontakte/", "l1", "Lena Berg", "N:Berg;Lena;;;\r\n")
	karte("/anna/handy-kontakte/", "p1", "Paul Weber", "N:Weber;Paul;;;Kita\r\nRELATED;TYPE=x-referred-by;VALUE=text:Lena Berg\r\n")
	karte("/ben/handy-kontakte/", "b1", "Bens Freund", "N:Freund;Bens;;;\r\n")
	karte("/admin/handy-kontakte/", "a1", "Admins Kollegin", "N:Kollegin;Admins;;;\r\n")
	karte("/homes/haushalt-kontakte/", "h1", "Oma Hilde", "")
	tt := &telefonbuchTest{an: &kontaktantwort.Store{Path: filepath.Join(t.TempDir(), kontaktantwort.Datei)}, jetzt: jetzt}
	tt.an.Beobachten(func(f kontaktantwort.Frage) { tt.gemeldet = append(tt.gemeldet, f.Wer) })
	tt.t = &Telefonbuch{Geheim: map[string]string{"anna": "anna-geheim", "ben": "ben-geheim", "admin": "admin-geheim"},
		Kontakte: &caldav.Client{URL: dav.URL, User: "homes", Password: "pw", Loc: time.UTC}, Handy: tt.an,
		Now: func() time.Time { return tt.jetzt }, Seit: jetzt.Add(-time.Hour)}
	return tt
}

func (tt *telefonbuchTest) paket(person string, zs ...TelefonbuchZeile) telefonbuchPaket {
	tt.nonces++
	return telefonbuchPaket{Person: person, Am: tt.jetzt, Nonce: strings.Repeat("t", 15) + string(rune('a'+tt.nonces)), Zeilen: zs}
}

// post sends p signed with secret; the code and the lines' stands, in order.
func (tt *telefonbuchTest) post(t *testing.T, secret string, p telefonbuchPaket, hdr ...string) (int, []string) {
	d, s := signierenTelefonbuch(secret, p)
	req := httptest.NewRequest("POST", TelefonbuchPfad, strings.NewReader(url.Values{"d": {d}, "s": {s}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	tt.t.ServeHTTP(rec, req)
	var a struct {
		OK     bool               `json:"ok"`
		Zeilen []TelefonbuchStand `json:"zeilen"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil || a.OK != (rec.Code == http.StatusOK) {
		t.Fatalf("answer: %d %s", rec.Code, rec.Body)
	}
	var st []string
	for i, z := range a.Zeilen {
		if z.UID != p.Zeilen[i].UID || z.Art != p.Zeilen[i].Art {
			t.Fatalf("line %d answered as %+v", i, z)
		}
		st = append(st, z.Stand)
	}
	return rec.Code, st
}

// waits is what waits for wer's phones, "uid art vorher>nachher" each.
func (tt *telefonbuchTest) waits(wer string) []string {
	var out []string
	for _, f := range tt.an.FuersHandy(wer) {
		for _, a := range f.Aenderungen {
			if a.Art == kontaktantwort.ArtName && a.NachherTeile != nil { // a Zusatz is the name's suffix (Namen-Entwurf 2026-11-30)
				out = append(out, f.UID+" zusatz "+a.VorherTeile.Suffix+">"+a.NachherTeile.Suffix)
				continue
			}
			out = append(out, f.UID+" "+a.Art+" "+a.Vorher+">"+a.Nachher)
		}
	}
	return out
}

func zeile(uid, art, vorher, nachher string) TelefonbuchZeile {
	return TelefonbuchZeile{UID: uid, Name: "egal", Art: art, Vorher: vorher, Nachher: nachher}
}

// Each archive writes only its own person's own phone contacts, for that person's phones: anna's
// archive with ben's or a household card's UID is weg and keeps nothing; ben's packet signed with
// anna's secret is refused; the admin (not the owner) gets only the admin's own; and the store
// tells only of the signing person's corrections (the live korrektur frame goes to their devices).
func TestTelefonbuchPerPerson(t *testing.T) {
	tt := neuesTelefonbuch(t)
	if code, st := tt.post(t, "anna-geheim", tt.paket("anna", zeile("b1", "gruppe", "", "Kita"), zeile("h1", "gruppe", "", "Kita"), zeile("a1", "zusatz", "", "Kita"))); code != 200 || strings.Join(st, " ") != "weg weg weg" {
		t.Fatalf("anna with others' cards: %d %v", code, st)
	}
	if code, _ := tt.post(t, "anna-geheim", tt.paket("ben", zeile("b1", "gruppe", "", "Kita"))); code != http.StatusUnauthorized {
		t.Fatalf("ben's packet with anna's secret: %d", code)
	}
	if code, st := tt.post(t, "admin-geheim", tt.paket("admin", zeile("a1", "zusatz", "", "Arbeit"), zeile("t1", "zusatz", "", "Arbeit"))); code != 200 || strings.Join(st, " ") != "angenommen weg" {
		t.Fatalf("the admin: %d %v", code, st)
	}
	if code, st := tt.post(t, "anna-geheim", tt.paket("anna", zeile("t1", "gruppe", "", "Kita"), zeile("t1", "zusatz", "", "Kita"), zeile("unbekannt", "gruppe", "", "Kita"))); code != 200 || strings.Join(st, " ") != "angenommen angenommen weg" {
		t.Fatalf("anna's own: %d %v", code, st)
	}
	if got := strings.Join(tt.waits("anna"), ","); got != "t1 gruppe >Kita,t1 zusatz >Kita" {
		t.Errorf("anna's phones: %s", got)
	}
	if got := strings.Join(tt.waits("admin"), ","); got != "a1 zusatz >Arbeit" || len(tt.waits("ben")) != 0 {
		t.Errorf("the admin's: %s, ben's: %v", got, tt.waits("ben"))
	}
	if got := strings.Join(tt.gemeldet, " "); got != "admin anna" {
		t.Errorf("told for: %s", got)
	}
}

// Anything that came through the public route, not a POST, a forged, stale, future or replayed
// packet, one from before Homes started, too many lines, a body over 64 KiB: refused, nothing kept.
func TestTelefonbuchAbgewiesen(t *testing.T) {
	tt := neuesTelefonbuch(t)
	gut := zeile("t1", "gruppe", "", "Kita")
	for name, c := range map[string]struct {
		secret string
		p      telefonbuchPaket
		hdr    []string
		code   int
	}{
		"X-Homes-Proxy":    {"anna-geheim", tt.paket("anna", gut), []string{"X-Homes-Proxy", "1"}, http.StatusForbidden},
		"X-Forwarded-For":  {"anna-geheim", tt.paket("anna", gut), []string{"X-Forwarded-For", "203.0.113.9"}, http.StatusForbidden},
		"X-Forwarded-Host": {"anna-geheim", tt.paket("anna", gut), []string{"X-Forwarded-Host", "www.box.test"}, http.StatusForbidden},
		"Remote-User":      {"anna-geheim", tt.paket("anna", gut), []string{"Remote-User", "anna"}, http.StatusForbidden},
		"forged":           {"rate-mal", tt.paket("anna", gut), nil, http.StatusUnauthorized},
		"uebernahme's":     {"anna-geheim", tt.paket("anna"), nil, http.StatusUnauthorized}, // no line
		"too many lines":   {"anna-geheim", tt.paket("anna", make([]TelefonbuchZeile, TelefonbuchZeilen+1)...), nil, http.StatusRequestEntityTooLarge},
	} {
		if code, _ := tt.post(t, c.secret, c.p, c.hdr...); code != c.code {
			t.Errorf("%s: %d", name, code)
		}
	}
	for name, am := range map[string]time.Time{"stale": jetzt.Add(-3 * time.Minute), "future": jetzt.Add(time.Minute)} {
		p := tt.paket("anna", gut)
		p.Am = am
		if code, _ := tt.post(t, "anna-geheim", p); code != http.StatusUnauthorized {
			t.Errorf("%s: %d", name, code)
		}
	}
	// signed for the relations' route (archiv-uebernahme-2.): not a phone-book packet
	b, _ := json.Marshal(tt.paket("anna", gut))
	d := base64.RawURLEncoding.EncodeToString(b)
	m := hmac.New(sha256.New, []byte("anna-geheim"))
	m.Write([]byte(version + d))
	for name, body := range map[string]string{
		"uebernahme's prefix": url.Values{"d": {d}, "s": {base64.RawURLEncoding.EncodeToString(m.Sum(nil))}}.Encode(),
		"over 64 KiB":         "d=" + strings.Repeat("a", 65<<10),
	} {
		req := httptest.NewRequest("POST", TelefonbuchPfad, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		if tt.t.ServeHTTP(rec, req); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	if tt.t.ServeHTTP(rec, httptest.NewRequest("GET", TelefonbuchPfad, nil)); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET: %d", rec.Code)
	}
	replay := tt.paket("anna", gut)
	if code, _ := tt.post(t, "anna-geheim", replay); code != 200 {
		t.Fatalf("good: %d", code)
	}
	if code, _ := tt.post(t, "anna-geheim", replay); code != http.StatusConflict {
		t.Errorf("replayed: %d", code)
	}
	tt.t.Seit = jetzt.Add(time.Second)
	if code, _ := tt.post(t, "anna-geheim", tt.paket("anna", zeile("l1", "gruppe", "", "Kita"))); code != http.StatusConflict {
		t.Errorf("made before Homes started: %d", code)
	}
	if got := tt.waits("anna"); len(got) != 1 {
		t.Errorf("a refused packet kept: %v", got)
	}
}

// Per kind: what the forms refuse is ungueltig, an Über must name one of the person's own other
// contacts, a vorher that is not the card's is geaendert, what the card has is schon, and a change
// of that kind waiting for the phone is wartet (another group is not).
func TestTelefonbuchJeArt(t *testing.T) {
	tt := neuesTelefonbuch(t)
	for _, c := range []struct {
		z    TelefonbuchZeile
		want string
	}{
		{zeile("p1", "ueber", "Lena Berg", "Bens Freund"), Ungueltig}, // ben's contact, not anna's
		{zeile("p1", "ueber", "Lena Berg", "Paul Weber"), Ungueltig},  // himself
		{zeile("p1", "ueber", "Lena Berg", "Lena Berg"), Schon},
		{zeile("p1", "ueber", "Kim", "Thomas Müller"), Geaendert},
		{zeile("p1", "zusatz", "Kita", strings.Repeat("x", 41)), Ungueltig},
		{zeile("p1", "zusatz", "Kita", "<b>Kita</b>"), Ungueltig},
		{zeile("p1", "zusatz", "", "Sport"), Geaendert},
		{zeile("p1", "zusatz", "Kita", "Kita"), Schon},
		{zeile("t1", "gruppe", "", strings.Repeat("g", 61)), Ungueltig},
		{zeile("t1", "gruppe", "", "Firma"), Ungueltig}, // Homes' own mark of a firm
		{zeile("t1", "gruppe", "A", "B"), Ungueltig},
		{zeile("t1", "gruppe", "", "Ki\nta"), Ungueltig},
		{zeile("t1", "gruppe", "", "firma2"), Schon},
		{zeile("t1", "gruppe", "Kita", ""), Geaendert}, // not on the card
		{zeile("t1", "name", "", "Tom"), Ungueltig},
	} {
		if code, st := tt.post(t, "anna-geheim", tt.paket("anna", c.z)); code != 200 || st[0] != c.want {
			t.Errorf("%+v: %d %v, want %s", c.z, code, st, c.want)
		}
	}
	if len(tt.waits("anna")) != 0 {
		t.Fatalf("kept: %v", tt.waits("anna"))
	}
	if _, st := tt.post(t, "anna-geheim", tt.paket("anna", zeile("l1", "ueber", "", "Thomas Müller"), zeile("l1", "gruppe", "", "Kita"), zeile("l1", "zusatz", "", "Kita"))); strings.Join(st, " ") != "angenommen angenommen angenommen" {
		t.Fatalf("lena: %v", st)
	}
	if fs := tt.an.FuersHandy("anna"); len(fs) != 1 || len(fs[0].Aenderungen) != 3 {
		t.Fatalf("one correction for the card: %+v", fs)
	}
	if _, st := tt.post(t, "anna-geheim", tt.paket("anna", zeile("l1", "ueber", "", "Paul Weber"), zeile("l1", "gruppe", "", "KITA"), zeile("l1", "gruppe", "", "Sport"), zeile("l1", "zusatz", "", "Sport"))); strings.Join(st, " ") != "wartet wartet angenommen wartet" {
		t.Fatalf("waiting: %v", st)
	}
}

// Rückgängig (owner 2026-11-29: the phone undoes it) is the line reversed: of a change still
// waiting or written by the phone it is taken without the card's check, so the phone writes it
// after the first; of one the phone did not write it is schon; with nothing sent it is an ordinary
// line, checked against the card.
func TestTelefonbuchRueckgaengig(t *testing.T) {
	tt := neuesTelefonbuch(t)
	hin := []TelefonbuchZeile{zeile("l1", "gruppe", "", "Kita"), zeile("l1", "ueber", "", "Thomas Müller")}
	if _, st := tt.post(t, "anna-geheim", tt.paket("anna", hin...)); strings.Join(st, " ") != "angenommen angenommen" {
		t.Fatalf("taken: %v", st)
	}
	if _, st := tt.post(t, "anna-geheim", tt.paket("anna", zeile("l1", "gruppe", "kita", ""), zeile("l1", "ueber", "Thomas Müller", ""))); strings.Join(st, " ") != "angenommen angenommen" {
		t.Fatalf("taken back while waiting: %v", st)
	}
	if got := strings.Join(tt.waits("anna"), ","); got != "l1 gruppe >Kita,l1 ueber >Thomas Müller,l1 gruppe kita>,l1 ueber Thomas Müller>" {
		t.Fatalf("the phone gets both, in order: %s", got)
	}
	fs := tt.an.FuersHandy("anna")
	tt.an.VomHandy(fs[0].ID, "anna", []int{0}, nil) // the group written, the Über not
	tt.an.VomHandy(fs[1].ID, "anna", []int{0, 1}, nil)
	if _, st := tt.post(t, "anna-geheim", tt.paket("anna", hin...)); strings.Join(st, " ") != "angenommen angenommen" {
		t.Fatalf("taken again, reverse of the written take-back: %v", st)
	}
	tt = neuesTelefonbuch(t)
	tt.post(t, "anna-geheim", tt.paket("anna", hin[1]))
	tt.an.VomHandy(tt.an.FuersHandy("anna")[0].ID, "anna", nil, nil) // the phone could not
	if _, st := tt.post(t, "anna-geheim", tt.paket("anna", zeile("l1", "ueber", "Thomas Müller", ""), zeile("p1", "ueber", "Lena Berg", ""))); strings.Join(st, " ") != "schon angenommen" {
		t.Fatalf("a take-back of what the phone never wrote, and one of nothing sent: %v", st)
	}
}
