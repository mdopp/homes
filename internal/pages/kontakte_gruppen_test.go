package pages

import (
	"strings"
	"testing"
)

// gruppenCfg is kennenCfg with groups that overlap (owner 2026-11-30: „Gruppen … mergen/splitten“):
// Renegades {Ginten, Thomas, Uwe}, TFC {Ginten, Vera}, TFC ORGA {Ginten}, Kita {Thomas}; „My
// Contacts“, the phone's own, on several. Ben's book has one group of his own.
func gruppenCfg(t *testing.T) StartConfig {
	cfg, dav := pruefenCfg(t)
	for name, card := range map[string]string{
		"gi": "UID:gi\r\nFN:Alexander Ginten\r\nN:Ginten;Alexander;;;Torwart\r\nCATEGORIES:Renegades,TFC,TFC ORGA,My Contacts\r\n",
		"t":  "UID:t\r\nFN:Thomas Kita\r\nN:Kita;Thomas;;;\r\nCATEGORIES:Kita,renegades\r\n",
		"u":  "UID:u\r\nFN:Uwe Ufer\r\nCATEGORIES:Renegades,My Contacts\r\n",
		"v":  "UID:v\r\nFN:Vera Vogel\r\nCATEGORIES:TFC\r\n",
		"b":  "UID:b\r\nFN:Björn Beispiel\r\nN:Beispiel;Björn;;;\r\n",
	} {
		dav.Put("/anna/handy-kontakte/"+name+".vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\n"+card+"END:VCARD\r\n")
	}
	dav.AddAddressBook("/ben/handy-kontakte/", "Handy-Kontakte")
	dav.Put("/ben/handy-kontakte/x.vcf", "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:x\r\nFN:Xaver\r\nCATEGORIES:Bens Chor\r\nEND:VCARD\r\n")
	dav.AddAddressBook("/carla/handy-kontakte/", "Handy-Kontakte")
	return cfg
}

// gruppenWartet are wer's group changes waiting for the phone, uid: vorher>nachher, …, one card per answer.
func gruppenWartet(cfg StartConfig, wer string) string {
	var out []string
	for _, f := range cfg.Antworten.FuersHandy(wer) {
		var as []string
		for _, a := range f.Aenderungen {
			as = append(as, a.Vorher+">"+a.Nachher)
		}
		out = append(out, f.UID+": "+strings.Join(as, ", "))
	}
	return strings.Join(out, " | ")
}
