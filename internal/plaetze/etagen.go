package plaetze

// EtagenFile was where each robot's maps were put on the house's floors
// (owner 2026-12-16): {"<vacuum>": {"<map, as its „Aktive Karte“ names
// it>": "<HA's floor id>"}}, set by Homes where it was clear, else by an
// admin; the Rundgang's since 2026-12-21 (ADR 0008).
const EtagenFile = "etagen.json"

// StandFile was what Homes decided itself about each robot's maps (owner
// 2026-12-19): {"<vacuum>": {"<map>": {"etage", "am", "fehlt"}}}; the
// Rundgang's since 2026-12-21.
const StandFile = "kartenstand.json"

// etagenAlle is the whole file; no file is an empty map.
func (s *Store) etagenAlle() (map[string]map[string]string, error) {
	var all map[string]map[string]string
	if err := lies(s.etagen, &all); err != nil {
		return nil, err
	}
	if all == nil {
		all = map[string]map[string]string{}
	}
	return all, nil
}
