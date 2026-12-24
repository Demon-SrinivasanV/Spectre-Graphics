package spin

import (
	"testing"
	"time"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

func TestSpinners(t *testing.T) {
	seen := map[string]bool{}
	ascii := 0
	for _, s := range All() {
		if s.Name != font.Slug(s.Name) || seen[s.Name] {
			t.Errorf("%q is a bad or repeated name", s.Name)
		}
		seen[s.Name] = true
		if len(s.Frames) < 2 || s.Step < 10*time.Millisecond || s.Step > 3*time.Second {
			t.Errorf("%s: %d frames, %v each", s.Name, len(s.Frames), s.Step)
		}
		if s.ASCII() {
			ascii++
		}
		for n, f := range s.Frames {
			if w := grid.StringWidth(f); w > s.Width || w == 0 && s.Width == 0 {
				t.Errorf("%s: frame %d is %d wide, not %d", s.Name, n, w, s.Width)
			}
			if s.At(time.Duration(n+3*len(s.Frames))*s.Step) != f {
				t.Errorf("%s: frame %d is not shown when it should be", s.Name, n)
			}
		}
		if Find(s.Name) != s {
			t.Errorf("%s cannot be found", s.Name)
		}
	}
	if len(seen) < 130 || ascii < 10 {
		t.Errorf("%d spinners, %d of them plain ASCII", len(seen), ascii)
	}
	if Find("nosuch") != nil || Suggest("mooon") != "moon" {
		t.Error("lookup")
	}
}
