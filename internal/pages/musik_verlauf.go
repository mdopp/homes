package pages

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/protokoll"
)

// The person's YouTube Music history for „Musik für dich“ (owner
// 2026-12-25: „Mach erst den YouTube verlauf“). The Google export is opened
// by verlaufScript on the person's own device; only what was heard in
// YouTube Music comes here, each song once: title, channel, how often, when
// last. The file itself never leaves the device.

const (
	saysVerlaufWas   = "Nimm die Zip-Datei von Google, so wie sie ist. Sie wird nur auf deinem Gerät gelesen. Homes bekommt daraus Band, Lied, wie oft und wann zuletzt, andere YouTube-Videos nicht."
	saysVerlaufLeer  = "Darin war kein Lied aus YouTube Music. Nimm den Export, in dem dein Wiedergabeverlauf steckt."
	saysVerlaufNicht = "Der Verlauf ließ sich gerade nicht übernehmen. Versuch es in ein paar Minuten noch einmal."
	saysVerlaufWeg   = "Dein YouTube-Music-Verlauf ist gelöscht. Deine Bands bleiben, wie sie sind."
)

// mixVerlauf answers tun=verlauf (keep what the script read) and
// tun=vergessen (forget it).
func mixVerlauf(ctx context.Context, lieder string, cfg StartConfig, person, tun string) (code int, done, problem string) {
	if tun == "vergessen" {
		if err := cfg.Mix.VerlaufSetzen(person, nil); err != nil {
			protokoll.Printf("homes: mix: forgetting %s's history: %v", person, err)
			return http.StatusServiceUnavailable, "", saysMixSpeich
		}
		return http.StatusOK, saysVerlaufWeg, ""
	}
	var zeilen []struct {
		Titel, Kanal string
		Mal          int
		Zuletzt      int64 // seconds
	}
	if err := json.Unmarshal([]byte(lieder), &zeilen); err != nil || len(zeilen) == 0 {
		return http.StatusOK, "", saysVerlaufLeer
	}
	es := make([]mix.Eintrag, len(zeilen))
	for i, z := range zeilen {
		es[i] = mix.Eintrag{Titel: z.Titel, Kanal: z.Kanal, Mal: z.Mal, Zuletzt: time.Unix(z.Zuletzt, 0)}
	}
	if err := cfg.Mix.Uebernehmen(ctx, person, es); errors.Is(err, mix.ErrKeinVerlauf) {
		return http.StatusOK, "", saysVerlaufLeer
	} else if err != nil {
		protokoll.Printf("homes: mix: taking %s's history: %v", person, err)
		return http.StatusServiceUnavailable, "", saysVerlaufNicht
	}
	return http.StatusOK, "Übernommen: " + verlaufZahl(cfg, person) + ". Deine meistgehörten Bands sind schon angetippt. Schau kurz drüber und tippe auf „Fertig“.", ""
}

// verlaufZahl is „812 Lieder von 143 Bands“, "" without a history.
func verlaufZahl(cfg StartConfig, person string) string {
	ls, err := cfg.Mix.Verlauf(person)
	if err != nil {
		protokoll.Printf("homes: mix: reading %s's history: %v", person, err)
	}
	if len(ls) == 0 {
		return ""
	}
	l, b := mix.Verlaufen(ls)
	return zahlwort(l, "Lied", "Lieder") + " von " + zahlwort(b, "Band", "Bands")
}

func zahlwort(n int, eins, viele string) string {
	if n == 1 {
		return "1 " + eins
	}
	return strconv.Itoa(n) + " " + viele
}
