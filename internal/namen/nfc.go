package namen

import (
	"strings"
	"unicode/utf8"
)

// NFC is s with a Latin letter and a combining mark after it composed into the one letter
// (field bug 2026-11-30: „Björn“ typed on one phone is „Björn“ on another): Unicode's NFC
// for the letters of names in Latin script, the composites of A–Z with grave, acute, circumflex,
// tilde, macron, breve, dot, diaeresis, ring, double acute, caron, cedilla and ogonek. Homes has
// no dependency outside the standard library, so this is the table, not golang.org/x/text; a
// mark it does not know stays as it is (the app's java.text.Normalizer is full NFC, and the
// golden vectors in kontaktantwort/testdata hold both to the names the household has).
func NFC(s string) string {
	if !strings.ContainsFunc(s, func(r rune) bool { return zusammen[r] != "" }) {
		return s
	}
	var b strings.Builder
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		if i+1 < len(rs) {
			if c := zusammengesetzt(rs[i], rs[i+1]); c != 0 {
				b.WriteRune(c)
				i++
				continue
			}
		}
		b.WriteRune(rs[i])
	}
	return b.String()
}

// zusammengesetzt is base with mark as one letter; 0 when NFC has none for it here.
func zusammengesetzt(base, mark rune) rune {
	t := zusammen[mark]
	for i := 0; i < len(t); {
		b, n := utf8.DecodeRuneInString(t[i:])
		c, m := utf8.DecodeRuneInString(t[i+n:])
		if b == base {
			return c
		}
		i += n + m
	}
	return 0
}

// zusammen is, per combining mark, the pairs of a base letter and its composite.
var zusammen = map[rune]string{
	0x300: "AÀEÈIÌNǸOÒUÙWẀYỲaàeèiìnǹoòuùwẁyỳ",
	0x301: "AÁCĆEÉGǴIÍKḰLĹMḾNŃOÓPṔRŔSŚUÚWẂYÝZŹaácćeégǵiíkḱlĺmḿnńoópṕrŕsśuúwẃyýzź",
	0x302: "AÂCĈEÊGĜHĤIÎJĴOÔSŜUÛWŴYŶZẐaâcĉeêgĝhĥiîjĵoôsŝuûwŵyŷzẑ",
	0x303: "AÃEẼIĨNÑOÕUŨVṼYỸaãeẽiĩnñoõuũvṽyỹ",
	0x304: "AĀEĒGḠIĪOŌUŪYȲaāeēgḡiīoōuūyȳ",
	0x306: "AĂEĔGĞIĬOŎUŬaăeĕgğiĭoŏuŭ",
	0x307: "AȦBḂCĊDḊEĖFḞGĠHḢIİMṀNṄOȮPṖRṘSṠTṪWẆXẊYẎZŻaȧbḃcċdḋeėfḟgġhḣmṁnṅoȯpṗrṙsṡtṫwẇxẋyẏzż",
	0x308: "AÄEËHḦIÏOÖUÜWẄXẌYŸaäeëhḧiïoötẗuüwẅxẍyÿ",
	0x30A: "AÅUŮaåuůwẘyẙ",
	0x30B: "OŐUŰoőuű",
	0x30C: "AǍCČDĎEĚGǦHȞIǏKǨLĽNŇOǑRŘSŠTŤUǓZŽaǎcčdďeěgǧhȟiǐjǰkǩlľnňoǒrřsštťuǔzž",
	0x327: "CÇDḐEȨGĢHḨKĶLĻNŅRŖSŞTŢcçdḑeȩgģhḩkķlļnņrŗsştţ",
	0x328: "AĄEĘIĮOǪUŲaąeęiįoǫuų",
}

// Form is a name as two are compared before one is written over (field bug 2026-11-30): NFC,
// trimmed, every run of spaces one; case and punctuation stay, as they are the name.
func Form(s string) string { return strings.Join(strings.Fields(NFC(s)), " ") }
