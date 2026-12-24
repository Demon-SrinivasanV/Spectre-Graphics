// Package font sets text in every kind of terminal font: FIGlet and TOIlet
// character fonts, TheDraw colour fonts, bitmap fonts, single-stroke vector
// fonts and TrueType/OpenType outlines.
package font

import (
	"strings"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/raster"
)

// Kind is the technology behind a font.
type Kind uint8

// Font kinds.
const (
	FIG     Kind = iota + 1 // FIGlet .flf and TOIlet .tlf: letters drawn with characters
	TDF                     // TheDraw .tdf: 1990s BBS colour fonts
	Pixel                   // bitmap fonts: BDF, PSF, HEX
	Stroke                  // single-line vector fonts: Hershey and friends
	Outline                 // TrueType and OpenType
)

func (k Kind) String() string {
	return [...]string{"?", "figlet", "tdf", "pixel", "stroke", "outline"}[k]
}

// Scalable reports whether the font redraws itself crisply at any size.
func (k Kind) Scalable() bool { return k >= Pixel }

// Flag records what a font can do.
type Flag uint32

// Font capabilities, worked out when the archive is built.
const (
	HasUpper Flag = 1 << iota
	HasLower      // lowercase letters exist
	RealCase      // and look different from the capitals
	HasDigit
	HasPunct // most ASCII punctuation
	HasAccent
	IsColor   // carries its own colours
	IsUnicode // drawn with characters beyond ASCII
	IsNovel   // swaps letters for codes or pictures
	IsPick    // hand-picked favourite
	IsScript
	IsGothic
	IsSlant
	Is3D
	IsShadow
	IsHollow
	IsRTL
	IsMono // every letter equally wide
	IsRetro
)

// Info describes one font.
type Info struct {
	ID, Name string
	Kind     Kind
	Height   int // rows (character fonts) or pixels (bitmap fonts)
	Flags    Flag
	Source   string // which collection it came from
	Path     string // set for fonts loaded from disk
	index    int
	open     func() (Font, error)
}

// Case summarises letter-case support: "Aa", "AA" (lowercase repeats the
// capitals), "A-" (capitals only) or "-a".
func (i *Info) Case() string {
	u, l := i.Flags&HasUpper != 0, i.Flags&HasLower != 0
	switch {
	case u && l && i.Flags&RealCase != 0:
		return "Aa"
	case u && l:
		return "AA"
	case u:
		return "A-"
	case l:
		return "-a"
	}
	return "--"
}

// Tags lists the font's traits as searchable words.
func (i *Info) Tags() []string {
	t := []string{i.Kind.String()}
	for _, f := range flagNames {
		if i.Flags&f.f != 0 {
			t = append(t, f.n)
		}
	}
	if !i.Kind.Scalable() {
		switch {
		case i.Height <= 3:
			t = append(t, "tiny")
		case i.Height <= 5:
			t = append(t, "small")
		case i.Height <= 8:
			t = append(t, "medium")
		case i.Height <= 12:
			t = append(t, "large")
		default:
			t = append(t, "huge")
		}
	} else {
		t = append(t, "scalable")
	}
	return t
}

var flagNames = []struct {
	f Flag
	n string
}{
	{IsPick, "pick"}, {RealCase, "mixed-case"}, {HasDigit, "digits"}, {HasPunct, "symbols"}, {HasAccent, "accents"},
	{IsColor, "color"}, {IsUnicode, "unicode"}, {IsNovel, "novelty"}, {IsScript, "script"}, {IsGothic, "gothic"},
	{IsSlant, "slant"}, {Is3D, "3d"}, {IsShadow, "shadow"}, {IsHollow, "hollow"}, {IsRTL, "rtl"}, {IsMono, "mono"},
	{IsRetro, "retro"},
}

// TagNames lists every tag that can be searched for.
func TagNames() []string {
	var o []string
	for _, f := range flagNames {
		o = append(o, f.n)
	}
	return append(o, "tiny", "small", "medium", "large", "huge", "scalable", "figlet", "tdf", "pixel", "stroke", "outline")
}

// Letter is one character to set, with the indices that later drive per-letter,
// per-word and per-line colour.
type Letter struct {
	R    rune
	L, W int16
}

// Opts tunes how a line is set.
type Opts struct {
	Scale  float64     // 1 = natural size
	Rows   int         // exact height in rows for scalable fonts; 0 = use Scale
	Mode   raster.Mode // how pixels become characters
	Gap    int         // extra columns between letters (may be negative)
	Smush  int         // -1 font default, otherwise a FIGlet layout number
	Weight float64     // stroke weight, 1 = normal
	Slant  float64     // columns of lean per row
	Ink    string      // characters for the ink mode
	Style  int         // TheDraw outline style, 0-18
}

// Font can set a line of text.
type Font interface {
	Info() *Info
	// Has reports whether r has a visible glyph (or is a space).
	Has(r rune) bool
	// Line sets letters side by side.
	Line(ls []Letter, o *Opts) *grid.Grid
}

// Resolve finds a character the font can actually draw: r itself, the other
// case, or r without its accent. ok is false when nothing fits.
func Resolve(f Font, r rune) (rune, bool) {
	if f.Has(r) {
		return r, true
	}
	if s := swapCase(r); s != r && f.Has(s) {
		return s, true
	}
	if a := grid.FoldLatin(r); a != 0 {
		if f.Has(a) {
			return a, true
		}
		if s := swapCase(a); f.Has(s) {
			return s, true
		}
	}
	if s, ok := lookalike[r]; ok && f.Has(s) {
		return s, true
	}
	return r, false
}

var lookalike = map[rune]rune{
	'“': '"', '”': '"', '‘': '\'', '’': '\'', '–': '-', '—': '-', '…': '.', '•': '*', '·': '.', '×': 'x', '÷': '/',
	'\u00a0': ' ', '`': '\'', '´': '\'', '−': '-', '‐': '-', '‑': '-', '″': '"', '′': '\'', '¦': '|',
}

func swapCase(r rune) rune {
	if u := []rune(strings.ToUpper(string(r))); len(u) == 1 && u[0] != r {
		return u[0]
	}
	if l := []rune(strings.ToLower(string(r))); len(l) == 1 {
		return l[0]
	}
	return r
}
