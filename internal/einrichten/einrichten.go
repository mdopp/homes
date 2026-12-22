// Package einrichten is each person's setup tasks (owner 2026-11-04: „die
// Einrichtung gehört zur Funktion, als Aufgabe pro App“): one task per
// module that is on and has its own phone app (modul.Einrichtung), and one
// for the Homes app. A task is done when Homes can tell (the Homes app is
// paired; the phone reports the module's app installed, POST
// /napi/einrichtung/apps; a module's own check, Jellyfin's devices) or
// when the person ticks it by hand. What was found or ticked is kept per
// person in HOMES_DATA/einrichtung.json, so a module switched off and on
// again is still done; a module that is off has no task.
package einrichten

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/modul"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// File is the ticks' file in Homes' data folder.
const File = "einrichtung.json"

// Homes is the Homes app's key among the modules' names; it is no module.
const Homes = "homes"

// How a task was found done (Stand.Wie).
const (
	Gekoppelt = "gekoppelt" // the person paired a Homes app
	Handy     = "app"       // the phone said the module's app is installed
	Gesehen   = "gesehen"   // the module's own service has seen a device or app login of theirs
	Hand      = "hand"      // the person ticked it
)

// Stand is a done task: since when, and how Homes knows.
type Stand struct {
	Am  string `json:"am"` // 2026-11-04
	Wie string `json:"wie"`
}

// Haken are the persons' done tasks, {"anna": {"fotos": {am, wie}}}.
type Haken struct {
	path string
	mu   sync.Mutex // one write at a time; a read needs none (a write replaces the file whole)
}

// Open names the file in dir; it need not be there.
func Open(dir string) *Haken { return &Haken{path: filepath.Join(dir, File)} }

func (h *Haken) read() (map[string]map[string]Stand, error) {
	all := map[string]map[string]Stand{}
	b, err := os.ReadFile(h.path)
	if errors.Is(err, fs.ErrNotExist) {
		return all, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &all)
	}
	return all, err
}

// Von is one person's done tasks by module; none when the file does not read.
func (h *Haken) Von(person string) map[string]Stand {
	if h == nil || person == "" {
		return nil
	}
	all, _ := h.read()
	return all[person]
}

// Setzen keeps a module's task as done for the person; one done already
// keeps its first Stand.
func (h *Haken) Setzen(person, name, wie string, now time.Time) error {
	if h == nil || person == "" {
		return protokoll.Errorf("einrichten: no ticks kept")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	all, err := h.read()
	if err != nil {
		return err
	}
	if _, ok := all[person][name]; ok {
		return nil
	}
	if all[person] == nil {
		all[person] = map[string]Stand{}
	}
	all[person][name] = Stand{Am: now.Format("2006-01-02"), Wie: wie}
	return jsonfile.Save(h.path, all)
}

// Umbenennen rewrites, once at start, each done task kept as found the
// way alt to neu (owner 2026-11-28: a stored name is migrated, never read
// under both): how many it rewrote; none, and no write, when none is left.
func (h *Haken) Umbenennen(alt, neu string) (int, error) {
	if h == nil {
		return 0, nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	all, err := h.read()
	if err != nil {
		return 0, err
	}
	n := 0
	for _, tasks := range all {
		for name, s := range tasks {
			if s.Wie == alt {
				s.Wie = neu
				tasks[name] = s
				n++
			}
		}
	}
	if n == 0 {
		return 0, nil
	}
	return n, jsonfile.Save(h.path, all)
}

// Quellen is what tells a person's tasks.
type Quellen struct {
	Module    *modul.Liste
	Haken     *Haken
	HomesApp  *modul.Einrichtung       // the Homes app's own setup; nil: no task for it
	Gekoppelt func(person string) bool // a Homes app is paired for the person; nil: never
	// Gesehen is a module's own check, where Homes reads its service
	// already (Jellyfin's devices, Audiobookshelf's sessions): true is a
	// device or app login of the person's that service has seen
	Gesehen map[string]func(ctx context.Context, person string) (bool, error)
	Adresse string            // Homes' public address, https://www.<domain>
	Ziele   map[string]string // the app's launcher shortcuts that this box has (Antwort.Ziele)
	// Zeile is a module's row in the app for the person (owner 2026-11-08): the tap's target when not its page, one line of state; nil: plain rows
	Zeile func(person string, m modul.Modul) (ziel, stand string)
	Now   func() time.Time // nil: time.Now
	// Immich is how many of the Immich key owner's questions are open
	// („Dieselbe Person?“, „Ist das …?“) for person: 0 for anyone else; nil none
	Immich func(person string) int
	// Liste is „Deine Aufgaben“ but the modules' setups (homes#362); nil: Fragen alone
	Liste  func(ctx context.Context, person string) []Zeile
	Admins *Admins // who Homes saw among Authelia's admins; nil: none
	// Nach are rows of the app's that follow a module's (the Rezepte after
	// Notizen, owner 2026-11-27): no module, opened like one; nil: none
	Nach func(ctx context.Context, person, modul string) []NapiModul
	// Bereiche is each area's line on the app's start screen for person
	// (homes-android#290): ausloeser, archiv, dokumente, energie, auftraege; nil: none
	Bereiche func(ctx context.Context, person string) map[string]string
}

// Bereich is one area of the app's start screen: its line, and what is
// new in it in this release.
type Bereich struct {
	Stand string `json:"stand,omitempty"`
	Neu   string `json:"neu,omitempty"`
}

// Neu is what is new in this release, by area (an entry's name, or a
// Bereiche key): the app's dot says it once. A small table, changed with a
// release.
var Neu = map[string]string{
	"ausloeser": "Tags benennen und mit Automationen verbinden",
	"rezepte":   "Rezepte an einem Ort",
}

// Zeile is a row of „Deine Aufgaben“ that is no module's setup; Link is
// the whole address, Vorn one before the modules' setups (the page's order).
type Zeile struct {
	Name, Titel, Warum, Icon, Link string
	Vorn                           bool
	Dringend                       bool // something waits for it (a decision, a missing key): NapiAufgabe.Dringend
}

// Admins says who is an admin where there is no Remote-Groups to read: the
// app's requests. Liste is the household's own list, when the box has one;
// without it an admin is who was one on a page within AdminFrist
// (HOMES_DATA/admins-gesehen.json).
type Admins struct {
	Liste func() (admins []string, ok bool) // nil or not ok: nobody knows
	Now   func() time.Time                  // the tests'; nil: time.Now
	path  string
	mu    sync.Mutex
	set   map[string]time.Time
}

// AdminFrist is how long a page visit as an admin counts without a Liste.
const AdminFrist = 14 * 24 * time.Hour

// OpenAdmins reads dir's file, if there is one; nil without a dir.
func OpenAdmins(dir string) *Admins {
	if dir == "" {
		return nil
	}
	a := &Admins{path: filepath.Join(dir, "admins-gesehen.json"), set: map[string]time.Time{}}
	if b, err := os.ReadFile(a.path); err == nil {
		json.Unmarshal(b, &a.set)
	}
	os.Remove(filepath.Join(dir, "admins.json")) // until 2026-12-22: who was an admin once, without a time
	return a
}

func (a *Admins) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

// SahAdmin: person was seen on a page, an admin or not; written when it
// changed, and an admin's visit once a day.
func (q *Quellen) SahAdmin(person string, admin bool) {
	a := q.admins()
	if a == nil || person == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	switch last, was := a.set[person]; {
	case admin && a.now().Sub(last) > 24*time.Hour:
		a.set[person] = a.now().UTC()
	case !admin && was:
		delete(a.set, person)
	default:
		return
	}
	if err := jsonfile.Save(a.path, a.set); err != nil {
		protokoll.Printf("homes: admins: %v", err)
	}
}

// IstAdmin: person is an admin now, as far as Homes can know.
func (q *Quellen) IstAdmin(person string) bool {
	return slices.ContainsFunc(q.AdminListe(), func(a string) bool { return strings.EqualFold(a, person) })
}

// AdminListe are the admins' logins, sorted.
func (q *Quellen) AdminListe() []string {
	a := q.admins()
	if a == nil {
		return nil
	}
	if a.Liste != nil {
		if l, ok := a.Liste(); ok {
			return slices.Sorted(slices.Values(l))
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []string
	for p, t := range a.set {
		if a.now().Sub(t) < AdminFrist {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out
}

func (q *Quellen) admins() *Admins {
	if q == nil {
		return nil
	}
	return q.Admins
}

// ImmichPruefen is the key of the task of the open questions in Immich; it
// is no module.
const ImmichPruefen = "immich-pruefen"

// ImmichPfad is where those questions are answered (pages.DieselbePath).
const ImmichPfad = "/kontakte/dieselbe"

// Aufgabe is one module's setup for one person.
type Aufgabe struct {
	Modul, Titel, Warum string
	Pfad                string // a question's: where it is answered
	Einrichtung         *modul.Einrichtung
	Erledigt            *Stand // nil while open
}

// Fragen are the person's questions to answer, each one task while it is
// open and none once nothing is: today those in Immich, for the key's
// owner only (owner 2026-11-07), the count as it is now. The relation
// questions moved into the person's archive (archiv#27, ADR 0002).
func (q *Quellen) Fragen(person string) (out []Aufgabe) {
	if q == nil || person == "" || !q.Module.An("fotos") {
		return nil
	}
	if n := zahl(q.Immich, person); n > 0 {
		out = append(out, Aufgabe{Modul: ImmichPruefen, Titel: fmt.Sprintf(texte.T(texte.DieselbeAufgabe), texte.Anzahl(n, "Person", "Personen")), Warum: texte.T(texte.DieselbeAufgabeWarum), Pfad: ImmichPfad})
	}
	return out
}

// zahl is f(person), 0 without f.
func zahl(f func(string) int, person string) int {
	if f == nil {
		return 0
	}
	return f(person)
}

// Seite is where a task is done when its module has no page of its own.
func Seite(name string) string { return "/einrichten/" + name }

// Fuer are the person's tasks: the Homes app first, then each module that
// is on and has an app, in catalog order. Nothing is asked of a backend.
func (q *Quellen) Fuer(person string) []Aufgabe {
	if q == nil || person == "" {
		return nil
	}
	done := q.Haken.Von(person)
	var out []Aufgabe
	if e := q.HomesApp; e != nil {
		a := Aufgabe{Modul: Homes, Titel: fmt.Sprintf(texte.T(texte.Aufgabe), texte.T(texte.HomesApp)), Warum: fmt.Sprintf(texte.T(texte.MitApp), e.App), Einrichtung: e}
		if s, ok := done[Homes]; ok {
			a.Erledigt = &s
		} else if q.Gekoppelt != nil && q.Gekoppelt(person) {
			a.Erledigt = &Stand{Wie: Gekoppelt}
		}
		out = append(out, a)
	}
	for _, m := range q.Module.Module() {
		if !m.An() || m.Einrichtung == nil || m.Einrichtung.App == "" {
			continue
		}
		a := Aufgabe{Modul: m.Name, Titel: fmt.Sprintf(texte.T(texte.Aufgabe), m.Titel), Warum: fmt.Sprintf(texte.T(texte.MitApp), m.Einrichtung.App), Einrichtung: m.Einrichtung}
		if s, ok := done[m.Name]; ok {
			a.Erledigt = &s
		}
		out = append(out, a)
	}
	return out
}

// Eine is the person's task for the module of that name.
func (q *Quellen) Eine(person, name string) (Aufgabe, bool) {
	for _, a := range q.Fuer(person) {
		if a.Modul == name {
			return a, true
		}
	}
	return Aufgabe{}, false
}

func (q *Quellen) now() time.Time {
	if q.Now != nil {
		return q.Now()
	}
	return time.Now()
}

// Pruefen asks each open task's own check (within ctx) and keeps what it
// finds; a check that fails leaves its task open.
func (q *Quellen) Pruefen(ctx context.Context, person string) {
	for _, a := range q.Fuer(person) {
		if check := q.Gesehen[a.Modul]; a.Erledigt == nil && check != nil {
			if ok, err := check(ctx, person); err == nil && ok {
				q.Haken.Setzen(person, a.Modul, Gesehen, q.now())
			}
		}
	}
}

// Installiert ticks each open task whose app is among the phone's
// packages; how many it ticked.
func (q *Quellen) Installiert(person string, pakete []string) (int, error) {
	n := 0
	for _, a := range q.Fuer(person) {
		if a.Erledigt == nil && a.Einrichtung.Paket != "" && slices.Contains(pakete, a.Einrichtung.Paket) {
			if err := q.Haken.Setzen(person, a.Modul, Handy, q.now()); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

// Antwort is GET /napi/einrichtung (docs/REFERENCE.md): the person's
// modules as the app shows them, each with its task, how many are open,
// and where the launcher's shortcuts lead on this box.
type Antwort struct {
	Version int               `json:"version"`
	Offen   int               `json:"offen"`
	Module  []NapiModul       `json:"module"`
	Ziele   map[string]string `json:"ziele"`
	// Bereiche: the start screen's areas by key, their line and what is new (homes-android#290)
	Bereiche map[string]Bereich `json:"bereiche"`
}

// NapiModul is one module that is on, for everyone, with an address or an app.
type NapiModul struct {
	Name    string       `json:"name"`
	Titel   string       `json:"titel"`
	Icon    string       `json:"icon"`    // the app's key for its picture (docs/REFERENCE.md); the module's name unless it has its own
	Oeffnen bool         `json:"oeffnen"` // the app lists it under „Öffnen“, in this list's order
	Web     string       `json:"web,omitempty"`
	Ziel    string       `json:"ziel,omitempty"`  // what the tap opens instead of Web: the timeline itself (owner 2026-11-08)
	Stand   string       `json:"stand,omitempty"` // one line under the title: „Zuletzt aufgezeichnet heute 08:40“
	App     *NapiApp     `json:"app,omitempty"`
	NurWeb  bool         `json:"nur_web"`
	Aufgabe *NapiAufgabe `json:"aufgabe,omitempty"`
	Anzahl  int          `json:"anzahl,omitempty"` // how many it holds, where that is cheap to say (the recipes)
	Neu     string       `json:"neu,omitempty"`    // what is new in it in this release (Neu)
}

// NapiApp is a module's own phone app.
type NapiApp struct {
	Name  string `json:"name"`
	Paket string `json:"paket"`
	Store string `json:"store"`
}

// NapiAufgabe is the person's task for a module with an app.
type NapiAufgabe struct {
	Titel      string `json:"titel"`
	Erledigt   bool   `json:"erledigt"`
	Am         string `json:"am,omitempty"`
	Wie        string `json:"wie,omitempty"`
	Einrichten string `json:"einrichten"`      // the setup's page, the whole address
	Warum      string `json:"warum,omitempty"` // one line why (homes#362)
	// Dringend: something waits for it — a decision (Laib's inbox, an
	// access request, a tag's wish) or a key or permission the box lacks;
	// a setup or a question is never urgent (homes-android#290)
	Dringend bool `json:"dringend,omitempty"`
}

// Napi is the person's Antwort: Deine Aufgaben's first rows, the modules,
// its other rows (the app lists the open ones in this order, homes#362).
func (q *Quellen) Napi(ctx context.Context, person string) Antwort {
	out := Antwort{Version: 1, Module: []NapiModul{}, Ziele: map[string]string{}}
	maps.Copy(out.Ziele, q.Ziele)
	tasks := q.Fuer(person)
	zeilen := q.zeilen(ctx, person)
	zeile := func(vorn bool) {
		for _, z := range zeilen { // a row is no module: an entry of its own, only while open
			if z.Vorn == vorn {
				out.Module = append(out.Module, NapiModul{Name: z.Name, Titel: z.Titel, Icon: z.Icon, Web: z.Link, NurWeb: true,
					Aufgabe: &NapiAufgabe{Titel: z.Titel, Einrichten: z.Link, Warum: z.Warum, Dringend: z.Dringend}})
				out.Offen++
			}
		}
	}
	zeile(true)
	for _, m := range q.Module.Module() {
		e := cmp.Or(m.Einrichtung, &modul.Einrichtung{})
		n := NapiModul{Name: m.Name, Titel: m.Titel, Icon: cmp.Or(m.Icon, m.Name), Oeffnen: m.Oeffnen, Web: e.Web, NurWeb: e.App == "", Neu: Neu[m.Name]}
		if len(m.Nav) > 0 { // its page in Homes before its service's own
			n.Web = q.Adresse + m.Nav[0].Pfad
		}
		if !m.An() || m.Admins || (n.Web == "" && n.NurWeb) {
			continue
		}
		if !n.NurWeb {
			n.App = &NapiApp{e.App, e.Paket, e.Store}
		}
		if q.Zeile != nil {
			n.Ziel, n.Stand = q.Zeile(person, m)
		}
		if i := slices.IndexFunc(tasks, func(a Aufgabe) bool { return a.Modul == m.Name }); i >= 0 {
			a := tasks[i]
			n.Aufgabe = &NapiAufgabe{Titel: a.Titel, Erledigt: a.Erledigt != nil, Einrichten: q.Adresse + Seite(m.Name)}
			if a.Erledigt != nil {
				n.Aufgabe.Am, n.Aufgabe.Wie = a.Erledigt.Am, a.Erledigt.Wie
			} else {
				out.Offen++
			}
		}
		out.Module = append(out.Module, n)
		if q.Nach != nil {
			for _, x := range q.Nach(ctx, person, m.Name) {
				x.Neu = cmp.Or(x.Neu, Neu[x.Name])
				out.Module = append(out.Module, x)
			}
		}
	}
	zeile(false)
	out.Bereiche = q.bereiche(ctx, person)
	return out
}

// bereiche are the areas' lines and what is new, by key.
func (q *Quellen) bereiche(ctx context.Context, person string) map[string]Bereich {
	out := map[string]Bereich{}
	for k, neu := range Neu {
		out[k] = Bereich{Neu: neu}
	}
	if q.Bereiche != nil {
		for k, stand := range q.Bereiche(ctx, person) {
			out[k] = Bereich{Stand: stand, Neu: Neu[k]}
		}
	}
	return out
}

// zeilen are Liste's rows, or without it the questions.
func (q *Quellen) zeilen(ctx context.Context, person string) (out []Zeile) {
	if q.Liste != nil {
		return q.Liste(ctx, person)
	}
	for _, a := range q.Fragen(person) {
		out = append(out, Zeile{Name: a.Modul, Titel: a.Titel, Warum: a.Warum, Icon: "fotos", Link: q.Adresse + a.Pfad, Vorn: true})
	}
	return out
}

// Domain is the box's domain in Homes' address: example.org of
// https://homes.example.org; "" without one.
func Domain(publicURL string) string {
	if u, err := url.Parse(publicURL); err == nil {
		_, dom, _ := strings.Cut(u.Hostname(), ".")
		return dom
	}
	return ""
}

// Dienste are the services Laib runs, asked once within wait: the link
// modules are on with theirs; nil when Laib did not answer.
func Dienste(ctx context.Context, l *laib.Client, wait time.Duration) map[string]bool {
	c, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	_, rows, err := l.Status(c)
	if err != nil {
		protokoll.Printf("homes: the services Laib runs, for the link modules: %v", err)
		return nil
	}
	out := map[string]bool{}
	for _, r := range rows {
		out[r.Name] = true
	}
	return out
}

// App is a module's own phone app from Google Play (owner 2026-11-04): the
// address it reaches ("": nothing to set up, nil), the vendor's guide, and
// the steps after „Lade die App“ (texte ids, the catalog's).
func App(name, paket, web, anleitung string, schritte ...string) *modul.Einrichtung {
	if web == "" {
		return nil
	}
	return &modul.Einrichtung{Web: web, App: name, Paket: paket, Store: "https://play.google.com/store/apps/details?id=" + paket, Anleitung: anleitung, Schritte: schritte}
}

// Web is a service's address on the box's domain; "" without one.
func Web(host, domain string) string {
	if domain == "" {
		return ""
	}
	return "https://" + host + "." + domain
}

// Signal is the chat with the house's number; "" without one.
func Signal(number string) string {
	if number == "" {
		return ""
	}
	return "https://signal.me/#p/" + url.PathEscape(number)
}
