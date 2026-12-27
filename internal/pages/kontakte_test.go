package pages

import (
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/caldav"
	"github.com/mdopp/homes/internal/caldav/davfake"
)

// addressBook is the household's address book with the cards given as
// "uid|FN|TEL|EMAIL" (empty parts left out).
func addressBook(t *testing.T, cards ...string) (*davfake.Server, *caldav.Client) {
	t.Helper()
	dav, c := calendar(t)
	dav.AddAddressBook("/homes/haushalt-kontakte/", "Haushalt")
	for _, cd := range cards {
		p := strings.Split(cd, "|")
		v := "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:" + p[0] + "\r\nFN:" + p[1] + "\r\n"
		if p[2] != "" {
			v += "TEL:" + p[2] + "\r\n"
		}
		if p[3] != "" {
			v += "EMAIL:" + p[3] + "\r\n"
		}
		dav.Put("/homes/haushalt-kontakte/"+p[0]+".vcf", v+"END:VCARD\r\n")
	}
	return dav, c
}
