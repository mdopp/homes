package devices

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"maps"
	"time"

	"github.com/mdopp/homes/internal/protokoll"
)

// What a pairing hands the phone is a code, never the token (ADR 0011): any
// app on the phone may catch the link it travels in. It gets a token only
// once, within CodeGilt, and only with the secret whose fingerprint the app
// named when it opened the pairing page.
const (
	CodeGilt     = 10 * time.Minute
	codeVersuche = 3 // wrong secrets before the code is gone
	codeOffen    = 5 // codes one person has open; the oldest makes room
)

// ErrCode is a code that gets nothing: unknown, used, too old, or shown
// without its secret. Which of them is nobody's to learn.
var ErrCode = protokoll.Errorf("devices: the pairing code is not valid")

// kopplung is a pairing its person confirmed and no phone has fetched yet;
// in memory only: a restart forgets it, and the person pairs again.
type kopplung struct {
	uid, name  string
	pruefsumme string // of the app's secret; "": a QR code's, shown before any phone is known
	neu        bool   // the person was just invited (Einladen)
	bis        time.Time
	fehl       int
}

// Pruefsumme is the fingerprint of an app's secret: SHA-256, base64url.
func Pruefsumme(geheimnis string) string {
	h := sha256.Sum256([]byte(geheimnis))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

// IstPruefsumme says whether s has a fingerprint's shape (32 bytes in base64url).
func IstPruefsumme(s string) bool {
	b, err := base64.RawURLEncoding.Strict().DecodeString(s)
	return err == nil && len(b) == sha256.Size && len(s) == 43
}

// Anbieten is a code for a phone of uid's, who just confirmed it.
func (s *Store) Anbieten(name, uid, pruefsumme string) string {
	return s.anbieten(&kopplung{uid: uid, name: name, pruefsumme: pruefsumme})
}

// Einladen is a code for the first phone of uid, invited and without a
// password yet: who scans it is in. The caller makes sure of the latter.
func (s *Store) Einladen(name, uid string) string {
	return s.anbieten(&kopplung{uid: uid, name: name, neu: true})
}

func (s *Store) anbieten(neu *kopplung) string {
	code := rand.Text() // 130 random bits
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	maps.DeleteFunc(s.offen, func(_ string, k *kopplung) bool { return now.After(k.bis) })
	aelteste, n := "", 0
	for h, k := range s.offen {
		if k.uid != neu.uid {
			continue
		}
		if n++; aelteste == "" || k.bis.Before(s.offen[aelteste].bis) {
			aelteste = h
		}
	}
	if n >= codeOffen {
		delete(s.offen, aelteste)
	}
	if s.offen == nil {
		s.offen = map[string]*kopplung{}
	}
	neu.bis = now.Add(CodeGilt)
	s.offen[hash(code)] = neu
	return code
}

// Einloesen mints the device a code stands for, for the person who confirmed
// it, and uses the code up.
func (s *Store) Einloesen(code, geheimnis string) (Device, string, error) {
	k := s.nimm(hash(code), geheimnis)
	if k == nil {
		return Device{}, "", ErrCode
	}
	return s.mint(k.name, k.uid, k.neu)
}

// nimm takes the pairing under h out of the open ones, nil when it is not to be had.
func (s *Store) nimm(h, geheimnis string) *kopplung {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := s.offen[h]
	if k == nil {
		return nil
	}
	if s.now().After(k.bis) {
		delete(s.offen, h)
		return nil
	}
	if k.pruefsumme != "" && subtle.ConstantTimeCompare([]byte(Pruefsumme(geheimnis)), []byte(k.pruefsumme)) != 1 {
		if k.fehl++; k.fehl >= codeVersuche {
			delete(s.offen, h)
		}
		protokoll.Printf("homes: devices: a pairing code was shown without its app's secret, try %d", k.fehl)
		return nil
	}
	delete(s.offen, h)
	return k
}
