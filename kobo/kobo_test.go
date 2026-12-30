package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"
)

func TestTheKernelsStructsHaveTheirSizes(t *testing.T) {
	if n := unsafe.Sizeof(mxcUpdate{}); n != 68 {
		t.Fatalf("update %d", n)
	}
	if n := uintptr(mxcSend) >> 16 & 0x3fff; n != 68 {
		t.Fatalf("update %d", n)
	}
	if n := unsafe.Sizeof(fbVar{}); n != 160 {
		t.Fatalf("var %d", n)
	}
	if n := unsafe.Sizeof(fbFix{}); n != 68 {
		t.Fatalf("fix %d", n)
	}
}

// strom is what the kernel hands out for these events.
func strom(es ...ereignis) *bytes.Buffer {
	var b bytes.Buffer
	for _, e := range es {
		binary.Write(&b, binary.LittleEndian, [2]uint32{})
		binary.Write(&b, binary.LittleEndian, e)
	}
	return &b
}

func TestATouchIsSaidTurnedWhenTheFingerLeaves(t *testing.T) {
	tipps, tasten, haus := make(chan punkt, 1), make(chan struct{}, 1), make(chan string, 1)
	// a finger at 100, 700 of the picture: the panel says ABS_X 700, ABS_Y 599-100
	hoeren(strom(ereignis{evAbs, absX, 700}, ereignis{evAbs, absY, 499}, ereignis{evAbs, absDruck, 101}, ereignis{},
		ereignis{evAbs, absDruck, 0}, ereignis{}, ereignis{evKey, tasteAn, 1}, ereignis{evKey, tasteAn, 0}, ereignis{evKey, tasteHaus, 1}, ereignis{evKey, tasteHaus, 0}), tipps, tasten, haus)
	select {
	case p := <-tipps:
		if p != (punkt{100, 700}) {
			t.Errorf("%+v", p)
		}
	default:
		t.Error("no touch")
	}
	if len(tasten) != 1 {
		t.Error("the switch was not heard")
	}
	if len(haus) != 1 || <-haus != tasteKurz {
		t.Error("the key was not heard")
	}
}

func TestTheKeyHeldIsSaidOnceAndWhileItIsHeld(t *testing.T) {
	var h halter
	wie := make(chan string, 3)
	h.nimm(1, func(s string) { wie <- s })
	h.nimm(2, func(s string) { wie <- s }) // the kernel repeats a held key
	select {
	case s := <-wie:
		if s != tasteLang {
			t.Error(s)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("nothing said")
	}
	if h.nimm(0, func(s string) { wie <- s }); len(wie) != 0 {
		t.Errorf("letting go says %s as well", <-wie)
	}
}

func TestTheKeyTurnsItsSignOverAndTellsHomes(t *testing.T) {
	s, b, h, _, _ := neuerSpieler(t, "homes_display_x")
	h.schild = "200 770 400 800"
	s.antwort(s.h.bild())
	n := len(b.bilder)
	if wie := s.haus(tasteKurz); wie != "" || !slices.Equal(h.tasten, []string{tasteKurz}) {
		t.Fatalf("%q %v", wie, h.tasten)
	}
	if m := b.bilder[n]; m.GrayAt(300, 780).Y != 0 || m.GrayAt(300, 760).Y != 255 || len(b.wo) == 0 {
		t.Error("the sign did not turn over at once")
	}
	if b.letztes().GrayAt(300, 780).Y != 255 {
		t.Error("it stays turned over")
	}
	h.schild = ""
	h.tipps = append(h.tipps, punkt{})
	if s.antwort(s.h.bild()); !s.h.schild.Empty() {
		t.Error("an old sign is kept")
	}
}

func TestTheNetworksOfWlanTxt(t *testing.T) {
	ns := netzeLesen("\ufeffIEEE\r\npassword\r\n\r\n Zweites Netz \nThisIsAPassword\nohne\nkurz\n")
	if len(ns) != 2 || ns[0].PSK != "f42c6fc52df0ebef9ebb4b90b38a5f902e83fe1b135a70e23aed762e9710a12e" { // IEEE 802.11i, annex H.4
		t.Fatalf("%+v", ns)
	}
	if k := ns[0].konf("CCMP"); strings.Contains(k, "password") || !strings.Contains(k, "ap_scan=2") || !strings.Contains(k, "ssid=49454545") {
		t.Error(k)
	}
}

// What let it in last is tried first, briefly and twice; then everything.
func TestTheWayThatWorkedComesFirst(t *testing.T) {
	ns := []netz{{Name: "a"}, {Name: "b"}}
	if vs := versuche(ns); len(vs) != 4 || vs[0] != (versuch{0, "CCMP", 15 * time.Second}) || vs[3].i != 1 {
		t.Errorf("the first time: %v", vs)
	}
	ns[0].Gruppe = "TKIP"
	vs := versuche(ns)
	if len(vs) != 6 || vs[0] != (versuch{0, "TKIP", 5 * time.Second}) || vs[1] != vs[0] || vs[2].lang != 15*time.Second {
		t.Errorf("once it worked: %v", vs)
	}
	if versuche(nil) != nil {
		t.Error("no network, and it tries")
	}
}

func TestAnEmptyClockDoesNotRefuseEveryCertificate(t *testing.T) {
	if zeit(time.Unix(0, 0)).Year() < 2026 {
		t.Error("1970")
	}
}

// brett is a Kobo without a screen.
type brett struct {
	mu      sync.Mutex
	bilder  []*image.Gray
	netz    error
	an, aus int
	tief    int  // so often it slept as a whole
	bleibt  bool // it would not

	verbraucht int  // of 50 %
	kabel      bool // it charges
	imSchlaf   func()
	schluesel  []string
	wo         []image.Rectangle
	blitze     int
}

func (b *brett) zeigen(m *image.Gray, wo []image.Rectangle, ganz bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.wo = wo
	if ganz {
		b.blitze++
	}
	b.bilder = append(b.bilder, m)
}
func (b *brett) letztes() *image.Gray {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.bilder[len(b.bilder)-1]
}
func (b *brett) verbinden() (string, error) {
	b.an++
	return "400 500 900 1", b.netz
}
func (b *brett) trennen() { b.aus++ }
func (b *brett) schlafen() bool {
	b.tief++
	if b.imSchlaf != nil {
		b.imSchlaf()
	}
	return !b.bleibt
}
func (b *brett) akku() (int, bool)   { return 50 - b.verbraucht, true }
func (b *brett) laedt() bool         { return b.kabel }
func (b *brett) merken(s string)     { b.schluesel = append(b.schluesel, s) }
func (b *brett) sagt(string, ...any) {}

// haus is Homes: one number, one key, a picture as grey as the touches it had.
type haus struct {
	mu       sync.Mutex
	tipps    []punkt
	fremd    bool
	stumm    bool
	wach     bool   // it gives no leave to sleep
	ruhten   []bool // which touches said they woke it
	akku     int
	wie      []string // how long joining took, as they said it
	wieder   string
	schild   string
	tasten   []string
	programm string
	gz       []byte
	geholt   int
	ende     chan struct{} // the test is over
	neu      chan struct{} // what is new; nil: a Homes that does not know the question
}

func (h *haus) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/napi/anzeige/warten" {
		stand, _ := strconv.Atoi(r.URL.Query().Get("stand"))
		if h.neu == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		select {
		case <-h.neu:
			stand++
		case <-r.Context().Done():
			return
		case <-h.ende: // a player that is still there asks again and again
			return
		}
		json.NewEncoder(w).Encode(map[string]int{"stand": stand})
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	var in struct {
		Code    string
		X, Y    int
		Prozent int
		Taste   string
		Ruhte   bool
	}
	json.NewDecoder(r.Body).Decode(&in)
	if w := r.Header.Get("X-Homes-Wach"); w != "" {
		h.wie = append(h.wie, w)
	}
	if h.programm != "" && r.Header.Get(programmKopf) != "" {
		w.Header().Set(programmKopf, h.programm)
	}
	if h.wieder != "" {
		w.Header().Set("X-Homes-Wieder", h.wieder)
	}
	switch {
	case h.stumm:
		w.WriteHeader(http.StatusBadGateway)
		return
	case r.URL.Path == "/napi/anzeige/koppeln" && in.Code == "123456":
		w.Write([]byte(`{"token":"homes_display_x","id":"a"}`))
		return
	case r.URL.Path == "/napi/anzeige/koppeln":
		w.WriteHeader(http.StatusGone)
		return
	case h.fremd || r.Header.Get("Authorization") != "Bearer homes_display_x":
		w.WriteHeader(http.StatusUnauthorized)
		return
	case r.URL.Path == "/napi/anzeige/programm":
		h.geholt++
		w.Write(h.gz)
		return
	case r.URL.Path == "/napi/anzeige":
		h.akku = in.Prozent
		w.Write([]byte(`{}`))
		return
	case r.URL.Path == "/napi/anzeige/tipp":
		h.ruhten = append(h.ruhten, in.Ruhte)
		if in.Taste == tasteRuht {
			if !h.wach {
				w.Header().Set("X-Homes-Ruht", "396 0 600 108")
			}
		} else if in.Taste != "" {
			h.tasten = append(h.tasten, in.Taste)
		} else {
			h.tipps = append(h.tipps, punkt{in.X, in.Y})
		}
	}
	if h.schild != "" && r.Header.Get("X-Homes-Taste") != "" {
		w.Header().Set("X-Homes-Schild", h.schild)
	}
	marke := string(rune('a' + len(h.tipps)))
	if r.Header.Get("If-None-Match") == marke {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("ETag", marke)
	w.Header().Set("X-Homes-Schlaf", "600")
	b := leer()
	b.SetGray(0, 0, color.Gray{Y: uint8(len(h.tipps))})
	png.Encode(w, b)
}

func (h *haus) getippt() []punkt {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]punkt{}, h.tipps...)
}

func neuerSpieler(t *testing.T, key string) (*spieler, *brett, *haus, chan punkt, chan struct{}) {
	h := &haus{ende: make(chan struct{})}
	srv := httptest.NewServer(h)
	t.Cleanup(func() { close(h.ende); srv.CloseClientConnections(); srv.Close() })
	b := &brett{}
	tipps, tasten := make(chan punkt, 9), make(chan struct{}, 1)
	return &spieler{g: b, h: &homes{c: srv.Client(), server: srv.URL, schluesel: key}, e: ereignisse{tipps, tasten, make(chan string, 1)}, an: true}, b, h, tipps, tasten
}

// mitte is where a page's button is touched.
func mitte(t *testing.T, s seite, tun string) punkt {
	for _, f := range s.Felder {
		if f.Tun == tun {
			return punkt{(f.Wo.Min.X + f.Wo.Max.X) / 2, (f.Wo.Min.Y + f.Wo.Max.Y) / 2}
		}
	}
	t.Fatalf("no %s", tun)
	return punkt{}
}

func TestSixDigitsPairIt(t *testing.T) {
	s, b, _, tipps, _ := neuerSpieler(t, "")
	var richtig []punkt // looked up before it draws: a font is one hand's at a time
	for _, z := range []string{"1", "2", "9", loeschen, "3", "4", "5", "6"} {
		richtig = append(richtig, mitte(t, zahlSeite("", ""), z))
	}
	for _, z := range "999999" { // a wrong number asks again
		tipps <- mitte(t, zahlSeite("", ""), string(z))
	}
	go func() {
		for _, p := range richtig {
			tipps <- p
		}
	}()
	if wie := s.koppeln(); wie != "" || s.h.schluesel != "homes_display_x" || len(b.schluesel) != 1 {
		t.Fatalf("%q %q %v", wie, s.h.schluesel, b.schluesel)
	}
}

func TestTheFingerGoesToHomesAndItsPictureComesBack(t *testing.T) {
	s, b, h, _, _ := neuerSpieler(t, "homes_display_x")
	if wie := s.antwort(s.h.bild()); wie != "" {
		t.Fatal(wie)
	}
	if wie := s.finger(punkt{30, 40}); wie != "" || len(h.getippt()) != 1 || h.getippt()[0] != (punkt{30, 40}) {
		t.Fatalf("%q %v", wie, h.getippt())
	}
	if b.letztes().GrayAt(0, 0).Y != 1 {
		t.Error("the picture after the touch is not shown")
	}
	n := len(b.bilder)
	s.still()
	if len(b.bilder) != n {
		t.Error("the same picture was drawn again")
	}
	if h.akku != 50 {
		t.Error("the battery was not said")
	}
}

func TestItSaysHowLongWakingTook(t *testing.T) {
	s, b, h, _, _ := neuerSpieler(t, "homes_display_x")
	s.antwort(s.h.bild())
	s.zuletzt = time.Now().Add(-11 * time.Minute)
	s.still()
	if s.finger(punkt{30, 40}); b.an != 1 || len(h.wie) != 1 || h.wie[0] != "400 500 900 1" {
		t.Errorf("%d %v", b.an, h.wie)
	}
	if s.finger(punkt{30, 40}); len(h.wie) != 1 {
		t.Error("said twice")
	}
}

func TestAfterARestAnOldPictureIsNotObeyed(t *testing.T) {
	s, b, h, _, _ := neuerSpieler(t, "homes_display_x")
	s.antwort(s.h.bild())
	s.zuletzt = time.Now().Add(-11 * time.Minute)
	s.still()
	if s.an || b.aus != 1 {
		t.Fatal("the radio stays on")
	}
	n := len(b.bilder)
	s.finger(punkt{1, 1}) // Homes knows which picture it saw
	if b.an != 1 || len(h.getippt()) != 1 || !h.ruhten[len(h.ruhten)-1] {
		t.Fatalf("%d %v %v", b.an, h.getippt(), h.ruhten)
	}
	schwarz := 0
	for y := range 108 {
		for x := 396; x < Breite; x++ {
			if b.bilder[n].GrayAt(x, y).Y < 100 {
				schwarz++
			}
		}
	}
	if schwarz < 200 {
		t.Error("it does not say at once that it wakes up")
	}
	s.finger(punkt{1, 1})
	if h.ruhten[len(h.ruhten)-1] {
		t.Error("awake it still says it slept")
	}
	h.mu.Lock()
	h.tipps = h.tipps[:1]
	h.mu.Unlock()
	s.antwort(s.h.bild())
	s.an = false // the network hung, and Homes did not know
	h.mu.Lock()
	h.tipps = append(h.tipps, punkt{}) // Homes shows something else by now
	h.mu.Unlock()
	s.finger(punkt{2, 2})
	if len(h.getippt()) != 2 || b.letztes().GrayAt(0, 0).Y != 2 {
		t.Errorf("a touch on an old picture was obeyed: %v", h.getippt())
	}
}

func TestWithoutLeaveItStaysAwake(t *testing.T) {
	s, b, h, _, _ := neuerSpieler(t, "homes_display_x")
	s.antwort(s.h.bild())
	for _, f := range []func(){func() { h.wach = true }, func() { h.wach, h.stumm = false, true }} { // something plays; Homes is silent
		f()
		s.zuletzt = time.Now().Add(-11 * time.Minute)
		if s.still(); !s.an || b.aus != 0 || !s.h.ruht.Empty() {
			t.Fatal("it sleeps, and nothing says so")
		}
	}
}

func TestAnAlarmTurnsTheRadioOnAgain(t *testing.T) {
	s, b, _, _, _ := neuerSpieler(t, "homes_display_x")
	s.antwort(s.h.bild())
	s.zuletzt = time.Now().Add(-11 * time.Minute)
	s.still()
	s.h.wecken = time.Now().Add(time.Hour)
	s.still()
	if s.an || b.an != 0 {
		t.Fatal("it wakes too early")
	}
	s.h.wecken = time.Now().Add(-time.Second)
	s.still()
	if !s.an || b.an != 1 {
		t.Fatal("the alarm goes and the radio rests")
	}
	s.still()
	if !s.an {
		t.Error("it falls asleep while the alarm rings")
	}
}

func TestSentAwayItAsksForANewNumber(t *testing.T) {
	s, b, h, _, _ := neuerSpieler(t, "homes_display_x")
	h.fremd = true
	if wie := s.spielen(); wie != nochmal || s.h.schluesel != "" || len(b.schluesel) != 1 || b.schluesel[0] != "" {
		t.Errorf("%q %q %v", wie, s.h.schluesel, b.schluesel)
	}
}

func TestTheWayBackToTheKobo(t *testing.T) {
	s, brett, _, tipps, tasten := neuerSpieler(t, "homes_display_x")
	tasten <- struct{}{}
	p := mitte(t, satz("", "", knopf{"", zurueck}, knopf{"", neuStarten}, knopf{"", normal}), normal)
	go func() {
		for da := 0; da < 2; time.Sleep(10 * time.Millisecond) { // Homes' picture, then the menu
			brett.mu.Lock()
			da = len(brett.bilder)
			brett.mu.Unlock()
		}
		tipps <- p
	}()
	if wie := s.spielen(); wie != normal {
		t.Error(wie)
	}
	s, b, _, tipps, _ := neuerSpieler(t, "")
	b.netz, s.an = errKeinNetz, false
	tipps <- mitte(t, satz("", "", knopf{"", neuStarten}, knopf{"", normal}), normal)
	if wie := s.netz(); wie != normal {
		t.Error(wie)
	}
	b.netz = errors.New("away")
	tipps <- mitte(t, satz("", "", knopf{"", nochmal}, knopf{"", normal}), nochmal)
	if wie := s.netz(); wie != nochmal {
		t.Error(wie)
	}
}

// The pages for whoever wants to look: SEITEN=<folder> go test -run Seiten.
func TestSeiten(t *testing.T) {
	dir := os.Getenv("SEITEN")
	if dir == "" {
		dir = t.TempDir()
	}
	netz := "Geh zum normalen Kobo und schließe ihn an den PC an. Lege ganz oben die Datei wlan.txt an: erste Zeile der Name, zweite Zeile das Passwort. Dann neu starten."
	for n, s := range map[string]seite{
		"1-start": satz("Homes", saysAuf, knopf{"Zum normalen Kobo", normal}), "2-zahl": zahlSeite("482", ""),
		"3-falsch": zahlSeite("", "Diese Zahl gilt nicht oder nicht mehr. Hol dir am Handy eine neue: Gäste & Displays, Plus, Ein alter E-Reader."),
		"4-netz":   satz(saysNetz, netz, knopf{"Neu starten", neuStarten}, knopf{"Zum normalen Kobo", normal}),
		"6-leer":   leerSeite(),
		"5-menue":  satz("Pause?", "", knopf{"Weiter", zurueck}, knopf{"Neu starten", neuStarten}, knopf{"Zum normalen Kobo", normal}),
	} {
		f, err := os.Create(dir + "/" + n + ".png")
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, s.Bild)
		f.Close()
	}
}

// Owner 2026-12-29: „teilweise lange alles zurück setzt und dann neu baut“.
func TestOnlyWhatChangedIsDrawn(t *testing.T) {
	a := leer()
	if wo := unterschied(nil, a); len(wo) != 1 || wo[0] != a.Rect {
		t.Errorf("the first picture: %v", wo)
	}
	if wo := unterschied(a, leer()); len(wo) != 0 {
		t.Errorf("the same one: %v", wo)
	}
	b := leer()
	for _, p := range []image.Point{{30, 20}, {200, 95}, {200, 110}, {50, 700}, {599, 799}} {
		b.SetGray(p.X, p.Y, color.Gray{})
	}
	want := []image.Rectangle{image.Rect(24, 16, 32, 24), image.Rect(200, 88, 208, 112), image.Rect(48, 696, 56, 704), image.Rect(592, 792, 600, 800)}
	if wo := unterschied(a, b); !slices.Equal(wo, want) {
		t.Errorf("%v", wo)
	}
	if u := teil(fbVar{Xres: 600, Yres: 800}, image.Rect(24, 16, 32, 40)); u.Oben != 16 || u.Links != 24 || u.Breite != 8 || u.Hoehe != 24 {
		t.Errorf("upright: %+v", u)
	}
	v, r := fbVar{Xres: 800, Yres: 600, Bits: 8}, image.Rect(24, 16, 32, 40)
	mem := make([]byte, 800*600)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			setzen(mem, v, 800, x, y, 9)
		}
	}
	u := teil(v, r)
	n := 0
	for y := u.Oben; y < u.Oben+u.Hoehe; y++ {
		for x := u.Links; x < u.Links+u.Breite; x++ {
			n += int(mem[y*800+x]) / 9
		}
	}
	if n != 8*24 {
		t.Errorf("on its side the part is not where the pixels are: %+v, %d", u, n)
	}
}

func TestItFlashesOnlyWhenNobodyTouches(t *testing.T) {
	s, b, _, _, _ := neuerSpieler(t, "homes_display_x")
	s.antwort(s.h.bild())
	s.zuletzt, s.gemalt = time.Now(), alt+1
	if s.still(); b.blitze != 0 {
		t.Error("it flashed under the finger")
	}
	s.zuletzt = time.Now().Add(-ruhig - time.Second)
	if s.still(); b.blitze != 1 || s.gemalt != 0 {
		t.Errorf("the ghosts stay: %d", b.blitze)
	}
	if s.still(); b.blitze != 1 {
		t.Error("it flashes on and on")
	}
}

func TestAShortSilenceIsNotSeen(t *testing.T) {
	s, b, h, _, _ := neuerSpieler(t, "homes_display_x")
	s.antwort(s.h.bild())
	s.zuletzt = time.Now()
	stumm := func(wie bool) { h.mu.Lock(); h.stumm = wie; h.mu.Unlock() }
	stumm(true)
	n := len(b.bilder)
	for range 3 {
		if wie := s.still(); wie != "" {
			t.Fatal(wie)
		}
	}
	if len(b.bilder) != n || b.aus != 2 || b.an != 1 {
		t.Errorf("the picture went, or no new connection: %d %d %d", len(b.bilder)-n, b.aus, b.an)
	}
	stumm(false)
	h.mu.Lock()
	h.tipps = append(h.tipps, punkt{})
	h.mu.Unlock()
	if s.still(); s.fehler != 0 || !s.an || b.letztes().GrayAt(0, 0).Y != 1 {
		t.Error("it did not go on by itself")
	}
}

func TestItLooksAgainWhenThePictureChanges(t *testing.T) {
	s, _, h, _, _ := neuerSpieler(t, "homes_display_x")
	for _, x := range []struct {
		sagt     string
		von, bis time.Duration
	}{{"", nachsehen, nachsehen}, {"600000", nachsehen, nachsehen}, {"8000", 7 * time.Second, 8200 * time.Millisecond}, {"5", time.Second, time.Second}} {
		h.wieder = x.sagt
		s.h.bild()
		if d := s.takt(); d < x.von || d > x.bis {
			t.Errorf("%q: %v", x.sagt, d)
		}
	}
	s.an = false
	if s.takt() != nachsehen {
		t.Error("asleep it keeps its own time")
	}
}

// What is new is on the panel at once, not at the next look (owner 2026-12-29:
// the weather one asked for is shown for 15 seconds).
func TestItIsToldWhatIsNew(t *testing.T) {
	s, b, h, _, _ := neuerSpieler(t, "homes_display_x")
	h.neu = make(chan struct{})
	bilder := func() int {
		b.mu.Lock()
		defer b.mu.Unlock()
		return len(b.bilder)
	}
	go s.spielen()
	bis := func(n int) {
		t.Helper()
		for ab := time.Now(); bilder() < n; time.Sleep(5 * time.Millisecond) {
			if time.Since(ab) > 5*time.Second {
				t.Fatalf("%d pictures, want %d", bilder(), n)
			}
		}
	}
	bis(1)
	h.mu.Lock()
	h.tipps = append(h.tipps, punkt{1, 1}) // another picture at Homes
	h.mu.Unlock()
	h.neu <- struct{}{}
	bis(2)
}

func TestItSaysSinceWhenHomesIsAway(t *testing.T) {
	jetzt := time.Now()
	for vor, will := range map[time.Duration]string{
		20 * time.Second: "Seit weniger als einer Minute. ", 70 * time.Second: "Seit einer Minute. ", 7 * time.Minute: "Seit 7 Minuten. ",
		119 * time.Minute: "Seit 119 Minuten. ", 5 * time.Hour: "Seit 5 Stunden. ", 73 * time.Hour: "Seit 3 Tagen. ",
	} {
		if s := (&spieler{gut: jetzt.Add(-vor)}).seit(jetzt); s != will {
			t.Errorf("%v: %q", vor, s)
		}
	}
	neu := &spieler{} // never answered since the start: from the first time it was asked
	if neu.seit(jetzt); neu.seit(jetzt.Add(3*time.Minute)) != "Seit 3 Minuten. " {
		t.Error("the first silence is not remembered")
	}
}

// The program comes over the air once, only as Homes named it, and the old one
// stays until the new one has shown a picture.
func TestANewerProgramComesOverTheAir(t *testing.T) {
	d := t.TempDir()
	pfad := filepath.Join(d, "kobo")
	os.WriteFile(pfad, []byte("alt"), 0o755)
	neu := []byte("ein neues Programm")
	var gz bytes.Buffer
	z := gzip.NewWriter(&gz)
	z.Write(neu)
	z.Close()
	s, _, h, _, _ := neuerSpieler(t, "homes_display_x")
	s.p = programmHier(pfad, d)
	s.h.ich = s.p.summe
	liegt := func() string { b, _ := os.ReadFile(pfad); return string(b) }
	stelle := func(sum string, b []byte) { h.mu.Lock(); h.programm, h.gz = sum, b; h.mu.Unlock() }

	stelle(s.p.summe, gz.Bytes())
	s.antwort(s.h.bild())
	if s.erneuern() || h.geholt != 0 {
		t.Error("the same one was fetched")
	}
	stelle(summe(neu), gz.Bytes()[:gz.Len()-6])
	s.h.marke = ""
	s.antwort(s.h.bild())
	if s.erneuern() || liegt() != "alt" {
		t.Error("half a program was taken")
	}
	if s.erneuern() || h.geholt != 1 {
		t.Errorf("it is fetched over and over: %d", h.geholt)
	}
	stelle(summe([]byte("anderes")), gz.Bytes())
	s.h.marke = ""
	s.antwort(s.h.bild())
	if s.erneuern() || liegt() != "alt" {
		t.Error("another program than the one named was taken")
	}
	stelle(summe(neu), gz.Bytes())
	s.h.marke = ""
	s.antwort(s.h.bild())
	s.zuletzt = time.Now()
	if s.still() == erneuert {
		t.Error("while somebody touches it")
	}
	s.zuletzt = time.Now().Add(-time.Minute)
	if wie := s.still(); wie != erneuert || liegt() != string(neu) {
		t.Fatalf("%q %q", wie, liegt())
	}
	if b, _ := os.ReadFile(pfad + ".alt"); string(b) != "alt" {
		t.Error("the old one is gone")
	}
	if i, _ := os.Stat(pfad); i.Mode().Perm() != 0o755 {
		t.Error(i.Mode())
	}
	p := programmHier(pfad, d)
	os.WriteFile(filepath.Join(d, "schlecht"), []byte(strings.Repeat("a", 64)), 0o600)
	if p.will(strings.Repeat("a", 64)) || !p.will(strings.Repeat("b", 64)) {
		t.Error("one that did not start is fetched again, or none ever")
	}
	if p.gut(); vorhanden(pfad+".alt") || vorhanden(filepath.Join(d, "neu")) {
		t.Error("the old one stays though the new one works")
	}
}

func vorhanden(p string) bool { _, err := os.Stat(p); return err == nil }

// lauf's loop, with programs of the shell: the new one breaks, the old one comes back.
func TestAProgramThatDoesNotStartGivesWay(t *testing.T) {
	raw, err := os.ReadFile("wurzel/usr/local/homes/lauf")
	if err != nil {
		t.Fatal(err)
	}
	_, schleife, _ := strings.Cut(string(raw), "K=${KOBO")
	schleife, _, _ = strings.Cut("K=${KOBO"+schleife, "sync\nreboot")
	schleife = strings.ReplaceAll(schleife, "sleep 5", ":")
	for name, c := range map[string]struct{ kobo, alt, will string }{
		"the new one breaks":        {"echo neu; exit 1", "echo alt; exit 0", "neu alt"},
		"it is another program now": {"echo eins; echo 'echo zwei' > $0; exit 7", "", "eins zwei"},
		"it never showed a picture": {"echo neu; exit 0", "", "neu"},
		"there is none before it":   {"echo x; exit 1", "", "x x x"},
	} {
		d := t.TempDir()
		k := filepath.Join(d, "kobo")
		os.WriteFile(k, []byte("#!/bin/sh\n"+c.kobo+"\n"), 0o755)
		if name == "the new one breaks" { // the update happens while it runs: alt appears after the start
			os.WriteFile(k, []byte("#!/bin/sh\necho eins\necho '#!/bin/sh\necho neu; exit 1' > "+k+".n; chmod 755 "+k+".n\necho '#!/bin/sh\n"+c.alt+"' > "+k+".alt; chmod 755 "+k+".alt\necho summe > "+d+"/neu; mv "+k+".n "+k+"\nexit 7\n"), 0o755)
			c.will = "eins neu alt"
		}
		cmd := exec.Command("sh", "-c", "E="+d+"/einmal\n"+schleife)
		cmd.Env = append(os.Environ(), "KOBO="+k, "HOMES="+d)
		out, _ := cmd.Output()
		if got := strings.Join(strings.Fields(string(out)), " "); got != c.will {
			t.Errorf("%s: %q, want %q", name, got, c.will)
		}
		if name == "the new one breaks" && !vorhanden(d+"/schlecht") {
			t.Error("the broken one is not remembered")
		}
	}
}

// At rest the whole Kobo sleeps; a key wakes it and does nothing else.
func TestAtRestItSleepsAsAWholeUntilAKey(t *testing.T) {
	s, b, h, _, _ := neuerSpieler(t, "homes_display_x")
	s.antwort(s.h.bild())
	s.zuletzt = time.Now()
	if s.still(); b.tief != 0 {
		t.Fatal("it sleeps while it is used")
	}
	s.zuletzt = time.Now().Add(-11 * time.Minute)
	if s.still(); b.tief != 0 || b.aus != 1 {
		t.Fatal("asleep before the moon was seen, and a finger could still wake it")
	}
	s.akkuAm = time.Now()
	if s.still(); b.tief != 1 || b.an != 0 || !s.akkuAm.IsZero() {
		t.Fatalf("slept %d, joined %d", b.tief, b.an)
	}
	if s.still(); b.tief != 2 || b.an != 0 {
		t.Error("woken by nobody it does not sleep on")
	}
	if wie := s.wecken(); wie != "" || b.an != 1 || !s.h.ruht.Empty() {
		t.Fatalf("%q %d", wie, b.an)
	}
	if n := len(h.ruhten); len(h.tasten) != 0 || !h.ruhten[n-1] {
		t.Errorf("the key did more than wake it: %v %v", h.tasten, h.ruhten)
	}
	if s.wecken() != wach {
		t.Error("awake, and the key still only wakes")
	}
}

func TestWithAnAlarmOnlyTheRadioRests(t *testing.T) {
	s, b, _, _, _ := neuerSpieler(t, "homes_display_x")
	s.antwort(s.h.bild())
	s.zuletzt = time.Now().Add(-11 * time.Minute)
	s.still()
	s.h.wecken = time.Now().Add(time.Hour)
	if s.still(); b.tief != 0 {
		t.Fatal("it sleeps through its alarm")
	}
}

func TestAnAddressIsKeptOnlyIfTheClockWentOn(t *testing.T) {
	for _, f := range []struct {
		rtc, lang int64
		wand      time.Duration
		lief      bool
	}{{1000, 3600, time.Hour, true}, {1000, 3600, 2 * time.Second, false}, {0, 0, 0, false}} {
		if uhrLief(f.rtc, f.lang, f.wand) != f.lief {
			t.Errorf("%+v", f)
		}
	}
}

func TestAnEmptyBatteryIsSaidBeforeItIsGone(t *testing.T) {
	s, b, h, _, tasten := neuerSpieler(t, "homes_display_x")
	s.antwort(s.h.bild())
	s.zuletzt, b.verbraucht = time.Now(), 44
	if wie := s.still(); wie != "" {
		t.Fatalf("6 %% are enough: %q", wie)
	}
	b.verbraucht = 47
	if wie := s.still(); wie != nochmal || !s.leer() {
		t.Fatalf("it goes on until it is dark: %q", wie)
	}
	b.imSchlaf = func() {
		if !bytes.Equal(b.letztes().Pix, leerSeite().Bild.Pix) {
			t.Error("it sleeps, and nothing says why")
		}
		if b.tief == 1 {
			tasten <- struct{}{} // the switch, without a cable: it says so on and sleeps again
		} else {
			b.kabel = true
		}
	}
	s.leerSchlafen()
	if b.tief != 2 || b.aus != 1 || s.an || h.akku != 3 {
		t.Errorf("slept %d, radio off %d, Homes heard %d", b.tief, b.aus, h.akku)
	}
	if s.leer() {
		t.Error("it charges, and still counts as empty")
	}
}
