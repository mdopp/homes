package pages

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/notify"
	"github.com/mdopp/homes/internal/notify/notifyfake"
	"github.com/mdopp/homes/internal/warten"
)

const keinKeks = "x=1" // a browser that signed in nowhere

// Ohne Namen zeigt und schaltet der Link nichts, er fragt danach.
func TestGastSagtErstSeinenNamen(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	h, fremd := Gast(cfg), map[string]string{"Cookie": keinKeks, "Accept-Language": "de"}
	rec := gastReq(t, h, "GET", GastPrefix+token, zuhauseIP, nil, fremd)
	_, body, _ := strings.Cut(rec.Body.String(), "<h1>")
	mustContain(t, body, "Wie heißt du?", "lassen dich rein")
	mustNotContain(t, body, "Küchenlicht", "Oma")
	rec = gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, url.Values{"geraet": {"light.flur"}, "tun": {"light.turn_on"}}, fremd)
	if rec.Code != http.StatusBadRequest || len(fake.Calls()) != 0 {
		t.Errorf("a switch without a name: %d %v", rec.Code, calls(fake))
	}
	fremd["Sec-Fetch-Site"] = "cross-site"
	if rec = gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, url.Values{"name": {"Paul"}}, fremd); rec.Code != http.StatusForbidden {
		t.Errorf("signed in by another site: %d", rec.Code)
	}
}

// Wer seinen Namen gesagt hat, wartet: er sieht und schaltet nichts, bis ein
// Admin unter „Für dich“ (Handy oder Seite) oder in der Liste Ja sagt.
func TestGastWartetAufDasJa(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	cfg.Wartet = &warten.Quellen{Gaeste: cfg.Gaeste, HomesURL: "https://www.box.test"}
	nf := notifyfake.New("k")
	defer nf.Close()
	cfg.Notify, cfg.PublicURL = &notify.Client{URL: nf.URL(), Key: nf.Key}, "https://www.box.test"
	h := Gast(cfg)
	frage := func(name string) (keks, wer string) {
		rec := gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, url.Values{"name": {name}}, map[string]string{"Cookie": keinKeks})
		c := rec.Result().Cookies()[0]
		e, p, _ := cfg.Gaeste.Gast(c.Value)
		return c.Name + "=" + c.Value, e.ID + "." + p.ID
	}
	schalten := url.Values{"geraet": {"light.flur"}, "tun": {"light.turn_on"}}
	mia, wer := frage("Mia")
	for range 100 { // sent beside the answer
		if len(nf.Sent()) > 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if s := strings.Join(nf.Sent(), "|"); !strings.Contains(s, "anna") || !strings.Contains(s, "Mia möchte als Gast") || !strings.Contains(s, "https://www.box.test/fuer-dich") {
		t.Errorf("who invited is told: %q", s)
	}
	for _, m := range []string{"GET", "POST"} {
		body := gastReq(t, h, m, GastPrefix+token, zuhauseIP, schalten, map[string]string{"Cookie": mia, "Accept-Language": "de"}).Body.String()
		mustContain(t, body, "Hallo Mia", "Deine Gastgeber lassen dich gleich rein.", "http-equiv=refresh")
		mustNotContain(t, body, "Küchenlicht")
	}
	if len(fake.Calls()) != 0 {
		t.Fatalf("switched before the yes: %v", calls(fake))
	}
	_, seite, _ := familyPageAs(t, FuerDich, cfg, "GET", warten.Pfad, "anna", "admins")
	mustContain(t, seite, "Mia möchte als Gast rein", ">Reinlassen<", ">Ablehnen<")
	if _, ben, _ := familyPageAs(t, FuerDich, cfg, "GET", warten.Pfad, "ben", "family"); strings.Contains(ben, "Mia") {
		t.Error("someone who is no admin sees the question")
	}
	if rec := fuerDichPost(cfg, "ben", "family", url.Values{"tun": {"herein"}, "name": {wer}}); rec.Code != http.StatusForbidden {
		t.Errorf("no admin lets a guest in: %d", rec.Code)
	}
	fuerDichPost(cfg, "anna", "admins", url.Values{"tun": {"herein"}, "name": {wer}})
	if rec := gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, schalten, map[string]string{"Cookie": mia}); rec.Code != http.StatusSeeOther || len(fake.Calls()) != 1 {
		t.Errorf("after the yes: %d %v", rec.Code, calls(fake))
	}
	kai, wer := frage("Kai")
	mustContain(t, gaesteReq(t, Gaeste(cfg), "GET", nil, "admins").Body.String(), "→ Kai", "möchte rein, seit")
	mustContain(t, gaesteReq(t, Gaeste(cfg), "POST", url.Values{"tun": {"hinaus"}, "geraet": {wer}}, "admins").Body.String(), "Kai ist draußen.")
	if rec := gastReq(t, h, "GET", GastPrefix+token, zuhauseIP, nil, map[string]string{"Cookie": kai}); rec.Code != http.StatusForbidden {
		t.Errorf("refused: %d", rec.Code)
	}
	if s := cfg.Wartet.Fuer(t.Context(), "de", "anna", true); s.Anzahl != 0 {
		t.Errorf("still waits: %+v", s)
	}
}

// Die Liste nennt, wer sich wann angemeldet hat; „Rauswerfen“ gilt sofort; mit
// einem neuen QR-Code bleibt, wer drin ist.
func TestGaesteRauswerfen(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	h, liste := Gast(cfg), Gaeste(cfg)
	oma := gastKekse[token]
	paul := gastDazu(t, cfg, token, "Paul <b>")
	page := gaesteReq(t, liste, "GET", nil, "admins").Body.String()
	mustContain(t, page, "→ Oma", "→ Paul &lt;b&gt;", "angemeldet am", ">Rauswerfen<", "Neuer QR-Code")
	alle, _ := cfg.Gaeste.Alle()
	e := alle[0]
	if rec := gaesteReq(t, liste, "POST", url.Values{"tun": {"hinaus"}, "geraet": {e.ID + "." + e.Leute[1].ID}}, "family"); rec.Code != http.StatusForbidden {
		t.Errorf("not an admin: %d", rec.Code)
	}
	mustContain(t, gaesteReq(t, liste, "POST", url.Values{"tun": {"hinaus"}, "geraet": {e.ID + "." + e.Leute[1].ID}}, "admins").Body.String(), "ist draußen.", "rausgeworfen am")
	schalten := url.Values{"geraet": {"light.flur"}, "tun": {"light.turn_on"}}
	rec := gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, schalten, map[string]string{"Cookie": paul})
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "Du hast hier keinen Zugang.") || len(fake.Calls()) != 0 {
		t.Errorf("Paul still switches: %d %v", rec.Code, calls(fake))
	}
	m := gastLinkRE.FindStringSubmatch(gaesteReq(t, liste, "POST", url.Values{"tun": {"neuer"}, "geraet": {e.ID}}, "admins").Body.String())
	if m == nil {
		t.Fatal("no new link")
	}
	if rec = gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, schalten, map[string]string{"Cookie": oma}); rec.Code != http.StatusSeeOther {
		t.Errorf("Oma is out with the old link: %d", rec.Code)
	}
	gastDazu(t, cfg, strings.TrimPrefix(m[1], "https://www.box.test/gast/"), "Lena")
}

// gastDazu is gastDrin for one more browser on the same link.
func gastDazu(t *testing.T, cfg StartConfig, token, name string) string {
	t.Helper()
	alt := gastKekse[token]
	delete(gastKekse, token)
	defer func() { gastKekse[token] = alt }()
	return gastDrin(t, cfg, token, name)
}

// Die App bietet die Seite nur einem Android-Handy an, und sagt, für wen sie ist.
func TestGastSiehtDieApp(t *testing.T) {
	_, cfg, token := gastHaus(t)
	for ua, da := range map[string]bool{"Mozilla/5.0 (Linux; Android 16)": true, "Mozilla/5.0 (iPhone)": false} {
		body := gastReq(t, Gast(cfg), "GET", GastPrefix+token, zuhauseIP, nil, map[string]string{"User-Agent": ua, "Accept-Language": "de"}).Body.String()
		if strings.Contains(body, "app-release.apk") != da {
			t.Errorf("%s: the app offered: %v", ua, !da)
		}
	}
}
