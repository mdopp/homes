package jellyfin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// Owner 2026-12-25: a person's plays by their own user; a playlist is made
// once, private and theirs, then only its songs change, new ones in before
// old ones out; one that is gone is made again; nothing else is written.
func TestGehoertUndFuellen(t *testing.T) {
	var log []string
	liste := map[string][]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		items := func(ids []string) {
			var out []any
			for _, id := range ids {
				out = append(out, map[string]any{"Id": id})
			}
			json.NewEncoder(w).Encode(map[string]any{"Items": out})
		}
		if r.Method != "GET" {
			log = append(log, r.Method+" "+r.URL.Path)
		}
		switch {
		case r.URL.Path == "/Users":
			json.NewEncoder(w).Encode([]any{map[string]any{"Name": "Anna", "Id": "ua"}})
		case r.URL.Path == "/UserViews":
			json.NewEncoder(w).Encode(map[string]any{"Items": []any{map[string]any{"Id": "m", "CollectionType": "music"}, map[string]any{"Id": "b", "CollectionType": "books"}}})
		case r.URL.Path == "/Items" && q.Get("ids") != "":
			if liste[q.Get("ids")] != nil {
				items([]string{q.Get("ids")})
			} else {
				items(nil)
			}
		case r.URL.Path == "/Items":
			if q.Get("userId") != "ua" || q.Get("ParentId") != "m" || q.Get("IncludeItemTypes") != "Audio" {
				t.Errorf("asked %v", q)
			}
			json.NewEncoder(w).Encode(map[string]any{"Items": []any{map[string]any{"Id": "l1", "Name": "Lied", "AlbumArtist": "Alle", "ArtistItems": []any{map[string]any{"Id": "k1", "Name": "Band"}},
				"UserData": map[string]any{"PlayCount": 7, "LastPlayedDate": "2026-12-01T20:00:00Z"}}, map[string]any{"Id": "l2", "Name": "Ohne", "AlbumArtist": "Alle"}}})
		case r.URL.Path == "/Playlists" && r.Method == "POST":
			var in struct {
				Name, UserId string
				Ids          []string
				IsPublic     *bool
			}
			json.NewDecoder(r.Body).Decode(&in)
			if in.UserId != "ua" || in.Name != "Homes: Dein Mix" || in.IsPublic == nil || *in.IsPublic {
				t.Errorf("made %+v", in)
			}
			liste["p1"] = in.Ids
			json.NewEncoder(w).Encode(map[string]any{"Id": "p1"})
		case r.URL.Path == "/Playlists/p1/Items" && r.Method == "GET":
			items(liste["p1"])
		case r.URL.Path == "/Playlists/p1/Items" && r.Method == "POST":
			liste["p1"] = append(liste["p1"], strings.Split(q.Get("ids"), ",")...)
			w.WriteHeader(http.StatusNoContent)
		case r.URL.Path == "/Playlists/p1/Items" && r.Method == "DELETE":
			weg := strings.Split(q.Get("entryIds"), ",")
			liste["p1"] = slices.DeleteFunc(liste["p1"], func(s string) bool { return slices.Contains(weg, s) })
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
	}))
	defer srv.Close()
	c, ctx := &Client{URL: srv.URL, Token: "key"}, context.Background()
	if o, err := c.Musikordner(ctx); err != nil || !slices.Equal(o, []string{"m"}) {
		t.Fatalf("folders %v %v", o, err)
	}
	ls, err := c.Gehoert(ctx, "anna", "m", 5)
	if err != nil || len(ls) != 2 || ls[0].Kuenstler != "Band" || ls[0].KuenstlerID != "k1" || ls[0].Mal != 7 || ls[0].Zuletzt.IsZero() || ls[1].Kuenstler != "Alle" || !ls[1].Zuletzt.IsZero() {
		t.Fatalf("heard %+v %v", ls, err)
	}
	if _, err := c.LiederVon(ctx, "ben", "m", "k1", 5); err != ErrNoUser {
		t.Fatalf("ben: %v", err)
	}
	for _, s := range []struct{ id, lieder, want, log string }{
		{"", "a,b", "a,b", "POST /Playlists"},
		{"p1", "b,c", "b,c", "POST /Playlists/p1/Items|DELETE /Playlists/p1/Items"},
		{"p1", "b,c", "b,c", ""},
		{"weg", "d", "d", "POST /Playlists"},
	} {
		log = nil
		id, err := c.Fuellen(ctx, "anna", s.id, "Homes: Dein Mix", strings.Split(s.lieder, ","))
		if got := strings.Join(liste["p1"], ","); err != nil || id != "p1" || got != s.want || strings.Join(log, "|") != s.log {
			t.Errorf("%+v: %q %v, holds %s, wrote %v", s, id, err, got, log)
		}
	}
}
