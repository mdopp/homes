package pages

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/discogs"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/platte"
	"github.com/mdopp/homes/internal/protokoll"
)

// Two things of Einkauf that only the browser had, as screens of the app
// (owner 2026-12-27: „Auch gerne direkt“): the lists made, deleted and
// brought back, and a music wish with where it is to be had.

const (
	saysListenDown = "Die Listen lassen sich gerade nicht lesen. Versuch es gleich noch einmal."
	saysWunschWeg  = "Diesen Wunsch gibt es nicht mehr."
)

// kartenTun is one screen of cards: what a button does, and the cards then.
type kartenTun struct {
	tun   func(ctx context.Context, person string, k fdKnopf) (string, error)
	lesen func(ctx context.Context, person, name string) ([]fdKarte, error)
	down  string // what is said when a service did not answer
}

func (s kartenTun) handler() func(w http.ResponseWriter, r *http.Request, person string) {
	return func(w http.ResponseWriter, r *http.Request, person string) {
		ctx, cancel := context.WithTimeout(r.Context(), einkaufWait)
		defer cancel()
		k, satz := fdKnopf{Name: r.URL.Query().Get("name")}, ""
		var err error
		if r.Method == http.MethodPost {
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&k) != nil {
				err = &einkauf.Nein{Code: http.StatusBadRequest, Satz: "Das geht hier nicht."}
			} else {
				satz, err = s.tun(ctx, person, k)
			}
		}
		var karten []fdKarte
		if err == nil {
			karten, err = s.lesen(ctx, person, k.Name)
		}
		if err != nil {
			var nein *einkauf.Nein
			if !errors.As(err, &nein) {
				protokoll.Printf("homes: %s %s: %v", protokoll.Wort(r.URL.Path), person, err)
				nein = &einkauf.Nein{Code: http.StatusServiceUnavailable, Satz: s.down}
			}
			code := nein.Code
			if code == http.StatusNotFound {
				code = http.StatusGone // 404 is a Homes without this answer: the app opens the page then
			}
			fdSagen(w, code, map[string]string{"fehler": nein.Satz})
			return
		}
		fdSagen(w, http.StatusOK, fdAntwort{Karten: karten, Satz: satz})
	}
}

// ListenApp answers GET and POST /napi/listen: {tun: neu, name, wert: mich|haushalt},
// {tun: loeschen, name: the list's id}, {tun: zurueckholen, name: the deleted one's id}.
func ListenApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	v := listen(cfg)
	return kartenTun{down: saysListenDown,
		tun: func(ctx context.Context, person string, k fdKnopf) (satz string, err error) {
			switch k.Tun {
			case "neu":
				_, err = v.Neu(ctx, person, k.Name, k.Wert == "mich")
				satz = saysListMade
			case "loeschen":
				_, err = v.Loeschen(ctx, person, k.Name)
				satz = saysListGone
			case "zurueckholen":
				_, err = v.Zurueckholen(ctx, person, k.Name)
				satz = saysListBack
			default:
				err = &einkauf.Nein{Code: http.StatusBadRequest, Satz: "Das geht hier nicht."}
			}
			return satz, err
		},
		lesen: func(ctx context.Context, person, _ string) ([]fdKarte, error) {
			alle, err := cfg.Einkauf.Alle(ctx, person)
			if err != nil {
				return nil, err
			}
			da, weg := fdKarte{Zeilen: []fdZeile{}}, fdKarte{Titel: "Gelöscht, noch 30 Tage zurückzuholen"}
			for _, l := range alle {
				if istWunsch(l.Ref) {
					continue
				}
				offen := 0
				for _, it := range l.Zeilen {
					if !it.Done {
						offen++
					}
				}
				z := fdZeile{Titel: l.Name, Text: map[bool]string{true: "Nur für dich", false: "Für den Haushalt"}[l.Ref.Personal()] + " · " + fmt.Sprintf("%d offen", offen)}
				if l.Ref != caldav.Einkauf {
					z.Knoepfe = []fdKnopf{{Wort: "Liste löschen", Laeuft: "Löscht …", Tun: "loeschen", Name: l.Ref.ID(),
						Frage: "„" + l.Name + "“ mit allen Zeilen löschen? 30 Tage lang kannst du sie zurückholen."}}
				}
				da.Zeilen = append(da.Zeilen, z)
			}
			_, loc := cfg.clock()
			for _, e := range v.Geloeschte(person) {
				weg.Zeilen = append(weg.Zeilen, fdZeile{Titel: e.Name, Text: count(e.Zeilen, "Zeile", "Zeilen") + " · bis " + e.Bis().In(loc).Format("02.01."),
					Knoepfe: []fdKnopf{{Wort: "Zurückholen", Laeuft: "Holt zurück …", Tun: "zurueckholen", Name: e.ID}}})
			}
			if len(weg.Zeilen) == 0 {
				return []fdKarte{da}, nil
			}
			return []fdKarte{da, weg}, nil
		}}.handler()
}

// WunschApp answers GET /napi/wunsch?name=<uid> and POST {tun: a step, name}:
// one music wish, how far it is, and where it is to be had.
func WunschApp(cfg StartConfig) func(w http.ResponseWriter, r *http.Request, person string) {
	q := cfg.Wuensche
	return kartenTun{down: saysEinkaufWrite,
		tun: func(ctx context.Context, person string, k fdKnopf) (satz string, err error) {
			switch k.Tun {
			case "suchen":
				satz, err = "Homes sucht, wo es das gibt.", q.NeuSuchen(ctx, k.Name)
			case "wantlist":
				satz, err = q.AufWantlist(ctx, k.Name, person)
				if de := (*discogs.Error)(nil); errors.As(err, &de) {
					err = &einkauf.Nein{Code: http.StatusBadGateway, Satz: platte.Sagt(err)}
				} else if err != nil && !errors.Is(err, einkauf.ErrNoLine) {
					err = &einkauf.Nein{Code: http.StatusConflict, Satz: familySentence("einkauf: wantlist", err, "Das ging gerade nicht. Versuch es gleich noch einmal.")}
				}
			case "haken":
				satz, err = "Abgehakt.", q.Listen.Andere(einkauf.MusikListe).Haken(ctx, k.Name, true)
			case "bestellt-lp", "bestellt-datei", "datei", "platte":
				satz, err = q.Stufe(ctx, k.Name, k.Tun)
			default:
				err = &einkauf.Nein{Code: http.StatusBadRequest, Satz: "Das geht hier nicht."}
			}
			if errors.Is(err, einkauf.ErrNoLine) {
				err = &einkauf.Nein{Code: http.StatusNotFound, Satz: saysWunschWeg}
			}
			return satz, err
		},
		lesen: func(ctx context.Context, person, uid string) ([]fdKarte, error) {
			items, err := q.Listen.Andere(einkauf.MusikListe).Lesen(ctx)
			if err != nil {
				return nil, err
			}
			for _, it := range items {
				if it.UID == uid {
					_, verbunden := q.Regale.For(person)
					return wunschKarten(q, it, verbunden), nil
				}
			}
			return nil, &einkauf.Nein{Code: http.StatusNotFound, Satz: saysWunschWeg}
		}}.handler()
}

// wunschKarten are the wish itself with its steps, and where it is to be had.
func wunschKarten(q *einkauf.Wuensche, it caldav.Item, discogs bool) []fdKarte {
	if it.Done {
		return []fdKarte{{Zeilen: []fdZeile{{Titel: it.Summary, Text: "Ist da und abgehakt."}}}}
	}
	st := q.Stand(it.UID)
	knopf := func(tun, wort, laeuft string) fdKnopf {
		return fdKnopf{Wort: wort, Laeuft: laeuft, Tun: tun, Name: it.UID}
	}
	text := []string{wunschFund(q, st)}
	var tun []fdKnopf
	switch st.Stufe {
	case einkauf.StufeBestellt:
		was := "als Datei"
		if st.LP {
			was = "Platte mit Download"
		}
		text = append(text, "Bestellt am "+st.Bestellt.Format("02.01.")+", "+was+".")
		tun = append(tun, knopf("datei", "Datei ist da", "Merkt sich …"))
		if st.LP {
			tun = append(tun, knopf("platte", "Platte ist da", "Hakt ab …"))
		}
	case einkauf.StufeDatei:
		text = append(text, "Die Datei ist da, die Platte unterwegs seit "+st.Bestellt.Format("02.01.")+".")
		tun = append(tun, knopf("platte", "Platte ist da", "Hakt ab …"))
	default:
		tun = append(tun, knopf("bestellt-lp", "Bestellt: Platte mit Download", "Merkt sich …"), knopf("bestellt-datei", "Bestellt: nur die Datei", "Merkt sich …"))
	}
	tun[0].Haupt = true
	if st.Wantlist != 0 {
		text = append(text, "Steht auf der Discogs-Wantlist: Discogs meldet sich bei Angeboten.")
	} else if _, titel := einkauf.Teile(it.Summary); discogs && st.AlbumName(titel) != "" {
		tun = append(tun, knopf("wantlist", "Auf die Discogs-Wantlist", "Trägt ein …"))
	}
	if q.MB != nil && !st.Sucht {
		tun = append(tun, knopf("suchen", "Neu suchen", "Sucht …"))
	}
	out := []fdKarte{{Wartet: st.Sucht, Zeilen: []fdZeile{{Titel: it.Summary, Text: strings.TrimSpace(strings.Join(text, "\n")), Knoepfe: append(tun, knopf("haken", "Abhaken", "Hakt ab …"))}}}}
	weg := func(titel, text, link string) fdZeile {
		return fdZeile{Titel: titel, Text: text, Knoepfe: []fdKnopf{{Wort: "Öffnen", Link: link}}}
	}
	var wo, suchen []fdZeile
	if st.Fund != nil && st.Fund.Gefunden {
		for _, l := range st.Fund.Links {
			wo = append(wo, weg(l.Wo, l.Was, l.URL))
		}
	}
	for p := range strings.SplitSeq(it.Herkunft, ", ") {
		if strings.HasPrefix(p, "https://") {
			wo = append(wo, weg("Anhören", "Der Link, mit dem es gewünscht wurde", p))
			break
		}
	}
	for _, s := range einkauf.Kaufen(it.Summary) {
		suchen = append(suchen, weg(s[0], "", s[1]))
	}
	if len(wo) > 0 {
		out = append(out, fdKarte{Titel: "Hier gibt es das", Zeilen: wo})
	}
	return append(out, fdKarte{Titel: "Selbst suchen", Zeilen: suchen})
}

// wunschFund is where MusicBrainz found the wish, in a sentence; "" while nobody looked.
func wunschFund(q *einkauf.Wuensche, st einkauf.Stand) string {
	f := st.Fund
	switch {
	case st.Sucht:
		return "Sucht, wo es das gibt …"
	case f != nil && f.Gefunden:
		s := "Auf „" + f.Album + "“"
		if f.Kommt && f.Datum != "" {
			s = "Erscheint am " + germanDate(f.Datum) + " auf „" + f.Album + "“: vorbestellen"
		} else if len(f.Datum) >= 4 {
			s += " (" + f.Datum[:4] + ")"
		}
		return s + cmp.Or(map[bool]string{true: " · Label " + f.Label}[f.Label != ""], "")
	case f != nil:
		return "MusicBrainz kennt es nicht; die Suchen unten finden es vielleicht."
	case q.MB != nil && !st.Versucht.IsZero():
		return "Die Suche kam nicht durch; Homes versucht es stündlich wieder."
	}
	return ""
}
