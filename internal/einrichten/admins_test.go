package einrichten

import (
	"testing"
	"time"
)

// An admin is who the household's list names now; without one, who was an
// admin on a page in the last 14 days, across a restart too.
func TestAdminsLapse(t *testing.T) {
	dir, now := t.TempDir(), time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	open := func() *Quellen {
		a := OpenAdmins(dir)
		a.Now = func() time.Time { return now }
		return &Quellen{Admins: a}
	}
	q := open()
	q.SahAdmin("anna", true)
	q.SahAdmin("ben", false)
	if !q.IstAdmin("anna") || q.IstAdmin("ben") {
		t.Fatal("as last seen")
	}
	now = now.Add(13 * 24 * time.Hour)
	if q = open(); !q.IstAdmin("anna") {
		t.Error("lapsed within 14 days")
	}
	q.SahAdmin("anna", true) // a visit counts anew
	now = now.Add(13 * 24 * time.Hour)
	if !q.IstAdmin("anna") {
		t.Error("the later visit did not count")
	}
	now = now.Add(2 * 24 * time.Hour)
	if q.IstAdmin("anna") || len(q.AdminListe()) != 0 {
		t.Error("an admin not seen for 15 days still is one")
	}
	q.SahAdmin("anna", true)
	q.SahAdmin("anna", false)
	if q.IstAdmin("anna") {
		t.Error("seen without admins, still one")
	}
	q.SahAdmin("anna", true)
	ok := true
	q.Admins.Liste = func() ([]string, bool) { return []string{"carola"}, ok }
	if q.IstAdmin("anna") || !q.IstAdmin("Carola") {
		t.Error("the household's list is not what counts")
	}
	if ok = false; !q.IstAdmin("anna") {
		t.Error("without the list, the visit counts")
	}
}
