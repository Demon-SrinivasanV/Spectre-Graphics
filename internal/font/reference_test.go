package font

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// These tests compare our output with figlet and tdfiglet. They need files
// produced by those programs, so they only run when SPECTRE_REF points at them:
//
//	figlet.json   {"strings":[…],"out":{"Font.flf":["…","…"]}} from C figlet 2.2.5
//	tdf/NAME.ans  tdfiglet -f NAME "AbHello09!"
//
// with SPECTRE_REF_SRC naming the folder of raw collections.
func refDirs(t *testing.T) (ref, src string) {
	ref, src = os.Getenv("SPECTRE_REF"), os.Getenv("SPECTRE_REF_SRC")
	if ref == "" || src == "" {
		t.Skip("SPECTRE_REF not set")
	}
	return ref, src
}

// squeeze drops the blank margins that programs disagree about.
func squeeze(s string) string {
	g := grid.FromText(s)
	return g.Trim().String()
}

// uneven reports whether any letter of s is drawn with rows of different
// lengths. That is a mistake in the font file: figlet then shears the output,
// while we pad the short rows, so such fonts cannot be compared.
func uneven(f *fig, s string) bool {
	for _, r := range s {
		at, ok := f.at[r]
		if !ok {
			continue
		}
		w := len(f.cells(f.line(int(at))))
		for i := 1; i < f.h; i++ {
			if len(f.cells(f.line(int(at)+i))) != w {
				return true
			}
		}
	}
	return false
}

func TestAgainstFiglet(t *testing.T) {
	ref, src := refDirs(t)
	b, err := os.ReadFile(filepath.Join(ref, "figlet.json"))
	if err != nil {
		t.Skip("no figlet output")
	}
	var d struct {
		Strings []string
		Out     map[string][]string
	}
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	same, broken := 0, []string{}
	for name, want := range d.Out {
		if want == nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join(src, "figletjs/fonts", name))
		if err != nil {
			t.Fatal(err)
		}
		f, err := parseFIG(b)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if f.hard > 0x7f && f.hard < 0xa0 {
			continue // figlet prints these blanks as raw control bytes
		}
		for i, s := range d.Strings {
			got := f.Line(Number([]rune(s)), &Opts{Scale: 1, Smush: -1, Weight: 1}).String()
			if squeeze(got) == squeeze(want[i]) {
				same++
			} else if uneven(f, s) {
				broken = append(broken, name)
			} else {
				t.Errorf("%s %q\nours:\n%s\nfiglet:\n%s", name, s, got, want[i])
			}
		}
	}
	t.Logf("%d renderings identical; %d skipped for uneven glyphs: %s", same, len(broken), strings.Join(broken, ", "))
}

func TestAgainstTdfiglet(t *testing.T) {
	ref, src := refDirs(t)
	fs, _ := filepath.Glob(filepath.Join(ref, "tdf", "*.ans"))
	if len(fs) == 0 {
		t.Skip("no tdfiglet output")
	}
	same := 0
	for _, p := range fs {
		name := strings.TrimSuffix(filepath.Base(p), ".ans")
		b, err := os.ReadFile(filepath.Join(src, "tdfiglet/fonts", name))
		if err != nil {
			t.Fatal(err)
		}
		rs, err := ParseTDF(b)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		want, _ := os.ReadFile(p)
		w := parseANSI(string(want))
		var ls []Letter
		for _, l := range Number([]rune("AbHello09!")) {
			f := newTDF(rs[0])
			if f.index(l.R) >= 0 {
				ls = append(ls, l)
			}
		}
		g := newTDF(rs[0]).Line(ls, &Opts{Scale: 1, Smush: -1, Weight: 1})
		if d := firstDiff(g, w); d != "" {
			t.Errorf("%s: %s", name, d)
			continue
		}
		same++
	}
	t.Logf("%d fonts identical", same)
}

func parseANSI(s string) [][]grid.Cell {
	var out [][]grid.Cell
	for _, ln := range strings.Split(strings.Trim(s, "\n"), "\n") {
		out = append(out, (&fig{}).cells([]byte(ln+" @@")))
	}
	return out
}

func firstDiff(g *grid.Grid, w [][]grid.Cell) string {
	for y := 0; y < g.H; y++ {
		if y >= len(w) {
			break
		}
		for x := 0; x < g.W; x++ {
			a := g.C[y*g.W+x]
			var b grid.Cell
			if x < len(w[y]) {
				b = w[y][x]
			}
			if b.R == ' ' || b.R == 0xa0 {
				b.R = 0
			}
			if b.R == 0 && a.R != 0 && strings.ContainsRune(string(CP437[:32]), a.R) {
				continue // tdfiglet cannot show the pictures behind control codes
			}
			if b.BG == VGA[0] {
				b.BG = 0
			}
			if a.R != b.R || a.BG != b.BG || a.R != 0 && a.FG != b.FG {
				return strings.Join([]string{"at", itoa(x), itoa(y), string(max(a.R, 32)), a.FG.String(), a.BG.String(), "want", string(max(b.R, 32)), b.FG.String(), b.BG.String()}, " ")
			}
		}
	}
	return ""
}

func itoa(i int) string { b, _ := json.Marshal(i); return string(b) }
