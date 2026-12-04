package laibfake

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

// brett is laib_auftrag's board (laib ADR 0038 §4) as the door answers it:
// the cards in order, each with its thread and its attachments' bytes.
type brett struct {
	karten  []map[string]any
	verlauf map[string][]map[string]any
	bytes   map[string][]byte // "<card>/<attachment>"
	next    int
}

// Auftraege are the calls laib_auftrag got, their arguments, in order.
func (f *Laib) Auftraege() []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]map[string]any(nil), f.auftraege...)
}

// Karte puts a card on the board: its liste fields and its thread.
func (f *Laib) Karte(karte map[string]any, verlauf ...map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b := f.board()
	b.karten = append(b.karten, karte)
	b.verlauf[fmt.Sprint(karte["id"])] = verlauf
}

func (f *Laib) board() *brett {
	if f.brett == nil {
		f.brett = &brett{verlauf: map[string][]map[string]any{}, bytes: map[string][]byte{}, next: 100}
	}
	return f.brett
}

// auftrag answers laib_auftrag's verbs; a refusal is {"fehler":…}, as the door's.
func (f *Laib) auftrag(args map[string]any) (string, bool, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.auftraege = append(f.auftraege, args)
	str := func(k string) string { s, _ := args[k].(string); return s }
	if f.Kaputt {
		return `{"fehler":"Das Auftragsbrett antwortet gerade nicht. Versuch es gleich noch einmal."}`, true, true
	}
	b, now := f.board(), time.Now().UTC().Format(time.RFC3339)
	if str("action") == "liste" {
		return jsonOf(map[string]any{"karten": b.karten}), false, true
	}
	if str("action") == "neu" {
		b.next++
		id := fmt.Sprintf("t_%d", b.next)
		b.karten = append(b.karten, map[string]any{"id": id, "titel": str("titel"), "stand": "bereit", "art": "auftrag", "arbeiter": "qwen", "aktualisiert": now, "kontext": nil, "link": nil})
		b.verlauf[id] = []map[string]any{{"von": "du", "name": "Du", "zeit": now, "text": str("text"), "anhaenge": []any{}, "wahl": nil}}
		return jsonOf(map[string]any{"id": id}), false, true
	}
	var karte map[string]any
	for _, k := range b.karten {
		if k["id"] == str("id") {
			karte = k
		}
	}
	if karte == nil {
		return jsonOf(map[string]any{"fehler": "Den Auftrag " + str("id") + " gibt es nicht. Zieh die Liste neu."}), true, true
	}
	id := str("id")
	sag := func(text string, anhaenge []any) {
		b.verlauf[id] = append(b.verlauf[id], map[string]any{"von": "du", "name": "Du", "zeit": now, "text": text, "anhaenge": anhaenge, "wahl": nil})
		karte["aktualisiert"] = now
		if karte["stand"] == "rueckfrage" {
			karte["stand"] = "laeuft"
		}
	}
	switch str("action") {
	case "zeige":
		out := map[string]any{"verlauf": b.verlauf[id]}
		for k, v := range karte {
			out[k] = v
		}
		return jsonOf(out), false, true
	case "anhang":
		data, ok := b.bytes[id+"/"+str("anhang")]
		if !ok {
			return `{"fehler":"Diesen Anhang gibt es nicht mehr."}`, true, true
		}
		return jsonOf(map[string]any{"name": str("anhang"), "typ": "application/octet-stream", "groesse": len(data), "daten": base64.StdEncoding.EncodeToString(data)}), false, true
	case "schreibe":
		sag(str("text"), []any{})
	case "antworte":
		sag(str("wahl"), []any{})
	case "haenge-an":
		data, err := base64.StdEncoding.DecodeString(str("stdin"))
		if err != nil {
			return `{"fehler":"Der Anhang ließ sich nicht lesen."}`, true, true
		}
		aid := fmt.Sprintf("a%d", len(b.bytes)+1)
		b.bytes[id+"/"+aid] = data
		sag("", []any{map[string]any{"id": aid, "name": str("name"), "typ": str("typ"), "groesse": len(data)}})
		return jsonOf(map[string]any{"id": aid}), false, true
	case "arbeiter":
		karte["arbeiter"] = str("auf")
		message := map[string]string{"qwen": "Qwen 4 belegt die Grafikkarte: Sprache langsamer.", "claude": "Claude: die Aufgabe verlässt das Haus."}[str("auf")]
		return jsonOf(map[string]any{"id": id, "arbeiter": str("auf"), "message": message}), false, true
	default:
		return `{"fehler":"Das kann das Auftragsbrett nicht."}`, true, true
	}
	return jsonOf(map[string]any{"id": id}), false, true
}

func jsonOf(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
