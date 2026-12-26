package jellyfin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// An artist's picture is their own, else an album's; asked for small.
func TestKuenstlerBilder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Artists/AlbumArtists":
			w.Write([]byte(`{"Items":[{"Id":"a","Name":"A","ProviderIds":{"MusicBrainzArtist":"mb"},"ImageTags":{"Primary":"t"}},{"Id":"b","Name":"B"},{"Id":"c","Name":"C"}]}`))
		case "/Items":
			if r.URL.Query().Get("IncludeItemTypes") != "MusicAlbum" || r.URL.Query().Get("ParentId") != "m" {
				t.Errorf("asked %s", r.URL)
			}
			w.Write([]byte(`{"Items":[{"Id":"x","AlbumArtists":[{"Id":"b"}]},{"Id":"y","AlbumArtists":[{"Id":"a"},{"Id":"b"}],"ImageTags":{"Primary":"t"}}]}`))
		case "/Items/y/Images/Primary":
			if r.URL.Query().Get("fillWidth") == "" {
				t.Error("the whole picture")
			}
			w.Write([]byte("jpeg"))
		default:
			t.Errorf("asked %s", r.URL)
		}
	}))
	defer srv.Close()
	c := &Client{URL: srv.URL}
	ks, err := c.AlleKuenstler(context.Background(), "m")
	if err != nil || len(ks) != 3 || ks[0] != (Kuenstler{"a", "A", "mb", "a", "y"}) || ks[1].Bild != "y" || ks[2].Bild != "" {
		t.Fatalf("%+v %v", ks, err)
	}
	if b, err := c.Bild(context.Background(), "y"); string(b) != "jpeg" || err != nil {
		t.Errorf("%q %v", b, err)
	}
}
