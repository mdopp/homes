package haapp

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// What a person is in Homes, beside Home Assistant's admins and the guests.
const (
	Familie = "familie" // switches the whole house, at home
	Kind    = "kind"    // switches their rooms, at home, and sees only what is their own
)

// linkLogin begins the login of a person without an account in Home
// Assistant; the panel's door takes no account that calls itself so.
const linkLogin = "homes-link-"

// Mensch is one person an admin said something about. An account of Home
// Assistant nobody said anything about is the family's.
type Mensch struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Art    string    `json:"art"`
	Raeume []string  `json:"raeume,omitempty"` // a child's, by Home Assistant's names
	Konto  string    `json:"konto,omitempty"`  // the login in Home Assistant; "": comes in by a link of their own
	Hash   string    `json:"hash,omitempty"`   // the link's token, SHA-256 in hex
	Am     time.Time `json:"am"`
}

// Login is the name the person's things are kept under.
func (m Mensch) Login() string {
	if m.Konto != "" {
		return m.Konto
	}
	return linkLogin + m.ID
}

var (
	ErrMensch     = errors.New("Diese Person gibt es hier nicht mehr.")
	ErrMenschForm = errors.New("Schreib einen Namen mit höchstens 40 Zeichen und wähle, was die Person ist.")
	ErrMenschVoll = errors.New("Mehr als 50 Personen gehen nicht. Entferne erst eine.")
)

const meisteMenschen = 50

// Menschen are they in their file. A file that cannot be read lets nobody in
// who is not an admin: a limit forgotten would be a door open.
type Menschen struct {
	datei  string
	mu     sync.Mutex
	l      []Mensch
	kaputt error
}

// MenschenIn reads them from dir.
func MenschenIn(dir string) *Menschen {
	s := &Menschen{datei: path.Join(dir, "ha-menschen.json")}
	b, err := os.ReadFile(s.datei)
	if err == nil {
		err = json.Unmarshal(b, &s.l)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		s.kaputt = protokoll.Errorf("haapp: reading the persons: %w", err)
	}
	return s
}

// Alle is everybody, in the order they came.
func (s *Menschen) Alle() ([]Mensch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.l), s.kaputt
}

// Wer is the person behind a login; one nobody said anything about is the family's.
func (s *Menschen) Wer(login string) (Mensch, error) {
	l, err := s.Alle()
	if err != nil {
		return Mensch{}, err
	}
	if i := slices.IndexFunc(l, func(m Mensch) bool { return m.Login() == login }); i >= 0 {
		return l[i], nil
	}
	if strings.HasPrefix(login, linkLogin) { // removed a moment ago
		return Mensch{}, ErrMensch
	}
	return Mensch{Name: login, Art: Familie, Konto: login}, nil
}

// Zum is the person a link's token belongs to.
func (s *Menschen) Zum(token string) (Mensch, error) {
	l, err := s.Alle()
	if err != nil {
		return Mensch{}, err
	}
	h := []byte(tokenHash(token))
	for _, m := range l {
		if m.Hash != "" && subtle.ConstantTimeCompare([]byte(m.Hash), h) == 1 {
			return m, nil
		}
	}
	return Mensch{}, ErrMensch
}

func tokenHash(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

func neuerToken() (token, hash string) {
	b := make([]byte, 32)
	rand.Read(b) // never fails (crypto/rand, Go 1.24)
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, tokenHash(token)
}

func (s *Menschen) aendern(f func([]Mensch) ([]Mensch, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.kaputt != nil {
		return s.kaputt
	}
	l, err := f(slices.Clone(s.l))
	if err != nil {
		return err
	}
	if len(l) > meisteMenschen {
		return ErrMenschVoll
	}
	if err = jsonfile.Save(s.datei, l); err == nil {
		s.l = l
	}
	return err
}

func (m *Mensch) pruefen() error {
	m.Name = strings.Join(strings.Fields(m.Name), " ")
	if n := utf8.RuneCountInString(m.Name); n == 0 || n > 40 || m.Art != Familie && m.Art != Kind {
		return ErrMenschForm
	}
	if m.Art != Kind {
		m.Raeume = nil
	}
	return nil
}

// Setzen says what an account of Home Assistant is, or changes a person with a link.
func (s *Menschen) Setzen(id, konto, name, art string, raeume []string) error {
	neu := Mensch{Name: name, Art: art, Raeume: raeume, Konto: konto}
	if err := neu.pruefen(); err != nil {
		return err
	}
	return s.aendern(func(l []Mensch) ([]Mensch, error) {
		i := slices.IndexFunc(l, func(m Mensch) bool { return konto != "" && m.Konto == konto || konto == "" && m.ID == id })
		if i < 0 {
			if konto == "" {
				return nil, ErrMensch
			}
			neu.ID, neu.Am = rand.Text(), time.Now()
			return append(l, neu), nil
		}
		l[i].Name, l[i].Art, l[i].Raeume = neu.Name, neu.Art, neu.Raeume
		return l, nil
	})
}

// Neu is a person without an account, and their link's token: the only time it exists.
func (s *Menschen) Neu(name, art string, raeume []string) (string, error) {
	m := Mensch{ID: strings.ToLower(rand.Text()), Name: name, Art: art, Raeume: raeume, Am: time.Now()}
	if err := m.pruefen(); err != nil {
		return "", err
	}
	token, hash := neuerToken()
	m.Hash = hash
	return token, s.aendern(func(l []Mensch) ([]Mensch, error) { return append(l, m), nil })
}

// NeuerLink gives a person a new link; the old one and every device that came by it are out.
func (s *Menschen) NeuerLink(id string) (string, error) {
	token, hash := neuerToken()
	return token, s.aendern(func(l []Mensch) ([]Mensch, error) {
		i := slices.IndexFunc(l, func(m Mensch) bool { return m.ID == id && m.Konto == "" })
		if i < 0 {
			return nil, ErrMensch
		}
		l[i].Hash = hash
		return l, nil
	})
}

// Weg removes a person with a link, at once on all their devices.
func (s *Menschen) Weg(id string) error {
	return s.aendern(func(l []Mensch) ([]Mensch, error) {
		i := slices.IndexFunc(l, func(m Mensch) bool { return m.ID == id && m.Konto == "" })
		if i < 0 {
			return nil, ErrMensch
		}
		return slices.Delete(l, i, i+1), nil
	})
}
