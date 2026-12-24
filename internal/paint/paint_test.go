package paint

import (
	"math"
	"testing"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

func TestMaps(t *testing.T) {
	names := map[string]bool{}
	for i := range Maps {
		m := &Maps[i]
		if names[m.Name] || m.About == "" || ByName(m.Name) != m {
			t.Errorf("%s: repeated, undescribed or lost", m.Name)
		}
		names[m.Name] = true
		for _, z := range [][2]int{{0, 0}, {1, 1}, {30, 1}, {1, 9}, {40, 12}} {
			g := grid.New(z[0], z[1])
			for i := range g.C {
				g.C[i] = grid.Cell{R: []rune("█#.")[i%3], L: int16(i%7 + 1), W: int16(i%5 + 1), N: int16(i % 4)}
			}
			for _, per := range []Region{0, 1, 2} {
				p := &Paint{Fill: col.Get("sunset"), Map: m, Per: per, Repeat: 1.5, Shift: 0.2, Angle: 30, Speed: 0.4, Back: col.Get("ocean"), BackMap: m}
				p.Apply(g, 3.7)
				for i := range g.C {
					if !g.C[i].FG.Ok() {
						t.Fatalf("%s leaves a cell of %v without colour", m.Name, z)
					}
				}
			}
			if z[0] == 40 {
				first := map[col.C]bool{}
				for i := range g.C {
					first[g.C[i].FG] = true
				}
				if len(first) < 2 {
					t.Errorf("%s paints everything alike", m.Name)
				}
			}
		}
	}
	for _, n := range []string{"h", "v", "circle"} {
		if ByName(n) == nil {
			t.Errorf("%q should find a map", n)
		}
	}
}

func TestMarkup(t *testing.T) {
	for _, k := range []struct {
		in, out string
		marks   int
	}{
		{"plain", "plain", 0}, {"{red}Hot{/} cold", "Hot cold", 3}, {"a{{b}", "a{b}", 0}, {"{nosuch}x", "{nosuch}x", 0},
		{"{red}a{blue}b{/}c{/}d", "abcd", 3}, {"{bold red}x{/}", "x", 1}, {"{bg:navy}{font:slant}mix{/}{/}", "mix", 3}, {"{", "{", 0}, {"{}", "{}", 0}, {"{/}x", "{/}x", 0},
	} {
		r, m, err := Markup(k.in)
		if err != nil || string(r) != k.out || len(m) != k.marks {
			t.Errorf("%s: %q, %d marks, %v; want %q, %d", k.in, string(r), len(m), err, k.out, k.marks)
		}
	}
	r, m, _ := Markup("{red}Hot{/} {ocean}cold{/}")
	if string(r) != "Hot cold" || m[1].Fill.At(0) != col.Hex(0xff0000) || m[4].Fill.Name != "ocean" || m[4].A != 4 || m[4].B != 7 {
		t.Errorf("%+v", m)
	}
}

func TestByCharAndWord(t *testing.T) {
	ls := font.Number([]rune("Boo to you, Boo!"))
	m, err := ByChar(ls, "o=red,!=#f0f,B=gold", nil)
	if err != nil || len(m) != 9 {
		t.Errorf("%d letters coloured, %v", len(m), err)
	}
	m, err = ByWord(ls, "boo=red,2=blue", nil)
	if err != nil || len(m) != 3+2+4 {
		t.Errorf("%d letters coloured, %v", len(m), err)
	}
	if len(Initials(ls, col.Get("gold"), nil)) != 4 {
		t.Error("initials")
	}
	for _, s := range []string{"red", "x=nosuch", "=red"} {
		if _, err := ByWord(ls, s, nil); err == nil {
			t.Errorf("%q was accepted", s)
		}
	}
}

func TestNoise(t *testing.T) {
	lo, hi := 1.0, 0.0
	for i := 0; i < 4000; i++ {
		x := float64(i) * 0.173
		v := FBM(x, x*0.7, x*0.1)
		lo, hi = math.Min(lo, v), math.Max(hi, v)
		if d := math.Abs(FBM(x+0.01, x*0.7, x*0.1) - v); d > 0.1 {
			t.Fatalf("not smooth at %v: %v", x, d)
		}
	}
	if lo < 0 || hi > 1 || hi-lo < 0.5 {
		t.Errorf("range %.2f to %.2f", lo, hi)
	}
}
