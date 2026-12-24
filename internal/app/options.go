package app

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/art"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/deco"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/fx"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/paint"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/pix"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/raster"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/scene"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/term"
)

// set is everything the options can change. One value of it describes a piece
// of work completely.
type set struct {
	// text
	fonts    string
	fontPer  paint.Region
	size     float64 // 0 = natural
	rows     int
	fit      string // "", width or screen
	width    int    // -1 = the terminal's, 0 = never wrap
	align    int
	aligned  bool
	center   bool
	kase     string
	gap      int
	lineGap  int
	vertical bool
	mode     raster.Mode
	smush    int
	weight   float64
	slant    float64
	ink      string
	drawn    int // TheDraw outline style
	raw      bool
	steady   bool // keep empty rows, so that changing text does not jump

	// colour
	fill          *col.Gradient
	noFill        bool
	paintMap      *paint.Map
	per           paint.Region
	repeat, shift float64
	angle         float64
	fine, tint    bool
	chars, words  string
	initials      *col.Gradient
	on            string // what the letters have to stand out from
	back          *col.Gradient
	backMap       *paint.Map
	backAll       bool
	attr          grid.Attr
	box           string
	boxFill       *col.Gradient
	padX, padY    int
	padSet        bool
	title, footer string
	inside        col.C
	shadow        []int // dx, dy
	shadowInk     rune
	shadowCol     col.C
	extrude       int
	extrudeX      int
	extrudeY      int
	outline       string
	hollow        bool
	reflect       float64
	glow          float64
	fillText      string
	wear          float64
	flipH, flipV  bool
	rotate        int
	ripple        float64
	with, withAt  string // a drawing next to the text, and where

	// motion
	flow  float64 // colour movement, gradient lengths per second
	show  *fx.Show
	speed float64
	secs  float64
	hold  float64
	fps   float64
	full  bool
	scene string

	// output
	out, as string
	zoom    int
	bg      col.C
	clear   bool
	margin  int
	depth   int // -1 = ask the terminal
	ascii   int // -1 = ask the terminal
	seed    int64
	seeded  bool
	list    bool
	quiet   bool
	loops   int
	freeze  bool
	yes     bool // --help was asked for
	number  bool // --version was asked for
	preview string
	system  bool

	// pictures
	img            pix.Style
	hd             bool
	proto          string
	who            string
	bubble         string
	side           string
	baud           int
	density        float64
	every          float64
	shuffle        bool
	pieceName      string
	hours12        bool
	noSecs, noDate bool
	zone           string
	message        string
	stream         bool
}

func fresh() *set {
	return &set{fonts: "auto", width: -1, smush: -1, weight: 1, speed: 1, depth: -1, ascii: -1, side: "top", density: 1, every: 20, extrudeX: 1, extrudeY: 1}
}

// opt is one option.
type opt struct {
	name, short string
	arg         string // "" is a switch, "X" needs a value, "[X]" may have one
	group       string
	about       string
	set         func(s *set, v string) error
	fits        func(v string) bool // whether the next word is meant for an "[X]" option
	vals        func() []string     // for completion
}

func (o *opt) optional() bool { return strings.HasPrefix(o.arg, "[") }

func num(v string) (float64, error) {
	k := 1.0
	if strings.HasSuffix(v, "%") {
		v, k = v[:len(v)-1], 0.01
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("%q is not a number", v)
	}
	return f * k, nil
}

func isNum(v string) bool { _, err := num(v); return err == nil }

func isNums(v string) bool {
	for _, p := range strings.Split(v, ",") {
		if !isNum(p) {
			return false
		}
	}
	return true
}

func ranged(p *float64, lo, hi float64) func(*set, string) error {
	return func(_ *set, v string) error {
		f, err := num(v)
		if err == nil && (f < lo || f > hi) {
			err = fmt.Errorf("must be between %v and %v", lo, hi)
		}
		if err == nil {
			*p = f
		}
		return err
	}
}

func real(f func(s *set) *float64, lo, hi float64) func(*set, string) error {
	return func(s *set, v string) error { return ranged(f(s), lo, hi)(s, v) }
}

func whole(f func(s *set) *int, lo, hi int) func(*set, string) error {
	return func(s *set, v string) error {
		n, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("%q is not a whole number", v)
		}
		if n < lo || n > hi {
			return fmt.Errorf("must be between %d and %d", lo, hi)
		}
		*f(s) = n
		return nil
	}
}

func word(f func(s *set) *string) func(*set, string) error {
	return func(s *set, v string) error { *f(s) = v; return nil }
}

func flag(f func(s *set) *bool) func(*set, string) error {
	return func(s *set, v string) error {
		switch strings.ToLower(v) {
		case "", "on", "yes", "true", "1":
			*f(s) = true
		case "off", "no", "false", "0":
			*f(s) = false
		default:
			return fmt.Errorf("%q should be on or off", v)
		}
		return nil
	}
}

func gradient(f func(s *set) **col.Gradient) func(*set, string) error {
	return func(s *set, v string) error {
		if v == "none" || v == "off" {
			*f(s) = nil
			return nil
		}
		g, err := col.ParseGradient(v)
		if err == nil {
			*f(s) = g
		}
		return err
	}
}

func region(f func(s *set) *paint.Region) func(*set, string) error {
	return func(s *set, v string) error {
		r, ok := paint.ParseRegion(v)
		if !ok {
			return fmt.Errorf("%q should be all, letter, word or line", v)
		}
		*f(s) = r
		return nil
	}
}

func mapper(f func(s *set) **paint.Map) func(*set, string) error {
	return func(s *set, v string) error {
		m := paint.ByName(v)
		if v == "random" {
			m = &paint.Maps[dice.Intn(len(paint.Maps))]
		}
		if m == nil {
			return unknown("map", v, paint.Names())
		}
		*f(s) = m
		return nil
	}
}

// unknown explains a name that does not exist, with a guess at what was meant.
func unknown(kind, v string, names []string) error {
	if m := col.Suggest(v, names); m != "" && len(names) > 12 {
		return fmt.Errorf("no %s called %q (did you mean %q?)", kind, v, m)
	}
	if len(names) <= 40 {
		return fmt.Errorf("no %s called %q; choose from %s", kind, v, strings.Join(names, ", "))
	}
	return fmt.Errorf("no %s called %q", kind, v)
}

func oneOf(kind string, names []string, f func(s *set) *string) func(*set, string) error {
	return func(s *set, v string) error {
		v = strings.ToLower(v)
		for _, n := range names {
			if n == v {
				*f(s) = v
				return nil
			}
		}
		return unknown(kind, v, names)
	}
}

func in(names []string) func(string) bool {
	return func(v string) bool {
		for _, n := range names {
			if n == strings.ToLower(v) {
				return true
			}
		}
		return false
	}
}

func list(names ...string) func() []string { return func() []string { return names } }

func gradientNames() []string {
	var o []string
	for _, g := range col.Gradients() {
		o = append(o, g.Name)
	}
	return append(o, "random")
}

func fontNames() []string {
	var o []string
	for _, f := range font.All() {
		o = append(o, f.ID)
	}
	return o
}

func artNames() []string {
	var o []string
	for _, p := range art.All() {
		o = append(o, p.ID)
	}
	return o
}

func sceneNames() []string {
	var o []string
	for _, d := range scene.All() {
		o = append(o, d.Name)
	}
	return o
}

func fxNames() []string {
	var o []string
	for _, f := range fx.All() {
		o = append(o, f.Name)
	}
	return o
}

func modeNames() []string {
	var o []string
	for _, m := range raster.Modes() {
		o = append(o, m.String())
	}
	return o
}

func formatNames() []string {
	var o []string
	for _, f := range pix.Formats() {
		o = append(o, f.Name)
	}
	return o
}

var sizeNames = []string{"tiny", "small", "medium", "large", "huge", "giant", "fit", "full"}

func setSize(s *set, v string) error {
	v = strings.ToLower(v)
	s.fit, s.rows, s.size = "", 0, 0
	switch v {
	case "natural", "normal", "medium", "auto":
		return nil
	case "tiny":
		s.size = 0.4
	case "small":
		s.size = 0.65
	case "large", "big":
		s.size = 2
	case "huge":
		s.size = 3
	case "giant":
		s.size = 4
	case "fit", "width", "wide":
		s.fit = "width"
	case "full", "fill", "max", "screen":
		s.fit = "screen"
	default:
		if n := strings.TrimSuffix(strings.TrimSuffix(v, "rows"), "r"); n != v {
			return whole(func(s *set) *int { return &s.rows }, 1, 400)(s, strings.TrimSpace(n))
		}
		f, err := num(strings.TrimPrefix(strings.TrimSuffix(v, "x"), "x"))
		if err != nil {
			return fmt.Errorf("%q is not a size; try 2, 50%%, 12r (rows), %s", v, strings.Join(sizeNames, ", "))
		}
		if f < 0.05 || f > 64 {
			return fmt.Errorf("a size must be between 5%% and 64")
		}
		s.size = f
	}
	return nil
}

var smushes = map[string]int{"default": -1, "full": 0, "fit": 64, "kern": 64, "smush": 128, "overlap": 191}

func setShadow(s *set, v string) error {
	s.shadow, s.shadowInk, s.shadowCol = []int{2, 1}, 0, 0
	if v == "" {
		return nil
	}
	if v == "off" || v == "none" {
		s.shadow = nil
		return nil
	}
	n := 0
	for _, p := range strings.Split(v, ",") {
		if i, err := strconv.Atoi(p); err == nil && n < 2 {
			if i < -40 || i > 40 {
				return fmt.Errorf("a shadow can be at most 40 cells away")
			}
			s.shadow[n] = i
			n++
			continue
		}
		if r := []rune(p); len(r) == 1 {
			s.shadowInk = r[0]
			continue
		}
		c, err := col.Parse(p)
		if err != nil {
			return fmt.Errorf("%q should look like 2,1 or 2,1,░,navy", v)
		}
		s.shadowCol = c
	}
	return nil
}

func setExtrude(s *set, v string) error {
	s.extrude, s.extrudeX, s.extrudeY = 3, 1, 1
	if v == "off" || v == "none" {
		s.extrude = 0
		return nil
	}
	if v == "" {
		return nil
	}
	p := strings.Split(v, ",")
	n, err := strconv.Atoi(p[0])
	if err != nil || n < 0 || n > 30 {
		return fmt.Errorf("%q should be a depth from 0 to 30, like 3 or 3,left", v)
	}
	s.extrude = n
	for _, d := range p[1:] {
		switch d {
		case "left":
			s.extrudeX = -1
		case "right":
			s.extrudeX = 1
		case "up":
			s.extrudeY = -1
		case "down":
			s.extrudeY = 1
		case "straight":
			s.extrudeX = 0
		default:
			return fmt.Errorf("%q is not a direction (left, right, up, down or straight)", d)
		}
	}
	return nil
}

func setShow(s *set, v string) error {
	if v == "none" || v == "off" {
		s.show = nil
		return nil
	}
	if v == "random" {
		v = fx.All()[dice.Intn(len(fx.All()))].Name
	}
	sh, err := fx.ParseShow(v)
	if err == nil {
		s.show = sh
	}
	return err
}

// options lists every option there is, grouped for the help pages.
var options []*opt

func init() {
	boxes := deco.BoxOrder
	options = []*opt{
		{"font", "f", "NAME", "text", "font by name, id or file; several names separated by commas take turns", word(func(s *set) *string { return &s.fonts }), nil, fontNames},
		{"font-per", "", "WHAT", "text", "with several fonts: change by letter, word or line", region(func(s *set) *paint.Region { return &s.fontPer }), nil, list("letter", "word", "line")},
		{"size", "s", "SIZE", "text", "2, 1.5, 50%, 12r (rows), tiny … giant, fit (as wide as the window) or full", setSize, nil, list(sizeNames...)},
		{"rows", "", "N", "text", "exact height of a line of text", whole(func(s *set) *int { return &s.rows }, 0, 400), nil, nil},
		{"width", "w", "N", "text", "wrap at N columns; 0 never wraps", whole(func(s *set) *int { return &s.width }, 0, 2000), nil, nil},
		{"align", "", "SIDE", "text", "left, center or right", func(s *set, v string) error {
			for i, n := range []string{"left", "center", "right"} {
				if v == n || i == 1 && v == "centre" {
					s.align, s.aligned = i, true
					return nil
				}
			}
			return fmt.Errorf("%q should be left, center or right", v)
		}, nil, list("left", "center", "right")},
		{"center", "C", "", "text", "put the result in the middle of the window", flag(func(s *set) *bool { return &s.center }), nil, nil},
		{"case", "", "HOW", "text", "change letter case: " + strings.Join(font.Cases[1:], ", "), func(s *set, v string) error {
			if _, ok := font.Case("", v); !ok {
				return unknown("case", v, font.Cases)
			}
			s.kase = v
			return nil
		}, nil, list(font.Cases...)},
		{"gap", "", "N", "text", "extra columns between letters, may be negative", whole(func(s *set) *int { return &s.gap }, -20, 200), nil, nil},
		{"line-gap", "", "N", "text", "extra rows between lines, may be negative", whole(func(s *set) *int { return &s.lineGap }, -50, 100), nil, nil},
		{"vertical", "", "", "text", "one letter under the other", flag(func(s *set) *bool { return &s.vertical }), nil, nil},
		{"mode", "", "MODE", "text", "how scalable fonts and pictures are drawn: " + strings.Join(modeNames(), ", "), func(s *set, v string) (err error) {
			s.mode, err = raster.ParseMode(v)
			return err
		}, nil, modeNames},
		{"smush", "", "HOW", "text", "letter fitting for character fonts: full, fit, smush, overlap or a FIGlet number", func(s *set, v string) error {
			if n, ok := smushes[v]; ok {
				s.smush = n
				return nil
			}
			return whole(func(s *set) *int { return &s.smush }, 0, 32767)(s, v)
		}, nil, list("default", "full", "fit", "smush", "overlap")},
		{"weight", "", "N", "text", "stroke thickness for vector fonts, 1 is normal", real(func(s *set) *float64 { return &s.weight }, 0.1, 10), nil, nil},
		{"slant", "", "N", "text", "lean, in columns per row", real(func(s *set) *float64 { return &s.slant }, -4, 4), nil, nil},
		{"ink", "", "CHARS", "text", "characters for the ink mode", word(func(s *set) *string { return &s.ink }), nil, nil},
		{"line-style", "", "N", "text", "line characters of TheDraw outline fonts, 0-18", whole(func(s *set) *int { return &s.drawn }, 0, 18), nil, nil},
		{"raw", "", "", "text", "take {braces} and \\n in the text literally", flag(func(s *set) *bool { return &s.raw }), nil, nil},

		{"color", "c", "PAINT", "color", "a gradient (sunset), a colour (red, #f80) or your own blend (red,gold,#08f)", func(s *set, v string) error {
			s.noFill = v == "none" || v == "off"
			return gradient(func(s *set) **col.Gradient { return &s.fill })(s, v)
		}, nil, gradientNames},
		{"map", "m", "MAP", "color", "how the colours run: horizontal, vertical, diagonal, radial, letter, plasma … (spectre maps)", mapper(func(s *set) **paint.Map { return &s.paintMap }), nil, paint.Names},
		{"per", "p", "WHAT", "color", "start the colours over for every letter, word or line", region(func(s *set) *paint.Region { return &s.per }), nil, list("all", "letter", "word", "line")},
		{"repeat", "", "N", "color", "run through the colours N times", real(func(s *set) *float64 { return &s.repeat }, 0, 100), nil, nil},
		{"shift", "", "N", "color", "start part of the way in, 0-1", real(func(s *set) *float64 { return &s.shift }, -100, 100), nil, nil},
		{"angle", "", "DEG", "color", "direction of the colours in degrees", func(s *set, v string) error {
			if err := real(func(s *set) *float64 { return &s.angle }, -3600, 3600)(s, v); err != nil {
				return err
			}
			s.paintMap = paint.ByName("angle")
			return nil
		}, nil, nil},
		{"fine", "", "", "color", "colour the upper and lower half of blocks separately", flag(func(s *set) *bool { return &s.fine }), nil, nil},
		{"tint", "", "", "color", "recolour art that has colours of its own", flag(func(s *set) *bool { return &s.tint }), nil, nil},
		{"chars", "", "LIST", "color", "colours for single letters: a=red,XY=gold", word(func(s *set) *string { return &s.chars }), nil, nil},
		{"words", "", "LIST", "color", "colours for single words, named or counted: hello=red,2=gold", word(func(s *set) *string { return &s.words }), nil, nil},
		{"initials", "", "PAINT", "color", "colours for the first letter of every word", gradient(func(s *set) **col.Gradient { return &s.initials }), nil, gradientNames},
		{"back", "b", "PAINT", "color", "colours behind the letters", gradient(func(s *set) **col.Gradient { return &s.back }), nil, gradientNames},
		{"back-map", "", "MAP", "color", "how the background colours run", mapper(func(s *set) **paint.Map { return &s.backMap }), nil, paint.Names},
		{"back-all", "", "", "color", "fill the gaps between letters too", flag(func(s *set) *bool { return &s.backAll }), nil, nil},
		{"attr", "", "LIST", "color", "bold, dim, italic, underline, blink, reverse, strike", func(s *set, v string) (err error) {
			s.attr, err = paint.ParseAttr(v)
			return err
		}, nil, list("bold", "dim", "italic", "underline", "blink", "reverse", "strike")},

		{"on", "", "WHAT", "color", "keep named gradients readable on a dark or light background; any leaves them as they are", oneOf("background", []string{"auto", "dark", "light", "any"}, func(s *set) *string { return &s.on }), nil, list("auto", "dark", "light", "any")},

		{"box", "", "[STYLE]", "decoration", "frame: " + strings.Join(boxes, ", "), func(s *set, v string) error {
			if v == "" {
				v = "rounded"
			}
			if v == "none" || v == "off" {
				s.box = ""
				return nil
			}
			return oneOf("frame", boxes, func(s *set) *string { return &s.box })(s, v)
		}, in(append([]string{"none"}, boxes...)), list(boxes...)},
		{"box-color", "", "PAINT", "decoration", "colours of the frame", gradient(func(s *set) **col.Gradient { return &s.boxFill }), nil, gradientNames},
		{"title", "", "TEXT", "decoration", "caption in the top edge of the frame", func(s *set, v string) error {
			s.title = v
			if s.box == "" {
				s.box = "rounded"
			}
			return nil
		}, nil, nil},
		{"footer", "", "TEXT", "decoration", "caption in the bottom edge", func(s *set, v string) error {
			s.footer = v
			if s.box == "" {
				s.box = "rounded"
			}
			return nil
		}, nil, nil},
		{"pad", "", "N[,N]", "decoration", "space inside the frame: columns, rows", func(s *set, v string) error {
			a, b, two := strings.Cut(v, ",")
			if err := whole(func(s *set) *int { return &s.padX }, 0, 200)(s, a); err != nil {
				return err
			}
			s.padY, s.padSet = (s.padX+1)/2, true
			if two {
				return whole(func(s *set) *int { return &s.padY }, 0, 100)(s, b)
			}
			return nil
		}, nil, nil},
		{"inside", "", "COLOR", "decoration", "background inside the frame", func(s *set, v string) (err error) {
			s.inside, err = col.Parse(v)
			return err
		}, nil, col.Names},
		{"shadow", "", "[X,Y]", "decoration", "drop shadow; also takes a character and a colour: 2,1,░,navy", setShadow, func(v string) bool { return isNums(v) || strings.Contains(v, ",") && isNum(strings.Split(v, ",")[0]) }, nil},
		{"extrude", "", "[N]", "decoration", "solid sides, N steps deep; add ,left ,up or ,straight", setExtrude, func(v string) bool { return isNum(strings.Split(v, ",")[0]) }, nil},
		{"outline", "", "[STYLE]", "decoration", "line around every shape (single, rounded, heavy, double)", func(s *set, v string) error {
			if v == "" {
				v = "rounded"
			}
			if v == "none" || v == "off" {
				s.outline = ""
				return nil
			}
			return oneOf("line style", []string{"single", "rounded", "heavy", "double", "ascii", "dashed", "dotted"}, func(s *set) *string { return &s.outline })(s, v)
		}, in([]string{"single", "rounded", "heavy", "double", "ascii", "dashed", "dotted", "none"}), list("single", "rounded", "heavy", "double")},
		{"hollow", "", "", "decoration", "only the outline, with nothing inside", flag(func(s *set) *bool { return &s.hollow }), nil, nil},
		{"reflect", "", "[SHARE]", "decoration", "fading mirror image below", func(s *set, v string) error {
			if v == "" {
				v = "0.6"
			}
			return real(func(s *set) *float64 { return &s.reflect }, 0, 1)(s, v)
		}, isNum, nil},
		{"glow", "", "[N]", "decoration", "halo of light, N cells wide", func(s *set, v string) error {
			if v == "" {
				v = "3"
			}
			return real(func(s *set) *float64 { return &s.glow }, 0, 12)(s, v)
		}, isNum, nil},
		{"fill", "", "TEXT", "decoration", "build the letters out of this text", word(func(s *set) *string { return &s.fillText }), nil, nil},
		{"wear", "", "[SHARE]", "decoration", "chip away some of the ink", func(s *set, v string) error {
			if v == "" {
				v = "0.15"
			}
			return real(func(s *set) *float64 { return &s.wear }, 0, 1)(s, v)
		}, isNum, nil},
		{"flip", "", "WAY", "decoration", "mirror: h, v or both", func(s *set, v string) error {
			switch v {
			case "h", "horizontal":
				s.flipH = true
			case "v", "vertical":
				s.flipV = true
			case "both", "hv":
				s.flipH, s.flipV = true, true
			default:
				return fmt.Errorf("%q should be h, v or both", v)
			}
			return nil
		}, nil, list("h", "v", "both")},
		{"rotate", "", "DEG", "decoration", "turn by 90, 180 or 270 degrees", func(s *set, v string) error {
			if err := whole(func(s *set) *int { return &s.rotate }, -270, 360)(s, v); err != nil {
				return err
			}
			if s.rotate%90 != 0 {
				return fmt.Errorf("must be 90, 180 or 270")
			}
			s.rotate = (s.rotate + 360) % 360
			return nil
		}, nil, list("90", "180", "270")},
		{"ripple", "", "[N]", "decoration", "bend along a wave N rows high", func(s *set, v string) error {
			if v == "" {
				v = "1.5"
			}
			return real(func(s *set) *float64 { return &s.ripple }, 0, 30)(s, v)
		}, isNum, nil},

		{"with", "", "ART", "decoration", "put a drawing next to the text (spectre art)", word(func(s *set) *string { return &s.with }), nil, artNames},
		{"with-at", "", "WHERE", "decoration", "where the drawing goes: left, right, above or below", oneOf("place", []string{"left", "right", "above", "below"}, func(s *set) *string { return &s.withAt }), nil, list("left", "right", "above", "below")},

		{"animate", "a", "[SPEED]", "motion", "let the colours flow; negative runs backwards", func(s *set, v string) error {
			if v == "" {
				v = "0.35"
			}
			return real(func(s *set) *float64 { return &s.flow }, -20, 20)(s, v)
		}, isNum, nil},
		{"fx", "x", "LIST", "motion", "text effects, for example decrypt or type,neon,burn (spectre fx)", setShow, nil, fxNames},
		{"scene", "", "NAME", "motion", "play a moving scene behind it (spectre play)", func(s *set, v string) error {
			if v == "random" {
				v = scene.All()[dice.Intn(len(scene.All()))].Name
			}
			if scene.Find(v) == nil {
				return unknown("scene", v, sceneNames())
			}
			s.scene, s.full = v, true
			return nil
		}, nil, sceneNames},
		{"speed", "", "N", "motion", "faster or slower, 1 is normal", real(func(s *set) *float64 { return &s.speed }, 0.02, 50), nil, nil},
		{"secs", "", "N", "motion", "stop after N seconds", real(func(s *set) *float64 { return &s.secs }, 0, 1e7), nil, nil},
		{"hold", "", "N", "motion", "seconds between the opening and closing effect", real(func(s *set) *float64 { return &s.hold }, 0, 1e7), nil, nil},
		{"fps", "", "N", "motion", "frames per second", real(func(s *set) *float64 { return &s.fps }, 1, 120), nil, nil},
		{"full", "F", "", "motion", "use the whole window", flag(func(s *set) *bool { return &s.full }), nil, nil},

		{"look", "l", "NAME", "output", "ready-made combination of options (spectre looks)", nil, nil, lookNames},
		{"out", "o", "FILE", "output", "save to a file: " + strings.Join(formatNames(), ", "), word(func(s *set) *string { return &s.out }), nil, nil},
		{"as", "", "FORMAT", "output", "file format when the name does not tell; without --out it goes to standard output", func(s *set, v string) error {
			if pix.FormatFor(v) == nil {
				return unknown("format", v, formatNames())
			}
			s.as = v
			return nil
		}, nil, formatNames},
		{"zoom", "", "N", "output", "size of saved pictures, 1-8", whole(func(s *set) *int { return &s.zoom }, 1, 8), nil, nil},
		{"bg", "", "COLOR", "output", "background of saved pictures, or none for see-through", func(s *set, v string) (err error) {
			if s.clear = v == "none" || v == "transparent"; s.clear {
				return nil
			}
			s.bg, err = col.Parse(v)
			return err
		}, nil, col.Names},
		{"margin", "", "N", "output", "empty cells around the result", whole(func(s *set) *int { return &s.margin }, 0, 100), nil, nil},
		{"depth", "", "N", "output", "colours to use: auto, mono, 16, 256 or true", func(s *set, v string) error {
			switch strings.ToLower(v) {
			case "auto":
				s.depth = -1
			case "mono", "none", "0", "never":
				s.depth = int(col.Mono)
			case "16":
				s.depth = int(col.C16)
			case "256":
				s.depth = int(col.C256)
			case "true", "24", "24bit", "truecolor", "full", "always":
				s.depth = int(col.True)
			default:
				return fmt.Errorf("%q should be auto, mono, 16, 256 or true", v)
			}
			return nil
		}, nil, list("auto", "mono", "16", "256", "true")},
		{"ascii", "", "", "output", "use plain ASCII characters only", func(s *set, v string) error {
			on := false
			err := flag(func(*set) *bool { return &on })(s, v)
			s.ascii = map[bool]int{true: 1, false: 0}[on]
			return err
		}, nil, nil},
		{"seed", "", "N", "output", "repeat a random result", func(s *set, v string) error {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return fmt.Errorf("%q is not a whole number", v)
			}
			s.seed, s.seeded = n, true
			dice.Seed(n)
			return nil
		}, nil, nil},
		{"list", "", "", "output", "print bare names, one per line", flag(func(s *set) *bool { return &s.list }), nil, nil},
		{"quiet", "q", "", "output", "leave out hints and captions", flag(func(s *set) *bool { return &s.quiet }), nil, nil},
		{"still", "", "", "output", "save one picture of something that moves: the end of it, or the moment given with --secs", flag(func(s *set) *bool { return &s.freeze }), nil, nil},
		{"loops", "", "N", "output", "times a saved animation repeats; 0 is for ever", whole(func(s *set) *int { return &s.loops }, 0, 65535), nil, nil},
		{"help", "h", "", "output", "explain a command", flag(func(s *set) *bool { return &s.yes }), nil, nil},
		{"version", "", "", "output", "print the version", flag(func(s *set) *bool { return &s.number }), nil, nil},

		{"text", "", "TEXT", "catalog", "words to show in previews and scenes", word(func(s *set) *string { return &s.preview }), nil, nil},
		{"system", "", "", "catalog", "include the TrueType fonts installed on this computer", flag(func(s *set) *bool { return &s.system }), nil, nil},

		{"ramp", "", "CHARS", "picture", "characters from dark to light, or: short, long, blocks, digits, letters, binary …", func(s *set, v string) error {
			if r, ok := pix.Ramps[v]; ok {
				v = r
			}
			if len([]rune(v)) < 2 {
				return fmt.Errorf("needs at least two characters")
			}
			s.img.Ramp = v
			if s.mode == raster.Auto {
				s.mode = raster.ASCII
			}
			return nil
		}, nil, rampNames},
		{"edges", "", "", "picture", "draw outlines with / \\ | - in the ascii mode", func(s *set, v string) error {
			if s.mode == raster.Auto {
				s.mode = raster.ASCII
			}
			return flag(func(s *set) *bool { return &s.img.Edges })(s, v)
		}, nil, nil},
		{"palette", "", "NAME", "picture", "limit the colours: cga, ega, gameboy, c64, nes, pico8 …, or a list of colours", func(s *set, v string) (err error) {
			s.img.Palette, err = pix.ParsePalette(v)
			return err
		}, nil, paletteNames},
		{"dither", "", "HOW", "picture", "hide a small palette: " + strings.Join(pix.Dithers, ", "), oneOf("dither", pix.Dithers, func(s *set) *string { return &s.img.Dither }), nil, list(pix.Dithers...)},
		{"invert", "", "", "picture", "negative", flag(func(s *set) *bool { return &s.img.Invert }), nil, nil},
		{"bright", "", "N", "picture", "brighter or darker, -1 to 1", real(func(s *set) *float64 { return &s.img.Bright }, -1, 1), nil, nil},
		{"contrast", "", "N", "picture", "more or less contrast, -1 to 5", real(func(s *set) *float64 { return &s.img.Contrast }, -1, 5), nil, nil},
		{"gamma", "", "N", "picture", "lift the shadows (above 1) or deepen them", real(func(s *set) *float64 { return &s.img.Gamma }, 0.05, 10), nil, nil},
		{"saturation", "", "N", "picture", "more or less colour, -1 to 5", real(func(s *set) *float64 { return &s.img.Sat }, -1, 5), nil, nil},
		{"aspect", "", "N", "picture", "height of your terminal's characters over their width, normally 2", real(func(s *set) *float64 { return &s.img.Aspect }, 0.5, 4), nil, nil},
		{"hd", "", "[HOW]", "picture", "real pixels on terminals that can show them: kitty, iterm or sixel", func(s *set, v string) error {
			s.hd = true
			if v == "" {
				return nil
			}
			return oneOf("picture protocol", []string{"kitty", "iterm", "sixel"}, func(s *set) *string { return &s.proto })(s, v)
		}, in([]string{"kitty", "iterm", "sixel"}), list("kitty", "iterm", "sixel")},

		{"who", "", "ART", "say", "who is talking: any piece of art (spectre art)", word(func(s *set) *string { return &s.who }), nil, artNames},
		{"bubble", "", "STYLE", "say", "say, think, shout, whisper, cow, or any frame style", oneOf("bubble", append(append([]string{}, deco.Bubbles...), boxes...), func(s *set) *string { return &s.bubble }), nil, list(append(append([]string{}, deco.Bubbles...), boxes...)...)},
		{"side", "", "WHERE", "say", "where the bubble goes: top or right", oneOf("side", []string{"top", "right"}, func(s *set) *string { return &s.side }), nil, list("top", "right")},

		{"density", "", "N", "play", "how busy the scene is, 1 is normal", real(func(s *set) *float64 { return &s.density }, 0.05, 10), nil, nil},
		{"shuffle", "", "", "play", "go through all scenes in random order, like a screen saver", flag(func(s *set) *bool { return &s.shuffle }), nil, nil},
		{"every", "", "SECS", "play", "seconds per scene when shuffling", real(func(s *set) *float64 { return &s.every }, 1, 86400), nil, nil},
		{"art", "", "NAME", "play", "drawing for scenes that carry one", word(func(s *set) *string { return &s.pieceName }), nil, artNames},
		{"baud", "", "N", "view", "draw at modem speed, for example 9600", whole(func(s *set) *int { return &s.baud }, 50, 100000000), nil, list("2400", "9600", "14400", "28800")},
		{"stream", "", "", "view", "colour lines as they arrive (spectre paint)", flag(func(s *set) *bool { return &s.stream }), nil, nil},

		{"12h", "", "", "clock", "twelve-hour clock", flag(func(s *set) *bool { return &s.hours12 }), nil, nil},
		{"no-seconds", "", "", "clock", "hours and minutes only", flag(func(s *set) *bool { return &s.noSecs }), nil, nil},
		{"no-date", "", "", "clock", "leave out the date", flag(func(s *set) *bool { return &s.noDate }), nil, nil},
		{"zone", "", "NAME", "clock", "time zone such as UTC or Asia/Tokyo", word(func(s *set) *string { return &s.zone }), nil, nil},
		{"message", "", "TEXT", "clock", "what to show when the timer ends", word(func(s *set) *string { return &s.message }), nil, nil},
	}
}

func rampNames() []string    { return sorted(pix.Ramps) }
func paletteNames() []string { return sorted(pix.Palettes) }

func findOpt(name string, short bool) *opt {
	for _, o := range options {
		if !short && o.name == name || short && o.short == name {
			return o
		}
	}
	return nil
}

// spelled lists other ways people write an option.
var spelled = map[string]string{
	"colour": "color", "gradient": "color", "centre": "center", "back-color": "back", "background": "back", "save": "out", "output": "out",
	"effect": "fx", "effects": "fx", "border": "box", "frame": "box", "fullscreen": "full", "duration": "secs", "seconds": "secs", "preset": "look", "theme": "look",
	"format": "as", "colors": "depth", "colours": "depth", "plain": "ascii", "scale": "size", "height": "rows", "justify": "align", "backdrop": "scene",
	"box-colour": "box-color", "saturate": "saturation", "brightness": "bright", "speaker": "who", "flow": "animate", "sat": "saturation",
}

type hit struct {
	o *opt
	v string
}

// scan splits a command line into options and the rest. dash is how many words
// came before a "--", or -1.
func scan(args []string) (hits []hit, rest []string, dash int, err error) {
	dash = -1
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			dash = len(rest)
			rest = append(rest, args[i+1:]...)
			break
		}
		if a == "-" || !strings.HasPrefix(a, "-") {
			rest = append(rest, a)
			continue
		}
		if !strings.HasPrefix(a, "--") { // short: -f slant, -fslant, -aq
			for j, r := range a[1:] {
				o := findOpt(string(r), true)
				if o == nil {
					return nil, nil, 0, fmt.Errorf("unknown option -%c in %q (to print text that starts with a dash, put -- before it)", r, a)
				}
				tail := strings.TrimPrefix(a[1+j+len(string(r)):], "=")
				if o.arg == "" {
					hits = append(hits, hit{o, ""})
					continue
				}
				if tail == "" && i+1 < len(args) && (!o.optional() || o.fits(args[i+1])) {
					i++
					tail = args[i]
				} else if tail == "" && !o.optional() {
					return nil, nil, 0, fmt.Errorf("-%s needs a value: %s", o.short, o.arg)
				} else if o.optional() && tail != "" && !o.fits(tail) {
					hits = append(hits, hit{o, ""}) // -aq is -a -q
					continue
				}
				hits = append(hits, hit{o, tail})
				break
			}
			continue
		}
		name, v, has := strings.Cut(a[2:], "=")
		o := findOpt(name, false)
		if s, ok := spelled[name]; o == nil && ok {
			o = findOpt(s, false)
		}
		if o == nil && strings.HasPrefix(name, "no-") && !has { // --no-box and friends
			if o = findOpt(name[3:], false); o != nil {
				hits = append(hits, hit{o, "off"})
				continue
			}
		}
		if o == nil {
			var names []string
			for _, o := range options {
				names = append(names, o.name)
			}
			if m := col.Suggest(name, names); m != "" {
				return nil, nil, 0, fmt.Errorf("unknown option --%s (did you mean --%s?)", name, m)
			}
			return nil, nil, 0, fmt.Errorf("unknown option --%s; \"spectre help options\" lists them all", name)
		}
		if !has && o.arg != "" {
			if i+1 < len(args) && (!o.optional() || o.fits(args[i+1])) {
				i++
				v = args[i]
			} else if !o.optional() {
				return nil, nil, 0, fmt.Errorf("--%s needs a value: %s", o.name, o.arg)
			}
		}
		hits = append(hits, hit{o, v})
	}
	return hits, rest, dash, nil
}

func (s *set) apply(hits []hit) error {
	for _, h := range hits { // looks come first so that anything else can refine them
		if h.o.name != "look" {
			continue
		}
		l, err := findLook(h.v)
		if err != nil {
			return err
		}
		more, _, _, err := scan(split(l.Args))
		if err == nil {
			err = s.apply(more)
		}
		if err != nil {
			return fmt.Errorf("look %q: %w", l.Name, err)
		}
	}
	for _, h := range hits {
		if h.o.name == "look" {
			continue
		}
		if err := h.o.set(s, h.v); err != nil {
			return fmt.Errorf("--%s: %w", h.o.name, err)
		}
	}
	return nil
}

// split cuts a line into words the way a simple shell would.
func split(s string) (o []string) {
	var b strings.Builder
	var quote rune
	in, esc := false, false
	for _, r := range s {
		switch {
		case esc:
			b.WriteRune(r)
			esc = false
		case quote == '"' && r == '\\':
			esc = true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				b.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote, in = r, true
		case r == ' ' || r == '\t' || r == '\n' || r == '\r':
			if in {
				o = append(o, b.String())
				b.Reset()
				in = false
			}
		default:
			b.WriteRune(r)
			in = true
		}
	}
	if in {
		o = append(o, b.String())
	}
	return o
}

// quote writes a word the way it has to be typed into the shell that started us.
func (c *ctx) quote(a string) string {
	if !c.person {
		return quote(a)
	}
	return quoteFor(term.Shell(), a)
}

// special characters mean something to one shell or another.
const special = " \t\n\"'\\$`!*?[]{}()<>|&;#~%^"

var (
	cmdMarks  = regexp.MustCompile(`[()%!^"<>&|]`)
	psQuotes  = regexp.MustCompile(`['‘’‚‛]`)
	backslash = regexp.MustCompile(`(\\*)"`)
)

// quoteFor knows the shells of Windows. All others are like the one that quote is for.
func quoteFor(shell, a string) string {
	if shell != "cmd" && !powershell(shell) {
		if strings.Contains(a, "'") && strings.Contains(a, "!") { // in double quotes it recalls old commands
			return "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
		return quote(a)
	}
	if a != "" && a == strings.Trim(a, ",") && !strings.ContainsAny(a, special+"@‘’‚‛“”„") {
		return a
	}
	// A program in Windows takes its line apart itself. There \" is a quote, and so
	// backslashes in front of one count double.
	inner := backslash.ReplaceAllString(a, `$1$1\"`)
	double := inner + inner[len(strings.TrimRight(inner, `\`)):]
	switch {
	case shell == "cmd" && !strings.ContainsAny(a, `"%`):
		return `"` + double + `"`
	case shell == "cmd": // it would end its quotes at \", and it looks for %NAMES% inside them
		return cmdMarks.ReplaceAllString(`"`+double+`"`, "^$0")
	case shell == "pwsh":
		inner = a // version 5 leaves quotes and backslashes to us, later ones do not
	case a == "":
		return `'""'`
	case wraps(a):
		inner = double
	}
	return "'" + psQuotes.ReplaceAllString(inner, "$0$0") + "'"
}

// wraps reports whether version 5 of PowerShell puts quotes around a word before it hands it
// on. It should do so for every space, but does not see those after an odd number of quotes.
func wraps(a string) bool {
	odd := false
	for _, r := range a {
		if r == '"' {
			odd = !odd
		} else if unicode.IsSpace(r) && !odd {
			return true
		}
	}
	return false
}

// words is what a text has to be typed as. Nearly always that is one word; what PowerShell
// would break at every space is given to it broken, for we join words with spaces.
func words(shell, text string) []string {
	if shell == "powershell" && !wraps(text) {
		return strings.Split(text, " ")
	}
	return []string{text}
}

// line is the command that draws text with some options, which are quoted already.
func (c *ctx) line(opts []string, text string) string {
	o := []string{"spectre"}
	first, _, _ := strings.Cut(strings.TrimSpace(text), " ")
	if findCommand(first) != nil {
		o = append(o, "text")
	}
	o = append(o, opts...)
	w := []string{text}
	if c.person {
		w = words(term.Shell(), text)
	}
	for _, a := range w {
		if strings.HasPrefix(a, "-") {
			o = append(o, "--")
			break
		}
	}
	for _, a := range w {
		o = append(o, c.quote(a))
	}
	return strings.Join(o, " ")
}

// quote is the reverse of split, for showing commands.
func quote(a string) string {
	if a != "" && a[0] != '=' && !strings.ContainsAny(a, special) { // zsh looks for programs after =
		return a
	}
	if !strings.Contains(a, "'") {
		return "'" + a + "'"
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "`", "\\`").Replace(a) + `"`
}
