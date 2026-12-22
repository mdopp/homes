package napi

import (
	"context"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/laib"
	"github.com/mdopp/homes/internal/protokoll"
)

// skillVorrat keeps Laib's last skill list (owner 2026-12-07: „In der App
// auf Skills klicken dauert fast 10 Sekunden“). A list younger than
// skillFrisch is answered as it is; an older one, up to skillAlt, is
// answered at once and fetched anew behind it; only without one does a
// request wait for Laib. An error is never kept: the next request asks
// again and says it in words.
type skillVorrat struct {
	mu   sync.Mutex
	list []laib.Skill
	at   time.Time
	holt bool // a fetch behind the answer is running
}

var skillFrisch, skillAlt = 30 * time.Second, 10 * time.Minute

// liste is the kept list when there is one young enough, starting a fetch
// behind it when it is no longer fresh; ok false: there is none.
func (v *skillVorrat) liste(hol func(context.Context) ([]laib.Skill, error)) ([]laib.Skill, bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	alter := time.Since(v.at)
	if v.list == nil || alter > skillAlt {
		return nil, false
	}
	if alter > skillFrisch {
		v.nachholen(hol)
	}
	return v.list, true
}

// vorwaermen fetches the list behind whatever asks when there is none or
// it is no longer fresh: the Aufträge screen opens before its Skills tab.
func (v *skillVorrat) vorwaermen(hol func(context.Context) ([]laib.Skill, error)) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.list == nil || time.Since(v.at) > skillFrisch {
		v.nachholen(hol)
	}
}

// nachholen starts one fetch, with mu held.
func (v *skillVorrat) nachholen(hol func(context.Context) ([]laib.Skill, error)) {
	if v.holt {
		return
	}
	v.holt = true
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), skillWait)
		defer cancel()
		list, err := hol(ctx)
		v.mu.Lock()
		defer v.mu.Unlock()
		v.holt = false
		if err != nil {
			protokoll.Printf("homes: skills behind the answer: %v", err)
			return
		}
		v.list, v.at = list, time.Now()
	}()
}

// merken keeps a list a request fetched.
func (v *skillVorrat) merken(list []laib.Skill) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.list, v.at = list, time.Now()
}
