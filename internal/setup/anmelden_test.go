package setup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/mdopp/homes/internal/ha"
)

// kueche is a Home Assistant whose oven wants a sign-in at its maker's.
type kueche struct {
	*haus
	folgt []ha.Ablauf // what each answer leads to
	fehlt error
	wo    string // what the appliance announces
	da    bool   // one is connected already
}

func (k *kueche) Adresse(context.Context, string) string { return k.wo }

func (k *kueche) Eintraege(_ context.Context, d string) ([]ha.Eintrag, error) {
	if k.da && d == hausgeraet {
		return []ha.Eintrag{{Stand: "loaded"}}, nil
	}
	return k.haus.Eintraege(context.Background(), d)
}

func (k *kueche) Einrichten(_ context.Context, d string) (ha.Ablauf, error) {
	k.tat("einrichten", d)
	return ha.Ablauf{ID: "a1", Art: "menu", Schritt: "user"}, k.fehlt
}

func (k *kueche) Ablauf(_ context.Context, id string) (ha.Ablauf, error) {
	return ha.Ablauf{ID: id, Art: "form", Schritt: "upload", Dienst: k.funde[0].Dienst}, nil
}

func (k *kueche) Abbrechen(_ context.Context, id string) error {
	k.tat("abbrechen", id)
	k.funde = slices.DeleteFunc(slices.Clone(k.funde), func(f ha.Fund) bool { return f.ID == id })
	return nil
}

func (k *kueche) Weiter(_ context.Context, id string, was map[string]any) (ha.Ablauf, error) {
	b, _ := json.Marshal(was)
	k.tat("weiter", id, string(b))
	if len(k.folgt) == 0 {
		return ha.Ablauf{}, ha.ErrNotFound
	}
	a := k.folgt[0]
	if a.Art == "create_entry" && slices.ContainsFunc(k.funde, func(f ha.Fund) bool { return f.Dienst == hausgeraet }) { // as Home Assistant does
		a = ha.Ablauf{Art: "abort", Grund: "already_in_progress"}
	}
	a.ID, k.folgt = id, k.folgt[1:]
	return a, nil
}

var (
	region = ha.Ablauf{Art: "form", Schritt: "legacy_oauth_region"}
	link   = ha.Ablauf{Art: "form", Schritt: "legacy_oauth_paste", Worte: map[string]any{"authorize_url": "https://maker.test/an"}}
	fertig = ha.Ablauf{Art: "create_entry"}
)

func ofen(t *testing.T, folgt ...ha.Ablauf) (*kueche, *Setup) {
	h, s := neu(t)
	h.funde = []ha.Fund{{ID: "f1", Dienst: "homeconnect_ws", Name: "Marke-MODELL1-0011223344"}, {ID: "f2", Dienst: "home_connect", Name: "Home Connect"}}
	k := &kueche{haus: h, folgt: folgt}
	s.Haus = k
	return k, s
}

func TestAnApplianceIsConnectedByASignInAtItsMaker(t *testing.T) {
	var felder []any
	json.Unmarshal([]byte(`[{"name":"device","selector":{"select":{"options":[{"value":"g1","label":"Ofen"},{"value":"g2","label":"Spüler"}]}}}]`), &felder)
	k, s := ofen(t, region, link, ha.Ablauf{Art: "form", Schritt: "device_select", Felder: felder},
		ha.Ablauf{Art: "form", Schritt: "host", Worte: map[string]any{"host": "ofen.local"}}, fertig)
	j, _, _ := frag(t, s, "GET", "/stand", hier, "admins", "")
	if len(j.Gefunden) != 1 || j.Gefunden[0].Name != "Marke MODELL1" || j.Anmelden != nil {
		t.Fatalf("the way through the maker's cloud beside the one at home, or a serial number: %+v", j.Gefunden)
	}
	if j = tipp(t, s, `{"tun":"verbinden","id":"f1"}`); j.Anmelden == nil || j.Anmelden.Link != "https://maker.test/an" || j.Link != "" {
		t.Fatalf("%+v", j)
	}
	if j, _, _ = frag(t, s, "GET", "/stand", hier, "admins", ""); j.Anmelden == nil {
		t.Error("gone when the person comes back from the maker's page")
	}
	n := len(k.getan)
	if j = tipp(t, s, `{"tun":"anmelden","wert":"https://maker.test/x"}`); len(k.getan) != n || !strings.Contains(j.Satz, "app.home-connect.com") || j.Anmelden == nil {
		t.Errorf("another address: %+v %v", j, k.getan[n:])
	}
	if j = tipp(t, s, `{"tun":"anmelden","wert":" app.home-connect.com/auth/prod?code=c&state=s "}`); j.Anmelden == nil || len(j.Anmelden.Wahl) != 2 || j.Anmelden.Wahl[0].Name != "Ofen" {
		t.Fatalf("%+v", j.Anmelden)
	}
	if j = tipp(t, s, `{"tun":"anmelden","wert":"g1"}`); j.Anmelden == nil || j.Anmelden.Wert != "ofen.local" {
		t.Fatalf("%+v", j.Anmelden)
	}
	if j = tipp(t, s, `{"tun":"anmelden","wert":"192.168.1.77"}`); j.Anmelden != nil || !strings.Contains(j.Satz, "Verbunden") {
		t.Errorf("%+v", j)
	}
	soll := `einrichten homeconnect_ws; abbrechen f1; weiter a1 {"next_step_id":"legacy_oauth_region"}; weiter a1 {"region":"eu"}; weiter a1 {"legacy_redirect_url":"https://app.home-connect.com/auth/prod?code=c\u0026state=s"}; weiter a1 {"device":"g1"}; weiter a1 {"host":"192.168.1.77"}`
	if g := strings.Join(k.getan, "; "); g != soll {
		t.Error(g)
	}
}

func TestASignInThatEndsSaysWhatIsNext(t *testing.T) {
	const an = `{"tun":"anmelden","wert":"hcauth://auth/prod?code=c"}`
	for grund, soll := range map[string]string{"all_setup": "schon verbunden", "oauth_fetch_failed": "noch einmal auf „Verbinden“", "auth_failed": "in der Home-Connect-App neu", "was_anderes": "nicht geklappt"} {
		_, s := ofen(t, region, link, ha.Ablauf{Art: "abort", Grund: grund})
		tipp(t, s, `{"tun":"verbinden","id":"f1"}`)
		if j := tipp(t, s, an); j.Anmelden != nil || !strings.Contains(j.Satz, soll) {
			t.Errorf("%s: %+v", grund, j)
		}
	}
	_, s := ofen(t, region, link) // Home Assistant was restarted meanwhile
	tipp(t, s, `{"tun":"verbinden","id":"f1"}`)
	if j := tipp(t, s, an); j.Anmelden != nil || !strings.Contains(j.Satz, "zu lange") {
		t.Errorf("%+v", j)
	}
	if j := tipp(t, s, an); !strings.Contains(j.Satz, "nicht mehr offen") {
		t.Errorf("none open: %+v", j)
	}
	k, s := ofen(t, region, link, region, link)
	tipp(t, s, `{"tun":"verbinden","id":"f1"}`)
	if tipp(t, s, `{"tun":"verbinden","id":"f1"}`); !strings.Contains(strings.Join(k.getan, "; "), "abbrechen a1; einrichten") {
		t.Error("the first is left open:", k.getan)
	}
	if j := tipp(t, s, `{"tun":"abbrechen"}`); j.Anmelden != nil || k.getan[len(k.getan)-1] != "abbrechen a1" {
		t.Errorf("%+v %v", j, k.getan)
	}
}

func TestAHouseWithoutTheExtensionGoesOnInHomeAssistant(t *testing.T) {
	for _, err := range []error{ha.ErrNotFound, fmt.Errorf("x: %w", &ha.Error{Status: 400})} {
		k, s := ofen(t)
		k.funde, k.fehlt = k.funde[1:], err
		if j := tipp(t, s, `{"tun":"verbinden","id":"f2"}`); j.Link != haGeraete || j.Anmelden != nil {
			t.Errorf("%v: %+v", err, j)
		}
	}
	_, s := ofen(t, ha.Ablauf{Art: "form", Schritt: "etwas_neues"})
	if j := tipp(t, s, `{"tun":"verbinden","id":"f1"}`); j.Link != haGeraete || j.Anmelden != nil {
		t.Errorf("a step Setup does not know: %+v", j)
	}
}

func TestOnlyTheMakersAnswerIsTaken(t *testing.T) {
	for wert, gut := range map[string]bool{
		"https://app.home-connect.com/auth/prod?code=a&state=b": true, "hcauth://auth/prod?code=a&state=b": true,
		"app.home-connect.com/auth/prod?state=b&code=a": true, "https://app.home-connect.com/auth/prod?error=x": false,
		"https://app.home-connect.com.example.org/auth/prod?code=a": false, "http://app.home-connect.com/auth/prod?code=a": false, "code=a": false, "": false,
	} {
		if (kopiert(wert) != "") != gut {
			t.Errorf("%q: %q", wert, kopiert(wert))
		}
	}
}

// Each way it fails has its own sentence, and the log a word and the status: never a code, a key or an appliance.
func TestAFailedSignInSaysWhy(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)
	for roh, soll := range map[string][2]string{
		"State mismatch - please restart the sign-in flow":                         {"früheren Anmeldung", "alte-adresse"},
		"No authorization code found in the pasted URL":                            {"ganz", "ohne-code"},
		"Token request failed (400): {'error': 'invalid_grant', 'hint': 'GEHEIM'}": {"nur kurz", "abgewiesen (400) invalid_grant"},
		"No appliances found on this account":                                      {"kein Gerät", "kein-geraet"},
		"Found appliances, but could not fetch any of their profiles":              {"Schlüssel", "kein-schluessel"},
		"Unauthorized fetching paired appliances (wrong region 'EU'?)":             {"Liste", "keine-liste"},
		"Cannot connect to host GEHEIM":                                            {"nicht geklappt", "oauth_fetch_failed"},
	} {
		buf.Reset()
		satz := gescheitert(ha.Ablauf{Art: "abort", Grund: "oauth_fetch_failed", Worte: map[string]any{"error": roh}})
		if !strings.Contains(satz, soll[0]) || !strings.Contains(buf.String(), soll[1]) || strings.Contains(buf.String(), "GEHEIM") {
			t.Errorf("%s: %s | %s", roh, satz, buf.String())
		}
	}
}

// The find of the appliance is out of the way while its person signs in, also when it is found anew,
// and stays on the page until it is connected.
func TestTheFindDoesNotBlockItsOwnSignIn(t *testing.T) {
	k, s := ofen(t, region, link, fertig)
	tipp(t, s, `{"tun":"verbinden","id":"f1"}`)
	k.funde = append(k.funde, ha.Fund{ID: "f9", Dienst: hausgeraet, Name: "Marke-MODELL1-0011223344"}) // it said again that it is there
	da := func() (n int) {
		j, _, _ := frag(t, s, "GET", "/stand", hier, "admins", "")
		for _, f := range j.Gefunden {
			if f.Name == "Marke MODELL1" {
				n++
			}
		}
		return n
	}
	if da() != 1 {
		t.Error("shown", da(), "times")
	}
	if j := tipp(t, s, `{"tun":"anmelden","wert":"hcauth://auth/prod?code=c"}`); !strings.Contains(j.Satz, "Verbunden") || da() != 0 {
		t.Errorf("%+v, shown %d times", j, da())
	}
	k, s = ofen(t, region, link, ha.Ablauf{Art: "abort", Grund: "oauth_fetch_failed"}, region, link, fertig)
	tipp(t, s, `{"tun":"verbinden","id":"f1"}`)
	tipp(t, s, `{"tun":"anmelden","wert":"hcauth://auth/prod?code=alt"}`)
	if da() != 1 {
		t.Error("gone after a sign-in that failed")
	}
	if j := tipp(t, s, `{"tun":"verbinden","id":"f1"}`); j.Anmelden == nil {
		t.Errorf("a second try: %+v", j)
	}
	if j := tipp(t, s, `{"tun":"ablehnen","id":"f1"}`); j.Anmelden != nil || da() != 0 {
		t.Errorf("hidden: %+v", j)
	}
	_ = k
}

// Nobody types the address of an appliance that says where it is; only when that is wrong too the person is asked.
func TestTheAddressIsTheAppliancesOwn(t *testing.T) {
	wo := ha.Ablauf{Art: "form", Schritt: "host", Worte: map[string]any{"host": "MARKE-MODELL1"}}
	for _, folgt := range [][]ha.Ablauf{{region, link, wo, fertig}, {region, link, wo, wo}} {
		k, s := ofen(t, folgt...)
		k.wo = "192.168.1.9"
		tipp(t, s, `{"tun":"verbinden","id":"f1"}`)
		j := tipp(t, s, `{"tun":"anmelden","wert":"hcauth://auth/prod?code=c"}`)
		if g := strings.Join(k.getan, "; "); !strings.HasSuffix(g, `weiter a1 {"host":"192.168.1.9"}`) {
			t.Error(g)
		}
		if gut := folgt[3].Art == "create_entry"; gut != strings.Contains(j.Satz, "Verbunden") || gut != (j.Anmelden == nil) {
			t.Errorf("%+v", j)
		}
	}
}

func TestTheMakersCloudIsNotOfferedBesideTheDirectWay(t *testing.T) {
	k, s := ofen(t)
	k.funde = k.funde[1:]
	for _, da := range []bool{false, true} {
		k.da = da
		if j, _, _ := frag(t, s, "GET", "/stand", hier, "admins", ""); len(j.Gefunden) == 0 != da {
			t.Errorf("connected %v: %+v", da, j.Gefunden)
		}
	}
}
