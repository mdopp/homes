package napi

import "net/http"

// wartet is GET /napi/wartet (owner 2026-12-11: „Ein Frontend muss immer
// konsistent sein!“): what waits for the device's person, as
// internal/warten counts it for every surface — the number the badge and
// /napi/jetzt say, its parts and exactly its items, each with the address
// that opens it. Another person than an admin gets 0 and no item.
//
//	{"anzahl":2,"satz":"1 Entscheidung in der Inbox · 1 Frage auf dem Auftragsbrett",
//	 "teile":[{"art":"entscheidung","anzahl":1,"text":"1 Entscheidung in der Inbox"},…],
//	 "eintraege":[{"art":"entscheidung","id":"848","titel":"…","warum":"…","link":"https://laib.…/inbox#848"},…],
//	 "stumm":["Das Auftragsbrett hat nicht geantwortet: …"]}
func (c Config) wartet(w http.ResponseWriter, r *http.Request) {
	person := personOf(r, c.Whoami)
	sag(w, c.Wartet.Fuer(r.Context(), person, person != "" && c.Einrichtung.IstAdmin(person)))
}
