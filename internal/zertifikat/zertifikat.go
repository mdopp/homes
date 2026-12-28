// Package zertifikat is the devices that may reach the household's photos from
// anywhere (owner 2026-12-28, homes ADR 0013): each has a client certificate of
// its own, made here. Caddy asks for it at immich's own address and Homes says
// whether it is one of these, by its SHA-256 alone; so a device is locked out
// the moment it leaves the list, and no authority has to be kept anywhere.
//
// Kept in HOMES_DATA/zertifikate.json: names and fingerprints. The file with
// the private key lies there only until it was fetched, at most Abholfrist,
// and locked with a password Homes shows once and does not keep.
package zertifikat

import (
	"cmp"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	pkcs12 "software.sslmate.com/src/go-pkcs12"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

const (
	// Datei is the file in HOMES_DATA.
	Datei = "zertifikate.json"
	// Abholfrist is how long a device's file waits to be fetched, once.
	Abholfrist = 24 * time.Hour
	// Gilt is how long a certificate is good.
	Gilt = 5 * 365 * 24 * time.Hour

	meiste   = 30
	nameLang = 40
	// gesehenTakt is how often a device's last visit is written down.
	gesehenTakt = time.Hour
)

var (
	ErrVoll = protokoll.Errorf("zertifikat: there are as many as there may be")
	ErrName = protokoll.Errorf("zertifikat: a device needs a name")
	ErrWeg  = protokoll.Errorf("zertifikat: it is no longer there")
)

// Geraet is one device. Abholen and P12 are empty once its file was fetched.
type Geraet struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Finger  string    `json:"finger"` // the certificate's SHA-256, as Caddy says it
	Von     string    `json:"von"`    // the admin who made it
	Seit    time.Time `json:"seit"`
	Bis     time.Time `json:"bis"`
	Gesehen time.Time `json:"gesehen,omitzero"`
	Abholen string    `json:"abholen,omitempty"` // SHA-256 of the link's token
	P12     []byte    `json:"p12,omitempty"`
}

// Store is the list, in memory and on disk.
type Store struct {
	pfad  string
	mu    sync.Mutex
	l     []Geraet
	jetzt func() time.Time
}

// Open reads dir's list; a broken file is an error, never an empty list.
func Open(dir string) (*Store, error) {
	s := &Store{pfad: filepath.Join(dir, Datei), jetzt: time.Now}
	b, err := os.ReadFile(s.pfad)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	return s, json.Unmarshal(b, &s.l)
}

func hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

func zufall(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// passwortZeichen leaves out what is misheard or mistyped: it is told by phone.
const passwortZeichen = "abcdefghkmnpqrstuvwxyz23456789"

// passwort is three groups of four, about 58 bits.
func passwort() string {
	var b strings.Builder
	for i := range 12 {
		if i > 0 && i%4 == 0 {
			b.WriteByte('-')
		}
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(passwortZeichen))))
		b.WriteByte(passwortZeichen[n.Int64()])
	}
	return b.String()
}

// Neu makes a certificate for name: the link's token and the file's password
// are said now and never again.
func (s *Store) Neu(von, name string) (token, wort string, err error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" || len([]rune(name)) > nameLang {
		return "", "", ErrName
	}
	jetzt := s.jetzt()
	key, err := rsa.GenerateKey(rand.Reader, 2048) // what every Windows and Android takes
	if err != nil {
		return "", "", err
	}
	nr, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return "", "", err
	}
	v := &x509.Certificate{SerialNumber: nr, Subject: pkix.Name{CommonName: name, Organization: []string{"Homes"}},
		NotBefore: jetzt.Add(-time.Hour), NotAfter: jetzt.Add(Gilt),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, v, v, &key.PublicKey, key)
	if err != nil {
		return "", "", err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return "", "", err
	}
	token, wort = zufall(24), passwort()
	// the old encryption is the one every Windows and Android reads; the file is good for one download over TLS
	p12, err := pkcs12.LegacyDES.Encode(key, cert, nil, wort)
	if err != nil {
		return "", "", err
	}
	f := sha256.Sum256(der)
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.l) >= meiste {
		return "", "", ErrVoll
	}
	return token, wort, s.setzen(append(slices.Clone(s.l), Geraet{ID: zufall(6), Name: name, Finger: hex.EncodeToString(f[:]), Von: von,
		Seit: jetzt, Bis: v.NotAfter, Abholen: hash(token), P12: p12}))
}

// setzen keeps l; the caller holds the lock.
func (s *Store) setzen(l []Geraet) error {
	if err := jsonfile.Save(s.pfad, l); err != nil {
		return err
	}
	s.l = l
	return nil
}

func (s *Store) wartet(g Geraet) bool {
	return g.Abholen != "" && s.jetzt().Before(g.Seit.Add(Abholfrist))
}

// Zum is the device whose file waits under token.
func (s *Store) Zum(token string) (Geraet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.zum(token)
}

func (s *Store) zum(token string) (Geraet, error) {
	h := hash(token)
	for _, g := range s.l {
		if s.wartet(g) && subtle.ConstantTimeCompare([]byte(g.Abholen), []byte(h)) == 1 {
			return g, nil
		}
	}
	return Geraet{}, ErrWeg
}

// Holen gives the file and forgets it: the link is used up.
func (s *Store) Holen(token string) (Geraet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, err := s.zum(token)
	if err != nil {
		return g, err
	}
	return g, s.aendern(g.ID, func(g *Geraet) { g.Abholen, g.P12 = "", nil })
}

func (s *Store) aendern(id string, tun func(*Geraet)) error {
	l := slices.Clone(s.l)
	i := slices.IndexFunc(l, func(g Geraet) bool { return g.ID == id })
	if i < 0 {
		return ErrWeg
	}
	tun(&l[i])
	return s.setzen(l)
}

// Sperren takes a device off the list; from now on its certificate opens nothing.
func (s *Store) Sperren(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := slices.DeleteFunc(slices.Clone(s.l), func(g Geraet) bool { return g.ID == id })
	if len(l) == len(s.l) {
		return ErrWeg
	}
	return s.setzen(l)
}

// Erlaubt says whether finger is a device's, and notes that it came.
func (s *Store) Erlaubt(finger string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	jetzt := s.jetzt()
	for _, g := range s.l {
		if len(finger) != sha256.Size*2 || g.Finger != strings.ToLower(finger) {
			continue
		}
		if !jetzt.Before(g.Bis) {
			return false
		}
		if jetzt.Sub(g.Gesehen) > gesehenTakt {
			if err := s.aendern(g.ID, func(g *Geraet) { g.Gesehen = jetzt }); err != nil {
				protokoll.Printf("zertifikat: when a device last came: %v", err)
			}
		}
		return true
	}
	return false
}

// Alle are the devices, by name, without their files; a file nobody fetched in time is thrown away.
func (s *Store) Alle() []Geraet {
	s.mu.Lock()
	defer s.mu.Unlock()
	if slices.ContainsFunc(s.l, func(g Geraet) bool { return g.Abholen != "" && !s.wartet(g) }) {
		l := slices.Clone(s.l)
		for i := range l {
			if !s.wartet(l[i]) {
				l[i].Abholen, l[i].P12 = "", nil
			}
		}
		if err := s.setzen(l); err != nil {
			protokoll.Printf("zertifikat: a file nobody fetched: %v", err)
		}
	}
	out := slices.Clone(s.l)
	for i := range out {
		out[i].P12 = nil
	}
	slices.SortFunc(out, func(a, b Geraet) int { return cmp.Or(strings.Compare(a.Name, b.Name), a.Seit.Compare(b.Seit)) })
	return out
}
