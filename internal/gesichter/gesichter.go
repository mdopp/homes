// Package gesichter links the contacts with Immich's people (owner
// 2026-11-05): a contact's „Fotos“ opens its Immich person, and a contact
// without a picture gets that person's face on the phones.
//
// Every contact has an Immich person of its name (owner 2026-11-06,
// Abgleichen): the Haushalts-Kontakte and the key owner's own
// Handy-Kontakte. Homes makes one where Immich has none of that name, and
// keeps the name and birthday of the ones it made; it never deletes,
// hides or renames another, but for a name the owner gives on „Wer ist
// das?“ and a face the owner says is „Kein Mensch“, hidden (wer.go). A person renamed in Immich renames its
// Haushalts-Kontakt (abgleich.go, folgen). The owner names a face in Immich, Immich
// offers the person of that name, the owner merges: the faces come from
// Immich itself.
//
// Two persons of the same name are one: the hourly run merges them
// (Zusammenfuehren); persons Immich holds close are offered to the key's
// owner as „Dieselbe Person?“ (dieselbe.go). A picture of the owner's own
// contact whose person has no face goes to Immich, archived, and the
// person Immich gives its face is asked as „Ist das …?“
// (kontaktbilder.go). Nothing else is merged, and nothing without a Ja.
//
// Immich is asked in the background only (Pflegen), never while a page or
// the phones' feed waits: every hour, each face once and again only when
// Immich changed it or after BildTTL, made small (≤ 96 px). All of it is
// kept in HOMES_DATA/immich-gesichter.json. Without the owner's key there
// are no faces and no persons; the link searches Immich for the name.
package gesichter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // a contact's own photo (kontaktantwort.Foto)
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/immich"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
)

const (
	cacheDatei = "immich-gesichter.json"
	// maxAufrufe bounds a run's calls to Immich while matching contacts.
	maxAufrufe = 200
	// BildTTL is how long a face is kept before it is fetched again.
	BildTTL = 7 * 24 * time.Hour
	// Kante is a face's longest side on the phones, in pixels.
	Kante = 96
)

// Gesichter is Immich as the contacts see it.
type Gesichter struct {
	Immich   *immich.Client // nil: no key, so no faces and no persons
	Kontakte *caldav.Client // the household's and the owner's own contacts; nil: none
	Web      string         // HOMES_IMMICH_PUBLIC_URL, https://photos.<domain>
	Dir      string         // HOMES_DATA
	Now      func() time.Time
	// Handy keeps a change for the key owner's phone to write into their
	// own contacts (kontaktantwort.Store.Handy, handy.go); nil: none asked
	Handy func(wer string, a HandyAenderung) error
	// Danach runs at the end of each run of Pflegen: the contact net
	// (netz.Rechnen, owner 2026-11-09), which decides itself when it is due
	Danach func(context.Context) error

	mu         sync.Mutex
	geladen    bool
	stand      stand
	umfeldLauf time.Time // the last run of Umfelder that went through; zero: none since Homes started
	// The owner's answers win over a background run that read before them:
	// zug counts them, beantwortet is each contact key's last, weg the
	// persons merged away since Homes started.
	zug         uint64
	beantwortet map[string]uint64
	weg         map[string]bool
}

// beantworten notes an answer about the contact keys and the persons
// gone; g.mu is held.
func (g *Gesichter) beantworten(keys, gone []string) {
	g.zug++
	for _, k := range keys {
		g.beantwortet[k] = g.zug
	}
	for _, id := range gone {
		g.weg[id] = true
	}
}

// nachziehen takes into neu, made from what stood at zug seit, the keys
// answered since as jetzt has them; g.mu is held.
func nachziehen[V any](g *Gesichter, neu, jetzt map[string]V, seit uint64) {
	for k, z := range g.beantwortet {
		if v, da := jetzt[k]; z > seit && da {
			neu[k] = v
		} else if z > seit {
			delete(neu, k)
		}
	}
}

// stand is what Homes keeps of Immich.
type stand struct {
	Personen []immich.Person `json:"personen"`
	Bilder   map[string]bild `json:"bilder"` // by person id
	Email    string          `json:"email"`  // the key's Immich account
	Login    string          `json:"login"`  // the Homes login seen with that e-mail
	// Zuordnung is each contact's person, by "haushalt/<uid>" or "privat/<uid>"
	Zuordnung map[string]zuordnung `json:"zuordnung"`
	Fehlt     string               `json:"fehlt,omitempty"` // the permission the last run lacked
	// Rechte are the key's permissions as Immich last said them; nil unknown
	Rechte     []string `json:"rechte,omitempty"`
	FehltMerge string   `json:"fehltMerge,omitempty"` // a merge was refused for this permission
	// Naehe is, by named person, the persons whose face is closest to its
	Naehe map[string]naehe `json:"naehe,omitempty"`
	// Andere are those closest persons as Immich said them, unnamed ones too
	Andere  map[string]immich.Person `json:"andere,omitempty"`
	Fotos   map[string]zahl          `json:"fotos,omitempty"`   // photos per person, if the key may count them
	Nein    map[string]time.Time     `json:"nein,omitempty"`    // pairs the owner said are two, by paarKey
	Spaeter map[string]time.Time     `json:"spaeter,omitempty"` // pairs skipped: shown last
	// Kontaktbilder are the owner's contacts' pictures in Immich, by
	// "privat/<uid>" (kontaktbilder.go)
	Kontaktbilder map[string]kontaktbild `json:"kontaktbilder,omitempty"`
	// Kontaktfotos are the Haushalts-Kontakte's photos in Immich, by their
	// hash, in the album Album (kontaktfotos.go)
	Kontaktfotos map[string]kontaktfoto `json:"kontaktfotos,omitempty"`
	Album        string                 `json:"album,omitempty"`
	// Umfeld is, by person shown on „Dieselbe Person?“, its places and company (umfeld.go)
	Umfeld map[string]umfeld `json:"umfeld,omitempty"`
	// Ohne are the unnamed persons „Wer ist das?“ chooses from (wer.go),
	// Unbekannt those the owner does not know, by id
	Ohne      []immich.Person      `json:"ohne,omitempty"`
	Unbekannt map[string]time.Time `json:"unbekannt,omitempty"`
	// Versteckt are those the owner said are no person („Kein Mensch“),
	// hidden in Immich by Homes, by id: kept for Rückgängig
	Versteckt map[string]immich.Person `json:"versteckt,omitempty"`
	// Bekannt are the named persons seen, by id (handy.go); nil before
	// the first look, so the names given before it ask for nothing
	Bekannt map[string]bool `json:"bekannt"`
}

// zuordnung is a contact's Immich person; Eigen: Homes made it, so Homes
// keeps its name and birthday. Name is the contact's name and Immich the
// person's, each as Homes last saw or wrote it ("" not yet): what tells
// which side was renamed (abgleich.go, folgen).
type zuordnung struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Geburtstag string `json:"geburtstag,omitempty"`
	Eigen      bool   `json:"eigen,omitempty"`
	Immich     string `json:"immich,omitempty"`
	Handy      string `json:"handy,omitempty"` // the name the owner's phone was asked to write; "" none
}

type bild struct {
	JPEG   []byte    `json:"jpeg"`
	Stand  string    `json:"stand"` // the person's updatedAt it was made from
	Geholt time.Time `json:"geholt"`
}

// FromEnv is Immich at HOMES_IMMICH_PUBLIC_URL, with the owner's key when
// it is set; nil without the address.
func FromEnv(dir string) *Gesichter {
	web := strings.TrimRight(strings.TrimSpace(os.Getenv("HOMES_IMMICH_PUBLIC_URL")), "/")
	if u, err := url.Parse(web); web == "" || err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil
	}
	return &Gesichter{Immich: immich.FromEnv(), Web: web, Dir: dir}
}

func (g *Gesichter) now() time.Time {
	if g.Now != nil {
		return g.Now()
	}
	return time.Now()
}

// laden reads the kept state once; g.mu is held.
func (g *Gesichter) laden() {
	if g.geladen {
		return
	}
	g.geladen, g.beantwortet, g.weg = true, map[string]uint64{}, map[string]bool{}
	if b, err := os.ReadFile(filepath.Join(g.Dir, cacheDatei)); err == nil {
		json.Unmarshal(b, &g.stand)
	}
	st := &g.stand
	st.Zuordnung, st.Naehe, st.Andere, st.Fotos, st.Nein, st.Spaeter = leer(st.Zuordnung), leer(st.Naehe), leer(st.Andere), leer(st.Fotos), leer(st.Nein), leer(st.Spaeter)
	st.Kontaktbilder, st.Kontaktfotos, st.Umfeld, st.Unbekannt, st.Versteckt = leer(st.Kontaktbilder), leer(st.Kontaktfotos), leer(st.Umfeld), leer(st.Unbekannt), leer(st.Versteckt)
}

func leer[V any](m map[string]V) map[string]V {
	if m == nil {
		return map[string]V{}
	}
	return m
}

// person is the one named person of that name; none for no name, no
// person or two of the same name. g.mu is held.
func (g *Gesichter) person(name string) (immich.Person, bool) {
	g.laden()
	want, found, n := namen.Plain(name), immich.Person{}, 0
	for _, p := range g.stand.Personen {
		if want != "" && namen.Plain(p.Name) == want {
			found, n = p, n+1
		}
	}
	return found, n == 1
}

// Link is where „Fotos“ opens Immich for the contact (key as in
// Zuordnung) of that name: its person's page, else the one person of the
// name; "" without one (web/src/lib/route.ts: /people/<id>).
func (g *Gesichter) Link(key, name string) string {
	if g == nil {
		return ""
	}
	g.mu.Lock()
	p, ok := g.person(name)
	if z, da := g.stand.Zuordnung[key]; da {
		p.ID, ok = z.ID, true
	}
	g.mu.Unlock()
	if ok && g.Immich != nil {
		return g.Web + "/people/" + url.PathEscape(p.ID)
	}
	return "" // no person: Immich's smart search for a name shows anything (owner 2026-11-09: „eindeutig zuviel“)
}

// PersonSeite is person id's page in Immich, all of its photos; "" without
// an address.
func (g *Gesichter) PersonSeite(id string) string {
	if g == nil || g.Web == "" || id == "" {
		return ""
	}
	return g.Web + "/people/" + url.PathEscape(id)
}

// FotoSeite is the photo asset's page in Immich; "" without one.
func (g *Gesichter) FotoSeite(asset string) string {
	if g == nil || g.Web == "" || asset == "" {
		return ""
	}
	return g.Web + "/photos/" + url.PathEscape(asset)
}

// Gesehen: b is a face to show, a JPEG Immich cut with a size; an empty
// or broken one is none.
func Gesehen(b []byte) bool {
	c, err := jpeg.DecodeConfig(bytes.NewReader(b))
	return err == nil && c.Width > 0 && c.Height > 0
}

// Bild is the small face of name's person, as kept; nil without one.
func (g *Gesichter) Bild(name string) []byte {
	if g == nil || g.Immich == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if p, ok := g.person(name); ok {
		return g.stand.Bilder[p.ID].JPEG
	}
	return nil
}

// Wessen is the Homes login whose e-mail is the key's Immich account,
// as last seen (Merke); "" before.
func (g *Gesichter) Wessen() string {
	if g == nil || g.Immich == nil {
		return ""
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.laden()
	return g.stand.Login
}

// Merke notes login as the key's owner when email is the key's account
// (Authelia's Remote-Email of a page request): the background then knows
// whose Handy-Kontakte to match.
func (g *Gesichter) Merke(login, email string) {
	if g == nil || g.Immich == nil || login == "" {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.laden()
	if g.stand.Email != "" && strings.EqualFold(g.stand.Email, strings.TrimSpace(email)) && g.stand.Login != login {
		g.stand.Login = login
		g.save()
	}
}

// Fehlt are the permissions the key lacks, as Immich lists them or as a
// call was refused for them; "" none.
func (g *Gesichter) Fehlt() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.laden()
	var out []string
	for _, r := range append(slices.Clone(immich.Braucht), g.stand.Fehlt, g.stand.FehltMerge) {
		if r != "" && (!g.darf(r) || r == g.stand.Fehlt || r == g.stand.FehltMerge) && !slices.Contains(out, r) {
			out = append(out, r)
		}
	}
	return strings.Join(out, ", ")
}

// darf: the key has recht, or Immich has not said its permissions.
// g.mu is held.
func (g *Gesichter) darf(recht string) bool {
	st := g.stand
	return st.Rechte == nil || slices.Contains(st.Rechte, "all") || slices.Contains(st.Rechte, recht)
}

// Auffrischen asks Immich for its named people, and fetches the face of
// each that has none kept, a changed one, or one older than BildTTL; a
// face Immich has not is left out. Faces of people gone are dropped. The
// first werKandidaten unnamed ones the owner knows (wer.go) are kept, with
// their faces, and those a contact's photo suggests a name for.
func (g *Gesichter) Auffrischen(ctx context.Context) error {
	if g == nil || g.Immich == nil {
		return nil
	}
	people, ohne, err := g.Immich.People(ctx)
	if err != nil {
		return err
	}
	email, err := g.Immich.Wessen(ctx)
	rechte, rerr := g.Immich.Rechte(ctx)
	g.mu.Lock()
	g.laden()
	if err == nil || errors.As(err, new(immich.FehltRecht)) {
		g.stand.Email = email
	}
	if rerr == nil {
		g.stand.Rechte = rechte
	}
	alt := g.stand.Bilder
	vor, n := g.stand.vorschlaege(), 0
	ohne = slices.DeleteFunc(ohne, func(p immich.Person) bool {
		_, nie := g.stand.Unbekannt[p.ID]
		n += btoi(!nie && !g.weg[p.ID])
		return nie || g.weg[p.ID] || (n > werKandidaten && vor[p.ID] == "")
	})
	g.mu.Unlock()
	neu := map[string]bild{}
	for _, p := range slices.Concat(people, ohne) {
		b, ok := alt[p.ID]
		if !ok || b.Stand != p.Stand || g.now().Sub(b.Geholt) > BildTTL {
			if roh, err := g.Immich.Gesicht(ctx, p.ID); err == nil {
				if klein, err := Klein(roh, Kante); err == nil {
					b, ok = bild{JPEG: klein, Stand: p.Stand, Geholt: g.now()}, true
				}
			} else if ctx.Err() != nil {
				return ctx.Err()
			}
		}
		if ok {
			neu[p.ID] = b
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, id := range slices.Concat(slices.Collect(maps.Keys(g.stand.Andere)), slices.Collect(maps.Keys(g.stand.Versteckt))) { // the closest, faces kept for „Dieselbe Person?“; the hidden for Rückgängig
		if b, da := alt[id]; da && neu[id].JPEG == nil {
			neu[id] = b
		}
	}
	g.stand.Personen, g.stand.Bilder, g.stand.Ohne = slices.DeleteFunc(people, func(p immich.Person) bool { return g.weg[p.ID] }), neu, ohne
	return g.save()
}

func (g *Gesichter) danach(ctx context.Context) error {
	if g.Danach == nil {
		return nil
	}
	return g.Danach(ctx)
}

// Zuordnungen are each contact's Immich person id, by "haushalt/<uid>" or
// "privat/<uid>" (the contact net).
func (g *Gesichter) Zuordnungen() map[string]string {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.laden()
	out := map[string]string{}
	for k, z := range g.stand.Zuordnung {
		out[k] = z.ID
	}
	return out
}

// Namen are the named Immich persons not hidden, by id (the contact net's
// nodes without a contact).
func (g *Gesichter) Namen() map[string]string {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.laden()
	out := map[string]string{}
	for _, p := range g.stand.Personen {
		if name := strings.Join(strings.Fields(p.Name), " "); name != "" && !p.Versteckt {
			out[p.ID] = name
		}
	}
	return out
}

// save keeps the stand; g.mu is held.
func (g *Gesichter) save() error {
	return jsonfile.Save(filepath.Join(g.Dir, cacheDatei), g.stand)
}

// Pflegen keeps Immich's people fresh, merges those of one name, gives
// each of kontakte's contacts its person and asks for the closest faces,
// and asks the owner's phone through handy (Handy): now, then every jede.
func (g *Gesichter) Pflegen(ctx context.Context, jede time.Duration, kontakte *caldav.Client, handy func(string, HandyAenderung) error) {
	if g == nil || g.Immich == nil {
		return
	}
	g.Kontakte, g.Handy = kontakte, handy
	schritte := []struct {
		was string
		tun func(context.Context) error
	}{
		{"people and faces", g.Auffrischen}, {"persons of one name", g.Zusammenfuehren}, {"a person per contact", g.Abgleichen},
		{"new contacts for the owner's phone", g.Neuanlegen}, {"the contacts' pictures", g.Kontaktbilder},
		{"the household's contact photos", g.Kontaktfotos}, {"the closest faces", g.Vorschlagen},
		{"the places and company of the pairs", g.Umfelder}, {"the contact net", g.danach},
	}
	for {
		for _, s := range schritte {
			if err := s.tun(ctx); err != nil && ctx.Err() == nil {
				protokoll.Printf("homes: immich: %s: %v", protokoll.Wort(s.was), err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(jede):
		}
	}
}

// Klein is the JPEG (or PNG, a contact's own photo) b made no larger than
// kante on its longer side, each pixel the mean of those it covers, a
// transparent one white; the same b gives the same bytes.
func Klein(b []byte, kante int) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	return verkleinern(src, kante)
}

// verkleinern is src as Klein makes it.
func verkleinern(src image.Image, kante int) ([]byte, error) {
	sb := src.Bounds()
	w, h := sb.Dx(), sb.Dy()
	if w > kante || h > kante {
		w, h = max(1, w*kante/max(w, h)), max(1, h*kante/max(w, h))
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		y0, y1 := sb.Min.Y+y*sb.Dy()/h, sb.Min.Y+max((y+1)*sb.Dy()/h, y*sb.Dy()/h+1)
		for x := range w {
			x0, x1 := sb.Min.X+x*sb.Dx()/w, sb.Min.X+max((x+1)*sb.Dx()/w, x*sb.Dx()/w+1)
			var r, gr, bl, n uint64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					cr, cg, cb, ca := src.At(xx, yy).RGBA()
					w := uint64(0xffff - ca) // premultiplied: over white
					r, gr, bl, n = r+uint64(cr)+w, gr+uint64(cg)+w, bl+uint64(cb)+w, n+1
				}
			}
			dst.Set(x, y, color.RGBA64{uint16(r / n), uint16(gr / n), uint16(bl / n), 0xffff})
		}
	}
	var out bytes.Buffer
	err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 80})
	return out.Bytes(), err
}
