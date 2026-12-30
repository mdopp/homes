package podcasts

import (
	"context"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/mdopp/homes/internal/abruf"
)

func rahmenBau(name string, inhalt []byte) []byte {
	b := append([]byte(name), 0, 0, 0, 0, 0, 0)
	binary.BigEndian.PutUint32(b[4:], uint32(len(inhalt)))
	return append(b, inhalt...)
}

func tagBau(ks ...Kapitel) []byte {
	var b []byte
	for _, k := range ks {
		x := append([]byte("k\x00"), make([]byte, 16)...)
		binary.BigEndian.PutUint32(x[2:], uint32(k.Start*1000))
		b = append(b, rahmenBau("CHAP", append(x, rahmenBau("TIT2", append([]byte{3}, k.Titel...))...))...)
	}
	n := len(b)
	return append([]byte{'I', 'D', '3', 3, 0, 0, byte(n >> 21 & 127), byte(n >> 14 & 127), byte(n >> 7 & 127), byte(n & 127)}, b...)
}

// Kapitel kommen aus der Tondatei, sonst aus der Liste, die der Feed nennt,
// sonst aus dem Feed selbst oder den Zeiten im Text; die meisten Folgen haben keine.
func TestKapitel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/mit.mp3":
			w.Write(append(tagBau(Kapitel{0, "Anfang"}, Kapitel{61.5, "Der Mond"}), make([]byte, 4096)...))
		case "/liste":
			w.Write([]byte(`{"chapters":[{"startTime":0,"title":"Eins"},{"startTime":5,"title":"Werbung","toc":false},{"startTime":30,"title":"Zwei"}]}`))
		default:
			w.Write([]byte("\xff\xfb kein Tag, nur Ton"))
		}
	}))
	defer srv.Close()
	s := &Service{Fetch: abruf.Fetcher{AllowPrivate: true}}
	feed := `<rss><channel><title>A</title><item><title>x</title><itunes:image href="https://bild.test/1.jpg"/><itunes:duration>10:00</itunes:duration>%s<enclosure url="` + srv.URL
	for name, x := range map[string]struct {
		mehr, ton string
		will      []Kapitel
	}{
		"its sound's own": {"", "/mit.mp3", []Kapitel{{0, "Anfang"}, {61.5, "Der Mond"}}},
		"the feed's list": {`<podcast:chapters url="` + srv.URL + `/liste"/>`, "/ohne.mp3", []Kapitel{{0, "Eins"}, {30, "Zwei"}}},
		"in the feed":     {`<psc:chapters><psc:chapter start="00:00:00" title="Los"/><psc:chapter start="00:02:00.500" title="Weiter"/></psc:chapters>`, "/ohne.mp3", []Kapitel{{0, "Los"}, {120.5, "Weiter"}}},
		"behind the words": {"<description>Heute mit Mia. Du hörst:\n\nRate mal (01:18)\nÜber den Mond (02:18)\n- Wieso? - Frage des Tages (03:47)\nBen lacht (04:42) Von Kim Beispiel.</description>", "/ohne.mp3",
			[]Kapitel{{0, "Anfang"}, {78, "Rate mal"}, {138, "Über den Mond"}, {227, "Wieso? - Frage des Tages"}, {282, "Ben lacht"}}},
		"times of day":     {"<description>Krimi (18:00)\nQuiz (19:00)\nund um (20:15) noch etwas</description>", "/ohne.mp3", nil},
		"in the words":     {`<description>&lt;p&gt;(00:10) Eins&lt;/p&gt;&lt;p&gt;1:20 - Zwei &amp;amp; drei&lt;br&gt;02:30 Vier</description>`, "/ohne.mp3", []Kapitel{{10, "Eins"}, {80, "Zwei & drei"}, {150, "Vier"}}},
		"times, no list":   {`<description>Um 20:15 Uhr geht es los&lt;br&gt;18:00 Uhr Einlass</description>`, "/ohne.mp3", nil},
		"beyond its end":   {`<description>1:00 a&lt;br&gt;2:00 b&lt;br&gt;12:00 c</description>`, "/ohne.mp3", nil},
		"none, as so many": {"", "/ohne.mp3", nil},
	} {
		k, err := lesen([]byte(feed[:len(feed)-len(`%s<enclosure url="`+srv.URL)]+x.mehr+`<enclosure url="`+srv.URL+x.ton+`"/></item></channel></rss>`), "")
		if err != nil || len(k.folgen) != 1 {
			t.Fatalf("%s: %v %+v", name, err, k)
		}
		if f := k.folgen[0]; f.Bild != "https://bild.test/1.jpg" || f.Dauer != 600 {
			t.Errorf("%s: its picture and length: %+v", name, f)
		}
		if ks := s.Kapitel(context.Background(), k.folgen[0]); !reflect.DeepEqual(ks, x.will) {
			t.Errorf("%s: %+v", name, ks)
		}
	}
	for _, raw := range [][]byte{nil, []byte("ID3"), {'I', 'D', '3', 3, 0, 0, 0, 0, 0, 9, 'C', 'H', 'A', 'P', 0, 0, 0, 200, 0, 0, 1}} {
		if ks := ausID3(raw); ks != nil {
			t.Errorf("a broken tag: %+v", ks)
		}
	}
}
