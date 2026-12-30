package pages

import "testing"

// Ein fast leeres Display bittet ums Laden, ein volles sagt nur, wie voll es ist.
func TestAkkuWort(t *testing.T) {
	for p, will := range map[int]string{100: "Dieses Display: 100 % geladen", 21: "Dieses Display: 21 % geladen", 20: "Dieses Display: 20 %, bitte laden", 1: "Dieses Display: 1 %, bitte laden"} {
		if s := akkuWort(p); s != will {
			t.Errorf("%d: %s", p, s)
		}
	}
}
