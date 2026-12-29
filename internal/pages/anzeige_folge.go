package pages

import (
	"context"
	"math"
	"slices"
	"strconv"

	"github.com/mdopp/homes/internal/buecher"
	"github.com/mdopp/homes/internal/kinderbild"
	"github.com/mdopp/homes/internal/player"
	"github.com/mdopp/homes/internal/protokoll"
)

// The chapters of the book or the songs of the list that plays in a display's
// room (owner 2026-12-29: „wenn es aber ein hörbuch oder eine playlist ist,
// dann wird darüber die kapitel dargestellt“). They are what the room hears
// anyway, not what somebody has: a shared display shows them too.
type (
	azFolge struct {
		Art    string     `json:"art,omitempty"` // kapitel, lieder; "": neither
		An     int        `json:"an"`            // the one that is on
		Zeilen []azStueck `json:"zeilen"`
		Stumm  bool       `json:"stumm,omitempty"`
	}
	azStueck struct {
		ID   string `json:"id"`
		Text string `json:"text"`
		Von  string `json:"von,omitempty"`
		Lang int    `json:"lang,omitempty"` // seconds
	}
)

const (
	anzeigeFolgePfad = AnzeigePfad + "/folge"
	kapitelVorn      = 5.0 // seconds into a chapter „back“ still means the one before
	folgeHoechstens  = 200
)

// kapitel are the chapters of the book b plays; nil where it plays none, or one that has none.
func kapitel(cfg StartConfig, b player.Raum) []buecher.Kapitel {
	id := b.Buch()
	if id == "" || cfg.Kinder == nil || cfg.Kinder.Mit == nil {
		return nil
	}
	buch, err := cfg.Kinder.Mit.Stellen.Eines(id)
	if err != nil || len(buch.Kapitel) < 2 {
		return nil
	}
	return buch.Kapitel
}

func kapitelJetzt(ks []buecher.Kapitel, b player.Raum) int {
	if b.Sekunden == nil {
		return 0
	}
	i := slices.IndexFunc(ks, func(k buecher.Kapitel) bool { return k.Start > *b.Sekunden+0.5 })
	if i < 0 {
		i = len(ks)
	}
	return max(0, i-1)
}

func anzeigeFolge(ctx context.Context, cfg StartConfig, raum string) azFolge {
	out := azFolge{Zeilen: []azStueck{}}
	l, err := anzeigeLaeuft(ctx, cfg, raum)
	if err != nil || l == nil || !l.Hier || l.Wartet {
		out.Stumm = err != nil
		return out
	}
	if ks := kapitel(cfg, l.dort); len(ks) > 0 {
		out.Art, out.An = "kapitel", kapitelJetzt(ks, l.dort)
		for i, k := range ks {
			ende := l.dort.Dauer
			if b, err := cfg.Kinder.Mit.Stellen.Eines(l.dort.Buch()); err == nil { // a speaker does not always say
				ende = b.Dauer
			}
			if i+1 < len(ks) {
				ende = ks[i+1].Start
			}
			out.Zeilen = append(out.Zeilen, azStueck{ID: "k" + strconv.Itoa(i), Text: k.Titel, Lang: int(max(0, ende-k.Start))})
		}
		return out
	}
	if !l.dort.Liste {
		return out
	}
	liste, err := cfg.GastMusik.Boxen.RaumListe(ctx, l.dort.ID)
	if err != nil {
		protokoll.Printf("homes: anzeige: the room's list: %v", err)
		out.Stumm = true
		return out
	}
	out.Art = "lieder"
	for i, e := range liste.Lieder {
		if i >= liste.Stelle && len(out.Zeilen) < folgeHoechstens { // what was played is over
			out.Zeilen = append(out.Zeilen, azStueck{ID: e.ID, Text: e.Titel, Von: e.Von, Lang: int(e.Dauer)})
		}
	}
	return out
}

// folgeAb goes to a chapter or a song that anzeigeFolge named.
func folgeAb(ctx context.Context, cfg StartConfig, raum, id string) error {
	l, err := anzeigeLaeuft(ctx, cfg, raum)
	if err != nil {
		return err
	}
	if l == nil || !l.Hier || l.Wartet {
		return player.ErrNichts
	}
	if ks := kapitel(cfg, l.dort); len(ks) > 0 {
		i, err := strconv.Atoi(id[min(1, len(id)):])
		if err != nil || i < 0 || i >= len(ks) {
			return player.ErrVeraendert
		}
		_, err = cfg.GastMusik.Boxen.RaumSteuern(ctx, l.dort.ID, "springen", ks[i].Start)
		return err
	}
	return cfg.GastMusik.Boxen.RaumAb(ctx, l.dort.ID, id)
}

func (f azFolge) bild() kinderbild.RaumFolge {
	out := kinderbild.RaumFolge{Kopf: "Kapitel", An: f.An}
	if f.Art == "lieder" {
		out.Kopf = "Lieder"
	}
	for _, z := range f.Zeilen {
		x := kinderbild.RaumZeile{ID: z.ID, Text: z.Text}
		if z.Von != "" {
			x.Text += " · " + z.Von
		}
		if z.Lang > 0 {
			x.Wann = strconv.Itoa(int(math.Ceil(float64(z.Lang)/60))) + " min"
		}
		out.Zeilen = append(out.Zeilen, x)
	}
	return out
}
