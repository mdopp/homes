// Package platte is Platte erfassen (owner 2026-10-25), the same for the
// page and the app: what the scan, the typed number or the photos say of a
// record, Discogs' pressings for it, and the confirmed one into the
// person's own collection. Nothing is added without "Das ist sie".
package platte

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/discogs"
	"github.com/mdopp/homes/internal/einkauf"
	"github.com/mdopp/homes/internal/judge"
	"github.com/mdopp/homes/internal/protokoll"
)

// Frist is how long reading the photos and asking Discogs may take.
const Frist = 90 * time.Second

// SagtStumm: Discogs did not start the connection. SagtGetrennt: it is forgotten here.
const (
	SagtStumm    = "Discogs antwortet gerade nicht, oder der App-Schlüssel der Box stimmt nicht. Später noch einmal."
	SagtGetrennt = "Getrennt: Homes nutzt dein Discogs-Konto nicht mehr. Bei Discogs selbst kannst du der App „Joshua“ den Zugriff unter Einstellungen → Anwendungen ganz entziehen."
)

// SagtKeine: Discogs has no pressing for what was read.
const SagtKeine = "Discogs findet dazu keine Platte. Prüf Barcode oder Katalognummer, oder fotografier die Rückseite mit dem Barcode."

// Nein is a refusal: its status and the sentence the person reads.
type Nein struct {
	Code int
	Satz string
}

func (n *Nein) Error() string { return n.Satz }

// Erfassen is what it needs beside the person's shelf; both may be nil.
type Erfassen struct {
	Modell   *judge.Client     // reads the photos
	Wuensche *einkauf.Wuensche // the music wish list a new record ticks off
}

// Treffer is one pressing to confirm.
type Treffer struct {
	Release   int    `json:"release"`
	Name      string `json:"name"` // "Wanda – Amore"
	Kuenstler string `json:"kuenstler"`
	Titel     string `json:"titel"`
	Text      string `json:"text"`  // year, country, format, label and number
	Grund     string `json:"grund"` // why it is a hit
}

// Gefunden is a search's answer: what could not be read, what was, the pressings.
type Gefunden struct {
	Hinweise discogs.Hinweise `json:"-"`
	Notizen  []string         `json:"notizen,omitempty"`
	Gelesen  string           `json:"gelesen,omitempty"`
	Treffer  []Treffer        `json:"treffer"`
}

// Formular reads the request's form: at most 40 MB with its photos.
func Formular(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, 40<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil && !errors.Is(err, http.ErrNotMultipart) {
		return &Nein{http.StatusRequestEntityTooLarge, "Die Fotos sind zu groß: höchstens vier, zusammen 40 MB."}
	}
	return nil
}

// Suchen looks for the record of a form read by [Formular]: barcode or
// katalognummer as scanned or typed, else its photos (foto) through the model.
func (e Erfassen) Suchen(ctx context.Context, rg *discogs.Regal, r *http.Request) (Gefunden, error) {
	g := Gefunden{Treffer: []Treffer{}}
	h := &g.Hinweise
	h.Barcode, h.Katalognummer = strings.TrimSpace(r.FormValue("barcode")), strings.TrimSpace(r.FormValue("katalognummer"))
	if h.Barcode != "" && !discogs.EAN(h.Barcode) {
		g.Notizen = append(g.Notizen, "Der Barcode „"+h.Barcode+"“ stimmt nicht (Prüfziffer); Homes sucht ohne ihn.")
		h.Barcode = ""
	}
	if h.Barcode == "" && r.MultipartForm != nil && len(r.MultipartForm.File["foto"]) > 0 {
		if n := e.lesen(ctx, r, h); n != "" {
			g.Notizen = append(g.Notizen, n)
		}
	}
	if h.Barcode == "" && h.Katalognummer == "" && h.Kuenstler == "" && h.Titel == "" {
		return g, &Nein{http.StatusBadRequest, strings.Join(append(g.Notizen,
			"Homes hat nichts, wonach es suchen kann. Fotografier die Rückseite mit dem Barcode, oder gib Barcode oder Katalognummer ein."), " ")}
	}
	ts, err := rg.C.Finden(ctx, *h)
	if err != nil {
		protokoll.Printf("homes: platte: discogs: %v", err)
		return g, &Nein{http.StatusBadGateway, Sagt(err)}
	}
	g.Gelesen = gelesen(*h)
	for _, t := range ts {
		g.Treffer = append(g.Treffer, treffer(t))
	}
	return g, nil
}

// lesen fills h from the form's photos; the note says what did not work.
func (e Erfassen) lesen(ctx context.Context, r *http.Request, h *discogs.Hinweise) string {
	if e.Modell == nil {
		return "Fotos lesen kann diese Box nicht (kein Modell); gib den Barcode oder die Katalognummer ein."
	}
	var bilder []judge.Bild
	for _, fh := range r.MultipartForm.File["foto"][:min(4, len(r.MultipartForm.File["foto"]))] {
		f, err := fh.Open()
		if err != nil {
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(f, 8<<20))
		f.Close()
		if ct := http.DetectContentType(b); ct == "image/jpeg" || ct == "image/png" || ct == "image/webp" {
			bilder = append(bilder, judge.Bild{Data: b, Type: ct})
		}
	}
	if len(bilder) == 0 {
		return "Auf den Fotos war kein Bild, das Homes lesen kann (JPEG, PNG, WebP)."
	}
	got, err := e.Modell.LiesPlatte(ctx, bilder)
	if nl := (*judge.NotLoaded)(nil); errors.As(err, &nl) {
		return nl.Satz() + " Mit dem Barcode geht es trotzdem."
	}
	if err != nil {
		protokoll.Printf("homes: platte: reading the photos: %v", err)
		return "Die Fotos ließen sich gerade nicht lesen. Gib den Barcode oder die Katalognummer ein."
	}
	if h.Katalognummer == "" {
		h.Katalognummer = got.Katalognummer
	}
	h.Label, h.Kuenstler, h.Titel = got.Label, got.Kuenstler, got.Titel
	if got.Barcode != "" && !discogs.EAN(got.Barcode) {
		return "Den Barcode hat Homes auf dem Foto nicht sicher gelesen."
	}
	h.Barcode = got.Barcode
	return ""
}

// gelesen is what is searched for, in a line.
func gelesen(h discogs.Hinweise) string {
	return zusammen(mit("Barcode ", h.Barcode), mit("Katalognummer ", h.Katalognummer), mit("Label ", h.Label), name(h.Kuenstler, h.Titel))
}

func treffer(t discogs.Treffer) Treffer {
	jahr := t.Year
	if jahr == "0" {
		jahr = ""
	}
	return Treffer{Release: t.ID, Name: name(t.Kuenstler(), t.Titel()), Kuenstler: t.Kuenstler(), Titel: t.Titel(), Grund: t.Grund,
		Text: zusammen(jahr, t.Country, strings.Join(t.Format, ", "), strings.TrimSpace(strings.Join(t.Label, ", ")+" "+t.Catno))}
}

func name(kuenstler, titel string) string { return strings.Trim(kuenstler+" – "+titel, " –") }

func mit(was, wert string) string {
	if wert == "" {
		return ""
	}
	return was + wert
}

// zusammen are the parts that say something, with dots between.
func zusammen(teile ...string) string {
	var da []string
	for _, t := range teile {
		if t != "" {
			da = append(da, t)
		}
	}
	return strings.Join(da, " · ")
}

// Hinzufuegen adds the confirmed release, ticks off what waited for it on
// the music wish list, and says whether the music is there as a file too.
func (e Erfassen) Hinzufuegen(ctx context.Context, rg *discogs.Regal, release int, kuenstler, titel string) (string, error) {
	if release <= 0 {
		return "", &Nein{http.StatusBadRequest, "Welche Platte? Die Nummer fehlt."}
	}
	if err := rg.C.Hinzufuegen(ctx, release); err != nil {
		protokoll.Printf("homes: platte: adding %d: %v", release, err)
		return "", &Nein{http.StatusBadGateway, Sagt(err)}
	}
	rg.Vergessen()
	satz := "„" + name(kuenstler, titel) + "“ ist in deiner Discogs-Sammlung."
	if e.Wuensche == nil {
		return satz, nil
	}
	if done, err := e.Wuensche.Pruefen(ctx); err == nil {
		for _, d := range done {
			satz += " " + d.Satz
		}
	}
	if e.Wuensche.Bib != nil && titel != "" {
		if _, ok, err := e.Wuensche.Bib.Find(ctx, kuenstler, titel); err == nil && ok {
			satz += " Als Datei hast du sie auch."
		} else if err == nil {
			satz += " Als Datei ist sie noch nicht in deiner Musik."
		}
	}
	return satz, nil
}

// Bild is a release's cover (?r=) through Homes: the phone never asks
// Discogs itself.
func Bild(w http.ResponseWriter, r *http.Request, rg *discogs.Regal) {
	id, err := strconv.Atoi(r.URL.Query().Get("r"))
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	b, ct, err := rg.C.Bild(ctx, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.Write(b)
}

// Sagt is a Discogs refusal in the family's words.
func Sagt(err error) string {
	var e *discogs.Error
	if errors.As(err, &e) && (e.Status == 401 || e.Status == 403) {
		return "Discogs lässt Homes nicht hinein: Die Verbindung zu deinem Konto gilt nicht mehr. Trenne Discogs und verbinde es neu."
	}
	if errors.As(err, &e) && e.Status == 429 {
		return "Discogs bremst gerade (zu viele Anfragen). In einer Minute noch einmal."
	}
	return "Discogs antwortet gerade nicht. Gleich noch einmal versuchen."
}
