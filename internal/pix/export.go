package pix

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"html"
	"image"
	"image/png"
	"io"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/font"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// Shot is finished work on its way to a file: one canvas, or several in turn.
type Shot struct {
	Frames    []*grid.Grid
	Delay     []float64 // seconds per frame
	Look      Look
	Depth     col.Depth
	ASCII     bool
	Title, By string
	Loop      int // times to play; 0 = for ever
}

// Format is a kind of file work can be saved as.
type Format struct {
	Name, Exts, About string
	Moves             bool // can hold an animation
	write             func(w *bufio.Writer, s *Shot) error
}

// Formats lists every file kind that can be written.
func Formats() []*Format { return formats }

var formats []*Format

func init() {
	formats = []*Format{
		{"txt", ".txt .asc .nfo .diz .text", "plain text, no colour", false, writeText},
		{"ansi", ".ansi .utf8ans .motd", "coloured text for modern terminals (UTF-8), show it with cat", false, writeANSI},
		{"ans", ".ans", "classic ANSI art: 16 colours, CP437, with a SAUCE record", false, writeANS},
		{"png", ".png .apng", "picture; animated PNG when it moves", true, writePNG},
		{"gif", ".gif", "picture or animation, plays everywhere", true, writeGIF},
		{"svg", ".svg", "sharp at any size, moving or still", true, writeSVG},
		{"html", ".html .htm", "web page with selectable text, moving or still", true, writeHTML},
		{"cast", ".cast", "asciinema recording", true, writeCast},
		{"sh", ".sh", "shell script that shows or plays it, nothing to install", true, writeSh},
		{"ps1", ".ps1", "the same for PowerShell", true, writePS},
		{"irc", ".irc .mirc", "mIRC colour codes for chat", false, writeIRC},
		{"discord", ".discord", "coloured code block to paste into Discord", false, writeDiscord},
		{"md", ".md .markdown", "Markdown code block", false, writeMD},
		{"json", ".json", "every cell with its colours, for other programs", true, writeJSON},
	}
	for _, l := range langs {
		l := l
		formats = append(formats, &Format{l.name, "." + l.name, "string constant for " + l.about, false, l.write})
	}
}

// FormatFor picks a format from a file name, or from a bare format name.
func FormatFor(path string) *Format {
	ext := strings.ToLower(filepath.Ext(path))
	for _, f := range formats {
		if f.Name == strings.ToLower(path) || ext != "" && strings.Contains(f.Exts+" ", ext+" ") {
			return f
		}
	}
	return nil
}

// Write saves the shot.
func (f *Format) Write(w io.Writer, s *Shot) error {
	if len(s.Frames) == 0 {
		return errors.New("nothing to save")
	}
	for len(s.Delay) < len(s.Frames) {
		s.Delay = append(s.Delay, 0.1)
	}
	b := bufio.NewWriterSize(w, 1<<16)
	if err := f.write(b, s); err != nil {
		return err
	}
	return b.Flush()
}

func (s *Shot) last() *grid.Grid { return s.Frames[len(s.Frames)-1] }

func (s *Shot) enc() grid.Enc { return grid.Enc{Depth: s.Depth, ASCII: s.ASCII} }

func (s *Shot) secs() (t float64) {
	for _, d := range s.Delay[:len(s.Frames)] {
		t += d
	}
	return t
}

func plain(s *Shot, g *grid.Grid) string {
	return string(grid.Enc{NoAttr: true, ASCII: s.ASCII}.Append(nil, g))
}

func writeText(w *bufio.Writer, s *Shot) error {
	_, err := w.WriteString(plain(s, s.last()))
	return err
}

func writeANSI(w *bufio.Writer, s *Shot) error {
	_, err := w.Write(s.enc().Append(nil, s.last()))
	return err
}

// ---- classic ANSI --------------------------------------------------------------------

var toCP437 = map[rune]byte{}

func cp437(r rune) byte {
	if len(toCP437) == 0 {
		for i := 255; i > 0; i-- {
			toCP437[font.CP437[i]] = byte(i)
		}
	}
	if r >= 32 && r < 127 {
		return byte(r)
	}
	if b, ok := toCP437[r]; ok && b >= 32 {
		return b
	}
	switch r { // close relatives
	case '╭', '┏':
		return toCP437['┌']
	case '╮', '┓':
		return toCP437['┐']
	case '╰', '┗':
		return toCP437['└']
	case '╯', '┛':
		return toCP437['┘']
	case '━':
		return toCP437['─']
	case '┃':
		return toCP437['│']
	case '●', '•', '◆':
		return 254
	}
	return grid.ToASCII(r)
}

func writeANS(w *bufio.Writer, s *Shot) error {
	g := s.last()
	var b []byte
	pen := [3]int{7, 0, 0}
	for y := 0; y < g.H; y++ {
		row := g.Row(y)
		n := len(row)
		for n > 0 && row[n-1].Empty() {
			n--
		}
		for x := 0; x < n; x++ {
			c := row[x]
			if c.R == grid.Wide {
				b = append(b, ' ')
				continue
			}
			p := [3]int{7, 0, 0}
			if c.FG.Ok() {
				p[0] = int(col.To16(c.FG))
			}
			if c.BG.Ok() {
				p[1] = int(col.To16(c.BG))
			}
			if c.A&grid.Reverse != 0 {
				p[0], p[1] = p[1], p[0]
			}
			if c.R <= ' ' {
				p[0] = pen[0]
				if p[1] == 0 && pen[1] == 0 {
					p = pen
				}
			}
			if p != pen {
				b = append(b, "\x1b[0"...)
				if p[0] > 7 {
					b = append(b, ";1"...)
				}
				if p[1] > 7 {
					b = append(b, ";5"...)
				}
				b = append(b, fmt.Sprintf(";%d;%dm", 30+p[0]&7, 40+p[1]&7)...)
				pen = p
			}
			if c.R == 0 {
				c.R = ' '
			}
			b = append(b, cp437(c.R))
		}
		if pen[1] != 0 {
			b = append(b, "\x1b[0m"...)
			pen = [3]int{7, 0, 0}
		}
		if n < 80 || g.W != 80 {
			b = append(b, "\r\n"...)
		}
	}
	b = append(b, "\x1b[0m"...)
	_, err := w.Write(AddSauce(b, s.Title, s.By, max(g.W, 80), g.H))
	return err
}

// ---- pictures ------------------------------------------------------------------------

func writePNG(w *bufio.Writer, s *Shot) error {
	enc := png.Encoder{CompressionLevel: png.DefaultCompression}
	if len(s.Frames) == 1 {
		return enc.Encode(w, s.Look.Image(s.Frames[0]))
	}
	// An animated PNG is an ordinary PNG with more frames in extra chunks.
	be := binary.BigEndian
	chunk := func(kind string, d []byte) {
		var h [8]byte
		be.PutUint32(h[:], uint32(len(d)))
		copy(h[4:], kind)
		w.Write(h[:])
		w.Write(d)
		c := crc32.NewIEEE()
		c.Write(h[4:])
		c.Write(d)
		w.Write(be.AppendUint32(nil, c.Sum32()))
	}
	seq := uint32(0)
	var prev *image.NRGBA
	for i, g := range s.Frames {
		im := s.Look.Image(g)
		r := im.Bounds()
		if prev != nil && prev.Bounds() == r {
			r = changed(prev, im)
		}
		var buf bytes.Buffer
		var part image.Image = im.SubImage(r)
		if s.Look.Clear {
			part = see{part} // keep every frame in the same pixel format
		}
		if err := enc.Encode(&buf, part); err != nil {
			return err
		}
		if i == 0 {
			w.WriteString("\x89PNG\r\n\x1a\n")
		}
		b := buf.Bytes()[8:]
		control := func() {
			d := be.AppendUint32(nil, seq)
			seq++
			for _, v := range []int{r.Dx(), r.Dy(), r.Min.X, r.Min.Y} {
				d = be.AppendUint32(d, uint32(v))
			}
			d = be.AppendUint16(d, uint16(math.Round(s.Delay[i]*1000)))
			d = be.AppendUint16(d, 1000)
			chunk("fcTL", append(d, 0, 0))
		}
		for len(b) >= 12 {
			n := int(be.Uint32(b))
			kind, d := string(b[4:8]), b[8:8+n]
			b = b[12+n:]
			switch {
			case kind == "IHDR" && i == 0:
				chunk(kind, d)
				a := be.AppendUint32(nil, uint32(len(s.Frames)))
				chunk("acTL", be.AppendUint32(a, uint32(s.Loop)))
				control()
			case kind == "IHDR":
				control()
			case kind == "IDAT" && i == 0:
				chunk(kind, d)
			case kind == "IDAT":
				chunk("fdAT", append(be.AppendUint32(nil, seq), d...))
				seq++
			}
		}
		prev = im
	}
	chunk("IEND", nil)
	return nil
}

type see struct{ image.Image }

func (see) Opaque() bool { return false }

// changed is the smallest rectangle in which two pictures differ.
func changed(a, b *image.NRGBA) image.Rectangle {
	w, h := b.Rect.Dx(), b.Rect.Dy()
	x0, y0, x1, y1 := w, h, 0, 0
	for y := 0; y < h; y++ {
		p, q := a.Pix[y*a.Stride:y*a.Stride+w*4], b.Pix[y*b.Stride:y*b.Stride+w*4]
		if bytes.Equal(p, q) {
			continue
		}
		y0, y1 = min(y0, y), y+1
		l := 0
		for p[l] == q[l] {
			l++
		}
		r := w*4 - 1
		for p[r] == q[r] {
			r--
		}
		x0, x1 = min(x0, l/4), max(x1, r/4+1)
	}
	if x1 <= x0 {
		return image.Rect(0, 0, 1, 1)
	}
	return image.Rect(x0, y0, x1, y1)
}

// ---- web page --------------------------------------------------------------------------

func writeHTML(w *bufio.Writer, s *Shot) error {
	class := map[string]string{}
	var css strings.Builder
	frame := func(g *grid.Grid) string {
		var b strings.Builder
		for y := 0; y < g.H; y++ {
			row, open := g.Row(y), ""
			n := len(row)
			for n > 0 && row[n-1].Empty() {
				n--
			}
			for x := 0; x < n; x++ {
				c := row[x]
				if c.R == grid.Wide {
					continue
				}
				st := ""
				if c.FG.Ok() && c.R > ' ' {
					st += "color:" + c.FG.String() + ";"
				}
				if c.BG.Ok() {
					st += "background:" + c.BG.String() + ";"
				}
				for i, a := range []string{"font-weight:bold;", "opacity:.6;", "font-style:italic;", "text-decoration:underline;", "", "filter:invert(1);", "text-decoration:line-through;"} {
					if c.A&(1<<i) != 0 {
						st += a
					}
				}
				if st != open {
					if open != "" {
						b.WriteString("</b>")
					}
					if st != "" {
						k, ok := class[st]
						if !ok {
							k = "c" + strconv.FormatInt(int64(len(class)), 36)
							class[st] = k
							fmt.Fprintf(&css, ".%s{%s}", k, st)
						}
						b.WriteString("<b class=" + k + ">")
					}
					open = st
				}
				r := c.R
				if s.ASCII {
					r = rune(grid.ToASCII(max(r, ' ')))
				}
				b.WriteString(html.EscapeString(string(max(r, ' '))))
			}
			if open != "" {
				b.WriteString("</b>")
			}
			b.WriteByte('\n')
		}
		return b.String()
	}
	fs := make([]string, len(s.Frames))
	for i, g := range s.Frames {
		fs[i] = frame(g)
	}
	bg, fg := s.Look.BG.String(), s.Look.FG.String()
	if s.Look.Clear {
		bg = "transparent"
	}
	title := s.Title
	if title == "" {
		title = "Spectre Graphics"
	}
	fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>%s</title>
<style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:%s;color:%s}
pre{margin:0;padding:1em;line-height:1.18;font-family:"Cascadia Mono","JetBrains Mono","DejaVu Sans Mono",Menlo,Consolas,monospace}
b{font-weight:inherit}%s</style></head>
<body><pre id="p">%s</pre>`, html.EscapeString(title), bg, fg, css.String(), fs[len(fs)-1])
	if len(fs) > 1 {
		var ms []int
		for _, d := range s.Delay[:len(fs)] {
			ms = append(ms, int(d*1000))
		}
		f, _ := json.Marshal(fs) // escapes < and > too, so nothing can end the script early
		d, _ := json.Marshal(ms)
		fmt.Fprintf(w, "\n<script>const f=%s,d=%s,p=document.getElementById('p');let i=0,n=0;(function go(){p.innerHTML=f[i];const w=d[i];if(++i==f.length){i=0;if(%d&&++n>=%d)return}setTimeout(go,w)})()</script>", f, d, s.Loop, s.Loop)
	}
	_, err := w.WriteString("</body></html>\n")
	return err
}

// ---- things that play in a terminal ---------------------------------------------------

func writeCast(w *bufio.Writer, s *Shot) error {
	g := s.last()
	title, _ := json.Marshal(s.Title)
	fmt.Fprintf(w, `{"version": 2, "width": %d, "height": %d, "title": %s, "env": {"TERM": "xterm-256color"}}`+"\n", g.W, g.H, title)
	t := 0.0
	var prev *grid.Grid
	for i, g := range s.Frames {
		out := s.enc().Diff(nil, g, prev, 0, 0)
		if i == 0 {
			out = append([]byte("\x1b[?25l\x1b[2J"), out...)
		}
		d, _ := json.Marshal(string(out))
		fmt.Fprintf(w, "[%.4f, \"o\", %s]\n", t, d)
		t += s.Delay[i]
		prev = g
	}
	_, err := fmt.Fprintf(w, `[%.4f, "o", "\u001b[?25h\r\n"]`+"\n", t)
	return err
}

func writeSh(w *bufio.Writer, s *Shot) error {
	w.WriteString("#!/bin/sh\n# Made with Spectre Graphics. Show it with: sh this-file\n")
	if len(s.Frames) == 1 {
		w.WriteString("cat <<'SPECTRE_END'\n")
		w.Write(s.enc().Append(nil, s.Frames[0]))
		_, err := w.WriteString("SPECTRE_END\n")
		return err
	}
	g := s.last()
	w.WriteString("e=$(printf '\\033')\ntrap 'printf \"%s[0m%s[?25h\\n\" \"$e\" \"$e\"; exit 0' INT TERM\nprintf '%s[?25l' \"$e\"\n")
	fmt.Fprintf(w, "up() { printf '%%s[%dA' \"$e\"; }\nn=%d\nwhile :; do\n", g.H, s.Loop)
	for i, g := range s.Frames {
		if i > 0 {
			w.WriteString("up\n")
		}
		w.WriteString("cat <<'SPECTRE_END'\n")
		e := s.enc()
		for y := 0; y < g.H; y++ {
			b := e.Append(nil, g.Sub(0, y, g.W, 1))
			w.Write(bytes.TrimSuffix(b, []byte("\n")))
			w.WriteString("\x1b[K\n")
		}
		fmt.Fprintf(w, "SPECTRE_END\nsleep %.3f\n", s.Delay[i])
	}
	_, err := w.WriteString("n=$((n-1))\n[ \"$n\" -eq 0 ] && break\nup\ndone\nprintf '%s[?25h' \"$e\"\n")
	return err
}

// psPlayer goes by a clock, for in Windows every sleep takes a little longer than asked for. It
// does not hurry after it was held up, as by selecting text in the window.
const psPlayer = `$d = @(%s)
$n = %d
$t = 0
$w = [Diagnostics.Stopwatch]::StartNew()
try {
  Write-Host -NoNewline "$e[?25l"
  do {
    $i = 0
    foreach ($x in $f) {
      Write-Host $x
      $t += $d[$i++ %% $d.Count]
      $left = $t - $w.ElapsedMilliseconds
      if ($left -gt 0) { Start-Sleep -Milliseconds $left } elseif ($left -lt -500) { $t -= $left }
      Write-Host -NoNewline "$e[%dA"
    }
    $n--
  } while ($n -ne 0)
} finally { Write-Host "$e[%dB$e[?25h" }
`

// writePS begins with a mark that tells version 5 of PowerShell to read the file as UTF-8.
func writePS(w *bufio.Writer, s *Shot) error {
	w.WriteString("\ufeff# Made with Spectre Graphics. Show it with: powershell -ExecutionPolicy Bypass -File this-file\n")
	w.WriteString("$old = [Console]::OutputEncoding\ntry { [Console]::OutputEncoding = [Text.Encoding]::UTF8 } catch { }\n$e = [char]27\n$f = @(\n")
	quote := strings.NewReplacer("`", "``", "$", "`$", "\"", "`\"", "“", "`“", "”", "`”", "„", "`„", "\x1b", "${e}")
	moves := len(s.Frames) > 1
	for i, g := range s.Frames {
		if i > 0 {
			w.WriteString(",\n")
		}
		w.WriteByte('"')
		e := s.enc()
		for y := 0; y < g.H; y++ {
			if y > 0 {
				w.WriteString("`n")
			}
			w.WriteString(quote.Replace(strings.TrimSuffix(string(e.Append(nil, g.Sub(0, y, g.W, 1))), "\n")))
			if moves {
				w.WriteString("${e}[K") // nothing may stay of the frame before
			}
		}
		w.WriteByte('"')
	}
	w.WriteString("\n)\n")
	if moves {
		var ms []string
		same := true
		for _, d := range s.Delay[:len(s.Frames)] {
			ms = append(ms, strconv.FormatFloat(math.Round(d*1e4)/10, 'f', -1, 64))
			same = same && ms[len(ms)-1] == ms[0]
		}
		if same {
			ms = ms[:1]
		}
		h := s.last().H
		fmt.Fprintf(w, psPlayer, strings.Join(ms, ", "), s.Loop, h, h)
	} else {
		w.WriteString("Write-Host $f[0]\n")
	}
	_, err := w.WriteString("try { [Console]::OutputEncoding = $old } catch { }\n")
	return err
}

// ---- chat ------------------------------------------------------------------------------

func writeIRC(w *bufio.Writer, s *Shot) error {
	mirc := [16]int{1, 5, 3, 7, 2, 6, 10, 15, 14, 4, 9, 8, 12, 13, 11, 0}
	g := s.last()
	for y := 0; y < g.H; y++ {
		row := g.Row(y)
		n := len(row)
		for n > 0 && row[n-1].Empty() {
			n--
		}
		f, b := -1, -1
		for x := 0; x < n; x++ {
			c := row[x]
			if c.R == grid.Wide {
				continue
			}
			nf, nb := f, -1
			if c.R > ' ' {
				nf = -1
				if c.FG.Ok() {
					nf = mirc[col.To16(c.FG)]
				}
			}
			if c.BG.Ok() {
				nb = mirc[col.To16(c.BG)]
			}
			if nf != f || nb != b {
				switch {
				case nb < 0 && b >= 0 || nf < 0:
					w.WriteString("\x0f")
					if nf >= 0 {
						fmt.Fprintf(w, "\x03%02d", nf)
					}
				case nb >= 0:
					fmt.Fprintf(w, "\x03%02d,%02d", max(nf, 0), nb)
				default:
					fmt.Fprintf(w, "\x03%02d", nf)
				}
				f, b = nf, nb
			}
			w.WriteRune(max(c.R, ' '))
		}
		w.WriteByte('\n')
	}
	return nil
}

func writeDiscord(w *bufio.Writer, s *Shot) error {
	pal := hexes("4f545c dc322f 859900 b58900 268bd2 d33682 2aa198 ffffff")
	near := func(c col.C) int {
		best, at := 1e9, 0
		l := c.Lab()
		for i, p := range pal {
			q := p.Lab()
			if d := (l.L-q.L)*(l.L-q.L)*0.5 + (l.A-q.A)*(l.A-q.A) + (l.B-q.B)*(l.B-q.B); d < best {
				best, at = d, i
			}
		}
		return at
	}
	g := s.last()
	w.WriteString("```ansi\n")
	for y := 0; y < g.H; y++ {
		row := g.Row(y)
		n := len(row)
		for n > 0 && row[n-1].Empty() {
			n--
		}
		cur := ""
		for x := 0; x < n; x++ {
			c := row[x]
			if c.R == grid.Wide {
				continue
			}
			st := "0"
			if c.A&grid.Bold != 0 {
				st += ";1"
			}
			if c.A&grid.Underline != 0 {
				st += ";4"
			}
			if c.FG.Ok() && c.R > ' ' {
				st += ";" + strconv.Itoa(30+near(c.FG))
			} else if c.R <= ' ' && !c.BG.Ok() {
				st = cur
			}
			if st != cur && !(st == "0" && cur == "") {
				w.WriteString("\x1b[" + st + "m")
				cur = st
			}
			w.WriteRune(max(c.R, ' '))
		}
		if cur != "" {
			w.WriteString("\x1b[0m")
		}
		w.WriteByte('\n')
	}
	_, err := w.WriteString("```\n")
	return err
}

func writeMD(w *bufio.Writer, s *Shot) error {
	t := plain(s, s.last())
	fence := "```"
	for strings.Contains(t, fence) {
		fence += "`"
	}
	_, err := fmt.Fprintf(w, "%stext\n%s%s\n", fence, t, fence)
	return err
}

func writeJSON(w *bufio.Writer, s *Shot) error {
	type cell struct {
		C  string `json:"c"`
		FG string `json:"fg,omitempty"`
		BG string `json:"bg,omitempty"`
	}
	type frame struct {
		Secs float64  `json:"secs,omitempty"`
		Text []string `json:"text"`
		Rows [][]cell `json:"rows"`
	}
	doc := struct {
		Title  string  `json:"title,omitempty"`
		W      int     `json:"width"`
		H      int     `json:"height"`
		Frames []frame `json:"frames"`
	}{Title: s.Title, W: s.last().W, H: s.last().H}
	for i, g := range s.Frames {
		f := frame{Text: strings.Split(strings.TrimSuffix(plain(s, g), "\n"), "\n")}
		if len(s.Frames) > 1 {
			f.Secs = s.Delay[i]
		}
		for y := 0; y < g.H; y++ {
			row := []cell{}
			for _, c := range g.Row(y) {
				if c.R == grid.Wide {
					continue
				}
				k := cell{C: string(max(c.R, ' '))}
				if c.FG.Ok() && c.R > ' ' {
					k.FG = c.FG.String()
				}
				if c.BG.Ok() {
					k.BG = c.BG.String()
				}
				row = append(row, k)
			}
			f.Rows = append(f.Rows, row)
		}
		doc.Frames = append(doc.Frames, f)
	}
	return json.NewEncoder(w).Encode(doc)
}

// ---- source code ------------------------------------------------------------------------

type lang struct {
	name, about      string
	head, tail       string
	left, right, end string // around every line; end closes the last one instead of right
	esc              string // how ESC is written
	uni              func(r rune) string
}

func utf16esc(r rune) string {
	if r > 0xffff {
		r -= 0x10000
		return fmt.Sprintf(`\u%04x\u%04x`, 0xd800+r>>10, 0xdc00+r&0x3ff)
	}
	return fmt.Sprintf(`\u%04x`, r)
}

func bytesesc(r rune) (s string) {
	for _, b := range []byte(string(r)) {
		s += fmt.Sprintf(`\%03o`, b)
	}
	return s
}

func same(r rune) string { return string(r) }

var langs = []lang{
	{"go", "Go", "package main\n\nconst banner = \"\" +\n", "", "\t\"", "\\n\" +\n", "\\n\"\n", `\x1b`, same},
	{"c", "C and C++", "static const char banner[] =\n", "", "    \"", "\\n\"\n", "\\n\";\n", `\033`, bytesesc},
	{"java", "Java", "class Banner {\n    static final String TEXT = \"\"\n", "}\n", "        + \"", "\\n\"\n", "\\n\";\n", `\u001b`, utf16esc},
	{"js", "JavaScript and TypeScript", "export const banner =\n", "", "  \"", "\\n\" +\n", "\\n\";\n", `\x1b`, same},
	{"py", "Python", "BANNER = (\n", ")\n", "    \"", "\\n\"\n", "\\n\"\n", `\x1b`, same},
	{"rs", "Rust", "pub const BANNER: &str = concat!(\n", ");\n", "    \"", "\\n\",\n", "\\n\",\n", `\x1b`, same},
	{"cs", "C#", "static class Banner {\n    public const string Text = \"\"\n", "}\n", "        + \"", "\\n\"\n", "\\n\";\n", `\u001b`, utf16esc},
	{"rb", "Ruby", "BANNER = [\n", "].join\n", "  \"", "\\n\",\n", "\\n\",\n", `\e`, same},
}

func (l *lang) write(w *bufio.Writer, s *Shot) error {
	e := s.enc()
	lines := strings.Split(strings.TrimSuffix(string(e.Append(nil, s.last())), "\n"), "\n")
	w.WriteString(l.head)
	for i, t := range lines {
		w.WriteString(l.left)
		for _, r := range t {
			switch {
			case r == 0x1b:
				w.WriteString(l.esc)
			case r == '"' || r == '\\':
				w.WriteString(`\` + string(r))
			case r == '#' && l.name == "rb":
				w.WriteString(`\#`)
			case r == '?' && l.name == "c":
				w.WriteString(`\?`) // no trigraphs by accident
			case r > 126:
				w.WriteString(l.uni(r))
			default:
				w.WriteRune(r)
			}
		}
		if i == len(lines)-1 {
			w.WriteString(l.end)
		} else {
			w.WriteString(l.right)
		}
	}
	_, err := w.WriteString(l.tail)
	return err
}
