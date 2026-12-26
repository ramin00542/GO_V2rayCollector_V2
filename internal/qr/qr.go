// Package qr is a small, dependency-free QR Code encoder (ISO/IEC 18004)
// used to draw subscription links as SVG at build time. It supports byte
// mode only, error correction level M and versions 1-40, which covers any
// URL this project publishes.
package qr

import (
	"errors"
	"fmt"
	"strings"
)

// eccCodewordsPerBlock and numErrorCorrectionBlocks are the level M rows of
// the standard's error correction table, indexed by version (index 0 unused).
var eccCodewordsPerBlock = [41]int{-1,
	10, 16, 26, 18, 24, 16, 18, 22, 22, 26, 30, 22, 22, 24, 24, 28, 28, 26, 26, 26,
	26, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28, 28}

var numErrorCorrectionBlocks = [41]int{-1,
	1, 1, 1, 2, 2, 4, 4, 4, 5, 5, 5, 8, 9, 9, 10, 10, 11, 13, 14, 16,
	17, 17, 18, 20, 21, 23, 25, 26, 28, 29, 31, 33, 35, 37, 38, 40, 43, 45, 47, 49}

// formatECLevelM is the two-bit format code of error correction level M.
const formatECLevelM = 0

// ErrTooLong is returned when the data does not fit in version 40.
var ErrTooLong = errors.New("qr: data too long")

// Code is an encoded symbol: Size x Size modules, true for dark.
type Code struct {
	Version int
	Size    int
	Mask    int
	modules [][]bool
}

// Dark reports whether the module at column x, row y is dark.
func (c *Code) Dark(x, y int) bool {
	return x >= 0 && y >= 0 && x < c.Size && y < c.Size && c.modules[y][x]
}

// Encode encodes data in byte mode at level M with the smallest version
// that fits and the mask with the lowest penalty score.
func Encode(data []byte) (*Code, error) {
	version := 0
	for v := 1; v <= 40; v++ {
		if 4+charCountBits(v)+8*len(data) <= numDataCodewords(v)*8 {
			version = v
			break
		}
	}
	if version == 0 {
		return nil, ErrTooLong
	}
	capacity := numDataCodewords(version) * 8
	var bits bitBuffer
	bits.append(0x4, 4) // byte mode
	bits.append(len(data), charCountBits(version))
	for _, b := range data {
		bits.append(int(b), 8)
	}
	bits.append(0, min(4, capacity-len(bits)))
	bits.append(0, (8-len(bits)%8)%8)
	for pad := 0xEC; len(bits) < capacity; pad ^= 0xEC ^ 0x11 {
		bits.append(pad, 8)
	}
	codewords := make([]byte, len(bits)/8)
	for i, bit := range bits {
		if bit {
			codewords[i>>3] |= 1 << (7 - uint(i&7))
		}
	}

	final := addECCAndInterleave(version, codewords)
	best := (*Code)(nil)
	bestPenalty := 0
	for mask := 0; mask < 8; mask++ {
		code := newCode(version)
		code.drawCodewords(final)
		code.applyMask(mask)
		code.drawFormatBits(mask)
		if penalty := code.penalty(); best == nil || penalty < bestPenalty {
			best, bestPenalty = code.Code, penalty
			best.Mask = mask
		}
	}
	return best, nil
}

// SVG renders the code with a 4-module quiet zone as a compact SVG whose
// viewBox is in modules; size is the rendered width and height in pixels.
func (c *Code) SVG(size int) string {
	full := c.Size + 8
	var path strings.Builder
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			if !c.modules[y][x] {
				continue
			}
			// Merge horizontal runs into one rectangle.
			run := 1
			for x+run < c.Size && c.modules[y][x+run] {
				run++
			}
			fmt.Fprintf(&path, "M%d %dh%dv1h-%dz", x+4, y+4, run, run)
			x += run - 1
		}
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" shape-rendering="crispEdges"><rect width="100%%" height="100%%" fill="#fff"/><path fill="#000" d="%s"/></svg>`, full, full, size, size, path.String())
}

// String renders the code as text ('#' dark, '.' light), for tests.
func (c *Code) String() string {
	var b strings.Builder
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			if c.modules[y][x] {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

type bitBuffer []bool

func (b *bitBuffer) append(value, length int) {
	for i := length - 1; i >= 0; i-- {
		*b = append(*b, (value>>uint(i))&1 != 0)
	}
}

func charCountBits(version int) int {
	if version <= 9 {
		return 8
	}
	return 16
}

// numRawDataModules is the number of modules left for data and error
// correction once the function patterns are drawn.
func numRawDataModules(version int) int {
	result := (16*version+128)*version + 64
	if version >= 2 {
		numAlign := version/7 + 2
		result -= (25*numAlign-10)*numAlign - 55
		if version >= 7 {
			result -= 36
		}
	}
	return result
}

func numDataCodewords(version int) int {
	return numRawDataModules(version)/8 - eccCodewordsPerBlock[version]*numErrorCorrectionBlocks[version]
}

func alignmentPositions(version int) []int {
	if version == 1 {
		return nil
	}
	numAlign := version/7 + 2
	step := (version*8 + numAlign*3 + 5) / (numAlign*4 - 4) * 2
	result := make([]int, numAlign)
	result[0] = 6
	for i, pos := numAlign-1, version*4+17-7; i >= 1; i, pos = i-1, pos-step {
		result[i] = pos
	}
	return result
}

// addECCAndInterleave splits the data into blocks, appends Reed-Solomon
// error correction to each and interleaves them.
func addECCAndInterleave(version int, data []byte) []byte {
	numBlocks := numErrorCorrectionBlocks[version]
	blockECCLen := eccCodewordsPerBlock[version]
	rawCodewords := numRawDataModules(version) / 8
	numShortBlocks := numBlocks - rawCodewords%numBlocks
	shortBlockLen := rawCodewords / numBlocks
	divisor := rsDivisor(blockECCLen)
	blocks := make([][]byte, 0, numBlocks)
	for i, k := 0, 0; i < numBlocks; i++ {
		length := shortBlockLen - blockECCLen
		if i >= numShortBlocks {
			length++
		}
		block := append([]byte(nil), data[k:k+length]...)
		k += length
		ecc := rsRemainder(block, divisor)
		if i < numShortBlocks {
			block = append(block, 0)
		}
		blocks = append(blocks, append(block, ecc...))
	}
	result := make([]byte, 0, rawCodewords)
	for i := range blocks[0] {
		for j, block := range blocks {
			if i != shortBlockLen-blockECCLen || j >= numShortBlocks {
				result = append(result, block[i])
			}
		}
	}
	return result
}

func gfMultiply(x, y int) int {
	z := 0
	for i := 7; i >= 0; i-- {
		z = (z << 1) ^ ((z >> 7) * 0x11D)
		z ^= ((y >> uint(i)) & 1) * x
	}
	return z
}

func rsDivisor(degree int) []int {
	result := make([]int, degree)
	result[degree-1] = 1
	root := 1
	for i := 0; i < degree; i++ {
		for j := range result {
			result[j] = gfMultiply(result[j], root)
			if j+1 < len(result) {
				result[j] ^= result[j+1]
			}
		}
		root = gfMultiply(root, 0x02)
	}
	return result
}

func rsRemainder(data []byte, divisor []int) []byte {
	result := make([]int, len(divisor))
	for _, b := range data {
		factor := int(b) ^ result[0]
		copy(result, result[1:])
		result[len(result)-1] = 0
		for i, coefficient := range divisor {
			result[i] ^= gfMultiply(coefficient, factor)
		}
	}
	out := make([]byte, len(result))
	for i, value := range result {
		out[i] = byte(value)
	}
	return out
}

// builder is a symbol under construction.
type builder struct {
	*Code
	function [][]bool
}

func newCode(version int) *builder {
	size := version*4 + 17
	b := &builder{Code: &Code{Version: version, Size: size}}
	b.modules = make([][]bool, size)
	b.function = make([][]bool, size)
	for y := range b.modules {
		b.modules[y] = make([]bool, size)
		b.function[y] = make([]bool, size)
	}
	b.drawFunctionPatterns()
	return b
}

func (b *builder) set(x, y int, dark bool) {
	b.modules[y][x] = dark
	b.function[y][x] = true
}

func (b *builder) drawFunctionPatterns() {
	size := b.Size
	for i := 0; i < size; i++ {
		b.set(6, i, i%2 == 0)
		b.set(i, 6, i%2 == 0)
	}
	b.drawFinder(3, 3)
	b.drawFinder(size-4, 3)
	b.drawFinder(3, size-4)
	positions := alignmentPositions(b.Version)
	last := len(positions) - 1
	for i, x := range positions {
		for j, y := range positions {
			if (i == 0 && j == 0) || (i == 0 && j == last) || (i == last && j == 0) {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					b.set(x+dx, y+dy, max(abs(dx), abs(dy)) != 1)
				}
			}
		}
	}
	b.drawFormatBits(0) // reserves the area; redrawn after masking
	if b.Version >= 7 {
		remainder := b.Version
		for i := 0; i < 12; i++ {
			remainder = (remainder << 1) ^ ((remainder >> 11) * 0x1F25)
		}
		bits := b.Version<<12 | remainder
		for i := 0; i < 18; i++ {
			dark := (bits>>uint(i))&1 != 0
			a, c := size-11+i%3, i/3
			b.set(a, c, dark)
			b.set(c, a, dark)
		}
	}
}

func (b *builder) drawFinder(cx, cy int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			x, y := cx+dx, cy+dy
			if x < 0 || y < 0 || x >= b.Size || y >= b.Size {
				continue
			}
			distance := max(abs(dx), abs(dy))
			b.set(x, y, distance != 2 && distance != 4)
		}
	}
}

func (b *builder) drawFormatBits(mask int) {
	data := formatECLevelM<<3 | mask
	remainder := data
	for i := 0; i < 10; i++ {
		remainder = (remainder << 1) ^ ((remainder >> 9) * 0x537)
	}
	bits := (data<<10 | remainder) ^ 0x5412
	bit := func(i int) bool { return (bits>>uint(i))&1 != 0 }
	for i := 0; i <= 5; i++ {
		b.set(8, i, bit(i))
	}
	b.set(8, 7, bit(6))
	b.set(8, 8, bit(7))
	b.set(7, 8, bit(8))
	for i := 9; i < 15; i++ {
		b.set(14-i, 8, bit(i))
	}
	size := b.Size
	for i := 0; i < 8; i++ {
		b.set(size-1-i, 8, bit(i))
	}
	for i := 8; i < 15; i++ {
		b.set(8, size-15+i, bit(i))
	}
	b.set(8, size-8, true) // the dark module
}

func (b *builder) drawCodewords(data []byte) {
	size := b.Size
	i := 0
	for right := size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vertical := 0; vertical < size; vertical++ {
			for j := 0; j < 2; j++ {
				x := right - j
				y := vertical
				if (right+1)&2 == 0 {
					y = size - 1 - vertical
				}
				if !b.function[y][x] && i < len(data)*8 {
					b.modules[y][x] = (data[i>>3]>>(7-uint(i&7)))&1 != 0
					i++
				}
			}
		}
	}
}

func (b *builder) applyMask(mask int) {
	for y := 0; y < b.Size; y++ {
		for x := 0; x < b.Size; x++ {
			if b.function[y][x] {
				continue
			}
			var invert bool
			switch mask {
			case 0:
				invert = (x+y)%2 == 0
			case 1:
				invert = y%2 == 0
			case 2:
				invert = x%3 == 0
			case 3:
				invert = (x+y)%3 == 0
			case 4:
				invert = (x/3+y/2)%2 == 0
			case 5:
				invert = x*y%2+x*y%3 == 0
			case 6:
				invert = (x*y%2+x*y%3)%2 == 0
			default:
				invert = ((x+y)%2+x*y%3)%2 == 0
			}
			if invert {
				b.modules[y][x] = !b.modules[y][x]
			}
		}
	}
}

// penalty scores a masked symbol with the standard's four rules (lower is
// better). Any mask gives a valid code; the score only improves scanning.
func (b *builder) penalty() int {
	size := b.Size
	total := 0
	line := make([]bool, size)
	for pass := 0; pass < 2; pass++ {
		for i := 0; i < size; i++ {
			for j := 0; j < size; j++ {
				if pass == 0 {
					line[j] = b.modules[i][j]
				} else {
					line[j] = b.modules[j][i]
				}
			}
			// Rule 1: runs of five or more same-colour modules.
			run := 1
			for j := 1; j <= size; j++ {
				if j < size && line[j] == line[j-1] {
					run++
					continue
				}
				if run >= 5 {
					total += 3 + run - 5
				}
				run = 1
			}
			// Rule 3: finder-like 1:1:3:1:1 patterns with four light
			// modules on either side (outside the symbol counts as light).
			light := func(k int) bool { return k < 0 || k >= size || !line[k] }
			for j := -4; j < size; j++ {
				core := true
				for k, want := range [7]bool{true, false, true, true, true, false, true} {
					if p := j + k; p < 0 || p >= size || line[p] != want {
						core = false
						break
					}
				}
				if !core {
					continue
				}
				before, after := true, true
				for k := 1; k <= 4; k++ {
					before = before && light(j-k)
					after = after && light(j+6+k)
				}
				if before || after {
					total += 40
				}
			}
		}
	}
	// Rule 2: 2x2 blocks of one colour.
	dark := 0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if b.modules[y][x] {
				dark++
			}
			if x+1 < size && y+1 < size {
				c := b.modules[y][x]
				if c == b.modules[y][x+1] && c == b.modules[y+1][x] && c == b.modules[y+1][x+1] {
					total += 3
				}
			}
		}
	}
	// Rule 4: balance of dark and light modules.
	cells := size * size
	k := (abs(dark*20-cells*10)+cells-1)/cells - 1
	total += k * 10
	return total
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
