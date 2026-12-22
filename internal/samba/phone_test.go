package samba

import (
	"bufio"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/mdopp/homes/internal/samba/sambafake"
)

const handy = "0a1b2c3d4e5f"

func TestAPhoneGetsAndLosesItsOwnAccount(t *testing.T) {
	fs := sambafake.New(t, map[string]int64{"anna": 0}, true)
	d := &Dir{Path: fs.Dir}
	for _, pw := range []string{"eins", "zwei"} { // the second renews it
		konto, err := d.SetPhone("anna", handy, pw)
		if err != nil || konto != "geraet-"+handy {
			t.Fatalf("%q %v", konto, err)
		}
		if got := <-fs.Lines; got != "device anna "+handy+" "+base64.StdEncoding.EncodeToString([]byte(pw)) {
			t.Fatalf("the line file-share reads: %q", got)
		}
	}
	if all, err := d.Phones(); err != nil || len(all) != 1 || all[handy] != "anna" {
		t.Fatalf("%v %v", all, err)
	}
	if err := d.ForgetPhone(handy); err != nil || <-fs.Lines != "forget "+handy {
		t.Fatalf("forget: %v", err)
	}
	if err := d.ForgetPhone(handy); err != nil { // gone already: nothing to say
		t.Fatal(err)
	}
	for _, bad := range [][2]string{{"Anna B", handy}, {"anna", "../x"}, {"anna", handy + "0"}, {"anna", ""}} {
		if _, err := d.SetPhone(bad[0], bad[1], "pw"); !errors.Is(err, ErrNotMember) {
			t.Errorf("%v: %v", bad, err)
		}
	}
	fs.NoLine(t)
}

func TestAPhonesAccountThatDoesNotCome(t *testing.T) {
	defer func(w time.Duration) { Wait = w }(Wait)
	Wait = 300 * time.Millisecond
	fs := sambafake.New(t, nil, false)
	if _, err := (&Dir{Path: fs.Dir}).SetPhone("anna", handy, "pw"); !errors.Is(err, ErrUnconfirmed) {
		t.Errorf("read, never confirmed: %v", err)
	}
	os.Remove(filepath.Join(fs.Dir, "devices"))
	<-fs.Lines
	if _, err := (&Dir{Path: fs.Dir}).SetPhone("anna", handy, "pw"); !errors.Is(err, ErrNoPhones) {
		t.Errorf("a file-share from before: %v", err)
	}
	fs.NoLine(t)
}

// A renewed password shows although the file has the same text, size and time; a second phone's change
// does not confirm the first one's.
func TestAPhonesChangeIsSeenByTheFileNotByItsTime(t *testing.T) {
	defer func(w time.Duration) { Wait = w }(Wait)
	Wait = 2 * time.Second
	dir := t.TempDir()
	same := time.Unix(1_800_000_000, 0)
	write := func(text string) { // as samba-accounts.sh: a new file moved over the old one
		tmp := filepath.Join(dir, "devices.tmp")
		os.WriteFile(tmp, []byte(text), 0o644)
		os.Chtimes(tmp, same, same)
		os.Rename(tmp, filepath.Join(dir, "devices"))
	}
	const other = "ffeeddccbbaa"
	text := handy + " anna\n" + other + " ben\n"
	write(text)
	if err := syscall.Mkfifo(filepath.Join(dir, "passwords"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(dir, "passwords"), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines := bufio.NewScanner(f)
	var set atomic.Int32
	go func() {
		for lines.Scan() {
			time.Sleep(150 * time.Millisecond) // smbpasswd at work
			set.Add(1)
			write(text)
		}
	}()
	var both sync.WaitGroup
	for id, who := range map[string]string{handy: "anna", other: "ben"} {
		both.Go(func() {
			if _, err := (&Dir{Path: dir}).SetPhone(who, id, "pw"); err != nil {
				t.Errorf("%s: %v", who, err)
			}
		})
	}
	both.Wait()
	if n := set.Load(); n != 2 {
		t.Errorf("both confirmed after %d passwords were set", n)
	}
	(&Dir{Path: dir}).SetPhone("anna", handy, "pw")
	if n := set.Load(); n != 3 {
		t.Errorf("confirmed after %d", n)
	}
}
