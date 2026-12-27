package pages

import (
	"testing"
	"time"

	"github.com/mdopp/homes/internal/paperless"
	"github.com/mdopp/homes/internal/paperless/paperlessfake"
)

// dokSucheCfg is a Paperless after dokumente's ordnen with four documents.
func dokSucheCfg(t *testing.T) (*paperlessfake.Server, StartConfig) {
	f := paperlessfake.New("pl")
	t.Cleanup(f.Close)
	f.DocType(1, "Rechnung")
	f.DocType(2, "Versicherungsschein")
	f.DocType(3, "Beleg/Garantie")
	f.Tag(10, "Haus")
	f.Tag(11, "Versicherung")
	f.Correspondent(20, "Stadtwerke")
	f.Correspondent(21, "HUK-Coburg")
	f.Field(30, "Rechnungsnummer", "string")
	f.Field(31, "Versicherungsnummer", "string")
	f.Field(32, "Produkte", "longtext")
	f.Field(33, "Garantie bis", "date")
	f.Field(34, "Person", "select")
	f.Field(35, "Nächster Kündigungstermin", "date")
	f.Field(36, "Kündigungsfrist", "string")
	f.Field(37, "Betrag", "monetary")
	f.Options(34, "Anna", "Ben")
	f.Add(
		paperlessfake.Doc{ID: 1, Title: "Stromrechnung Oktober", DocumentType: 1, Correspondent: 20, Tags: []int{10}, Created: "2026-10-20",
			Fields: map[int]any{30: "RE-4711", 37: "EUR84.50", 34: "opt-Anna"}},
		paperlessfake.Doc{ID: 2, Title: "Kfz-Versicherung 2026", DocumentType: 2, Correspondent: 21, Tags: []int{11}, Created: "2025-11-02",
			Fields: map[int]any{31: "KV 123 456", 32: "Vollkasko\nSchutzbrief", 35: "2027-01-01", 36: "1 Monat"}},
		paperlessfake.Doc{ID: 3, Title: "Kassenbon Elektromarkt", DocumentType: 3, Tags: []int{10}, Created: "2025-03-01",
			Fields: map[int]any{32: "Waschmaschine WM 7", 33: "2027-03-01"}},
		paperlessfake.Doc{ID: 4, Title: "Alter Bon", DocumentType: 3, Created: "2020-01-01", Fields: map[int]any{33: "2022-01-01"}},
	)
	return f, StartConfig{Docs: &paperless.Client{URL: f.URL, Token: "pl"}, PaperlessPublicURL: "https://paperless.box.test", PaperlessLANOnly: true,
		Now: func() time.Time { return time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC) }}
}
