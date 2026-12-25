package radio

import (
	"context"
	"testing"
)

// Owner 2026-12-25: „kann man zu den Radiosendern noch etwas schreiben?“
func TestWasEinSenderSpielt(t *testing.T) {
	for _, x := range []struct {
		e    eintrag
		want string
	}{
		{eintrag{Tags: "ard,pop,Public Radio,ROCK, wdr", Land: "Nordrhein-Westfalen"}, "Pop, Rock · Nordrhein-Westfalen"},
		{eintrag{Tags: "charts,top 40,news,talk,jazz"}, "Charts, Nachrichten, Gespräche"},
		{eintrag{Tags: "#,top100", Land: " Berlin "}, "Berlin"},
		{eintrag{}, ""},
	} {
		if got := x.e.text(); got != x.want {
			t.Errorf("%+v = %q, want %q", x.e, got, x.want)
		}
	}
}

func TestDieListeWirdErgaenzt(t *testing.T) {
	s, u := haus(t)
	schreib(t, s, "sender.m3u", "#EXTM3U\n#EXTINF:-1,Nord\n"+u+"/live\n#EXTINF:-1 group-title=\"Unser Lieblingssender\",Süd\n"+u+"/live?s\n")
	for range 2 { // the second time without asking
		alle, err := s.Alle(context.Background())
		if err != nil || len(alle) != 2 {
			t.Fatalf("%v %+v", err, alle)
		}
		if a := alle[0]; a.Text != "Pop, Charts, Rock · Bremen" || a.Bild != "https://nord.example/l.png" || a.Web != "https://nord.example/" {
			t.Errorf("from the directory: %+v", a)
		}
		if alle[1].Text != "Unser Lieblingssender" {
			t.Errorf("what the list says stays: %+v", alle[1])
		}
		s.Verzeichnis = "http://127.0.0.1:1"
	}
}

// Owner, 2026-12-25: „ich hätte gerne einen Link auf die Seite des Senders“.
func TestSeite(t *testing.T) {
	for a, soll := range map[string]string{" https://nord.example/ ": "https://nord.example/", "http://alt.example": "http://alt.example", "": "", "nord.example": "", "javascript:alert(1)": "", "https://": "", "https://a@b.example/": ""} {
		if g := seite(a); g != soll {
			t.Errorf("seite(%q) = %q, want %q", a, g, soll)
		}
	}
}
