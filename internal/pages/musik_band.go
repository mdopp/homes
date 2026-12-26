package pages

import (
	"context"
	"hash/fnv"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/mdopp/homes/internal/merken"
	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// MixBildPath is a band's picture out of the household's music, by the
// item's id in Jellyfin (?i=); only one that shows a band there.
const MixBildPath = MixPath + "/bild"

// mixFarben are the grounds of the initials that stand for a band without a
// picture: its picture, not the page's look (scripts/farben-erlaubt.txt).
var mixFarben = []string{"#7c5cbf", "#c0563f", "#3f7fc0", "#3f9d72", "#b8892e", "#a8457d", "#4a8f9a", "#6b7d38"}

// mixStyle is the look the owner chose as a sketch (2026-12-25).
const mixStyle = `<style>.mf-bild{display:grid;place-items:center;overflow:hidden;flex:none;width:56px;height:56px;border-radius:var(--radius-s);background:linear-gradient(140deg,var(--f),#1a1a22);color:#fff;font-weight:700}.mf-bild img{width:100%;height:100%;object-fit:cover}
.mf-wahl{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:16px 8px;margin:20px 0 0}.mf-wahl form{margin:0;min-width:0}.mf-wahl button{display:block;position:relative;width:100%;height:auto;min-height:0;padding:4px 0;border:0;border-radius:var(--radius-m);background:none;color:var(--ink);font-weight:400;font-size:.88rem;line-height:1.25;opacity:1}
.mf-wahl .mf-bild{width:92px;height:92px;margin:0 auto 9px;border-radius:50%;font-size:1.7rem}.mf-wahl .mf-name{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;width:100%;overflow:hidden;white-space:normal;overflow-wrap:anywhere}.mf-wahl button[aria-checked=true] .mf-bild{box-shadow:0 0 0 3px var(--bg),0 0 0 6px var(--ok)}
.mf-wahl button[aria-checked=true]::after{content:"✓"/"";position:absolute;top:0;left:calc(50% + 24px);width:26px;height:26px;border-radius:50%;background:var(--ok);color:var(--bg);font-weight:700;line-height:26px;text-align:center}
.mf-suche{display:flex;gap:8px;margin:14px 0 0}.mf-suche input{flex:1;width:auto;min-width:0}.mf-mitte{margin:18px 0 0;text-align:center}.mf-mitte a{display:inline-flex;align-items:center;min-height:44px;font-weight:600;text-decoration:none}.mf-mitte button{background:none;color:var(--accent)}
.mf-fertig{position:sticky;bottom:12px;margin:18px 0 0}.mf-fertig button,.mf-haupt button{width:100%;min-height:52px;border-radius:var(--radius-m);background:var(--accent);color:var(--accent-ink);font-size:1rem;font-weight:600}
.mf-mix{margin:14px 0 0;padding:0 14px;border:1px solid var(--edge);border-radius:var(--radius-m);background:var(--card)}.mf-mix.mf-an{border-color:var(--ok)}.mf-mix summary{display:flex;align-items:center;gap:14px;padding:14px 0;list-style:none}.mf-mix summary::-webkit-details-marker{display:none}.mf-mix summary::after{content:"›";font-size:1.5rem;color:var(--muted)}.mf-mix[open] summary::after{transform:rotate(90deg)}
.mf-vier{display:grid;grid-template-columns:40px 40px;flex:none;border-radius:var(--radius-s);overflow:hidden}.mf-vier .mf-bild{width:40px;height:40px;border-radius:0;font-size:.8rem}.mf-was{flex:1;min-width:0}.mf-was b{display:block;font-weight:600;overflow-wrap:anywhere}.mf-was small{display:block;margin-top:2px;color:var(--muted);font-size:.82rem;line-height:1.35}
.mf-titel{margin:26px 2px 8px;color:var(--muted);font-size:.95rem;font-weight:500}.mf-reihe{display:flex;align-items:center;gap:12px;margin:0 0 8px;padding:10px;border-radius:var(--radius-m);background:var(--card);color:var(--ink);text-decoration:none}a.mf-reihe::after{content:"›";padding:0 6px;font-size:1.5rem;color:var(--muted)}.mf-mix .mf-reihe{margin:0;padding:8px 0;border-radius:0;border-top:1px solid var(--line)}.mf-mix .mf-reihe .mf-bild{width:40px;height:40px;border-radius:var(--radius-s);font-size:.8rem}
.mf-tun{display:flex;flex-wrap:wrap;align-items:center;gap:8px;margin:0 0 12px}.mf-tun form{margin:0}.mf-mehr summary{min-height:44px;color:var(--accent);font-weight:600;text-align:center;list-style:none}.mf-mehr[open] summary{display:none}
.mf-kopf{text-align:center}.mf-kopf .mf-bild{width:150px;height:150px;margin:8px auto 16px;border-radius:var(--radius-m);font-size:3rem}.mf-kopf h1{margin:0}.mf-lieder{margin:0;padding:0;list-style:none}.mf-lieder li{display:flex;align-items:center;gap:12px;min-height:52px;border-top:1px solid var(--line)}.mf-lieder li:first-child{border-top:0}.mf-lieder .nr{width:1.2em;color:var(--muted)}.mf-lieder .was{flex:1;min-width:0}.mf-lieder form{margin:0}.mf-lieder button{background:none;color:var(--accent);padding:0 4px;font-weight:600}
.mf-zwei{display:flex;gap:10px;margin:22px 0 0}.mf-zwei form{flex:1;margin:0}.mf-zwei button{width:100%;min-height:50px;border:1px solid var(--edge);border-radius:var(--radius-m);background:var(--card);color:var(--ink)}
.mf-verlauf{margin:14px 0 0;padding:4px 14px;border:1px solid var(--edge);border-radius:var(--radius-m);background:var(--card)}.mf-verlauf summary{display:flex;align-items:center;min-height:44px;color:var(--accent);font-weight:600;list-style:none;cursor:pointer}.mf-verlauf summary::after{content:"+"/"";margin-left:auto;font-size:1.3rem}.mf-verlauf[open] summary::after{content:"−"/""}
.mf-verlauf form{margin:0 0 12px}.mf-verlauf .knopf{position:relative;display:flex;align-items:center;justify-content:center;min-height:48px;border-radius:var(--radius-m);background:var(--accent);color:var(--accent-ink);font-weight:600;cursor:pointer}.mf-verlauf .knopf input{position:absolute;inset:0;width:100%;opacity:0;cursor:pointer}.mf-verlauf .knopf:focus-within{outline:2px solid var(--ink);outline-offset:2px}.mf-verlauf p[role=alert]{color:var(--bad)}
div.mf-verlauf{display:flex;align-items:center;gap:10px}div.mf-verlauf p{flex:1;margin:0}div.mf-verlauf form{margin:0}</style>`

// mixBild is a band's picture, or its initials on a ground of its own.
func mixBild(bild, name string) string {
	h := fnv.New32a()
	h.Write([]byte(name))
	inhalt := ""
	if bild != "" {
		inhalt = `<img src="` + MixBildPath + `?i=` + url.QueryEscape(bild) + `" alt="" loading=lazy>`
	} else {
		for _, w := range strings.Fields(strings.TrimPrefix(name, "The ")) {
			if r := []rune(w)[0]; (unicode.IsLetter(r) || unicode.IsDigit(r)) && len([]rune(inhalt)) < 2 {
				inhalt += string(unicode.ToUpper(r))
			}
		}
		inhalt = html.EscapeString(inhalt)
	}
	return `<span class=mf-bild aria-hidden=true style="--f:` + mixFarben[h.Sum32()%uint32(len(mixFarben))] + `">` + inhalt + `</span>`
}

// mixBildZeigen answers MixBildPath.
func mixBildZeigen(w http.ResponseWriter, r *http.Request, cfg StartConfig) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	b, err := cfg.Mix.Bild(ctx, r.URL.Query().Get("i"))
	if ct := http.DetectContentType(b); err == nil && r.Header.Get("Remote-User") != "" && strings.HasPrefix(ct, "image/") {
		w.Header().Set("Content-Type", ct)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "private, max-age=86400")
		w.Write(b)
		return
	}
	http.NotFound(w, r)
}

// weil says why a band is suggested.
func weil(v mix.Vorschlag) string {
	if len(v.Weil) == 1 {
		return "weil du " + v.Weil[0] + " magst"
	}
	return "weil du " + v.Weil[0] + " und " + v.Weil[1] + " magst"
}

// mixVorschlaege are „Habt ihr schon“ and „Neu für dich“, four of each, the others folded.
func mixVorschlaege(ctx context.Context, cfg StartConfig, st mix.Stand, bild func(string) string) string {
	da, neu, err := cfg.Mix.Vorschlaege(ctx, st)
	if err != nil {
		protokoll.Printf("homes: mix: suggestions: %v", err)
		return ""
	}
	var b strings.Builder
	for _, g := range []struct {
		titel string
		vs    []mix.Vorschlag
	}{{"Habt ihr schon", da}, {"Neu für dich", neu}} {
		if len(g.vs) == 0 {
			continue
		}
		b.WriteString(`<h2 class=mf-titel>` + g.titel + `</h2>`)
		for i, v := range g.vs {
			if i == 4 {
				b.WriteString(`<details class=mf-mehr><summary>Mehr zeigen</summary>`)
			}
			b.WriteString(`<a class=mf-reihe href="` + mixBandLink(v.MBID) + `">` + mixBild(bild(v.Name), v.Name) + `<span class=mf-was><b>` + html.EscapeString(v.Name) + `</b><small>` + html.EscapeString(weil(v)) + `</small></span></a>`)
		}
		if len(g.vs) > 4 {
			b.WriteString(`</details>`)
		}
	}
	return b.String()
}

func mixBandLink(mbid string) string { return MixPath + "?band=" + url.QueryEscape(mbid) }

// mixBand answers a suggested band's page (?band=) and its POSTs:
// tun=wunsch, tun=ja, tun=nein; false when the band is none of the person's.
func mixBand(w http.ResponseWriter, r *http.Request, cfg StartConfig, person string) bool {
	ctx, cancel := context.WithTimeout(r.Context(), mixWait)
	defer cancel()
	st, err := cfg.Mix.Von(person)
	if err != nil {
		return false
	}
	v, ok := cfg.Mix.Einer(ctx, st, r.URL.Query().Get("band"))
	if !ok {
		return false
	}
	kurz, fertig := context.WithTimeout(ctx, 12*time.Second)
	defer fertig()
	lieder, err := cfg.Mix.Lieder(kurz, v.MBID)
	if err != nil {
		protokoll.Printf("homes: mix: a band's songs: %v", err)
	}
	done, problem := "", ""
	if r.Method == http.MethodPost {
		switch tun := r.PostForm.Get("tun"); tun {
		case "ja", "nein":
			if err := cfg.Mix.Urteil(ctx, person, v, tun == "ja"); err != nil {
				protokoll.Printf("homes: mix: %s judges a band: %v", person, err)
				problem = saysMixSpeich
				break
			}
			said := "Gemerkt: " + v.Name + " kommt nicht mehr."
			if tun == "ja" {
				said = "Gemerkt: mehr wie " + v.Name + ", ab dem nächsten Mix."
			}
			writeMix(w, r, cfg, http.StatusOK, said, "")
			return true
		case "wunsch":
			titel := r.PostForm.Get("titel")
			if cfg.Wuensche == nil || !slices.Contains(lieder, titel) {
				problem = saysMixWunsch
				break
			}
			g, err := cfg.Wuensche.Wuenschen(ctx, merken.Lied{Kuenstler: v.Name, Titel: titel}, person)
			if err != nil {
				protokoll.Printf("homes: mix: %s wishes a song: %v", person, err)
				problem = saysMixWunsch
				break
			}
			done = g.Satz
		default:
			return false
		}
	}
	form := func(tun, titel, wort, laeuft string) string {
		return `<form method=post action="` + mixBandLink(v.MBID) + `"><input type=hidden name=tun value=` + tun + `><input type=hidden name=titel value="` + html.EscapeString(titel) + `"><button data-laeuft="` + laeuft + `">` + wort + `</button></form>`
	}
	b := familyHead(r, cfg, texte.Von(r).T("bereich.musikmix"))
	b.WriteString(mixStyle + `<div class=mf-kopf>` + mixBild(cfg.Mix.Bilder(ctx)(v.Name), v.Name) + `<h1>` + html.EscapeString(v.Name) + `</h1><p class=k>Passt zu ` + html.EscapeString(strings.Join(v.Weil[:min(2, len(v.Weil))], " und ")) + `</p></div>` + gesagt(done, problem))
	if v.Da {
		b.WriteString(`<p class="k mf-mitte">Habt ihr schon in eurer Sammlung.</p>`)
	}
	if len(lieder) > 0 {
		b.WriteString(`<h2 class=mf-titel>Am meisten gehört</h2><ol class=mf-lieder>`)
		for i, l := range lieder {
			b.WriteString(`<li><span class=nr>` + strconv.Itoa(i+1) + `</span><span class=was>` + html.EscapeString(l) + `</span>`)
			if !v.Da && cfg.Wuensche != nil {
				b.WriteString(form("wunsch", l, "+ Wunsch", "Merkt …"))
			}
			b.WriteString(`</li>`)
		}
		b.WriteString(`</ol>`)
	} else {
		b.WriteString(`<p class="k mf-mitte">Ihre Lieder lassen sich gerade nicht nachschlagen. Versuch es in einer Minute noch einmal.</p>`)
	}
	b.WriteString(`<div class=mf-zwei>` + form("ja", "", "Mehr davon", "Merkt …") + form("nein", "", "Nicht meins", "Merkt …") + `</div><p class=mf-mitte><a href="` + MixPath + `">Zurück zu Musik für dich</a></p>`)
	writePage(w, http.StatusOK, b)
	return true
}
