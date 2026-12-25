package jellyfin

import (
	"context"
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
	Groesse int64   `json:"groesse,omitempty"`
	Dazu    int64   `json:"dazu_ms,omitempty"`
	Mal     int     `json:"mal,omitempty"`
	Zuletzt int64   `json:"zuletzt_ms,omitempty"`
	Herz    bool    `json:"herz,omitempty"`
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

// Alles are all songs of the folder, with the person's hearts and plays.
func (c *Client) Alles(ctx context.Context, person, ordner string) ([]Stueck, error) {
	user, err := c.userID(ctx, person)
	if err != nil {
		return nil, err
	}
	var out struct {
		Items []struct {
			ID          string   `json:"Id"`
			Name        string   `json:"Name"`
			Album       string   `json:"Album"`
			AlbumID     string   `json:"AlbumId"`
			AlbumArtist string   `json:"AlbumArtist"`
			Artists     []string `json:"Artists"`
			Baender     []struct {
				ID string `json:"Id"`
			} `json:"AlbumArtists"`
			Nr      int       `json:"IndexNumber"`
			CD      int       `json:"ParentIndexNumber"`
			Jahr    int       `json:"ProductionYear"`
			Genres  []string  `json:"Genres"`
			Ticks   int64     `json:"RunTimeTicks"`
			Dazu    time.Time `json:"DateCreated"`
			Quellen []struct {
				Size int64 `json:"Size"`
			} `json:"MediaSources"`
			UserData struct {
				PlayCount      int       `json:"PlayCount"`
				LastPlayedDate time.Time `json:"LastPlayedDate"`
				IsFavorite     bool      `json:"IsFavorite"`
			} `json:"UserData"`
		} `json:"Items"`
	}
	q := url.Values{"userId": {user}, "ParentId": {ordner}, "IncludeItemTypes": {"Audio"}, "Recursive": {"true"},
		"Fields": {"Genres,DateCreated,MediaSources"}, "EnableImages": {"false"}, "EnableTotalRecordCount": {"false"}}
	if err := c.get(ctx, "/Items", q, &out); err != nil {
		return nil, err
	}
	ls := make([]Stueck, 0, len(out.Items))
	for _, it := range out.Items {
		s := Stueck{ID: it.ID, Titel: it.Name, Von: strings.Join(it.Artists, ", "), Band: it.AlbumArtist, Album: it.Album, AlbumID: it.AlbumID,
			CD: it.CD, Nr: it.Nr, Jahr: it.Jahr, Dauer: float64(it.Ticks) / ticks, Dazu: ms(it.Dazu),
			Mal: it.UserData.PlayCount, Zuletzt: ms(it.UserData.LastPlayedDate), Herz: it.UserData.IsFavorite}
		if len(it.Baender) > 0 {
			s.BandID = it.Baender[0].ID
		}
		if s.Band == "" {
			s.Band = s.Von
		}
		if s.Von == "" {
			s.Von = s.Band
		}
		if len(it.Genres) > 0 {
			s.Genre = it.Genres[0]
		}
		if len(it.Quellen) > 0 {
			s.Groesse = it.Quellen[0].Size
		}
		ls = append(ls, s)
	}
	return ls, nil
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
		path, q = path+".mp3", url.Values{"audioCodec": {"mp3"}, "audioBitRate": {"128000"}}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+path+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", `MediaBrowser Token="`+c.Token+`", Client="Homes"`)
	if bereich != "" && !klein {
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
