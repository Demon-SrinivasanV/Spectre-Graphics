package deco

import (
	"strings"
	"testing"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/raster"
)

func ink(g *grid.Grid) (n int) {
	for i := range g.C {
		if g.C[i].R > ' ' {
			n++
		}
	}
	return n
}

func TestBoxes(t *testing.T) {
	if len(BoxOrder) != len(Boxes) {
		t.Errorf("%d frames listed, %d defined", len(BoxOrder), len(Boxes))
	}
	for _, n := range append(append([]string{}, BoxOrder...), Bubbles...) {
		for _, in := range []string{"x", "Hello\nWorld", "日本語", "a wide line of text to go around"} {
			for _, title := range []string{"", "Title", "A title that is much longer than the text inside"} {
				g := grid.FromText(in)
				if n == "cow" || n == "say" || n == "think" || n == "shout" || n == "whisper" {
					if s := Say(g, grid.FromText("me"), n, "top", nil).String(); !strings.Contains(s, strings.Split(in, "\n")[0]) || !strings.Contains(s, "me") {
						t.Errorf("%s loses something:\n%s", n, s)
					}
					continue
				}
				b := Box(g, Frame{Style: n, PadX: 1, Title: title, Fill: col.Get("sunset")})
				s := b.String()
				if !strings.Contains(s, strings.Split(in, "\n")[0]) || title != "" && !strings.Contains(s, title[:5]) {
					t.Errorf("%s loses something:\n%s", n, s)
				}
				if n == "lines" || n == "scroll" || n == "corners" || n == "brackets" { // open on purpose
					continue
				}
				for _, y := range []int{0, b.H - 1} { // top and bottom reach both ends
					gap := 0
					for x := 0; x < b.W; x++ {
						if k := b.At(x, y); k.R <= ' ' && k.R != 0 && !k.BG.Ok() {
							gap++
						}
					}
					if gap > b.W/2+1 {
						t.Errorf("%s: row %d has %d gaps\n%s", n, y, gap, s)
					}
				}
			}
		}
	}
}

func TestFlips(t *testing.T) {
	g := grid.FromText("/| (a)>\n└─ ▌ ▀\n[d] 7")
	if got := FlipH(FlipH(g)).String(); got != g.String() {
		t.Errorf("mirrored twice:\n%s", got)
	}
	if got := FlipH(grid.FromText("/(┌▌")).String(); strings.TrimSpace(got) != `▐┐)\` {
		t.Errorf("mirror: %q", got)
	}
	if got := FlipV(FlipV(grid.FromText("▀▄/\n└─┘"))).String(); got != "▀▄/\n└─┘\n" {
		t.Errorf("upside down twice: %q", got)
	}
	big := grid.FromText("████\n█   \n████")
	for _, d := range []int{90, 180, 270} {
		if r := Rotate(big, d, raster.Half); ink(r) == 0 {
			t.Errorf("%d degrees: nothing left", d)
		}
	}
}

// Effects may add to a piece but must not eat its letters.
// A quarter turn keeps thin lines, and every part its colour.
func TestTurnedColours(t *testing.T) {
	g := grid.FromText(" ______ \n/_____/|\n|____|/ ")
	for i := range g.C {
		g.C[i].FG = col.RGB(uint8(i%g.W*30), 100, 100)
	}
	flat := Rotate(g, 90, raster.Auto)
	for i := range g.C {
		if g.C[i].R > ' ' {
			g.C[i].BG = col.RGB(uint8(i%g.W*30), 200, 100)
		}
	}
	for _, o := range []*grid.Grid{flat, Rotate(g, 270, raster.Auto)} {
		seen := map[col.C]bool{}
		for i := range o.C {
			if c := &o.C[i]; c.R > ' ' {
				if !c.FG.Ok() {
					t.Fatalf("a part lost its colour:\n%s", o)
				}
				seen[c.FG] = true
			}
		}
		if len(seen) < 4 || o.W != 6 || o.H != 4 {
			t.Errorf("%d colours in %d×%d cells:\n%s", len(seen), o.W, o.H, o)
		}
	}
}

// Clockwise means that the left end comes to the top and the top to the right.
func TestTurnDirection(t *testing.T) {
	for _, back := range []bool{false, true} {
		g := grid.New(16, 8)
		for x := 0; x < 4; x++ {
			for y := 0; y < 2; y++ {
				if g.Set(x, y, '█', col.Hex(0xff8800)); back {
					g.SetBG(x, y, col.Hex(0xff8800))
				}
			}
		}
		for deg, want := range map[int][2]int{90: {1, 0}, 180: {1, 1}, 270: {0, 1}, 360: {0, 0}, -90: {0, 1}} {
			o := Rotate(g, deg, raster.Auto)
			for i := range o.C {
				if !o.C[i].Empty() && (i%o.W*2/o.W != want[0] || i/o.W*2/o.H != want[1]) {
					t.Errorf("turned by %d, the corner is in the wrong place:\n%s", deg, o)
					break
				}
			}
			if ink(o) == 0 {
				t.Errorf("turned by %d, nothing is left", deg)
			}
		}
	}
}

func TestKeepsInk(t *testing.T) {
	g := grid.FromText(" ██  █\n█  █ █\n ██  █")
	for i := range g.C {
		if g.C[i].R > ' ' {
			g.C[i].FG = col.Hex(0xffcc00)
		}
	}
	for name, o := range map[string]*grid.Grid{
		"shadow": Shadow(g, 2, 1, 0, 0), "shade": Shadow(g, -2, -1, '░', col.Hex(0x333333)), "extrude": Extrude(g, 3, 1, 1, 0),
		"outline": Outline(g, "single", 0), "glow": Glow(g, 3, 1), "reflect": Reflect(g, 0.6, 0),
	} {
		front := 0
		for i := range o.C {
			if o.C[i].R == '█' && o.C[i].FG == col.Hex(0xffcc00) {
				front++
			}
		}
		if front < ink(g) {
			t.Errorf("%s keeps %d of %d cells:\n%s", name, front, ink(g), o)
		}
	}
	if o := Hollow(g, "single", 0).String(); strings.Contains(o, "█") {
		t.Errorf("hollow letters are not hollow:\n%s", o)
	}
	if o := Wear(g, 0.4, 1); ink(o) >= ink(g) || ink(o) == 0 {
		t.Errorf("wear leaves %d of %d", ink(o), ink(g))
	}
	if o := Fill(grid.FromText("███\n███"), "ab").String(); o != "aba\nbab\n" {
		t.Errorf("fill: %q", o)
	}
	if o := Ripple(g, 1, 6, 0); ink(o) != ink(g) {
		t.Errorf("ripple: %d of %d", ink(o), ink(g))
	}
}

func TestNothing(t *testing.T) {
	for _, g := range []*grid.Grid{grid.New(0, 0), grid.New(3, 0), grid.New(1, 1), grid.New(0, 4)} {
		Box(g, Frame{Style: "double", Title: "x"})
		Shadow(g, 1, 1, 0, 0)
		Extrude(g, 2, 1, 1, 0)
		Outline(g, "single", 0)
		Hollow(g, "single", 0)
		Glow(g, 2, 1)
		Reflect(g, 0.5, 1)
		Ripple(g, 1, 5, 0)
		Rotate(g, 90, raster.Auto)
		FlipH(g)
		FlipV(g)
		Fill(g, "x")
		Wear(g, 0.5, 1)
		Say(g, g, "say", "right", nil)
	}
}
