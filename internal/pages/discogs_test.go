package pages

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/discogs"
)

// a Discogs that knows Wanda's Amore by barcode and by catalogue number,
// and keeps what was added
func discogsFake(t *testing.T) (*discogs.Regale, *[]string) {
	var added []string
	shelf := []any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ans := func(v any) { json.NewEncoder(w).Encode(v) }
		q := r.URL.Query()
		amore := map[string]any{"id": 11, "title": "Wanda (2) - Amore", "year": "2014", "country": "Germany", "format": []string{"Vinyl", "LP", "Album"}, "label": []string{"Problembär"}, "catno": "PB 011"}
		switch p := r.URL.Path; {
		case p == "/oauth/identity":
			ans(map[string]string{"username": "mdopp"})
		case p == "/oauth/request_token":
			w.Write([]byte("oauth_token=rt&oauth_token_secret=rs"))
		case p == "/oauth/access_token":
			w.Write([]byte("oauth_token=at2&oauth_token_secret=as2"))
		case p == "/database/search" && (q.Get("barcode") == "4006381333931" || q.Get("catno") == "PB 011"):
			ans(map[string]any{"results": []any{amore}})
		case p == "/database/search":
			ans(map[string]any{"results": []any{}})
		case strings.HasPrefix(p, "/users/mdopp/collection/folders/1/releases/"):
			added = append(added, strings.TrimPrefix(p, "/users/mdopp/collection/folders/1/releases/"))
			shelf = append(shelf, map[string]any{"id": 11, "basic_information": map[string]any{"title": "Amore", "year": 2014, "artists": []any{map[string]string{"name": "Wanda (2)"}}}})
			w.WriteHeader(201)
			ans(map[string]any{})
		case p == "/users/mdopp/collection/folders/0/releases":
			ans(map[string]any{"pagination": map[string]int{"pages": 1}, "releases": shelf})
		case strings.HasPrefix(p, "/users/mdopp/wants/"):
			w.WriteHeader(204)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	// Anna has connected her Discogs; Ben has not
	os.WriteFile(filepath.Join(dir, "discogs-konten.json"), []byte(`{"anna":{"name":"mdopp","token":"at","secret":"as"}}`), 0o600)
	return &discogs.Regale{App: &discogs.App{Key: "ck", Secret: "cs", Base: srv.URL, Web: "https://www.discogs.test"}, Dir: dir}, &added
}

// each person connects their own Discogs in the app: back from Discogs, their
// name is said; Ben's return cannot finish Anna's; a refusal is said too
func TestDiscogsZurueck(t *testing.T) {
	dc, _ := discogsFake(t)
	os.Remove(filepath.Join(dc.Dir, "discogs-konten.json"))
	cfg := StartConfig{Discogs: dc, PublicURL: "https://homes.box"}
	verbinden := func() {
		if weiter, err := dc.Verbinden(context.Background(), "anna", "https://homes.box"+DiscogsZurueckPath); err != nil || weiter != "https://www.discogs.test/oauth/authorize?oauth_token=rt" {
			t.Fatalf("%q %v", weiter, err)
		}
	}
	verbinden()
	zurueck := func(wer, frage string) string {
		_, body, _ := familyPageAs(t, DiscogsZurueck, cfg, "GET", DiscogsZurueckPath+frage, wer, "family")
		mustContain(t, body, "<h1>Discogs</h1>", saysDiscogsWeiter)
		return body
	}
	mustContain(t, zurueck("ben", "?oauth_token=rt&oauth_verifier=v"), discogs.ErrFremd.Error())
	verbinden()
	mustContain(t, zurueck("anna", "?oauth_token=rt&oauth_verifier=v"), "Verbunden: Homes nutzt jetzt dein Discogs-Konto „mdopp“.")
	if _, ok := dc.For("anna"); !ok {
		t.Fatal("not kept")
	}
	mustContain(t, zurueck("ben", "?denied=rt"), "abgelehnt")
	if _, ok := dc.For("ben"); ok {
		t.Error("ben is connected")
	}
	for _, pfad := range []string{"/discogs", DiscogsZurueckPath + "/x"} {
		if code, _, _ := familyPage(t, DiscogsZurueck, cfg, "GET", pfad, "family"); code != http.StatusNotFound {
			t.Errorf("%s → %d", pfad, code)
		}
	}
	if code, _, _ := familyPage(t, DiscogsZurueck, StartConfig{}, "GET", DiscogsZurueckPath, "family"); code != http.StatusNotFound {
		t.Errorf("without Discogs → %d", code)
	}
}
