package kontaktantwort

import (
	"context"
	"net/url"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/netz"
)

// Spiegeln writes what wer's phone wrote of f (its changes Uebernommen, VomHandy) into Homes'
// mirror of that phone's contacts (/<wer>/handy-kontakte/) itself (field bug 2026-11-30: „Passt“
// seemed to take nothing over, as only the app's contacts backup brings the mirror back, and the
// pages read the mirror). Only onto the card that still has every value the changes were made
// against, all or none: else caldav.ErrAbweichend, the card left to the next backup. Nothing
// written is no error.
func Spiegeln(ctx context.Context, dav *caldav.Client, wer string, f Frage) error {
	g := f
	g.Aenderungen = make([]Aenderung, len(f.Aenderungen))
	var ks []caldav.Korrektur
	for i, a := range f.Aenderungen {
		g.Aenderungen[i], g.Aenderungen[i].Stand = a, Abgelehnt
		switch {
		case a.Stand != Uebernommen:
		case a.Art == "beziehung": // Store.Handy's: the other by name, no kind takes it away
			ks = append(ks, beziehungKorrektur(a))
		default:
			g.Aenderungen[i].Stand = Angenommen
		}
	}
	dk, _ := Korrekturen(g)
	for i := range dk {
		if dk[i].Prop == "TEL" {
			dk[i].Land = haushalt.DefaultCountry
		}
	}
	if ks = append(dk, ks...); dav == nil || f.Buch != Privat || f.UID == "" || len(ks) == 0 {
		return nil
	}
	return dav.CorrectInBook(ctx, "/"+url.PathEscape(wer)+"/"+caldav.HandyBuch+"/", f.UID, ks)
}

// beziehungKorrektur is a relation the phone wrote as the mirror keeps it: RELATED to the other's
// name, its vCard TYPE and German word; none with no kind.
func beziehungKorrektur(a Aenderung) caldav.Korrektur {
	if a.NachherArt == "" {
		return caldav.Korrektur{Prop: "RELATED", Alt: a.Vorher}
	}
	r := netz.Rolle{Art: a.NachherArt}
	if a.NachherArt == "expartner" {
		r = netz.Rolle{Art: "partner", Ex: true}
	}
	return caldav.Korrektur{Prop: "RELATED", Alt: a.Vorher, Neu: a.Nachher, Art: r.Typ(), Label: a.NachherLabel}
}
