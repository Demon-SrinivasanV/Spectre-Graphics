// Package spin holds the little animations that say "still working".
package spin

import (
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// Spinner is a loop of short frames.
type Spinner struct {
	Name   string
	Step   time.Duration
	Frames []string
	Width  int // columns of the widest frame
}

var (
	once sync.Once
	list []*Spinner
)

// All lists the spinners, our own first.
func All() []*Spinner {
	once.Do(func() {
		p, err := font.Archive()
		if err != nil {
			return
		}
		for i := range p.Entries {
			if e := &p.Entries[i]; e.NS == 'd' && e.ID == "spinners" {
				if b, err := p.Read(e); err == nil {
					list = parse(string(b))
				}
			}
		}
	})
	return list
}

func parse(s string) (o []*Spinner) {
	for _, ln := range strings.Split(s, "\n") {
		f := strings.Split(ln, "\t")
		if len(f) < 3 || strings.HasPrefix(ln, "#") {
			continue
		}
		ms, err := strconv.Atoi(f[1])
		if err != nil || ms < 1 {
			continue
		}
		sp := &Spinner{Name: f[0], Step: time.Duration(ms) * time.Millisecond, Frames: f[2:]}
		for _, r := range sp.Frames {
			sp.Width = max(sp.Width, grid.StringWidth(r))
		}
		o = append(o, sp)
	}
	return o
}

// Find returns a spinner by name; "random" picks one.
func Find(name string) *Spinner {
	a := All()
	if name == "random" && len(a) > 0 {
		return a[rand.Intn(len(a))]
	}
	for _, s := range a {
		if s.Name == font.Slug(name) {
			return s
		}
	}
	return nil
}

// Suggest names the closest spinner to a mistyped one.
func Suggest(name string) string {
	var n []string
	for _, s := range All() {
		n = append(n, s.Name)
	}
	return col.Suggest(font.Slug(name), n)
}

// At returns the frame to show after d.
func (s *Spinner) At(d time.Duration) string {
	return s.Frames[int(d/s.Step)%len(s.Frames)]
}

// ASCII reports whether every frame survives a terminal without Unicode.
func (s *Spinner) ASCII() bool {
	for _, f := range s.Frames {
		for _, r := range f {
			if r > 126 {
				return false
			}
		}
	}
	return true
}
