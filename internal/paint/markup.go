package paint

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

var attrs = map[string]grid.Attr{
	"bold": grid.Bold, "b": grid.Bold, "dim": grid.Dim, "italic": grid.Italic, "i": grid.Italic, "underline": grid.Underline,
	"u": grid.Underline, "blink": grid.Blink, "reverse": grid.Reverse, "strike": grid.Strike, "s": grid.Strike,
}

// ParseAttr reads a comma-separated list of text attributes.
func ParseAttr(s string) (grid.Attr, error) {
	var a grid.Attr
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '+' || r == ' ' }) {
		v, ok := attrs[strings.ToLower(w)]
		if !ok {
			return 0, fmt.Errorf("unknown attribute %q (use bold, dim, italic, underline, blink, reverse or strike)", w)
		}
		a |= v
	}
	return a, nil
}

// Markup splits text such as
//
//	{red}Hot{/} {ocean}cold{/} {bold}loud{/} {bg:navy}{font:slant}mix{/}{/}
//
// into plain characters and per-letter overrides. Tags may be colours,
// gradients, attributes, bg:COLOUR or font:NAME, and several can share one pair
// of braces, separated by spaces. {/} closes the latest tag, {{ is a literal
// brace, and anything that is not a tag stays as typed.
func Markup(s string) ([]rune, map[int16]*Mark, error) {
	if !strings.Contains(s, "{") {
		return []rune(s), nil, nil
	}
	type open struct {
		m     Mark
		start int16
	}
	var out []rune
	var stack []open
	marks := map[int16]*Mark{}
	letters := int16(0)
	var cur Mark
	var live []*Mark
	shut := func() {
		for _, m := range live {
			m.B = letters
		}
		live = nil
	}
	rs := []rune(s)
	var shared *Mark
	for i := 0; i < len(rs); i++ {
		if rs[i] == '{' {
			if i+1 < len(rs) && rs[i+1] == '{' {
				i++
			} else if end := index(rs[i:], '}'); end > 0 {
				tag := strings.TrimSpace(string(rs[i+1 : i+end]))
				if tag == "/" || tag == "/all" {
					if len(stack) > 0 {
						shut()
						cur = stack[len(stack)-1].m
						stack = stack[:len(stack)-1]
						if tag == "/all" {
							cur, stack = Mark{}, nil
						}
						shared = nil
						i += end
						continue
					}
				} else if m, ok, err := parseTag(tag, cur); err != nil {
					return nil, nil, err
				} else if ok {
					shut()
					stack = append(stack, open{cur, letters})
					cur = m
					shared = nil
					i += end
					continue
				}
			}
		}
		r := rs[i]
		out = append(out, r)
		if r == ' ' || r == '\n' || r == '\t' {
			continue
		}
		letters++
		if cur.Fill != nil || cur.Back.Ok() || cur.Attr != 0 || cur.Font != nil {
			if shared == nil {
				m := cur
				m.A = letters
				shared = &m
				live = append(live, shared)
			}
			marks[letters] = shared
		}
	}
	shut()
	if len(marks) == 0 {
		marks = nil
	}
	return out, marks, nil
}

func index(rs []rune, r rune) int {
	for i, c := range rs {
		if c == r {
			return i
		}
	}
	return -1
}

func parseTag(tag string, m Mark) (Mark, bool, error) {
	if tag == "" {
		return m, false, nil
	}
	for _, w := range strings.Fields(tag) {
		l := strings.ToLower(w)
		switch {
		case strings.HasPrefix(l, "bg:") || strings.HasPrefix(l, "on:"):
			c, err := col.Parse(l[3:])
			if err != nil {
				return m, false, err
			}
			m.Back = c
		case strings.HasPrefix(l, "font:"):
			n, err := font.Find(w[5:])
			if err != nil {
				return m, false, err
			}
			f, err := n.Open()
			if err != nil {
				return m, false, err
			}
			m.Font = f
		default:
			if a, ok := attrs[l]; ok {
				m.Attr |= a
				continue
			}
			g, err := col.ParseGradient(l)
			if err != nil {
				return m, false, nil // not a tag: keep the text as typed
			}
			m.Fill = g
		}
	}
	return m, true, nil
}

// ByChar builds overrides from a list such as "a=red,S=gold,!=#f0f".
func ByChar(ls []font.Letter, spec string, over map[int16]*Mark) (map[int16]*Mark, error) {
	if over == nil {
		over = map[int16]*Mark{}
	}
	want := map[rune]*col.Gradient{}
	for _, kv := range strings.Split(spec, ",") {
		k, v, ok := strings.Cut(kv, "=")
		if k == "" && strings.HasPrefix(v, "=") { // "==red" colours the equals sign
			k, v = "=", v[1:]
		}
		if !ok || k == "" {
			return nil, fmt.Errorf("%q should look like letters=colour, for example ae=red", kv)
		}
		g, err := col.ParseGradient(strings.ReplaceAll(v, "/", ","))
		if err != nil {
			return nil, err
		}
		for _, r := range k {
			want[r] = g
		}
	}
	for _, l := range ls {
		if g := want[l.R]; g != nil && l.L > 0 && over[l.L] == nil {
			over[l.L] = &Mark{Fill: g, A: l.L, B: l.L}
		}
	}
	return over, nil
}

// ByWord builds overrides from a list such as "Hello=red,3=gold": words are
// meant by what they say, whatever their case, or by their place in the text.
func ByWord(ls []font.Letter, spec string, over map[int16]*Mark) (map[int16]*Mark, error) {
	if over == nil {
		over = map[int16]*Mark{}
	}
	bare := func(s string) string {
		return strings.ToLower(strings.TrimFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }))
	}
	want := map[string]*col.Gradient{}
	for _, kv := range strings.Split(spec, ",") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("%q should look like word=colour, for example Hello=red or 2=gold", kv)
		}
		g, err := col.ParseGradient(strings.ReplaceAll(v, "/", ","))
		if err != nil {
			return nil, err
		}
		if b := bare(k); b != "" {
			k = b
		}
		want[strings.TrimSpace(k)] = g
	}
	for i := 0; i < len(ls); {
		if ls[i].L == 0 {
			i++
			continue
		}
		j, word := i, ""
		for j < len(ls) && ls[j].L > 0 && ls[j].W == ls[i].W {
			word += string(ls[j].R)
			j++
		}
		key := bare(word)
		if key == "" {
			key = word
		}
		g := want[key]
		if g == nil {
			g = want[strconv.Itoa(int(ls[i].W))]
		}
		if g != nil {
			m := &Mark{Fill: g, A: ls[i].L, B: ls[j-1].L}
			for _, l := range ls[i:j] {
				if over[l.L] == nil {
					over[l.L] = m
				}
			}
		}
		i = j
	}
	return over, nil
}

// Initials gives the first letter of every word a colour of its own.
func Initials(ls []font.Letter, g *col.Gradient, over map[int16]*Mark) map[int16]*Mark {
	if over == nil {
		over = map[int16]*Mark{}
	}
	last := int16(0)
	for _, l := range ls {
		if l.L > 0 && l.W != last {
			if last = l.W; over[l.L] == nil {
				over[l.L] = &Mark{Fill: g, A: l.L, B: l.L}
			}
		}
	}
	return over
}

// Fonts extracts the font overrides in the form font.Set wants.
func Fonts(over map[int16]*Mark) map[int16]font.Font {
	var o map[int16]font.Font
	for l, m := range over {
		if m.Font != nil {
			if o == nil {
				o = map[int16]font.Font{}
			}
			o[l] = m.Font
		}
	}
	return o
}
