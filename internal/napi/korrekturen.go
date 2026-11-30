package napi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/kontaktantwort"
)

// Kontakt prüfen lassen (owner 2026-11-07): the corrections of a person's
// own Handy-Kontakte that they accepted on Homes' review wait here for
// their phone. The app fetches them, writes each into the phone's contact
// whose lookup key is the UID „Kontakte übertragen“ sent, and says which
// it wrote. Only accepted changes are ever served, and only the device's
// person's (Whoami), never the request's.

const saysKeineKorrektur = "Diese Korrektur wartet nicht mehr auf das Handy."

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

// GET /napi/kontakte/korrekturen → {korrekturen: [{id, uid, name, aenderungen: [{nr, art, vorher, nachher, …}]}]}; strasse: the street line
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

// korrekturVon is f's accepted changes as the phone writes them; a name changed field by field
// goes as one whole name (art name, field bug 2026-11-30), numbered as its first part. A name
// held (Schutz 2026-11-30, kontaktantwort.Frage.Gehalten) does not go.
func korrekturVon(f kontaktantwort.Frage) korrektur {
	kr := korrektur{ID: f.ID, UID: f.UID, Name: f.Name()}
	name, teile, _ := f.Namensaenderung(kontaktantwort.Angenommen)
	for i, a := range f.Aenderungen {
		if f.Gehalten(i) {
			continue
		}
		if slices.Contains(teile, i) {
			if i != teile[0] {
				continue
			}
			a = name
		}
		if a.Stand == kontaktantwort.Angenommen {
			a.Hinweise, a.Stand, a.AmHandy, a.VorherAdresse, a.NachherAdresse = nil, "", nil, a.VorherAdresse.Zeilenweise(true), a.NachherAdresse.Zeilenweise(false)
			kr.Aenderungen = append(kr.Aenderungen, korrekturAenderung{Nr: i, Aenderung: a})
		}
	}
	return kr
}

// POST /napi/kontakte/korrekturen/{id}, {geschrieben: [nr…], abweichend?: [{nr, name: {vorname,
// nachname, zusatz, anzeige}}]}: the phone wrote these; every other accepted change of it it could
// not, a whole name it did not write because it had another one: that one (field bug 2026-11-30).
func (k *korrekturen) done(w http.ResponseWriter, r *http.Request) {
	person, ok := k.person(w, r)
	if !ok {
		return
	}
	var body struct {
		Geschrieben []int `json:"geschrieben"`
		Abweichend  []struct {
			Nr   int                       `json:"nr"`
			Name kontaktantwort.GanzerName `json:"name"`
		} `json:"abweichend"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		fehler(w, http.StatusBadRequest, "Die Antwort des Handys war nicht lesbar. Aktualisiere die Homes-App.")
		return
	}
	abweichend := map[int]kontaktantwort.GanzerName{}
	for _, a := range body.Abweichend {
		abweichend[a.Nr] = a.Name
	}
	f, err := k.store.VomHandy(r.PathValue("id"), person, body.Geschrieben, abweichend)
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
	if err := kontaktantwort.Spiegeln(r.Context(), k.dav, person, f); err != nil { // field bug 2026-11-30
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
