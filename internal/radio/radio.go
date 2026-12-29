// Package radio is the house's radio stations (owner 2026-12-25): the files
// of the share's radio folder (laib#646: *.strm, *.m3u), the one list Music
// Assistant and the voice take theirs from too. Whoever is of the house may
// add one, found by its name in the open directory radio-browser.info or
// given by its link, and take one out, for everybody.
package radio

import (
	"cmp"
	"context"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/mdopp/homes/internal/abruf"
	"github.com/mdopp/homes/internal/protokoll"
)

// What a person reads when it does not work.
var (
	ErrKein  = protokoll.Errorf("Unter diesem Link kommt kein Radio.")
	ErrName  = protokoll.Errorf("Der Sender braucht einen Namen.")
	ErrStumm = protokoll.Errorf("Das Senderverzeichnis antwortet gerade nicht. Versuch es gleich noch einmal oder füge den Link des Senders ein.")
)

// Bekannt is an error said in the family's words already.
func Bekannt(err error) bool {
	return err == ErrKein || err == ErrName || err == ErrStumm || err == abruf.ErrNoAddress || err == abruf.ErrPrivate
}

// eigene is the file Homes adds to; the others it only takes stations out of.
const eigene = "sender.m3u"

// Sender is one station: URL its address in the folder and its key, Strom
// the address a phone may play, which takes only a secure one ("": none, only
// a speaker at home plays it), Text what there is to hear and from where.
type Sender struct {
	URL   string `json:"url"`
	Name  string `json:"name"`
	Bild  string `json:"bild,omitempty"`
	Text  string `json:"text,omitempty"`
	Strom string `json:"strom,omitempty"`
	Web   string `json:"web,omitempty"` // its own website
	Da    bool   `json:"da,omitempty"`  // of what was found: in the house's list already
}

// Service is the folder and the way to the directory.
type Service struct {
	Dir         string
	Fetch       abruf.Fetcher
	Verzeichnis string // the directory's address; the tests'

	mu      sync.Mutex
	stroeme map[string]strom
	mehr    map[string]mehr
}

type strom struct {
	adresse string
	bis     time.Time
}

// Open is the service on the folder dir.
func Open(dir string) *Service {
	return &Service{Dir: dir, Verzeichnis: "https://all.api.radio-browser.info", stroeme: map[string]strom{}, mehr: map[string]mehr{}}
}

// FromEnv is the service on HOMES_RADIO_DIR; nil without one.
func FromEnv() *Service {
	if d := os.Getenv("HOMES_RADIO_DIR"); d != "" {
		return Open(d)
	}
	return nil
}

var (
	attribut = regexp.MustCompile(`([\w-]+)="([^"]*)"`)
	klammer  = regexp.MustCompile(`\([^)]*\)`)
	leer     = regexp.MustCompile(`\s+`)
)

func istAdresse(z string) bool {
	return strings.HasPrefix(z, "http://") || strings.HasPrefix(z, "https://")
}

// dateien are the folder's lists by name, hidden ones left out.
func (s *Service) dateien() ([]string, error) {
	es, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, err
	}
	var ns []string
	for _, e := range es {
		if n := e.Name(); e.Type().IsRegular() && !strings.HasPrefix(n, ".") && slices.Contains([]string{".strm", ".m3u", ".m3u8"}, filepath.Ext(n)) {
			ns = append(ns, n)
		}
	}
	return ns, nil
}

func (s *Service) zeilen(datei string) ([]string, error) {
	b, err := os.ReadFile(filepath.Join(s.Dir, datei))
	return strings.Split(strings.TrimPrefix(strings.ReplaceAll(string(b), "\r\n", "\n"), "\ufeff"), "\n"), err
}

// lesen are the folder's stations by name, each address once.
func (s *Service) lesen() ([]Sender, error) {
	ns, err := s.dateien()
	if err != nil {
		return nil, err
	}
	alle, schon := []Sender{}, map[string]bool{}
	for _, n := range ns {
		zs, err := s.zeilen(n)
		if err != nil {
			return nil, err
		}
		var kopf Sender
		if filepath.Ext(n) == ".strm" {
			kopf.Name = strings.TrimSuffix(n, ".strm")
		}
		for _, z := range zs {
			z = strings.TrimSpace(z)
			if rest, ok := strings.CutPrefix(z, "#EXTINF:"); ok {
				kopf = Sender{}
				for _, a := range attribut.FindAllStringSubmatch(rest, -1) {
					switch a[1] {
					case "tvg-logo":
						kopf.Bild = a[2]
					case "group-title":
						kopf.Text = a[2]
					}
				}
				_, name, _ := strings.Cut(attribut.ReplaceAllString(rest, ""), ",")
				kopf.Name = strings.TrimSpace(name)
			}
			if !istAdresse(z) {
				continue
			}
			if !schon[z] {
				schon[z] = true
				alle = append(alle, Sender{URL: z, Name: cmp.Or(kopf.Name, z), Bild: kopf.Bild, Text: kopf.Text})
			}
			kopf = Sender{}
		}
	}
	slices.SortStableFunc(alle, func(a, b Sender) int { return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return alle, nil
}

// Alle are the house's stations by name, each with what a phone may play and
// what the directory says of it where the list says nothing.
func (s *Service) Alle(ctx context.Context) ([]Sender, error) {
	s.mu.Lock()
	alle, err := s.lesen()
	s.mu.Unlock()
	if err != nil {
		return nil, err
	}
	var wg sync.WaitGroup
	for i := range alle {
		wg.Go(func() { alle[i].Strom = s.strom(ctx, alle[i].URL) })
		wg.Go(func() { s.ergaenzen(ctx, &alle[i]) })
	}
	wg.Wait()
	return alle, nil
}

// Namen is every station by name and address, from the folder alone: nobody in
// the internet is asked for its picture or website.
func (s *Service) Namen() ([]Sender, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lesen()
}

// Einer is the house's station of that address, with its website.
func (s *Service) Einer(ctx context.Context, adresse string) (Sender, bool) {
	s.mu.Lock()
	alle, _ := s.lesen()
	s.mu.Unlock()
	i := slices.IndexFunc(alle, func(d Sender) bool { return d.URL == adresse })
	if i < 0 {
		return Sender{}, false
	}
	s.ergaenzen(ctx, &alle[i])
	return alle[i], true
}

// Ist reports whether adresse is a station of the house, by its own address
// or the secure one a phone plays.
func (s *Service) Ist(_ context.Context, adresse string) bool {
	s.mu.Lock()
	alle, _ := s.lesen()
	s.mu.Unlock()
	kern := func(a string) string {
		_, a, _ = strings.Cut(a, "://")
		return strings.Replace(a, ":80/", "/", 1)
	}
	return slices.ContainsFunc(alle, func(d Sender) bool { return kern(d.URL) == kern(adresse) })
}

// strom is the secure address a phone may play for adresse, "" without one;
// an answer is kept a day, a missing one an hour.
func (s *Service) strom(ctx context.Context, adresse string) string {
	s.mu.Lock()
	k, ok := s.stroeme[adresse]
	s.mu.Unlock()
	if ok && time.Now().Before(k.bis) {
		return k.adresse
	}
	u, err := url.Parse(adresse)
	if err != nil {
		return ""
	}
	u.Scheme = "https"
	if u.Port() == "80" {
		u.Host = u.Hostname()
	}
	k = strom{bis: time.Now().Add(time.Hour)}
	if a, err := s.Fetch.Klang(ctx, u); err == nil && a.Klang && strings.HasPrefix(a.Adresse, "https://") {
		k = strom{u.String(), time.Now().Add(24 * time.Hour)} // not where it led today: that may be another tomorrow
	}
	if ctx.Err() == nil {
		s.mu.Lock()
		s.stroeme[adresse] = k
		s.mu.Unlock()
	}
	return k.adresse
}

// Suchen finds stations by a name, or the one a link leads to.
func (s *Service) Suchen(ctx context.Context, was string) ([]Sender, error) {
	was = strings.TrimSpace(was)
	if was == "" {
		return []Sender{}, nil
	}
	var gefunden []Sender
	var err error
	if istAdresse(was) {
		gefunden, err = s.amLink(ctx, was)
	} else {
		gefunden, err = s.imVerzeichnis(ctx, was)
	}
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	da, err := s.lesen()
	s.mu.Unlock()
	for i, g := range gefunden {
		gefunden[i].Da = slices.ContainsFunc(da, func(d Sender) bool { return d.URL == g.URL })
	}
	return gefunden, err
}

// imVerzeichnis asks radio-browser.info, only with the name: the most heard
// first, each name and address once, none that a phone's player cannot take.
func (s *Service) imVerzeichnis(ctx context.Context, name string) ([]Sender, error) {
	zs, err := s.fragen(ctx, "search", url.Values{"name": {name}, "hidebroken": {"true"}, "order": {"clickcount"}, "reverse": {"true"}, "limit": {"60"}})
	if err != nil {
		return nil, err
	}
	out, schon := []Sender{}, map[string]bool{}
	for _, z := range zs {
		n := z.name()
		if k := strings.ToLower(n); n == "" || !istAdresse(z.URL) || strings.ContainsAny(z.URL, " \r\n\"") || z.HLS != 0 || schon[k] || schon[z.URL] {
			continue
		} else {
			schon[k], schon[z.URL] = true, true
		}
		if out = append(out, Sender{URL: z.URL, Name: n, Bild: bild(z.Favicon), Text: z.text(), Web: seite(z.Homepage)}); len(out) == 20 {
			break
		}
	}
	return out, nil
}

// amLink is what comes at a link: a stream itself, or the first of a playlist.
func (s *Service) amLink(ctx context.Context, link string) ([]Sender, error) {
	u, err := abruf.Address(link)
	if err != nil {
		return nil, err
	}
	for range 2 {
		a, err := s.Fetch.Klang(ctx, u)
		if err == abruf.ErrPrivate {
			return nil, err
		} else if err != nil {
			return nil, ErrKein
		}
		if a.Klang {
			return []Sender{{URL: u.String(), Name: cmp.Or(sauber(a.Name), u.Hostname())}}, nil
		}
		next := ""
		for z := range strings.Lines(a.Liste) {
			z = strings.TrimSpace(z)
			if i := strings.Index(z, "="); strings.HasPrefix(z, "File") && i > 0 { // a .pls
				z = z[i+1:]
			}
			if istAdresse(z) {
				next = z
				break
			}
		}
		if next == "" || strings.Contains(a.Liste, "#EXT-X-") {
			return nil, ErrKein
		}
		if u, err = abruf.Address(next); err != nil {
			return nil, ErrKein
		}
	}
	return nil, ErrKein
}

// sauber is a name as a line of the list can carry it.
func sauber(n string) string {
	n = leer.ReplaceAllString(strings.NewReplacer(`"`, " ", ",", " ", "\u0000", "").Replace(n), " ")
	if r := []rune(n); len(r) > 60 {
		n = string(r[:60])
	}
	return strings.TrimSpace(strings.TrimLeft(n, "# "))
}

// seite is a station's website; "" when the directory's word is no address.
func seite(a string) string {
	if u, err := url.Parse(strings.TrimSpace(a)); err == nil && istAdresse(u.String()) && u.Host != "" && u.User == nil && len(a) < 500 {
		return u.String()
	}
	return ""
}

func bild(b string) string {
	if strings.HasPrefix(b, "https://") && !strings.ContainsAny(b, " \r\n\"") && len(b) < 500 {
		return b
	}
	return ""
}

// Dazu puts a station on the house's list; one that is there stays as it is.
func (s *Service) Dazu(ctx context.Context, neu Sender) (string, error) {
	u, err := abruf.Address(neu.URL)
	if err != nil {
		return "", err
	}
	if err := s.Fetch.Oeffentlich(ctx, u.String()); err != nil {
		return "", err
	}
	name := sauber(neu.Name)
	if name == "" {
		return "", ErrName
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	alle, err := s.lesen()
	if err != nil {
		return "", err
	}
	if slices.ContainsFunc(alle, func(d Sender) bool { return d.URL == u.String() }) {
		return "„" + name + "“ ist schon in eurer Liste.", nil
	}
	zs, err := s.zeilen(eigene)
	if os.IsNotExist(err) {
		zs = []string{"#EXTM3U"}
	} else if err != nil {
		return "", err
	}
	logo := ""
	if b := bild(neu.Bild); b != "" {
		logo = ` tvg-logo="` + b + `"`
	}
	for len(zs) > 0 && strings.TrimSpace(zs[len(zs)-1]) == "" {
		zs = zs[:len(zs)-1]
	}
	if t := leer.ReplaceAllString(strings.ReplaceAll(neu.Text, `"`, " "), " "); t != "" && len(t) < 200 {
		logo += ` group-title="` + t + `"`
	}
	if err := s.schreiben(eigene, append(zs, "#EXTINF:-1"+logo+","+name, u.String())); err != nil {
		return "", err
	}
	return "„" + name + "“ ist in eurer Liste.", nil
}

// Weg takes a station out of every list of the folder.
func (s *Service) Weg(adresse string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ns, err := s.dateien()
	if err != nil {
		return err
	}
	for _, n := range ns {
		zs, err := s.zeilen(n)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(zs, func(z string) bool { return strings.TrimSpace(z) == adresse }) {
			continue
		}
		if filepath.Ext(n) == ".strm" {
			if err := os.Remove(filepath.Join(s.Dir, n)); err != nil {
				return err
			}
			continue
		}
		var bleibt []string
		for _, z := range zs {
			if strings.TrimSpace(z) != adresse {
				bleibt = append(bleibt, z)
				continue
			}
			for len(bleibt) > 0 && strings.HasPrefix(bleibt[len(bleibt)-1], "#") && !strings.HasPrefix(bleibt[len(bleibt)-1], "#EXTM3U") {
				bleibt = bleibt[:len(bleibt)-1] // what was said of it
			}
		}
		if err := s.schreiben(n, bleibt); err != nil {
			return err
		}
	}
	return nil
}

// schreiben replaces a list whole; it belongs to whom the folder belongs to,
// so that the share goes on with it.
func (s *Service) schreiben(datei string, zs []string) error {
	ziel, neu := filepath.Join(s.Dir, datei), filepath.Join(s.Dir, "."+datei+".neu")
	if err := os.WriteFile(neu, []byte(strings.TrimRight(strings.Join(zs, "\n"), "\n")+"\n"), 0o664); err != nil {
		return err
	}
	if fi, err := os.Stat(s.Dir); err == nil {
		if st, ok := fi.Sys().(*syscall.Stat_t); ok {
			if err := os.Chown(neu, int(st.Uid), int(st.Gid)); err != nil {
				protokoll.Printf("homes: radio: the list's owner: %v", err)
			}
		}
	}
	return os.Rename(neu, ziel)
}
