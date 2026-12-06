package pages

import (
	"testing"

	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/texte"
)

// TestKatalogMatchesThePages: every area of modul.Katalog has its name in
// German, an area in the bar or under Mehr has its picture, and an area's
// page is the one this package serves (ADR 0001 §13).
func TestKatalogMatchesThePages(t *testing.T) {
	seiten := map[string]string{"dokumente": DokumentePath, "kontakte": KontaktePath, "familie": FamiliePath, "einkauf": EinkaufPath,
		"rezepte": RezeptePath, "platte": PlattePath, "discogs": DiscogsPath, "podcasts": PodcastsPath, "gesehen": GesehenPath, "musik": MusikPath,
		"zusammen": ZusammenPath, "meine-daten": MeineDatenPath, "daten-sichern": DatenPath, "archiv": ArchivPath, "standort": StandortPath,
		"aufgaben": aufgabenPath, "mehr": mehrPath}
	for _, b := range modul.Katalog {
		if w := texte.T(texte.ID(b.Wort)); w == b.Wort || w == "" {
			t.Errorf("%s: its word %q has no German", b.ID, b.Wort)
		}
		if (b.Ort == modul.Leiste || b.Ort == modul.Mehr) && bild[b.Icon] == "" {
			t.Errorf("%s: on the web without a picture for %q", b.ID, b.Icon)
		}
		if p, ok := seiten[b.ID]; ok && p != b.Pfad {
			t.Errorf("%s: the catalog says %s, the page is %s", b.ID, b.Pfad, p)
		}
	}
}
