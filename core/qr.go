package main

// Generator kodów QR (tryb bajtowy, poziom korekcji M, wersje 1–20) bez zależności.
// Wzorowany na publicznie opisanym algorytmie z normy ISO/IEC 18004.

import (
	"errors"
	"fmt"
	"strings"
)

var qrEccPerBlockM = [21]int{0, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26}
var qrNumBlocksM = [21]int{0, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14, 16}

type qrCode struct {
	ver    int
	size   int
	mod    [][]bool
	isFunc [][]bool
}

func qrRawDataModules(ver int) int {
	r := (16*ver+128)*ver + 64
	if ver >= 2 {
		na := ver/7 + 2
		r -= (25*na-10)*na - 55
		if ver >= 7 {
			r -= 36
		}
	}
	return r
}

func qrDataCodewords(ver int) int {
	return qrRawDataModules(ver)/8 - qrEccPerBlockM[ver]*qrNumBlocksM[ver]
}

// ---------- Reed–Solomon nad GF(256), wielomian 0x11D ----------

func gfMul(x, y byte) byte {
	var z int
	for i := 7; i >= 0; i-- {
		z = (z << 1) ^ ((z >> 7) * 0x11D)
		z ^= int((y>>uint(i))&1) * int(x)
	}
	return byte(z)
}

func rsDivisor(degree int) []byte {
	res := make([]byte, degree)
	res[degree-1] = 1
	root := byte(1)
	for i := 0; i < degree; i++ {
		for j := 0; j < len(res); j++ {
			res[j] = gfMul(res[j], root)
			if j+1 < len(res) {
				res[j] ^= res[j+1]
			}
		}
		root = gfMul(root, 0x02)
	}
	return res
}

func rsRemainder(data, div []byte) []byte {
	res := make([]byte, len(div))
	for _, b := range data {
		factor := b ^ res[0]
		copy(res, res[1:])
		res[len(res)-1] = 0
		for i := range res {
			res[i] ^= gfMul(div[i], factor)
		}
	}
	return res
}

// ---------- kodowanie ----------

func qrEncode(text string) (*qrCode, error) {
	data := []byte(text)
	ver := 0
	for v := 1; v <= 20; v++ {
		ccBits := 8
		if v >= 10 {
			ccBits = 16
		}
		if 4+ccBits+len(data)*8 <= qrDataCodewords(v)*8 {
			ver = v
			break
		}
	}
	if ver == 0 {
		return nil, errors.New("za dużo danych na kod QR")
	}
	ccBits := 8
	if ver >= 10 {
		ccBits = 16
	}
	var bits []bool
	put := func(val, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, (val>>uint(i))&1 == 1)
		}
	}
	put(4, 4) // tryb bajtowy
	put(len(data), ccBits)
	for _, b := range data {
		put(int(b), 8)
	}
	capBits := qrDataCodewords(ver) * 8
	put(0, minInt(4, capBits-len(bits)))
	put(0, (8-len(bits)%8)%8)
	for pad := 0xEC; len(bits) < capBits; pad ^= 0xEC ^ 0x11 {
		put(pad, 8)
	}
	dataCw := make([]byte, len(bits)/8)
	for i, b := range bits {
		if b {
			dataCw[i>>3] |= 1 << uint(7-(i&7))
		}
	}

	// bloki + korekcja błędów + przeplot
	numBlocks := qrNumBlocksM[ver]
	eccLen := qrEccPerBlockM[ver]
	raw := qrRawDataModules(ver) / 8
	numShort := numBlocks - raw%numBlocks
	shortLen := raw / numBlocks
	div := rsDivisor(eccLen)
	var blocks [][]byte
	k := 0
	for i := 0; i < numBlocks; i++ {
		n := shortLen - eccLen
		if i >= numShort {
			n++
		}
		dat := dataCw[k : k+n]
		k += n
		ecc := rsRemainder(dat, div)
		blk := append(append([]byte{}, dat...), ecc...)
		if i < numShort {
			// wyrównanie długości (pusty bajt pomijany przy przeplocie)
			blk = append(append(append([]byte{}, dat...), 0), ecc...)
		}
		blocks = append(blocks, blk)
	}
	var all []byte
	for i := 0; i < len(blocks[0]); i++ {
		for j, blk := range blocks {
			if i != shortLen-eccLen || j >= numShort {
				all = append(all, blk[i])
			}
		}
	}

	q := &qrCode{ver: ver, size: ver*4 + 17}
	q.mod = make([][]bool, q.size)
	q.isFunc = make([][]bool, q.size)
	for i := range q.mod {
		q.mod[i] = make([]bool, q.size)
		q.isFunc[i] = make([]bool, q.size)
	}
	q.drawFunctionPatterns()
	q.drawCodewords(all)

	best, bestPen := 0, -1
	for m := 0; m < 8; m++ {
		q.applyMask(m)
		q.drawFormatBits(m)
		if p := q.penalty(); bestPen < 0 || p < bestPen {
			best, bestPen = m, p
		}
		q.applyMask(m) // cofnięcie (XOR)
	}
	q.applyMask(best)
	q.drawFormatBits(best)
	return q, nil
}

func (q *qrCode) set(x, y int, dark bool) {
	q.mod[y][x] = dark
	q.isFunc[y][x] = true
}

func (q *qrCode) drawFunctionPatterns() {
	for i := 0; i < q.size; i++ {
		q.set(6, i, i%2 == 0)
		q.set(i, 6, i%2 == 0)
	}
	q.drawFinder(3, 3)
	q.drawFinder(q.size-4, 3)
	q.drawFinder(3, q.size-4)
	pos := q.alignPositions()
	n := len(pos)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if (i == 0 && j == 0) || (i == 0 && j == n-1) || (i == n-1 && j == 0) {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					d := maxInt(absInt(dx), absInt(dy))
					q.set(pos[i]+dx, pos[j]+dy, d != 1)
				}
			}
		}
	}
	q.drawFormatBits(0) // rezerwacja miejsca
	q.drawVersion()
}

func absInt(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func (q *qrCode) drawFinder(x, y int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			d := maxInt(absInt(dx), absInt(dy))
			xx, yy := x+dx, y+dy
			if xx >= 0 && xx < q.size && yy >= 0 && yy < q.size {
				q.set(xx, yy, d != 2 && d != 4)
			}
		}
	}
}

func (q *qrCode) alignPositions() []int {
	if q.ver == 1 {
		return nil
	}
	na := q.ver/7 + 2
	step := (q.ver*8 + na*3 + 5) / (na*4 - 4) * 2
	res := make([]int, na)
	res[0] = 6
	for i, pos := na-1, q.size-7; i >= 1; i, pos = i-1, pos-step {
		res[i] = pos
	}
	return res
}

func (q *qrCode) drawFormatBits(mask int) {
	data := 0<<3 | mask // poziom M = 00
	rem := data
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	bits := (data<<10 | rem) ^ 0x5412
	bit := func(i int) bool { return (bits>>uint(i))&1 == 1 }
	for i := 0; i <= 5; i++ {
		q.set(8, i, bit(i))
	}
	q.set(8, 7, bit(6))
	q.set(8, 8, bit(7))
	q.set(7, 8, bit(8))
	for i := 9; i < 15; i++ {
		q.set(14-i, 8, bit(i))
	}
	for i := 0; i < 8; i++ {
		q.set(q.size-1-i, 8, bit(i))
	}
	for i := 8; i < 15; i++ {
		q.set(8, q.size-15+i, bit(i))
	}
	q.set(8, q.size-8, true) // ciemny moduł
}

func (q *qrCode) drawVersion() {
	if q.ver < 7 {
		return
	}
	rem := q.ver
	for i := 0; i < 12; i++ {
		rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
	}
	bits := q.ver<<12 | rem
	for i := 0; i < 18; i++ {
		b := (bits>>uint(i))&1 == 1
		a, c := q.size-11+i%3, i/3
		q.set(a, c, b)
		q.set(c, a, b)
	}
}

func (q *qrCode) drawCodewords(data []byte) {
	i := 0
	for right := q.size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := 0; vert < q.size; vert++ {
			for j := 0; j < 2; j++ {
				x := right - j
				upward := ((right + 1) & 2) == 0
				y := vert
				if upward {
					y = q.size - 1 - vert
				}
				if !q.isFunc[y][x] && i < len(data)*8 {
					q.mod[y][x] = (data[i>>3]>>uint(7-(i&7)))&1 == 1
					i++
				}
			}
		}
	}
}

func (q *qrCode) applyMask(m int) {
	for y := 0; y < q.size; y++ {
		for x := 0; x < q.size; x++ {
			var inv bool
			switch m {
			case 0:
				inv = (x+y)%2 == 0
			case 1:
				inv = y%2 == 0
			case 2:
				inv = x%3 == 0
			case 3:
				inv = (x+y)%3 == 0
			case 4:
				inv = (x/3+y/2)%2 == 0
			case 5:
				inv = x*y%2+x*y%3 == 0
			case 6:
				inv = (x*y%2+x*y%3)%2 == 0
			case 7:
				inv = ((x+y)%2+x*y%3)%2 == 0
			}
			if inv && !q.isFunc[y][x] {
				q.mod[y][x] = !q.mod[y][x]
			}
		}
	}
}

// penalty – uproszczona ocena maski (ciągi, bloki 2×2, równowaga jasnych/ciemnych).
func (q *qrCode) penalty() int {
	p := 0
	for y := 0; y < q.size; y++ {
		for _, horiz := range []bool{true, false} {
			run, prev := 0, false
			for x := 0; x < q.size; x++ {
				c := q.mod[y][x]
				if !horiz {
					c = q.mod[x][y]
				}
				if x > 0 && c == prev {
					run++
					if run == 5 {
						p += 3
					} else if run > 5 {
						p++
					}
				} else {
					run = 1
				}
				prev = c
			}
		}
	}
	dark := 0
	for y := 0; y < q.size; y++ {
		for x := 0; x < q.size; x++ {
			if q.mod[y][x] {
				dark++
			}
			if x < q.size-1 && y < q.size-1 {
				c := q.mod[y][x]
				if c == q.mod[y][x+1] && c == q.mod[y+1][x] && c == q.mod[y+1][x+1] {
					p += 3
				}
			}
		}
	}
	total := q.size * q.size
	k := (absInt(dark*20-total*10)+total-1)/total - 1
	if k > 0 {
		p += k * 10
	}
	return p
}

// SVG – kod QR jako obraz (ciemne moduły na jasnym tle, margines 4).
func (q *qrCode) SVG(px int) string {
	border := 4
	n := q.size + border*2
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" shape-rendering="crispEdges"><rect width="100%%" height="100%%" fill="#ffffff"/><path fill="#000000" d="`, n, n, n*px, n*px)
	for y := 0; y < q.size; y++ {
		for x := 0; x < q.size; x++ {
			if q.mod[y][x] {
				fmt.Fprintf(&sb, "M%d,%dh1v1h-1z", x+border, y+border)
			}
		}
	}
	sb.WriteString(`"/></svg>`)
	return sb.String()
}
