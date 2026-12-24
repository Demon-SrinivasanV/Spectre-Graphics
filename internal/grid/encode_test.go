package grid

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
)

// screen is a tiny terminal: enough to check what the encoder's output does.
type screen struct {
	w, h, x, y int
	c          []Cell
	fg, bg     col.C
	a          Attr
}

func (s *screen) feed(t *testing.T, b []byte) {
	rs := []rune(string(b))
	for i := 0; i < len(rs); i++ {
		switch r := rs[i]; {
		case r == '\r':
			s.x = 0
		case r == '\n':
			s.x, s.y = 0, s.y+1
		case r == 0x1b:
			j := i + 2
			for rs[j] < 0x40 {
				j++
			}
			var p []int
			for _, f := range strings.Split(string(rs[i+2:j]), ";") {
				n, _ := strconv.Atoi(f)
				p = append(p, n)
			}
			switch rs[j] {
			case 'H':
				s.y, s.x = p[0]-1, p[1]-1
			case 'A':
				s.y -= p[0]
			case 'B':
				s.y += p[0]
			case 'C':
				s.x += p[0]
			case 'm':
				for k := 0; k < len(p); k++ {
					switch {
					case p[k] == 0:
						s.fg, s.bg, s.a = 0, 0, 0
					case p[k] == 1:
						s.a |= Bold
					case p[k] == 4:
						s.a |= Underline
					case p[k] == 38:
						s.fg = col.RGB(uint8(p[k+2]), uint8(p[k+3]), uint8(p[k+4]))
						k += 4
					case p[k] == 48:
						s.bg = col.RGB(uint8(p[k+2]), uint8(p[k+3]), uint8(p[k+4]))
						k += 4
					case p[k] == 39:
						s.fg = 0
					case p[k] == 49:
						s.bg = 0
					default:
						t.Fatalf("unexpected attribute %d", p[k])
					}
				}
			default:
				t.Fatalf("unexpected sequence %q", string(rs[i:j+1]))
			}
			i = j
		default:
			w := RuneWidth(r)
			if s.x < 0 || s.y < 0 || s.x+w > s.w || s.y >= s.h {
				t.Fatalf("wrote %q outside, at %d,%d", r, s.x, s.y)
			}
			s.c[s.y*s.w+s.x] = Cell{R: r, FG: s.fg, BG: s.bg, A: s.a}
			if w == 2 {
				s.c[s.y*s.w+s.x+1] = Cell{R: Wide}
			}
			s.x += w
		}
	}
}

func (s *screen) same(t *testing.T, g *Grid, what string) {
	t.Helper()
	for i, c := range g.C {
		d := s.c[i]
		if c.R == Wide {
			continue
		}
		if c.R == 0 || c.R == ' ' {
			if d.R > ' ' || d.BG != c.BG {
				t.Fatalf("%s: cell %d,%d shows %q on %v, want blank on %v", what, i%g.W, i/g.W, d.R, d.BG, c.BG)
			}
			continue
		}
		if d.R != c.R || d.FG != c.FG || d.BG != c.BG || d.A != c.A {
			t.Fatalf("%s: cell %d,%d is %+v, want %+v", what, i%g.W, i/g.W, d, c)
		}
	}
}

// However the canvas changes, replaying the differences must end in the same
// picture as drawing it afresh.
func TestDiff(t *testing.T) {
	r := rand.New(rand.NewSource(4))
	cs := []col.C{0, 0, col.Hex(0xff0000), col.Hex(0x00ff88), col.Hex(0x123456)}
	rs := []rune{0, 0, ' ', 'a', '█', '▀', '字', '日', 'é'}
	const w, h = 23, 6
	e := Enc{Depth: col.True, Keep: true}
	abs, rel := &screen{w: w, h: h, c: make([]Cell, w*h)}, &screen{w: w, h: h, c: make([]Cell, w*h)}
	var prev *Grid
	g := New(w, h)
	for n := 0; n < 600; n++ {
		for k := r.Intn(12); k >= 0; k-- {
			x, y := r.Intn(w), r.Intn(h)
			c := Cell{R: rs[r.Intn(len(rs))], FG: cs[r.Intn(len(cs))], BG: cs[r.Intn(len(cs))], A: []Attr{0, 0, Bold, Underline}[r.Intn(4)]}
			if c.R <= ' ' {
				c.A, c.FG = 0, 0
			}
			i := y*w + x
			if g.C[i].R == Wide || RuneWidth(c.R) == 2 && (x+1 >= w || x+2 < w && g.C[i+2].R == Wide) {
				continue
			}
			if x+1 < w && g.C[i+1].R == Wide {
				g.C[i+1] = Cell{}
			}
			g.C[i] = c
			if RuneWidth(c.R) == 2 {
				g.C[i+1] = Cell{R: Wide, BG: c.BG}
			}
		}
		abs.feed(t, e.Diff(nil, g, prev, 0, 0))
		abs.same(t, g, "Diff")
		rel.feed(t, e.DiffHere(nil, g, prev))
		rel.same(t, g, "DiffHere")
		if rel.x != 0 || rel.y != 0 {
			t.Fatalf("cursor left at %d,%d", rel.x, rel.y)
		}
		full := &screen{w: w, h: h + 1, c: make([]Cell, w*(h+1))}
		full.feed(t, e.Append(nil, g))
		full.same(t, g, "Append")
		prev = g.Clone()
	}
}
