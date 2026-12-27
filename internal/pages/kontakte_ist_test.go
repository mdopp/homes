package pages

import (
	"encoding/base64"
	"image/color"
	"testing"

	"github.com/mdopp/homes/internal/gesichter"
	"github.com/mdopp/homes/internal/immich"
	"github.com/mdopp/homes/internal/immich/immichfake"
)

// istConfig: anna's key; Immich has an unnamed face u1 and Ben with
// faces; anna's own Handy-Kontakte have Mama, whose picture's face Immich
// gave u1, and Tina, whose Ben's; the hourly runs done.
func istConfig(t *testing.T) (StartConfig, *immichfake.Server) {
	t.Helper()
	dav, c := addressBook(t, "x|Xaver||")
	dav.AddPrincipal("anna")
	dav.AddAddressBook("/anna/handy-kontakte/", "Handy-Kontakte")
	fake := immichfake.New("key")
	t.Cleanup(fake.Close)
	fake.Person("u1", "", "1", false, faceJPEG(t, color.RGBA{40, 160, 40, 255}))
	fake.Person("p-ben", "Ben", "1", false, faceJPEG(t, color.RGBA{40, 40, 160, 255}))
	erkannt := map[string]string{}
	for _, k := range []struct {
		uid, name, person string
		c                 color.RGBA
	}{{"m", "Mama", "u1", color.RGBA{200, 40, 40, 255}}, {"t", "Tina", "p-ben", color.RGBA{200, 200, 40, 255}}} {
		b := faceJPEG(t, k.c)
		erkannt[string(b)] = k.person
		dav.Put("/anna/handy-kontakte/"+k.uid+".vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:"+k.uid+"\r\nFN:"+k.name+"\r\nPHOTO;ENCODING=b;TYPE=JPEG:"+base64.StdEncoding.EncodeToString(b)+"\r\nEND:VCARD\r\n")
	}
	fake.Erkennen = func(_ string, jpeg []byte) []string { return []string{erkannt[string(jpeg)]} }
	g := &gesichter.Gesichter{Immich: &immich.Client{URL: fake.URL, Key: "key"}, Kontakte: c, Web: "https://photos.box.test", Dir: t.TempDir()}
	g.Auffrischen(t.Context())
	g.Merke("anna", "anna@box.test")
	g.Abgleichen(t.Context())
	g.Kontaktbilder(t.Context())
	g.Kontaktbilder(t.Context())
	return StartConfig{Contacts: c, Gesichter: g}, fake
}
