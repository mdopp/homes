package pages

import "testing"

// Apps (owner 2026-12-09, laib Ablauf L-164): the gear's row „Apps“ opens
// Laib's list on its own name, for the owner, another person and an admin
// alike; nobody signed in sees none (the list asks for the login anyway),
// and a box without the list has no row.
func TestStartAppsTilePerViewer(t *testing.T) {
	cfg := StartConfig{AppsURL: "https://apps.box.test"}
	for _, v := range []struct{ user, groups string }{{"anna", "family"}, {"ben", "family"}, {"admin", "family,admins"}} {
		_, body, _ := familyPageAs(t, Zahnrad, cfg, "GET", ZahnradPath, v.user, v.groups)
		mustContain(t, body, `href="https://apps.box.test/"`, ">Apps<")
	}
	_, body, _ := familyPageAs(t, Zahnrad, cfg, "GET", ZahnradPath, "", "")
	mustNotContain(t, body, "apps.box.test")
	_, body, _ = familyPageAs(t, Zahnrad, StartConfig{}, "GET", ZahnradPath, "anna", "family")
	mustNotContain(t, body, ">Apps<", "/apps")
}
