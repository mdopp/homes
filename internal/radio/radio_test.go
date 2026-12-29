package radio

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/abruf"
)

func haus(t *testing.T) (*Service, string) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/live", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "audio/mpeg")
		w.Header().Set("icy-name", `Radio "Nord", live`)
		w.Write([]byte("sound"))
	})
	mux.HandleFunc("/seite", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("<html>")) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	mux.HandleFunc("/liste.pls", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "audio/x-scpls")
		w.Write([]byte("[playlist]\nFile1=" + srv.URL + "/live\n"))
	})
	mux.HandleFunc("/json/stations/search", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("name") {
		case "weg":
			http.Error(w, "x", http.StatusServiceUnavailable)
		default:
			w.Write([]byte(`[{"name":" Nord, 1 (https) | MP3 128k","url_resolved":"https://nord.example/1","favicon":"https://nord.example/1.png","hls":0},
				{"name":"nord 1","url_resolved":"https://nord.example/zwei","hls":0},
				{"name":"Nur HLS","url_resolved":"https://nord.example/x.m3u8","hls":1},
				{"name":"Alt","url_resolved":"http://alt.example/a","favicon":"http://alt.example/a.png","hls":0}]`))
		}
	})
	mux.HandleFunc("/json/stations/byurl", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Query().Get("url"), "/live") {
			w.Write([]byte(`[{"name":"Nord","url_resolved":"x","favicon":"https://nord.example/l.png","homepage":" https://nord.example/ ","tags":"ard,pop,top 40,charts,#,rock,jazz","state":"Bremen"}]`))
			return
		}
		w.Write([]byte("[]"))
	})
	s := Open(t.TempDir())
	s.Fetch, s.Verzeichnis = abruf.Fetcher{AllowPrivate: true}, srv.URL
	return s, srv.URL
}

func schreib(t *testing.T, s *Service, datei, was string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(s.Dir, datei), []byte(was), 0o644); err != nil {
		t.Fatal(err)
	}
}

func namen(ss []Sender) string {
	var ns []string
	for _, x := range ss {
		ns = append(ns, x.Name)
	}
	return strings.Join(ns, "|")
}

const alt = "#EXTM3U\r\n#EXTINF:-1 tvg-logo=\"https://b.example/b.png\" group-title=\"A,B\",Berta FM\r\nhttp://b.example/live\r\n#EXTINF:-1,Caesar\r\n#EXTVLCOPT:x\r\nhttp://c.example/live\r\n"

func TestListeLesenUndWegnehmen(t *testing.T) {
	s, _ := haus(t)
	schreib(t, s, "alt.m3u", alt)
	schreib(t, s, "Anton.strm", "http://a.example/live\n")
	schreib(t, s, ".anton.m3u", "http://versteckt.example/\n")
	alle, err := s.lesen()
	if err != nil || namen(alle) != "Anton|Berta FM|Caesar" || alle[1].Bild != "https://b.example/b.png" {
		t.Fatalf("%v %+v", err, alle)
	}
	s.Verzeichnis, s.Fetch = "http://127.0.0.1:1", abruf.Fetcher{} // for the names nobody is asked
	if ns, err := s.Namen(); err != nil || namen(ns) != "Anton|Berta FM|Caesar" || len(s.mehr)+len(s.stroeme) != 0 {
		t.Errorf("the names: %v %+v", err, ns)
	}
	for _, u := range []string{"http://c.example/live", "http://a.example/live"} {
		if err := s.Weg(u); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(filepath.Join(s.Dir, "alt.m3u"))
	if want := "#EXTM3U\n#EXTINF:-1 tvg-logo=\"https://b.example/b.png\" group-title=\"A,B\",Berta FM\nhttp://b.example/live\n"; string(b) != want {
		t.Errorf("alt.m3u = %q", b)
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "Anton.strm")); !os.IsNotExist(err) {
		t.Error("Anton.strm is still there")
	}
}

func TestDazuUndWiederWeg(t *testing.T) {
	s, _ := haus(t)
	ctx := context.Background()
	for range 2 { // the second changes nothing
		if _, err := s.Dazu(ctx, Sender{URL: "https://n.example/live", Name: "Nord,\n\"eins\"", Bild: "https://n.example/n.png", Text: "Pop, Rock · \"Bremen\""}); err != nil {
			t.Fatal(err)
		}
	}
	s.Dazu(ctx, Sender{URL: "https://s.example/live", Name: "Süd", Bild: "javascript:x"})
	b, _ := os.ReadFile(filepath.Join(s.Dir, eigene))
	if want := "#EXTM3U\n#EXTINF:-1 tvg-logo=\"https://n.example/n.png\" group-title=\"Pop, Rock · Bremen \",Nord eins\nhttps://n.example/live\n#EXTINF:-1,Süd\nhttps://s.example/live\n"; string(b) != want {
		t.Fatalf("%q", b)
	}
	if err := s.Weg("https://n.example/live"); err != nil {
		t.Fatal(err)
	}
	if alle, _ := s.lesen(); namen(alle) != "Süd" {
		t.Errorf("%+v", alle)
	}
	for _, x := range []struct {
		neu  Sender
		want error
	}{{Sender{URL: "ftp://x", Name: "x"}, abruf.ErrNoAddress}, {Sender{URL: "https://x.example/", Name: ` ," `}, ErrName}} {
		if _, err := s.Dazu(ctx, x.neu); err != x.want {
			t.Errorf("%+v: %v", x.neu, err)
		}
	}
	s.Fetch.AllowPrivate = false
	if _, err := s.Dazu(ctx, Sender{URL: "http://192.168.1.5/live", Name: "x"}); err != abruf.ErrPrivate {
		t.Errorf("the house's own address: %v", err)
	}
}

func TestIstEinSender(t *testing.T) {
	s, _ := haus(t)
	schreib(t, s, "sender.m3u", "#EXTM3U\n#EXTINF:-1,Eins\nhttp://eins.example:80/live\n")
	for a, want := range map[string]bool{"http://eins.example:80/live": true, "https://eins.example/live": true, "https://eins.example/": false, "": false} {
		if s.Ist(t.Context(), a) != want {
			t.Errorf("%q: %v", a, !want)
		}
	}
}

func TestSuchen(t *testing.T) {
	s, u := haus(t)
	ctx := context.Background()
	schreib(t, s, "Alt.strm", "http://alt.example/a")
	g, err := s.Suchen(ctx, " nord ")
	if err != nil || namen(g) != "Nord 1|Alt" || g[0].Bild == "" || g[0].Da || !g[1].Da || g[1].Bild != "" {
		t.Fatalf("%v %+v", err, g)
	}
	if _, err := s.Suchen(ctx, "weg"); err != ErrStumm {
		t.Errorf("a silent directory: %v", err)
	}
	for _, link := range []string{u + "/live", u + "/liste.pls"} {
		if g, err := s.Suchen(ctx, link); err != nil || len(g) != 1 || g[0].URL != u+"/live" || g[0].Name != "Radio Nord live" {
			t.Errorf("%s: %v %+v", link, err, g)
		}
	}
	if _, err := s.Suchen(ctx, u+"/seite"); err != ErrKein {
		t.Errorf("a page: %v", err)
	}
}

// A phone gets only a secure address; the test's station has none.
func TestStromNurSicher(t *testing.T) {
	s, u := haus(t)
	schreib(t, s, "X.strm", u+"/live")
	if alle, err := s.Alle(context.Background()); err != nil || len(alle) != 1 || alle[0].Strom != "" {
		t.Errorf("%v %+v", err, alle)
	}
}
