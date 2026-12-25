package napi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/gesehen"
	"github.com/mdopp/homes/internal/merken"
	"github.com/mdopp/homes/internal/protokoll"
)

// wuenscheAPI is the household's one wish list on Hören and Sehen (owner
// 2026-12-24: „Einkaufen und Musik und Rezepte passen für mich noch nicht
// intuitiv zusammen“): music, films, series and books together, two lists
// in Radicale as before. Part of GET /napi/musik
// and GET /napi/gesehen; the app shows each its kinds.
type wuenscheAPI struct {
	musik  *einkauf.Wuensche
	filme  *gesehen.Service // nil: music only
	whoami func(string) (string, bool)
}

// artMusik is a wish for the music, beside gesehen's kinds.
const artMusik = "Musik"

type wunschliste struct {
	Arten  []string `json:"arten"` // what a wish can be
	Zeilen []wunsch `json:"zeilen"`
	Stumm  bool     `json:"stumm,omitempty"` // a list did not answer: its wishes are missing here
}

type wunsch struct {
	ID    string `json:"id"`
	Liste string `json:"liste"`
	Titel string `json:"titel"`
	Text  string `json:"text"`           // what it is, and who wished it
	Pfad  string `json:"pfad,omitempty"` // Homes' page of where to get it
}

// wunschAntwort is what a wish did, with the list as it is now.
type wunschAntwort struct {
	Satz     string       `json:"satz,omitempty"`
	Wuensche *wunschliste `json:"wuensche"`
}

func (a *wuenscheAPI) routes(gs gruppen) { gs.add("musik", "POST /napi/wuensche", a.post) }

func (a *wuenscheAPI) mitFilmen() bool { return a.filme != nil && a.filme.DAV != nil }

// lesen is the open wishes, the music's first.
func (a *wuenscheAPI) lesen(ctx context.Context) *wunschliste {
	out := &wunschliste{Arten: []string{artMusik}, Zeilen: []wunsch{}}
	refs := []caldav.ListRef{einkauf.MusikListe}
	if a.mitFilmen() {
		refs = append(refs, gesehen.Liste)
		for _, x := range gesehen.Arten {
			out.Arten = append(out.Arten, string(x))
		}
	}
	items, errs := make([][]caldav.Item, len(refs)), make([]error, len(refs))
	var wg sync.WaitGroup
	for i, ref := range refs {
		wg.Go(func() { items[i], errs[i] = a.musik.Listen.Andere(ref).Lesen(ctx) })
	}
	wg.Wait()
	for i, ref := range refs {
		if errs[i] != nil {
			protokoll.Printf("homes: napi wuensche: %s: %v", ref.ID(), errs[i])
			out.Stumm = true
		}
		for _, it := range items[i] {
			if !it.Done {
				out.Zeilen = append(out.Zeilen, wunschVon(ref, it))
			}
		}
	}
	return out
}

func wunschVon(ref caldav.ListRef, it caldav.Item) wunsch {
	w := wunsch{ID: it.UID, Liste: ref.ID(), Titel: it.Summary, Text: artMusik}
	if ref == einkauf.MusikListe {
		w.Pfad = "/einkauf?liste=" + ref.ID()
	} else {
		w.Text = ""
		for _, x := range gesehen.Arten { // "Dune (Film)", as gesehen.Zeile writes it
			if t, ok := strings.CutSuffix(it.Summary, " ("+string(x)+")"); ok {
				w.Titel, w.Text = t, string(x)
			}
		}
	}
	if wer := einkauf.Wer(it.Herkunft); wer != "" {
		w.Text = strings.TrimPrefix(w.Text+" · von "+wer, " · ")
	}
	return w
}

// POST /napi/wuensche {"tun": dazu, "titel", "art"} or {"tun": haken|offen, "liste", "id"}.
func (a *wuenscheAPI) post(w http.ResponseWriter, r *http.Request) {
	var in struct{ Tun, Titel, Art, Liste, ID string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 8<<10)).Decode(&in); err != nil {
		fehler(w, http.StatusBadRequest, saysUnreadable)
		return
	}
	person := personOf(r, a.whoami)
	if person == "" {
		fehler(w, http.StatusForbidden, saysNoPerson)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	var out wunschAntwort
	var err error
	ref, ok := caldav.ParseListRef(in.Liste)
	switch {
	case in.Tun == "dazu":
		out.Satz, err = a.dazu(ctx, person, in.Titel, in.Art)
	case (in.Tun == "haken" || in.Tun == "offen") && ok && (ref == einkauf.MusikListe || (ref == gesehen.Liste && a.mitFilmen())):
		if err = a.musik.Listen.Andere(ref).Haken(ctx, in.ID, in.Tun == "haken"); errors.Is(err, einkauf.ErrNoLine) {
			err = nil // gone meanwhile: the list says so
		}
	default:
		fehler(w, http.StatusBadRequest, saysUnreadable)
		return
	}
	if errors.Is(err, gesehen.ErrNoTitle) {
		fehler(w, http.StatusBadRequest, err.Error())
		return
	} else if err != nil {
		protokoll.Printf("homes: napi wuensche: %s: %v", person, err)
		fehler(w, http.StatusServiceUnavailable, gesehen.SagtWunschDown)
		return
	}
	out.Wuensche = a.lesen(ctx)
	writeJSON(w, out)
}

// dazu is a new wish on the list its kind belongs on.
func (a *wuenscheAPI) dazu(ctx context.Context, person, titel, art string) (string, error) {
	if art != artMusik && a.mitFilmen() {
		res, err := a.filme.Wuenschen(ctx, person, titel, gesehen.ArtVon(art))
		return res.Satz, err
	}
	titel = strings.Join(strings.Fields(titel), " ")
	if r := []rune(titel); len(r) > einkauf.TextMax {
		titel = string(r[:einkauf.TextMax])
	}
	if titel == "" {
		return "", gesehen.ErrNoTitle
	}
	kuenstler, stueck := einkauf.Teile(titel)
	res, err := a.musik.Wuenschen(ctx, merken.Lied{Kuenstler: kuenstler, Titel: stueck}, person)
	return res.Satz, err
}
