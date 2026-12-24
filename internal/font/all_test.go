package font

import (
	"strings"
	"sync"
	"testing"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/raster"
)

// Every bundled font has to open and draw.
func TestEveryFont(t *testing.T) {
	seen := map[string]bool{}
	for _, i := range All() {
		if i.ID == "" || i.ID != Slug(i.ID) || seen[i.ID] {
			t.Errorf("%q is a bad or repeated name", i.ID)
		}
		seen[i.ID] = true
	}
	var wg sync.WaitGroup
	const workers = 4
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for n := w; n < len(All()); n += workers {
				i := All()[n]
				f, err := i.Open()
				if err != nil {
					t.Error(err)
					continue
				}
				o := Defaults()
				o.Mode = 0
				g := f.Line(Number([]rune("Ag 1é")), &o.Opts)
				if g.H < 1 || g.W > 5*400 || len(g.C) != g.W*g.H {
					t.Errorf("%s draws %d×%d", i.ID, g.W, g.H)
				}
				for _, k := range []struct {
					f Flag
					s string
				}{{HasUpper, "ABCDEFGHIJKLMNOPQRSTUVWXYZ"}, {HasLower, "abcdefghijklmnopqrstuvwxyz"}, {HasDigit, "0123456789"}} {
					has := 0
					for _, r := range k.s {
						if f.Has(r) {
							has++
						}
					}
					if i.Flags&k.f != 0 && has < len(k.s)/2 {
						t.Errorf("%s claims to have %s… but has %d of them", i.ID, k.s[:3], has)
					}
				}
				Notes(f)
			}
		}(w)
	}
	wg.Wait()
	if len(All()) < 4000 {
		t.Errorf("only %d fonts", len(All()))
	}
}

func TestFind(t *testing.T) {
	for q, want := range map[string]string{
		"slant": "slant", "ANSI Shadow": "ansi-shadow", "ansi_shadow": "ansi-shadow", "Larry3D": "larry-3d", "larry": "larry-3d",
		"tdf:bleach": "bleach", "figlet:big": "big", "Press Start": "press-start-2p", "unifont": "unifont", "unifraktur-cook": "unifrakturcook-bold", "pressstart": "press-start-2p",
	} {
		i, err := Find(q)
		if err != nil {
			t.Errorf("%s: %v", q, err)
		} else if i.ID != want && !(q == "Larry3D" && i.ID == "larry3d") {
			t.Errorf("%s finds %s, want %s", q, i.ID, want)
		}
	}
	if _, err := Find("slnat"); err == nil || !strings.Contains(err.Error(), "did you mean") {
		t.Errorf("slnat: %v", err)
	}
	if n := len(Search([]string{"tag:3d", "tag:figlet"})); n < 10 {
		t.Errorf("only %d three-dimensional FIGlet fonts", n)
	}
	for _, i := range Search([]string{"tag:script", "-hershey"}) {
		if strings.Contains(i.ID, "hershey") {
			t.Errorf("%s should be left out", i.ID)
		}
	}
	if n := len(Search([]string{"tag:pick"})); n < 200 {
		t.Errorf("only %d favourites", n)
	}
}

// Capitals and small letters must differ wherever a font says so.
func TestCase(t *testing.T) {
	for _, id := range []string{"standard", "slant", "blocktronics", "pacifico", "hershey-sans", "ibm-pc-vga", "classic"} {
		i, err := Find(id)
		if err != nil {
			t.Fatal(err)
		}
		if i.Case() != "Aa" {
			t.Errorf("%s: case is %s", id, i.Case())
		}
		f, _ := i.Open()
		o := Defaults()
		for _, r := range "abdefghijlmnqrty" {
			a, b := f.Line(Number([]rune{r}), &o.Opts).String(), f.Line(Number([]rune{r - 32}), &o.Opts).String()
			if a == b {
				t.Errorf("%s: %c and %c look the same", id, r, r-32)
			}
		}
	}
}

// Size options have to work for all kinds of fonts.
func TestSizes(t *testing.T) {
	for _, id := range []string{"standard", "ansi-shadow", "blocktronics", "pacifico", "hershey-times", "c64-system"} {
		i, _ := Find(id)
		f, err := i.Open()
		if err != nil {
			t.Fatal(err)
		}
		size := func(set func(o *Text)) (int, int) {
			o := Defaults()
			set(&o)
			g := Set(Number([]rune("Hello")), f, &o)
			return g.W, g.H
		}
		w1, h1 := size(func(o *Text) {})
		w2, h2 := size(func(o *Text) { o.Scale = 2 })
		if r := float64(w2) / float64(w1); r < 1.6 || r > 2.4 {
			t.Errorf("%s: twice the size is %d wide after %d", id, w2, w1)
		}
		if r := float64(h2) / float64(h1); r < 1.5 || r > 2.5 {
			t.Errorf("%s: twice the size is %d high after %d", id, h2, h1)
		}
	}
}

// Letters made of lines must stay whole at any size.
func TestThinLines(t *testing.T) {
	for s := 0.3; s < 3; s += 0.07 {
		for _, c := range []struct {
			text string
			down bool
		}{{"__________", false}, {"----------", false}, {"|\n|\n|\n|\n|", true}, {"    /\n   /\n  /\n /\n/", true}, {"\\\n \\\n  \\\n   \\", true}} {
			g := Resize(grid.FromText(c.text), s, raster.Auto)
			n, seen := g.W, map[int]bool{}
			if c.down {
				n = g.H
			}
			for i := range g.C {
				if g.C[i].Empty() {
					continue
				}
				if c.down {
					seen[i/g.W] = true
				} else {
					seen[i%g.W] = true
				}
			}
			if len(seen) < n {
				t.Errorf("%q at %.2f has ink in %d of %d:\n%s", c.text, s, len(seen), n, g)
			}
		}
	}
}

func TestUnzip(t *testing.T) {
	if b, err := Unzip([]byte("flf2a")); err != nil || string(b) != "flf2a" {
		t.Errorf("%q %v", b, err)
	}
	if _, err := Unzip([]byte("PK\x03\x04 nonsense")); err == nil {
		t.Error("damage went unnoticed")
	}
}
