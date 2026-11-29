package caldav

import "testing"

// Über is read in the Homes app's form, Android's export and Apple's; the Zusatz is N's fifth part.
func TestKennenGelesen(t *testing.T) {
	for in, want := range map[string]string{
		"RELATED;TYPE=x-referred-by;VALUE=text:Björn Beispiel\r\n":                    "Björn Beispiel",
		"RELATED;TYPE=friend;VALUE=text:Eva\r\nRELATED;TYPE=X-REFERRED-BY:Björn\r\n":  "Björn",
		"X-ANDROID-CUSTOM:vnd.android.cursor.item/relation;Björn;11;;;;;;;;;;;;;\r\n": "Björn",
		"X-ANDROID-CUSTOM:vnd.android.cursor.item/relation;Eva;6;;;;;;;;;;;;;\r\n":    "",
		"X-ANDROID-CUSTOM:vnd.android.cursor.item/relation;Anna;13;;;;;;;;;;;;;\r\n":  "", // 13 is TYPE_SISTER, not „referred by“
		"item2.X-ABRELATEDNAMES:Björn\r\nitem2.X-ABLabel:referred by\r\n":             "Björn",
		"item2.X-ABRELATEDNAMES:Eva\r\nitem2.X-ABLabel:_$!<Friend>!$_\r\n":            "",
		"RELATED;TYPE=x-referred-by:urn:uuid:1234\r\n":                                "",
	} {
		ct := readOne(t, "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:Tom\r\nN:Müller;Thomas;;;Kita\r\n"+in+"END:VCARD\r\n")
		if ct.Ueber != want || ct.Suffix != "Kita" || ct.Family != "Müller" {
			t.Errorf("%q: Ueber %q Suffix %q, want %q", in, ct.Ueber, ct.Suffix, want)
		}
	}
}
