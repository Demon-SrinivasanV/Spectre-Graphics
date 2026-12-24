package col

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// Gradient is an ordered set of colours that can be read smoothly (At) or as
// discrete swatches (Pick).
type Gradient struct {
	Name, Group string
	Stops       []C
	Cyclic      bool // the last stop flows back into the first
	Hard        bool // no blending between stops
	lut         atomic.Pointer[[lutN]C]
}

const lutN = 512

// table returns the finished blend, which is worked out on first use. Two
// goroutines may both do that; they come to the same result.
func (g *Gradient) table() *[lutN]C {
	if t := g.lut.Load(); t != nil {
		return t
	}
	t := new([lutN]C)
	g.build(t)
	g.lut.Store(t)
	return t
}

func (g *Gradient) build(lut *[lutN]C) {
	n := len(g.Stops)
	if n == 0 {
		return
	}
	labs := make([]Lab, n)
	for i, c := range g.Stops {
		labs[i] = c.Lab()
	}
	seg := n - 1
	if g.Cyclic {
		seg = n
	}
	for i := range lut {
		if g.Hard || seg == 0 {
			lut[i] = g.Stops[i*n/lutN]
			continue
		}
		f := float64(i) / (lutN - 1) * float64(seg)
		k := int(f)
		if k >= seg {
			k = seg - 1
		}
		f -= float64(k)
		a, b := labs[k%n], labs[(k+1)%n]
		lut[i] = Lab{a.L + (b.L-a.L)*f, a.A + (b.A-a.A)*f, a.B + (b.B-a.B)*f}.C()
	}
}

// At samples the gradient. Values outside 0..1 wrap for cyclic gradients and
// bounce back and forth otherwise, so animated phases never show a seam.
func (g *Gradient) At(t float64) C {
	if t < 0 || t > 1 {
		if g.Cyclic || g.Hard {
			t -= math.Floor(t)
		} else {
			t = math.Abs(math.Mod(t, 2))
			if t > 1 {
				t = 2 - t
			}
		}
	}
	i := int(t*(lutN-1) + 0.5)
	if i < 0 || i >= lutN { // t was infinite or not a number
		i = 0
	}
	return g.table()[i]
}

// Clamp samples without wrapping.
func (g *Gradient) Clamp(t float64) C { return g.At(clamp01(t)) }

// Pick returns discrete stop i, wrapping around.
func (g *Gradient) Pick(i int) C {
	n := len(g.Stops)
	if n == 0 {
		return 0
	}
	return g.Stops[((i%n)+n)%n]
}

// Reverse returns the gradient back to front.
func (g *Gradient) Reverse() *Gradient {
	n := &Gradient{Name: g.Name + ":reverse", Group: g.Group, Cyclic: g.Cyclic, Hard: g.Hard}
	for i := len(g.Stops) - 1; i >= 0; i-- {
		n.Stops = append(n.Stops, g.Stops[i])
	}
	return n
}

// Within returns a version whose lightness stays between lo and hi (0..1), so
// that letters painted with it can be read on their background. Gradients that
// only stray at one end lose that end; others have the stray colours moved.
func (g *Gradient) Within(lo, hi float64) *Gradient {
	if len(g.Stops) == 0 {
		return g
	}
	fit := func(c C) C {
		switch l := c.Lab().L; {
		case l < lo:
			return c.WithLum(lo)
		case l > hi:
			return c.WithLum(hi)
		}
		return c
	}
	out := &Gradient{Name: g.Name, Group: g.Group, Cyclic: g.Cyclic, Hard: g.Hard}
	if g.Hard || g.Cyclic || len(g.Stops) == 1 {
		for _, c := range g.Stops {
			out.Stops = append(out.Stops, fit(c))
		}
		return out
	}
	const n = 48
	first, last := -1, -1
	stray := false
	for i := 0; i <= n; i++ {
		if l := g.At(float64(i) / n).Lab().L; l >= lo-0.005 && l <= hi+0.005 {
			if first < 0 {
				first = i
			}
			last = i
		} else {
			stray = true
		}
	}
	if !stray {
		return g
	}
	a, b := 0.0, 1.0
	if last-first > n*2/5 {
		a, b = float64(first)/n, float64(last)/n
	}
	const steps = 16
	for i := 0; i <= steps; i++ {
		out.Stops = append(out.Stops, fit(g.At(a+(b-a)*float64(i)/steps)))
	}
	return out
}

// New builds an unnamed gradient from colours.
func New(cs ...C) *Gradient { return &Gradient{Name: "custom", Group: "custom", Stops: cs} }

// Solid builds a one-colour gradient.
func Solid(c C) *Gradient { return New(c) }

// Each line: name, group, flags (c = cyclic, h = hard bands, - = none), stops.
const gradientTable = `
rainbow         rainbow  c ff2b2b ff9a1f ffe81f 3ddc4b 22c8ff 4a5bff c24bff
spectrum        rainbow  c ff0000 ffff00 00ff00 00ffff 0000ff ff00ff
pastel-rainbow  rainbow  c ffb3ba ffdfba ffffba baffc9 bae1ff d5baff
neon-rainbow    rainbow  c ff1744 ff9100 f8ff2e 39ff14 21f6ff 651fff ff2fd0
soft-rainbow    rainbow  c e8697d e0a458 d3ce61 6dbf73 5fb0c9 7f7fd5 c077c9
unicorn         rainbow  c ff9ff3 feca57 ff6b6b 48dbfb 1dd1a1 c8a2ff
sunset          nature   - 2b1055 7b2d8b d53a6c ff7043 ffb347 ffe29a
sunrise         nature   - 0f2027 3a4a7c b65c8f ff8a65 ffd180 fff3c4
ocean           nature   - 001f3f 004e7c 0083b0 00b4db 7fe7f5 e0ffff
deep-sea        nature   - 000814 001d3d 003566 0077b6 00b4d8 90e0ef
lagoon          nature   - 0b486b 3b8686 79bd9a a8dba8 cff09e
forest          nature   - 0b3d0b 1b5e20 388e3c 7cb342 c5e1a5
moss            nature   - 134e5e 3c7a57 71b280 c6e2a5
aurora          nature   - 0b1026 135e4b 1de9b6 7cf5c8 a47bff ff6ad5
desert          nature   - 5c3a21 a9714b d9a566 f0d9a8 fbf0d9
mountain        nature   - 1f2a44 3d5a80 98c1d9 e0fbfc ffffff
meadow          nature   - 2e7d32 9ccc65 fff176 ffb74d f06292
storm           nature   - 0f1626 243b55 4b6584 a5b1c2 f1f2f6
earth           nature   - 0a2540 1b6ca8 2a9d8f 74a84a c9a66b f1ead2
terrain         nature   - 1a3a6b 2f7ec2 e8d79c 5fa84a 2f6b2f 8a7a5a ffffff
lava            fire     - 100404 4a0a06 a3170b e6451a ff9b2f fff1a8
fire            fire     - 200000 7a0500 d62300 ff7a00 ffc83d fff7c2
ember           fire     - 1a0a0a 5b1412 b23a1c f0803c ffd58a
inferno-hot     fire     - 000000 3a0000 a40000 ff3c00 ffa500 ffff66 ffffff
phoenix         fire     - 5f0f40 9a031e fb8b24 ffd166 fff3b0
blaze           fire     - ff0844 ff5f3c ffb199 ffe9d6
blood           fire     - 1a0000 5a0000 a80000 e11d2a ff7b7b
volcano         fire     - 0d0d0d 3a1c1c 8e2b1b ff4e1a ffb84d
ice             ice      - 0a2a43 1f6f9f 5bc0eb b8ecff ffffff
frost           ice      - 6dd5fa a8e6ff e0f7ff ffffff b8d8ff
glacier         ice      - 0c1445 2a5298 66a6ff c2e9fb ffffff
winter          ice      - 1e3c72 4f7cac c0e0de ffffff
arctic          ice      - 102a43 486581 9fb3c8 d9e2ec ffffff
gold            metal    - 5c3b00 a56a00 ffc400 fff3a8 ffd24a a56a00
silver          metal    - 3f4650 8a949e e6ebf0 ffffff aab4bd 5a636c
chrome          metal    - 0b2a4a 4a86b8 d6ecff ffffff 2a2a33 6b7a8c f2f6fa
copper          metal    - 3b1a0a 8c4a24 d98048 ffd0a0 b86a3a 5f2f16
bronze          metal    - 2e1d0c 7a5230 cd8f4f f7d7a3 a06a38
steel           metal    - 20262d 4a5763 8fa3b3 dfe8ee 7f93a3
platinum        metal    - 5b6470 a9b4c2 eef2f6 ffffff c6ced8 7f8996
rose-gold       metal    - 5a2a27 b76e79 f1c6c0 fff0ea d9958f
gunmetal        metal    - 0f1418 2a3439 536872 91a3b0
oil-slick       metal    c 1b1b3a 693668 a74482 f84aa7 ff3562 2ec4b6 2a4d9b
neon            neon     c ff2fd0 7b2fff 21f6ff 39ff14 f8ff2e
synthwave       neon     - 2b0a3d 7a1fa2 ff2f92 ff8a5c ffe066
vaporwave       neon     - ff71ce b967ff 01cdfe 05ffa1 fffb96
cyberpunk       neon     - f9f002 ff2a6d d300c5 05d9e8 005678
outrun          neon     - 0d0221 541388 d90368 f2542d ffd400
miami           neon     - f72585 b5179e 7209b7 3a0ca3 4361ee 4cc9f0
laser           neon     - ff004d ff4fd8 a855f7 3b82f6 22d3ee
arcade          neon     c ff0055 ffcc00 00ff99 0099ff cc00ff
toxic           neon     - 0a1f0a 1b5e20 39ff14 c6ff00 f4ff81
plasma-ball     neon     - 12002e 5a00c8 c800ff ff5cf0 ffd6ff
ultraviolet     neon     - 10002b 3c096c 7b2cbf c77dff e0aaff
electric        neon     - 00033d 0022ff 00a2ff 7df9ff ffffff
candy           candy    c ff6fb5 ffd1e8 a0e7ff b4f8c8 fbe7c6
bubblegum       candy    - ff5fa2 ff9cc8 ffd1e3 c9b6ff 8ec5fc
cotton-candy    candy    - ff9a9e fad0c4 fbc2eb a6c1ee
peach           candy    - ff6f61 ffa07a ffd1a9 fff1dd
sherbet         candy    - f79d00 fbd786 c6ffdd 64f38c
lemonade        candy    - ff5e8a ffb56b fff275 d8f793
grape           candy    - 3b0a45 7b2d8e b565c9 e6b8f2
mint            candy    - 0f4c3a 1fab89 62d2a2 9df3c4 d7fbe8
berry           candy    - 2d0b3a 8e2de2 e94057 f27121
watermelon      candy    - 1b5e20 66bb6a f1f8e9 ff8a95 e91e63
mango           candy    - ff4e50 fc913a f9d423 ede574
strawberry      candy    - 7a0019 e63950 ff8fa3 ffe5ec
lavender        candy    - 4b3b73 7f6bb0 b9a7e6 e9e1ff
galaxy          space    - 05010f 1f1147 5b2a86 c04cfd ff8bd1 ffe3f7
nebula          space    - 0a0a23 2b1b5a 8a2387 e94057 f27121 ffd29d
cosmos          space    - 000428 004e92 7b4397 dc2430
milky-way       space    - 0b0c10 2c3e50 6b7a99 d5d9e8 fff7e0
moonlight       space    - 0f2027 203a43 2c5364 a7bfe8 f5f7ff
eclipse         space    - 000000 1a0b00 8a3b00 ffb300 fffbe0
spectre         space    - 1b1036 4527a0 7c4dff b39dff 9ef0ff e9fbff
ghost           space    - 5a6b8c 9fb4d8 d8e8ff ffffff b8f3ff
phantom         space    - 0f0c29 302b63 6a5acd 9be7ff
midnight        space    - 020111 191970 3a3a98 7f7fd5 c3cfe2
hacker          retro    - 001a00 006b1b 00c853 69ff8a d7ffe0
phosphor        retro    - 002200 008f11 33ff66 b6ffc6
amber           retro    - 2b1400 7a3e00 ffb000 ffd98a
gameboy         retro    - 0f380f 306230 8bac0f 9bbc0f
c64             retro    ch 000000 ffffff 880000 aaffee cc44cc 00cc55 0000aa eeee77 dd8855 664400 ff7777 333333 777777 aaff66 0088ff bbbbbb
cga             retro    ch 55ffff ff55ff ffffff
cga-warm        retro    ch 55ff55 ff5555 ffff55
ega             retro    ch 0000aa 00aa00 00aaaa aa0000 aa00aa aa5500 aaaaaa 5555ff 55ff55 55ffff ff5555 ff55ff ffff55 ffffff
zx-spectrum     retro    ch 0000d7 d70000 d700d7 00d700 00d7d7 d7d700 d7d7d7
nes             retro    ch 7c7c7c 0000fc 0000bc 4428bc 940084 a80020 a81000 881400 503000 007800 006800 005800 004058
pico8           retro    ch ff004d ffa300 ffec27 00e436 29adff 83769c ff77a8 ffccaa
teletext        retro    ch ff0000 00ff00 ffff00 0000ff ff00ff 00ffff ffffff
amiga           retro    - 0055aa ffffff 000020 ff8800
vhs             retro    ch ff004c 00f0ff ffffff
atari           retro    - 3f1f00 a03000 e87020 ffb060 ffe8b0
apple-ii        retro    ch 61bb46 fdb827 f5821f e03a3e 963d97 009ddc
workbench       retro    ch 0055aa ffffff ff8800
teal-orange     film     - 003b46 07575b 66a5ad ffb06a ff6f3c
noir            film     - 000000 3a3a3a 8f8f8f ffffff
sepia           film     - 2b1a0e 6b4423 b08a5a e6cfa5 fbf3e0
technicolor     film     c e4002b ff9e1b ffd100 009b77 0077c8 8246af
matrix          film     - 000300 003b00 008f11 00ff41 d8ffe0
blade           film     - 0b132b 1c2541 5bc0be ff9f1c ff4040
viridis         science  - 440154 482878 3e4a89 31688e 26828e 1f9e89 35b779 6dcd59 b4de2c fde725
magma           science  - 000004 180f3d 440f76 721f81 9e2f7f cd4071 f1605d fd9668 feca8d fcfdbf
inferno         science  - 000004 1b0c41 4a0c6b 781c6d a52c60 cf4446 ed6925 fb9b06 f7d13d fcffa4
plasma          science  - 0d0887 47039f 7301a8 9c179e bd3786 d8576b ed7953 fa9e3b fdc926 f0f921
cividis         science  - 00224e 123570 3b496c 575d6d 707173 8a8678 a59c74 c3b369 e1cc55 fee838
turbo           science  - 30123b 4662d7 36aaf9 1ae4b6 72fe5e c8ef34 fabb39 f66b19 cb2a04 7a0403
heat            science  - 000000 330066 9900cc ff3366 ff9933 ffff66 ffffff
coolwarm        science  - 3b4cc0 7b9ff9 c0d4f5 f2cbb7 ee8468 b40426
spectral        science  - 9e0142 d53e4f f46d43 fdae61 fee08b e6f598 abdda4 66c2a5 3288bd 5e4fa2
ylgnbu          science  - ffffd9 edf8b1 c7e9b4 7fcdbb 41b6c4 1d91c0 225ea8 253494 081d58
twilight        science  c e2d9e2 9ebbc9 6276ba 5e43a5 3a1b57 2f1436 6a1f4a a44d4f c98f7b
pride           pride    h e40303 ff8c00 ffed00 008026 24408e 732982
progress        pride    h ffffff ffafc8 74d7ee 613915 000000 e40303 ff8c00 ffed00 008026 24408e 732982
trans           pride    h 5bcefa f5a9b8 ffffff f5a9b8 5bcefa
bi              pride    h d60270 d60270 9b4f96 0038a8 0038a8
pan             pride    h ff218c ffd800 21b1ff
lesbian         pride    h d52d00 ef7627 ff9a56 ffffff d162a4 b55690 a30262
gay-men         pride    h 078d70 26ceaa 98e8c1 ffffff 7bade2 5049cc 3d1a78
nonbinary       pride    h fcf434 ffffff 9c59d1 2c2c2c
ace             pride    h 2c2c2c a3a3a3 ffffff 800080
aro             pride    h 3da542 a7d379 ffffff a9a9a9 2c2c2c
genderfluid     pride    h ff75a2 ffffff be18d6 2c2c2c 333ebd
genderqueer     pride    h b57edc ffffff 4a8123
agender         pride    h 2c2c2c b9b9b9 ffffff b8f483 ffffff b9b9b9 2c2c2c
india           flag     h ff9933 ffffff 138808
usa             flag     h b22234 ffffff 3c3b6e
france          flag     h 0055a4 ffffff ef4135
germany         flag     h 2c2c2c dd0000 ffce00
italy           flag     h 009246 ffffff ce2b37
ireland         flag     h 169b62 ffffff ff883e
ukraine         flag     h 0057b7 ffd700
brazil          flag     h 009c3b ffdf00 002776
japan           flag     h ffffff bc002d ffffff
spain           flag     h aa151b f1bf00 aa151b
dracula         theme    c ff5555 ffb86c f1fa8c 50fa7b 8be9fd bd93f9 ff79c6
nord            theme    c bf616a d08770 ebcb8b a3be8c 88c0d0 81a1c1 b48ead
gruvbox         theme    c fb4934 fe8019 fabd2f b8bb26 8ec07c 83a598 d3869b
solarized       theme    c b58900 cb4b16 dc322f d33682 6c71c4 268bd2 2aa198 859900
monokai         theme    c f92672 fd971f e6db74 a6e22e 66d9ef ae81ff
tokyo-night     theme    c f7768e ff9e64 e0af68 9ece6a 7dcfff 7aa2f7 bb9af7
catppuccin      theme    c f38ba8 fab387 f9e2af a6e3a1 94e2d5 89b4fa cba6f7 f5c2e7
rose-pine       theme    c eb6f92 f6c177 ebbcba 31748f 9ccfd8 c4a7e7
everforest      theme    c e67e80 e69875 dbbc7f a7c080 83c092 7fbbb3 d699b6
kanagawa        theme    c c34043 ffa066 c0a36e 98bb6c 7aa89f 7e9cd8 957fb8
one-dark        theme    c e06c75 d19a66 e5c07b 98c379 56b6c2 61afef c678dd
material        theme    c f07178 f78c6c ffcb6b c3e88d 89ddff 82aaff c792ea
spring          season   - 7bc950 c5e99b fff3b0 ffb7c5 ff8fab
summer          season   - 00a8e8 48e5c2 fcff6c ffbc42 ff5964
autumn          season   - 582f0e a4161a dc2f02 f48c06 ffba08
christmas       season   c c1121f ffffff 2d6a4f ffd700
halloween       season   - 1a0b2e 4b1d6b ff6700 ffb000 8fce00
easter          season   c ffd6e0 ffef9f c1fba4 b8e0ff d8b4f8
valentine       season   - 590d22 a4133c ff4d6d ff8fa3 ffccd5
diwali          season   - 4a0e4e b5179e f72585 ff9e00 ffea00
holi            season   c ff006e ffbe0b 3bff14 00bbf9 9b5de5
sakura          season   - 8a3b5b d67a9c ffb7c5 ffe4ec ffffff
grayscale       mono     - 1c1c1c 6e6e6e bdbdbd ffffff
red             mono     - 3d0000 a40000 ff1e1e ff9a9a
orange          mono     - 3d1a00 b34d00 ff8c1a ffd1a3
yellow          mono     - 3d3500 b39b00 ffe600 fff9b3
green           mono     - 002e0a 007a1f 1fd655 a8f5c0
teal            mono     - 002b2b 007373 1fd1c1 b0f7f0
cyan            mono     - 00303d 0083a3 1fe0ff b8f6ff
blue            mono     - 00103d 0033b3 3d7bff b3ccff
purple          mono     - 1e003d 5a00b3 a34dff dcb8ff
pink            mono     - 3d0024 b3006b ff4db0 ffc2e3
brown           mono     - 24140a 6b3e1f b0763f e6c9a3
`

var gradOnce sync.Once
var gradList []*Gradient
var gradMap map[string]*Gradient

func grads() []*Gradient {
	gradOnce.Do(func() {
		gradMap = map[string]*Gradient{}
		for _, ln := range strings.Split(strings.TrimSpace(gradientTable), "\n") {
			f := strings.Fields(ln)
			g := &Gradient{Name: f[0], Group: f[1], Cyclic: strings.Contains(f[2], "c"), Hard: strings.Contains(f[2], "h")}
			for _, h := range f[3:] {
				v, _ := strconv.ParseUint(h, 16, 32)
				g.Stops = append(g.Stops, Hex(uint32(v)))
			}
			gradList = append(gradList, g)
			gradMap[g.Name] = g
		}
	})
	return gradList
}

// Gradients lists every built-in gradient.
func Gradients() []*Gradient { return grads() }

// Get returns a built-in gradient by name, or nil.
func Get(name string) *Gradient { grads(); return gradMap[name] }

// Random picks a built-in gradient that suits dark backgrounds.
func Random(r *rand.Rand) *Gradient {
	g := grads()
	for {
		x := g[r.Intn(len(g))]
		if x.Group != "mono" && x.Group != "flag" {
			return x
		}
	}
}

// ParseGradient understands
//
//	sunset                    a built-in gradient (names beat plain colours when both exist)
//	red                       a single colour
//	red,#ff0,blue             a custom gradient
//	sunset:reverse            back to front
//	red,blue:hard             bands instead of a blend
//	red,blue:loop             last colour flows back into the first
//	random                    any built-in
func ParseGradient(s string) (*Gradient, error) {
	parts := splitTop(s, ':')
	base := strings.ToLower(strings.TrimSpace(parts[0]))
	var g *Gradient
	list := splitTop(base, ',')
	switch {
	case base == "random":
		g = Random(rand.New(rand.NewSource(rand.Int63())))
	case len(list) == 1:
		// A bare colour word such as "red" means that flat colour; "red:ramp"
		// or an unambiguous name such as "sunset" means the gradient.
		c, cerr := Parse(base)
		gg := Get(base)
		ramp := false
		for _, m := range parts[1:] {
			ramp = ramp || m == "ramp"
		}
		if gg != nil && (cerr != nil || ramp || gg.Group != "mono") {
			g = gg
		} else if cerr == nil {
			g = New(c)
		} else if m := Suggest(base, gradientNames()); m != "" {
			return nil, fmt.Errorf("unknown colour or gradient %q (did you mean %q?)", base, m)
		} else {
			return nil, fmt.Errorf("unknown colour or gradient %q", base)
		}
	default:
		g = &Gradient{Name: base, Group: "custom"}
		for _, p := range list {
			c, err := Parse(p)
			if err != nil {
				return nil, err
			}
			g.Stops = append(g.Stops, c)
		}
	}
	for _, m := range parts[1:] {
		switch strings.TrimSpace(m) {
		case "reverse", "rev", "r":
			g = g.Reverse()
		case "hard", "bands", "steps":
			g = &Gradient{Name: g.Name, Group: g.Group, Stops: g.Stops, Cyclic: g.Cyclic, Hard: true}
		case "loop", "cyclic":
			g = &Gradient{Name: g.Name, Group: g.Group, Stops: g.Stops, Cyclic: true, Hard: g.Hard}
		case "smooth":
			g = &Gradient{Name: g.Name, Group: g.Group, Stops: g.Stops, Cyclic: g.Cyclic}
		case "ramp", "":
		default:
			return nil, fmt.Errorf("unknown gradient option %q (use reverse, hard, smooth, loop or ramp)", m)
		}
	}
	return g, nil
}

func gradientNames() []string {
	var n []string
	for _, g := range grads() {
		n = append(n, g.Name)
	}
	return append(n, Names()...)
}

// splitTop splits on sep, ignoring separators inside parentheses.
func splitTop(s string, sep byte) []string {
	var out []string
	depth, st := 0, 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
		case sep:
			if depth == 0 {
				out = append(out, s[st:i])
				st = i + 1
			}
		}
	}
	return append(out, s[st:])
}

// Suggest returns the closest known name to a mistyped one, or "".
func Suggest(s string, names []string) string {
	type hit struct {
		n string
		d int
	}
	var h []hit
	for _, n := range names {
		if d := editDistance(s, n); d <= 1+len(s)/4 {
			h = append(h, hit{n, d})
		} else if len(s) >= 3 && strings.Contains(n, s) {
			h = append(h, hit{n, 3})
		}
	}
	if len(h) == 0 {
		return ""
	}
	sort.SliceStable(h, func(i, j int) bool { return h[i].d < h[j].d })
	return h[0].n
}

func editDistance(a, b string) int {
	if d := len(a) - len(b); d > 4 || d < -4 {
		return 99
	}
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		diag := prev[0]
		prev[0] = i
		for j := 1; j <= len(b); j++ {
			cost := diag
			if a[i-1] != b[j-1] {
				cost++
			}
			diag = prev[j]
			prev[j] = min(cost, prev[j]+1, prev[j-1]+1)
		}
	}
	return prev[len(b)]
}
