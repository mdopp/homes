package pages

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/texte"
)

// Who lives here, and ending somebody's access (owner 2026-12-29:
// „Entfernen sollte dann auch über Homes laufen“), admins only. Homes only
// asks: Laib files one card, and a human approves it there with the second
// factor, so a found phone of an admin locks nobody out.
type (
	mbAntwort struct {
		Leute  []mbPerson `json:"leute"`
		Stumm  string     `json:"stumm,omitempty"` // why nobody is listed
		Inbox  string     `json:"inbox,omitempty"` // Laib's Inbox, where a waiting card is
		Raeume []string   `json:"raeume"`          // what a child can be given (kind.go)
	}
	mbPerson struct {
		Login   string     `json:"login"`
		Name    string     `json:"name"`
		Text    string     `json:"text"` // „Admin“ or „Familie“
		Zeilen  []fdZeile  `json:"zeilen"`
		Beenden *mbBeenden `json:"beenden,omitempty"` // the button, and what it asks first
		Wartet  string     `json:"wartet,omitempty"`  // a card waits already
		Warum   string     `json:"warum,omitempty"`   // why there is no button
		Kind    *kindJSON  `json:"kind,omitempty"`    // Familie or Kind; an admin has none
	}
	mbBeenden struct {
		Wort  string   `json:"wort"`
		Frage string   `json:"frage"`
		Weg   []string `json:"weg"`    // what ends
		Da    []string `json:"bleibt"` // what stays
		Dazu  string   `json:"dazu"`   // the vault, which this does not lock
	}
)

// kontenDerBox are in LLDAP's family or admins and no person: LLDAP's own admin, the Werkstatt's test account.
var kontenDerBox = []string{"admin", "pruefer"}

// MitbewohnerApp answers GET and POST /napi/mitbewohner {"login"} (the end of an access) or {"login","kind":{"kind","raeume"}} (Familie or Kind, kind.go) for the device's person.
func MitbewohnerApp(cfg StartConfig, store *devices.Store) func(w http.ResponseWriter, r *http.Request, person string) {
	return func(w http.ResponseWriter, r *http.Request, person string) {
		sp := texte.Von(r)
		if !cfg.Einrichtung.IstAdmin(person) {
			fdSagen(w, http.StatusForbidden, map[string]string{"fehler": sp.T("mitbewohner.nur-admins")})
			return
		}
		out := mbLesen(r, cfg, store, person)
		if r.Method == http.MethodPost {
			var f struct {
				Login string          `json:"login"`
				Kind  json.RawMessage `json:"kind"` // the choice, not the end
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&f) != nil {
				fdSagen(w, http.StatusBadRequest, map[string]string{"fehler": sp.T("mitbewohner.nein")})
				return
			}
			i := slices.IndexFunc(out.Leute, func(p mbPerson) bool { return p.Login == f.Login })
			switch {
			case i < 0:
				fdSagen(w, http.StatusConflict, map[string]string{"fehler": sp.T("mitbewohner.nein")})
				return
			case len(f.Kind) > 0 && out.Leute[i].Kind == nil:
				fdSagen(w, http.StatusConflict, map[string]string{"fehler": sp.T("kind.admin")})
				return
			case len(f.Kind) > 0:
				if wort, code := kindSetzen(r, cfg, f.Login, f.Kind); code != 0 {
					fdSagen(w, code, map[string]string{"fehler": sp.T(wort)})
					return
				}
				out = mbLesen(r, cfg, store, person)
			case out.Leute[i].Beenden == nil && out.Leute[i].Wartet == "":
				fdSagen(w, http.StatusConflict, map[string]string{"fehler": out.Leute[i].Warum})
				return
			case out.Leute[i].Wartet == "":
				p, err := cfg.Laib.PersonRemove(r.Context(), f.Login)
				if err != nil {
					protokoll.Printf("homes: mitbewohner: %v", err)
					fdSagen(w, http.StatusBadGateway, map[string]string{"fehler": sp.T("mitbewohner.laib-stumm")})
					return
				}
				protokoll.Printf("homes: mitbewohner: an access is to end, Vorschlag #%d", p.Proposal)
				out.Leute[i].Beenden, out.Leute[i].Wartet = nil, sp.T("mitbewohner.wartet")
			}
		}
		fdSagen(w, http.StatusOK, out)
	}
}

func mbLesen(r *http.Request, cfg StartConfig, store *devices.Store, person string) mbAntwort {
	sp, out := texte.Von(r), mbAntwort{Leute: []mbPerson{}, Inbox: cfg.LaibURL, Raeume: kindRaeume(r, cfg)}
	alle, admins, ok := cfg.Samba.Mitglieder()
	if !ok {
		out.Stumm = sp.T("mitbewohner.stumm")
		return out
	}
	alle = slices.DeleteFunc(alle, func(l string) bool { return slices.Contains(kontenDerBox, l) })
	admins = slices.DeleteFunc(admins, func(l string) bool { return slices.Contains(kontenDerBox, l) })
	slices.Sort(alle)
	kann, karten, err := false, []laib.Proposal(nil), error(nil)
	if cfg.Laib != nil {
		if kann, err = cfg.Laib.Takes(r.Context(), "person_remove", "user"); err == nil && kann {
			karten, err = cfg.Laib.Inbox(r.Context())
		}
	}
	if err != nil {
		protokoll.Printf("homes: mitbewohner: %v", err)
	}
	drive, _ := cfg.Samba.Accounts()
	for _, login := range alle {
		p := mbPerson{Login: login, Name: capital(login), Text: sp.T("mitbewohner.familie"), Zeilen: mbZeilen(r, cfg, store, login)}
		if _, da := drive[login]; da {
			p.Zeilen = append(p.Zeilen, fdZeile{Titel: sp.T("mitbewohner.laufwerk"), Text: sp.T("mitbewohner.laufwerk.da")})
		}
		admin := slices.Contains(admins, login)
		if admin {
			p.Text = sp.T("mitbewohner.admin")
		} else if raeume, kind, err := cfg.KinderListe.Wer(login); err == nil && cfg.KinderListe != nil {
			p.Kind = &kindJSON{Kind: kind, Raeume: append([]string{}, raeume...)}
			if kind {
				p.Text = sp.T("mitbewohner.kind")
			}
		}
		switch {
		case strings.EqualFold(login, person):
			p.Warum = sp.T("mitbewohner.selbst")
		case admin && len(admins) < 2:
			p.Warum = sp.T("mitbewohner.letzter")
		case err != nil:
			p.Warum = sp.T("mitbewohner.laib-stumm")
		case !kann:
			p.Warum = sp.T("mitbewohner.laib-alt")
		case slices.ContainsFunc(karten, func(k laib.Proposal) bool {
			return k.Status == "open" && strings.HasPrefix(k.Reason, "Der Zugang von "+login+" wird beendet;")
		}):
			p.Wartet = sp.T("mitbewohner.wartet")
		default:
			p.Beenden = &mbBeenden{Wort: sp.T("mitbewohner.beenden"), Frage: fmt.Sprintf(sp.T("mitbewohner.frage"), p.Name), Dazu: sp.T("mitbewohner.dazu"),
				Weg: []string{sp.T("mitbewohner.weg.handys"), sp.T("mitbewohner.weg.laufwerk"), sp.T("mitbewohner.weg.neu")},
				Da:  []string{sp.T("mitbewohner.da.dateien"), sp.T("mitbewohner.da.fotos"), sp.T("mitbewohner.da.kalender")}}
		}
		out.Leute = append(out.Leute, p)
	}
	return out
}

// mbZeilen are login's phones, the last used first.
func mbZeilen(r *http.Request, cfg StartConfig, store *devices.Store, login string) []fdZeile {
	sp, zeilen := texte.Von(r), []fdZeile{}
	if store == nil {
		return zeilen
	}
	now, loc := cfg.clock()
	handys := slices.DeleteFunc(store.List(), func(d devices.Device) bool { return !strings.EqualFold(d.UID, login) })
	slices.SortStableFunc(handys, func(a, b devices.Device) int { return b.LastSeen.Compare(a.LastSeen) })
	for _, d := range handys {
		z := fdZeile{Titel: cmp.Or(d.Name, sp.T("mitbewohner.handy")), Text: sp.T("mitbewohner.handy.nie")}
		if !d.LastSeen.IsZero() {
			z.Text = fmt.Sprintf(sp.T("mitbewohner.handy.zuletzt"), texte.Tag(d.LastSeen, now, loc))
		}
		zeilen = append(zeilen, z)
	}
	return zeilen
}
