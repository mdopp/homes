package pages

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const keinKeks = "x=1" // a browser that signed in nowhere

// Ohne Namen zeigt und schaltet der Link nichts, er fragt danach.
func TestGastSagtErstSeinenNamen(t *testing.T) {
	fake, cfg, token := gastHaus(t)
	h, fremd := Gast(cfg), map[string]string{"Cookie": keinKeks, "Accept-Language": "de"}
	rec := gastReq(t, h, "GET", GastPrefix+token, zuhauseIP, nil, fremd)
	_, body, _ := strings.Cut(rec.Body.String(), "<h1>")
	mustContain(t, body, "Wie heißt du?", "wer hier Licht und Geräte schaltet")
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

// Die Liste nennt, wer sich wann angemeldet hat; „Rauswerfen“ gilt sofort, der
// alte Link nimmt niemanden mehr, ein neuer QR-Code schon, und wer drin ist, bleibt.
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
	mustContain(t, gaesteReq(t, liste, "POST", url.Values{"tun": {"hinaus"}, "geraet": {e.ID + "." + e.Leute[1].ID}}, "admins").Body.String(), "ist raus", "rausgeworfen am", "nimmt niemand Neuen an")
	schalten := url.Values{"geraet": {"light.flur"}, "tun": {"light.turn_on"}}
	rec := gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, schalten, map[string]string{"Cookie": paul})
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "Dein Zugang ist beendet.") || len(fake.Calls()) != 0 {
		t.Errorf("Paul still switches: %d %v", rec.Code, calls(fake))
	}
	rec = gastReq(t, h, "POST", GastPrefix+token, zuhauseIP, url.Values{"name": {"Peter"}}, map[string]string{"Cookie": keinKeks})
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "nimmt niemand Neuen mehr an") {
		t.Errorf("back in under another name: %d", rec.Code)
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
