package abs

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// The audiobooks for the app's player: the books of the book libraries, one
// book's audio files in order, a file's bytes, and where the account stopped
// (LibraryController.getLibraryItems, LibraryItemController.findOne and
// getLibraryFile, MeController; read in ABS 3.0.1's source).

// ErrKeinBuch is an id that is no audiobook of the box, or no file of it.
var ErrKeinBuch = protokoll.Errorf("Dieses Hörbuch gibt es auf der Box nicht mehr.")

// idRE is an item's or a file's id: a UUID, an inode. Nothing else becomes a path.
var idRE = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// Buch is one audiobook: its length in seconds, its size in bytes.
type Buch struct {
	ID, Titel, Autor string
	Dauer            float64
	Groesse          int64
	DazuMs           int64     // when it came to the library, Unix milliseconds
	Kapitel          []Kapitel // only of one book asked for
}

// Kapitel is a chapter: where it begins, in seconds over the whole book.
type Kapitel struct {
	Start float64 `json:"start"`
	Titel string  `json:"titel"`
}

// Datei is one of a book's audio files, in the order they are heard.
type Datei struct {
	ID, Art string
	Dauer   float64
	Groesse int64
}

// Stand is where an account stopped in a book: seconds over the whole book.
type Stand struct {
	Sekunden, Dauer float64
	Fertig          bool
	Am              time.Time
}

// absBuch is a library item as ABS sends it, the list's and the expanded one.
type absBuch struct {
	ID        string `json:"id"`
	MediaType string `json:"mediaType"`
	Missing   bool   `json:"isMissing"`
	AddedAt   int64  `json:"addedAt"`
	Media     struct {
		Metadata struct {
			Title      string `json:"title"`
			AuthorName string `json:"authorName"`
		} `json:"metadata"`
		NumTracks int     `json:"numTracks"`
		Duration  float64 `json:"duration"`
		Size      int64   `json:"size"`
		Tracks    []struct {
			Ino      string  `json:"ino"`
			Duration float64 `json:"duration"`
			MimeType string  `json:"mimeType"`
			Metadata struct {
				Size int64 `json:"size"`
			} `json:"metadata"`
		} `json:"tracks"`
		Chapters []struct {
			Start float64 `json:"start"`
			Title string  `json:"title"`
		} `json:"chapters"`
	} `json:"media"`
}

func (b absBuch) buch() Buch {
	return Buch{ID: b.ID, Titel: b.Media.Metadata.Title, Autor: b.Media.Metadata.AuthorName, Dauer: b.Media.Duration, Groesse: b.Media.Size, DazuMs: b.AddedAt}
}

// Hoerbuecher are the books with audio the account may hear, by title.
func (c *Client) Hoerbuecher(ctx context.Context) ([]Buch, error) {
	var libs struct {
		Libraries []struct {
			ID        string `json:"id"`
			MediaType string `json:"mediaType"`
		} `json:"libraries"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/libraries", nil, &libs); err != nil {
		return nil, err
	}
	var bs []Buch
	for _, l := range libs.Libraries {
		if l.MediaType != "book" {
			continue
		}
		var out struct {
			Results []absBuch `json:"results"`
		}
		if err := c.do(ctx, http.MethodGet, "/api/libraries/"+url.PathEscape(l.ID)+"/items?minified=1&limit=0", nil, &out); err != nil {
			return nil, err
		}
		for _, r := range out.Results {
			if r.Media.NumTracks > 0 && !r.Missing && idRE.MatchString(r.ID) {
				bs = append(bs, r.buch())
			}
		}
	}
	slices.SortStableFunc(bs, func(a, b Buch) int { return cmp.Compare(strings.ToLower(a.Titel), strings.ToLower(b.Titel)) })
	return bs, nil
}

// Hoerbuch is one book and its audio files; ErrKeinBuch for anything else,
// a podcast too.
func (c *Client) Hoerbuch(ctx context.Context, id string) (Buch, []Datei, error) {
	if !idRE.MatchString(id) {
		return Buch{}, nil, ErrKeinBuch
	}
	var it absBuch
	if err := c.do(ctx, http.MethodGet, "/api/items/"+id+"?expanded=1", nil, &it); err != nil {
		return Buch{}, nil, keinBuch(err)
	}
	if it.MediaType != "book" || len(it.Media.Tracks) == 0 {
		return Buch{}, nil, ErrKeinBuch
	}
	var ds []Datei
	for _, t := range it.Media.Tracks {
		ds = append(ds, Datei{ID: t.Ino, Art: t.MimeType, Dauer: t.Duration, Groesse: t.Metadata.Size})
	}
	b := it.buch()
	for _, k := range it.Media.Chapters {
		b.Kapitel = append(b.Kapitel, Kapitel{k.Start, k.Title})
	}
	return b, ds, nil
}

// keinBuch reads ABS's no to an item: gone, or not this account's.
func keinBuch(err error) error {
	var ae *Error
	if errors.As(err, &ae) && (ae.Status == http.StatusNotFound || ae.Status == http.StatusForbidden) {
		return ErrKeinBuch
	}
	return err
}

// DateiHolen asks ABS for an audio file's bytes, the range bereich of it
// ("" the whole), wenn (If-Range) only as long as it is the same file. Only
// a file ABS lists as this book's audio is asked for. The caller closes the
// answer: 200, 206 or 416.
func (c *Client) DateiHolen(ctx context.Context, buch, datei, bereich, wenn string) (*http.Response, error) {
	_, ds, err := c.Hoerbuch(ctx, buch)
	if err != nil {
		return nil, err
	}
	if !idRE.MatchString(datei) || !slices.ContainsFunc(ds, func(d Datei) bool { return d.ID == datei }) {
		return nil, ErrKeinBuch
	}
	return c.roh(ctx, buch+"/file/"+datei, map[string]string{"Range": bereich, "If-Range": wenn})
}

// Titelbild is a book's cover as a JPEG, ErrKeinBuch without one. ABS hands
// a cover to anyone, so whether the account may see the book is asked first.
// The caller closes the answer.
func (c *Client) Titelbild(ctx context.Context, buch string) (*http.Response, error) {
	if _, _, err := c.Hoerbuch(ctx, buch); err != nil {
		return nil, err
	}
	return c.roh(ctx, buch+"/cover?width=800&format=jpeg", nil)
}

// roh asks ABS for the bytes of something of an item.
func (c *Client) roh(ctx context.Context, was string, kopf map[string]string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+"/api/items/"+was, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept-Encoding", "identity") // the ranges are the file's own bytes
	for k, v := range kopf {
		if v != "" {
			req.Header.Set(k, v)
		}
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
	return nil, keinBuch(&Error{Status: res.StatusCode, Detail: "a book's file"})
}

// absStand is one mediaProgress as MediaProgress.getOldMediaProgress sends it.
type absStand struct {
	LibraryItemID string  `json:"libraryItemId"`
	EpisodeID     string  `json:"episodeId"`
	CurrentTime   float64 `json:"currentTime"`
	Duration      float64 `json:"duration"`
	IsFinished    bool    `json:"isFinished"`
	LastUpdate    int64   `json:"lastUpdate"`
}

func (s absStand) stand() Stand {
	return Stand{Sekunden: s.CurrentTime, Dauer: s.Duration, Fertig: s.IsFinished, Am: time.UnixMilli(s.LastUpdate)}
}

// Staende is where the account stopped, by book.
func (c *Client) Staende(ctx context.Context) (map[string]Stand, error) {
	var out struct {
		MediaProgress []absStand `json:"mediaProgress"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/me", nil, &out); err != nil {
		return nil, err
	}
	m := map[string]Stand{}
	for _, p := range out.MediaProgress {
		if p.EpisodeID == "" && p.LibraryItemID != "" {
			m[p.LibraryItemID] = p.stand()
		}
	}
	return m, nil
}

// Stand is where the account stopped in the book; false: never started.
func (c *Client) Stand(ctx context.Context, buch string) (Stand, bool, error) {
	if !idRE.MatchString(buch) {
		return Stand{}, false, ErrKeinBuch
	}
	var p absStand
	err := c.do(ctx, http.MethodGet, "/api/me/progress/"+buch, nil, &p)
	var ae *Error
	if errors.As(err, &ae) && ae.Status == http.StatusNotFound {
		return Stand{}, false, nil
	}
	return p.stand(), err == nil, err
}

// SetzeStand writes where the account stopped. isFinished goes only when it
// is: ABS sets a finished book that is said unfinished back to its start.
func (c *Client) SetzeStand(ctx context.Context, buch string, s Stand) error {
	if !idRE.MatchString(buch) {
		return ErrKeinBuch
	}
	in := map[string]any{"currentTime": s.Sekunden, "duration": s.Dauer, "lastUpdate": s.Am.UnixMilli()}
	if s.Dauer > 0 {
		in["progress"] = min(1, s.Sekunden/s.Dauer)
	}
	if s.Fertig {
		in["isFinished"] = true
	}
	return keinBuch(c.do(ctx, http.MethodPatch, "/api/me/progress/"+buch, in, nil))
}
