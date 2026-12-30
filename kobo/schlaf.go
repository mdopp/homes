package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// With the radio off alone the battery of 2011 was empty within hours (owner
// 2026-12-30: „Die geht sehr schnell leer“): a player at rest sleeps as a
// whole. Then only its switch wakes it, no finger. The order is KOReader's,
// which this make has slept with for years: radio off, state-extended, 2 s,
// mem; after waking state-extended back.
const (
	zustandWeit = "/sys/power/state-extended"
	zustand     = "/sys/power/state"
	modulePfd   = "/proc/modules"
	funkStrom   = 208 // CM_WIFI_CTRL of /dev/ntx_io
)

func schreib(pfad, was string) error { return os.WriteFile(pfad, []byte(was), 0o600) }

// schlafen comes back when the Kobo woke up; false: it would not sleep.
func (k *kobo) schlafen() bool {
	k.funkWeg()
	if err := schreib(zustandWeit, "1"); err != nil {
		k.sagt("sleep: %v", err)
		return false
	}
	time.Sleep(2 * time.Second)
	syscall.Sync()
	uhr, wand := rtc(), time.Now()
	err := schreib(zustand, "mem")
	schreib(zustandWeit, "0")
	time.Sleep(100 * time.Millisecond)
	schirme, _ := filepath.Glob("/sys/devices/virtual/input/input*/neocmd")
	for _, p := range schirme {
		schreib(p, "a") // the touch panel wakes too
	}
	lang := rtc() - uhr
	if !uhrLief(uhr, lang, time.Now().Round(0).Sub(wand.Round(0))) {
		k.leihe = leihe{} // nobody knows how long the address was lent since
	}
	k.sagt("slept %d s: %v", lang, err)
	return err == nil
}

// rtc is the clock that goes on while the Kobo sleeps, in seconds; 0: it has none.
func rtc() int64 {
	raw, _ := os.ReadFile("/sys/class/rtc/rtc0/since_epoch")
	n, _ := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
	return n
}

// uhrLief says whether the clock the program goes by moved on with the other one.
func uhrLief(rtc, lang int64, wand time.Duration) bool {
	ab := wand - time.Duration(lang)*time.Second
	return rtc > 0 && ab.Abs() < 5*time.Second
}

func geladen(modul string) bool {
	raw, _ := os.ReadFile(modulePfd)
	return strings.HasPrefix(string(raw), modul+" ") || strings.Contains(string(raw), "\n"+modul+" ")
}

func umgebung(name, sonst string) string {
	if s := os.Getenv(name); s != "" {
		return s
	}
	return sonst
}

const funkSchalter = "sdio_wifi_pwr" // some makes switch the radio's power with a module

func funkModul() string { return umgebung("WIFI_MODULE", "ar6000") }

// funkWeg takes the radio's driver out: with it in place the kernel may hang asleep.
func (k *kobo) funkWeg() {
	for _, m := range []string{funkModul(), funkSchalter} {
		if geladen(m) {
			time.Sleep(250 * time.Millisecond)
			exec.Command("rmmod", m).Run()
		}
	}
	k.funk(0)
	k.ohneFunk = true
}

// funkHer puts it back, faster than the script, which waits 2 s for it.
func (k *kobo) funkHer() {
	if !k.ohneFunk {
		return
	}
	k.ohneFunk = false
	k.funk(1)
	ort := "/drivers/" + umgebung("PLATFORM", "freescale") + "/wifi/"
	for _, m := range []string{funkSchalter, funkModul()} {
		if _, err := os.Stat(ort + m + ".ko"); err == nil && !geladen(m) {
			time.Sleep(250 * time.Millisecond)
			exec.Command("insmod", ort+m+".ko").Run()
		}
	}
	for range 30 {
		if _, err := os.Stat("/sys/class/net/" + schnittstelle()); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond)
}

// funk switches the radio's power, where no module does.
func (k *kobo) funk(an uintptr) {
	fd, err := syscall.Open("/dev/ntx_io", syscall.O_RDWR, 0)
	if err != nil {
		return
	}
	defer syscall.Close(fd)
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), funkStrom, an); e != 0 {
		k.sagt("the radio's power %d: %v", an, e)
	}
}
