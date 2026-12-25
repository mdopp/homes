package pages

import (
	"context"
	"errors"
	"html"
	"net/http"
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
	saysMixWas     = "Homes mischt dir jeden Montag 40 Lieder aus eurer Sammlung: von deinen Bands, von ähnlichen und was du oft hörst."
	saysMixWahl    = "Tippe an, was du gern hörst. Nach jedem Tipp kommen Bands dazu, die andere zusammen damit hören."
	saysMixFremd   = "Für ähnliche Bands fragt die Box bei MusicBrainz und ListenBrainz nach der Band, nie mit deinem Namen."
	saysMixOhne    = "Diese Band haben wir nicht gefunden. Schreib den Namen so, wie er auf dem Album steht."
	saysMixSuche   = "Die Bandsuche im Internet antwortet gerade nicht. Versuch es in einer Minute noch einmal."
	saysMixLeer    = "Jellyfin hat gerade keine Bands gezeigt. Lade die Seite in ein paar Minuten neu."
	saysMixWo      = "Die Playlists liegen in deinem Jellyfin-Konto, nur du siehst sie. Symfonium zeigt sie nach dem nächsten Abgleich, wenn es dort Playlists vom Server übernimmt."
	saysMixAus     = "Dein Mix wird nicht mehr erneuert. Die Playlists bleiben, bis du sie in deiner Musik-App löschst."
	saysMixNichts  = "Daraus wird noch kein Mix: Von diesen Bands und den ähnlichen ist zu wenig in eurer Sammlung. Tippe noch ein paar an."
	saysMixKonto   = "Du hast noch kein Konto in Jellyfin. Melde dich dort einmal an, dann geht es hier weiter."
	saysMixDown    = "Jellyfin hat gerade nicht geantwortet. Dein bisheriger Mix ist noch da. Versuch es in ein paar Minuten noch einmal."
	saysMixSpeich  = "Dein Mix lässt sich gerade nicht lesen. Versuch es später noch einmal; hilft das nicht, sag dem Admin Bescheid."
	saysMixPerson  = "Diese Seite mischt aus dem, was du hörst; dafür musst du angemeldet sein."
	mixWait        = 55 * time.Second // the page's script gives up after 60
	mixErsteLieder = 8
)

// MusikMix is the page and its POSTs: tun=mischen, tun=aus, and those of
// „Was magst du?“ (mixWahl), which comes first and again with ?bands=1.
func MusikMix(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.Mix == nil || r.URL.Path != MixPath {
			modulAus(w, r, cfg, "gesehen", MixPath)
			return
		}
		person := r.Header.Get("Remote-User")
		if r.Method != http.MethodPost {
			if showOnly(w, r, "Musik für dich") {
				if st, err := cfg.Mix.Von(person); person != "" && err == nil && (!st.Gefragt || r.URL.Query().Has("bands")) {
					mixFragen(w, r, cfg, person, st)
					return
				}
				writeMix(w, r, cfg, http.StatusOK, "", "")
			}
			return
		}
		r.ParseForm()
		tun := r.PostForm.Get("tun")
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
			writeMix(w, r, cfg, http.StatusOK, "Fertig: "+strconv.Itoa(len(st.Mix.Lieder))+" Lieder in „"+mix.NameMix+"“.", "")
		}
	}
}

func writeMix(w http.ResponseWriter, r *http.Request, cfg StartConfig, code int, done, problem string) {
	titel := texte.Von(r).T("bereich.musikmix")
	b := familyHead(r, cfg, titel)
	b.WriteString(noteStyle + "<h1>" + html.EscapeString(titel) + "</h1><p class=k>" + html.EscapeString(saysMixWas) + "</p>" + gesagt(done, problem))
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
	now, loc := cfg.clock()
	neu := "Mix anlegen"
	if len(st.Mix.Lieder) > 0 {
		neu = "Neu mischen"
		wann := "Gemischt " + texte.Tag(st.Am, now, loc)
		if st.An {
			wann += ", neu am Montag, " + cfg.Mix.Naechster().In(loc).Format("2.1.")
		}
		b.WriteString(mixKarte("Dein Mix", wann, st.Mix.Lieder))
	}
	b.WriteString(mixForm("mischen", neu, "Mischt …", ""))
	bands := "Meine Bands ändern"
	if n := len(st.Mag()); n > 0 {
		bands = "Meine " + strconv.Itoa(n) + " Bands ändern"
	}
	b.WriteString(`<p><a href="` + mixBands + `">` + bands + `</a></p>`)
	if len(st.Lange.Lieder) > 0 {
		b.WriteString(mixKarte("Lange nicht gehört", "Mochtest du, lief aber seit einem halben Jahr nicht", st.Lange.Lieder))
	}
	b.WriteString("<p class=k>" + html.EscapeString(saysMixWo) + "</p>")
	if st.An {
		b.WriteString(mixForm("aus", "Nicht mehr erneuern", "Schaltet aus …", " class=leise"))
	}
	writePage(w, code, b)
}

func mixForm(tun, wort, laeuft, attr string) string {
	return `<form class=notizform method=post action=` + MixPath + `><input type=hidden name=tun value=` + tun + `><button` + attr + ` data-laeuft="` + laeuft + `">` + wort + `</button></form>`
}

// mixKarte is one playlist: its first songs, the others folded.
func mixKarte(titel, wann string, ls []mix.Lied) string {
	var b strings.Builder
	b.WriteString(`<section class=karte><h2>` + html.EscapeString(titel) + `</h2><p class=k>` + html.EscapeString(wann) + `</p>`)
	liste := func(ls []mix.Lied) {
		b.WriteString("<ul class=liste>")
		for _, l := range ls {
			b.WriteString(`<li>` + html.EscapeString(l.Titel) + ` <span class=k>` + html.EscapeString(l.Kuenstler) + `</span></li>`)
		}
		b.WriteString("</ul>")
	}
	n := min(len(ls), mixErsteLieder)
	liste(ls[:n])
	if rest := ls[n:]; len(rest) > 0 {
		b.WriteString(`<details><summary>Alle ` + strconv.Itoa(len(ls)) + ` Lieder</summary>`)
		liste(rest)
		b.WriteString("</details>")
	}
	return b.String() + "</section>"
}
