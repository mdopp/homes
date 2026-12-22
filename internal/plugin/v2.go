package plugin

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// Contract 2 (homes ADR 0005 §3, §4, §7; laib docs/DATA.md flows 34, 35):
// Homes asks Path2 first and falls back to Path on 404. Its answer is
// contract 1 plus Bericht, a report of counts and dates, each row dated,
// with Zeichen, the HMAC over berichtVersion and the report's bytes as
// sent, with the instance's key. Homes keeps a report only with its proof:
// one whose sign does not hold is no answer. Beside it the plugin serves
// suggestions live (Vorschlaege), which Homes never keeps, and takes the
// person's decisions back (Entscheiden), signed.
const (
	Version2         = 2
	Path2            = "/homes/v2"
	berichtVersion   = "archiv-bericht-1."
	entscheidVersion = "archiv-entscheid-1."
	maxZeilen        = 20
	maxVorschlaege   = 50
)

// Bericht is a plugin's published report: counts, dates, fixed texts.
type Bericht struct {
	Version  int            `json:"version"`
	Stand    time.Time      `json:"stand"`
	Offen    bool           `json:"offen"`
	OffenBis *time.Time     `json:"offen_bis,omitempty"`
	Zeilen   []BerichtZeile `json:"zeilen"`
}

// BerichtZeile is one row: a count or a date, its text, when it was so.
type BerichtZeile struct {
	ID    string    `json:"id"`
	Zahl  *int      `json:"zahl,omitempty"`
	Datum string    `json:"datum,omitempty"`
	Text  string    `json:"text"`
	Link  string    `json:"link,omitempty"`
	Stand time.Time `json:"stand"`
}

var zeileRe = regexp.MustCompile(`^[a-z][a-z0-9.-]{0,39}$`)

// bericht reads and checks a's report against key; nil none.
func (a *Answer) bericht(key string) (*Bericht, error) {
	if len(a.Bericht) == 0 {
		return nil, nil
	}
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte(berichtVersion))
	m.Write(a.Bericht)
	var b Bericht
	if key == "" || !hmac.Equal([]byte(a.Zeichen), []byte(base64.RawURLEncoding.EncodeToString(m.Sum(nil)))) || json.Unmarshal(a.Bericht, &b) != nil || len(b.Zeilen) > maxZeilen {
		return nil, errVertrag
	}
	for _, z := range b.Zeilen {
		_, datum := time.Parse(time.DateOnly, z.Datum)
		if !zeileRe.MatchString(z.ID) || z.Text == "" || !kurz(z.Text, maxTitel) || strings.ContainsAny(z.Text, "<>&\"") ||
			(z.Link != "" && !https(z.Link)) || (z.Zahl == nil) == (z.Datum == "") || z.Datum != "" && datum != nil || z.Stand.IsZero() {
			return nil, errVertrag
		}
	}
	return &b, nil
}

// Gezeichnet is a report as it came, with its proof.
type Gezeichnet struct {
	Bericht string `json:"roh"`
	Zeichen string `json:"zeichen"`
}

// Berichte are s's report as kept: the newest, and the rows of the last
// one made while the plugin was open that the newest lacks (computed
// inside it, absent while closed), each with its own Stand.
func (s Stand) Berichte() (neu *Bericht, alt []BerichtZeile) {
	if s.Neu == nil || json.Unmarshal([]byte(s.Neu.Bericht), &neu) != nil || neu == nil {
		return nil, nil
	}
	var o *Bericht
	if s.Offen != nil && json.Unmarshal([]byte(s.Offen.Bericht), &o) == nil && o != nil && !neu.Offen {
		for _, z := range o.Zeilen {
			if !slices.ContainsFunc(neu.Zeilen, func(n BerichtZeile) bool { return n.ID == z.ID }) {
				alt = append(alt, z)
			}
		}
	}
	return neu, alt
}

// Gesehen keeps the counts person saw on the card now and answers the
// ones she saw before (Seit dem letzten Mal, ADR 0005 §2).
func (p *Plugins) Gesehen(plugin, person string, jetzt map[string]int) (vorher map[string]int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	key := plugin + "/" + person
	s, ok := p.kept[key]
	if !ok {
		return nil
	}
	vorher = s.Gesehen
	if mustJSON(vorher) != mustJSON(jetzt) {
		s.Gesehen = jetzt
		p.kept[key] = s
		p.save()
	}
	return vorher
}

// ErrZu: the plugin says it is closed now (423), or the person did not
// grant it to show suggestions.
var ErrZu = protokoll.Errorf("plugin: closed")

// Ende is one person of a suggestion: a name and her card UIDs.
type Ende struct {
	Name     string `json:"name"`
	Haushalt string `json:"haushalt,omitempty"`
	Handy    string `json:"handy,omitempty"`
}

// Vorschlag is one live suggestion (or Steht nahe row): never kept.
type Vorschlag struct {
	ID         string `json:"id"`
	Art        string `json:"art"`
	X          Ende   `json:"x"`
	Y          *Ende  `json:"y,omitempty"`
	Rolle      string `json:"rolle,omitempty"`
	Gruppe     string `json:"gruppe,omitempty"`
	Ueber      string `json:"ueber,omitempty"`
	Zusatz     string `json:"zusatz,omitempty"`
	Vorher     string `json:"vorher,omitempty"`
	Geburtstag string `json:"geburtstag,omitempty"`
	Ort        string `json:"ort,omitempty"`
	Firma      string `json:"firma,omitempty"`
	Stufe      string `json:"stufe,omitempty"`
	Zuletzt    string `json:"zuletzt,omitempty"`
	Quelle     string `json:"quelle,omitempty"`
	Warum      string `json:"warum,omitempty"`
	Plugin     string `json:"-"`
}

var idRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func (v Vorschlag) gueltig() bool {
	ok := idRe.MatchString(v.ID) && v.X.Name != "" && (v.Warum == "" || https(v.Warum)) &&
		slices.Contains([]string{"", "nachrichten", "gruppe", "karte", "mail", "fotos"}, v.Quelle)
	for _, t := range []string{v.X.Name, v.Rolle, v.Gruppe, v.Ueber, v.Zusatz, v.Vorher, v.Geburtstag, v.Ort, v.Firma, v.Stufe, v.Zuletzt} {
		ok = ok && kurz(t, maxTitel) && !strings.ContainsAny(t, "<>")
	}
	return ok && (v.Y == nil || v.Y.Name != "")
}

// zwei are person's instances that serve contract 2.
func (p *Plugins) zwei(person string) (out []Instance) {
	for _, i := range p.fuer(person) {
		p.mu.Lock()
		s := p.kept[i.Plugin+"/"+person]
		p.mu.Unlock()
		if s.Vertrag >= Version2 {
			out = append(out, i)
		}
	}
	return out
}

// Vorschlaege asks person's plugins live for art's rows, the ones she
// refused left out; ErrZu when every plugin is closed. Nothing is kept.
func (p *Plugins) Vorschlaege(ctx context.Context, person, art string) ([]Vorschlag, error) {
	var out []Vorschlag
	err := ErrZu
	for _, i := range p.zwei(person) {
		p.nachreichen(ctx, i, person)
		vs, e := p.live(ctx, i, person, art)
		if e != nil {
			if !errors.Is(e, ErrZu) {
				err = e
			}
			continue
		}
		err = nil
		p.mu.Lock()
		nein := p.kept[i.Plugin+"/"+person].Nein
		p.mu.Unlock()
		for _, v := range vs {
			if v.Art == art && v.gueltig() && !slices.Contains(nein, v.ID) {
				v.Plugin = i.Plugin
				out = append(out, v)
			}
		}
	}
	return out, err
}

func (p *Plugins) live(ctx context.Context, i Instance, person, art string) ([]Vorschlag, error) {
	var a struct {
		Zeilen []Vorschlag `json:"zeilen"`
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, i.URL+Path2+"/vorschlaege?"+url.Values{"person": {person}, "art": {art}}.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set(Header, i.Key)
	resp, err := p.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusLocked:
		return nil, ErrZu
	case resp.StatusCode != http.StatusOK:
		return nil, protokoll.Errorf("plugin: HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBody)).Decode(&a); err != nil {
		return nil, protokoll.Errorf("plugin: %w", err)
	}
	return a.Zeilen[:min(len(a.Zeilen), maxVorschlaege)], nil
}

// Entscheid is what she said about a suggestion: ja, nein, spaeter, weissnicht.
type Entscheid struct {
	ID      string `json:"id"`
	Antwort string `json:"antwort"`
}

// Entscheiden tells plugin what person decided, signed. A nein is kept
// as the opaque id, so it is never shown again, and sent again with the
// next post while the plugin could not take it.
func (p *Plugins) Entscheiden(ctx context.Context, plugin, person string, es []Entscheid) error {
	i := slices.IndexFunc(p.zwei(person), func(i Instance) bool { return i.Plugin == plugin })
	if i < 0 {
		return ErrZu
	}
	inst := p.zwei(person)[i]
	key := plugin + "/" + person
	p.mu.Lock()
	s := p.kept[key]
	for _, e := range es {
		if e.Antwort == "nein" && !slices.Contains(s.Nein, e.ID) {
			s.Nein, s.Nachreichen = append(s.Nein, e.ID), append(s.Nachreichen, e)
		}
	}
	p.kept[key] = s
	p.save()
	p.mu.Unlock()
	err := p.posten(ctx, inst, person, es)
	if err == nil {
		p.gesandt(key, es)
	}
	return err
}

// nachreichen sends the noes the plugin could not take before.
func (p *Plugins) nachreichen(ctx context.Context, i Instance, person string) {
	key := i.Plugin + "/" + person
	p.mu.Lock()
	es := slices.Clone(p.kept[key].Nachreichen)
	p.mu.Unlock()
	if len(es) > 0 && p.posten(ctx, i, person, es) == nil {
		p.gesandt(key, es)
	}
}

func (p *Plugins) gesandt(key string, es []Entscheid) {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := p.kept[key]
	s.Nachreichen = slices.DeleteFunc(s.Nachreichen, func(e Entscheid) bool { return slices.Contains(es, e) })
	p.kept[key] = s
	p.save()
}

func (p *Plugins) posten(ctx context.Context, i Instance, person string, es []Entscheid) error {
	nonce := make([]byte, 16)
	rand.Read(nonce)
	b, _ := json.Marshal(map[string]any{"person": person, "am": p.Now().UTC(), "nonce": hex.EncodeToString(nonce), "ids": es})
	d := base64.RawURLEncoding.EncodeToString(b)
	m := hmac.New(sha256.New, []byte(i.Key))
	m.Write([]byte(entscheidVersion + d))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, i.URL+Path2+"/entscheiden", strings.NewReader(url.Values{"d": {d}, "s": {base64.RawURLEncoding.EncodeToString(m.Sum(nil))}}.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set(Header, i.Key)
	resp, err := p.Client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusLocked:
		return ErrZu
	}
	return protokoll.Errorf("plugin: HTTP %d", resp.StatusCode)
}
