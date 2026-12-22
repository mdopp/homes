package samba

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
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
