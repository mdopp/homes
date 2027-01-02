package setup

import (
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/ha"
)

// What the house has already is named as somebody knows it, with what the find would add.
func TestAFindSaysWhatIsThereAlready(t *testing.T) {
	h, s := neu(t)
	h.da = []ha.Da{
		{Namen: []string{"EPSON"}, Dienste: []string{"ipp"}},
		{Namen: []string{"EPSON WF-3540 Series"}, Raum: "az", Dienste: []string{"ipp"}},
		{Namen: []string{"FRITZ!Box 5690 Pro"}, Dienste: []string{"fritzbox"}},
		{Namen: []string{"Soundbar", "Bar 300"}, Raum: "bad", Dienste: []string{"cast", "music_assistant"}},
		{Namen: []string{"Plug P110"}, Dienste: []string{"tplink"}},
	}
	for _, x := range []struct {
		dienst, name, heisst, da, neu string
	}{
		{"ipp", "Epson WF-3540 (über die Box) @ server", "Epson WF-3540 (über die Box)", "EPSON WF-3540 Series/Arbeitszimmer", "Nichts."},
		{"fritz", "5690 Pro", "5690 Pro", "FRITZ!Box 5690 Pro/", "WLAN"},
		{"apple_tv", "Soundbar", "Soundbar", "Soundbar/Bad", "AirPlay"},
		{"bluetooth", "hci0 (00:11:22:33:44:55)", "Bluetooth der Box", "", ""},
		{"home_connect", "", "Home Connect", "", ""},
		{"fritz", "7590", "7590", "", ""},
		{"tplink", "Plug P110", "Plug P110", "", ""}, // a second one like the first
		{"ganz_neu", "", "Ganz neu", "", ""},
	} {
		h.funde = []ha.Fund{{ID: "f1", Dienst: x.dienst, Name: x.name}}
		j, c, b := frag(t, s, "GET", "/stand", hier, "admins", "")
		if c != 200 || len(j.Gefunden) != 1 {
			t.Fatal(c, b)
		}
		f, namen := j.Gefunden[0], []string{}
		for _, d := range f.Da {
			namen = append(namen, d.Name+"/"+d.Raum)
			if d.Was == "" {
				t.Errorf("%s: not said what %s does", x.dienst, d.Name)
			}
		}
		if f.Name != x.heisst || f.Was == "" || strings.Join(namen, " ") != x.da || !strings.Contains(f.Neu, x.neu) || (x.da == "") != (f.Neu == "") {
			t.Errorf("%+v: %+v", x, f)
		}
	}
}
