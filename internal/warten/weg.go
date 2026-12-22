package warten

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/mdopp/homes/internal/jsonfile"
)

// Nie is „Nicht nötig“: put away until the person takes it back.
const Nie = "nie"

// Weg keeps what a person put away of „Wenn du mal Zeit hast“ that is no
// task of Laib's (Laib keeps its own): per person and row until a day
// (JJJJ-MM-TT) or Nie.
type Weg struct {
	path string
	mu   sync.Mutex
}

// OpenWeg names the file in dir; it need not be there.
func OpenWeg(dir string) *Weg { return &Weg{path: filepath.Join(dir, "fuer-dich.json")} }

func (g *Weg) lesen() map[string]map[string]string {
	all := map[string]map[string]string{}
	if b, err := os.ReadFile(g.path); err == nil {
		json.Unmarshal(b, &all)
	}
	return all
}

// Von is what person put away and is away today: the row's name → until when.
func (g *Weg) Von(person string, heute time.Time) map[string]string {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	out := g.lesen()[person]
	for name, bis := range out {
		if bis != Nie && bis <= heute.Format(time.DateOnly) {
			delete(out, name)
		}
	}
	return out
}

// Leg puts name away until bis (a day or Nie); "" takes it back.
func (g *Weg) Leg(person, name, bis string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	all := g.lesen()
	if all[person] == nil {
		all[person] = map[string]string{}
	}
	if all[person][name] = bis; bis == "" {
		delete(all[person], name)
	}
	return jsonfile.Save(g.path, all)
}
