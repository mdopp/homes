package napi

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/ha/hafake"
	"github.com/mdopp/homes/internal/jellyfin"
	"github.com/mdopp/homes/internal/listenbrainz"
	"github.com/mdopp/homes/internal/lrclib"
	"github.com/mdopp/homes/internal/mix"
	"github.com/mdopp/homes/internal/sammlung"
)

// falschesJellyfin answers as Jellyfin 12.4 does (its controllers read
// 2026-12-25): anna and ben, two songs of one album, playlists by owner. A
// film is there too, which the music must never touch.
type falschesJellyfin struct {
	t        *testing.T
	herz     map[string]bool // user/item
	mal      map[string]int
	listen   map[string][]string
	namen    map[string]string
	wem      map[string]string
	weg      []string
	bereich  string
	kaputt   bool
	sammlung *sammlung.Service
	gemessen int
	viele    int           // so many songs more
	gelesen  atomic.Int32  // answers about the whole collection
	haelt    chan struct{} // it waits with them until this is closed
	worte    func() ([]lrclib.Zeile, error)
	gefragt  []string // songs whose words were asked for outside
}

func (j *falschesJellyfin) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q, p := r.URL.Query(), r.URL.Path
	aus := func(items ...any) { json.NewEncoder(w).Encode(map[string]any{"Items": append([]any{}, items...)}) }
	user := q.Get("userId")
	switch {
	case !strings.Contains(r.Header.Get("Authorization"), `Token="key"`):
		w.WriteHeader(401)
	case j.kaputt:
		w.WriteHeader(500)
	case p == "/Users":
		json.NewEncoder(w).Encode([]any{map[string]any{"Name": "anna", "Id": "ua"}, map[string]any{"Name": "ben", "Id": "ub"}})
	case p == "/Items" && q.Get("IncludeItemTypes") == "Audio":
		lied := func(id, name string, nr int) any {
			return map[string]any{"Id": id, "Name": name, "Album": "Hafenjahre", "AlbumId": "a1", "AlbumArtist": "Nordlicht", "AlbumArtists": []any{map[string]any{"Id": "b1", "Name": "Nordlicht"}}, "Artists": []string{"Nordlicht", "Moos"}, "IndexNumber": nr,
				"Genres": []string{"Pop"}, "NormalizationGain": -4.26, "RunTimeTicks": 2_400_000_000, "DateCreated": "2026-12-01T20:00:00Z",
				"UserData": map[string]any{"PlayCount": j.mal[user+"/"+id], "IsFavorite": j.herz[user+"/"+id]}}
		}
		alle := []any{lied("l1", "Ablegen", 1), lied("l2", "Salz", 2)}
		for i := range j.viele {
			alle = append(alle, lied("v"+strconv.Itoa(i), "Lied", 1))
		}
		alle = slices.DeleteFunc(alle, func(l any) bool {
			id := l.(map[string]any)["Id"].(string)
			return q.Get("Filters") == "IsPlayed" && j.mal[user+"/"+id] == 0 || q.Get("Filters") == "IsFavorite" && !j.herz[user+"/"+id]
		})
		if q.Get("Filters") == "" {
			if user != "" { // what an account may see, for its guests
				alle = slices.DeleteFunc(alle, func(l any) bool { return user == "ub" && l.(map[string]any)["Id"] == "l2" })
				aus(alle...)
				return
			}
			if strings.Contains(q.Get("Fields"), "MediaSources") {
				j.t.Errorf("the whole collection is read as everybody has it, without sizes: %v", q)
			}
			j.gelesen.Add(1)
			if j.haelt != nil {
				<-j.haelt
			}
		}
		ab, _ := strconv.Atoi(q.Get("StartIndex"))
		n, err := strconv.Atoi(q.Get("Limit"))
		if err != nil || n > 1000 {
			j.t.Errorf("asked for %q songs at once", q.Get("Limit"))
		}
		ab = min(ab, len(alle))
		aus(alle[ab:min(ab+n, len(alle))]...)
	case p == "/Items" && q.Get("IncludeItemTypes") == "MusicAlbum":
		if j.herz[user+"/a1"] {
			aus(map[string]any{"Id": "a1"})
		} else {
			aus()
		}
	case p == "/Artists/AlbumArtists" && q.Get("isFavorite") == "true":
		if j.herz[user+"/b1"] {
			aus(map[string]any{"Id": "b1"})
		} else {
			aus()
		}
	case p == "/Items" && q.Get("IncludeItemTypes") == "Playlist":
		var out []any
		for _, id := range slices.Sorted(maps.Keys(j.wem)) {
			von := j.wem[id]
			if q.Get("ids") == id || q.Get("ids") == "" && (von == user || id == "offen") {
				out = append(out, map[string]any{"Id": id, "Name": j.namen[id], "Type": "Playlist", "MediaType": "Audio", "CanDelete": von == user || user == "ua"}) // anna is an administrator
			}
		}
		aus(out...)
	case p == "/Playlists":
		var in struct {
			Name, UserId string
			Ids          []string
		}
		json.NewDecoder(r.Body).Decode(&in)
		id := "neu" + strconv.Itoa(len(j.namen))
		j.listen[id], j.namen[id], j.wem[id] = in.Ids, in.Name, in.UserId
		json.NewEncoder(w).Encode(map[string]any{"Id": id})
	case strings.HasPrefix(p, "/Playlists/"):
		id := strings.Split(p, "/")[2]
		switch r.Method {
		case "GET":
			var out []any
			for _, l := range j.listen[id] {
				out = append(out, map[string]any{"Id": l})
			}
			aus(out...)
		case "POST":
			if j.wem[id] != user {
				w.WriteHeader(403)
				return
			}
			if q.Get("ids") != "" {
				ab := len(j.listen[id])
				if q.Has("position") {
					n, _ := strconv.Atoi(q.Get("position"))
					ab = min(n, ab)
				}
				j.listen[id] = slices.Insert(j.listen[id], ab, strings.Split(q.Get("ids"), ",")...)
			}
			w.WriteHeader(204)
		case "DELETE":
			j.listen[id] = slices.DeleteFunc(j.listen[id], func(l string) bool { return l == q.Get("entryIds") })
			w.WriteHeader(204)
		}
	case r.Method == "DELETE" && strings.HasPrefix(p, "/Items/"):
		id := strings.TrimPrefix(p, "/Items/")
		j.weg = append(j.weg, id)
		delete(j.wem, id)
		w.WriteHeader(204)
	case strings.HasPrefix(p, "/UserFavoriteItems/"):
		j.herz[user+"/"+strings.TrimPrefix(p, "/UserFavoriteItems/")] = r.Method == "POST"
		w.Write([]byte("{}"))
	case strings.HasPrefix(p, "/UserPlayedItems/"):
		if _, err := time.Parse("20060102150405", q.Get("datePlayed")); err != nil {
			j.t.Errorf("played at %q", q.Get("datePlayed"))
		}
		j.mal[user+"/"+strings.TrimPrefix(p, "/UserPlayedItems/")]++
		w.Write([]byte("{}"))
	case p == "/Audio/l1/Lyrics":
		io.WriteString(w, `{"Metadata":{},"Lyrics":[{"Text":"Leinen los ","Start":125000000},{"Text":"Und weiter"}]}`)
	case strings.HasSuffix(p, "/Lyrics"):
		w.WriteHeader(404)
	case strings.HasSuffix(p, "/stream.pcm"):
		j.gemessen++
		if q.Get("audioCodec") != "pcm_s16le" || q.Get("audioSampleRate") != "8000" || q.Get("audioChannels") != "1" {
			j.t.Errorf("raw sound asked as %v", q)
		}
		sek := 240 // the second half twice as loud
		if strings.Contains(p, "/l2/") {
			sek = 100 // broken off
		}
		roh := make([]byte, 0, sek*16000)
		for i := range sek * 8000 {
			v := int16(4000)
			if i >= sek*4000 {
				v = -8000
			}
			roh = append(roh, byte(v), byte(uint16(v)>>8))
		}
		w.Write(roh)
	case strings.HasPrefix(p, "/Audio/"):
		w.Header().Set("Content-Type", "audio/flac")
		if strings.HasSuffix(p, ".mp3") {
			w.Header().Set("Content-Type", "audio/mpeg")
			w.Write([]byte("klein"))
			return
		}
		j.bereich = r.Header.Get("Range")
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader("0123456789"))
	case strings.HasSuffix(p, "/Images/Primary"):
		w.Write([]byte("bild"))
	default:
		j.t.Errorf("unexpected %s %s", r.Method, r.URL)
		w.WriteHeader(404)
	}
}

// Nobody hears another band along with these.
func (j *falschesJellyfin) Aehnlich(context.Context, string) ([]listenbrainz.Band, error) {
	return nil, nil
}
func (j *falschesJellyfin) Namen(context.Context, []string) (map[string][]string, error) {
	return nil, nil
}

func (j *falschesJellyfin) MeistGehoert(context.Context, string) ([]string, error) { return nil, nil }
func (j *falschesJellyfin) Band(_ context.Context, n string) (string, string, error) {
	return n, "mb", nil
}

func (j *falschesJellyfin) Titel(ctx context.Context, ids []string) (map[string]string, error) {
	return nil, nil
}

// The bar's wave is measured once and kept; one broken off is no wave. The
// words with their times, none for a song without; a mix starts with its song.
func TestWelleTextUndMixAusEinemLied(t *testing.T) {
	s, j := musikHaus(t)
	for range 2 {
		w := s.will(200, "GET", "/napi/hoeren/musik/welle/l1", "dev1", "")["welle"].([]any)
		if len(w) != 120 || w[0] != 50.0 || w[59] != 50.0 || w[60] != 100.0 || w[119] != 100.0 {
			t.Errorf("wave: %v", w)
		}
	}
	if j.gemessen != 1 {
		t.Errorf("measured %d times", j.gemessen)
	}
	s.will(502, "GET", "/napi/hoeren/musik/welle/l2", "dev1", "")
	s.will(404, "GET", "/napi/hoeren/musik/welle/film", "dev1", "")
	zs := s.will(200, "GET", "/napi/hoeren/musik/text/l1", "dev1", "")["zeilen"].([]any)
	if a, b := zs[0].(map[string]any), zs[1].(map[string]any); a["ab"] != 12.5 || a["text"] != "Leinen los" || b["ab"] != nil {
		t.Errorf("words: %v", zs)
	}
	worte := func() []any {
		return s.will(200, "GET", "/napi/hoeren/musik/text/l2", "dev1", "")["zeilen"].([]any)
	}
	j.worte = func() ([]lrclib.Zeile, error) { return nil, errors.New("not now") }
	if zs := worte(); len(zs) != 0 {
		t.Errorf("words nobody gave: %v", zs)
	}
	j.worte = func() ([]lrclib.Zeile, error) { return []lrclib.Zeile{{Text: "Ahoi"}}, nil }
	for range 2 { // a failure is not kept, words are
		if zs := worte(); len(zs) != 1 || zs[0].(map[string]any)["text"] != "Ahoi" {
			t.Errorf("words from outside: %v", zs)
		}
	}
	if !slices.Equal(j.gefragt, []string{"Nordlicht/Salz", "Nordlicht/Salz"}) {
		t.Errorf("asked outside for %v, want only the song without words, and once it is known no more", j.gefragt)
	}
	s.will(404, "GET", "/napi/hoeren/musik/text/film", "dev1", "")
	if ls := s.will(200, "GET", "/napi/hoeren/musik/mix/l2", "dev1", "")["lieder"].([]any); len(ls) != 2 || ls[0] != "l2" || ls[1] != "l1" {
		t.Errorf("mix: %v", ls)
	}
	s.will(404, "GET", "/napi/hoeren/musik/mix/film", "dev1", "")
}

func musikHaus(t *testing.T) (spielerHaus, *falschesJellyfin) {
	t.Helper()
	j := &falschesJellyfin{t: t, herz: map[string]bool{"ua/l1": true}, mal: map[string]int{}, listen: map[string][]string{"p1": {"l1", "l2", "film"}, "pb": {"l1"}, "offen": {"l2"}},
		namen: map[string]string{"p1": "Fürs Kochen", "pb": "Bens", "offen": "Für alle"}, wem: map[string]string{"p1": "ua", "pb": "ub", "offen": "ub"}}
	srv := httptest.NewServer(j)
	t.Cleanup(srv.Close)
	hafk, h := houseWith(t, func(cfg *Config) {
		cfg.Validate = StaticValidator([]string{"dev1", "dev2", "dev3"})
		cfg.Whoami = func(b string) (string, bool) {
			p := map[string]string{"dev1": "anna", "dev2": "ben"}[b]
			return p, p != ""
		}
		ordner := func(context.Context) ([]string, error) { return []string{"m"}, nil }
		cfg.Sammlung = sammlung.Neu(&jellyfin.Client{URL: srv.URL, Token: "key"}, ordner, mix.Open(nil, ordner, j, j, t.TempDir(), time.UTC), t.TempDir())
		j.sammlung = cfg.Sammlung
		cfg.Sammlung.Worte = func(_ context.Context, band, titel string, _ float64) ([]lrclib.Zeile, error) {
			j.gefragt = append(j.gefragt, band+"/"+titel)
			return j.worte()
		}
	})
	return spielerHaus{t: t, h: h, ha: hafk}, j
}

func (s spielerHaus) will(code int, method, path, bearer, body string) map[string]any {
	s.t.Helper()
	rec, out := s.frag(method, path, bearer, body)
	if rec.Code != code {
		s.t.Fatalf("%s %s: %d %s, want %d", method, path, rec.Code, rec.Body, code)
	}
	return out
}

// The whole collection at once, as the asker has it: her heart, not his; her
// playlists, without what is no music; unchanged, nothing is sent again.
func TestDieSammlungJePerson(t *testing.T) {
	s, _ := musikHaus(t)
	out := s.will(200, "GET", "/napi/hoeren/musik", "dev1", "")
	l := out["lieder"].([]any)[0].(map[string]any)
	if l["titel"] != "Ablegen" || l["von"] != "Nordlicht, Moos" || l["band"] != "Nordlicht" || l["album_id"] != "a1" || l["dauer"] != 240.0 || l["herz"] != true || l["dazu_ms"] == nil || l["db"] != -4.3 {
		t.Errorf("a song: %v", l)
	}
	namen := map[string]any{}
	for _, p := range out["playlists"].([]any) {
		p := p.(map[string]any)
		namen[p["name"].(string)] = len(p["lieder"].([]any))
	}
	if len(namen) != 2 || namen["Fürs Kochen"] != 2 || namen["Für alle"] != 1 {
		t.Errorf("playlists: %v", namen)
	}
	if b := s.will(200, "GET", "/napi/hoeren/musik", "dev2", ""); b["lieder"].([]any)[0].(map[string]any)["herz"] != nil {
		t.Error("ben sees anna's heart")
	}
	s.will(403, "GET", "/napi/hoeren/musik", "dev3", "")
	rec, _ := s.frag("GET", "/napi/hoeren/musik", "dev1", "", "Accept-Encoding", "gzip")
	z, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	if raw, _ := io.ReadAll(z); !strings.Contains(string(raw), "Ablegen") {
		t.Errorf("packed: %s", raw)
	}
	if rec, _ := s.frag("GET", "/napi/hoeren/musik", "dev1", "", "If-None-Match", rec.Header().Get("ETag")); rec.Code != 304 || rec.Body.Len() != 0 {
		t.Errorf("unchanged: %d %s", rec.Code, rec.Body)
	}
}

// A household has tens of thousands of songs (26,000 at the first real one, whose
// phone waited in vain on 2026-12-25): they are read in parts, once, and beside
// what is asked; only what is the person's own is asked each time.
func TestEineGrosseSammlung(t *testing.T) {
	s, j := musikHaus(t)
	j.viele, j.haelt = 2500, make(chan struct{})
	zwei := make(chan int, 2)
	for range 2 {
		go func() {
			rec, out := s.frag("GET", "/napi/hoeren/musik", "dev1", "")
			ls, _ := out["lieder"].([]any)
			zwei <- rec.Code*10000 + len(ls)
		}()
	}
	for j.gelesen.Load() == 0 {
		time.Sleep(time.Millisecond)
	}
	close(j.haelt)
	for range 2 {
		if n := <-zwei; n != 200*10000+2502 {
			t.Errorf("status and songs: %d", n)
		}
	}
	s.will(200, "POST", "/napi/hoeren/musik/herz", "dev1", `{"id":"v2499","an":true}`)
	out := s.will(200, "GET", "/napi/hoeren/musik", "dev1", "")
	if l := out["lieder"].([]any)[2501].(map[string]any); l["id"] != "v2499" || l["herz"] != true {
		t.Errorf("the last one with her heart: %v", l)
	}
	if n := j.gelesen.Load(); n != 3 {
		t.Errorf("the collection was read with %d answers, want 3 for all of it", n)
	}
}

// The key opens everything in Jellyfin; the phone gets songs and covers of the
// music only.
func TestNurMusikGehtHinaus(t *testing.T) {
	s, j := musikHaus(t)
	rec, _ := s.frag("GET", "/napi/hoeren/musik/lied/l1", "dev1", "", "Range", "bytes=4-")
	if rec.Code != 206 || rec.Body.String() != "456789" || j.bereich != "bytes=4-" || rec.Header().Get("Content-Type") != "audio/flac" {
		t.Errorf("a range: %d %q", rec.Code, rec.Body)
	}
	if rec, _ := s.frag("GET", "/napi/hoeren/musik/lied/l1?klein=1", "dev1", ""); rec.Code != 200 || rec.Body.String() != "klein" {
		t.Errorf("small: %d %q", rec.Code, rec.Body)
	}
	if rec, _ := s.frag("GET", "/napi/hoeren/musik/bild/a1", "dev1", ""); rec.Code != 200 || rec.Body.String() != "bild" {
		t.Errorf("a cover: %d", rec.Code)
	}
	for _, p := range []string{"lied/film", "bild/film", "lied/..%2F..%2FUsers"} {
		s.will(404, "GET", "/napi/hoeren/musik/"+p, "dev1", "")
	}
	s.will(404, "POST", "/napi/hoeren/musik/herz", "dev1", `{"id":"film","an":true}`)
	s.will(403, "GET", "/napi/hoeren/musik/lied/l1", "dev3", "")
}

func TestHerzUndGehoert(t *testing.T) {
	s, j := musikHaus(t)
	s.will(200, "POST", "/napi/hoeren/musik/herz", "dev1", `{"id":"l2","an":true}`)
	s.will(200, "POST", "/napi/hoeren/musik/herz", "dev1", `{"id":"l1","an":false}`)
	s.will(200, "POST", "/napi/hoeren/musik/herz", "dev1", `{"id":"a1","an":true}`)
	s.will(200, "POST", "/napi/hoeren/musik/herz", "dev1", `{"id":"b1","an":true}`)
	b := s.will(200, "GET", "/napi/hoeren/musik", "dev1", "")
	if !reflect.DeepEqual(b["herz_alben"], []any{"a1", "b1"}) || b["lieder"].([]any)[0].(map[string]any)["band_id"] != "b1" {
		t.Errorf("an album's and a band's heart: %v", b["herz_alben"])
	}
	if !j.herz["ua/l2"] || j.herz["ua/l1"] || !j.herz["ua/a1"] || j.herz["ub/l2"] {
		t.Errorf("hearts: %v", j.herz)
	}
	jetzt := strconv.FormatInt(time.Now().Add(-time.Hour).UnixMilli(), 10)
	out := s.will(200, "POST", "/napi/hoeren/musik/gehoert", "dev2", `{"lieder":[{"id":"l1","am_ms":`+jetzt+`},{"id":"weg","am_ms":`+jetzt+`},{"id":"l2","am_ms":5}]}`)
	if out["genommen"] != 3.0 || j.mal["ub/l1"] != 1 || j.mal["ub/l2"] != 0 || len(j.mal) != 1 {
		t.Errorf("counted %v: %v", out, j.mal)
	}
	s.will(200, "POST", "/napi/hoeren/musik/nicht", "dev1", `{"id":"l2"}`)
	j.kaputt = true
	if rec, _ := s.frag("GET", "/napi/hoeren/musik", "dev1", ""); rec.Code != 502 || !strings.Contains(rec.Body.String(), "antwortet gerade nicht") {
		t.Errorf("silent: %d %s", rec.Code, rec.Body)
	}
}

// A person changes their own playlists only: not another's, also not as an
// administrator, and the key never deletes anything that is no playlist.
func TestPlaylists(t *testing.T) {
	s, j := musikHaus(t)
	tun := func(code int, wer, body string) map[string]any {
		t.Helper()
		return s.will(code, "POST", "/napi/hoeren/musik/playlist", wer, body)
	}
	id := tun(200, "dev2", `{"was":"neu","name":" Lauf ","lieder":["l1"]}`)["id"].(string)
	if j.namen[id] != "Lauf" || j.wem[id] != "ub" {
		t.Errorf("made %q for %q", j.namen[id], j.wem[id])
	}
	tun(200, "dev2", `{"was":"dazu","id":"`+id+`","lieder":["l2"]}`)
	tun(200, "dev2", `{"was":"schieben","id":"`+id+`","lied":"l2","nach":0}`)
	if !slices.Equal(j.listen[id], []string{"l2", "l1"}) {
		t.Errorf("moved: %v", j.listen[id])
	}
	tun(200, "dev2", `{"was":"raus","id":"`+id+`","lied":"l1"}`)
	neu := tun(200, "dev2", `{"was":"nennen","id":"`+id+`","name":"Laufen"}`)["id"].(string)
	if neu == id || j.namen[neu] != "Laufen" || !slices.Equal(j.listen[neu], []string{"l2"}) || !slices.Equal(j.weg, []string{id}) {
		t.Errorf("renamed: %v %v", j.listen, j.weg)
	}
	tun(200, "dev2", `{"was":"weg","id":"`+neu+`"}`)
	j.weg = nil
	for _, b := range []string{`{"was":"weg","id":"pb"}`, `{"was":"weg","id":"offen"}`, `{"was":"weg","id":"l1"}`, `{"was":"weg","id":"film"}`, `{"was":"weg"}`, `{"was":"raus","id":"pb","lied":"l1"}`,
		`{"was":"nennen","id":"pb","name":"Meins"}`, `{"was":"dazu","id":"p1","lieder":["film"]}`} {
		tun(404, "dev1", b)
	}
	if len(j.weg) != 0 || len(j.listen["pb"]) != 1 {
		t.Errorf("another's: %v %v", j.weg, j.listen)
	}
	for _, b := range []string{`{"was":"neu","name":" "}`, `{"was":"neu","name":"Homes: Dein Mix"}`, `{"was":"alles"}`, `x`} {
		tun(400, "dev1", b)
	}
}

// A list on a speaker: Music Assistant's players only, by the songs' ids; only
// from home.
func TestMusikAufDemLautsprecher(t *testing.T) {
	s, j := musikHaus(t)
	boxAn(s.ha)
	out := s.will(200, "GET", "/napi/hoeren/musik/lautsprecher", "dev1", "")
	if b := out["lautsprecher"].([]any); len(b) != 1 || b[0].(map[string]any)["entity_id"] != "media_player.kueche_ma" {
		t.Fatalf("speakers: %v", b)
	}
	s.will(404, "POST", "/napi/hoeren/musik/lautsprecher", "dev1", `{"entity_id":"media_player.kueche","lieder":["l1"]}`)
	s.will(404, "POST", "/napi/hoeren/musik/lautsprecher", "dev1", `{"entity_id":"media_player.kueche_ma","lieder":["film"]}`)
	s.will(404, "POST", "/napi/hoeren/musik/lautsprecher", "dev1", `{"entity_id":"media_player.kueche_ma","lieder":[]}`)
	// a song that is gone from the collection does not silence the row (2026-12-27)
	if gibt, err := j.sammlung.Vorhanden(context.Background(), []string{"weg", "l1"}); err != nil || len(gibt) != 1 || gibt[0] != "l1" {
		t.Errorf("a row with a song that is gone: %v %v", gibt, err)
	}
	d := s.will(200, "POST", "/napi/hoeren/musik/lautsprecher/steuern", "dev1", `{"entity_id":"media_player.kueche_ma","was":"stand"}`)
	if d["da"] != true || d["titel"] != "Ablegen" || d["von"] != "Nordlicht" || d["laut"] != 0.4 {
		t.Errorf("how it stands: %v", d)
	}
	s.will(400, "POST", "/napi/hoeren/musik/lautsprecher/steuern", "dev1", `{"entity_id":"media_player.kueche_ma","was":"tanzen"}`)
}

func boxAn(h *hafake.HA) {
	h.Set("media_player.kueche", "idle", map[string]any{"friendly_name": "Küche", "supported_features": 512})
	h.Set("media_player.kueche_ma", "playing", map[string]any{"friendly_name": "Küche", "supported_features": 512 | 1 | 2 | 4 | 4096, "media_title": "Ablegen", "media_artist": "Nordlicht", "volume_level": 0.4})
	h.SetRegistries(nil, nil, []map[string]any{{"entity_id": "media_player.kueche", "platform": "cast"}, {"entity_id": "media_player.kueche_ma", "platform": "music_assistant"}})
}

// What a guest may be given is what the inviter's own account sees, no more,
// and without anybody's heart (homes ADR 0007 §12).
func TestDieSammlungFuerGaeste(t *testing.T) {
	s, j := musikHaus(t)
	s.will(200, "POST", "/napi/hoeren/musik/herz", "dev1", `{"id":"l1","an":true}`)
	for person, will := range map[string]int{"anna": 2, "ben": 1} {
		ls, err := j.sammlung.FuerGast(context.Background(), person)
		if err != nil || len(ls) != will || ls[0].ID != "l1" || ls[0].Herz || ls[0].Mal != 0 {
			t.Errorf("%s: %+v %v, want %d songs", person, ls, err, will)
		}
	}
	if _, err := j.sammlung.FuerGast(context.Background(), "fremd"); err == nil {
		t.Error("a person without an account gives songs away")
	}
}

func (*falschesJellyfin) Frisch(context.Context) ([]listenbrainz.Neu, error) { return nil, nil }
