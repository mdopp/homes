package setup

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/protokoll"
)

// Appliances by Home Connect are connected without the maker's cloud: the
// extension homeconnect_ws (Laib's ERWEITERUNGEN) fetches each appliance's key
// once from the person's account at the maker and then speaks to it at home.
// Setup walks through its steps; the password is typed only at the maker's.
const (
	hausgeraet      = "homeconnect_ws"
	hausgeraetWolke = "home_connect"
)

// zurueck is where the maker sends the browser after the sign-in: an address that is no page (it has no
// entry in any name service; owner 2027-01-02: DNS_PROBE_FINISHED_NXDOMAIN), so the person copies it
// from the address bar. The second is what the maker's own app registers.
var zurueck = []string{"https://app.home-connect.com/auth/prod?", "hcauth://auth/prod?"}

// kopiert is the copied address whole, "" when it is another one.
func kopiert(wert string) string {
	if strings.HasPrefix(wert, "app.home-connect.com/") {
		wert = "https://" + wert
	}
	if slices.ContainsFunc(zurueck, func(z string) bool { return strings.HasPrefix(wert, z) }) && strings.Contains(wert, "code=") {
		return wert
	}
	return ""
}

// anmeldung is the step a person is asked for; the whole runs in Home Assistant.
type anmeldung struct {
	ID    string `json:"id"`
	Link  string `json:"link,omitempty"` // sign in there
	Wahl  []raum `json:"wahl,omitempty"` // which appliance
	Wert  string `json:"wert,omitempty"` // the address to correct
	Titel string `json:"titel"`
	Satz  string `json:"satz"`
}

// anmelden starts it; link is Home Assistant's page where the house has not got the extension.
func (s *Setup) anmelden(ctx context.Context, id string) (satz, link string, err error) {
	s.offeneWeg(ctx)
	if !s.istGemerkt(id) {
		l, err := s.Haus.Gefunden(ctx)
		if err != nil {
			return "", "", err
		}
		s.merkeFund(nil)
		if i := slices.IndexFunc(l, func(f ha.Fund) bool { return f.ID == id && f.Dienst == hausgeraet }); i >= 0 {
			s.merkeFund(&l[i])
		}
	}
	a, err := s.Haus.Einrichten(ctx, hausgeraet)
	var he *ha.Error
	if errors.Is(err, ha.ErrNotFound) || errors.As(err, &he) && he.Status < 500 {
		return saysFragt, haGeraete, nil
	}
	for _, was := range []map[string]any{{"next_step_id": "legacy_oauth_region"}, {"region": "eu"}} {
		if err != nil || a.Art != "menu" && a.Schritt != "legacy_oauth_region" {
			break // signed in a moment ago: it goes on by itself
		}
		if err = s.platz(ctx); err != nil {
			return "", "", err
		}
		a, err = s.Haus.Weiter(ctx, a.ID, was)
	}
	if err != nil {
		return "", "", err
	}
	return s.schritt(a)
}

// weiter answers the open step.
func (s *Setup) weiter(ctx context.Context, wert string) (string, string, error) {
	s.mu.Lock()
	o := s.offen
	s.mu.Unlock()
	wert = strings.TrimSpace(wert)
	if o == nil {
		protokoll.Printf("setup: home connect: an answer, and no sign-in is open")
		return "Die Anmeldung ist nicht mehr offen. Tippe beim Gerät noch einmal auf „Verbinden“.", "", nil
	}
	feld := "host"
	switch {
	case o.Link != "":
		if feld, wert = "legacy_redirect_url", kopiert(wert); wert == "" {
			protokoll.Printf("setup: home connect: another address")
			return "Das ist nicht die richtige Adresse. Kopiere die, bei der „Website nicht erreichbar“ steht; sie enthält „app.home-connect.com“.", "", nil
		}
	case len(o.Wahl) > 0:
		feld = "device"
	}
	if wert == "" {
		return "Es fehlt noch etwas.", "", nil
	}
	if err := s.platz(ctx); err != nil {
		return "", "", err
	}
	a, err := s.Haus.Weiter(ctx, o.ID, map[string]any{feld: wert})
	if err == nil {
		a, err = s.selbstFinden(ctx, a, feld)
	}
	if errors.Is(err, ha.ErrNotFound) {
		s.merkeOffen(nil)
		protokoll.Printf("setup: home connect: the step is gone")
		return "Das hat zu lange gedauert. Tippe beim Gerät noch einmal auf „Verbinden“.", "", nil
	}
	if err != nil {
		return "", "", err
	}
	return s.schritt(a)
}

// selbstFinden answers the question for the appliance's address once, with the one it announces: its
// name alone is known to the router, not to every box's name service (owner 2027-01-02).
func (s *Setup) selbstFinden(ctx context.Context, a ha.Ablauf, zuvor string) (ha.Ablauf, error) {
	f := s.gemerkterFund()
	if a.Schritt != "host" || zuvor == "host" || f == nil {
		return a, nil
	}
	wo := s.Haus.Adresse(ctx, f.Name)
	if wo == "" {
		return a, nil
	}
	return s.Haus.Weiter(ctx, a.ID, map[string]any{"host": wo})
}

// schritt keeps what Home Assistant asks next, or says how it ended.
func (s *Setup) schritt(a ha.Ablauf) (string, string, error) {
	o := &anmeldung{ID: a.ID}
	switch {
	case a.Art == "create_entry":
		s.merkeOffen(nil)
		s.merkeFund(nil)
		protokoll.Printf("setup: home connect: connected")
		return "Verbunden. Gib ihm jetzt noch einen Raum.", "", nil
	case a.Art == "abort":
		s.merkeOffen(nil)
		return gescheitert(a), "", nil
	case a.Schritt == "legacy_oauth_paste":
		o.Link, _ = a.Worte["authorize_url"].(string)
		o.Titel = "Bei Home Connect anmelden"
		o.Satz = "Einmal mit dem Konto, das du auch in der Home-Connect-App nutzt. Homes sieht dein Passwort nicht; danach läuft alles nur im Haus."
	case a.Schritt == "device_select":
		o.Wahl = wahl(a.Felder)
		o.Titel, o.Satz = "Welches Gerät?", "In deinem Konto sind mehrere."
	case a.Schritt == "host":
		o.Wert, _ = a.Worte["host"].(string)
		protokoll.Printf("setup: home connect: signed in, the appliance does not answer")
		o.Titel = "Wo ist das Gerät?"
		o.Satz = "Die Anmeldung hat geklappt, aber das Gerät antwortet nicht. Schalte es ein und versuch es noch einmal, oder gib seine Adresse ein; sie steht in der Fritzbox unter „Heimnetz“."
	}
	if o.ID == "" || !strings.HasPrefix(o.Link, "https://") && len(o.Wahl) == 0 && a.Schritt != "host" {
		s.merkeOffen(nil)
		return saysFragt, haGeraete, nil
	}
	s.merkeOffen(o)
	return "", "", nil
}

func (s *Setup) merkeOffen(o *anmeldung) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.offen = o
}

// offeneWeg ends one that was left.
func (s *Setup) offeneWeg(ctx context.Context) {
	s.mu.Lock()
	o := s.offen
	s.offen = nil
	s.mu.Unlock()
	if o != nil {
		s.Haus.Abbrechen(ctx, o.ID) // over already: nothing to end
	}
}

// wahl reads the choices of a form's one list.
func wahl(felder []any) (out []raum) {
	for _, f := range felder {
		m, _ := f.(map[string]any)
		m, _ = m["selector"].(map[string]any)
		m, _ = m["select"].(map[string]any)
		l, _ := m["options"].([]any)
		for _, x := range l {
			o, _ := x.(map[string]any)
			id, _ := o["value"].(string)
			name, _ := o["label"].(string)
			if id != "" {
				out = append(out, raum{id, cmp.Or(name, id)})
			}
		}
	}
	return out
}
