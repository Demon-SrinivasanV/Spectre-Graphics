package scene

import (
	"math"
	"strings"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// logoTime is how long the logo takes until it repeats exactly.
const logoTime = 6

func init() {
	add("logo", "spooky", "Spectre Graphics, and the ghost that lives there", func(e *Env) Scene {
		gr := e.grad("#7df3ff,#6aa8ff,#8f7bff,#d06bff,#ff7ad9,#d06bff,#8f7bff,#6aa8ff:loop")
		words := []string{"SPECTRE", "GRAPHICS"}
		if e.Text != "" {
			words = strings.Split(e.Text, "\n")
		}
		text, gap, r := logoText(words, e.W, e.H)
		wide := int(2*r+0.5) + 3 // room for the ghost
		if r == 0 {
			wide = 0
		}
		b := &Buf{}
		return F(func(g *grid.Grid, t, dt float64) {
			if b.W != g.W || b.H != g.H*2 {
				b.W, b.H = g.W, g.H*2
				b.P = make([]col.C, b.W*b.H)
			}
			b.Clear()
			a := 2 * math.Pi * t / logoTime
			for i := 0; i < g.W*g.H/34; i++ { // stars, each with a beat of its own
				x, y := int(hash(i, 1)*float64(g.W)), int(hash(i, 2)*float64(g.H))
				k := 0.18 + 0.62*math.Pow(0.5+0.5*sin(a*float64(1+i%3)+hash(i, 3)*7), 3)
				g.Set(x, y, []rune(".·.+·*")[i%6], col.Lerp(col.Hex(0x9ab0ff), col.Hex(0xffd8f4), hash(i, 4)).Scale(k))
			}
			x0, y0 := (g.W-text.W-wide)/2, (g.H-text.H)/2
			if wide > 0 {
				house(b, x0+wide/2, g.H+int(math.Round(sin(a*2)*1.6)), r, t)
				b.over(g)
			}
			for y := 0; y < text.H; y++ {
				for x := 0; x < text.W; x++ {
					if c := text.At(x, y); !c.Empty() {
						f := gr.At(frac(float64(x+3*y)/float64(text.W+8) - t/logoTime + 1))
						if y >= gap { // the second line is a little calmer
							f = col.Lerp(f, col.Hex(0xffffff), 0.12)
						}
						g.Set(x0+wide+x, y0+y, c.R, f)
					}
				}
			}
		})
	})
}

// logoText sets the words one below the other, in the largest font that leaves
// room for the ghost. It also returns the row on which the second line starts and
// half the width of the ghost, 0 if there is no room at all.
func logoText(words []string, w, h int) (best *grid.Grid, gap int, r float64) {
	best = grid.New(1, 1)
	for _, id := range []string{"pagga", "calvin-s", "ansi-shadow", "delta-corps-priest-1"} {
		n, err := font.Find(id)
		if err != nil {
			continue
		}
		f, err := n.Open()
		if err != nil {
			continue
		}
		var ls []*grid.Grid
		tw, th := 0, 0
		for _, s := range words {
			t := font.Defaults()
			l := font.Set(font.Number([]rune(s)), f, &t).Trim()
			ls = append(ls, l)
			tw, th = max(tw, l.W), th+l.H
		}
		k := math.Min(float64(th)*0.9, 15)
		fits := tw+int(2*k+0.5)+3 <= w && th < h
		if len(ls) == 0 || best.W > 1 && !fits {
			break
		}
		if fits {
			r = k
		}
		best, gap = grid.New(tw, th), ls[0].H
		y := 0
		for _, l := range ls {
			best.Blit(l, (tw-l.W)/2, y)
			y += l.H
		}
	}
	return best, gap, r
}

// house draws the ghost of the house: r is half its width in pixels. The face
// sits on whole pixels, so that it keeps its shape while the ghost floats.
func house(b *Buf, cx, cy int, r, t float64) {
	body := [4]col.C{col.Hex(0xffffff), col.Hex(0xe2eaff), col.Hex(0xb0bcff), col.Hex(0xa884ff)}
	dark, a := col.Hex(0x1a1440), 2*math.Pi*t/logoTime
	px := func(f float64, least int) int { return max(least, int(math.Round(f*r))) }
	look := px(0.07, 0)
	ex, ew, eh, ey := px(0.30, 2), px(0.26, 1), px(0.42, 2), cy-px(0.45, 1) // eyes: place, size and upper edge
	mw, mh, my := px(0.17, 1), px(0.14, 1), cy+px(0.13, 1)                  // mouth
	kw, kh, ky := px(0.22, 1), px(0.12, 1), cy+px(0.05, 0)                  // cheeks
	blink := frac(t/logoTime*2+0.2) < 0.035 || frac(t/logoTime+0.86) < 0.02
	in := func(x, y, l, t, w, h int) bool { return x >= l && x < l+w && y >= t && y < t+h }
	for y := cy - int(r*1.4); y <= cy+int(r*1.4); y++ {
		for x := cx - int(r*1.2); x <= cx+int(r*1.2); x++ {
			u, v := (float64(x-cx)+0.5)/r, (float64(y-cy)+0.5)/r
			half := 0.80 + 0.05*clamp(v)
			side := math.Copysign(1, u)
			arm := math.Hypot((math.Abs(u)-0.86)/0.17, (v-0.30-0.05*sin(a*2+side))/0.12)
			switch top := v + 0.32; {
			case top < 0 && u*u/0.64+top*top/0.80 < 1, top >= 0 && math.Abs(u) < half && v < 0.95+0.12*sin(u*12+a*3), arm < 1:
			default:
				if d := math.Hypot(u, math.Min(v, 0)*0.95) - 0.84; d < 0.16 && v < 0.75 { // a faint light around it
					b.Set(x, y, col.Lerp(col.Hex(0x2c2660), col.Hex(0x15132a), clamp(d/0.16)))
				}
				continue
			}
			k := clamp((v+1.2)/2.25) * 3
			i := min(int(k), 2)
			c := col.Lerp(body[i], body[i+1], k-float64(i)).Scale(1 - 0.18*clamp(math.Abs(u+0.22)*1.3-0.35))
			for _, m := range [2]int{-1, 1} {
				l := cx + m*ex - ew/2 + look
				if m > 0 && ew%2 != 0 { // keep the face even
					l--
				}
				switch {
				case blink:
					if in(x, y, l, ey+eh/2, ew, max(1, eh/5)) {
						c = dark
					}
				case ew > 3 && (x == l || x == l+ew-1) && (y == ey || y == ey+eh-1): // round corners
				case eh > 4 && in(x, y, l+ew/4, ey+1, max(1, ew/3), max(1, eh/4)):
					c = col.Hex(0xffffff)
				case in(x, y, l, ey, ew, eh):
					c = dark
				}
				if ky > ey+eh/2 && in(x, y, cx+m*(ex+px(0.20, 1))-kw/2+look, ky, kw, kh) {
					c = col.Hex(0xff9ac8)
				}
			}
			if in(x, y, cx-(mw+1)/2+look, my, mw, mh) {
				c = col.Hex(0x3a2a6a)
			}
			b.Set(x, y, c)
		}
	}
}

// over puts the pixels that are set on top of a canvas and leaves the rest of it alone.
func (b *Buf) over(g *grid.Grid) {
	o := grid.New(g.W, g.H)
	b.Blit(o)
	for i := range o.C {
		if x, y := i%g.W, i/g.W; b.P[2*y*b.W+x].Ok() || b.P[(2*y+1)*b.W+x].Ok() {
			g.C[i] = o.C[i]
		}
	}
}
