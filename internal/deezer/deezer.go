// Package deezer asks Deezer's open catalogue (no account) for a story's cover
// (owner 2026-12-30: „suche ruhig das cover!“) and for the picture of
// an audio series (owner 2026-12-30: „versuch bitte auch gute bilder für die
// reihen zur verfügung zu stellen“): it has one for the series itself, where
// others have only the volumes' covers. The name goes out, never who asks.
package deezer

import (
	"cmp"
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/protokoll"
)

// Client is api.deezer.com.
type Client struct {
	Base  string // the tests' own
	Fetch abruf.Fetcher
}

// New is Deezer itself.
func New(f abruf.Fetcher) *Client {
	f.Wait, f.Max = 5*time.Second, 6<<20
	return &Client{"https://api.deezer.com", f}
}

// ErrKeines is that Deezer has no picture under exactly that name.
var ErrKeines = protokoll.Errorf("Deezer hat dazu kein Bild.")

// A folder's name may hold no question mark, and says more than the series is called.
var (
	fragezeichenRE = regexp.MustCompile(`(?i)\bfragezeichen\b`)
	klammerRE      = regexp.MustCompile(`\s*[(\[][^)\]]*[)\]]\s*$`)
)

// Bild is the picture of who goes by that name, and by no other.
func (c *Client) Bild(ctx context.Context, name string) ([]byte, error) {
	name = klammerRE.ReplaceAllString(fragezeichenRE.ReplaceAllString(name, "???"), "")
	ts, err := c.suchen(ctx, "artist", name)
	if err != nil {
		return nil, err
	}
	for _, x := range ts {
		if blank(x.Name) == blank(name) && x.Bild != "" && !strings.Contains(x.Bild, "/artist//") { // an address without a sum is the grey stand-in
			return c.get(ctx, x.Bild)
		}
	}
	return nil, ErrKeines
}

// treffer is an artist (Name, Bild) or an album (Titel, Cover, Von).
type treffer struct {
	Name  string `json:"name"`
	Bild  string `json:"picture_xl"`
	Titel string `json:"title"`
	Cover string `json:"cover_xl"`
	Von   struct {
		Name string `json:"name"`
	} `json:"artist"`
}

func (c *Client) suchen(ctx context.Context, was, worte string) ([]treffer, error) {
	raw, err := c.get(ctx, c.Base+"/search/"+was+"?limit=10&q="+url.QueryEscape(worte))
	if err != nil {
		return nil, err
	}
	var out struct {
		Data  []treffer `json:"data"`
		Error struct {
			Type string `json:"type"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, protokoll.Errorf("deezer: %w", err)
	}
	if out.Error.Type != "" { // asked too often, for one
		return nil, protokoll.Errorf("deezer: %s", protokoll.Wort(out.Error.Type))
	}
	return out.Data, nil
}

// Cover is the cover of the story titel, of the series reihe or, without one,
// by autor. What is found has to be called just so: a wrong cover is worse for
// a child than none.
func (c *Client) Cover(ctx context.Context, reihe, titel, autor string) ([]byte, error) {
	reihe = klammerRE.ReplaceAllString(fragezeichenRE.ReplaceAllString(reihe, "???"), "")
	titel = fragezeichenRE.ReplaceAllString(titel, "???")
	kern := Kern(titel, reihe)
	wer := cmp.Or(reihe, autor)
	if kern == "" || wer == "" {
		return nil, ErrKeines
	}
	ts, err := c.suchen(ctx, "album", wer+" "+suchworte(kern))
	if err != nil {
		return nil, err
	}
	fast := "" // no title is the same, but one holds the other
	for _, x := range ts {
		if !strings.Contains(blank(x.Von.Name+" "+x.Titel), blank(wer)) || x.Cover == "" || strings.Contains(x.Cover, "/cover//") {
			continue
		}
		k := Kern(x.Titel, reihe)
		if gleich(k, kern) {
			return c.get(ctx, x.Cover)
		}
		if fast == "" && fastGleich(k, kern, nummer(x.Titel, reihe), nummer(titel, reihe)) {
			fast = x.Cover
		}
	}
	if fast == "" {
		return nil, ErrKeines
	}
	return c.get(ctx, fast)
}

const genugTitel = 10 // letters; a shorter title is in too many others

// fastGleich says whether one title holds the other whole, as with „(Teil 1)“
// or a subtitle more; the volume's number has to be the same where both say one.
func fastGleich(a, b string, na, nb int) bool {
	if na > 0 && nb > 0 && na != nb || min(len(a), len(b)) < genugTitel {
		return false
	}
	a, b = " "+umlautWeg.Replace(a)+" ", " "+umlautWeg.Replace(b)+" "
	return strings.Contains(a, b) || strings.Contains(b, a)
}

var nummerRE = regexp.MustCompile(`^(?:folge |band |teil )?0*(\d{1,3}) `)

// nummer is the volume's at the begin of a title, after the series' name; 0: it says none.
func nummer(titel, reihe string) int {
	k := strings.TrimPrefix(worte(titel)+" ", worte(reihe)+" ")
	if m := nummerRE.FindStringSubmatch(k); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

func worte(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }), " ")
}

var folgeRE = regexp.MustCompile(`^(?:folge|band|teil|nr|episode|cd)?\s*\d+\s+`)

// Kern is what a story itself is called: its title without the series, its
// number, what stands in brackets, case and signs.
func Kern(titel, reihe string) string {
	k, vorn := worte(klammerRE.ReplaceAllString(titel, ""))+" ", worte(reihe)+" "
	for range 2 { // "Name 12 - …" and "12 - Name - …"
		if vorn != " " {
			k = strings.TrimPrefix(k, vorn)
		}
		k = folgeRE.ReplaceAllString(k, "")
	}
	if k = strings.TrimSpace(k); k == "" {
		k = worte(titel) // „1984“ is no volume's number
		if folgeRE.MatchString(k+" ") && reihe != "" {
			return ""
		}
	}
	return k
}

// fuell are words that say nothing of a title: with „und der Phantomsee“
// Deezer finds every other volume before the one that is meant.
var fuell = strings.Fields("und der die das den dem des ein eine von vom im in am")

func suchworte(kern string) string {
	k := slices.DeleteFunc(strings.Fields(kern), func(w string) bool { return slices.Contains(fuell, w) })
	if len(k) == 0 {
		return kern
	}
	return umlautZurueck.Replace(strings.Join(k, " "))
}

// A file's name often has „ae“ for „ä“: compared is without the difference,
// and Deezer, which knows none, is asked with the umlaut.
var (
	umlautWeg     = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss")
	umlautZurueck = strings.NewReplacer("aeu", "aeu", "eue", "eue", "aue", "aue", "que", "que", "ae", "ä", "oe", "ö", "ue", "ü")
)

// gleich says whether two titles are the same but for umlauts, spaces and hyphens.
func gleich(a, b string) bool { return eng(a) == eng(b) }

func eng(s string) string { return strings.ReplaceAll(umlautWeg.Replace(s), " ", "") }

func (c *Client) get(ctx context.Context, adresse string) ([]byte, error) {
	u, err := url.Parse(adresse)
	if err != nil {
		return nil, protokoll.Errorf("deezer: no address")
	}
	_, _, raw, _, err := c.Fetch.Get(ctx, u)
	if err != nil {
		return nil, protokoll.Errorf("deezer: %w", err)
	}
	return raw, nil
}

// blank is a name without case, spaces and dashes; its question marks stay, they tell series apart.
func blank(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.Is(unicode.Pd, r) || strings.ContainsRune(".,:!'’", r) {
			return -1
		}
		return unicode.ToLower(r)
	}, s)
}
