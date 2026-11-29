package caldav

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func readOne(t *testing.T, vcf string) Contact {
	t.Helper()
	root, err := Parse(vcf)
	if err != nil {
		t.Fatal(err)
	}
	cs := Contacts(root)
	if len(cs) != 1 {
		t.Fatalf("%d cards", len(cs))
	}
	return cs[0]
}

// Every NICKNAME line is read, each split at its unescaped commas; an escaped comma stays in its nickname.
func TestNicknamesReadEveryLineAndList(t *testing.T) {
	ct := readOne(t, "BEGIN:VCARD\r\nVERSION:4.0\r\nFN:Tom\r\nNICKNAME:Tommy,Der Lange\r\nitem1.NICKNAME:Tom\\, der Große,tommy\r\nNICKNAME: ,\r\nEND:VCARD\r\n")
	if want := []string{"Tommy", "Der Lange", "Tom, der Große"}; !slices.Equal(ct.Nicknames, want) {
		t.Fatalf("%q, want %q", ct.Nicknames, want)
	}
}

// Several nicknames and profiles go out as one NICKNAME line and one X-SOCIALPROFILE each, and come back the same.
func TestNicknamesAndProfileRoundTrip(t *testing.T) {
	in := Contact{Name: "Tom", Nicknames: []string{"Tommy", "Tom, der Große", "x;y\\z"},
		Profile: []Profil{{"steam", "tom_88"}, {"Battle.net", "Tom#1234"}, {"Mein Server", "t.o.m"}, {"", "ohne"}}}
	vcf := in.VCF(time.Now())
	if strings.Count(vcf, "NICKNAME") != 1 || !strings.Contains(vcf, `NICKNAME:Tommy,Tom\, der Große,x\;y\\z`) {
		t.Fatalf("nicknames:\n%s", vcf)
	}
	for _, l := range []string{"X-SOCIALPROFILE;TYPE=Steam:tom_88", "X-SOCIALPROFILE;TYPE=Battle.net:Tom#1234", "X-SOCIALPROFILE;TYPE=Mein Server:t.o.m", "X-SOCIALPROFILE:ohne"} {
		if !strings.Contains(vcf, l+"\r\n") {
			t.Fatalf("no %q:\n%s", l, vcf)
		}
	}
	got := readOne(t, vcf)
	if !slices.Equal(got.Nicknames, in.Nicknames) {
		t.Fatalf("nicknames %q", got.Nicknames)
	}
	want := []Profil{{"Steam", "tom_88"}, {"Battle.net", "Tom#1234"}, {"Mein Server", "t.o.m"}, {"", "ohne"}}
	if !slices.Equal(got.Profile, want) {
		t.Fatalf("profile %q", got.Profile)
	}
}

// Both forms are read: Apple's X-SOCIALPROFILE with X-USER, IMPP by X-SERVICE-TYPE or its scheme; one profile twice is one.
func TestProfileReadsBothForms(t *testing.T) {
	ct := readOne(t, "BEGIN:VCARD\r\nVERSION:3.0\r\nFN:A\r\n"+
		"X-SOCIALPROFILE;type=twitter;x-user=anna:http://twitter.com/anna\r\n"+
		"X-SOCIALPROFILE;TYPE=discord:anna.b\r\n"+
		"IMPP;X-SERVICE-TYPE=Skype:skype:anna.live\r\n"+
		"IMPP:xmpp:anna@example.org\r\n"+
		"IMPP;TYPE=home:sip:anna%40sip.example\r\n"+
		"x-socialprofile;TYPE=Discord:ANNA.B\r\n"+
		"END:VCARD\r\n")
	want := []Profil{{"Twitter", "anna"}, {"Discord", "anna.b"}, {"Skype", "anna.live"}, {"XMPP", "anna@example.org"}, {"SIP", "anna@sip.example"}}
	if !slices.Equal(ct.Profile, want) {
		t.Fatalf("%q", ct.Profile)
	}
}

// A platform or a name cannot add a parameter or a property: what would end one goes.
func TestProfileInjection(t *testing.T) {
	ct := Contact{Name: "x", Nicknames: []string{"a\r\nEND:VCARD"}, Profile: []Profil{{"st\"eam;X-EVIL=1:z", "n\nNOTE:z"}, {"a\r\nNOTE:q", "b"}}}
	vcf := ct.VCF(time.Now())
	lines := strings.Split(strings.TrimSuffix(vcf, "\r\n"), "\r\n")
	for i, l := range lines {
		if strings.HasPrefix(l, "NOTE") || strings.Contains(l, "X-EVIL=") || strings.HasPrefix(l, "END:VCARD") && i != len(lines)-1 {
			t.Fatalf("injected %q:\n%s", l, vcf)
		}
	}
	got := readOne(t, vcf)
	if len(got.Profile) != 2 || got.Profile[0].Name != "n NOTE:z" || got.Profile[1].Plattform != "a NOTE q" || got.Nicknames[0] != "a END:VCARD" {
		t.Fatalf("%+v", got)
	}
}

// A nickname or profile taken in, or out, changes only its own value; the card's other lines stay.
func TestCorrectedNicknameAndProfile(t *testing.T) {
	card := "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:k1\r\nFN:Tom\r\nNICKNAME:Tommy,Lange\r\nIMPP:xmpp:tom@example.org\r\nX-SOCIALPROFILE;TYPE=steam:tom_88\r\nX-ABC:keep\r\nEND:VCARD\r\n"
	got, done := Corrected(card, "k1", []Korrektur{
		{Prop: "NICKNAME", Alt: "lange"}, {Prop: "NICKNAME", Neu: "Tom, der Große"}, {Prop: "NICKNAME", Neu: "tommy"},
		{Prop: "X-SOCIALPROFILE", Alt: "TOM_88", Art: "Steam"}, {Prop: "X-SOCIALPROFILE", Neu: "Tom#1234", Art: "Battle.net"},
		{Prop: "X-SOCIALPROFILE", Neu: "tom@example.org", Art: "xmpp"},
	}, "20261129T100000Z")
	if slices.Contains(done, false) {
		t.Fatalf("done %v:\n%s", done, got)
	}
	ct := readOne(t, got)
	if !slices.Equal(ct.Nicknames, []string{"Tommy", "Tom, der Große"}) {
		t.Fatalf("nicknames %q\n%s", ct.Nicknames, got)
	}
	if want := []Profil{{"XMPP", "tom@example.org"}, {"Battle.net", "Tom#1234"}}; !slices.Equal(ct.Profile, want) {
		t.Fatalf("profile %q\n%s", ct.Profile, got)
	}
	if !strings.Contains(got, "X-ABC:keep\r\n") || !strings.Contains(got, "IMPP:xmpp:tom@example.org\r\n") {
		t.Fatalf("other lines:\n%s", got)
	}
	got, _ = Corrected(got, "k1", []Korrektur{{Prop: "NICKNAME", Alt: "Tommy"}, {Prop: "NICKNAME", Alt: "Tom, der Große"}, {Prop: "X-SOCIALPROFILE", Alt: "tom@example.org", Art: "XMPP"}}, "20261129T100001Z")
	if strings.Contains(got, "NICKNAME") || strings.Contains(got, "IMPP") {
		t.Fatalf("not taken away:\n%s", got)
	}
}
