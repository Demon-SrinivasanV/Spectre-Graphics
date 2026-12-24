package pix

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"os"
	"strings"
)

// Protocol names the way this terminal shows real pictures: "kitty", "iterm",
// "sixel", or "" when it cannot (or does not say so).
func Protocol() string {
	t, p := strings.ToLower(os.Getenv("TERM")), os.Getenv("TERM_PROGRAM")
	switch {
	case os.Getenv("TMUX") != "" || strings.HasPrefix(t, "screen") || strings.HasPrefix(t, "tmux"):
		return "" // multiplexers swallow the codes
	case os.Getenv("KITTY_WINDOW_ID") != "" || strings.Contains(t, "kitty") || strings.Contains(t, "ghostty") || p == "ghostty":
		return "kitty"
	case p == "iTerm.app" || p == "WezTerm" || p == "mintty" || p == "WarpTerminal" || strings.Contains(t, "wezterm"):
		return "iterm"
	case os.Getenv("KONSOLE_VERSION") != "":
		return "kitty"
	case strings.Contains(t, "foot") || strings.Contains(t, "sixel") || strings.Contains(t, "mlterm") || strings.Contains(t, "contour") || strings.Contains(t, "yaft"):
		return "sixel"
	case os.Getenv("WT_SESSION") != "":
		return "sixel" // Windows Terminal 1.22 and later
	}
	return ""
}

// Direct encodes a picture for terminals that show real pixels, w columns wide.
func Direct(im image.Image, proto string, w, h int) ([]byte, error) {
	var buf bytes.Buffer
	switch proto {
	case "sixel":
		return sixel(im), nil
	case "kitty", "iterm":
		if err := png.Encode(&buf, im); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unknown picture protocol %q (use kitty, iterm or sixel)", proto)
	}
	d := base64.StdEncoding.EncodeToString(buf.Bytes())
	var o bytes.Buffer
	if proto == "iterm" {
		fmt.Fprintf(&o, "\x1b]1337;File=inline=1;size=%d;width=%d;height=%d;preserveAspectRatio=1:%s\a\n", buf.Len(), w, h, d)
		return o.Bytes(), nil
	}
	head := fmt.Sprintf("f=100,a=T,c=%d,r=%d,", w, h)
	for len(d) > 0 {
		n, more := min(4096, len(d)), 0
		if n < len(d) {
			more = 1
		}
		fmt.Fprintf(&o, "\x1b_G%sq=2,m=%d;%s\x1b\\", head, more, d[:n])
		d, head = d[n:], ""
	}
	o.WriteByte('\n')
	return o.Bytes(), nil
}

// sixel encodes a picture in DEC's format: six rows of pixels per character.
func sixel(im image.Image) []byte {
	r := im.Bounds()
	w, h := r.Dx(), r.Dy()
	px := make([]uint32, w*h) // 0 = see-through
	count := map[uint32]int{}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			rr, g, b, a := im.At(r.Min.X+x, r.Min.Y+y).RGBA()
			if a < 0x8000 {
				continue
			}
			c := (rr*0xffff/a)>>8<<16&0xff0000 | (g*0xffff/a)>>8<<8&0xff00 | (b*0xffff/a)>>8&0xff
			c &= 0xfcfcfc // the format has only 0-100 per channel
			px[y*w+x] = c | 1<<24
			count[c]++
		}
	}
	pal := palette(count, 255)
	near := map[uint32]int{}
	index := func(c uint32) int {
		c &= 0xffffff
		if v, ok := near[c]; ok {
			return v
		}
		best, at := 1<<30, 0
		for i, p := range pal {
			dr, dg, db := int(p.R)-int(c>>16), int(p.G)-int(c>>8&255), int(p.B)-int(c&255)
			if d := dr*dr*3 + dg*dg*5 + db*db*2; d < best {
				best, at = d, i
			}
		}
		near[c] = at
		return at
	}
	var o bytes.Buffer
	fmt.Fprintf(&o, "\x1bP0;1;0q\"1;1;%d;%d", w, h)
	for i, p := range pal {
		fmt.Fprintf(&o, "#%d;2;%d;%d;%d", i, int(p.R)*100/255, int(p.G)*100/255, int(p.B)*100/255)
	}
	rows := make([][]byte, len(pal))
	for y := 0; y < h; y += 6 {
		for i := range rows {
			rows[i] = nil
		}
		for k := 0; k < 6 && y+k < h; k++ {
			for x := 0; x < w; x++ {
				if c := px[(y+k)*w+x]; c != 0 {
					i := index(c)
					if rows[i] == nil {
						rows[i] = make([]byte, w)
					}
					rows[i][x] |= 1 << k
				}
			}
		}
		for i, row := range rows {
			if row == nil {
				continue
			}
			fmt.Fprintf(&o, "#%d", i)
			for x := 0; x < w; {
				n := 1
				for x+n < w && row[x+n] == row[x] {
					n++
				}
				c := row[x] + '?'
				if n > 3 {
					fmt.Fprintf(&o, "!%d%c", n, c)
				} else {
					o.Write(bytes.Repeat([]byte{c}, n))
				}
				x += n
			}
			o.WriteByte('$')
		}
		o.WriteByte('-')
	}
	o.WriteString("\x1b\\\n")
	return o.Bytes()
}
