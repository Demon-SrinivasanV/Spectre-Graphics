package fx

import (
	"strings"
	"testing"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

func piece() *grid.Grid {
	g := grid.New(30, 5)
	for i := range g.C {
		if x := i % 30; x%5 != 4 {
			g.C[i] = grid.Cell{R: '#', FG: col.Hex(0xff8a3a), L: int16(x/5 + 1), W: int16(x/15 + 1), N: 1}
		}
	}
	return g
}

// Every entrance must end with exactly the finished piece, and start (nearly)
// empty; nothing may panic on odd canvases or odd times.
func TestEntrances(t *testing.T) {
	p := piece()
	for _, f := range All() {
		f := f
		t.Run(f.Name, func(t *testing.T) {
			for _, z := range [][4]int{{60, 15, 15, 5}, {30, 5, 0, 0}, {8, 3, 0, 0}, {1, 1, 0, 0}, {40, 6, -5, 2}} {
				for _, chars := range []bool{false, true} {
					s := &Show{Speed: 1, Chars: chars}
					if f.Loop() {
						s.Loops = []*Effect{f}
					} else {
						s.In = f
					}
					for i := 0; i <= 40; i++ {
						d := grid.New(z[0], z[1])
						s.Frame(d, p, z[2], z[3], float64(i)*0.11)
						if len(d.C) != z[0]*z[1] {
							t.Fatal("canvas changed size")
						}
						if chars {
							for _, c := range d.C {
								if c.R > 126 && !f.Loop() {
									t.Fatalf("drew %q in plain mode", c.R)
								}
							}
						}
					}
				}
			}
			if f.Loop() {
				return
			}
			e := NewEnv(p, 60, 15, 15, 5)
			e.Src = grid.New(60, 15)
			e.Src.Blit(p, 15, 5)
			e.Dst = grid.New(60, 15)
			f.Draw(e, f.Secs, 1)
			if got, want := e.Dst.String(), e.Src.String(); got != want {
				t.Errorf("does not finish with the piece itself:\n%s\nwant\n%s", got, want)
			}
			for i, c := range e.Dst.C {
				if w := e.Src.C[i]; !c.Empty() && c.FG != w.FG {
					t.Errorf("ends with colour %v at %d, want %v", c.FG, i, w.FG)
					break
				}
			}
			// Backwards, as an exit, it must leave nothing behind.
			s := &Show{Speed: 1, Out: f, Hold: 1}
			d := grid.New(60, 15)
			s.Frame(d, p, 15, 5, s.Length()+0.01)
			if strings.TrimSpace(d.String()) != "" {
				t.Errorf("leaves something behind:\n%s", d)
			}
		})
	}
}

func TestShow(t *testing.T) {
	s, err := ParseShow("decrypt, wave+shine, burn")
	if err != nil || s.In.Name != "decrypt" || s.Out.Name != "burn" || len(s.Loops) != 2 {
		t.Fatalf("%+v %v", s, err)
	}
	if l := s.Length(); l < 7 || l > 8 {
		t.Errorf("length %v", l)
	}
	if _, err := ParseShow("decript"); err == nil {
		t.Error("typo accepted")
	}
	if _, err := ParseShow(""); err == nil {
		t.Error("empty list accepted")
	}
	for i := 0; i < 90; i++ {
		s.Frame(grid.New(50, 9), piece(), 10, 2, float64(i)/10)
	}
}
