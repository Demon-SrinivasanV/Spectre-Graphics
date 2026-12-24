package raster_test

import (
	"math"
	"strings"
	"testing"

	_ "github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font" // supplies the letter shapes of the ascii mode
	. "github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/raster"
)

func TestModes(t *testing.T) {
	for _, m := range Modes() {
		if p, err := ParseMode(m.String()); err != nil || p != m || m.About() == "" {
			t.Errorf("%v: %v %v", m, p, err)
		}
		if m == Auto {
			continue
		}
		w, h := m.Cell()
		full, empty := NewMask(w*6, h*4), NewMask(w*6, h*4)
		for i := range full.A {
			full.A[i] = 255
		}
		g := Encode(empty, m, Options{Ink: "x"})
		if strings.TrimSpace(g.String()) != "" {
			t.Errorf("%v draws something out of nothing: %q", m, g)
		}
		g = Encode(full, m, Options{Ink: "x"})
		if m == Contour || m == Rounded || m == Heavy || m == Double { // lines run around the shape
			if g.At(0, 0).R <= ' ' || g.W != 7 || g.H != 5 {
				t.Errorf("%v is no box around the block:\n%v", m, g)
			}
			continue
		}
		if g.W != 6 || g.H != 4 {
			t.Errorf("%v: %d×%d cells", m, g.W, g.H)
		}
		for i := range g.C {
			if g.C[i].R <= ' ' {
				t.Errorf("%v leaves holes in a solid block:\n%v", m, g)
				break
			}
		}
	}
	if _, err := ParseMode("octnat"); err == nil {
		t.Error("a misspelt mode was accepted")
	}
}

// Every pattern must have its own character, and the empty and full ones must
// be a space and a block.
func TestMosaics(t *testing.T) {
	check := func(name string, n int, f func(int) rune) {
		seen := map[rune]int{}
		for v := 0; v < n; v++ {
			r := f(v)
			if o, dup := seen[r]; dup {
				t.Errorf("%s: patterns %b and %b share %c", name, o, v, r)
			}
			seen[r] = v
		}
		if name != "braille" && (f(0) != ' ' || f(n-1) != '█') {
			t.Errorf("%s: %q %q", name, f(0), f(n-1))
		}
	}
	check("sextant", 64, SextantRune)
	check("octant", 256, OctantRune)
	check("braille", 256, BrailleRune)
	for v, want := range map[int]rune{1: '🬀', 0b010101: '▌', 0b101010: '▐', 0b000011: '🬂', 0b111100: '🬹'} {
		if got := SextantRune(v); got != want {
			t.Errorf("sextant %b is %c, want %c", v, got, want)
		}
	}
	for v, want := range map[int]rune{0b01010101: '▌', 0b10101010: '▐', 0b00001111: '▀', 0b11110000: '▄', 0b00000011: '🮂', 0b11000000: '▂'} {
		if got := OctantRune(v); got != want {
			t.Errorf("octant %b is %c (%U), want %c", v, got, got, want)
		}
	}
	for v, want := range map[int]rune{1: '⠁', 0b10: '⠈', 0b01010101: '⡇', 0b10000000: '⢀'} {
		if got := BrailleRune(v); got != want {
			t.Errorf("braille %b is %c, want %c", v, got, want)
		}
	}
}

func TestScale(t *testing.T) {
	m := NewMask(40, 30)
	for y := 5; y < 25; y++ {
		for x := 10; x < 30; x++ {
			m.Plot(x, y, 200, 3)
		}
	}
	sum := func(m *Mask) (s float64) {
		for _, a := range m.A {
			s += float64(a)
		}
		return s / float64(m.W*m.H)
	}
	for _, z := range [][2]int{{40, 30}, {20, 15}, {13, 7}, {97, 61}, {1, 1}} {
		k := m.Scale(z[0], z[1])
		if k.W != z[0] || k.H != z[1] || math.Abs(sum(k)-sum(m)) > 6 {
			t.Errorf("%v: %d×%d, mean ink %.1f instead of %.1f", z, k.W, k.H, sum(k), sum(m))
		}
	}
}
