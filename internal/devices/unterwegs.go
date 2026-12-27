package devices

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	"slices"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// Unterwegs are the public halves (PKIX) of the two keys a phone made in its
// keystore, which never leave it (homes ADR 0009 §8): Kurz opens with the
// screen lock or a finger for five minutes, Jedes wants the finger for each use.
type Unterwegs struct {
	Kurz  []byte    `json:"kurz"`
	Jedes []byte    `json:"jedes"`
	Seit  time.Time `json:"seit"`
}

func schluessel(der []byte) *ecdsa.PublicKey {
	k, err := x509.ParsePKIXPublicKey(der)
	p, ok := k.(*ecdsa.PublicKey)
	if err != nil || !ok || p.Curve != elliptic.P256() {
		return nil
	}
	return p
}

// Passt says whether unterschrift (ASN.1, SHA-256) under text is der's.
func Passt(der []byte, text string, unterschrift []byte) bool {
	k, h := schluessel(der), sha256.Sum256([]byte(text))
	return k != nil && ecdsa.VerifyASN1(k, h[:], unterschrift)
}

// UnterwegsAn keeps the keys of phone id, in place of those it had.
func (s *Store) UnterwegsAn(id string, kurz, jedes []byte) error {
	if a, b := schluessel(kurz), schluessel(jedes); a == nil || b == nil || a.Equal(b) {
		return protokoll.Errorf("devices: no two keys")
	}
	return s.unterwegs(id, "", &Unterwegs{kurz, jedes, s.now().UTC()})
}

// UnterwegsAus takes them from uid's phone id.
func (s *Store) UnterwegsAus(id, uid string) error { return s.unterwegs(id, uid, nil) }

func (s *Store) unterwegs(id, uid string, u *Unterwegs) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.list, func(d Device) bool { return d.ID == id && (uid == "" || d.UID == uid) })
	if i < 0 {
		return protokoll.Errorf("no such device")
	}
	s.list[i].Unterwegs = u
	return s.save()
}
