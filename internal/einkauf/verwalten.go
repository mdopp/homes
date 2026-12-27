package einkauf

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/notes"
	"github.com/mdopp/homes/internal/papierkorb"
	"github.com/mdopp/homes/internal/protokoll"
)

// Verwalten makes, deletes and brings back lists (haus#119, haus#174): the
// household's, and a person's own that nobody else may touch.
type Verwalten struct {
	Listen *Liste
	Korb   *papierkorb.Korb // what a deleted list held, for 30 days; nil: gone at once
}

// Nein is a refusal in a sentence for the person, with its status.
type Nein struct {
	Code int
	Satz string
}

func (n *Nein) Error() string { return n.Satz }

// Geloescht is a deleted list this person may still take back.
type Geloescht struct {
	papierkorb.Eintrag
	Zeilen int
}

// listeImKorb is a deleted list in the Papierkorb: which, its name, and what it held.
type listeImKorb struct {
	Ref   string       `json:"ref"`
	Name  string       `json:"name"`
	Abzug caldav.Abzug `json:"abzug"`
}

func (d listeImKorb) von(person string) (caldav.ListRef, bool) {
	ref, ok := caldav.ParseListRef(d.Ref)
	return ref, ok && (!ref.Personal() || ref.Person == person)
}

// Neu makes a list; meine: person's own.
func (v Verwalten) Neu(ctx context.Context, person, name string, meine bool) (caldav.ListRef, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" || len([]rune(name)) > 60 {
		return caldav.ListRef{}, &Nein{http.StatusBadRequest, "Wie soll die Liste heißen? Ein Name mit höchstens 60 Zeichen."}
	}
	wer := ""
	if meine {
		wer = person
	}
	ref, err := v.Listen.DAV.MakeList(ctx, wer, notes.Slug(name), name)
	if errors.Is(err, caldav.ErrListExists) {
		return ref, &Nein{http.StatusConflict, "Eine Liste mit diesem Namen gibt es schon."}
	} else if err == nil {
		protokoll.Printf("homes: einkauf: %s made the list %s", person, ref.ID())
	}
	return ref, err
}

// Loeschen deletes the list id with its lines; the id to take it back with, "" without a Papierkorb.
func (v Verwalten) Loeschen(ctx context.Context, person, id string) (string, error) {
	ref, ok := listeImKorb{Ref: id}.von(person)
	if !ok {
		return "", &Nein{http.StatusNotFound, "Diese Liste gibt es nicht (mehr)."}
	} else if ref == caldav.Einkauf {
		return "", &Nein{http.StatusBadRequest, "Die Einkaufsliste des Haushalts bleibt."}
	}
	zurueck := ""
	if v.Korb != nil {
		lists, err := v.Listen.DAV.Lists(ctx, person)
		if err != nil {
			return "", err
		}
		d := listeImKorb{Ref: id, Name: ref.Slug}
		for _, l := range lists {
			if l.Ref == ref {
				d.Name = l.Name
			}
		}
		if d.Abzug, err = v.Listen.DAV.ListAbzug(ctx, ref); err != nil {
			return "", err
		}
		e, err := v.Korb.Rein("liste", d.Name, person, d)
		if err != nil {
			protokoll.Printf("homes: einkauf: papierkorb: %v", err)
			return "", &Nein{http.StatusServiceUnavailable, "Die Liste ließ sich gerade nicht in den Papierkorb legen; sie bleibt. Versuch es gleich noch einmal."}
		}
		zurueck = e.ID
	}
	err := v.Listen.DAV.DeleteList(ctx, ref)
	if err == nil {
		protokoll.Printf("homes: einkauf: %s deleted the list %s", person, id)
	}
	return zurueck, err
}

// Zurueckholen makes the deleted list id again with all its lines; only its person may for a personal one.
func (v Verwalten) Zurueckholen(ctx context.Context, person, id string) (caldav.ListRef, error) {
	weg := &Nein{http.StatusConflict, papierkorb.ErrWeg.Error()}
	if v.Korb == nil {
		return caldav.ListRef{}, weg
	}
	e, err := v.Korb.Holen("liste", id)
	var d listeImKorb
	if err == nil {
		err = json.Unmarshal(e.Daten, &d)
	}
	ref, ok := d.von(person)
	if err != nil || !ok {
		return ref, weg
	}
	if _, err := v.Listen.DAV.MakeList(ctx, ref.Person, strings.TrimPrefix(ref.Slug, "liste-"), d.Name); err != nil && !errors.Is(err, caldav.ErrListExists) {
		protokoll.Printf("homes: einkauf: zurueck %s: %v", d.Ref, err)
		return ref, &Nein{http.StatusConflict, "Die Liste ließ sich gerade nicht zurückholen. Versuch es gleich noch einmal; sie bleibt im Papierkorb."}
	}
	if err := v.Listen.DAV.ListZurueck(ctx, ref, d.Abzug); err != nil {
		protokoll.Printf("homes: einkauf: zurueck %s: %v", d.Ref, err)
		return ref, &Nein{http.StatusConflict, "Die Liste ist wieder da, aber nicht alle Zeilen kamen zurück. Versuch es gleich noch einmal."}
	}
	v.Korb.Raus(e.ID)
	protokoll.Printf("homes: einkauf: %s put the list %s back", person, ref.ID())
	return ref, nil
}

// Geloeschte are the deleted lists person may take back.
func (v Verwalten) Geloeschte(person string) (out []Geloescht) {
	if v.Korb == nil {
		return nil
	}
	for _, e := range v.Korb.Liste("liste") {
		var d listeImKorb
		if json.Unmarshal(e.Daten, &d) != nil {
			continue
		}
		if _, ok := d.von(person); ok {
			e.Name = d.Name
			out = append(out, Geloescht{e, len(d.Abzug.Objekte)})
		}
	}
	return out
}
