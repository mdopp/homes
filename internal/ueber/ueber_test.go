package ueber

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/wikipedia"
)

func artikel(titel, kurz, text string) string {
	return `{"type":"standard","title":"` + titel + `","description":"` + kurz + `","extract":"` + text + `","content_urls":{"mobile":{"page":"https://wiki.example/` + titel + `"}}}`
}

// dienste answers for all of them by path (and Wikidata's id), and counts.
func dienste(t *testing.T, seiten map[string]string) (*Service, *int) {
	t.Helper()
	n := new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*n++
		wer := r.URL.Path
		if id := r.URL.Query().Get("ids"); id != "" {
			wer = id
		}
		if was := r.URL.Query().Get("gsrsearch"); was != "" {
			wer = was
		}
		switch b, da := seiten[wer]; {
		case b == "stumm":
			w.WriteHeader(http.StatusServiceUnavailable)
		case da:
			w.Write([]byte(b))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	f := abruf.Fetcher{AllowPrivate: true}
	return &Service{
		Wiki:  &wikipedia.Client{Base: srv.URL, Daten: srv.URL, Fetch: f},
		Fetch: f, Datei: filepath.Join(t.TempDir(), "ueber.json"), Now: time.Now,
	}, n
}

const wiki = "/api/rest_v1/page/summary/"

func TestBand(t *testing.T) {
	s, _ := dienste(t, map[string]string{
		"haswbstatement:P434=m1":  `{"query":{"pages":{"70":{"title":"Q7"}}}}`,
		"haswbstatement:P434=m2":  `{"query":{"pages":{"80":{"title":"Q8"}}}}`,
		"haswbstatement:P434=m3":  `{"query":{"pages":{"90":{"title":"Q9"}}}}`,
		"haswbstatement:P434=m9":  `{"batchcomplete":""}`,
		"haswbstatement:P434=m5":  "stumm",
		"Q7":                      `{"entities":{"Q7":{"labels":{"mul":{"value":"Nordlicht"}},"sitelinks":{"dewiki":{"title":"Nordlicht (Kiel)"}}}}}`,
		"Q8":                      `{"entities":{"Q8":{"labels":{"de":{"value":"Frida Sund"}},"aliases":{"de":[{"value":"Frida"}]},"sitelinks":{"dewiki":{"title":"Frida Sund"}}}}}`,
		"Q9":                      `{"entities":{"Q9":{"labels":{"de":{"value":"Sturm"}},"sitelinks":{}}}}`,
		wiki + "Nordlicht_(Kiel)": artikel("Nordlicht (Kiel)", "aus Kiel", "Nordlicht spielt See\u00admannslieder."),
		wiki + "Frida_(Band)":     artikel("Frida (Band)", "deutsche Rockband", "Frida ist eine Band."),
		wiki + "Frida":            artikel("Frida", "Sängerin der Fünfziger", "Falsch."),
		wiki + "Sturm":            artikel("Sturm", "starker Wind", "Falsch."),
		wiki + "Insel":            artikel("Insel", "Landmasse im Wasser", "Falsch."),
		wiki + "Hafen":            `{"type":"disambiguation","title":"Hafen","description":"Band","extract":"Hafen steht für"}`,
	})
	s.Kennung = func(_ context.Context, band string) string {
		return map[string]string{"Nordlicht": "m1", "Sturm": "m3", "Frida Band": "m2", "Frida": "m9"}[band]
	}
	for band, will := range map[string]string{
		"Nordlicht": "Nordlicht spielt Seemannslieder.", // by its id, whatever the article is called
		"Sturm":     "",                                 // its id knows no article: the wind is not asked for
		"Insel":     "",                                 // no band
		"Hafen":     "",                                 // a list of what goes by the name
	} {
		if e, err := s.Band(context.Background(), band); err != nil || e.Text != will || (will != "") != (e.Von == "Wikipedia" && e.Link != "") {
			t.Errorf("%s: %+v %v", band, e, err)
		}
	}
	s.Kennung = func(context.Context, string) string { return "m3" } // the collection took it for a namesake
	if e, err := s.Band(context.Background(), "Frida"); err != nil || e.Text != "Frida ist eine Band." {
		t.Errorf("a namesake's id: %+v %v", e, err)
	}
	s.Kennung = func(context.Context, string) string { return "m9" } // Wikidata does not know the id
	if e, err := s.Band(context.Background(), "Frida"); err != nil || e.Text != "Frida ist eine Band." {
		t.Errorf("an unknown id: %+v %v", e, err)
	}
	s.Kennung = func(context.Context, string) string { return "m5" }
	if _, err := s.Band(context.Background(), "Stille"); err == nil {
		t.Error("silence is not „nothing known“")
	}
}

func TestAutor(t *testing.T) {
	s, _ := dienste(t, map[string]string{
		wiki + "Ida_Moor": artikel("Ida Moor", "deutsche Schriftstellerin", "Ida Moor schreibt."),
		wiki + "Jan_Moor": artikel("Jan Moor", "Fußballspieler", "Falsch."),
	})
	for wer, will := range map[string]string{"Ida Moor": "Ida Moor schreibt.", "Jan Moor": "", "Niemand": ""} {
		if e, err := s.Autor(context.Background(), wer); err != nil || e.Text != will {
			t.Errorf("%s: %+v %v", wer, e, err)
		}
	}
}

// A small station is said by its own website (owner 2026-12-28: „Dort steht evtl etwas“).
func TestSender(t *testing.T) {
	s, _ := dienste(t, map[string]string{
		wiki + "Küstenfunk": artikel("Küstenfunk", "deutscher Hörfunksender", "Küstenfunk sendet."),
		"/klein":            `<html><head><meta name="description" content="Jazz und Soul rund um die Uhr, ohne Werbung &amp; ohne Gerede."></head></html>`,
		"/leer":             `<html><head><meta name="description" content="Startseite"></head></html>`,
	})
	da := s.Wiki.Base
	for _, x := range []struct{ name, web, text, von string }{
		{"Küstenfunk", da + "/klein", "Küstenfunk sendet.", "Wikipedia"},
		{"Kleinfunk", da + "/klein", "Jazz und Soul rund um die Uhr, ohne Werbung & ohne Gerede.", "Webseite des Senders"},
		{"Leerfunk", da + "/leer", "", ""},
		{"Ohnefunk", "", "", ""},
	} {
		if e, err := s.Sender(context.Background(), x.name, x.web); err != nil || e.Text != x.text || e.Von != x.von {
			t.Errorf("%s: %+v %v", x.name, e, err)
		}
	}
}

// Asked once for everyone, also that there is nothing; no answer is asked again;
// what is old is said at once and renewed beside it, and never lost.
func TestGemerkt(t *testing.T) {
	seiten := map[string]string{wiki + "Ida_Moor": "stumm"}
	s, n := dienste(t, seiten)
	frage := func(wer string) (string, error) {
		e, err := s.Autor(context.Background(), wer)
		s.warm.Wait()
		return e.Text, err
	}
	if _, err := frage("Ida Moor"); err == nil {
		t.Error("silence is not „nothing known“")
	}
	seiten[wiki+"Ida_Moor"] = artikel("Ida Moor", "Autorin", "Ida Moor schreibt.")
	for range 3 {
		if x, err := frage("Ida Moor"); err != nil || x != "Ida Moor schreibt." {
			t.Errorf("%q %v", x, err)
		}
		frage("Niemand")
	}
	if *n != 3 {
		t.Errorf("asked %d times", *n)
	}
	spaeter := func() { jetzt := s.Now().Add(frisch); s.Now = func() time.Time { return jetzt } }
	spaeter()
	seiten[wiki+"Ida_Moor"] = artikel("Ida Moor", "Autorin", "Ida Moor schreibt weiter.")
	for _, will := range []string{"Ida Moor schreibt.", "Ida Moor schreibt weiter."} {
		if x, _ := frage("Ida Moor"); x != will {
			t.Errorf("%q, want %q", x, will)
		}
	}
	if *n != 4 {
		t.Errorf("renewed once: %d", *n)
	}
	for _, weg := range []string{"stumm", ""} { // nobody answers; the page is gone
		spaeter()
		if seiten[wiki+"Ida_Moor"] = weg; weg == "" {
			delete(seiten, wiki+"Ida_Moor")
		}
		for range 2 {
			if x, _ := frage("Ida Moor"); x != "Ida Moor schreibt weiter." {
				t.Errorf("%q: what is known stays: %q", weg, x)
			}
		}
	}
}

// Every band of the music is known before somebody opens its page.
func TestVorholen(t *testing.T) {
	seiten := map[string]string{
		wiki + "Nordlicht_(Band)": artikel("Nordlicht", "deutsche Band", "Nordlicht spielt."),
		wiki + "Frida_(Band)":     artikel("Frida", "deutsche Band", "Frida singt."),
	}
	s, n := dienste(t, seiten)
	ctx := context.Background()
	s.runde(ctx, []string{"Nordlicht", "Unbekannt"}, 0)
	vorher := *n
	s.runde(ctx, []string{"Nordlicht", "Unbekannt", "Frida"}, 0) // a new one was read in
	if *n != vorher+1 {
		t.Errorf("only the new one is asked about: %d after %d", *n, vorher)
	}
	vorher = *n
	if e, err := s.Band(ctx, "Frida"); err != nil || e.Text != "Frida singt." || *n != vorher {
		t.Errorf("%+v %v, asked %d", e, err, *n-vorher)
	}
	seiten[wiki+"A_(Band)"], seiten[wiki+"B_(Band)"], seiten[wiki+"C_(Band)"] = "stumm", "stumm", "stumm"
	vorher = *n
	s.runde(ctx, []string{"A", "B", "C", "D", "E"}, 0)
	if *n != vorher+3 {
		t.Errorf("a silent service is left alone: %d", *n-vorher)
	}
	zu, stop := context.WithCancel(ctx)
	stop()
	s.Vorholen(zu, func() []string { return nil }, time.Hour, 0)
}
