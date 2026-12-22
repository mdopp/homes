package main

import (
	"context"
	"time"

	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/protokoll"
	"github.com/mdopp/homes/internal/samba"
	"github.com/mdopp/homes/internal/telefon"
)

// laufwerkAnschliessen gives the app its account on the network drive and
// takes it away with the phone: removed, away for devices.Verfall, or its
// person gone, all through the store's Weg. What samba did not hear then it
// hears within the hour: an account whose phone Homes does not know goes.
// That runs with the module off too.
func laufwerkAnschliessen(ctx context.Context, st *site, d *samba.Dir, every time.Duration) {
	if d == nil {
		return
	}
	st.napi.Samba, st.napi.SambaHost = st.samba, st.sambaHost
	if st.napi.Geraet == nil {
		st.napi.Geraet = func(b string) (telefon.Geraet, bool) {
			g, ok := st.store.Lookup(b)
			return telefon.Geraet{ID: g.ID, Name: g.Name, Person: g.UID}, ok
		}
	}
	forget := func(id string) {
		if err := d.ForgetPhone(id); err != nil {
			protokoll.Printf("homes: netzlaufwerk: the account of phone %s stays for now: %v (again within the hour)", protokoll.Wort(id), err)
		}
	}
	sonst := st.store.Weg
	st.store.Weg = func(g devices.Device) {
		if sonst != nil {
			sonst(g)
		}
		go forget(g.ID)
	}
	go func() {
		for {
			phones, _ := d.Phones() // none: nothing to end
			for id := range phones {
				if !st.store.Gibt(id) {
					forget(id)
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(every):
			}
		}
	}()
}
