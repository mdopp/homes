// Package qr draws a QR code (ISO/IEC 18004) for a phone's camera: the
// Willkommen page on a computer shows the Homes app's download address so
// the phone opens it (onboarding 2026-11-30). Only what that needs: byte
// mode, error correction level M, versions 1 to 10 (up to 213 bytes), the
// mask with the lowest penalty, an SVG.
package qr

import (
	"errors"
	"math/bits"
	"strconv"
	"strings"
)

// Code is a QR code's modules, row by row, true dark, without the quiet zone.
type Code struct {
	Size int
	dark []bool
	fest []bool // a function pattern's module: no data, no mask
}

// Dark tells the module in column x of row y.
func (c *Code) Dark(x, y int) bool { return c.dark[y*c.Size+x] }

// level M per version 1–10: the error correction codewords per block, and
// the blocks' data codewords (ISO/IEC 18004 table 9).
var bloecke = [11]struct {
	ec    int
	daten []int
}{
	{}, {10, []int{16}}, {16, []int{28}}, {26, []int{44}}, {18, []int{32, 32}}, {24, []int{43, 43}},
	{16, []int{27, 27, 27, 27}}, {18, []int{31, 31, 31, 31}}, {22, []int{38, 38, 39, 39}},
	{22, []int{36, 36, 36, 37, 37}}, {26, []int{43, 43, 43, 43, 44}},
}

// ausrichtung are the alignment patterns' centres per version (annex E).
var ausrichtung = [11][]int{{}, {}, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34}, {6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50}}

// Encode is s as the smallest code that holds it, with the best mask.
func Encode(s string) (*Code, error) { return encode([]byte(s), -1) }

func encode(data []byte, mask int) (*Code, error) {
	v := 1
	for ; v <= 10; v++ {
		if 4+zaehlBits(v)+8*len(data) <= 8*summe(bloecke[v].daten) {
			break
		}
	}
	if v > 10 || len(data) == 0 {
		return nil, errors.New("qr: nothing to encode, or more than a version 10 code holds")
	}
	words := interleave(v, codewords(v, data))
	best, bestScore := (*Code)(nil), -1
	for m := 0; m < 8; m++ {
		if mask >= 0 && m != mask {
			continue
		}
		c := neu(v)
		c.platzieren(words, m)
		c.format(m)
		if s := c.strafe(); best == nil || s < bestScore {
			best, bestScore = c, s
		}
	}
	return best, nil
}

func zaehlBits(v int) int {
	if v < 10 {
		return 8
	}
	return 16
}

func summe(xs []int) (n int) {
	for _, x := range xs {
		n += x
	}
	return n
}

// codewords are the data codewords: mode, count, the bytes, the terminator, the pad.
func codewords(v int, data []byte) []byte {
	var bits []bool
	put := func(x, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, x>>i&1 == 1)
		}
	}
	put(4, 4) // byte mode
	put(len(data), zaehlBits(v))
	for _, b := range data {
		put(int(b), 8)
	}
	capa := 8 * summe(bloecke[v].daten)
	put(0, min(4, capa-len(bits)))
	for len(bits)%8 != 0 {
		bits = append(bits, false)
	}
	out := make([]byte, 0, capa/8)
	for i := 0; i < len(bits); i += 8 {
		var b byte
		for j := 0; j < 8; j++ {
			if bits[i+j] {
				b |= 1 << (7 - j)
			}
		}
		out = append(out, b)
	}
	for i := 0; len(out) < capa/8; i++ {
		out = append(out, []byte{0xEC, 0x11}[i%2])
	}
	return out
}

// interleave splits the data into its blocks, adds each block's error
// correction and reads them column by column.
func interleave(v int, data []byte) []byte {
	ec := bloecke[v].ec
	var ds, es [][]byte
	for _, n := range bloecke[v].daten {
		ds, es = append(ds, data[:n]), append(es, reedSolomon(data[:n], ec))
		data = data[n:]
	}
	var out []byte
	for i := 0; i < len(ds[len(ds)-1]); i++ {
		for _, d := range ds {
			if i < len(d) {
				out = append(out, d[i])
			}
		}
	}
	for i := 0; i < ec; i++ {
		for _, e := range es {
			out = append(out, e[i])
		}
	}
	return out
}

var expo, loga [256]int

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		expo[i], loga[x] = x, i
		if x <<= 1; x > 255 {
			x ^= 0x11D
		}
	}
	expo[255] = expo[0]
}

func mal(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	return expo[(loga[a]+loga[b])%255]
}

// reedSolomon is the n error correction codewords of data over GF(256).
func reedSolomon(data []byte, n int) []byte {
	gen := []int{1}
	for i := 0; i < n; i++ { // (x - α^0)…(x - α^(n-1)), highest power first
		next := make([]int, len(gen)+1)
		for j, g := range gen {
			next[j] ^= g
			next[j+1] ^= mal(g, expo[i])
		}
		gen = next
	}
	rest := make([]int, n)
	for _, d := range data {
		f := int(d) ^ rest[0]
		copy(rest, rest[1:])
		rest[n-1] = 0
		for j := 0; j < n; j++ {
			rest[j] ^= mal(gen[j+1], f)
		}
	}
	out := make([]byte, n)
	for i, r := range rest {
		out[i] = byte(r)
	}
	return out
}

// neu is a version v code with its function patterns drawn.
func neu(v int) *Code {
	n := 17 + 4*v
	c := &Code{Size: n, dark: make([]bool, n*n), fest: make([]bool, n*n)}
	for _, p := range [][2]int{{0, 0}, {n - 7, 0}, {0, n - 7}} { // the finders and their separators
		c.quadrat(p[0]+3, p[1]+3, 4, func(ring int) bool { return ring != 2 && ring != 4 })
	}
	a := ausrichtung[v]
	for i, y := range a {
		for j, x := range a {
			if !(i == 0 && (j == 0 || j == len(a)-1) || j == 0 && i == len(a)-1) { // not under a finder
				c.quadrat(x, y, 2, func(ring int) bool { return ring != 1 })
			}
		}
	}
	for i := 8; i < n-8; i++ { // the timing patterns
		c.set(i, 6, i%2 == 0)
		c.set(6, i, i%2 == 0)
	}
	for i := 0; i < 9; i++ { // the format areas, reserved; written by format
		if i != 6 {
			c.set(8, i, false)
			c.set(i, 8, false)
		}
		if i < 8 {
			c.set(n-1-i, 8, false)
			c.set(8, n-1-i, false)
		}
	}
	c.set(8, n-8, true) // the dark module
	if v >= 7 {
		info := bch(v, 0x1F25, 12)
		for i := 0; i < 18; i++ {
			d := info>>i&1 == 1
			c.set(n-11+i%3, i/3, d)
			c.set(i/3, n-11+i%3, d)
		}
	}
	return c
}

// quadrat draws the square of radius r around (x, y), each ring dark or not.
func (c *Code) quadrat(x, y, r int, dunkel func(ring int) bool) {
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			c.set(x+dx, y+dy, dunkel(max(abs(dx), abs(dy))))
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func (c *Code) set(x, y int, d bool) {
	if x < 0 || y < 0 || x >= c.Size || y >= c.Size {
		return
	}
	c.dark[y*c.Size+x], c.fest[y*c.Size+x] = d, true
}

// bch is data followed by its BCH remainder under the generator gen of degree deg.
func bch(data, gen, deg int) int {
	r := data << deg
	for i := bits.Len(uint(r)) - 1; i >= deg; i = bits.Len(uint(r)) - 1 {
		r ^= gen << (i - deg)
	}
	return data<<deg | r
}

// platzieren puts the codewords in the zigzag from the bottom right, masked.
func (c *Code) platzieren(words []byte, mask int) {
	n, i := c.Size, 0
	up := true
	for right := n - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for k := 0; k < n; k++ {
			y := k
			if up {
				y = n - 1 - k
			}
			for _, x := range []int{right, right - 1} {
				if c.fest[y*n+x] {
					continue
				}
				d := false
				if i < 8*len(words) {
					d = words[i/8]>>(7-i%8)&1 == 1
				}
				i++
				c.dark[y*n+x] = d != maskiert(mask, x, y)
			}
		}
		up = !up
	}
}

func maskiert(m, x, y int) bool {
	switch m {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (y/2+x/3)%2 == 0
	case 5:
		return x*y%2+x*y%3 == 0
	case 6:
		return (x*y%2+x*y%3)%2 == 0
	}
	return ((x+y)%2+x*y%3)%2 == 0
}

// format writes level M's and the mask's format bits in both places.
func (c *Code) format(mask int) {
	bits := bch(mask, 0x537, 10) ^ 0x5412 // level M is 00
	n := c.Size
	for i := 0; i < 15; i++ {
		d := bits>>i&1 == 1
		switch { // the first copy, around the top left finder
		case i < 6:
			c.dark[i*n+8] = d
		case i < 8:
			c.dark[(i+1)*n+8] = d
		case i == 8:
			c.dark[8*n+7] = d
		default:
			c.dark[8*n+14-i] = d
		}
		if i < 8 { // the second, split between the other two
			c.dark[8*n+n-1-i] = d
		} else {
			c.dark[(n-15+i)*n+8] = d
		}
	}
	c.dark[(n-8)*n+8] = true
}

// strafe is the mask's penalty (ISO/IEC 18004 7.8.3): runs and
// finder-like patterns in rows and columns, blocks, the dark share.
func (c *Code) strafe() int {
	n, s, dunkel := c.Size, 0, 0
	for y := 0; y < n; y++ {
		zeile, spalte := make([]bool, n), make([]bool, n)
		for x := 0; x < n; x++ {
			zeile[x], spalte[x] = c.dark[y*n+x], c.dark[x*n+y]
			if c.dark[y*n+x] {
				dunkel++
			}
			if x+1 < n && y+1 < n {
				d := c.dark[y*n+x]
				if c.dark[y*n+x+1] == d && c.dark[(y+1)*n+x] == d && c.dark[(y+1)*n+x+1] == d {
					s += 3
				}
			}
		}
		s += linie(zeile) + linie(spalte)
	}
	return s + abs(dunkel*20-n*n*10)/(n*n)*10
}

// linie is one row's or column's penalty: runs of five and more, and the
// finder's 1:1:3:1:1 with four light modules on one side.
func linie(l []bool) (s int) {
	lauf := 1
	for x := 1; x <= len(l); x++ {
		if x < len(l) && l[x] == l[x-1] {
			lauf++
			continue
		}
		if lauf >= 5 {
			s += lauf - 2
		}
		lauf = 1
	}
	var w strings.Builder
	for _, d := range l {
		w.WriteByte("01"[map[bool]int{true: 1}[d]])
	}
	for i := 0; i+11 <= len(l); i++ {
		if t := w.String()[i : i+11]; t == "10111010000" || t == "00001011101" {
			s += 40
		}
	}
	return s
}

// SVG is the code with its four modules of quiet zone, black on white for
// the camera in either theme, scaled by its container (width 100 %).
func (c *Code) SVG(label string) string {
	n := strconv.Itoa(c.Size + 8)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ` + n + ` ` + n + `" shape-rendering="crispEdges" role="img" aria-label="` +
		strings.NewReplacer(`"`, "&quot;", "<", "&lt;", "&", "&amp;").Replace(label) + `"><rect width="` + n + `" height="` + n + `" fill="#fff"/><path fill="#000" d="`)
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			if c.Dark(x, y) {
				b.WriteString("M" + strconv.Itoa(x+4) + " " + strconv.Itoa(y+4) + "h1v1h-1z")
			}
		}
	}
	b.WriteString(`"/></svg>`)
	return b.String()
}
