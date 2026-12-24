package grid

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
)

// Enc turns a canvas into terminal output.
type Enc struct {
	Depth  col.Depth
	ASCII  bool // swap every non-ASCII character for a lookalike
	NoAttr bool // plain text, no escape codes at all
	Keep   bool // keep trailing blanks
}

type pen struct {
	fg, bg col.C
	a      Attr
}

func (e Enc) appendPen(b []byte, from, to pen) []byte {
	if from == to || e.NoAttr {
		return b
	}
	if to == (pen{}) {
		return append(b, "\x1b[0m"...)
	}
	b = append(b, '\x1b', '[')
	n := len(b)
	sep := func() {
		if len(b) > n {
			b = append(b, ';')
		}
	}
	if from.a != to.a {
		if from.a&^to.a != 0 {
			b = append(b, '0')
			from = pen{}
		}
		for i, code := range [...]byte{'1', '2', '3', '4', '5', '7', '9'} {
			if to.a&^from.a&(1<<i) != 0 {
				sep()
				b = append(b, code)
			}
		}
	}
	if e.Depth != col.Mono {
		if from.fg != to.fg {
			sep()
			b = e.Depth.AppendSGR(b, to.fg, false)
		}
		if from.bg != to.bg {
			sep()
			b = e.Depth.AppendSGR(b, to.bg, true)
		}
	}
	if len(b) == n {
		return b[:n-2]
	}
	return append(b, 'm')
}

func (e Enc) appendRune(b []byte, r rune) []byte {
	switch {
	case r == 0:
		return append(b, ' ')
	case r == Wide:
		return b
	case r < 0x80:
		if r < 32 || r == 0x7f {
			r = ' '
		}
		return append(b, byte(r))
	case e.ASCII:
		if RuneWidth(r) == 2 {
			b = append(b, ToASCII(r))
		}
		return append(b, ToASCII(r))
	}
	if hostile(r) {
		r = ' '
	}
	return utf8.AppendRune(b, r)
}

// hostile reports characters that could steer the terminal instead of being
// shown: C1 controls (0x9b starts an escape sequence on some terminals), and
// marks that are invisible or reorder text. Art and fonts come from anywhere,
// so they never reach the output.
func hostile(r rune) bool {
	return r < 0xa0 || r >= 0x200b && r <= 0x200f || r >= 0x2028 && r <= 0x202e || r >= 0x2060 && r <= 0x206f ||
		r == 0xfeff || r >= 0xd800 && r <= 0xdfff || r > 0x10ffff
}

// Clean strips control characters from a name or message taken from a file.
func Clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || r >= 0x7f && hostile(r) {
			return -1
		}
		return r
	}, s)
}

func (c *Cell) pen(d col.Depth) pen {
	p := pen{c.FG, c.BG, c.A}
	if c.R == 0 || c.R == ' ' {
		p.fg = 0
		p.a &= Underline | Reverse | Strike
	}
	if d == col.Mono {
		p.fg, p.bg = 0, 0
	}
	return p
}

// Append writes the whole canvas, one line per row, resetting at line ends so
// the result can be pasted, piped or saved safely.
func (e Enc) Append(b []byte, g *Grid) []byte {
	for y := 0; y < g.H; y++ {
		row := g.Row(y)
		n := len(row)
		if !e.Keep {
			for n > 0 && row[n-1].Empty() && row[n-1].A&(Underline|Reverse) == 0 {
				n--
			}
		}
		var cur pen
		for x := 0; x < n; x++ {
			c := &row[x]
			if c.R == Wide {
				continue
			}
			p := c.pen(e.Depth)
			b = e.appendPen(b, cur, p)
			cur = p
			b = e.appendRune(b, c.R)
		}
		b = e.appendPen(b, cur, pen{})
		b = append(b, '\n')
	}
	return b
}

// Diff writes only what changed since prev (nil means redraw everything).
// The canvas is drawn with its corner at column ox, row oy (0-based).
func (e Enc) Diff(b []byte, g, prev *Grid, ox, oy int) []byte {
	return e.diff(b, g, prev, func(b []byte, x, y int) []byte {
		b = append(b, '\x1b', '[')
		b = strconv.AppendInt(b, int64(oy+y+1), 10)
		b = append(b, ';')
		b = strconv.AppendInt(b, int64(ox+x+1), 10)
		return append(b, 'H')
	})
}

// DiffHere is like Diff for a canvas somewhere in the middle of the scrollback:
// the cursor must be at its top left corner, and ends up there again.
func (e Enc) DiffHere(b []byte, g, prev *Grid) []byte {
	at := 0
	step := func(b []byte, n int, down, up byte) []byte {
		if n == 0 {
			return b
		}
		c := down
		if n < 0 {
			n, c = -n, up
		}
		b = append(b, '\x1b', '[')
		b = strconv.AppendInt(b, int64(n), 10)
		return append(b, c)
	}
	b = e.diff(b, g, prev, func(b []byte, x, y int) []byte {
		b = step(b, y-at, 'B', 'A')
		at = y
		b = append(b, '\r')
		return step(b, x, 'C', 'D')
	})
	b = step(b, -at, 'B', 'A')
	return append(b, '\r')
}

func (e Enc) diff(b []byte, g, prev *Grid, move func(b []byte, x, y int) []byte) []byte {
	full := prev == nil || prev.W != g.W || prev.H != g.H
	var cur pen
	for y := 0; y < g.H; y++ {
		row := g.Row(y)
		last := -2 // column the cursor sits at, when known
		for x := 0; x < len(row); x++ {
			c := &row[x]
			if !full {
				o := &prev.C[y*g.W+x]
				if o.R == c.R && o.FG == c.FG && o.BG == c.BG && o.A == c.A {
					continue
				}
				if c.R == Wide && x > 0 { // repaint the pair together
					if last != x+1 {
						x--
						c = &row[x]
					}
				}
			}
			if c.R == Wide {
				continue
			}
			if last != x {
				if last >= 0 && x > last && x-last < 4 && !full {
					// Cheaper to rewrite a short gap than to move the cursor.
					for k := last; k < x; k++ {
						if row[k].R == Wide {
							continue
						}
						p := row[k].pen(e.Depth)
						b = e.appendPen(b, cur, p)
						cur = p
						b = e.appendRune(b, row[k].R)
					}
				} else {
					b = move(b, x, y)
				}
			}
			p := c.pen(e.Depth)
			b = e.appendPen(b, cur, p)
			cur = p
			b = e.appendRune(b, c.R)
			last = x + 1
			if x+1 < len(row) && row[x+1].R == Wide {
				last = x + 2
			}
		}
	}
	return e.appendPen(b, cur, pen{})
}

// ToASCII picks a plain ASCII lookalike for r.
func ToASCII(r rune) byte {
	switch {
	case r < 0x80:
		return byte(r)
	case r >= 0x2500 && r <= 0x257F:
		switch r {
		case '─', '━', '╌', '╍', '┄', '┅', '┈', '┉', '╴', '╶', '╸', '╺', '╼', '╾':
			return '-'
		case '═':
			return '='
		case '│', '┃', '║', '╎', '╏', '┆', '┇', '┊', '┋', '╵', '╷', '╹', '╻', '╽', '╿':
			return '|'
		case '╱':
			return '/'
		case '╲':
			return '\\'
		case '╳':
			return 'X'
		case '╭', '╯':
			return '/'
		case '╮', '╰':
			return '\\'
		}
		return '+'
	case r >= 0x2580 && r <= 0x259F:
		return "\"____o######|||||:+%\"|,.`L\\P7'/d"[r-0x2580]
	case r >= 0x2800 && r <= 0x28FF:
		n := 0
		for v := r - 0x2800; v != 0; v &= v - 1 {
			n++
		}
		return " .:-=+*%#"[n]
	case r >= 0x1FB00 && r <= 0x1FB3B, r >= 0x1CD00 && r <= 0x1CDE5:
		return '#'
	}
	switch r {
	case '■', '●', '◆', '▲', '▼', '★', '◼', '⬛', '⬤':
		return '#'
	case '□', '○', '◇', '△', '▽', '☆', '◻':
		return 'o'
	case '•', '·', '∙', '‧', '⋅', '˙':
		return '.'
	case '“', '”', '„':
		return '"'
	case '‘', '’', '´', 'ˈ':
		return '\''
	case '–', '—', '―', '‒', '−', '¯', '‾':
		return '-'
	case '…':
		return '.'
	case '×', '✕', '✖', '✗':
		return 'x'
	case '÷':
		return '/'
	case '←', '‹', '«', '◀', '◄':
		return '<'
	case '→', '›', '»', '▶', '►', '❯':
		return '>'
	case '↑', '⌃':
		return '^'
	case '↓':
		return 'v'
	case '✓', '✔':
		return 'v'
	case '♥', '❤', '♡':
		return '*'
	case '✦', '✧', '✶', '✷', '✸', '✹', '✺', '❄', '❅', '❆', '✱', '✳':
		return '*'
	case 0xA0:
		return ' '
	}
	if b := foldLatin(r); b != 0 {
		return b
	}
	return '?'
}

// foldLatin strips accents from the common Latin letters; 0 means no match.
func foldLatin(r rune) byte {
	const from = "ÀÁÂÃÄÅàáâãäåÇçÈÉÊËèéêëÌÍÎÏìíîïÑñÒÓÔÕÖØòóôõöøÙÚÛÜùúûüÝýÿŠšŽžŁłŒœÆæÐðÞþß¡¿¢£¥§°©®"
	const to = "AAAAAAaaaaaaCcEEEEeeeeIIIIiiiiNnOOOOOOooooooUUUUuuuuYyySsZzLlOoAaDdPps!?cLYSoCR"
	i := 0
	for _, f := range from {
		if f == r {
			return to[i]
		}
		i++
	}
	return 0
}

// FoldLatin exposes accent folding for font fallback; 0 means no match.
func FoldLatin(r rune) rune { return rune(foldLatin(r)) }
