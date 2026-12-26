package qr

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

// The golden symbols below were decoded with an independent reader (ZXing)
// when this encoder was written; the hashes pin them against regressions.
func TestGoldenSymbols(t *testing.T) {
	for _, c := range []struct {
		in      string
		version int
		sha     string
	}{
		{"HELLO WORLD", 1, "e597290ced963b377ec7b25f8f142f692a76e42c00193e22167d8d193c2f368b"},
		{"https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_50_base64.txt", 6, "cd036b193624ef8cc8396d18dffad191019fa9be9f7818d4a4560f6be6068be7"},
		{"https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/countries/DE_base64.txt", 7, "992be21febfbee31e9658a02c1a14a950880a1e4382fede56581c8ea1c489bdd"},
	} {
		code, err := Encode([]byte(c.in))
		if err != nil {
			t.Fatal(err)
		}
		if code.Version != c.version || code.Size != c.version*4+17 {
			t.Fatalf("%q: version %d size %d", c.in, code.Version, code.Size)
		}
		sum := sha256.Sum256([]byte(code.String()))
		if got := hex.EncodeToString(sum[:]); got != c.sha {
			t.Fatalf("%q: symbol changed (sha %s)\n%s", c.in, got, code)
		}
	}
}

func TestCapacityAndVersions(t *testing.T) {
	// Byte-mode capacities at level M for a few versions.
	for version, capacity := range map[int]int{1: 14, 2: 26, 5: 84, 10: 213, 40: 2331} {
		code, err := Encode([]byte(strings.Repeat("x", capacity)))
		if err != nil || code.Version != version {
			t.Fatalf("%d bytes: version %v, %v (want %d)", capacity, code, err, version)
		}
		if code, _ := Encode([]byte(strings.Repeat("x", capacity+1))); version < 40 && code.Version != version+1 {
			t.Fatalf("%d bytes must need version %d, got %d", capacity+1, version+1, code.Version)
		}
	}
	if _, err := Encode([]byte(strings.Repeat("x", 2332))); err != ErrTooLong {
		t.Fatalf("expected ErrTooLong, got %v", err)
	}
}

func TestStructure(t *testing.T) {
	code, err := Encode([]byte("https://ramin00542.github.io/GO_V2rayCollector_V2/"))
	if err != nil {
		t.Fatal(err)
	}
	// Finder patterns: dark 7x7 ring, light ring, dark 3x3 centre.
	for _, corner := range [][2]int{{0, 0}, {code.Size - 7, 0}, {0, code.Size - 7}} {
		for dy := 0; dy < 7; dy++ {
			for dx := 0; dx < 7; dx++ {
				ring := max(abs(dx-3), abs(dy-3))
				if want := ring != 2; code.Dark(corner[0]+dx, corner[1]+dy) != want {
					t.Fatalf("finder at %v broken at %d,%d", corner, dx, dy)
				}
			}
		}
	}
	// Timing patterns alternate.
	for i := 8; i < code.Size-8; i++ {
		if code.Dark(i, 6) != (i%2 == 0) || code.Dark(6, i) != (i%2 == 0) {
			t.Fatalf("timing pattern broken at %d", i)
		}
	}
	// Format information (first copy) decodes to level M and the chosen mask.
	bits := 0
	read := [][2]int{{8, 0}, {8, 1}, {8, 2}, {8, 3}, {8, 4}, {8, 5}, {8, 7}, {8, 8}, {7, 8}, {5, 8}, {4, 8}, {3, 8}, {2, 8}, {1, 8}, {0, 8}}
	for i, p := range read {
		if code.Dark(p[0], p[1]) {
			bits |= 1 << uint(i)
		}
	}
	bits ^= 0x5412
	if level, mask := bits>>13, (bits>>10)&7; level != formatECLevelM || mask != code.Mask {
		t.Fatalf("format bits: level %d mask %d (want 0, %d)", level, mask, code.Mask)
	}
	if !code.Dark(8, code.Size-8) {
		t.Fatal("dark module missing")
	}
	if code.Dark(-1, 0) || code.Dark(code.Size, 0) {
		t.Fatal("outside the symbol must be light")
	}
}

func TestSVG(t *testing.T) {
	code, err := Encode([]byte("test"))
	if err != nil {
		t.Fatal(err)
	}
	svg := code.SVG(160)
	for _, want := range []string{`<svg xmlns="http://www.w3.org/2000/svg"`, `viewBox="0 0 29 29"`, `width="160"`, `<path fill="#000" d="M4 4h7v1h-7z`} {
		if !strings.Contains(svg, want) {
			t.Fatalf("svg misses %q: %s", want, svg[:200])
		}
	}
}

func TestAlignmentPositions(t *testing.T) {
	for version, want := range map[int]string{2: "[6 18]", 7: "[6 22 38]", 22: "[6 26 50 74 98]", 32: "[6 34 60 86 112 138]", 40: "[6 30 58 86 114 142 170]"} {
		if got := fmt.Sprint(alignmentPositions(version)); got != want {
			t.Errorf("version %d: %s, want %s", version, got, want)
		}
	}
}
