package col

import (
	"math"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for s, want := range map[string]string{
		"red": "#ff0000", "Gold": "#ffd700", "#f80": "#ff8800", "#12ab9F": "#12ab9f", "rgb(1,2,3)": "#010203", "rgb(100%, 0%, 50%)": "#ff0080",
		"hsl(120, 100%, 50%)": "#00ff00", "hsv(240,100%,100%)": "#0000ff", "196": "#ff0000", "16": "#000000", "none": "none", "default": "none",
	} {
		c, err := Parse(s)
		if err != nil || c.String() != want {
			t.Errorf("%s: %v %v, want %s", s, c, err, want)
		}
	}
	for _, s := range []string{"#12", "#12345g", "nocolour", "256", "-1", "rgb(1,2)", "rgb(", "hsl(a,b,c)"} {
		if c, err := Parse(s); err == nil {
			t.Errorf("%q gave %v", s, c)
		}
	}
	if _, err := Parse("crimsn"); err == nil || !strings.Contains(err.Error(), "crimson") {
		t.Errorf("no suggestion: %v", err)
	}
	for _, n := range Names() {
		if _, err := Parse(n); err != nil {
			t.Error(err)
		}
	}
	if !Hex(0).Ok() || C(0).Ok() {
		t.Error("black and unset must differ")
	}
}

func TestPalettes(t *testing.T) {
	for n := 16; n < 256; n++ {
		c := Xterm(uint8(n))
		if Xterm(To256(c)) != c {
			t.Errorf("palette entry %d turns into %d", n, To256(c))
		}
	}
	for v, want := range map[uint32]uint8{0x000000: 0, 0xffffff: 15, 0xff5555: 9, 0x55ff55: 10, 0x5555ff: 12, 0xffff55: 11, 0x55ffff: 14, 0xff55ff: 13, 0xaaaaaa: 7, 0x555555: 8} {
		if got := To16(Hex(v)); got != want {
			t.Errorf("%06x becomes %d, want %d", v, got, want)
		}
	}
	for _, k := range []struct {
		d    Depth
		bg   bool
		want string
	}{{True, false, "38;2;255;85;85"}, {True, true, "48;2;255;85;85"}, {C256, false, "38;5;203"}, {C16, false, "91"}, {C16, true, "101"}, {Mono, false, "39"}} {
		if got := string(k.d.AppendSGR(nil, Hex(0xff5555), k.bg)); got != k.want {
			t.Errorf("%v %v: %q, want %q", k.d, k.bg, got, k.want)
		}
	}
}

func TestLab(t *testing.T) {
	for r := 0; r < 256; r += 51 {
		for g := 0; g < 256; g += 51 {
			for b := 0; b < 256; b += 51 {
				c := RGB(uint8(r), uint8(g), uint8(b))
				x, y, z := c.Lab().C().RGB()
				if d := math.Abs(float64(x)-float64(r)) + math.Abs(float64(y)-float64(g)) + math.Abs(float64(z)-float64(b)); d > 3 {
					t.Errorf("%v comes back as %v", c, c.Lab().C())
				}
			}
		}
	}
	a, b := Hex(0x123456), Hex(0xfedcba)
	if Mix(a, b, 0) != a || Mix(a, b, 1) != b || Mix(C(0), b, 0.3) != b || Mix(a, C(0), 0.3) != a {
		t.Error("the ends of a blend must be exact")
	}
}

func TestGradients(t *testing.T) {
	near := func(a, b C) bool {
		x, y := a.Lab(), b.Lab()
		return math.Abs(x.L-y.L)+math.Abs(x.A-y.A)+math.Abs(x.B-y.B) < 0.03
	}
	seen := map[string]bool{}
	for _, g := range Gradients() {
		if seen[g.Name] || Get(g.Name) != g || len(g.Stops) < 1 || g.Group == "" {
			t.Errorf("%s: repeated, empty or without a group", g.Name)
		}
		seen[g.Name] = true
		if !near(g.Clamp(0), g.Stops[0]) || !g.Cyclic && !g.Hard && !near(g.Clamp(1), g.Stops[len(g.Stops)-1]) {
			t.Errorf("%s does not start or end with its own colours", g.Name)
		}
		for _, x := range []float64{-7.3, -1, -0.01, 0, 0.5, 1, 1.01, 99.9, math.Inf(1), math.NaN()} {
			if !g.At(x).Ok() || !g.Clamp(x).Ok() {
				t.Errorf("%s has no colour at %v", g.Name, x)
			}
		}
		if g.Pick(-1) != g.Stops[len(g.Stops)-1] || g.Pick(len(g.Stops)) != g.Stops[0] {
			t.Errorf("%s: swatches do not wrap", g.Name)
		}
	}
	g, err := ParseGradient("red,#00f:reverse")
	if err != nil || !near(g.At(0), Hex(0x0000ff)) || !near(g.Clamp(1), Hex(0xff0000)) {
		t.Errorf("reverse: %v %v", g, err)
	}
	g, err = ParseGradient("red,blue:hard")
	if err != nil || g.At(0.4) != Hex(0xff0000) || g.At(0.6) != Hex(0x0000ff) {
		t.Errorf("hard: %v %v", g, err)
	}
	g, err = ParseGradient("red,blue:loop")
	if err != nil || !near(g.At(0), g.At(0.99999)) {
		t.Errorf("loop: %v %v", g, err)
	}
	for _, s := range []string{"nosuchgradient", "red,,blue:nosuch", "red,nosuch"} {
		if g, err := ParseGradient(s); err == nil {
			t.Errorf("%q gave %v", s, g)
		}
	}
	// A gradient must not jump where it wraps or bounces.
	for _, g := range Gradients() {
		if g.Hard {
			continue
		}
		for i := 0; i < 400; i++ {
			a, b := g.At(float64(i)/200), g.At(float64(i+1)/200)
			x, y := a.Lab(), b.Lab()
			if d := math.Hypot(math.Hypot(x.L-y.L, x.A-y.A), x.B-y.B); d > 0.12*float64(len(g.Stops))/4 && d > 0.12 {
				t.Errorf("%s jumps by %.2f at %d", g.Name, d, i)
				break
			}
		}
	}
}
