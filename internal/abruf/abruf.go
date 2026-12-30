// Package abruf fetches what Homes reads from the internet for the family:
// a page to keep as a note (merken), a song's page (merken), a podcast's
// feed (podcasts), MusicBrainz's answers (musicbrainz). One set of rules: only
// public addresses (never the house's own network, never the box, also
// not behind a name that points home), at most maxPage bytes, within
// fetchWait, at most five redirects, each checked again; and when a page
// does not answer, why, in the family's words.
package abruf

import (
	"cmp"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/protokoll"
)

const (
	maxPage   = 3 << 20
	fetchWait = 20 * time.Second
	userAgent = "Mozilla/5.0 (compatible; Homes; +https://github.com/mdopp/homes) Notizen"
)

// What the family reads when a page cannot be had.
var (
	ErrNoAddress = protokoll.Errorf("Das ist keine Webadresse. Sie beginnt mit https:// oder http://.")
	ErrPrivate   = protokoll.Errorf("Diese Adresse liegt im eigenen Netz; Homes merkt sich nur Seiten aus dem Internet.")
	ErrNoAnswer  = protokoll.Errorf("Die Seite antwortet gerade nicht. Später noch einmal versuchen.")
	ErrNoPage    = protokoll.Errorf("Unter dieser Adresse ist keine Webseite.")
)

// Fetcher gets pages. AllowPrivate is for the tests, whose pages are on
// 127.0.0.1; never on a box.
type Fetcher struct {
	AllowPrivate bool
	Max          int64                                                        // 0: maxPage
	Wait         time.Duration                                                // 0: fetchWait
	Lookup       func(ctx context.Context, host string) ([]netip.Addr, error) // the tests'; nil: the resolver
}

// nichtOeffentlich are IANA's special IPv4 ranges, beside those netip names
// (loopback, private, link-local, multicast): no web page is there.
var nichtOeffentlich = func() (ps []netip.Prefix) {
	for _, s := range strings.Fields("0.0.0.0/8 100.64.0.0/10 192.0.0.0/24 192.0.2.0/24 192.88.99.0/24 198.18.0.0/15 198.51.100.0/24 203.0.113.0/24 240.0.0.0/4") {
		ps = append(ps, netip.MustParsePrefix(s))
	}
	return ps
}()

// public says an address may be fetched: on the internet, not in the house.
// IPv4 only: the house's own devices have public IPv6 addresses, which
// nothing here can tell from the internet's, and every site to keep has IPv4.
func public(a netip.Addr) bool {
	a = a.Unmap()
	return a.Is4() && a.IsGlobalUnicast() && !a.IsPrivate() && !slices.ContainsFunc(nichtOeffentlich, func(p netip.Prefix) bool { return p.Contains(a) })
}

func (f Fetcher) lookup(ctx context.Context, host string) ([]netip.Addr, error) {
	if f.Lookup != nil {
		return f.Lookup(ctx, host)
	}
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// client is an HTTP client whose every connection is checked: the address
// it resolves to must be public, so a name pointing home is refused too.
func (f Fetcher) client() *http.Client {
	d := &net.Dialer{Timeout: 10 * time.Second}
	tr := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := f.lookup(ctx, host)
			if err != nil {
				return nil, err
			}
			// every allowed address in turn
			var last error = ErrPrivate
			for _, ip := range ips {
				if !f.AllowPrivate && !public(ip) {
					continue
				}
				c, err := d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
				if err == nil {
					return c, nil
				}
				last = err
			}
			return nil, last
		},
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
	}
	return &http.Client{Transport: tr, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return protokoll.Errorf("zu viele Weiterleitungen")
		}
		return checkURL(req.URL)
	}}
}

// checkURL is an address Homes fetches: http(s), a host, no login in it.
func checkURL(u *url.URL) error {
	if (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil {
		return ErrNoAddress
	}
	return nil
}

// Address reads what someone typed or sent as an address: the first
// http(s) address in it, without trailing punctuation.
func Address(s string) (*url.URL, error) {
	for _, w := range strings.Fields(s) {
		w = strings.TrimRight(strings.Trim(w, "<>\"'()[]"), ".,;:!?")
		if strings.HasPrefix(w, "http://") || strings.HasPrefix(w, "https://") {
			u, err := url.Parse(w)
			if err == nil && checkURL(u) == nil {
				return u, nil
			}
		}
	}
	return nil, ErrNoAddress
}

// Fetch gets a page: its final address and its text as UTF-8.
func (f Fetcher) Fetch(ctx context.Context, u *url.URL) (string, string, error) {
	final, ct, raw, charset, err := f.Get(ctx, u)
	if err != nil {
		return "", "", err
	}
	if ct != "" && ct != "text/html" && ct != "application/xhtml+xml" {
		return "", "", ErrNoPage
	}
	return final, Text(raw, charset), nil
}

// nachHause says whether a host's name or address alone is the house's.
func nachHause(host string) bool {
	if ip, err := netip.ParseAddr(host); err == nil && !public(ip) {
		return true
	}
	h := strings.ToLower(host)
	return h == "localhost" || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") || strings.HasSuffix(h, ".box") || strings.HasSuffix(h, ".lan") || strings.HasSuffix(h, ".home.arpa") || !strings.Contains(h, ".")
}

// Oeffentlich checks an address somebody else is to fetch (a speaker, an
// episode): one Homes would fetch itself, and no address behind its name is
// the house's own.
func (f Fetcher) Oeffentlich(ctx context.Context, adresse string) error {
	u, err := url.Parse(adresse)
	if err != nil || checkURL(u) != nil {
		return ErrNoAddress
	}
	if f.AllowPrivate {
		return nil
	}
	if nachHause(u.Hostname()) {
		return ErrPrivate
	}
	ips, err := f.lookup(ctx, u.Hostname())
	if err != nil {
		return why(u.Hostname(), err)
	}
	drin := func(a netip.Addr) bool {
		return a.Unmap().Is4() && !public(a) || a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast() || a.IsUnspecified()
	}
	if slices.ContainsFunc(ips, drin) || !slices.ContainsFunc(ips, public) {
		return ErrPrivate
	}
	return nil
}

// Get fetches whatever is at an address (a page, a feed, an API's JSON),
// by the same rules: its final address, its media type, its bytes and
// the charset the server named.
func (f Fetcher) Get(ctx context.Context, u *url.URL) (string, string, []byte, string, error) {
	if err := checkURL(u); err != nil {
		return "", "", nil, "", err
	}
	if !f.AllowPrivate && nachHause(u.Hostname()) {
		return "", "", nil, "", ErrPrivate
	}
	wait := f.Wait
	if wait == 0 {
		wait = fetchWait
	}
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", "", nil, "", ErrNoAddress
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.5")
	req.Header.Set("Accept-Language", "de-DE,de;q=0.9,en;q=0.5")
	res, err := f.client().Do(req)
	if err != nil {
		if errors.Is(err, ErrPrivate) {
			return "", "", nil, "", ErrPrivate
		}
		var ue *url.Error
		if errors.As(err, &ue) && errors.Is(ue.Err, ErrNoAddress) {
			return "", "", nil, "", ErrNoAddress
		}
		protokoll.Printf("homes: abruf: %s: %v", u.Host, err) // why it did not answer: the name, the way, the time
		return "", "", nil, "", why(u.Hostname(), err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return "", "", nil, "", protokoll.Errorf("Die Seite sagt „%d“: %w", res.StatusCode, ErrNoPage)
	}
	ct, params, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	raw, err := io.ReadAll(io.LimitReader(res.Body, cmp.Or(f.Max, maxPage)))
	if err != nil {
		protokoll.Printf("homes: abruf: %s: reading: %v", u.Host, err)
		return "", "", nil, "", &NoAnswer{Reason: u.Hostname() + " hat die Seite nicht ganz geschickt; die Verbindung brach ab.", Next: "Gleich noch einmal teilen."}
	}
	return res.Request.URL.String(), ct, raw, params["charset"], nil
}

// Antwort is what comes at an address meant to be heard: sound that does not
// end (Klang) and what it calls itself, or a short list of addresses.
type Antwort struct {
	Adresse string // where it led
	Klang   bool
	Name    string
	Liste   string
}

// klangWait is how long a station may take to answer.
const klangWait = 6 * time.Second

// Anfang are the first n bytes of what lies at u: a sound's tag without the sound.
func (f Fetcher) Anfang(ctx context.Context, u *url.URL, n int64) ([]byte, error) {
	if err := checkURL(u); err != nil {
		return nil, err
	}
	if !f.AllowPrivate && nachHause(u.Hostname()) {
		return nil, ErrPrivate
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, ErrNoAddress
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Range", "bytes=0-"+strconv.FormatInt(n-1, 10))
	c := f.client()
	defer c.CloseIdleConnections()
	res, err := c.Do(req)
	if err != nil {
		return nil, why(u.Hostname(), err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return nil, ErrNoPage
	}
	return io.ReadAll(io.LimitReader(res.Body, n)) // a server that knows no ranges sends all: the rest is not taken
}

// Klang looks what comes at an address, by the rules of Get, and hears none
// of it: a stream is left once it said what it is.
func (f Fetcher) Klang(ctx context.Context, u *url.URL) (Antwort, error) {
	if err := checkURL(u); err != nil {
		return Antwort{}, err
	}
	if !f.AllowPrivate && nachHause(u.Hostname()) {
		return Antwort{}, ErrPrivate
	}
	ctx, cancel := context.WithTimeout(ctx, klangWait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Antwort{}, ErrNoAddress
	}
	req.Header.Set("User-Agent", userAgent)
	c := f.client()
	defer c.CloseIdleConnections()
	res, err := c.Do(req)
	if errors.Is(err, ErrPrivate) {
		return Antwort{}, ErrPrivate
	}
	if err != nil {
		return Antwort{}, why(u.Hostname(), err)
	}
	defer res.Body.Close()
	if res.StatusCode >= 400 {
		return Antwort{}, ErrNoPage
	}
	a := Antwort{Adresse: res.Request.URL.String(), Name: strings.ToValidUTF8(res.Header.Get("icy-name"), "")}
	ct, _, _ := mime.ParseMediaType(res.Header.Get("Content-Type"))
	liste := strings.Contains(ct, "mpegurl") || strings.Contains(ct, "scpls")
	if a.Klang = !liste && (strings.HasPrefix(ct, "audio/") || ct == "application/ogg"); !a.Klang {
		raw, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
		a.Liste = string(raw)
	}
	return a, nil
}

// Text is a page's bytes as text: UTF-8 as it is, Latin-1 or
// Windows-1252 byte by byte (near enough for a note), a <meta charset>
// looked for when the header said nothing.
func Text(b []byte, charset string) string {
	cs := strings.ToLower(charset)
	if cs == "" {
		head := strings.ToLower(string(b[:min(len(b), 2048)]))
		if i := strings.Index(head, "charset="); i >= 0 {
			cs = strings.Trim(strings.SplitN(head[i+8:], `"`, 2)[0], `'" />`)
		}
	}
	if (cs == "iso-8859-1" || cs == "latin1" || cs == "windows-1252") && !utf8.Valid(b) {
		r := make([]rune, len(b))
		for i, c := range b {
			r[i] = rune(c)
		}
		return string(r)
	}
	return strings.ToValidUTF8(string(b), "�")
}

// NoAnswer is a page that did not answer, and why, in the family's words:
// the reason and what to do. It is ErrNoAnswer for errors.Is.
type NoAnswer struct {
	Reason, Next string
}

func (e *NoAnswer) Error() string        { return e.Reason + " " + e.Next }
func (e *NoAnswer) Is(target error) bool { return target == ErrNoAnswer }

// why is a transport error as a reason: the name not found, no way out,
// no answer in time, a refused or broken secure connection.
func why(host string, err error) error {
	var dns *net.DNSError
	var op *net.OpError
	var cert *tls.CertificateVerificationError
	switch {
	case errors.As(err, &dns) && dns.IsNotFound:
		return &NoAnswer{Reason: "Die Box findet " + host + " nicht: Diesen Namen gibt es im Internet nicht.", Next: "Ist der Link vollständig?"}
	case errors.As(err, &dns):
		return &NoAnswer{Reason: "Die Box konnte " + host + " nicht nachschlagen: Die Namensauflösung (DNS) antwortet nicht.", Next: "Später noch einmal teilen; bleibt es so, liegt es an der Box."}
	case errors.Is(err, context.DeadlineExceeded) || isTimeout(err):
		return &NoAnswer{Reason: host + " hat nicht rechtzeitig geantwortet (" + fetchWait.String() + ").", Next: "Später noch einmal teilen."}
	case errors.As(err, &cert):
		return &NoAnswer{Reason: "Die sichere Verbindung zu " + host + " kam nicht zustande: Das Zertifikat der Seite stimmt nicht.", Next: "Die Seite merkt sich Homes so nicht."}
	case errors.As(err, &op) && op.Op == "dial":
		return &NoAnswer{Reason: "Die Box kommt nicht zu " + host + " durch: keine Verbindung ins Internet von Homes aus.", Next: "Bleibt es so, liegt es an der Box; sag Bescheid."}
	}
	return &NoAnswer{Reason: host + " hat die Verbindung abgelehnt oder abgebrochen.", Next: "Später noch einmal teilen."}
}

func isTimeout(err error) bool {
	var t interface{ Timeout() bool }
	return errors.As(err, &t) && t.Timeout()
}

// so much sound a stream has to bring, and so long it may take
const (
	stromTon  = 8 << 10
	stromWait = 6 * time.Second
)

// Liefert says whether a stream brings sound now; a short answer that ends (a
// playlist) counts too.
func (f Fetcher) Liefert(ctx context.Context, adresse string) bool {
	u, err := url.Parse(adresse)
	if err != nil || checkURL(u) != nil {
		return false
	}
	ctx, ende := context.WithTimeout(ctx, cmp.Or(f.Wait, stromWait))
	defer ende()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", userAgent)
	c := f.client()
	defer c.CloseIdleConnections()
	res, err := c.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	n, err := io.CopyN(io.Discard, res.Body, stromTon)
	return res.StatusCode == http.StatusOK && n > 0 && (err == nil || errors.Is(err, io.EOF))
}
