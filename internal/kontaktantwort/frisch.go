package kontaktantwort

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/caldav"
)

// Frisch vor dem Schreiben (owner 2026-12-01, „Leg los“): Homes' mirror of a phone's contacts is only
// as fresh as its last backup, and a decision made before the next one was made against a stale
// card (field case: 20:29 a decision, 20:32 the first export in the new form). So before the phone
// writes a correction it sends the contact's card as it is now; Homes puts it into the mirror and
// checks each change again against it: still right (the value it was made against is there, or what
// it would write is there already) it goes to the phone; else it is not written and comes back to
// its owner as a conflict — what the phone has now beside what was to be written, one tap each way
// (konflikt.go), never a silent refusal. And a contact's page opened while the phone's app is
// online asks for that one card (KarteHolen); the page follows when it arrives.

// Frisch checks wer's answer id, waiting for the phone, against ct — the contact's card as the
// phone has it now: a change that is no longer right is not sent (Uebersprungen) and keeps what the
// phone has instead (AmHandyTeile, AmHandyWert) for its owner to decide again. The answer as it
// stands then (korrekturVon serves what is still to write); ErrWeg when nothing of it waits.
func (s *Store) Frisch(id, wer string, ct caldav.Contact) (Frage, error) {
	var f Frage
	anders := false
	err := s.change(func(all []Frage) ([]Frage, error) {
		i := slices.IndexFunc(all, func(f Frage) bool { return f.ID == id && f.Wer == wer && f.WartetAufsHandy() })
		if i < 0 {
			return nil, ErrWeg
		}
		g := &all[i]
		for j, a := range g.Aenderungen {
			if a.Stand != Angenommen || g.Gehalten(j) {
				continue
			}
			if ok, jetzt := Passt(a, ct); !ok {
				anders = true
				g.Aenderungen[j].Stand = Uebersprungen
				if a.Art == ArtName {
					t := TeileVon(ct)
					g.Aenderungen[j].AmHandyTeile = &t
				} else {
					g.Aenderungen[j].AmHandyWert = &jetzt
				}
			}
		}
		if anders && !g.WartetAufsHandy() {
			now := s.now()
			g.Handy = &now
		}
		f = *g
		return all, nil
	})
	if anders {
		s.melden(f, err)
	}
	return f, err
}

// Passt says whether a is still right for the card ct, as the phone would find it: the value it was
// made against is there, or what it writes is there already (or what it takes away is gone); a
// photo, a message, a relation and a group always. Else false and what ct has there instead, as the
// conflict says it: a name's text, a single field's value, a list's values on one line.
func Passt(a Aenderung, ct caldav.Contact) (bool, string) {
	f := FelderVon(ct)
	switch a.Art {
	case ArtName:
		if a.VorherTeile == nil || a.NachherTeile == nil {
			return true, ""
		}
		t := TeileVon(ct)
		v := *a.VorherTeile
		ok := t.Gleich(v) || t.Gleich(*a.NachherTeile) || v.Zeile != 0 && v.Zeile == t.Zeile && v.Version != "" && v.Version == t.Version
		return ok, t.Text()
	case "telefon":
		var ns []string
		for _, t := range f.Telefone {
			ns = append(ns, t.Nummer)
		}
		return inListe(a.Vorher, a.Nachher, ns, nummer), strings.Join(ns, ", ")
	case "mail":
		var ms []string
		for _, m := range f.Mails {
			ms = append(ms, m.Adresse)
		}
		return inListe(a.Vorher, a.Nachher, ms, strings.ToLower), strings.Join(ms, ", ")
	case "spitzname":
		return inListe(a.Vorher, a.Nachher, f.Spitznamen, strings.ToLower), strings.Join(f.Spitznamen, ", ")
	case "profil":
		return profilPasst(a, f.Profile)
	case "adresse":
		return adressePasst(a, f.Adressen)
	case "geburtstag", "firma", "position":
		cur := map[string]string{"geburtstag": f.Geburtstag, "firma": f.Firma, "position": f.Position}[a.Art]
		return cur == strings.TrimSpace(a.Vorher) || cur == strings.TrimSpace(a.Nachher), cur
	}
	return true, ""
}

// inListe says whether a change of one value of a list (vorher → nachher, "" new or taken away) is
// still right for have, values compared as same has them.
func inListe(vorher, nachher string, have []string, same func(string) string) bool {
	da := func(v string) bool {
		return slices.ContainsFunc(have, func(h string) bool { return same(h) == same(v) })
	}
	switch {
	case strings.TrimSpace(vorher) == "":
		return true // a new one: added, or there already
	case strings.TrimSpace(nachher) == "":
		return true // taken away: there, or gone already
	}
	return da(vorher) || da(nachher)
}

// profilPasst is Passt for a profile, by its platform.
func profilPasst(a Aenderung, have []Profil) (bool, string) {
	p := cmp.Or(a.NachherArt, a.VorherArt)
	var ns []string
	var texte []string
	for _, x := range have {
		texte = append(texte, x.Text())
		if strings.EqualFold(x.Plattform, p) {
			ns = append(ns, x.Name)
		}
	}
	return inListe(a.Vorher, a.Nachher, ns, strings.ToLower), strings.Join(texte, ", ")
}

// adressePasst is Passt for a postal address.
func adressePasst(a Aenderung, have []Adresse) (bool, string) {
	var zs []string
	for _, x := range have {
		zs = append(zs, x.Zeile())
	}
	da := func(x *Adresse) bool { return x != nil && slices.ContainsFunc(have, x.gleich) }
	ok := a.VorherAdresse == nil || a.NachherAdresse == nil || da(a.VorherAdresse) || da(a.NachherAdresse)
	return ok, strings.Join(zs, "; ")
}

// Wie lange eine Seite auf die frische Karte wartet, und wie lange eine angekommene frisch ist.
const (
	KarteWarten = 20 * time.Second
	KarteFrisch = time.Minute
)

// karten is what the store knows of the mirror's freshness and the pages' asks; in memory.
type karten struct {
	mu      sync.Mutex
	rufer   []func(wer, uid string) bool
	hoerer  []func(wer, uid string)
	alle    map[string]time.Time // wer → the last whole backup
	eine    map[string]time.Time // wer/uid → the last card of that contact alone
	gefragt map[string]time.Time // wer/uid → when a page asked the phone for it
}

func (s *Store) k() *karten {
	s.kOnce.Do(func() {
		s.kart = &karten{alle: map[string]time.Time{}, eine: map[string]time.Time{}, gefragt: map[string]time.Time{}}
	})
	return s.kart
}

// Rufen has fn ask wer's phone for the card uid (napi: a karte frame on the person's open streams);
// fn says whether one was open to ask.
func (s *Store) Rufen(fn func(wer, uid string) bool) {
	k := s.k()
	k.mu.Lock()
	defer k.mu.Unlock()
	k.rufer = append(k.rufer, fn)
}

// KartenBeobachten has fn told each card of one contact that came fresh (the pages: KarteLive).
func (s *Store) KartenBeobachten(fn func(wer, uid string)) {
	k := s.k()
	k.mu.Lock()
	defer k.mu.Unlock()
	k.hoerer = append(k.hoerer, fn)
}

// Gespiegelt keeps that wer's mirror got its phone's cards now: all of them (uid ""), or the one of
// uid, which is told (KartenBeobachten).
func (s *Store) Gespiegelt(wer, uid string) {
	k := s.k()
	k.mu.Lock()
	now := s.now()
	if uid == "" {
		k.alle[wer] = now
	} else {
		k.eine[wer+"/"+uid] = now
		delete(k.gefragt, wer+"/"+uid)
	}
	hs := slices.Clone(k.hoerer)
	k.mu.Unlock()
	if uid == "" {
		return
	}
	for _, fn := range hs {
		fn(wer, uid)
	}
}

// KartenStand is how fresh a page about wer's contact uid is.
type KartenStand struct {
	Am      time.Time // the mirror's card came then (zero: not known since Homes started)
	Frisch  bool      // it came within KarteFrisch: nothing to ask
	Gefragt bool      // the phone was asked for it within KarteWarten: the page waits for it
}

// KarteHolen asks wer's phone for the card uid when it is not fresh and was not asked for just now;
// where it stands then.
func (s *Store) KarteHolen(wer, uid string) KartenStand {
	k := s.k()
	key := wer + "/" + uid
	k.mu.Lock()
	now := s.now()
	am := k.alle[wer]
	if e := k.eine[key]; e.After(am) {
		am = e
	}
	st := KartenStand{Am: am, Frisch: !k.eine[key].IsZero() && now.Sub(k.eine[key]) < KarteFrisch}
	g, gefragt := k.gefragt[key]
	switch {
	case st.Frisch:
	case gefragt && now.Sub(g) < KarteWarten:
		st.Gefragt = true
	case gefragt && now.Sub(g) < 4*KarteWarten: // asked, and nothing came: the page says how old it is, and does not ask again yet
	default:
		rs := slices.Clone(k.rufer)
		k.mu.Unlock()
		for _, fn := range rs {
			st.Gefragt = fn(wer, uid) || st.Gefragt
		}
		k.mu.Lock()
		if st.Gefragt {
			k.gefragt[key] = now
		}
	}
	k.mu.Unlock()
	return st
}

// KarteLive is the pages' push id of wer's contact uid while its card comes fresh (Gespiegelt).
func KarteLive(wer, uid string) string {
	h := sha256.Sum256([]byte(wer + "\x00" + uid))
	return "homes.karte." + hex.EncodeToString(h[:8])
}

// NamenModellSeit is when the name model 1:1 went live (homes#433 merged, 2026-12-01 06:15 UTC):
// an answer decided before is an older one (Alt).
var NamenModellSeit = time.Date(2026, 12, 1, 6, 15, 30, 0, time.UTC)

// Alt says whether f is an answer from before the name redesign (owner 2026-12-01): one with a name
// in the old form, or decided before NamenModellSeit. Its names are never sent and never shown as
// current: its page folds it into one line („Ältere Antwort vom …“), the details on a tap.
func (f Frage) Alt() bool {
	if f.Entschieden != nil && f.Entschieden.Before(NamenModellSeit) {
		return true
	}
	return slices.ContainsFunc(f.Aenderungen, func(a Aenderung) bool { return Namensart(a.Art) && AltesFormat(a) })
}

// jetztWert is what a value's conflict says the phone has now; "" none.
func (a Aenderung) jetztWert() string {
	if a.AmHandyWert == nil {
		return ""
	}
	return *a.AmHandyWert
}

// einzeln says whether a's field is one the contact has once (its value the change is made against).
func einzeln(a Aenderung) bool {
	return a.Art == "geburtstag" || a.Art == "firma" || a.Art == "position"
}

// nochmal is a, to be written again against what the phone has now: a single field over its value
// now, a list's value added (the one it replaced is gone already).
func (a Aenderung) nochmal() Aenderung {
	b := Aenderung{Art: a.Art, Nachher: a.Nachher, NachherArt: a.NachherArt, NachherHaupt: a.NachherHaupt, NachherLabel: a.NachherLabel, NachherAdresse: a.NachherAdresse, Stand: Angenommen}
	if einzeln(a) {
		b.Vorher = a.jetztWert()
	}
	return b
}
