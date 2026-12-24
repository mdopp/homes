package abs

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Where a person stopped in a book is theirs in Audiobookshelf, and only
// their own account may write it (PATCH /api/me/progress). So Homes, an
// administrator there, makes a key of the person's account (ApiKeyController
// create) and asks with it: ABS then keeps its own limits for that person
// (libraries, tags), and a position goes nowhere else. The key lives an hour,
// in this memory only: never in a file, a log or an answer.

// schluesselName marks Homes' keys in ABS's list, so a restart's leftovers go.
const schluesselName = "homes-hoeren"

const schluesselDauer = time.Hour

// Konten are the people's own accounts, by a short-lived key each.
type Konten struct {
	ABS *Client
	Now func() time.Time // tests; nil: time.Now

	mu sync.Mutex
	je map[string]konto
}

type konto struct {
	c   *Client
	bis time.Time
}

func (k *Konten) now() time.Time {
	if k.Now != nil {
		return k.Now()
	}
	return time.Now()
}

// Als runs f as the person's own account, eigen true; a person ABS does not
// know yet (they never signed in there) as Homes, eigen false: they may read,
// and have no position in ABS. A key ABS no longer takes is made anew once.
func (k *Konten) Als(ctx context.Context, person string, f func(c *Client, eigen bool) error) error {
	for neu := false; ; neu = true {
		c, err := k.fuer(ctx, person, neu)
		if errors.Is(err, ErrNoUser) {
			return f(k.ABS, false)
		}
		if err != nil {
			return err
		}
		err = f(c, true)
		var ae *Error
		if neu || !errors.As(err, &ae) || ae.Status != http.StatusUnauthorized {
			return err
		}
	}
}

// fuer is ABS with the person's key, kept until five minutes before its end.
func (k *Konten) fuer(ctx context.Context, person string, neu bool) (*Client, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if e, ok := k.je[person]; ok && !neu && k.now().Before(e.bis) {
		return e.c, nil
	}
	id, err := k.ABS.userID(ctx, person)
	if err != nil {
		return nil, err
	}
	token, err := k.ABS.schluessel(ctx, id)
	var ae *Error
	if errors.As(err, &ae) && ae.Status == http.StatusForbidden { // ABS's root account: no key of it, not even for an administrator
		return nil, ErrNoUser
	}
	if err != nil {
		return nil, err
	}
	if k.je == nil {
		k.je = map[string]konto{}
	}
	c := &Client{URL: k.ABS.URL, Token: token, HTTP: k.ABS.HTTP}
	k.je[person] = konto{c, k.now().Add(schluesselDauer - 5*time.Minute)}
	return c, nil
}

// schluessel makes a key of the user's account, in place of the ones Homes
// made for it before.
func (c *Client) schluessel(ctx context.Context, userID string) (string, error) {
	var alle struct {
		APIKeys []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			UserID string `json:"userId"`
		} `json:"apiKeys"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/api-keys", nil, &alle); err != nil {
		return "", err
	}
	for _, a := range alle.APIKeys {
		if a.Name == schluesselName && a.UserID == userID {
			if err := c.do(ctx, http.MethodDelete, "/api/api-keys/"+url.PathEscape(a.ID), nil, nil); err != nil {
				return "", err
			}
		}
	}
	var out struct {
		APIKey struct {
			APIKey string `json:"apiKey"`
		} `json:"apiKey"`
	}
	in := map[string]any{"name": schluesselName, "userId": userID, "expiresIn": int(schluesselDauer.Seconds()), "isActive": true}
	if err := c.do(ctx, http.MethodPost, "/api/api-keys", in, &out); err != nil {
		return "", err
	}
	if out.APIKey.APIKey == "" {
		return "", &Error{Status: http.StatusBadGateway, Detail: "no key in the answer"}
	}
	return out.APIKey.APIKey, nil
}
