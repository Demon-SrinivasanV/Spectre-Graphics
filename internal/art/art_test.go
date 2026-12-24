package art

import (
	"math/rand"
	"sync"
	"testing"
)

func TestGallery(t *testing.T) {
	all := All()
	if len(all) < 2200 {
		t.Errorf("only %d pieces", len(all))
	}
	seen := map[string]bool{}
	for _, p := range all {
		k := p.Kind + ":" + p.ID
		if seen[k] || p.Title == "" || p.Group == "" {
			t.Errorf("%s: repeated, or without a title or group", k)
		}
		seen[k] = true
		if q, err := Find(k); err != nil || q != p {
			t.Errorf("%s finds %v, %v", k, q, err)
		}
	}
	var wg sync.WaitGroup
	const workers = 4
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for n := w; n < len(all); n += workers {
				p := all[n]
				for _, z := range []Size{{}, {W: 30, H: 10}, {W: 7}, {H: 3}, {Scale: 1.5}} {
					if n%4 != 0 && z.Scale > 1 { // a sample is enough
						continue
					}
					g, err := p.Draw(z)
					if err != nil {
						t.Errorf("%s:%s %+v: %v", p.Kind, p.ID, z, err)
						continue
					}
					if z.W > 0 && g.W > z.W || z.H > 0 && g.H > z.H {
						t.Errorf("%s:%s does not fit: %d×%d for %+v", p.Kind, p.ID, g.W, g.H, z)
					}
					ink := 0
					for i := range g.C {
						if !g.C[i].Empty() {
							ink++
						}
					}
					if ink == 0 && z.W != 7 && z.H != 3 {
						t.Errorf("%s:%s is empty at %+v", p.Kind, p.ID, z)
					}
				}
			}
		}(w)
	}
	wg.Wait()
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 50; i++ {
		if Random(r) == nil {
			t.Fatal("no piece")
		}
	}
	if _, err := Find("nosuchthing"); err == nil {
		t.Error("found something that is not there")
	}
}

// The fifteen drawings of the first version have to stay.
func TestOriginals(t *testing.T) {
	n := 0
	for _, p := range All() {
		if p.Group == "originals" {
			n++
		}
	}
	if n != 15 {
		t.Errorf("%d of 15 original drawings", n)
	}
}
