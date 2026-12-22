package familie

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
	"github.com/mdopp/homes/internal/protokoll"
)

// One person across the household's book, her phone and her book
// „Familie“ (ADR 0005 §5): each familie card is linked to that person's
// household card (0–1) and her phone cards (0–n). Abgleichen links what is
// sure and asks the rest; nothing is linked by a name alone.

// The kinds of a question.
const (
	FrageDieselbe = "dieselbe" // „Ist Thomas Roth von deinem Handy derselbe wie Thomas Roth in Familie?“
	FrageIch      = "ich"      // „Bist das du: Anna Roth im Haushaltsbuch?“
)

// The answers to a question.
const (
	Ja      = "ja"
	Nein    = "nein" // zwei Menschen: never asked again
	Spaeter = "spaeter"
)

// Why a card may be a familie card's person, strongest first.
const (
	GleicheMobil = "mobil" // one of its mobile numbers (caldav.Telefon)
	GleicheMail  = "mail"  // one of its e-mail addresses, in any case
	GleicherName = "name"  // its name, word by word in any order (namen.Plain)
)

// Frage is one link Homes does not make without her: Karte (none for
// FrageIch) and the card Kandidat at Key, and why.
type Frage struct {
	ID       string
	Art      string
	Karte    Karte
	Key      string // haushalt/<uid>, handy/<uid>
	Kandidat caldav.Contact
	Gruende  []string
}

// Buch is the book Key is in (Haushalt, Handy).
func (q Frage) Buch() string { b, _, _ := strings.Cut(q.Key, "/"); return b }

// Stand is what Abgleichen found: her cards (with what it linked), the
// questions waiting, and how many links it made.
type Stand struct {
	Karten     []Karte
	Fragen     []Frage
	Verknuepft int
}

// ErrFrageWeg is a question that is not asked any more: answered meanwhile, or its cards gone.
var ErrFrageWeg = protokoll.Errorf("Familie: diese Frage gibt es nicht mehr")

// quellen are the cards a familie card may link to, by key.
type quellen struct {
	keys  []string // in order: the household's, then her phone's
	cards map[string]caldav.Contact
	rel   map[string][]caldav.Prop // a household card's RELATED lines, by its key
}

// lesenAlle reads her familie cards, her phone's cards and the household's.
func (f *Familie) lesenAlle(ctx context.Context, person string) ([]Karte, quellen, error) {
	ks, err := f.Karten(ctx, person)
	if err != nil {
		return nil, quellen{}, err
	}
	q := quellen{cards: map[string]caldav.Contact{}, rel: map[string][]caldav.Prop{}}
	add := func(buch string, cts []caldav.Contact) {
		for _, ct := range cts {
			if ct.UID != "" && !ct.IsFirm() {
				key := buch + "/" + ct.UID
				if _, da := q.cards[key]; !da {
					q.keys = append(q.keys, key)
				}
				q.cards[key] = ct
			}
		}
	}
	haus, _, err := f.Dav.Cards(ctx)
	if err != nil {
		return nil, quellen{}, err
	}
	var cts []caldav.Contact
	for _, cd := range haus {
		cts = append(cts, cd.Contact)
		q.rel[Haushalt+"/"+cd.UID] = verwandtZeilen(cd.Text())
	}
	add(Haushalt, cts)
	handy, err := kontaktantwort.Eigene(ctx, f.Dav, person)
	if err != nil {
		return nil, quellen{}, err
	}
	add(Handy, handy)
	return ks, q, nil
}

// Abgleichen links person's familie cards to her household's and her
// phone's cards where it is sure, writes those links, and lists the
// questions for the rest; email is her address (Remote-Email), to find her
// own household card. Without her book, only „Bist das du?“ is asked.
func (f *Familie) Abgleichen(ctx context.Context, person, email string) (Stand, error) {
	st, _, err := f.abgleichen(ctx, person, email)
	return st, err
}

// abgleichen is Abgleichen, and the cards it read.
func (f *Familie) abgleichen(ctx context.Context, person, email string) (Stand, quellen, error) {
	ks, q, err := f.lesenAlle(ctx, person)
	if err != nil {
		return Stand{}, q, err
	}
	m := f.merk(person)
	var st Stand
	var fragen [][]Frage // per card: what the sure links of all cards leave to ask
	for i := range ks {  // the sure links first, so a card one of them took is no other's question
		k := &ks[i]
		neu := false
		var fs []Frage
		for _, buch := range []string{Haushalt, Handy} {
			auto, offen := f.vergleichen(*k, buch, ks, q, m)
			if auto == "" {
				fs = append(fs, offen...)
				continue
			}
			if buch == Handy { // a phone card that went is replaced by the one found
				k.Handy = slices.DeleteFunc(k.Handy, func(u string) bool { _, da := q.cards[Handy+"/"+u]; return !da })
			}
			k.verlinken(auto)
			neu = true
		}
		fragen = append(fragen, fs)
		if neu {
			w, err := f.Schreiben(ctx, person, *k)
			if err != nil {
				return st, q, err
			}
			*k = w
			st.Verknuepft++
		}
	}
	for i, fs := range fragen { // each with its card as written now
		for j := range fs {
			fs[j].Karte = ks[i]
		}
		st.Fragen = append(st.Fragen, slices.DeleteFunc(fs, func(x Frage) bool { return vergeben(ks, x.Karte.UID, x.Key) })...)
	}
	if !slices.ContainsFunc(ks, func(k Karte) bool { return k.Ich }) {
		st.Fragen = append(st.Fragen, ichFragen(email, ks, q, m)...)
	}
	st.Karten = ks
	st.Fragen = slices.DeleteFunc(st.Fragen, func(x Frage) bool { return m.spaeter(x.ID, f.now()) })
	return st, q, nil
}

// vergleichen is k against the cards of buch: the key to link it to
// without asking, or the questions. A household link stays while its card
// is there; a phone card that went is found again by its name and a
// number or an address it shared (its UID changed).
func (f *Familie) vergleichen(k Karte, buch string, ks []Karte, q quellen, m merk) (auto string, fragen []Frage) {
	if buch == Haushalt && k.Haushalt != "" {
		if _, da := q.cards[Haushalt+"/"+k.Haushalt]; da {
			return "", nil
		}
	}
	var fehlt bool
	for _, u := range k.Handy {
		_, da := q.cards[Handy+"/"+u]
		fehlt = fehlt || !da
	}
	if buch == Handy && len(k.Handy) > 0 && !fehlt {
		return "", nil // her phone may hold a second card: asked only while none is linked
	}
	type kand struct {
		key     string
		gruende []string
	}
	var ks2 []kand
	for _, key := range q.keys {
		if !strings.HasPrefix(key, buch+"/") || k.verlinkt(key) || m.nein(k.UID, key) || vergeben(ks, k.UID, key) {
			continue
		}
		if gs := gruende(f.Land, k, q, q.cards[key]); len(gs) > 0 {
			ks2 = append(ks2, kand{key, gs})
		}
	}
	sicher := slices.DeleteFunc(slices.Clone(ks2), func(c kand) bool {
		return !(slices.Contains(c.gruende, GleicheMobil) || slices.Contains(c.gruende, GleicheMail)) || !passend(k.Name, q.cards[c.key].Name)
	})
	stark := slices.DeleteFunc(slices.Clone(ks2), func(c kand) bool {
		return !slices.Contains(c.gruende, GleicheMobil) && !slices.Contains(c.gruende, GleicheMail)
	})
	if len(sicher) == 1 && len(stark) == 1 && (buch == Haushalt || fehlt || len(k.Handy) == 0) {
		return sicher[0].key, nil
	}
	for _, c := range ks2 {
		fragen = append(fragen, Frage{ID: frageID(FrageDieselbe, k.UID, c.key), Art: FrageDieselbe, Karte: k, Key: c.key, Kandidat: q.cards[c.key], Gruende: c.gruende})
	}
	return "", fragen
}

// vergeben: key is linked to another of her familie cards than uid.
func vergeben(ks []Karte, uid, key string) bool {
	return slices.ContainsFunc(ks, func(k Karte) bool { return k.UID != uid && k.verlinkt(key) })
}

// gruende are why ct may be k's person: a mobile number or an e-mail
// address of k or of a card linked to it, the same name.
func gruende(land string, k Karte, q quellen, ct caldav.Contact) []string {
	tels, mails, names := map[string]bool{}, map[string]bool{}, []string{k.Name}
	addTel := func(t, art string) {
		if n := caldav.Telefon(t, land); mobil(n, art) {
			tels[n] = true
		}
	}
	for _, t := range k.Tel {
		addTel(t, "")
	}
	for _, m := range k.Mail {
		mails[strings.ToLower(strings.TrimSpace(m))] = true
	}
	for _, key := range k.Links() {
		if l, da := q.cards[key]; da {
			for i, t := range l.Phones {
				addTel(t, at(l.PhoneKinds, i))
			}
			for _, m := range l.Emails {
				mails[strings.ToLower(strings.TrimSpace(m))] = true
			}
			names = append(names, l.Name)
		}
	}
	var gs []string
	if slices.ContainsFunc(ct.Phones, func(t string) bool { return tels[caldav.Telefon(t, land)] }) {
		gs = append(gs, GleicheMobil)
	}
	if slices.ContainsFunc(ct.Emails, func(m string) bool { return m != "" && mails[strings.ToLower(strings.TrimSpace(m))] }) {
		gs = append(gs, GleicheMail)
	}
	if slices.ContainsFunc(names, func(n string) bool { return schluessel(n) != "" && schluessel(n) == schluessel(ct.Name) }) {
		gs = append(gs, GleicherName)
	}
	return gs
}

// mobil: the number n (caldav.Telefon) is a mobile one, by its kind or by
// a German mobile prefix; a landline the family shares links nobody.
func mobil(n, art string) bool {
	return len(n) >= 6 && (art == "mobil" || len(n) >= 12 && (strings.HasPrefix(n, "4915") || strings.HasPrefix(n, "4916") || strings.HasPrefix(n, "4917")))
}

func at(s []string, i int) string {
	if i < len(s) {
		return s[i]
	}
	return ""
}

// woerter are a name's words as namen.Plain has them.
func woerter(name string) []string {
	var ws []string
	for _, w := range strings.Fields(name) {
		if p := namen.Plain(w); p != "" {
			ws = append(ws, p)
		}
	}
	return ws
}

// schluessel is a name compared word by word in any order: „Roth Thomas“ is „Thomas Roth“.
func schluessel(name string) string {
	ws := woerter(name)
	slices.Sort(ws)
	return strings.Join(ws, " ")
}

// passend: two names may be one person's: the same family name (the last
// word), or the one's given name (the first word) among the other's words.
func passend(a, b string) bool {
	wa, wb := woerter(a), woerter(b)
	if len(wa) == 0 || len(wb) == 0 {
		return false
	}
	return wa[len(wa)-1] == wb[len(wb)-1] || slices.Contains(wb, wa[0]) || slices.Contains(wa, wb[0])
}

// ichFragen asks „Bist das du?“ for the household card with her e-mail address.
func ichFragen(email string, ks []Karte, q quellen, m merk) []Frage {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return nil
	}
	var out []Frage
	for _, key := range q.keys {
		ct := q.cards[key]
		if !strings.HasPrefix(key, Haushalt+"/") || m.nein(FrageIch, key) ||
			!slices.ContainsFunc(ct.Emails, func(e string) bool { return strings.ToLower(strings.TrimSpace(e)) == email }) {
			continue
		}
		k, _ := karteVon(ks, key)
		out = append(out, Frage{ID: frageID(FrageIch, "", key), Art: FrageIch, Karte: k, Key: key, Kandidat: ct, Gruende: []string{GleicheMail}})
	}
	return out
}

// karteVon is her familie card linked to key; ok false for none.
func karteVon(ks []Karte, key string) (Karte, bool) {
	i := slices.IndexFunc(ks, func(k Karte) bool { return k.verlinkt(key) || k.Key() == key })
	if i < 0 {
		return Karte{}, false
	}
	return ks[i], true
}

// frageID names a question for as long as its cards are the same.
func frageID(art, uid, key string) string {
	h := sha256.Sum256([]byte(art + "\x00" + uid + "\x00" + key))
	return hex.EncodeToString(h[:9])
}

// Antworten answers person's question id: Ja links (for FrageIch: her own
// card, made from that household card when none of hers is linked to it),
// Nein keeps the pair as two people, Spaeter asks again in a week. The
// question is looked up again, so one answered meanwhile is ErrFrageWeg.
func (f *Familie) Antworten(ctx context.Context, person, email, id, antwort string) (Frage, error) {
	if antwort != Ja && antwort != Nein && antwort != Spaeter {
		return Frage{}, ErrFrageWeg
	}
	st, err := f.Abgleichen(ctx, person, email)
	if err != nil {
		return Frage{}, err
	}
	i := slices.IndexFunc(st.Fragen, func(x Frage) bool { return x.ID == id })
	if i < 0 {
		return Frage{}, ErrFrageWeg
	}
	q := st.Fragen[i]
	switch antwort {
	case Nein:
		return q, f.merken(person, func(m *merk) { m.Nein = append(m.Nein, [2]string{cmp.Or(q.Karte.UID, FrageIch), q.Key}) })
	case Spaeter:
		return q, f.merken(person, func(m *merk) { m.spaeterSetzen(q.ID, f.now()) })
	}
	k := q.Karte
	if q.Art == FrageIch {
		if k.UID == "" {
			k = neueKarte(q.Kandidat, q.Key)
		}
		k.Ich = true
	} else {
		k.verlinken(q.Key)
	}
	_, err = f.Schreiben(ctx, person, k)
	return q, err
}
