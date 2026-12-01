package napi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
	"github.com/mdopp/homes/internal/namen"
)

// Kontakt prüfen lassen (owner 2026-11-07): the corrections of a person's
// own Handy-Kontakte that they accepted on Homes' review wait here for
// their phone. The app fetches them, writes each into the phone's contact
// whose lookup key is the UID „Kontakte übertragen“ sent, and says which
// it wrote. Only accepted changes are ever served, and only the device's
// person's (Whoami), never the request's.

const saysKeineKorrektur = "Diese Korrektur wartet nicht mehr auf das Handy."

// korrekturBytes is how long the phone's report may be: the contact's card with its picture.
const korrekturBytes = 1 << 20

type korrekturen struct {
	store  *kontaktantwort.Store
	dav    *caldav.Client // the person's mirror of the phone, brought along (kontaktantwort.Spiegeln); nil: left to the backup
	whoami func(string) (string, bool)
}

// korrekturAenderung is one accepted change as the app reads it; nr is its
// place in the answer, the number the app sends back.
type korrekturAenderung struct {
	Nr int `json:"nr"`
	kontaktantwort.Aenderung
}

type korrektur struct {
	ID          string               `json:"id"`
	UID         string               `json:"uid"`
	Name        string               `json:"name"`
	Aenderungen []korrekturAenderung `json:"aenderungen"`
}

func (k *korrekturen) person(w http.ResponseWriter, r *http.Request) (string, bool) {
	w.Header().Set("Cache-Control", "no-store")
	person := personOf(r, k.whoami)
	if !validPerson(person) {
		fehler(w, http.StatusForbidden, saysNoPerson)
		return "", false
	}
	return person, true
}

// GET /napi/kontakte/korrekturen → {korrekturen: [{id, uid, name, aenderungen: [{nr, art, vorher, nachher, …}]}]}; strasse: the street line;
// a name 1:1 (art name) vorher_teile and nachher_teile (namen.Name, Namen-Entwurf 2026-11-30)
func (k *korrekturen) list(w http.ResponseWriter, r *http.Request) {
	person, ok := k.person(w, r)
	if !ok {
		return
	}
	out := []korrektur{}
	for _, f := range k.store.FuersHandy(person) {
		if kr := korrekturVon(f); len(kr.Aenderungen) > 0 {
			out = append(out, kr)
		}
	}
	answer(w, http.StatusOK, map[string]any{"korrekturen": out})
}

// korrekturVon is f's accepted changes as the phone writes them; a name 1:1 (art name,
// vorher_teile → nachher_teile). A name held (Schutz 2026-11-30, kontaktantwort.Frage.Gehalten) does
// not go, nor one in the form before the redesign (Namen-Entwurf 2026-11-30: its owner looks at it again).
func korrekturVon(f kontaktantwort.Frage) korrektur {
	kr := korrektur{ID: f.ID, UID: f.UID, Name: f.Name()}
	for i, a := range f.Aenderungen {
		if f.Gehalten(i) || a.Stand != kontaktantwort.Angenommen {
			continue
		}
		a.Hinweise, a.Stand, a.AmHandyTeile, a.VorherAdresse, a.NachherAdresse = nil, "", nil, a.VorherAdresse.Zeilenweise(true), a.NachherAdresse.Zeilenweise(false)
		kr.Aenderungen = append(kr.Aenderungen, korrekturAenderung{Nr: i, Aenderung: a})
	}
	return kr
}

// POST /napi/kontakte/korrekturen/{id}, {geschrieben: [nr…], namen?: [{nr, name: {praefix, vorname,
// weitere, nachname, suffix, anzeige, phon_*, zeile, version}}], karte?: "BEGIN:VCARD…"}: the phone
// wrote these; every other accepted change of it it could not, a name 1:1 not written: its row as
// the phone has it now (Namen-Entwurf 2026-11-30). karte is the contact as the app's export has it
// after the run: it goes into the mirror as it is.
func (k *korrekturen) done(w http.ResponseWriter, r *http.Request) {
	person, ok := k.person(w, r)
	if !ok {
		return
	}
	var body struct {
		Geschrieben []int `json:"geschrieben"`
		Namen       []struct {
			Nr   int        `json:"nr"`
			Name namen.Name `json:"name"`
		} `json:"namen"`
		Karte string `json:"karte"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, korrekturBytes)).Decode(&body); err != nil {
		fehler(w, http.StatusBadRequest, "Die Antwort des Handys war nicht lesbar. Aktualisiere die Homes-App.")
		return
	}
	zeilen := map[int]namen.Name{}
	for _, n := range body.Namen {
		zeilen[n.Nr] = n.Name
	}
	f, err := k.store.VomHandy(r.PathValue("id"), person, body.Geschrieben, zeilen)
	if errors.Is(err, kontaktantwort.ErrWeg) {
		fehler(w, http.StatusNotFound, saysKeineKorrektur)
		return
	}
	if err != nil {
		log.Printf("homes: korrektur %s: not kept: %v", r.PathValue("id"), err)
		fehler(w, http.StatusInternalServerError, "Die Box konnte sich das nicht merken. Die App versucht es beim nächsten Mal wieder.")
		return
	}
	log.Printf("homes: korrektur %s: the phone wrote %d", f.ID, len(body.Geschrieben))
	if err := kontaktantwort.Spiegeln(r.Context(), k.dav, person, f, body.Karte); err != nil { // field bug 2026-11-30
		log.Printf("homes: korrektur %s: the mirror is left to the next backup: %v", f.ID, err)
	}
	answer(w, http.StatusOK, map[string]bool{"ok": true})
}

func (k *korrekturen) routes(gs gruppen) {
	if k.store == nil {
		return
	}
	gs.add("kontakte", "GET /napi/kontakte/korrekturen", k.list)
	gs.add("kontakte", "POST /napi/kontakte/korrekturen/{id}", k.done)
}
