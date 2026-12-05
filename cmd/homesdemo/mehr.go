package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/cards"
	"github.com/mdopp/homes/internal/devices"
	"github.com/mdopp/homes/internal/einrichten"
	"github.com/mdopp/homes/internal/familie"
	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/haushalt"
	"github.com/mdopp/homes/internal/immich"
	"github.com/mdopp/homes/internal/immich/immichfake"
	"github.com/mdopp/homes/internal/messen"
	"github.com/mdopp/homes/internal/napi"
	"github.com/mdopp/homes/internal/netz"
	"github.com/mdopp/homes/internal/pages"
	"github.com/mdopp/homes/internal/samba"
	"github.com/mdopp/homes/internal/teilen"
	"github.com/mdopp/homes/internal/telefon"
)

// mehrSeiten mounts the Mehr pages the demo had left out (the Mehr audit,
// owner 2026-11-04): Meine Daten, Netzlaufwerk, Box with its pages and
// Adresse, so the browser tests and the pictures cover them. cfg has the
// demo's Laib (laibFake answers Box's verbs from auditLaib) and Reitti.
// Anna has backups, a password and contacts; Ben, Clara none (the cookie
// wer=ben shows another person, in the family only).
func mehrSeiten(mux *http.ServeMux, cfg pages.StartConfig, dav *davfake.Server, dir string, phones *devices.Store, archivJetzt func()) {
	sambaDir := filepath.Join(dir, "samba")
	os.MkdirAll(sambaDir, 0o755)
	setSamba := func(gesetzt bool) { // /demo/samba?gesetzt=1: Anna's password is set
		at := "0"
		if gesetzt {
			at = strconv.FormatInt(time.Now().Add(-9*24*time.Hour).Unix(), 10)
		}
		os.WriteFile(filepath.Join(sambaDir, "status"), []byte("anna "+at+"\nben 0\nclara "+strconv.FormatInt(time.Now().Add(-40*24*time.Hour).Unix(), 10)+"\n"), 0o644)
	}
	setSamba(true)
	mux.HandleFunc("/demo/samba", func(w http.ResponseWriter, r *http.Request) { setSamba(r.URL.Query().Get("gesetzt") == "1") })

	archiv, ledger := filepath.Join(dir, "archiv-eingang"), filepath.Join(dir, "sicherung", "anna")
	os.MkdirAll(filepath.Join(archiv, "anna", "letzte", "signal"), 0o755)
	os.WriteFile(filepath.Join(archiv, "anna", "letzte", "signal", "signal-2026-11-04-03-00-00.backup"), make([]byte, 3<<20), 0o644)
	os.MkdirAll(ledger, 0o755)
	line := func(pfad string, groesse int64, vor time.Duration) string {
		return fmt.Sprintf(`{"pfad":%q,"groesse":%d,"zeit":%q}`+"\n", pfad, groesse, time.Now().Add(-vor).UTC().Format(time.RFC3339))
	}
	var signal, whatsapp string
	for i := range 40 {
		signal += line(fmt.Sprintf("signal-%02d.backup", i), 80<<20, time.Duration(i)*24*time.Hour+9*time.Hour)
	}
	whatsapp = line("Databases/msgstore.db.crypt15", 2<<30, 10*time.Hour) + line("Media/WhatsApp Images/IMG-1.jpg", 3<<20, 10*time.Hour)
	os.WriteFile(filepath.Join(ledger, "signal.jsonl"), []byte(signal), 0o600)
	os.WriteFile(filepath.Join(ledger, "whatsapp.jsonl"), []byte(whatsapp), 0o600)
	os.WriteFile(filepath.Join(ledger, "sms.jsonl"), []byte(line("sms-2026.xml.age", 120000, 3*time.Hour)), 0o600)
	dav.AddAddressBook("/anna/handy-kontakte/", "Handy-Kontakte")
	for i, n := range []string{"Oma Hilde\r\nN:Hilde;Oma;;;\r\nBDAY:1941-03-08", "Opa Karl\r\nN:Karl;Opa;;;", "Kita Sonnenschein"} { // a person's name in its parts, as a phone writes it
		dav.Put("/anna/handy-kontakte/k"+strconv.Itoa(i)+".vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:k"+strconv.Itoa(i)+"\r\nFN:"+n+"\r\nEND:VCARD\r\n")
	}
	// a name that carries where one knows the person from: Namen aufräumen (owner 2026-11-29, 2026-11-30)
	dav.Put("/anna/handy-kontakte/a0.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:a0\r\nFN:Alex (Griche Haren)\r\nCATEGORIES:Renegades,Lasertag\r\nEND:VCARD\r\n")
	// the owner's two rows of 2026-11-30: a remark after the name (a note), a Zusatz that is a group already beside the phone's own;
	// with a0, groups that overlap: Gruppen, its list and a merge (owner 2026-11-30)
	dav.Put("/anna/handy-kontakte/a1.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:a1\r\nFN:Alexander Block, Lasertag OS aber wann?\r\nN:Block\\, Lasertag OS aber wann?;Alexander;;;\r\nCATEGORIES:Lasertag,TFC OS Renegades\r\nEND:VCARD\r\n")
	dav.Put("/anna/handy-kontakte/a2.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:a2\r\nFN:Alexander Ginten, Renegades\r\nN:Ginten\\, Renegades;Alexander;;;\r\n"+
		"CATEGORIES:Renegades,TFC OS Renegades ORGAGRUPPE,TFC OS Renegades,My Contacts\r\nEND:VCARD\r\n")
	for i, k := range demoKontaktbilder { // with a picture: „Ist das …?“
		dav.Put("/anna/handy-kontakte/b"+strconv.Itoa(i)+".vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:b"+strconv.Itoa(i)+"\r\nFN:"+k.name+
			"\r\nPHOTO;ENCODING=b;TYPE=JPEG:"+base64.StdEncoding.EncodeToString(demoGesicht(k.farbe))+"\r\nEND:VCARD\r\n")
	}

	cfg.Samba, cfg.SambaHost = &samba.Dir{Path: sambaDir}, "box.local"
	cfg.Sicherung, cfg.Contacts, cfg.LaibURL = napi.NewSicherung(archiv, dir), cfg.Calendar, "https://laib.example"
	if *radicale != "" { // the names' full path (Namen-Entwurf, owner 2026-11-30): the contacts in a real Radicale, the rest fakes
		cfg.Contacts = &caldav.Client{URL: *radicale, User: "homes", Password: "demo", Loc: time.Local}
	}
	mux.HandleFunc(pages.DatenPath, pages.Nachrichten(cfg))
	meine := pages.MeineDaten(cfg)
	mux.HandleFunc(pages.MeineDatenPath, func(w http.ResponseWriter, r *http.Request) { archivJetzt(); meine(w, r) }) // every source with its last arrival (homes#342)
	// the household's address book, nine cards as on the box (owner 2026-11-05): the list and each contact's page
	dav.AddAddressBook("/homes/haushalt-kontakte/", "Haushalt")
	for i, k := range [][3]string{{"Anna Beispiel", "+49 151 23456789", "anna@example.org"}, {"Ben Beispiel", "+49 160 9876543", ""},
		{"Clara Beispiel", "", "clara@example.org"}, {"Ärztehaus am Markt", "0711 123450", "praxis@example.org"},
		{"Bäckerei Müller", "0711 556677", ""}, {"Kita Sonnenschein", "0711 909090", "kita@example.org"},
		{"Oma Hilde", "0711 445566", ""}, {"Zahnarzt Dr. Berg", "0711 778899", ""}, {"Hausverwaltung Schmidt", "", "info@hv-schmidt.example"}} {
		card := "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:h" + strconv.Itoa(i) + "\r\nFN:" + k[0] + "\r\n"
		if k[1] != "" {
			card += "TEL;TYPE=CELL:" + k[1] + "\r\n"
		}
		if k[2] != "" {
			card += "EMAIL:" + k[2] + "\r\n"
		}
		if i == 0 { // a contact's relations (owner 2026-11-09): one as an iPhone writes it
			card += "item1.X-ABRELATEDNAMES:Ben Beispiel\r\nitem1.X-ABLabel:_$!<Partner>!$_\r\n"
		}
		if n := strings.Fields(k[0]); i == 0 || i == 2 || i == 6 { // a person's name in its parts, as a phone writes it (Namen-Entwurf 2026-11-30)
			card += "N:" + n[1] + ";" + n[0] + ";;;\r\n"
		}
		if i == 1 { // Kontakt prüfen lassen (owner 2026-11-08): an address with its number first, as the owner found one
			card += "N:Beispiel;Ben;;;\r\nEMAIL;TYPE=HOME:ben@example.org\r\nADR;TYPE=HOME:;;7 Gartenstraße;Stuttgart;;70173;Deutschland\r\n"
		}
		if i <= 2 { // Beziehungen klären (owner 2026-11-09): one address and the birthdays, so Clara is suggested as Anna's and Ben's Kind
			card += "BDAY:" + []string{"1984-04-12", "1982-09-30", "2014-02-03"}[i] + "\r\n"
			if i != 1 {
				card += "ADR;TYPE=HOME:;;7 Gartenstraße;Stuttgart;;70173;Deutschland\r\n"
			}
		}
		if i == 8 { // Kontaktfelder als Liste (owner 2026-11-30): five addresses, a long one the main one, each to be seen whole
			card += "EMAIL;TYPE=WORK:verwaltung@hv-schmidt.example\r\nEMAIL;TYPE=WORK,PREF:buchhaltung.nebenkosten@hausverwaltung-schmidt-stuttgart.example\r\n" +
				"EMAIL;TYPE=WORK:notdienst@hv-schmidt.example\r\nEMAIL;TYPE=HOME:m.schmidt@familie-schmidt.example\r\n"
		}
		if i <= 1 || i == 6 { // Gruppen (owner 2026-11-10): the household's own groups, a person in several
			card += "CATEGORIES:" + []string{"Stammtisch,Kickermannschaft Renegades", "Stammtisch", "", "", "", "", "Chor"}[i] + "\r\n"
		}
		dav.Put("/homes/haushalt-kontakte/h"+strconv.Itoa(i)+".vcf", card+"END:VCARD\r\n")
	}
	cfg.Gesichter = demoGesichter(dir, cfg.Contacts) // Anna's key: Meine Kontakte, each a person in Immich (owner 2026-11-06)
	cfg.Netz = &netz.Netz{G: cfg.Gesichter}          // a contact's relations, from the phone books (owner 2026-11-09)
	cfg.Netz.Rechnen(context.Background())
	cfg.Familie = &familie.Familie{Dav: cfg.Contacts, Dir: dir, Handy: cfg.Antworten} // Familie and Wer ist wer? (ADR 0005 §2, §5)
	demoFamilie(cfg.Familie)
	mux.HandleFunc(pages.WerIstWerPath, pages.WerIstWer(cfg))
	mux.HandleFunc(pages.FamiliePath, pages.Familie(cfg))
	mux.HandleFunc(pages.FamiliePersonPath, pages.FamiliePerson(cfg))
	// Kontakt prüfen lassen (owner 2026-11-07): the review pages here, the page without a login on a listener of its own, as on the box
	cfg.DNS, cfg.KontaktURL = demoDNS{}, "http://"+*kontaktAddr // the store is main's, shared with Deine Aufgaben
	mux.HandleFunc(pages.PruefenPath, pages.Pruefen(cfg))
	mux.HandleFunc(pages.KontaktEinladenPath, pages.KontaktEinladen(cfg))
	mux.HandleFunc(pages.AntwortenPath, pages.Antworten(cfg))
	mux.HandleFunc(pages.AntwortenPath+"/", pages.Antworten(cfg))
	// Kontakt austauschen (owner 2026-11-28): the app's /napi/teilen with the bearer "demo" as anna (an admin here), its page /t/<token> on the same listener
	cfg.Teilen = &teilen.Store{}
	admins := &einrichten.Quellen{Admins: einrichten.OpenAdmins(dir)}
	admins.SahAdmin("anna", true)
	messungen := demoMessen(mux, dir)
	api := napi.Handler(napi.Config{Validate: func(_ context.Context, b string) bool { return b == "demo" }, Whoami: func(string) (string, bool) { return "anna", true },
		Messen: messungen, Geraet: func(string) (telefon.Geraet, bool) {
			return telefon.Geraet{ID: "demo", Name: "Demo-Telefon", Person: "anna"}, true
		},
		Teilen: cfg.Teilen, Antworten: cfg.Antworten, KontaktURL: cfg.KontaktURL, Einrichtung: admins, Haushalt: haushalt.Config{Contacts: cfg.Contacts, PhoneCountry: "49"}})
	mux.Handle("/napi/teilen", api)
	mux.Handle("/napi/teilen/", api)
	mux.Handle("/napi/kontakte/korrekturen", api)  // what „In meine Kontakte“ left for the phone (owner 2026-11-28)
	mux.Handle("/napi/kontakte/korrekturen/", api) // and the phone saying what it wrote: e2e plays the phone (Gruppen, owner 2026-11-30)
	mux.Handle("/napi/kontakte", api)              // the phone's contacts into its mirror, and asking one of them (the names' full path, e2e/namen)
	mux.Handle("/napi/kontakte/fragen", api)       // Kontakte fragen
	mux.Handle("/napi/kontakte/karte", api)        // a contact's card fresh from the phone, asked by the stream's karte frame (owner 2026-12-01)
	mux.Handle("/napi/portal/events", api)         // the stream: korrektur and karte frames for the phone (e2e/namen: „Seite frisch“)
	mux.Handle("/napi/messen", api)                // Das Telefon misst (ADR 0006): what waits for the phone, its answer and result
	mux.Handle("/napi/messen/", api)
	go func() { log.Print(http.ListenAndServe(*kontaktAddr, pages.KontaktServer(cfg))) }()
	mux.HandleFunc(pages.KontaktePath, pages.Kontakte(cfg))
	mux.HandleFunc(pages.MeineKontaktePath, pages.MeineKontakte(cfg))
	mux.HandleFunc(pages.MeineKontaktePath+"/", pages.MeineKontakte(cfg))
	mux.HandleFunc(pages.DieselbePath, pages.Dieselbe(cfg))
	mux.HandleFunc(pages.KontakteGruppenPath, pages.KontakteGruppen(cfg))
	mux.HandleFunc(cards.ContactPages, pages.Kontakt(cfg))
	mux.HandleFunc("/netzlaufwerk", pages.Netzlaufwerk(cfg))
	boxCfg := pages.BoxConfig{Laib: cfg.Laib, LaibURL: cfg.LaibURL, Family: cfg, Devices: phones, Messen: messungen}
	mux.HandleFunc("/box", pages.BoxPage(boxCfg))
	mux.HandleFunc("/box/", pages.BoxPage(boxCfg))
	mux.HandleFunc("/box/einladen", pages.Einladen(boxCfg))
	mux.HandleFunc(pages.AufgabenPath, pages.Aufgaben(boxCfg))
	mux.HandleFunc("/adresse", pages.Adresse(cfg))
}

// kontaktAddr is where the demo serves the contacts' page.
var kontaktAddr = flag.String("kontakt", "127.0.0.1:8652", "where the contacts' page listens")

// radicale is a real Radicale for the contacts (e2e/namen, the names' full path); "": the fake's.
var radicale = flag.String("radicale", "", "a real Radicale's address for the contacts (the names' full path); empty: the fake")

// demoDNS says every domain takes mail but nowhere.example.
type demoDNS struct{}

func (demoDNS) LookupMX(_ context.Context, name string) ([]*net.MX, error) {
	if name == "nowhere.example" {
		return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
	}
	return []*net.MX{{Host: "mx." + name + "."}}, nil
}

func (demoDNS) LookupHost(_ context.Context, name string) ([]string, error) {
	return nil, &net.DNSError{Err: "no such host", Name: name, IsNotFound: true}
}

// boxAntwort is the demo Laib's answer to one of Box's verbs; laib_status for one
// service (Musik's beets) is the wish fake's.
func boxAntwort(name string, args map[string]any) (string, bool) {
	if _, one := args["service"]; one {
		return "", false
	}
	text, ok := auditLaib[name]
	return text, ok
}

// auditLaib is what the demo's Laib answers for Box: a box with one red and
// two yellow services, a card waiting, last night's report, one skill, one
// person invited, the household's address.
var auditLaib = map[string]string{
	"laib_status": `{"ready":{"state":"bereit","services":23,"green":20,"yellow":2,"red":1,"operator":"läuft","drift":0,"aufgaben":0,` +
		`"lastBackup":{"at":"2026-11-06T03:12:00Z","repos":2,"ok":true},"lastChange":{"summary":"Paperless auf 2.18.4","at":"2026-11-05T18:40:00Z","reversible":true}},"services":[` +
		`{"name":"paperless","state":"gelb","title":"Paperless","beschreibung":"Dokumente","detail":"Redis antwortet langsam"},` +
		`{"name":"immich","state":"rot","title":"Immich","beschreibung":"Fotos","detail":"Machine-Learning-Container startet nicht · seit 2 h"},` +
		`{"name":"media","state":"gelb","title":"Jellyfin","beschreibung":"Filme, Serien, Musik","detail":"Zertifikat läuft in 9 Tagen ab"},` +
		`{"name":"adguard","state":"grün","title":"AdGuard"}]}`,
	"laib_inbox":          `[{"id":412,"actor":"claude","reason":"Immich: neue Version 2.3.1","tier":"apply","status":"open","created":"2026-11-04T09:00:00Z"}]`,
	"laib_journal":        `[{"t":"2026-11-04T06:00:00Z","actor":"operator","verb":"note","reason":"report","result":"ok","detail":"Nachts lief alles. Immich-ML startet nicht; Neustart zweimal versucht, wartet auf dich."}]`,
	"laib_skill":          `[{"name":"morgenbericht","source":"builtin","description":"Schreibt jeden Morgen, wie die Nacht war","trigger":{"daily":"06:00"},"tools":["laib_status","laib_note"],"modell":"frei","status":"active"}]`,
	"laib_person_pending": `[{"user":"oma","name":"Oma Hilde","email":"hilde@example.org","invited_at":"2026-11-01T10:00:00Z"}]`,
	"laib_auslastung": `{"at":"2026-11-06T11:00:00Z","uptime_s":1058335,"cpu":{"cores":16,"load":[0.52,0.41,0.3],"pct":12.5},"mem":{"total":68719476736,"used":30064771072},"swap":{"total":4294967296,"used":0},` +
		`"disks":[{"role":"system","path":"/var","size":512000000000,"used":102400000000,"free":409600000000,"pct":20},{"role":"data","path":"/mnt/data/stacks","size":4000000000000,"used":3480000000000,"free":520000000000,"pct":87},{"role":"boot","path":"/boot","size":1023303680,"used":402653184,"free":620650496,"pct":39.3}],` +
		`"gpu":{"name":"NVIDIA GeForce RTX 3090","pct":34,"memUsed":21474836480,"memTotal":25769803776,"temp":58,"power":142,"powerLimit":350,"holder":"","window":"household","model":"qwen3.6-35b-a3b"},` +
		`"temps":[{"name":"cpu","c":54},{"name":"nvme0","c":41},{"name":"nvme1","c":39}]}`,
	"laib_befunde": `{"at":"2026-11-06T10:48:00Z","findings":[{"severity":"gelb","probe":"bote","detail":"Der Bote antwortet nicht auf die Probe: signal-cli seit 3 h ohne Empfang","say":"Nachrichten über Signal kommen vielleicht nicht an."},` +
		`{"severity":"gelb","probe":"cert","detail":"kein Zertifikat für die LAN-IP 192.168.1.10","say":"Über die IP-Adresse warnt der Browser."},{"severity":"info","probe":"watchdog","detail":"kein Wächter von außen","aufgabe":2}]}`,
	"laib_zuhause": `{"street":"Musterweg 1","postcode":"12345","city":"Musterstadt","country":"DE","latitude":50.1,"longitude":8.6}`,
}

// demoKontaktbilder are two of Anna's own contacts with a picture, and
// the person Immich gives its face: „Ist das …?“.
var demoKontaktbilder = []struct {
	name, person string
	farbe        color.RGBA
}{{"Lena Schmidt", "u2", color.RGBA{206, 128, 104, 255}}, {"Tante Ruth", "p-hilde", color.RGBA{220, 150, 96, 255}}}

// demoGesichter is Immich with Anna's key (anna@example.org): Oma Hilde
// and Opa Karl with their faces, unnamed faces near them („Dieselbe
// Person?“), and every contact of the household's and Anna's own a
// person, as the hourly run makes them, two contacts' pictures asked about.
func demoGesichter(dir string, kontakte *caldav.Client) *gesichter.Gesichter {
	fake := immichfake.New("demo")
	fake.Email = "anna@example.org"
	fake.Person("p-hilde", "Oma Hilde", "1", false, demoGesicht(color.RGBA{214, 140, 90, 255}))
	fake.Lage("p-hilde", 412, 0, 0, false)
	fake.Person("p-karl", "Opa Karl", "1", false, demoGesicht(color.RGBA{90, 140, 214, 255}))
	fake.Lage("p-karl", 268, 10, 0, false)
	for i, u := range []struct {
		farbe color.RGBA
		fotos int
		x     float64
	}{{color.RGBA{30, 28, 32, 255}, 23, 1}, {color.RGBA{96, 146, 206, 255}, 9, 11}, {color.RGBA{200, 120, 100, 255}, 4, 3}, {color.RGBA{120, 170, 120, 255}, 2, 6}} {
		id := "u" + strconv.Itoa(i)
		fake.Person(id, "", "1", false, demoGesicht(u.farbe))
		fake.Lage(id, u.fotos, u.x, 0, false)
	}
	g := &gesichter.Gesichter{Immich: &immich.Client{URL: fake.URL, Key: "demo"}, Kontakte: kontakte, Web: "https://photos.example", Dir: filepath.Join(dir, "gesichter")}
	os.MkdirAll(g.Dir, 0o755)
	g.Auffrischen(context.Background())
	g.Merke("anna", "anna@example.org")
	g.Abgleichen(context.Background())
	fake.Erkennen = func(_ string, jpeg []byte) []string {
		for _, k := range demoKontaktbilder {
			if bytes.Equal(jpeg, demoGesicht(k.farbe)) {
				return []string{k.person}
			}
		}
		return nil
	}
	g.Kontaktbilder(context.Background())
	g.Kontaktbilder(context.Background())
	g.Vorschlagen(context.Background())
	demoPaarFotos(fake)
	g.Umfelder(context.Background())
	return g
}

// demoPaarFotos are photos of the pairs' persons, the newest, each face
// in its box (owner 2026-11-11): u0, Immich's face of it only a shadow,
// shows one cut from them big, and three small under each side.
func demoPaarFotos(fake *immichfake.Server) {
	farbe := map[string]color.RGBA{"p-hilde": {214, 140, 90, 255}, "u0": {204, 132, 86, 255}, "p-karl": {90, 140, 214, 255}, "u1": {96, 146, 206, 255}}
	var neu []immichfake.Foto
	for i, wer := range [][]string{{"p-hilde", "u0"}, {"p-hilde"}, {"u0"}, {"p-hilde"}, {"u0"}, {"p-karl", "u1"}, {"p-karl"}, {"u1"}, {"p-karl"}, {"u1"}} {
		img := image.NewRGBA(image.Rect(0, 0, 480, 360))
		for y := range 360 {
			for x := range 480 {
				img.Set(x, y, color.RGBA{uint8(150 + x/8), uint8(170 + y/8), 200, 255})
			}
		}
		f := immichfake.Foto{ID: fmt.Sprint("paar-", i), Wann: time.Date(2026, 10, 30-i, 12, 0, 0, 0, time.UTC).Format(time.RFC3339), Stadt: "Stuttgart",
			Wer: wer, Breite: 4800, Hoehe: 3600, Rahmen: map[string][4]int{}}
		for j, id := range wer {
			x0, y0 := 80+i*6+j*200, 90+j*30
			for y := range 110 {
				for x := range 110 {
					if dx, dy := x-55, y-55; dx*dx+dy*dy < 50*50 {
						img.Set(x0+x, y0+y, farbe[id])
					}
				}
			}
			f.Rahmen[id] = [4]int{x0 * 10, y0 * 10, (x0 + 110) * 10, (y0 + 110) * 10}
		}
		var b bytes.Buffer
		jpeg.Encode(&b, img, nil)
		f.Bild = b.Bytes()
		neu = append(neu, f)
	}
	fake.Bibliothek = append(neu, fake.Bibliothek...)
}

func demoGesicht(c color.RGBA) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 250, 250))
	for y := range 250 {
		for x := range 250 {
			if dx, dy := x-125, y-125; dx*dx+dy*dy < 100*100 {
				img.Set(x, y, c)
			} else {
				img.Set(x, y, color.RGBA{40, 40, 46, 255})
			}
		}
	}
	var b bytes.Buffer
	jpeg.Encode(&b, img, nil)
	return b.Bytes()
}

// demoFamilie is Anna's family as she would state it on the sheet: she is
// Anna Beispiel, Ben her partner, Clara their child, Oma Hilde her mother
// (household cards: the household's book), and Hilde's father Karl, who
// has no card (her book „Familie“).
func demoFamilie(f *familie.Familie) {
	ctx, mail := context.Background(), "anna@example.org"
	if err := f.IchSetzen(ctx, "anna", mail, "haushalt/h0"); err != nil {
		log.Printf("homesdemo: familie: %v", err)
		return
	}
	for _, z := range []struct{ x, y, art string }{{"haushalt/h1", "haushalt/h0", "partner"}, {"haushalt/h2", "haushalt/h0", "kind"},
		{"haushalt/h2", "haushalt/h1", "kind"}, {"haushalt/h6", "haushalt/h0", "eltern"}, {"neu:Karl Beispiel", "haushalt/h6", "eltern"}} {
		if _, _, err := f.Setzen(ctx, "anna", mail, z.x, z.y, familie.Bogen{Rollen: []netz.Rolle{{Art: z.art}}}); err != nil {
			log.Printf("homesdemo: familie %s %s: %v", z.x, z.y, err)
		}
	}
}

// demoMessen is the queue of homes ADR 0006 as Laib would fill it: /demo/messen?art=tcp&ziel=…&port=…
// (&tls=1, &kopf=1, &sekunden=…) files one for anna's phone, as the Werkstatt does, and answers
// {id, beschreibung}; /demo/messen/<id> answers it as it stands, the way werkstatt messen reads it back.
func demoMessen(mux *http.ServeMux, dir string) *messen.Store {
	s, err := messen.Open(dir)
	if err != nil {
		log.Fatal(err)
	}
	s.Domain = "example.org"
	mux.HandleFunc("/demo/messen", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		port, _ := strconv.Atoi(q.Get("port"))
		sek, _ := strconv.Atoi(q.Get("sekunden"))
		a, err := s.Neu("anna", "", "claude:demo", q.Get("art"), q.Get("ziel"), port, q.Get("tls") == "1", q.Get("kopf") == "1", time.Duration(sek)*time.Second)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"grund": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"id": a.ID, "beschreibung": a.Beschreibung})
	})
	mux.HandleFunc("/demo/messen/", func(w http.ResponseWriter, r *http.Request) {
		a, ok := s.Eine(strings.TrimPrefix(r.URL.Path, "/demo/messen/"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"id": a.ID, "status": a.Status, "geraet": a.GeraetName, "ergebnis": a.Ergebnis})
	})
	return s
}
