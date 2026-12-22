// Package samba hands a person's network-drive password to file-share's
// Samba (laib#296, haus#52). File-share's samba-accounts.sh holds a FIFO
// open in HOMES_SAMBA_DIR; Homes writes one line into it, "set <name>
// <password, base64>" or "clear <name>", and reads back the status file,
// "<name> <unix time the password was set, 0: none>" for each family
// member and admin. The password never touches a disk, an argv or a log:
// it sits in the pipe until samba hands it to smbpasswd on stdin.
//
// A paired phone gets an account of its own the same way, "device <login>
// <id> <password, base64>", and loses it by "forget <id>"; the file devices
// is whose each is, "<id> <login>".
package samba

import (
	"bufio"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mdopp/homes/internal/protokoll"
)

// Dir is file-share's samba-accounts folder as Homes mounts it.
type Dir struct{ Path string }

// FromEnv is HOMES_SAMBA_DIR; nil when unset: no page.
func FromEnv() *Dir {
	if p := os.Getenv("HOMES_SAMBA_DIR"); p != "" {
		return &Dir{Path: p}
	}
	return nil
}

// What can go wrong, in the words the page builds on.
var (
	ErrNoShare     = protokoll.Errorf("no file-share on this box (no status)")
	ErrNotRunning  = protokoll.Errorf("samba is not running (no reader on the FIFO)")
	ErrNotMember   = protokoll.Errorf("not in family or admins")
	ErrPassword    = protokoll.Errorf("password: 8 to 128 characters, one line")
	ErrUnconfirmed = protokoll.Errorf("handed over, but samba did not confirm it")
	ErrNoPhones    = protokoll.Errorf("this file-share gives phones no account (no devices)")
)

// Wait is how long Set and Clear wait for samba's status. A variable for the tests.
var Wait = 10 * time.Second

// MinLen and MaxLen bound a password; the line stays far below PIPE_BUF, so
// it arrives in one piece.
const MinLen, MaxLen = 8, 128

var name = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,31}$`) // as samba-accounts.sh takes them

// Accounts is the status: each member, and since when they have a password
// (zero: none). ErrNoShare without file-share.
func (d *Dir) Accounts() (map[string]time.Time, error) {
	if d == nil {
		return nil, ErrNoShare
	}
	f, err := os.Open(filepath.Join(d.Path, "status"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoShare
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]time.Time{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		n, at, ok := strings.Cut(sc.Text(), " ")
		if !ok || !name.MatchString(n) {
			continue
		}
		var t time.Time
		if s, err := strconv.ParseInt(at, 10, 64); err == nil && s > 0 {
			t = time.Unix(s, 0)
		}
		out[n] = t
	}
	return out, sc.Err()
}

// Mitglieder are the logins in family or admins now, and the admins among
// them, as file-share reads them from LLDAP every five minutes
// (samba-members.py; LLDAP silent, the lists stay as they were). ok is false
// without file-share or before its first look: then nobody knows.
func (d *Dir) Mitglieder() (alle, admins []string, ok bool) {
	if d == nil {
		return nil, nil, false
	}
	m, err := os.ReadFile(filepath.Join(d.Path, "members"))
	a, aerr := os.ReadFile(filepath.Join(d.Path, "admins"))
	alle, admins = strings.Fields(string(m)), strings.Fields(string(a))
	return alle, admins, err == nil && aerr == nil && len(alle) > 0
}

// Fort says login is known to be in neither group (any more); false while
// nobody knows, or for a name the lists cannot hold.
func (d *Dir) Fort(login string) bool {
	login = strings.ToLower(login)
	alle, _, ok := d.Mitglieder()
	return ok && name.MatchString(login) && !slices.Contains(alle, login)
}

// Admins are the admins' logins; ok as Mitglieder's.
func (d *Dir) Admins() ([]string, bool) {
	_, admins, ok := d.Mitglieder()
	return admins, ok
}

// Set gives who a new password and waits until samba says so.
func (d *Dir) Set(who, password string) error {
	if !okPassword(password) {
		return ErrPassword
	}
	since := time.Now().Truncate(time.Second)
	return d.send(who, "set "+who+" "+base64.StdEncoding.EncodeToString([]byte(password)), func(t time.Time) bool { return !t.Before(since) })
}

// Clear takes who's password away, and with it the account.
func (d *Dir) Clear(who string) error {
	return d.send(who, "clear "+who, time.Time.IsZero)
}

// Phones are the phones with an account, id → login; ErrNoPhones when this
// file-share knows none.
func (d *Dir) Phones() (map[string]string, error) {
	if d == nil {
		return nil, ErrNoShare
	}
	b, err := os.ReadFile(filepath.Join(d.Path, "devices"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoPhones
	}
	out := map[string]string{}
	for line := range strings.Lines(string(b)) {
		if id, login, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			out[id] = login
		}
	}
	return out, err
}

var phone = regexp.MustCompile(`^[0-9a-f]{12}$`) // a device's id (devices.Mint), as samba-accounts.sh takes it

// phones lets one phone's change through at a time: the file replaced for
// another phone would else confirm a password samba has not set yet.
var phones sync.Mutex

// SetPhone gives who's phone an account of its own, or its account a new
// password, and says its name.
func (d *Dir) SetPhone(who, id, password string) (string, error) {
	if _, err := d.Phones(); err != nil {
		return "", err
	}
	if !name.MatchString(who) || !phone.MatchString(id) {
		return "", ErrNotMember
	}
	phones.Lock()
	defer phones.Unlock()
	// samba replaces the file after each password it set, so a renewed one shows by the file, not by its text.
	// The old one stays open: another file cannot get its number meanwhile. Its time may be the same.
	old, err := os.Open(filepath.Join(d.Path, "devices"))
	if err != nil {
		return "", err
	}
	defer old.Close()
	before, err := old.Stat()
	if err != nil {
		return "", err
	}
	return "geraet-" + id, d.sendPhone("device "+who+" "+id+" "+base64.StdEncoding.EncodeToString([]byte(password)), func(all map[string]string) bool {
		now, err := os.Stat(old.Name())
		return err == nil && all[id] == who && !os.SameFile(before, now)
	})
}

// ForgetPhone takes a phone's account away; samba ends its open connections.
func (d *Dir) ForgetPhone(id string) error {
	phones.Lock()
	defer phones.Unlock()
	all, err := d.Phones()
	if _, ok := all[id]; !ok || err != nil {
		return err
	}
	return d.sendPhone("forget "+id, func(all map[string]string) bool { _, ok := all[id]; return !ok })
}

func (d *Dir) sendPhone(line string, done func(map[string]string) bool) error {
	if err := d.write(line + "\n"); err != nil {
		return err
	}
	for end := time.Now().Add(Wait); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		all, err := d.Phones()
		if errors.Is(err, ErrNoPhones) {
			return err // file-share is gone: nobody will confirm
		}
		if err == nil && done(all) {
			return nil
		}
	}
	return ErrUnconfirmed
}

func okPassword(p string) bool {
	n := utf8.RuneCountInString(p)
	return utf8.ValidString(p) && n >= MinLen && n <= MaxLen && strings.IndexFunc(p, unicode.IsControl) < 0
}

func (d *Dir) send(who, line string, done func(time.Time) bool) error {
	if !name.MatchString(who) {
		return ErrNotMember
	}
	acc, err := d.Accounts()
	if err != nil {
		return err
	}
	if _, ok := acc[who]; !ok {
		return ErrNotMember
	}
	if err := d.write(line + "\n"); err != nil {
		return err
	}
	for end := time.Now().Add(Wait); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
		if acc, err := d.Accounts(); err == nil {
			if t, ok := acc[who]; ok && done(t) {
				return nil
			}
		}
	}
	return ErrUnconfirmed
}

// write puts the line into the FIFO in one write, never into anything else:
// a plain file where the FIFO belongs would keep the password on disk.
// Non-blocking: no reader (samba down) is an error at once, not a hang.
func (d *Dir) write(line string) error {
	p := filepath.Join(d.Path, "passwords")
	if fi, err := os.Lstat(p); err != nil || fi.Mode()&os.ModeNamedPipe == 0 {
		return ErrNotRunning
	}
	f, err := os.OpenFile(p, os.O_WRONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return ErrNotRunning // ENXIO: nobody reads
	}
	defer f.Close()
	if fi, err := f.Stat(); err != nil || fi.Mode()&os.ModeNamedPipe == 0 {
		return ErrNotRunning
	}
	if _, err := f.Write([]byte(line)); err != nil {
		return ErrNotRunning
	}
	return nil
}
