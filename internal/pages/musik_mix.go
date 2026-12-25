package pages

import (
	"context"
	"errors"
	"html"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// MixPath is „Musik für dich“ (owner 2026-12-25), under Hören & Sehen: the
// person's mix of the household's own music, in their own Jellyfin account.
const MixPath = "/musik-fuer-dich"

const (
	saysMixWas    = "Homes mischt dir jeden Montag 40 Lieder aus eurer Sammlung: von deinen Bands, von ähnlichen und was du oft hörst."
	saysMixWahl   = "Tippe ein paar Bands an. Nach jeder kommen passendere dazu."
	saysMixFremd  = "Für ähnliche Bands fragt die Box bei MusicBrainz und ListenBrainz nach der Band, nie mit deinem Namen."
	saysMixOhne   = "Diese Band haben wir nicht gefunden. Schreib den Namen so, wie er auf dem Album steht."
	saysMixSuche  = "Die Bandsuche im Internet antwortet gerade nicht. Versuch es in einer Minute noch einmal."
	saysMixWunsch = "Der Wunsch ließ sich gerade nicht aufschreiben. Versuch es in ein paar Minuten noch einmal."
	saysMixLeer   = "Jellyfin hat gerade keine Bands gezeigt. Lade die Seite in ein paar Minuten neu."
	saysMixWo     = "Die Playlists liegen in deinem Jellyfin-Konto, nur du siehst sie. Symfonium zeigt sie nach dem nächsten Abgleich, wenn es dort Playlists vom Server übernimmt."
	saysMixAus    = "Dein Mix wird nicht mehr erneuert. Die Playlists bleiben, bis du sie in deiner Musik-App löschst."
	saysMixNichts = "Daraus wird noch kein Mix: Von diesen Bands und den ähnlichen ist zu wenig in eurer Sammlung. Tippe noch ein paar an."
	saysMixKonto  = "Du hast noch kein Konto in Jellyfin. Melde dich dort einmal an, dann geht es hier weiter."
	saysMixDown   = "Jellyfin hat gerade nicht geantwortet. Dein bisheriger Mix ist noch da. Versuch es in ein paar Minuten noch einmal."
	saysMixSpeich = "Dein Mix lässt sich gerade nicht lesen. Versuch es später noch einmal; hilft das nicht, sag dem Admin Bescheid."
	saysMixPerson = "Diese Seite mischt aus dem, was du hörst; dafür musst du angemeldet sein."
	mixWait       = 55 * time.Second // the page's script gives up after 60
)

// MusikMix is the page and its POSTs: tun=mischen, tun=aus, and those of
// „Was magst du?“ (mixWahl), which comes first and again with ?bands=1.
func MusikMix(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.Mix == nil || (r.URL.Path != MixPath && r.URL.Path != MixBildPath) {
			modulAus(w, r, cfg, "gesehen", MixPath)
			return
		}
		person := r.Header.Get("Remote-User")
		if r.URL.Path == MixBildPath {
			mixBildZeigen(w, r, cfg)
			return
		}
		if r.Method != http.MethodPost {
			if showOnly(w, r, "Musik für dich") {
				if person != "" && r.URL.Query().Has("band") && mixBand(w, r, cfg, person) {
					return
				}
				if st, err := cfg.Mix.Von(person); person != "" && err == nil && (!st.Gefragt || r.URL.Query().Has("bands")) {
					mixFragen(w, r, cfg, person, st)
					return
				}
				writeMix(w, r, cfg, http.StatusOK, "", "")
			}
			return
		}
		mixTun(w, r, cfg, person)
	}
}

// mixTun answers the page's POSTs.
func mixTun(w http.ResponseWriter, r *http.Request, cfg StartConfig, person string) {
	r.ParseForm()
	tun := r.PostForm.Get("tun")
	if person != "" && r.URL.Query().Has("band") && mixBand(w, r, cfg, person) {
		return
	}
	if person != "" && mixWahl(w, r, cfg, person, tun) {
		return
	}
	if person == "" || (tun != "mischen" && tun != "aus") {
		http.Error(w, "Das geht hier nicht.", http.StatusBadRequest)
		return
	}
	if tun == "aus" {
		if err := cfg.Mix.Aus(person); err != nil {
			protokoll.Printf("homes: mix: %s off: %v", person, err)
			writeMix(w, r, cfg, http.StatusServiceUnavailable, "", saysMixSpeich)
			return
		}
		writeMix(w, r, cfg, http.StatusOK, saysMixAus, "")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), mixWait)
	defer cancel()
	st, err := cfg.Mix.Mischen(ctx, person)
	switch {
	case errors.Is(err, mix.ErrNichts):
		writeWahl(w, r, cfg, http.StatusOK, "", saysMixNichts)
	case errors.Is(err, jellyfin.ErrNoUser):
		writeMix(w, r, cfg, http.StatusOK, "", saysMixKonto)
	case err != nil:
		protokoll.Printf("homes: mix: mixing for %s: %v", person, err)
		writeMix(w, r, cfg, http.StatusServiceUnavailable, "", saysMixDown)
	default:
		protokoll.Printf("homes: mix: mixed for %s, %d songs", person, len(st.Mix.Lieder))
		writeMix(w, r, cfg, http.StatusOK, "Fertig: "+strconv.Itoa(len(st.Mix.Lieder))+" Lieder. In deiner Musik-App heißt die Playlist „"+mix.NameMix+"“.", "")
	}
}

func writeMix(w http.ResponseWriter, r *http.Request, cfg StartConfig, code int, done, problem string) {
	titel := texte.Von(r).T("bereich.musikmix")
	b := familyHead(r, cfg, titel)
	b.WriteString(noteStyle + mixStyle + "<h1>" + html.EscapeString(titel) + "</h1>" + gesagt(done, problem))
	person := r.Header.Get("Remote-User")
	if person == "" {
		b.WriteString("<p class=k>" + saysMixPerson + "</p>")
		writePage(w, code, b)
		return
	}
	st, err := cfg.Mix.Von(person)
	if err != nil {
		protokoll.Printf("homes: mix: reading %s's: %v", person, err)
		if problem == "" {
			b.WriteString(gesagt("", saysMixSpeich))
		}
		writePage(w, code, b)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	bild := cfg.Mix.Bilder(ctx)
	now, loc := cfg.clock()
	if n := len(st.Mix.Lieder); n > 0 {
		wann := strconv.Itoa(n) + " Lieder aus eurer Sammlung, gemischt " + texte.Tag(st.Am, now, loc)
		if st.An {
			wann = strconv.Itoa(n) + " Lieder aus eurer Sammlung, neu am Montag, " + cfg.Mix.Naechster().In(loc).Format("2.1.")
		}
		tun := mixForm("mischen", "Neu mischen", "Mischt …", "")
		if st.An {
			tun += mixForm("aus", "Nicht mehr erneuern", "Schaltet aus …", " class=leise")
		}
		b.WriteString(mixKarte("Dein Mix", wann, " mf-an", st.Mix.Lieder, bild, `<div class=mf-tun>`+tun+`</div>`, "<p class=k>"+html.EscapeString(saysMixWo)+"</p>"))
	} else {
		b.WriteString("<p class=k>" + html.EscapeString(saysMixWas) + "</p>" + `<div class=mf-haupt>` + mixForm("mischen", "Mix anlegen", "Mischt …", "") + `</div>`)
	}
	if n := len(st.Lange.Lieder); n > 0 {
		b.WriteString(mixKarte("Lange nicht gehört", strconv.Itoa(n)+" Lieder, die du mochtest und seit einem halben Jahr nicht gehört hast", "", st.Lange.Lieder, bild, "", ""))
	}
	b.WriteString(mixVorschlaege(ctx, cfg, st, bild))
	bands := "Meine Bands ändern"
	if len(st.Mag()) == 0 {
		bands = "Bands wählen, die du magst"
	}
	b.WriteString(`<p class=mf-mitte><a href="` + mixBands + `">` + bands + `</a></p>`)
	writePage(w, code, b)
}

func mixForm(tun, wort, laeuft, attr string) string {
	return `<form class=notizform method=post action=` + MixPath + `><input type=hidden name=tun value=` + tun + `><button` + attr + ` data-laeuft="` + laeuft + `">` + wort + `</button></form>`
}

// mixKarte is one playlist: four of its bands' pictures, opened its songs and what to do.
func mixKarte(titel, wann, klasse string, ls []mix.Lied, bild func(string) string, tun, fuss string) string {
	var b strings.Builder
	b.WriteString(`<details class="mf-mix` + klasse + `"><summary><span class=mf-vier>`)
	var vier []string
	for _, mit := range []bool{true, false} { // bands with a picture first
		for _, l := range ls {
			if len(vier) < 4 && !slices.Contains(vier, l.Kuenstler) && (bild(l.Kuenstler) != "") == mit {
				vier = append(vier, l.Kuenstler)
			}
		}
	}
	for _, k := range vier {
		b.WriteString(mixBild(bild(k), k))
	}
	b.WriteString(`</span><span class=mf-was><b>` + html.EscapeString(titel) + `</b><small>` + html.EscapeString(wann) + `</small></span></summary>` + tun)
	for _, l := range ls {
		b.WriteString(`<div class=mf-reihe>` + mixBild(bild(l.Kuenstler), l.Kuenstler) + `<span class=mf-was><b>` + html.EscapeString(l.Titel) + `</b><small>` + html.EscapeString(l.Kuenstler) + `</small></span></div>`)
	}
	return b.String() + fuss + "</details>"
}
