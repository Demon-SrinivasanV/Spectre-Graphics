package scene

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/grid"
)

// busy maps the scenes being drawn right now to the moment their frame began.
var busy sync.Map

// TestMain stops the whole run if a scene hangs or eats memory, and says which
// one, rather than letting it drag the computer down.
func TestMain(m *testing.M) {
	go func() {
		var ms runtime.MemStats
		for ; ; time.Sleep(50 * time.Millisecond) {
			runtime.ReadMemStats(&ms)
			why := ""
			if ms.HeapAlloc > 600<<20 {
				why = fmt.Sprintf("%d MB in use", ms.HeapAlloc>>20)
			}
			busy.Range(func(k, v any) bool {
				if d := time.Since(v.(time.Time)); d > 8*time.Second {
					why += fmt.Sprintf(" %v: one frame has taken %v", k, d)
				}
				return true
			})
			if why != "" {
				b := make([]byte, 1<<16)
				fmt.Fprintf(os.Stderr, "stopped: %s\n%s\n", why, b[:runtime.Stack(b, true)])
				os.Exit(3)
			}
		}
	}()
	os.Exit(m.Run())
}

// Every scene must survive every canvas size, a pause between frames, and the
// character-only mode, without panicking, hanging or drawing out of bounds.
func TestScenes(t *testing.T) {
	seen := map[string]bool{}
	for _, d := range All() {
		if seen[d.Name] || d.About == "" || d.Group == "" {
			t.Errorf("%s: duplicate name or missing description", d.Name)
		}
		seen[d.Name] = true
		d := d
		t.Run(d.Name, func(t *testing.T) {
			t.Parallel()
			for _, z := range [][3]int{{1, 1, 6}, {2, 9, 6}, {31, 1, 6}, {7, 3, 20}, {80, 24, 120}, {140, 40, 12}} {
				o := Opts{Seed: 3, Chars: z[0] == 7}
				key := fmt.Sprintf("%s %dx%d", d.Name, z[0], z[1])
				busy.Store(key, time.Now())
				s := Start(&d, z[0], z[1], o)
				g := grid.New(z[0], z[1])
				now, most := 0.0, 0
				for i := 0; i < z[2]; i++ {
					dt := 1.0 / 20
					if i == z[2]/2 {
						dt = 3 // the terminal was suspended
					}
					now += dt
					g.Clear()
					busy.Store(key, time.Now())
					s.Frame(g, now, dt)
					if g.W != z[0] || g.H != z[1] || len(g.C) != z[0]*z[1] {
						t.Fatalf("%dx%d: the canvas changed size", z[0], z[1])
					}
					n := 0
					for _, c := range g.C {
						if c.R != 0 && c.R != ' ' || c.BG.Ok() {
							n++
						}
					}
					most = max(most, n)
				}
				busy.Delete(key)
				if z[0] >= 80 && most < 8 {
					t.Errorf("%dx%d: nothing to see (%d cells)", z[0], z[1], most)
				}
			}
		})
	}
	t.Logf("%d scenes", len(seen))
}
