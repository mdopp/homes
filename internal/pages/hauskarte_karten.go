package pages

import (
	"context"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/rundgang"
	"github.com/mdopp/homes/internal/sauger"
)

// The Hauskarte's plans and maps come from the Rundgang (owner 2026-12-21,
// Homes ADR 0008: „so viel wie möglich aus Homes“): it keeps each floor's
// plan as its top view draws it, Robert's maps, which floor each lies on
// and how it is laid on the plan; GET /intern/hauskarte.json says it per
// floor, and each kept picture is fetched through Homes
// (HauskarteKartePfad), the browser never reaching the Rundgang's port.
// Homes asks on each view, at most hauskarteRundgangZeit; without an answer
// in time the floors are listed (hauskarte.go liste).

// HauskarteKartePfad + "<vacuum>/<map's name in hex>" is a map picture the Rundgang keeps.
const HauskarteKartePfad = HauskartePath + "/karte/"

// hauskarteRundgangZeit is how long the page waits for the Rundgang.
var hauskarteRundgangZeit = 4 * time.Second

// hausVomRundgang is the Rundgang's model of the house; none without a Rundgang or when it does not answer in
// time, its error logged.
func hausVomRundgang(ctx context.Context, cfg StartConfig) rundgang.Haus {
	if cfg.Rundgang == nil {
		return rundgang.Haus{}
	}
	ctx, cancel := context.WithTimeout(ctx, hauskarteRundgangZeit)
	defer cancel()
	h, err := cfg.Rundgang.Hauskarte(ctx)
	if err != nil {
		log.Printf("homes: hauskarte: the Rundgang's house: %v", err)
		return rundgang.Haus{}
	}
	return h
}

// saugerVon is the robot whose entity is id; false for one HA does not show.
func (k karteSicht) saugerVon(id string) (sauger.Sauger, bool) {
	for _, v := range k.vs {
		if v.Vacuum.EntityID == id {
			return v, true
		}
	}
	return sauger.Sauger{}, false
}

// saugerName is the robot id's name, its id when HA does not show it.
func (k karteSicht) saugerName(id string) string {
	if v, ok := k.saugerVon(id); ok {
		return v.Name()
	}
	return id
}

// bildVom is where map m's kept picture is served, its address new with each new picture.
func (cfg StartConfig) bildVom(m rundgang.Karte) string {
	return HauskarteKartePfad + m.Sauger + "/" + kartenID(m.Karte) + "?s=" + strconv.FormatInt(m.Stand.Unix(), 10)
}

// kartenID is a map's name in hex, as the Rundgang names its picture.
func kartenID(karte string) string { return hex.EncodeToString([]byte(karte)) }

// hexName is a map's name in hex, as the Rundgang names its picture.
var hexName = regexp.MustCompile(`^[0-9a-f]{1,200}$`)

// HauskarteKarte serves a map picture the Rundgang keeps (GET HauskarteKartePfad + "<vacuum>/<hex>"), as a robot's
// map is served (sauger.KarteSenden: nothing in it runs); 404 for one it does not have or a name that is none, 502
// with its sentence when the Rundgang does not answer.
func HauskarteKarte(cfg StartConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !showOnly(w, r, "Hauskarte") {
			return
		}
		vacuum, id, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, HauskarteKartePfad), "/")
		if cfg.Rundgang == nil || !strings.HasPrefix(vacuum, "vacuum.") || !ha.EntityRE.MatchString(vacuum) || !hexName.MatchString(id) {
			http.NotFound(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*hauskarteRundgangZeit)
		defer cancel()
		b, typ, err := cfg.Rundgang.Bild(ctx, vacuum, id)
		switch {
		case errors.Is(err, rundgang.ErrKeinBild):
			http.NotFound(w, r)
		case err != nil:
			log.Printf("homes: hauskarte: map picture %s/%s from the Rundgang: %v", vacuum, id, err)
			http.Error(w, "Die Karte kommt gerade nicht vom Rundgang.", http.StatusBadGateway)
		case !sauger.KarteSenden(w, b, typ):
			log.Printf("homes: hauskarte: map picture %s/%s from the Rundgang is %q, not a map", vacuum, id, typ)
			http.Error(w, "Die Karte kommt gerade nicht vom Rundgang.", http.StatusBadGateway)
		}
	}
}
