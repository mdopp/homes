package pages

import (
	"testing"
	"time"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
	"github.com/mdopp/homes/internal/familie"
)

// A household with Anna's card (her address) and a Thomas Roth; Anna's
// phone has a Thomas Roth without a number, and her book „Familie“ one
// card for him: Homes asks Anna „Bist das du?“ and whether the two Thomas
// are one.
func werIstWerConfig(t *testing.T) (StartConfig, *davfake.Server) {
	t.Helper()
	dav := davfake.New("homes", "pw")
	t.Cleanup(dav.Close)
	for _, b := range []string{"/homes/haushalt-kontakte/", "/anna/handy-kontakte/", "/ben/handy-kontakte/"} {
		dav.AddAddressBook(b, "Kontakte")
	}
	for _, p := range []string{"anna", "ben", "carla"} {
		dav.AddPrincipal(p)
	}
	v := func(uid, fn, extra string) string {
		return "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:" + uid + "\r\nFN:" + fn + "\r\n" + extra + "END:VCARD\r\n"
	}
	dav.Put("/homes/haushalt-kontakte/h-anna.vcf", v("h-anna", "Anna Roth", "EMAIL:anna@box.test\r\n"))
	dav.Put("/homes/haushalt-kontakte/h-t.vcf", v("h-t", "Thomas Roth", "TEL;TYPE=CELL:0151 1234567\r\nADR:;;Hauptstr. 1;Ulm;;;\r\n"))
	dav.Put("/anna/handy-kontakte/p-t.vcf", v("p-t", "Thomas Roth", ""))
	dav.AddAddressBook("/anna/privat-familie/", "Familie")
	dav.Put("/anna/privat-familie/t.vcf", "BEGIN:VCARD\r\nVERSION:4.0\r\nUID:urn:uuid:t\r\nFN:Thomas Roth\r\nX-HOMES-KARTE:handy/p-t\r\nEND:VCARD\r\n")
	dav.Put("/ben/handy-kontakte/b.vcf", v("b", "Thomas Roth", ""))
	c := &caldav.Client{URL: dav.URL, User: "homes", Password: "pw", Loc: time.UTC}
	return StartConfig{Contacts: c, Familie: &familie.Familie{Dav: c, Dir: t.TempDir()}}, dav
}
