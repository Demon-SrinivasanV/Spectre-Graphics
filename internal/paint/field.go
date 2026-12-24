package paint

import "math"

// Point is one spot being coloured. X and Y run from 0 to 1 across the region
// (the whole piece, or a single letter, word or line).
type Point struct {
	X, Y    float64
	CX, CY  int     // canvas column and row
	W, H    float64 // region size in columns and rows
	L, D, N int     // letter, word and line, counted from 0
	Ink     float64 // how dense the character is, 0..1
	Edge    float64 // distance to the nearest gap, in columns
	T       float64 // seconds, for maps that move on their own
	A       float64 // angle in radians, for the angle map
}

// aspect-corrected offsets from the middle, about -1..1 at the furthest edge.
func (p *Point) polar() (dx, dy, r float64) {
	w, h := p.W, p.H*2
	m := math.Max(math.Max(w, h), 1)
	dx, dy = (p.X-0.5)*w/m*2, (p.Y-0.5)*h/m*2
	return dx, dy, math.Hypot(dx, dy)
}

// Map turns positions into places along a gradient.
type Map struct {
	Name  string
	About string
	Steps bool // picks whole swatches instead of blending
	F     func(p *Point) float64
}

func tri(v float64) float64 { return math.Abs(v-2*math.Floor(v/2)-1)*-1 + 1 }

// Maps lists every way of laying a gradient over text or art.
var Maps = []Map{
	{"horizontal", "streaks left to right", false, func(p *Point) float64 { return p.X }},
	{"vertical", "streaks top to bottom", false, func(p *Point) float64 { return p.Y }},
	{"diagonal", "corner to corner, down and right", false, func(p *Point) float64 { return (p.X*p.W + p.Y*p.H*2) / math.Max(1, p.W+p.H*2) }},
	{"antidiagonal", "corner to corner, up and right", false, func(p *Point) float64 { return (p.X*p.W + (1-p.Y)*p.H*2) / math.Max(1, p.W+p.H*2) }},
	{"angle", "any direction, set with --angle", false, func(p *Point) float64 {
		c, s := math.Cos(p.A), math.Sin(p.A)
		w, h := p.W, p.H*2
		reach := math.Abs(c)*w + math.Abs(s)*h
		return ((p.X-0.5)*w*c+(p.Y-0.5)*h*s)/math.Max(reach, 1) + 0.5
	}},
	{"radial", "rings out from the middle", false, func(p *Point) float64 { _, _, r := p.polar(); return r }},
	{"diamond", "diamonds out from the middle", false, func(p *Point) float64 { x, y, _ := p.polar(); return math.Abs(x) + math.Abs(y) }},
	{"square", "nested boxes", false, func(p *Point) float64 { return math.Max(math.Abs(p.X-0.5), math.Abs(p.Y-0.5)) * 2 }},
	{"conic", "sweeps around the middle like a clock hand", false, func(p *Point) float64 { x, y, _ := p.polar(); return math.Atan2(y, x)/(2*math.Pi) + 0.5 }},
	{"spiral", "winds outwards", false, func(p *Point) float64 { x, y, r := p.polar(); return math.Atan2(y, x)/(2*math.Pi) + 0.5 + r*1.5 }},
	{"mirror", "edges to middle and back", false, func(p *Point) float64 { return 1 - math.Abs(p.X*2-1) }},
	{"split", "one colour above, the next below", true, func(p *Point) float64 { return math.Floor(p.Y * 2) }},
	{"letter", "one colour per letter", true, func(p *Point) float64 { return float64(p.L) }},
	{"word", "one colour per word", true, func(p *Point) float64 { return float64(p.D) }},
	{"line", "one colour per line", true, func(p *Point) float64 { return float64(p.N) }},
	{"row", "one colour per row of characters", true, func(p *Point) float64 { return float64(p.CY) }},
	{"column", "one colour per column", true, func(p *Point) float64 { return float64(p.CX) }},
	{"checker", "chessboard of two or more colours", true, func(p *Point) float64 { return float64((p.CX/2 + p.CY) % 1024) }},
	{"stripes", "slanted candy-cane stripes", true, func(p *Point) float64 { return math.Floor(float64(p.CX+p.CY*2) / 4) }},
	{"confetti", "random colour for every character", true, func(p *Point) float64 { return hash(p.CX, p.CY) * 997 }},
	{"shuffle", "random colour for every letter", true, func(p *Point) float64 { return hash(p.L*7+3, p.L) * 997 }},
	{"wave", "horizontal streaks that ripple", false, func(p *Point) float64 {
		return p.X + 0.12*math.Sin(p.Y*p.H*0.9+p.T*2)
	}},
	{"ripple", "rings on water", false, func(p *Point) float64 { _, _, r := p.polar(); return 0.5 + 0.5*math.Sin(r*9-p.T*3) }},
	{"zigzag", "lightning-shaped bands", false, func(p *Point) float64 { return p.X*2 + tri(float64(p.CY)*0.5)*0.12 }},
	{"plasma", "demoscene plasma", false, func(p *Point) float64 {
		x, y, t := float64(p.CX)*0.09, p.Y*p.H*0.19, p.T*0.7
		v := math.Sin(x+t) + math.Sin(y+t*1.3) + math.Sin((x+y)*0.7+t*0.8) + math.Sin(math.Hypot(x-3, y-2)+t)
		return v/8 + 0.5
	}},
	{"noise", "soft clouds of colour", false, func(p *Point) float64 { return FBM(float64(p.CX)*0.06+p.T*0.25, p.Y*p.H*0.13, p.T*0.15) }},
	{"marble", "veined stone", false, func(p *Point) float64 {
		x, y := float64(p.CX)*0.05, p.Y*p.H*0.1
		return 0.5 + 0.5*math.Sin((x+y)*2+6*FBM(x, y, p.T*0.1))
	}},
	{"wood", "growth rings", false, func(p *Point) float64 {
		x, y := float64(p.CX)*0.04, p.Y*p.H*0.3
		v := math.Hypot(x-1.2, y*0.4) * 3
		v += FBM(x*2, y, 0) * 1.5
		return v - math.Floor(v)
	}},
	{"flames", "hot below, flickering above", false, func(p *Point) float64 {
		n := FBM(float64(p.CX)*0.12, p.Y*p.H*0.25+p.T*2.2, p.T*0.4)
		return clamp(p.Y*0.9 + (n-0.5)*0.9)
	}},
	{"bevel", "from the edge of each stroke inwards", false, func(p *Point) float64 { return clamp((p.Edge - 0.5) / 3) }},
	{"ink", "by how dense each character is", false, func(p *Point) float64 { return p.Ink }},
	{"scan", "bright and dark scan lines", true, func(p *Point) float64 { return float64(p.CY % 2) }},
	{"rain", "separate drips down every column", false, func(p *Point) float64 {
		return p.Y*0.7 - p.T*(0.3+hash(p.CX, 1)*0.5) + hash(p.CX, 2)
	}},
}

// ByName finds a map; short forms and common synonyms work too.
func ByName(s string) *Map {
	if a, ok := alias[s]; ok {
		s = a
	}
	for i := range Maps {
		if Maps[i].Name == s {
			return &Maps[i]
		}
	}
	return nil
}

var alias = map[string]string{
	"h": "horizontal", "x": "horizontal", "lr": "horizontal", "across": "horizontal", "v": "vertical", "y": "vertical", "tb": "vertical",
	"down": "vertical", "d": "diagonal", "diag": "diagonal", "a": "antidiagonal", "anti": "antidiagonal", "r": "radial", "circle": "radial",
	"letters": "letter", "char": "letter", "chars": "letter", "l": "letter", "words": "word", "w": "word", "lines": "line", "rows": "row",
	"columns": "column", "cols": "column", "col": "column", "random": "shuffle", "check": "checker", "stripe": "stripes", "fire": "flames",
	"clouds": "noise", "box": "square", "cone": "conic", "sweep": "conic", "edge": "bevel", "middle": "mirror", "center": "mirror",
}

// Names lists the map names in display order.
func Names() []string {
	o := make([]string, len(Maps))
	for i, m := range Maps {
		o[i] = m.Name
	}
	return o
}

func clamp(v float64) float64 {
	if !(v > 0) { // also true for NaN
		return 0
	}
	return math.Min(1, v)
}

// hash gives a repeatable pseudo-random value in 0..1 for a pair of integers.
func hash(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ h>>13) * 1274126177
	return float64((h^h>>16)&0xffffff) / 0x1000000
}

func hash3(x, y, z int) float64 { return hash(x+z*7919, y-z*104729) }

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

// Noise is smooth value noise in 0..1.
func Noise(x, y, z float64) float64 {
	fx, fy, fz := math.Floor(x), math.Floor(y), math.Floor(z)
	ix, iy, iz := int(fx), int(fy), int(fz)
	u, v, w := smooth(x-fx), smooth(y-fy), smooth(z-fz)
	l := func(a, b, t float64) float64 { return a + (b-a)*t }
	p := func(k int) float64 {
		return l(l(hash3(ix, iy, k), hash3(ix+1, iy, k), u), l(hash3(ix, iy+1, k), hash3(ix+1, iy+1, k), u), v)
	}
	if w == 0 {
		return p(iz)
	}
	return l(p(iz), p(iz+1), w)
}

// FBM layers three octaves of Noise.
func FBM(x, y, z float64) float64 {
	return Noise(x, y, z)*0.57 + Noise(x*2.1+5, y*2.1, z*1.3)*0.29 + Noise(x*4.3, y*4.3+9, z*1.7)*0.14
}
