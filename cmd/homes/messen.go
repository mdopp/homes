package main

import (
	"os"
	"slices"

	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/messen"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/telefon"
)

// messenAnschliessen is Das Telefon misst für die Werkstatt (homes ADR
// 0006): the queue in HOMES_DATA, the app's /napi/messen with the device
// behind its bearer, and /intern/messen for the Werkstatt with
// HOMES_MESSEN_TOKEN (laib#1359: its own key, no longer through Laib) —
// without the bearer nobody can ask, and nothing is served.
func messenAnschliessen(st *site) {
	tok := os.Getenv("HOMES_MESSEN_TOKEN")
	if tok == "" {
		return
	}
	s, err := messen.Open(st.dataDir)
	if err != nil {
		protokoll.Printf("homes: messungen.json: %v: no measurements from the phones", err)
		return
	}
	s.Domain, st.napi.Messen = st.domain, s
	st.napi.Geraet = func(b string) (telefon.Geraet, bool) {
		d, ok := st.store.Lookup(b)
		return telefon.Geraet{ID: d.ID, Name: d.Name, Person: d.UID}, ok
	}
	st.messen = &messen.Intern{Token: tok, Store: s, Wer: func(name string) (string, string, bool) {
		l := st.store.List()
		if i := slices.IndexFunc(l, func(d devices.Device) bool { return d.ID == name }); i >= 0 {
			return l[i].UID, l[i].ID, true
		}
		return name, "", slices.ContainsFunc(l, func(d devices.Device) bool { return d.UID == name })
	}}
}
