package jellyfin

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// What a person hears, and the playlists Homes keeps for them (owner
// 2026-12-25, „Musik für dich“): Jellyfin counts each user's plays, also
// those another player (Symfonium) reports to it. Asked with the key
// (KeyFromEnv), as another user's data needs an administrator. The only
// writing is a playlist of the person's own that Homes made itself: made,
// filled, never deleted.

// Lied is a song of the household's music, and how the person heard it.
type Lied struct {
	ID, Titel, Kuenstler, KuenstlerID string
	Mal                               int
	Zuletzt                           time.Time // zero: never
}

// Musikordner are the libraries c's user sees: with Homes' own music-only
// user (FromEnv) the household's music, spoken word left out.
func (c *Client) Musikordner(ctx context.Context) ([]string, error) {
	var out struct {
		Items []struct {
			ID   string `json:"Id"`
			Kind string `json:"CollectionType"`
		} `json:"Items"`
	}
	if err := c.get(ctx, "/UserViews", url.Values{}, &out); err != nil {
		return nil, err
	}
	var ids []string
	for _, it := range out.Items {
		if it.Kind == "music" {
			ids = append(ids, it.ID)
		}
	}
	return ids, nil
}

// Gehoert are the songs of the folder the person heard, most often first, at most n.
func (c *Client) Gehoert(ctx context.Context, person, ordner string, n int) ([]Lied, error) {
	return c.lieder(ctx, person, n, url.Values{"ParentId": {ordner}, "Filters": {"IsPlayed"}, "SortBy": {"PlayCount"}, "SortOrder": {"Descending"}})
}

// LiederVon are songs by the artist (KuenstlerID) in the folder, any n of them.
func (c *Client) LiederVon(ctx context.Context, person, ordner, kuenstler string, n int) ([]Lied, error) {
	return c.lieder(ctx, person, n, url.Values{"ParentId": {ordner}, "ArtistIds": {kuenstler}, "SortBy": {"Random"}})
}

func (c *Client) lieder(ctx context.Context, person string, n int, q url.Values) ([]Lied, error) {
	id, err := c.userID(ctx, person)
	if err != nil {
		return nil, err
	}
	for k, v := range map[string]string{"userId": id, "IncludeItemTypes": "Audio", "Recursive": "true", "Limit": strconv.Itoa(n), "EnableImages": "false", "EnableTotalRecordCount": "false"} {
		q.Set(k, v)
	}
	var out struct {
		Items []struct {
			ID          string `json:"Id"`
			Name        string `json:"Name"`
			AlbumArtist string `json:"AlbumArtist"`
			ArtistItems []struct {
				ID   string `json:"Id"`
				Name string `json:"Name"`
			} `json:"ArtistItems"`
			UserData struct {
				PlayCount      int       `json:"PlayCount"`
				LastPlayedDate time.Time `json:"LastPlayedDate"`
			} `json:"UserData"`
		} `json:"Items"`
	}
	if err := c.get(ctx, "/Items", q, &out); err != nil {
		return nil, err
	}
	var ls []Lied
	for _, it := range out.Items {
		l := Lied{ID: it.ID, Titel: it.Name, Kuenstler: it.AlbumArtist, Mal: it.UserData.PlayCount, Zuletzt: it.UserData.LastPlayedDate}
		if len(it.ArtistItems) > 0 {
			l.Kuenstler, l.KuenstlerID = it.ArtistItems[0].Name, it.ArtistItems[0].ID
		}
		ls = append(ls, l)
	}
	return ls, nil
}

// Fuellen makes the person's private playlist hold just these songs and
// says its id: id is the one Homes made before, "" or one that is gone a
// new one. The new songs go in before the old ones leave, so it is never empty.
func (c *Client) Fuellen(ctx context.Context, person, id, name string, lieder []string) (string, error) {
	user, err := c.userID(ctx, person)
	if err != nil {
		return "", err
	}
	var da struct {
		Items []struct {
			ID   string `json:"Id"`
			Name string `json:"Name"`
		} `json:"Items"`
	}
	if id != "" {
		if err := c.get(ctx, "/Items", url.Values{"userId": {user}, "ids": {id}, "IncludeItemTypes": {"Playlist"}}, &da); err != nil {
			return "", err
		}
	}
	if len(da.Items) == 0 {
		var neu struct {
			ID string `json:"Id"`
		}
		err := c.do(ctx, http.MethodPost, "/Playlists", url.Values{}, map[string]any{"Name": name, "Ids": lieder, "UserId": user, "MediaType": "Audio", "IsPublic": false}, &neu)
		return neu.ID, err
	}
	da.Items = nil
	if err := c.get(ctx, "/Playlists/"+id+"/Items", url.Values{"userId": {user}, "EnableImages": {"false"}}, &da); err != nil {
		return "", err
	}
	soll, ist := map[string]bool{}, map[string]bool{}
	for _, l := range lieder {
		soll[l] = true
	}
	var weg, dazu []string
	for _, it := range da.Items {
		ist[it.ID] = true
		if !soll[it.ID] {
			weg = append(weg, it.ID)
		}
	}
	for _, l := range lieder {
		if !ist[l] {
			dazu = append(dazu, l)
		}
	}
	if len(dazu) > 0 {
		if err := c.do(ctx, http.MethodPost, "/Playlists/"+id+"/Items", url.Values{"ids": {strings.Join(dazu, ",")}, "userId": {user}}, nil, nil); err != nil {
			return "", err
		}
	}
	if len(weg) > 0 {
		if err := c.do(ctx, http.MethodDelete, "/Playlists/"+id+"/Items", url.Values{"entryIds": {strings.Join(weg, ",")}}, nil, nil); err != nil {
			return "", err
		}
	}
	return id, nil
}

// Kuenstler is an artist of the household's music; MBID is MusicBrainz's
// id for them, "" when the files carry none; Bild is the item whose picture
// shows them: their own, else one of their albums', "" for none; Cover is
// the album's, for whom Jellyfin took for a namesake.
type Kuenstler struct {
	ID, Name, MBID, Bild, Cover string
}

// AlleKuenstler are the folder's album artists.
func (c *Client) AlleKuenstler(ctx context.Context, ordner string) ([]Kuenstler, error) {
	type item struct {
		ID       string            `json:"Id"`
		Name     string            `json:"Name"`
		Provider map[string]string `json:"ProviderIds"`
		Bilder   map[string]string `json:"ImageTags"`
		Von      []struct {
			ID string `json:"Id"`
		} `json:"AlbumArtists"`
	}
	var leute, alben struct {
		Items []item `json:"Items"`
	}
	q := url.Values{"ParentId": {ordner}, "Fields": {"ProviderIds"}, "EnableImageTypes": {"Primary"}, "ImageTypeLimit": {"1"}, "EnableUserData": {"false"}, "EnableTotalRecordCount": {"false"}, "Limit": {"5000"}}
	if err := c.get(ctx, "/Artists/AlbumArtists", q, &leute); err != nil {
		return nil, err
	}
	q.Del("Fields")
	q.Set("Recursive", "true")
	q.Set("IncludeItemTypes", "MusicAlbum")
	if err := c.get(ctx, "/Items", q, &alben); err != nil {
		return nil, err
	}
	cover := map[string]string{}
	for _, a := range alben.Items {
		for _, k := range a.Von {
			if a.Bilder["Primary"] != "" && cover[k.ID] == "" {
				cover[k.ID] = a.ID
			}
		}
	}
	ks := make([]Kuenstler, 0, len(leute.Items))
	for _, it := range leute.Items {
		k := Kuenstler{it.ID, it.Name, it.Provider["MusicBrainzArtist"], cover[it.ID], cover[it.ID]}
		if it.Bilder["Primary"] != "" {
			k.Bild = it.ID
		}
		ks = append(ks, k)
	}
	return ks, nil
}

// Bild is an item's picture, small, as JPEG.
func (c *Client) Bild(ctx context.Context, id string) (raw []byte, err error) {
	err = c.get(ctx, "/Items/"+url.PathEscape(id)+"/Images/Primary", url.Values{"fillWidth": {"300"}, "fillHeight": {"300"}, "quality": {"85"}, "format": {"Jpg"}}, &raw)
	return raw, err
}
