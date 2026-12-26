package jellyfin

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Ein Album ohne Titel im Lied heißt wie bei Jellyfin (sein Ordner), sonst
// „Ohne Titel“; ein eigener Titel bleibt (Feldbild 2026-12-26: Cover ohne Namen).
func TestJedesAlbumHatEinenNamen(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("IncludeItemTypes") == "MusicAlbum" {
			fmt.Fprint(w, `{"Items":[{"Id":"a1","Name":"Hafenlichter"},{"Id":"a2","Name":" "},{"Id":"a3","Name":"Ordner"}]}`)
			return
		}
		fmt.Fprint(w, `{"Items":[{"Id":"l1","Name":"Eins","AlbumId":"a1"},{"Id":"l2","Name":"Zwei","AlbumId":"a2","Album":""},{"Id":"l3","Name":"Drei","AlbumId":"a3","Album":"Sommer"},{"Id":"l4","Name":"Lose"}]}`)
	}))
	defer srv.Close()
	ls, err := (&Client{URL: srv.URL, Token: "key"}).Alles(t.Context(), "m")
	if err != nil {
		t.Fatal(err)
	}
	for i, will := range []string{"Hafenlichter", "Ohne Titel", "Sommer", ""} {
		if ls[i].Album != will {
			t.Errorf("%s: %q, want %q", ls[i].Titel, ls[i].Album, will)
		}
	}
}
