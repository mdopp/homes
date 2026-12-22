// Package telefon makes each paired phone that reports a device in Home
// Assistant (homes ADR 0004 §7): a registration with HA's mobile_app
// integration under Homes' HA user, the open API HA's own app speaks, named
// after the person and the phone („Michaels Pixel 9“). Through the
// registration's webhook a touched tag is HA's own scan (scan_tag: HA
// records when and by which device) and the charger two sensors of that
// device, „Lädt“ and „Ladeart“, with HA's history. The app's requests do
// not change.
//
// A phone is registered on its first report, not when it is paired: only
// a phone that reports becomes a device, a phone paired before this
// existed registers too, and pairing does not wait for HA. Without a
// registration (HA without mobile_app, HA refusing or silent) the caller
// does as before: the raw tag_scanned. The webhook ids are secrets, kept in
// HOMES_DATA/telefone.json (0600) and never logged; a phone unpaired is its
// registration removed in HA.
package telefon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/app"
	"github.com/mdopp/homes/internal/daheim"
	"github.com/mdopp/homes/internal/ha"
	"github.com/mdopp/homes/internal/jsonfile"
	"github.com/mdopp/homes/internal/protokoll"
)

// Geraet is one paired phone: its id in Homes, its name, its person.
type Geraet struct {
	ID, Name, Person string
}

// Telefone are the registrations.
type Telefone struct {
	HA      *ha.Client
	Dir     string // HOMES_DATA
	Version string // Homes' version, the registration's app_version
	Now     func() time.Time
	// Wer is the person of a Homes device by its id ("" for one no longer
	// paired): whose phone an HA device is (homes ADR 0004 §9)
	Wer func(id string) string

	mu        sync.Mutex
	gesagt    bool              // the fallback said in the log, until a registration works again
	geraete   map[string]string // HA's device id → its registration's device_id, read at gelesen
	gelesen   time.Time
	bisWieder time.Time // after a refusal, HA is not asked again before
}

// Pause is how long Homes waits after HA refused a registration.
const Pause = time.Hour

// eintrag is one registration kept.
type eintrag struct {
	Webhook  string `json:"webhook_id"`
	Name     string `json:"name"`
	Sensoren bool   `json:"sensoren"` // Lädt and Ladeart registered
}

// DeviceID is the phone's device_id in HA: stable per Homes device.
func DeviceID(id string) string { return "homes-" + id }

// Name is the device's name in HA: „Michaels Pixel 9“.
func Name(g Geraet) string {
	p := strings.TrimSpace(g.Person)
	if r, size := utf8.DecodeRuneInString(p); size > 0 {
		p = string(unicode.ToUpper(r)) + p[size:]
	}
	last, _ := utf8.DecodeLastRuneInString(p)
	switch {
	case p == "":
	case strings.ContainsRune("sxzß", unicode.ToLower(last)):
		p += "’"
	default:
		p += "s"
	}
	return strings.TrimSpace(p + " " + strings.TrimSpace(g.Name))
}

func (t *Telefone) now() time.Time {
	if t.Now != nil {
		return t.Now()
	}
	return time.Now()
}

func (t *Telefone) pfad() string { return filepath.Join(t.Dir, "telefone.json") }

// laden reads the registrations; mu is held.
func (t *Telefone) laden() map[string]eintrag {
	m := map[string]eintrag{}
	if b, err := os.ReadFile(t.pfad()); err == nil {
		json.Unmarshal(b, &m)
	}
	return m
}

func (t *Telefone) sichern(m map[string]eintrag) {
	if err := jsonfile.Save(t.pfad(), m); err != nil {
		protokoll.Printf("homes: telefone: %v", err)
	}
}

// Sensors are the charger's, as the webhook registers them.
var sensoren = []map[string]any{
	{"type": "binary_sensor", "unique_id": "laedt", "name": "Lädt", "device_class": "battery_charging", "state": false, "icon": "mdi:battery-charging"},
	{"type": "sensor", "unique_id": "ladeart", "name": "Ladeart", "state": "keine", "icon": "mdi:power-plug-off"},
}

// webhook is g's registration, made now if it has none; false: none (the
// caller does as before).
func (t *Telefone) webhook(ctx context.Context, g Geraet) (string, bool) {
	if t == nil || t.HA == nil || t.Dir == "" || g.ID == "" {
		return "", false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	m := t.laden()
	e, ok := m[g.ID]
	if !ok {
		if t.now().Before(t.bisWieder) {
			return "", false
		}
		w, err := t.registrieren(ctx, g)
		if err != nil {
			t.bisWieder = t.now().Add(Pause)
			if !t.gesagt {
				t.gesagt = true
				protokoll.Printf("homes: telefon: Home Assistant takes no registration (%v): tags as tag_scanned, the charger as homes_laden only, asked again in %v", err, Pause)
			}
			return "", false
		}
		t.gesagt = false
		e = eintrag{Webhook: w, Name: Name(g)}
		protokoll.Printf("homes: telefon: %s registered in Home Assistant as %q", protokoll.Wort(DeviceID(g.ID)), e.Name)
	}
	if !e.Sensoren {
		e.Sensoren = true
		for _, s := range sensoren {
			if err := t.HA.MobileWebhook(ctx, e.Webhook, "register_sensor", s); err != nil {
				protokoll.Printf("homes: telefon: %s: registering %s: %v", protokoll.Wort(DeviceID(g.ID)), protokoll.Wort(fmt.Sprint(s["unique_id"])), err)
				e.Sensoren = false
			}
		}
	}
	m[g.ID] = e
	t.sichern(m)
	return e.Webhook, true
}

// registrieren registers g and checks that HA set its device up: a
// registration HA takes but cannot set up (seen 2026-11-28: os_version)
// has a webhook that answers 200 and does nothing, so a scan through it
// would be lost. Entries of g's name whose setup failed are removed first.
func (t *Telefone) registrieren(ctx context.Context, g Geraet) (string, error) {
	if kaputt, err := t.HA.MobileAppBroken(ctx, Name(g)); err == nil {
		for _, id := range kaputt {
			if err := t.HA.DeleteConfigEntry(ctx, id); err == nil {
				protokoll.Printf("homes: telefon: removed a registration of %q Home Assistant could not set up", Name(g))
			}
		}
	}
	w, err := t.HA.RegisterMobileApp(ctx, ha.Registrierung{DeviceID: DeviceID(g.ID), AppID: app.Paket, AppName: "Homes", AppVersion: t.Version,
		DeviceName: Name(g), Manufacturer: "Homes", Model: "Homes-App", OSName: "Android", OSVersion: "unbekannt"})
	if err != nil {
		return "", err
	}
	geraete, err := t.HA.MobileAppDevices(ctx)
	if err != nil {
		return "", err
	}
	for _, id := range geraete {
		if id == DeviceID(g.ID) {
			return w, nil
		}
	}
	return "", protokoll.Errorf("Home Assistant took the registration but set up no device")
}

// vergessen drops g's registration once HA said it is gone; the next
// report registers it again.
func (t *Telefone) vergessen(id string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	m := t.laden()
	delete(m, id)
	t.sichern(m)
}

// senden is one command through g's webhook; false: not sent.
func (t *Telefone) senden(ctx context.Context, g Geraet, typ string, data any) bool {
	w, ok := t.webhook(ctx, g)
	if !ok {
		return false
	}
	err := t.HA.MobileWebhook(ctx, w, typ, data)
	if errors.Is(err, ha.ErrGone) {
		protokoll.Printf("homes: telefon: %s was removed in Home Assistant: registered again on its next report", protokoll.Wort(DeviceID(g.ID)))
		t.vergessen(g.ID)
		return false
	}
	if err != nil {
		protokoll.Printf("homes: telefon: %s: %s: %v", protokoll.Wort(DeviceID(g.ID)), protokoll.Wort(typ), err)
		return false
	}
	return true
}

// Tag is a touched tag as HA's own scan of g; false: not sent, the caller
// fires the raw tag_scanned (not both: scan_tag fires it in HA).
func (t *Telefone) Tag(ctx context.Context, g Geraet, tag string) bool {
	return t.senden(ctx, g, "scan_tag", map[string]any{"tag_id": tag})
}

// ladeIcon is Ladeart's picture per value.
var ladeIcon = map[string]string{"kabellos": "mdi:battery-charging-wireless", "kabel": "mdi:power-plug", "usb": "mdi:usb", "keine": "mdi:power-plug-off"}

// Laden is a charger report as g's sensors: Lädt, and Ladeart (keine once
// it is off; a charge of no known kind leaves it as it was).
func (t *Telefone) Laden(ctx context.Context, g Geraet, zustand, ladeart string) bool {
	an := zustand == "an"
	states := []map[string]any{{"type": "binary_sensor", "unique_id": "laedt", "state": an, "icon": "mdi:battery-charging"}}
	if !an {
		ladeart = "keine"
	}
	if ladeart != "" {
		states = append(states, map[string]any{"type": "sensor", "unique_id": "ladeart", "state": ladeart, "icon": ladeIcon[ladeart]})
	}
	return t.senden(ctx, g, "update_sensor_states", states)
}

// Entfernen removes the phone id's registration in HA (its config entry,
// with its device and sensors) and forgets its webhook; one HA never had is
// only forgotten.
func (t *Telefone) Entfernen(ctx context.Context, id string) error {
	if t == nil || t.HA == nil || t.Dir == "" {
		return nil
	}
	ctx = daheim.Erlaubt(ctx) // Homes' own registration in HA; nothing is switched
	entries, err := t.HA.MobileAppEntries(ctx)
	if err != nil {
		return err
	}
	if entry, ok := entries[DeviceID(id)]; ok {
		if err := t.HA.DeleteConfigEntry(ctx, entry); err != nil && !errors.Is(err, ha.ErrNotFound) {
			return err
		}
		protokoll.Printf("homes: telefon: %s removed from Home Assistant", protokoll.Wort(DeviceID(id)))
	}
	t.vergessen(id)
	return nil
}

// Pflegen looks every tick at what is kept: a phone no longer paired
// (gibt false: unpaired while Homes was down) is removed in HA, one removed
// in HA is forgotten (HA answers an unknown webhook with an empty 200, so
// a lost registration is seen here) and registered again on its next report.
func (t *Telefone) Pflegen(ctx context.Context, every time.Duration, gibt func(id string) bool) {
	tk := time.NewTicker(every)
	defer tk.Stop()
	for {
		t.pflegen(ctx, gibt)
		select {
		case <-ctx.Done():
			return
		case <-tk.C:
		}
	}
}

func (t *Telefone) pflegen(ctx context.Context, gibt func(id string) bool) {
	t.mu.Lock()
	m := t.laden()
	t.mu.Unlock()
	if len(m) == 0 {
		return
	}
	entries, err := t.HA.MobileAppEntries(ctx)
	if err != nil {
		protokoll.Printf("homes: telefone: the device registry: %v", err)
		return
	}
	for id := range m {
		switch _, inHA := entries[DeviceID(id)]; {
		case !gibt(id):
			if err := t.Entfernen(ctx, id); err != nil {
				protokoll.Printf("homes: telefon: removing %s: %v", protokoll.Wort(DeviceID(id)), err)
			}
		case !inHA:
			protokoll.Printf("homes: telefon: %s is no longer in Home Assistant: registered again on its next report", protokoll.Wort(DeviceID(id)))
			t.vergessen(id)
		}
	}
}

// Person is whose phone the HA device haDevice (a scan's device_id) is:
// one of Homes' registrations, its paired device's person; "" for a device
// Homes does not know. HA's registry is read at most once a minute.
func (t *Telefone) Person(ctx context.Context, haDevice string) string {
	if t == nil || t.HA == nil || t.Wer == nil || haDevice == "" {
		return ""
	}
	t.mu.Lock()
	m, at := t.geraete, t.gelesen
	t.mu.Unlock()
	if m == nil || time.Since(at) > time.Minute {
		var err error
		if m, err = t.HA.MobileAppDevices(ctx); err != nil {
			protokoll.Printf("homes: telefone: the device registry: %v", err)
			return ""
		}
		t.mu.Lock()
		t.geraete, t.gelesen = m, time.Now()
		t.mu.Unlock()
	}
	id, ok := strings.CutPrefix(m[haDevice], "homes-")
	if !ok {
		return ""
	}
	return t.Wer(id)
}
