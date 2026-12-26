package jellyfin

import (
	"cmp"
	"context"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// The household's music as one person has it, for the app's player (owner
// 2026-12-25): every song with that person's hearts and plays, their
// playlists, and the sound itself. Asked with the key (KeyFromEnv), which may
// do anything: so a song is only passed on when it is in the music's folders
// (package sammlung), and a playlist only changed when Jellyfin itself says it
// is the person's (meine).

// Stueck is a song: Band is its album's artist, Von what the song itself names.
type Stueck struct {
	ID      string  `json:"id"`
	Titel   string  `json:"titel"`
	Von     string  `json:"von"`
	Band    string  `json:"band"`
	BandID  string  `json:"band_id,omitempty"` // for its heart
	Album   string  `json:"album"`
	AlbumID string  `json:"album_id"` // its picture too
	CD      int     `json:"cd,omitempty"`
	Nr      int     `json:"nr,omitempty"`
	Jahr    int     `json:"jahr,omitempty"`
	Genre   string  `json:"genre,omitempty"`
	Dauer   float64 `json:"dauer"` // seconds
	Dazu    int64   `json:"dazu_ms,omitempty"`
	Mal     int     `json:"mal,omitempty"`
	Zuletzt int64   `json:"zuletzt_ms,omitempty"`
	Herz    bool    `json:"herz,omitempty"`
	DB      float64 `json:"db,omitempty"` // to play it as loud as the others (-18 LUFS)
}

// Playlist is one of the person's, its songs in order.
type Playlist struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Lieder []string `json:"lieder"`
	Eigen  bool     `json:"eigen"` // the person may change it
}

const ticks = 10_000_000 // Jellyfin's, in a second

func ms(t time.Time) int64 {
	if t.IsZero() || t.Year() < 1971 {
		return 0
	}
	return t.UnixMilli()
}

// aufEinmal is how many songs are asked for in one answer: a household has tens
// of thousands, and Jellyfin's answer about one is a kilobyte.
const aufEinmal = 1000

// jeLied calls f with every song of the folder that q asks for.
func jeLied[T any](ctx context.Context, c *Client, ordner string, q url.Values, f func(T)) error {
	return jedes(ctx, c, "Audio", ordner, q, f)
}

// jedes calls f with every item of the kind art below the folder.
func jedes[T any](ctx context.Context, c *Client, art, ordner string, q url.Values, f func(T)) error {
	for k, v := range map[string]string{"ParentId": ordner, "IncludeItemTypes": art, "Recursive": "true", "SortBy": "SortName,DateCreated",
		"EnableImages": "false", "EnableTotalRecordCount": "false", "Limit": strconv.Itoa(aufEinmal)} {
		q.Set(k, v)
	}
	for ab := 0; ; ab += aufEinmal {
		q.Set("StartIndex", strconv.Itoa(ab))
		var out struct {
			Items []T `json:"Items"`
		}
		if err := c.get(ctx, "/Items", q, &out); err != nil {
			return err
		}
		for _, it := range out.Items {
			f(it)
		}
		if len(out.Items) < aufEinmal {
			return nil
		}
	}
}

// Alles are all songs of the folder, as they are for everybody. Their files'
// sizes are not asked for: Jellyfin looks each one up by itself.
func (c *Client) Alles(ctx context.Context, ordner string) ([]Stueck, error) {
	type item struct {
		ID          string   `json:"Id"`
		Name        string   `json:"Name"`
		Album       string   `json:"Album"`
		AlbumID     string   `json:"AlbumId"`
		AlbumArtist string   `json:"AlbumArtist"`
		Artists     []string `json:"Artists"`
		Baender     []struct {
			ID string `json:"Id"`
		} `json:"AlbumArtists"`
		Nr     int       `json:"IndexNumber"`
		CD     int       `json:"ParentIndexNumber"`
		Jahr   int       `json:"ProductionYear"`
		Genres []string  `json:"Genres"`
		Ticks  int64     `json:"RunTimeTicks"`
		Dazu   time.Time `json:"DateCreated"`
		DB     float64   `json:"NormalizationGain"`
	}
	ls, da := []Stueck{}, map[string]bool{}
	err := jeLied(ctx, c, ordner, url.Values{"Fields": {"Genres,DateCreated"}, "EnableUserData": {"false"}}, func(it item) {
		if da[it.ID] {
			return // the collection changed between two answers
		}
		da[it.ID] = true
		s := Stueck{ID: it.ID, Titel: it.Name, Von: strings.Join(it.Artists, ", "), Band: it.AlbumArtist, Album: it.Album, AlbumID: it.AlbumID,
			CD: it.CD, Nr: it.Nr, Jahr: it.Jahr, Dauer: float64(it.Ticks) / ticks, Dazu: ms(it.Dazu), DB: math.Round(it.DB*10) / 10}
		if len(it.Baender) > 0 {
			s.BandID = it.Baender[0].ID
		}
		s.Band, s.Von = cmp.Or(s.Band, s.Von), cmp.Or(s.Von, s.Band)
		if len(it.Genres) > 0 {
			s.Genre = it.Genres[0]
		}
		ls = append(ls, s)
	})
	if err != nil {
		return ls, err
	}
	return ls, c.albenNennen(ctx, ordner, ls)
}

// ohneTitel is an album nobody named: neither a song's tag nor its folder.
const ohneTitel = "Ohne Titel"

// albenNennen gives the songs whose own tag names no album the name Jellyfin
// has for it (its folder's), so no album stands in a list without one.
func (c *Client) albenNennen(ctx context.Context, ordner string, ls []Stueck) error {
	leer := func(s Stueck) bool { return s.AlbumID != "" && strings.TrimSpace(s.Album) == "" }
	if !slices.ContainsFunc(ls, leer) {
		return nil
	}
	type album struct {
		ID   string `json:"Id"`
		Name string `json:"Name"`
	}
	namen := map[string]string{}
	if err := jedes(ctx, c, "MusicAlbum", ordner, url.Values{"EnableUserData": {"false"}}, func(a album) { namen[a.ID] = strings.TrimSpace(a.Name) }); err != nil {
		return err
	}
	for i := range ls {
		if leer(ls[i]) {
			ls[i].Album = cmp.Or(namen[ls[i].AlbumID], ohneTitel)
		}
	}
	return nil
}

// Eigenes is what one person did with a song.
type Eigenes struct {
	ID       string `json:"Id"`
	UserData struct {
		PlayCount      int       `json:"PlayCount"`
		LastPlayedDate time.Time `json:"LastPlayedDate"`
		IsFavorite     bool      `json:"IsFavorite"`
	} `json:"UserData"`
}

// Auf puts it on the song.
func (e Eigenes) Auf(s *Stueck) {
	s.Mal, s.Zuletzt, s.Herz = e.UserData.PlayCount, ms(e.UserData.LastPlayedDate), e.UserData.IsFavorite
}

// Eigene are the folder's songs the person heard or gave a heart.
func (c *Client) Eigene(ctx context.Context, person, ordner string) ([]Eigenes, error) {
	user, err := c.userID(ctx, person)
	if err != nil {
		return nil, err
	}
	var es []Eigenes
	for _, was := range []string{"IsPlayed", "IsFavorite"} {
		if err := jeLied(ctx, c, ordner, url.Values{"userId": {user}, "Filters": {was}}, func(e Eigenes) { es = append(es, e) }); err != nil {
			return nil, err
		}
	}
	return es, nil
}

// Sichtbar adds the folder's songs the person's account may see to da.
func (c *Client) Sichtbar(ctx context.Context, person, ordner string, da map[string]bool) error {
	user, err := c.userID(ctx, person)
	if err != nil {
		return err
	}
	return jeLied(ctx, c, ordner, url.Values{"userId": {user}, "EnableUserData": {"false"}}, func(it struct {
		ID string `json:"Id"`
	}) {
		da[it.ID] = true
	})
}

// Herzen are the albums and bands the person gave a heart.
func (c *Client) Herzen(ctx context.Context, person, ordner string) ([]string, error) {
	user, err := c.userID(ctx, person)
	if err != nil {
		return nil, err
	}
	alben, err := c.ids(ctx, "/Items", url.Values{"userId": {user}, "ParentId": {ordner}, "IncludeItemTypes": {"MusicAlbum"}, "Recursive": {"true"}, "Filters": {"IsFavorite"}, "EnableImages": {"false"}})
	if err != nil {
		return nil, err
	}
	baender, err := c.ids(ctx, "/Artists/AlbumArtists", url.Values{"userId": {user}, "ParentId": {ordner}, "isFavorite": {"true"}, "enableImages": {"false"}})
	return append(alben, baender...), err
}

func (c *Client) ids(ctx context.Context, path string, q url.Values) ([]string, error) {
	var out struct {
		Items []struct {
			ID string `json:"Id"`
		} `json:"Items"`
	}
	err := c.get(ctx, path, q, &out)
	ids := make([]string, 0, len(out.Items))
	for _, it := range out.Items {
		ids = append(ids, it.ID)
	}
	return ids, err
}

// HerzSetzen gives the person's heart to a song, an album or a band, or takes it.
func (c *Client) HerzSetzen(ctx context.Context, person, id string, an bool) error {
	user, err := c.userID(ctx, person)
	if err != nil {
		return err
	}
	return c.do(ctx, map[bool]string{true: http.MethodPost, false: http.MethodDelete}[an], "/UserFavoriteItems/"+url.PathEscape(id), url.Values{"userId": {user}}, nil, nil)
}

// GehoertMelden counts one play of the song at am, as another player's would be.
func (c *Client) GehoertMelden(ctx context.Context, person, id string, am time.Time) error {
	user, err := c.userID(ctx, person)
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodPost, "/UserPlayedItems/"+url.PathEscape(id), url.Values{"userId": {user}, "datePlayed": {am.UTC().Format("20060102150405")}}, nil, nil)
}

// Ton is a song's sound, or the range of it asked for: the file as it is, or
// made small for a phone line. The caller closes it.
func (c *Client) Ton(ctx context.Context, id string, klein bool, bereich string) (*http.Response, error) {
	path, q := "/Audio/"+url.PathEscape(id)+"/stream", url.Values{"static": {"true"}}
	if klein {
		path, q, bereich = path+".mp3", url.Values{"audioCodec": {"mp3"}, "audioBitRate": {"128000"}}, ""
	}
	return c.ton(ctx, path, q, bereich)
}

// Rohe is how many samples a second Roh has.
const Rohe = 8000

// Roh is a song's sound to measure: one channel, 16 bits a sample, no header.
func (c *Client) Roh(ctx context.Context, id string) (*http.Response, error) {
	return c.ton(ctx, "/Audio/"+url.PathEscape(id)+"/stream.pcm", url.Values{"audioCodec": {"pcm_s16le"}, "audioSampleRate": {strconv.Itoa(Rohe)}, "audioChannels": {"1"}}, "")
}

// Zeile is a line of a song's words; Ab, when it is sung, where that is known.
type Zeile struct {
	Ab   *float64 `json:"ab,omitempty"` // seconds
	Text string   `json:"text"`
}

// Text are the song's words, none without any.
func (c *Client) Text(ctx context.Context, id string) ([]Zeile, error) {
	var out struct {
		Lyrics []struct {
			Text  string `json:"Text"`
			Start *int64 `json:"Start"`
		} `json:"Lyrics"`
	}
	if err := c.get(ctx, "/Audio/"+url.PathEscape(id)+"/Lyrics", nil, &out); err != nil && !strings.HasPrefix(err.Error(), "jellyfin 404") {
		return nil, err
	}
	zs := []Zeile{}
	for _, l := range out.Lyrics {
		z := Zeile{Text: strings.TrimSpace(l.Text)}
		if l.Start != nil {
			ab := float64(*l.Start) / ticks
			z.Ab = &ab
		}
		zs = append(zs, z)
	}
	return zs, nil
}

func (c *Client) ton(ctx context.Context, path string, q url.Values, bereich string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+path+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", `MediaBrowser Token="`+c.Token+`", Client="Homes"`)
	if bereich != "" {
		req.Header.Set("Range", bereich)
	}
	h := c.HTTP
	if h == nil {
		h = http.DefaultClient
	}
	res, err := h.Do(req)
	if err != nil {
		return nil, err
	}
	switch res.StatusCode {
	case http.StatusOK, http.StatusPartialContent, http.StatusRequestedRangeNotSatisfiable:
		return res, nil
	}
	res.Body.Close()
	return nil, protokoll.Errorf("jellyfin %d: a song's sound", res.StatusCode)
}

// --- playlists ---

// ErrFremd is a playlist that is not the person's to change, or none.
var ErrFremd = protokoll.Errorf("Diese Playlist kannst du nicht ändern.")

// Playlists are those the person sees, by name, each with its songs.
func (c *Client) Playlists(ctx context.Context, person string) ([]Playlist, error) {
	user, err := c.userID(ctx, person)
	if err != nil {
		return nil, err
	}
	var out struct {
		Items []struct {
			ID    string `json:"Id"`
			Name  string `json:"Name"`
			Art   string `json:"MediaType"`
			Eigen bool   `json:"CanDelete"`
		} `json:"Items"`
	}
	q := url.Values{"userId": {user}, "IncludeItemTypes": {"Playlist"}, "Recursive": {"true"}, "Fields": {"CanDelete"}, "SortBy": {"SortName"}, "EnableImages": {"false"}}
	if err := c.get(ctx, "/Items", q, &out); err != nil {
		return nil, err
	}
	ps := []Playlist{}
	for _, it := range out.Items {
		if it.Art != "" && it.Art != "Audio" {
			continue
		}
		ls, err := c.ids(ctx, "/Playlists/"+url.PathEscape(it.ID)+"/Items", url.Values{"userId": {user}, "EnableImages": {"false"}, "EnableUserData": {"false"}})
		if err != nil {
			return nil, err
		}
		ps = append(ps, Playlist{ID: it.ID, Name: it.Name, Lieder: ls, Eigen: it.Eigen})
	}
	return ps, nil
}

// meine is the person's Jellyfin user, when the playlist is theirs to change:
// it is a playlist, and Jellyfin takes an empty addition from them (it refuses
// anybody but its owner and whom the owner let edit) and would let them delete
// it. The key alone may delete any file of the box, so nothing goes past this.
func (c *Client) meine(ctx context.Context, person, id string) (string, error) {
	user, err := c.userID(ctx, person)
	if err != nil {
		return "", err
	}
	var da struct {
		Items []struct {
			ID    string `json:"Id"`
			Type  string `json:"Type"`
			Eigen bool   `json:"CanDelete"`
		} `json:"Items"`
	}
	if err := c.get(ctx, "/Items", url.Values{"userId": {user}, "ids": {id}, "IncludeItemTypes": {"Playlist"}, "Fields": {"CanDelete"}}, &da); err != nil {
		return "", err
	}
	if id == "" || len(da.Items) != 1 || da.Items[0].ID != id || da.Items[0].Type != "Playlist" || !da.Items[0].Eigen {
		return "", ErrFremd
	}
	if err := c.do(ctx, http.MethodPost, "/Playlists/"+url.PathEscape(id)+"/Items", url.Values{"ids": {""}, "userId": {user}}, nil, nil); err != nil {
		if strings.HasPrefix(err.Error(), "jellyfin 403") || strings.HasPrefix(err.Error(), "jellyfin 404") {
			return "", ErrFremd
		}
		return "", err
	}
	return user, nil
}

// PlaylistNeu makes a playlist of the person's own, seen by nobody else.
func (c *Client) PlaylistNeu(ctx context.Context, person, name string, lieder []string) (string, error) {
	return c.Fuellen(ctx, person, "", name, lieder)
}

// PlaylistDazu puts songs at the place ab, or at the end (ab < 0).
func (c *Client) PlaylistDazu(ctx context.Context, person, id string, lieder []string, ab int) error {
	user, err := c.meine(ctx, person, id)
	if err != nil || len(lieder) == 0 {
		return err
	}
	return c.dazu(ctx, user, id, lieder, ab)
}

func (c *Client) dazu(ctx context.Context, user, id string, lieder []string, ab int) error {
	q := url.Values{"ids": {strings.Join(lieder, ",")}, "userId": {user}}
	if ab >= 0 {
		q.Set("position", strconv.Itoa(ab))
	}
	return c.do(ctx, http.MethodPost, "/Playlists/"+url.PathEscape(id)+"/Items", q, nil, nil)
}

// PlaylistRaus takes a song out.
func (c *Client) PlaylistRaus(ctx context.Context, person, id, lied string) error {
	if _, err := c.meine(ctx, person, id); err != nil {
		return err
	}
	return c.raus(ctx, id, lied)
}

func (c *Client) raus(ctx context.Context, id, lied string) error {
	return c.do(ctx, http.MethodDelete, "/Playlists/"+url.PathEscape(id)+"/Items", url.Values{"entryIds": {lied}}, nil, nil)
}

// PlaylistSchieben puts a song of it at the place nach: Jellyfin moves nothing
// for a key, so it goes out and in again there, back at the end if that fails.
func (c *Client) PlaylistSchieben(ctx context.Context, person, id, lied string, nach int) error {
	user, err := c.meine(ctx, person, id)
	if err != nil {
		return err
	}
	drin, err := c.ids(ctx, "/Playlists/"+url.PathEscape(id)+"/Items", url.Values{"userId": {user}, "EnableImages": {"false"}})
	if err != nil {
		return err
	}
	if !slices.Contains(drin, lied) {
		return nil
	}
	if err := c.raus(ctx, id, lied); err != nil {
		return err
	}
	if err = c.dazu(ctx, user, id, []string{lied}, nach); err != nil {
		c.dazu(context.WithoutCancel(ctx), user, id, []string{lied}, -1)
	}
	return err
}

// PlaylistNennen gives it another name: Jellyfin renames nothing for a key, so
// a new one takes its songs and then the old one goes. Its new id.
func (c *Client) PlaylistNennen(ctx context.Context, person, id, name string) (string, error) {
	user, err := c.meine(ctx, person, id)
	if err != nil {
		return "", err
	}
	ls, err := c.ids(ctx, "/Playlists/"+url.PathEscape(id)+"/Items", url.Values{"userId": {user}, "EnableImages": {"false"}})
	if err != nil {
		return "", err
	}
	neu, err := c.PlaylistNeu(ctx, person, name, ls)
	if err != nil {
		return "", err
	}
	return neu, c.PlaylistWeg(ctx, person, id)
}

// PlaylistWeg deletes it; its songs stay.
func (c *Client) PlaylistWeg(ctx context.Context, person, id string) error {
	if _, err := c.meine(ctx, person, id); err != nil {
		return err
	}
	return c.do(ctx, http.MethodDelete, "/Items/"+url.PathEscape(id), url.Values{}, nil, nil)
}
