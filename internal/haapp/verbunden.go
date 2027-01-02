package haapp

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/jsonfile"
)

// ErrCode: the request is over, or there never was one.
var ErrCode = errors.New("haapp: no such request")

// codeGilt is how long a request waits for the person's yes.
const codeGilt = 10 * time.Minute

// Verbunden is who of Home Assistant's users is whom of the household. Nobody
// is taken by a name: the household's own sign-in says it, by the number it
// gives a person there (kennungen), or each says it once, signed in to Homes.
type Verbunden struct {
	path    string
	liste   string // the sign-in's file, number: login; "" without one
	jetzt   func() time.Time
	mu      sync.Mutex
	da      map[string]string // the user's id there: the login
	anfrage map[string]anfrage
}

type anfrage struct {
	id, name string
	bis      time.Time
}

// VerbundenIn reads dir's file; none yet is nobody. liste is the sign-in's own.
func VerbundenIn(dir, liste string) (*Verbunden, error) {
	v := &Verbunden{liste: liste, path: filepath.Join(dir, "ha-verbunden.json"), jetzt: time.Now, da: map[string]string{}, anfrage: map[string]anfrage{}}
	b, err := os.ReadFile(v.path)
	if errors.Is(err, fs.ErrNotExist) {
		return v, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &v.da)
	}
	return v, err
}

// getrennt marks, among the ids, a login that wants no connection: no id of
// Home Assistant's holds a colon.
const getrennt = "getrennt:"

// Login is the person behind the user id, or behind the number the
// household's sign-in gave them; "" for nobody yet.
func (v *Verbunden) Login(id, nummer string) string {
	v.mu.Lock()
	defer v.mu.Unlock()
	if l := v.da[id]; l != "" && !strings.Contains(id, ":") {
		return l
	}
	l := v.kennungen()[nummer]
	if l == "" || nummer == "" || v.da[getrennt+l] != "" {
		return ""
	}
	return l
}

// Getrennt says whether the person of the number ended it themselves.
func (v *Verbunden) Getrennt(nummer string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.da[getrennt+v.kennungen()[nummer]] != ""
}

// kennungen is the sign-in's list as it is now: written anew every few
// minutes, and too small to keep.
func (v *Verbunden) kennungen() map[string]string {
	var k map[string]string
	if b, err := os.ReadFile(v.liste); err == nil && json.Unmarshal(b, &k) == nil {
		return k
	}
	return nil
}

// Code asks for the user id, called name there: the one code a person says yes to.
func (v *Verbunden) Code(id, name string) string {
	v.mu.Lock()
	defer v.mu.Unlock()
	maps.DeleteFunc(v.anfrage, func(_ string, a anfrage) bool { return !v.jetzt().Before(a.bis) })
	for c, a := range v.anfrage {
		if a.id == id {
			return c
		}
	}
	c := rand.Text()
	v.anfrage[c] = anfrage{id, name, v.jetzt().Add(codeGilt)}
	return c
}

// Zeig is the name the request came with.
func (v *Verbunden) Zeig(code string) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	a, ok := v.anfrage[code]
	if !ok || !v.jetzt().Before(a.bis) {
		return "", ErrCode
	}
	return a.name, nil
}

// Ja makes the request's user login, and uses the code up.
func (v *Verbunden) Ja(code, login string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	a, ok := v.anfrage[code]
	if !ok || !v.jetzt().Before(a.bis) || login == "" {
		return ErrCode
	}
	neu := maps.Clone(v.da)
	neu[a.id] = login
	delete(neu, getrennt+login)
	if err := jsonfile.Save(v.path, neu); err != nil {
		return err
	}
	delete(v.anfrage, code)
	v.da = neu
	return nil
}

// Hat says whether anybody there is login.
func (v *Verbunden) Hat(login string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.da[getrennt+login] != "" {
		return false
	}
	hat := func(m map[string]string) bool { return slices.Contains(slices.Collect(maps.Values(m)), login) }
	return hat(v.da) || hat(v.kennungen())
}

// Weg ends all of login's, until they say yes again.
func (v *Verbunden) Weg(login string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	neu := maps.Clone(v.da)
	maps.DeleteFunc(neu, func(_, l string) bool { return l == login })
	neu[getrennt+login] = "ja"
	if err := jsonfile.Save(v.path, neu); err != nil {
		return err
	}
	v.da = neu
	return nil
}
