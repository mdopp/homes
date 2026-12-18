// Package qr draws a QR code (ISO/IEC 18004) as an inline SVG: a guest's
// invitation link on the Box page, for a phone camera (homes ADR 0007).
// Only what that needs: byte mode, error correction level M, versions 1
// to 10 (up to 213 bytes), the mask with the lowest penalty. Standard
// library only (scripts/loc.sh: shared); no script, nothing loaded.
package qr

import (
	"errors"
	"strconv"
	"strings"
)

// ErrZuLang is a text longer than version 10 holds at level M.
var ErrZuLang = errors.New("qr: text too long")

// block is one version's level-M layout: error correction codewords per
// block, and the blocks' data codewords (one group, or two).
type block struct {
	ec    int
	daten []int
}

// stufeM are versions 1–10 at level M (ISO/IEC 18004 table 9).
var stufeM = [11]block{{}, {10, []int{16}}, {16, []int{28}}, {26, []int{44}}, {18, []int{32, 32}}, {24, []int{43, 43}},
	{16, []int{27, 27, 27, 27}}, {18, []int{31, 31, 31, 31}}, {22, []int{38, 38, 39, 39}}, {22, []int{36, 36, 36, 37, 37}}, {26, []int{43, 43, 43, 43, 44}}}

// ausrichtung are the alignment patterns' centres per version.
var ausrichtung = [11][]int{{}, {}, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34}, {6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50}}

// Code is one QR code's modules, row by row; true is dark.
type Code struct {
	Size    int
	modul   [][]bool
	fest    [][]bool // a function pattern's module, never masked
	version int
}

// Neu encodes text in the smallest version that holds it.
func Neu(text string) (*Code, error) {
	for v := 1; v <= 10; v++ {
		if kap := sum(stufeM[v].daten); len(text)+2+v/10 <= kap {
			c := &Code{version: v, Size: 4*v + 17}
			c.zeichnen(codewoerter([]byte(text), v))
			return c, nil
		}
	}
	return nil, ErrZuLang
}

func sum(xs []int) int {
	n := 0
	for _, x := range xs {
		n += x
	}
	return n
}

// codewoerter are the data in byte mode, padded, each block's error
// correction after them, interleaved as the symbol carries them.
func codewoerter(data []byte, v int) []byte {
	var bits []bool
	put := func(val, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, val>>i&1 == 1)
		}
	}
	put(4, 4) // byte mode
	put(len(data), map[bool]int{true: 16, false: 8}[v >= 10])
	for _, b := range data {
		put(int(b), 8)
	}
	kap := sum(stufeM[v].daten) * 8
	put(0, min(4, kap-len(bits)))
	put(0, (8-len(bits)%8)%8)
	for pad := 0xEC; len(bits) < kap; pad ^= 0xEC ^ 0x11 {
		put(pad, 8)
	}
	all := make([]byte, len(bits)/8)
	for i, b := range bits {
		if b {
			all[i/8] |= 0x80 >> (i % 8)
		}
	}
	l := stufeM[v]
	teiler := rsTeiler(l.ec)
	var bloecke, ecs [][]byte
	for _, n := range l.daten {
		bloecke, all = append(bloecke, all[:n]), all[n:]
		ecs = append(ecs, rsRest(bloecke[len(bloecke)-1], teiler))
	}
	var out []byte
	for i := range l.daten[len(l.daten)-1] {
		for _, b := range bloecke {
			if i < len(b) {
				out = append(out, b[i])
			}
		}
	}
	for i := range l.ec {
		for _, e := range ecs {
			out = append(out, e[i])
		}
	}
	return out
}

// gfMal multiplies in GF(256) modulo x⁸+x⁴+x³+x²+1.
func gfMal(x, y byte) byte {
	var z int
	for i := 7; i >= 0; i-- {
		z = z<<1 ^ (z>>7)*0x11D
		z ^= int(y>>i&1) * int(x)
	}
	return byte(z)
}

// rsTeiler is the Reed–Solomon generator polynomial of degree n, its leading 1 left out.
func rsTeiler(n int) []byte {
	out := make([]byte, n)
	out[n-1] = 1
	root := byte(1)
	for range n {
		for j := range out {
			out[j] = gfMal(out[j], root)
			if j+1 < n {
				out[j] ^= out[j+1]
			}
		}
		root = gfMal(root, 2)
	}
	return out
}

// rsRest is data's error correction: the remainder by teiler.
func rsRest(data, teiler []byte) []byte {
	out := make([]byte, len(teiler))
	for _, b := range data {
		f := b ^ out[0]
		copy(out, out[1:])
		out[len(out)-1] = 0
		for i, t := range teiler {
			out[i] ^= gfMal(t, f)
		}
	}
	return out
}

// zeichnen lays the function patterns and the codewords, and masks them
// with the mask of the lowest penalty.
func (c *Code) zeichnen(cw []byte) {
	n := c.Size
	c.modul, c.fest = make([][]bool, n), make([][]bool, n)
	for y := range n {
		c.modul[y], c.fest[y] = make([]bool, n), make([]bool, n)
	}
	for i := range n { // the timing patterns
		c.setze(6, i, i%2 == 0)
		c.setze(i, 6, i%2 == 0)
	}
	for _, p := range [][2]int{{3, 3}, {n - 4, 3}, {3, n - 4}} {
		c.finder(p[0], p[1])
	}
	a := ausrichtung[c.version]
	for i, x := range a {
		for j, y := range a {
			if i == 0 && j == 0 || i == 0 && j == len(a)-1 || i == len(a)-1 && j == 0 {
				continue // a finder is there
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					c.setze(x+dx, y+dy, max(abs(dx), abs(dy)) != 1)
				}
			}
		}
	}
	c.format(0) // reserved now, written with the mask
	c.versionInfo()
	c.daten(cw)
	best, bestP := 0, -1
	for m := range 8 {
		c.maske(m)
		c.format(m)
		if p := c.strafe(); bestP < 0 || p < bestP {
			best, bestP = m, p
		}
		c.maske(m) // undone: a mask is its own inverse
	}
	c.maske(best)
	c.format(best)
}

func abs(x int) int { return max(x, -x) }

// setze sets a function pattern's module.
func (c *Code) setze(x, y int, dunkel bool) {
	c.modul[y][x], c.fest[y][x] = dunkel, true
}

// finder is a finder pattern centred on x, y, with its light separator.
func (c *Code) finder(x, y int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			xx, yy := x+dx, y+dy
			if xx < 0 || yy < 0 || xx >= c.Size || yy >= c.Size {
				continue
			}
			d := max(abs(dx), abs(dy))
			c.setze(xx, yy, d != 2 && d != 4)
		}
	}
}

// format writes the format information (level M, mask m) twice, and the dark module.
func (c *Code) format(m int) {
	data := m // level M is 00
	rem := data
	for range 10 {
		rem = rem<<1 ^ (rem>>9)*0x537
	}
	bits := (data<<10 | rem) ^ 0x5412
	bit := func(i int) bool { return bits>>i&1 == 1 }
	n := c.Size
	for i := range 6 {
		c.setze(8, i, bit(i))
	}
	c.setze(8, 7, bit(6))
	c.setze(8, 8, bit(7))
	c.setze(7, 8, bit(8))
	for i := 9; i < 15; i++ {
		c.setze(14-i, 8, bit(i))
	}
	for i := range 8 {
		c.setze(n-1-i, 8, bit(i))
	}
	for i := 8; i < 15; i++ {
		c.setze(8, n-15+i, bit(i))
	}
	c.setze(8, n-8, true)
}

// versionInfo writes the version information, from version 7 on.
func (c *Code) versionInfo() {
	if c.version < 7 {
		return
	}
	rem := c.version
	for range 12 {
		rem = rem<<1 ^ (rem>>11)*0x1F25
	}
	bits := c.version<<12 | rem
	for i := range 18 {
		a, b := c.Size-11+i%3, i/3
		c.setze(a, b, bits>>i&1 == 1)
		c.setze(b, a, bits>>i&1 == 1)
	}
}

// daten lays the codewords in the zigzag, two columns at a time from the bottom right.
func (c *Code) daten(cw []byte) {
	i, n := 0, c.Size
	for right := n - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := range n {
			for j := range 2 {
				x, y := right-j, vert
				if (right+1)&2 == 0 {
					y = n - 1 - vert
				}
				if !c.fest[y][x] && i < len(cw)*8 {
					c.modul[y][x] = cw[i/8]>>(7-i%8)&1 == 1
					i++
				}
			}
		}
	}
}

// maske flips the data modules mask m names.
func (c *Code) maske(m int) {
	for y := range c.Size {
		for x := range c.Size {
			var flip bool
			switch m {
			case 0:
				flip = (x+y)%2 == 0
			case 1:
				flip = y%2 == 0
			case 2:
				flip = x%3 == 0
			case 3:
				flip = (x+y)%3 == 0
			case 4:
				flip = (x/3+y/2)%2 == 0
			case 5:
				flip = x*y%2+x*y%3 == 0
			case 6:
				flip = (x*y%2+x*y%3)%2 == 0
			default:
				flip = ((x+y)%2+x*y%3)%2 == 0
			}
			if flip && !c.fest[y][x] {
				c.modul[y][x] = !c.modul[y][x]
			}
		}
	}
}

// strafe is the symbol's penalty (ISO/IEC 18004 §7.8.3): runs, 2×2 blocks,
// finder-like patterns, and the dark share's distance from half.
func (c *Code) strafe() int {
	n, p, dunkel := c.Size, 0, 0
	for y := range n {
		p += zeile(n, func(i int) bool { return c.modul[y][i] }) + zeile(n, func(i int) bool { return c.modul[i][y] })
		for x := range n {
			if c.modul[y][x] {
				dunkel++
			}
			if x+1 < n && y+1 < n && c.modul[y][x] == c.modul[y][x+1] && c.modul[y][x] == c.modul[y+1][x] && c.modul[y][x] == c.modul[y+1][x+1] {
				p += 3
			}
		}
	}
	total := n * n
	k := (abs(dunkel*20-total*10)+total-1)/total - 1
	return p + max(k, 0)*10
}

// zeile is one row's or column's penalty of n modules: each run of five
// or more of one colour, each finder-like 1011101 with four light beside it.
func zeile(n int, get func(i int) bool) int {
	p, lauf, muster := 0, 1, 0
	for i := range n {
		muster = (muster<<1 | map[bool]int{true: 1}[get(i)]) & 0x7FF
		if i >= 10 && (muster == 0x5D0 || muster == 0x05D) {
			p += 40
		}
		switch {
		case i == 0:
		case get(i) != get(i-1):
			lauf = 1
		case lauf+1 == 5:
			lauf, p = lauf+1, p+3
		default:
			lauf++
			if lauf > 5 {
				p++
			}
		}
	}
	return p
}

// SVG is the code as an inline SVG: black modules on white, four modules
// of quiet zone, one path of each row's runs; label names it for a screen
// reader. It fills its box; the page sets the size.
func (c *Code) SVG(label string) string {
	q := 4
	n := c.Size + 2*q
	var d strings.Builder
	for y := range c.Size {
		for x := 0; x < c.Size; x++ {
			if !c.modul[y][x] {
				continue
			}
			start := x
			for x < c.Size && c.modul[y][x] {
				x++
			}
			d.WriteString("M" + strconv.Itoa(start+q) + " " + strconv.Itoa(y+q) + "h" + strconv.Itoa(x-start) + "v1h-" + strconv.Itoa(x-start) + "z")
		}
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ` + strconv.Itoa(n) + " " + strconv.Itoa(n) + `" shape-rendering="crispEdges" role="img" aria-label="` +
		strings.NewReplacer(`"`, "&quot;", "<", "&lt;", ">", "&gt;", "&", "&amp;").Replace(label) + `"><rect width="` + strconv.Itoa(n) + `" height="` + strconv.Itoa(n) +
		`" fill="#fff"/><path fill="#000" d="` + d.String() + `"/></svg>`
}
