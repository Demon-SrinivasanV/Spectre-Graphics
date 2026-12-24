// Package col holds the colour type used across Spectre Graphics, the colour
// maths (all blending happens in OKLab so gradients stay clean) and the
// conversion to the escape codes each class of terminal understands.
package col

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// C is a packed colour. The zero value means "no colour set".
type C uint32

const isSet C = 1 << 24

// RGB builds a colour from 8-bit channels.
func RGB(r, g, b uint8) C { return isSet | C(r)<<16 | C(g)<<8 | C(b) }

// Hex builds a colour from a 0xRRGGBB literal.
func Hex(v uint32) C { return isSet | C(v&0xffffff) }

// Ok reports whether the colour is set.
func (c C) Ok() bool { return c&isSet != 0 }

// RGB returns the 8-bit channels.
func (c C) RGB() (r, g, b uint8) { return uint8(c >> 16), uint8(c >> 8), uint8(c) }

// String returns #rrggbb, or "none".
func (c C) String() string {
	if !c.Ok() {
		return "none"
	}
	return fmt.Sprintf("#%06x", uint32(c)&0xffffff)
}

// ---- sRGB <-> OKLab ---------------------------------------------------------

var toLin [256]float64
var fromLin [4097]uint8
var linOnce sync.Once

func linInit() {
	for i := range toLin {
		v := float64(i) / 255
		if v <= 0.04045 {
			toLin[i] = v / 12.92
		} else {
			toLin[i] = math.Pow((v+0.055)/1.055, 2.4)
		}
	}
	for i := range fromLin {
		v := float64(i) / 4096
		if v <= 0.0031308 {
			v *= 12.92
		} else {
			v = 1.055*math.Pow(v, 1/2.4) - 0.055
		}
		fromLin[i] = uint8(math.Round(v * 255))
	}
}

func unlin(v float64) uint8 {
	if !(v > 0) {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return fromLin[int(v*4096+0.5)]
}

// Lab is a colour in OKLab space.
type Lab struct{ L, A, B float64 }

// Lab converts to OKLab.
func (c C) Lab() Lab {
	linOnce.Do(linInit)
	r8, g8, b8 := c.RGB()
	r, g, b := toLin[r8], toLin[g8], toLin[b8]
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	return Lab{
		0.2104542553*l + 0.7936177850*m - 0.0040720468*s,
		1.9779984951*l - 2.4285922050*m + 0.4505937099*s,
		0.0259040371*l + 0.7827717662*m - 0.8086757660*s,
	}
}

// C converts back to a packed colour, clipping to the sRGB gamut.
func (o Lab) C() C {
	linOnce.Do(linInit)
	l := o.L + 0.3963377774*o.A + 0.2158037573*o.B
	m := o.L - 0.1055613458*o.A - 0.0638541728*o.B
	s := o.L - 0.0894841775*o.A - 1.2914855480*o.B
	l, m, s = l*l*l, m*m*m, s*s*s
	return RGB(
		unlin(4.0767416621*l-3.3077115913*m+0.2309699292*s),
		unlin(-1.2684380046*l+2.6097574011*m-0.3413193965*s),
		unlin(-0.0041960863*l-0.7034186147*m+1.7076147010*s),
	)
}

// Mix blends a towards b by t (0..1) in OKLab. An unset colour yields the other.
func Mix(a, b C, t float64) C {
	switch {
	case !a.Ok():
		return b
	case !b.Ok() || t <= 0:
		return a
	case t >= 1:
		return b
	}
	x, y := a.Lab(), b.Lab()
	return Lab{x.L + (y.L-x.L)*t, x.A + (y.A-x.A)*t, x.B + (y.B-x.B)*t}.C()
}

// Lerp blends quickly in plain RGB; used inside per-pixel animation loops.
func Lerp(a, b C, t float64) C {
	if t <= 0 || !b.Ok() {
		return a
	}
	if t >= 1 || !a.Ok() {
		return b
	}
	k := int32(t * 256)
	f := func(sh uint) C {
		x, y := int32(a>>sh&255), int32(b>>sh&255)
		return C(x+(y-x)*k>>8) << sh
	}
	return isSet | f(16) | f(8) | f(0)
}

// Scale multiplies brightness by f, clamping each channel.
func (c C) Scale(f float64) C {
	if !c.Ok() {
		return c
	}
	r, g, b := c.RGB()
	k := func(v uint8) uint8 {
		x := float64(v) * f
		if x > 255 {
			return 255
		}
		if x < 0 {
			return 0
		}
		return uint8(x)
	}
	return RGB(k(r), k(g), k(b))
}

// Add sums two colours channel by channel (light adding to light).
func (c C) Add(o C) C {
	if !c.Ok() {
		return o
	}
	if !o.Ok() {
		return c
	}
	r1, g1, b1 := c.RGB()
	r2, g2, b2 := o.RGB()
	k := func(a, b uint8) uint8 {
		s := int(a) + int(b)
		if s > 255 {
			s = 255
		}
		return uint8(s)
	}
	return RGB(k(r1, r2), k(g1, g2), k(b1, b2))
}

// Lum is the perceived lightness, 0..1.
func (c C) Lum() float64 { return c.Lab().L }

// WithLum keeps hue and chroma but moves lightness to l.
func (c C) WithLum(l float64) C {
	o := c.Lab()
	if o.L > 0.001 && l < o.L {
		k := l / o.L
		o.A *= k
		o.B *= k
	}
	o.L = l
	return o.C()
}

// HSV builds a colour from hue (0..1, wraps), saturation and value.
func HSV(h, s, v float64) C {
	h = (h - math.Floor(h)) * 6
	i := math.Floor(h)
	f := h - i
	p, q, t := v*(1-s), v*(1-s*f), v*(1-s*(1-f))
	var r, g, b float64
	switch int(i) % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	default:
		r, g, b = v, p, q
	}
	return RGB(uint8(clamp01(r)*255+.5), uint8(clamp01(g)*255+.5), uint8(clamp01(b)*255+.5))
}

// HSL builds a colour from hue (0..1), saturation and lightness.
func HSL(h, s, l float64) C {
	v := l + s*math.Min(l, 1-l)
	sv := 0.0
	if v > 0 {
		sv = 2 * (1 - l/v)
	}
	return HSV(h, sv, v)
}

// LCH builds a colour from OKLCH lightness, chroma and hue (0..1).
func LCH(l, c, h float64) C {
	s, k := math.Sincos(h * 2 * math.Pi)
	return Lab{l, c * k, c * s}.C()
}

func clamp01(v float64) float64 {
	if !(v > 0) { // also true for NaN
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ---- parsing ----------------------------------------------------------------

// Parse understands names, #rgb, #rrggbb, rgb(…), hsl(…), hsv(…), oklch(…)
// and plain 0-255 palette numbers. "none" and "default" give the unset colour.
func Parse(s string) (C, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "", "none", "default", "transparent":
		return 0, nil
	}
	if s[0] == '#' {
		h := s[1:]
		if len(h) == 3 {
			h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
		}
		v, err := strconv.ParseUint(h, 16, 32)
		if err != nil || len(h) != 6 {
			return 0, fmt.Errorf("bad hex colour %q (want #rgb or #rrggbb)", s)
		}
		return Hex(uint32(v)), nil
	}
	if i := strings.IndexByte(s, '('); i > 0 && strings.HasSuffix(s, ")") {
		p := strings.FieldsFunc(s[i+1:len(s)-1], func(r rune) bool { return r == ',' || r == ' ' || r == '/' || r == ';' })
		if len(p) < 3 {
			return 0, fmt.Errorf("bad colour %q (want three values)", s)
		}
		var v [3]float64
		var share [3]bool // given in percent
		for j := range v {
			share[j] = strings.HasSuffix(p[j], "%")
			t := strings.TrimSuffix(strings.TrimSuffix(p[j], "%"), "deg")
			f, err := strconv.ParseFloat(t, 64)
			if err != nil {
				return 0, fmt.Errorf("bad number %q in colour %q", p[j], s)
			}
			v[j] = f
		}
		pc := func(x float64) float64 {
			if x > 1 {
				x /= 100
			}
			return clamp01(x)
		}
		switch strings.TrimSuffix(s[:i], "a") {
		case "rgb":
			b := func(i int) uint8 {
				if share[i] {
					v[i] = v[i] * 255 / 100
				}
				return uint8(math.Max(0, math.Min(255, math.Round(v[i]))))
			}
			return RGB(b(0), b(1), b(2)), nil
		case "hsl":
			return HSL(v[0]/360, pc(v[1]), pc(v[2])), nil
		case "hsv", "hsb":
			return HSV(v[0]/360, pc(v[1]), pc(v[2])), nil
		case "oklch", "lch":
			if share[1] { // in CSS, 100% is a chroma of 0.4
				v[1] *= 0.004
			}
			return LCH(pc(v[0]), v[1], v[2]/360), nil
		}
		return 0, fmt.Errorf("unknown colour function in %q", s)
	}
	if n, err := strconv.Atoi(s); err == nil && n >= 0 && n < 256 && len(s) <= 3 {
		return Xterm(uint8(n)), nil
	}
	if c, ok := named()[strings.NewReplacer("-", "", "_", "", " ", "").Replace(s)]; ok {
		return c, nil
	}
	if v, err := strconv.ParseUint(s, 16, 32); err == nil && len(s) == 6 {
		return Hex(uint32(v)), nil
	}
	if m := Suggest(s, Names()); m != "" {
		return 0, fmt.Errorf("unknown colour %q (did you mean %q?)", s, m)
	}
	return 0, fmt.Errorf("unknown colour %q", s)
}

// Names lists every named colour, in definition order.
func Names() []string {
	f := strings.Fields(cssColors)
	out := make([]string, 0, len(f)/2)
	for i := 0; i < len(f); i += 2 {
		out = append(out, f[i])
	}
	return out
}

var nameOnce sync.Once
var nameMap map[string]C

func named() map[string]C {
	nameOnce.Do(func() {
		f := strings.Fields(cssColors)
		nameMap = make(map[string]C, len(f)/2)
		for i := 0; i+1 < len(f); i += 2 {
			v, _ := strconv.ParseUint(f[i+1], 16, 32)
			nameMap[f[i]] = Hex(uint32(v))
		}
	})
	return nameMap
}

// ---- terminal encoding ------------------------------------------------------

// Depth is how many colours the terminal can show.
type Depth uint8

// Colour depths, from none to 24-bit.
const (
	Mono Depth = iota
	C16
	C256
	True
)

func (d Depth) String() string {
	return [...]string{"no colour", "16 colours", "256 colours", "truecolor (16.7 million)"}[d]
}

// ANSI16 is the VGA palette, which is also what TheDraw fonts use.
var ANSI16 = [16]C{
	Hex(0x000000), Hex(0xaa0000), Hex(0x00aa00), Hex(0xaa5500), Hex(0x0000aa), Hex(0xaa00aa), Hex(0x00aaaa), Hex(0xaaaaaa),
	Hex(0x555555), Hex(0xff5555), Hex(0x55ff55), Hex(0xffff55), Hex(0x5555ff), Hex(0xff55ff), Hex(0x55ffff), Hex(0xffffff),
}

var cube = [6]uint8{0, 95, 135, 175, 215, 255}

// Xterm returns entry n of the 256-colour palette.
func Xterm(n uint8) C {
	switch {
	case n < 16:
		return ANSI16[n]
	case n < 232:
		n -= 16
		return RGB(cube[n/36], cube[n/6%6], cube[n%6])
	}
	v := 8 + 10*(n-232)
	return RGB(v, v, v)
}

func dist(a, b C) int {
	r1, g1, b1 := a.RGB()
	r2, g2, b2 := b.RGB()
	rm := (int(r1) + int(r2)) / 2
	dr, dg, db := int(r1)-int(r2), int(g1)-int(g2), int(b1)-int(b2)
	return (512+rm)*dr*dr>>8 + 4*dg*dg + (767-rm)*db*db>>8
}

func near6(v uint8) uint8 {
	switch {
	case v < 48:
		return 0
	case v < 115:
		return 1
	}
	return (v - 35) / 40
}

// To256 maps a colour to the closest xterm-256 entry.
func To256(c C) uint8 {
	r, g, b := c.RGB()
	ri, gi, bi := near6(r), near6(g), near6(b)
	cb := 16 + 36*ri + 6*gi + bi
	av := (int(r) + int(g) + int(b)) / 3
	gr := (av - 3) / 10
	if gr < 0 {
		gr = 0
	}
	if gr > 23 {
		gr = 23
	}
	gx := uint8(232 + gr)
	if dist(c, Xterm(gx)) < dist(c, Xterm(cb)) {
		return gx
	}
	return cb
}

// To16 maps a colour to one of the 16 basic ones, keeping hue where it can.
func To16(c C) uint8 {
	o := c.Lab()
	ch := math.Hypot(o.A, o.B)
	if ch < 0.04 {
		switch {
		case o.L < 0.25:
			return 0
		case o.L < 0.55:
			return 8
		case o.L < 0.85:
			return 7
		}
		return 15
	}
	best, bd := uint8(0), math.Inf(1)
	for i := 1; i < 16; i++ {
		if i == 7 || i == 8 || i == 15 {
			continue
		}
		p := ANSI16[i].Lab()
		pc := math.Hypot(p.A, p.B)
		dh := (o.A*p.A + o.B*p.B) / (ch * pc) // cosine of the hue difference
		d := (1-dh)*3 + math.Abs(o.L-p.L)
		if d < bd {
			best, bd = uint8(i), d
		}
	}
	return best
}

var lut256 [1 << 15]uint16
var lut16 [1 << 15]uint8
var lutMu sync.Mutex

func q15(c C) int {
	r, g, b := c.RGB()
	return int(r>>3)<<10 | int(g>>3)<<5 | int(b>>3)
}

// AppendSGR appends the parameter list (without ESC[ or m) selecting c as the
// foreground, or as the background when bg is true.
func (d Depth) AppendSGR(b []byte, c C, bg bool) []byte {
	base := 30
	if bg {
		base = 40
	}
	if !c.Ok() || d == Mono {
		return strconv.AppendInt(b, int64(base+9), 10)
	}
	switch d {
	case True:
		r, g, bl := c.RGB()
		b = strconv.AppendInt(b, int64(base+8), 10)
		b = append(b, ";2;"...)
		b = strconv.AppendInt(b, int64(r), 10)
		b = append(b, ';')
		b = strconv.AppendInt(b, int64(g), 10)
		b = append(b, ';')
		return strconv.AppendInt(b, int64(bl), 10)
	case C256:
		k := q15(c)
		lutMu.Lock()
		v := lut256[k]
		if v == 0 {
			v = uint16(To256(c)) + 1
			lut256[k] = v
		}
		lutMu.Unlock()
		b = strconv.AppendInt(b, int64(base+8), 10)
		b = append(b, ";5;"...)
		return strconv.AppendInt(b, int64(v-1), 10)
	}
	k := q15(c)
	lutMu.Lock()
	v := lut16[k]
	if v == 0 {
		v = To16(c) + 1
		lut16[k] = v
	}
	lutMu.Unlock()
	n := int(v - 1)
	if n >= 8 {
		n += 60 - 8
	}
	return strconv.AppendInt(b, int64(base+n), 10)
}
