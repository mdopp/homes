package pages

import (
	"fmt"
	"html"
	"strings"

	"rsc.io/qr"
)

// qrBild draws text as a QR code, always dark on light with its quiet border,
// as cameras want it; "" when it does not fit.
func qrBild(text, name string) string {
	c, err := qr.Encode(text, qr.M)
	if err != nil {
		return ""
	}
	const rand = 4
	var p strings.Builder
	for y := range c.Size {
		for x := range c.Size {
			if c.Black(x, y) {
				fmt.Fprintf(&p, "M%d %dh1v1h-1z", x+rand, y+rand)
			}
		}
	}
	n := c.Size + 2*rand
	return fmt.Sprintf(`<svg role=img aria-label="%s" viewBox="0 0 %d %d" shape-rendering=crispEdges><path fill=white d="M0 0h%dv%dH0z"/><path fill=black d="%s"/></svg>`,
		html.EscapeString(name), n, n, n, n, p.String())
}
