package pix

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	_ "image/jpeg" // registers the format
	_ "image/png"
	"io"
	"os"

	"github.com/Demon-SrinivasanV/Console-Graphics/v2/internal/col"
)

// Film is a still picture (one frame) or an animation.
type Film struct {
	Frames []*Picture
	Delay  []float64 // seconds each frame stays up
	Loop   int       // times to repeat; 0 = for ever
}

// MaxPixels guards against files that claim absurd sizes.
const MaxPixels = 1 << 27

// tooMany counts with 64 bits, because small machines have a small int.
func tooMany(w, h int) bool { return int64(w)*int64(h) > MaxPixels }

// Load reads a picture file; "-" is standard input.
func Load(path string) (*Film, error) {
	var b []byte
	var err error
	if path == "-" {
		b, err = io.ReadAll(io.LimitReader(os.Stdin, 1<<29))
	} else {
		b, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, err
	}
	f, err := Decode(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return f, nil
}

// Decode reads PNG, JPEG, GIF, BMP, PNM (PBM, PGM, PPM), QOI, TGA, ICO and
// farbfeld pictures.
func Decode(b []byte) (*Film, error) {
	still := func(im image.Image, err error) (*Film, error) {
		if err != nil {
			return nil, err
		}
		return &Film{Frames: []*Picture{FromImage(im)}, Delay: []float64{0}}, nil
	}
	switch {
	case bytes.HasPrefix(b, []byte("GIF8")):
		return decodeGIF(b)
	case bytes.HasPrefix(b, []byte("BM")):
		return still(decodeBMP(b))
	case len(b) > 2 && b[0] == 'P' && b[1] >= '1' && b[1] <= '6':
		return still(decodePNM(b))
	case bytes.HasPrefix(b, []byte("qoif")):
		return still(decodeQOI(b))
	case bytes.HasPrefix(b, []byte("farbfeld")):
		return still(decodeFarbfeld(b))
	case bytes.HasPrefix(b, []byte{0, 0, 1, 0}):
		return still(decodeICO(b))
	case len(b) > 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return nil, errors.New("WebP is not supported; convert it to PNG or GIF first")
	}
	c, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		if im, err := decodeTGA(b); err == nil {
			return still(im, nil)
		}
		return nil, errors.New("not a picture format this program knows (PNG, JPEG, GIF, BMP, PNM, QOI, TGA, ICO, farbfeld)")
	}
	if tooMany(c.Width, c.Height) {
		return nil, fmt.Errorf("%d×%d pixels is too large", c.Width, c.Height)
	}
	im, _, err := image.Decode(bytes.NewReader(b))
	return still(im, err)
}

func decodeGIF(b []byte) (*Film, error) {
	c, err := gif.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if tooMany(c.Width, c.Height) {
		return nil, fmt.Errorf("%d×%d pixels is too large", c.Width, c.Height)
	}
	g, err := gif.DecodeAll(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if int64(g.Config.Width)*int64(g.Config.Height)*int64(len(g.Image)) > MaxPixels*2 {
		return nil, errors.New("the animation is too large")
	}
	f := &Film{Loop: max(0, g.LoopCount)}
	if g.LoopCount < 0 {
		f.Loop = 1
	}
	r := image.Rect(0, 0, g.Config.Width, g.Config.Height)
	canvas := image.NewNRGBA(r)
	for i, im := range g.Image {
		var keep *image.NRGBA
		if g.Disposal[i] == gif.DisposalPrevious {
			keep = image.NewNRGBA(r)
			copy(keep.Pix, canvas.Pix)
		}
		draw.Draw(canvas, im.Bounds(), im, im.Bounds().Min, draw.Over)
		f.Frames = append(f.Frames, FromImage(canvas))
		d := float64(g.Delay[i]) / 100
		if d < 0.02 { // what browsers do with "as fast as possible"
			d = 0.1
		}
		f.Delay = append(f.Delay, d)
		switch g.Disposal[i] {
		case gif.DisposalBackground:
			draw.Draw(canvas, im.Bounds(), image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			canvas = keep
		}
	}
	if len(f.Frames) == 0 {
		return nil, errors.New("no frames")
	}
	return f, nil
}

func sized(w, h int) (*image.NRGBA, error) {
	if w <= 0 || h <= 0 || w > 1<<16 || h > 1<<16 || tooMany(w, h) {
		return nil, fmt.Errorf("bad size %d×%d", w, h)
	}
	return image.NewNRGBA(image.Rect(0, 0, w, h)), nil
}

var errShort = errors.New("the file is cut short")

func decodeBMP(b []byte) (image.Image, error) {
	if len(b) < 54 {
		return nil, errShort
	}
	return decodeDIB(b[14:], int(binary.LittleEndian.Uint32(b[10:]))-14, false)
}

// decodeDIB reads the body of a BMP or ICO image. Icons store the picture at
// double height, with a transparency mask below it.
func decodeDIB(b []byte, off int, icon bool) (image.Image, error) {
	if len(b) < 40 {
		return nil, errShort
	}
	le := binary.LittleEndian
	hdr := int(le.Uint32(b))
	w, h := int(int32(le.Uint32(b[4:]))), int(int32(le.Uint32(b[8:])))
	bpp, comp := int(le.Uint16(b[14:])), le.Uint32(b[16:])
	switch bpp {
	case 1, 4, 8, 16, 24, 32:
	default:
		return nil, fmt.Errorf("%d bits per pixel is not supported", bpp)
	}
	down := h < 0
	if down {
		h = -h
	}
	if icon {
		h /= 2
	}
	im, err := sized(w, h)
	if err != nil {
		return nil, err
	}
	if comp != 0 && comp != 3 || hdr < 40 || hdr > len(b) {
		return nil, errors.New("compressed BMP files are not supported")
	}
	var pal []color.NRGBA
	if bpp <= 8 {
		n := int(le.Uint32(b[32:]))
		if n == 0 || n > 256 {
			n = 1 << bpp
		}
		if hdr+n*4 > len(b) {
			return nil, errShort
		}
		for i := 0; i < n; i++ {
			p := b[hdr+i*4:]
			pal = append(pal, color.NRGBA{p[2], p[1], p[0], 255})
		}
		if off < 0 {
			off = hdr + n*4
		}
	} else if off < 0 {
		off = hdr
	}
	mask := [4]uint32{0xff0000, 0xff00, 0xff, 0}
	if bpp == 16 {
		mask = [4]uint32{0x7c00, 0x3e0, 0x1f, 0}
	}
	if comp == 3 && len(b) >= 52 {
		mask = [4]uint32{le.Uint32(b[40:]), le.Uint32(b[44:]), le.Uint32(b[48:]), 0}
		if hdr >= 56 {
			mask[3] = le.Uint32(b[52:])
		}
	}
	part := func(v, m uint32) uint8 {
		if m == 0 {
			return 0
		}
		s := 0
		for m>>s&1 == 0 {
			s++
		}
		return uint8((v & m >> s) * 255 / (m >> s))
	}
	stride := (w*bpp + 31) / 32 * 4
	if off < 0 || stride*h > len(b)-off {
		return nil, errShort
	}
	alpha := false
	for y := 0; y < h; y++ {
		row := b[off+stride*(h-1-y):]
		if down {
			row = b[off+stride*y:]
		}
		for x := 0; x < w; x++ {
			var c color.NRGBA
			switch bpp {
			case 1, 4, 8:
				i := int(row[x*bpp/8]) >> (8 - bpp - x*bpp%8) & (1<<bpp - 1)
				if i < len(pal) {
					c = pal[i]
				}
			case 16:
				v := uint32(le.Uint16(row[x*2:]))
				c = color.NRGBA{part(v, mask[0]), part(v, mask[1]), part(v, mask[2]), 255}
			case 24:
				c = color.NRGBA{row[x*3+2], row[x*3+1], row[x*3], 255}
			case 32:
				v := le.Uint32(row[x*4:])
				c = color.NRGBA{part(v, mask[0]), part(v, mask[1]), part(v, mask[2]), 255}
				if a := row[x*4+3]; icon || mask[3] != 0 {
					c.A = a
					alpha = alpha || a != 0
				}
			}
			im.SetNRGBA(x, y, c)
		}
	}
	if icon && !alpha { // transparency comes from the one-bit mask
		ms := (w + 31) / 32 * 4
		m := off + stride*h
		for y := 0; y < h && m+ms*h <= len(b); y++ {
			for x := 0; x < w; x++ {
				a := uint8(255)
				if b[m+ms*(h-1-y)+x/8]>>(7-x%8)&1 == 1 {
					a = 0
				}
				im.Pix[y*im.Stride+x*4+3] = a
			}
		}
	}
	return im, nil
}

func decodeICO(b []byte) (image.Image, error) {
	if len(b) < 6 {
		return nil, errShort
	}
	le := binary.LittleEndian
	best, at, size := -1, 0, 0
	for i := 0; i < int(le.Uint16(b[4:])) && 22+i*16 <= len(b); i++ {
		e := b[6+i*16:]
		w := int(e[0])
		if w == 0 {
			w = 256
		}
		if k := w*100 + int(le.Uint16(e[6:])); k > best {
			best, size, at = k, int(le.Uint32(e[8:])), int(le.Uint32(e[12:]))
		}
	}
	if best < 0 || at < 0 || size <= 0 || at+size > len(b) || at+size < at {
		return nil, errShort
	}
	d := b[at : at+size]
	if bytes.HasPrefix(d, []byte("\x89PNG")) {
		c, _, err := image.DecodeConfig(bytes.NewReader(d))
		if err != nil || tooMany(c.Width, c.Height) {
			return nil, errShort
		}
		im, _, err := image.Decode(bytes.NewReader(d))
		return im, err
	}
	return decodeDIB(d, -1, true)
}

func decodePNM(b []byte) (image.Image, error) {
	r := bufio.NewReader(bytes.NewReader(b))
	kind, _ := r.ReadByte()
	kind, _ = r.ReadByte()
	digits := false     // plain bitmaps may run their digits together
	num := func() int { // next number, skipping blanks and comments
		n, ok := 0, false
		for {
			c, err := r.ReadByte()
			if err != nil {
				if ok {
					return n
				}
				return -1
			}
			switch {
			case c == '#':
				r.ReadString('\n')
			case c >= '0' && c <= '9':
				if n < 1<<24 {
					n = n*10 + int(c-'0')
				}
				ok = true
				if digits {
					return n
				}
			case ok:
				return n
			}
		}
	}
	w, h, m := num(), num(), 1
	if kind != '1' && kind != '4' {
		m = num()
	}
	digits = kind == '1'
	im, err := sized(w, h)
	if err != nil {
		return nil, err
	}
	if m <= 0 || m > 65535 {
		return nil, errors.New("bad brightness range")
	}
	val := func() (uint8, error) {
		v := 0
		switch {
		case kind <= '3':
			if v = num(); v < 0 {
				return 0, errShort
			}
		default:
			c, err := r.ReadByte()
			if err != nil {
				return 0, errShort
			}
			if v = int(c); m > 255 {
				c, _ = r.ReadByte()
				v = v<<8 | int(c)
			}
		}
		return uint8(min(v, m) * 255 / m), nil
	}
	for y := 0; y < h; y++ {
		var bits byte
		for x := 0; x < w; x++ {
			var c [3]uint8
			switch kind {
			case '4':
				if x%8 == 0 {
					if bits, err = r.ReadByte(); err != nil {
						return nil, errShort
					}
				}
				if bits>>(7-x%8)&1 == 0 {
					c = [3]uint8{255, 255, 255}
				}
			case '1', '2', '5':
				v, err := val()
				if err != nil {
					return nil, err
				}
				if kind == '1' {
					v = 255 - v
				}
				c = [3]uint8{v, v, v}
			default:
				for i := range c {
					if c[i], err = val(); err != nil {
						return nil, err
					}
				}
			}
			im.SetNRGBA(x, y, color.NRGBA{c[0], c[1], c[2], 255})
		}
	}
	return im, nil
}

func decodeQOI(b []byte) (image.Image, error) {
	if len(b) < 14 {
		return nil, errShort
	}
	im, err := sized(int(binary.BigEndian.Uint32(b[4:])), int(binary.BigEndian.Uint32(b[8:])))
	if err != nil {
		return nil, err
	}
	p := b[14:]
	var seen [64][4]uint8
	c := [4]uint8{0, 0, 0, 255}
	run := 0
	next := func() uint8 {
		if len(p) == 0 {
			return 0
		}
		v := p[0]
		p = p[1:]
		return v
	}
	for i := 0; i < len(im.Pix); i += 4 {
		if run > 0 {
			run--
		} else {
			if len(p) == 0 {
				return nil, errShort
			}
			switch t := next(); {
			case t == 0xfe:
				c[0], c[1], c[2] = next(), next(), next()
			case t == 0xff:
				c[0], c[1], c[2], c[3] = next(), next(), next(), next()
			case t>>6 == 0:
				c = seen[t]
			case t>>6 == 1:
				c[0] += t>>4&3 - 2
				c[1] += t>>2&3 - 2
				c[2] += t&3 - 2
			case t>>6 == 2:
				u, g := next(), t&63-32
				c[0] += g - 8 + u>>4
				c[1] += g
				c[2] += g - 8 + u&15
			default:
				run = int(t & 63)
			}
			seen[(int(c[0])*3+int(c[1])*5+int(c[2])*7+int(c[3])*11)%64] = c
		}
		copy(im.Pix[i:], c[:])
	}
	return im, nil
}

func decodeFarbfeld(b []byte) (image.Image, error) {
	if len(b) < 16 {
		return nil, errShort
	}
	im, err := sized(int(binary.BigEndian.Uint32(b[8:])), int(binary.BigEndian.Uint32(b[12:])))
	if err != nil {
		return nil, err
	}
	if len(b) < 16+len(im.Pix)*2 {
		return nil, errShort
	}
	for i := range im.Pix {
		im.Pix[i] = b[16+i*2]
	}
	return im, nil
}

func decodeTGA(b []byte) (image.Image, error) {
	if len(b) < 18 || b[1] > 1 {
		return nil, errShort
	}
	le := binary.LittleEndian
	kind, bpp := b[2], int(b[16])
	w, h := int(le.Uint16(b[12:])), int(le.Uint16(b[14:]))
	base := kind & 7
	if kind&^8 > 3 || base == 0 || bpp != 8 && bpp != 24 && bpp != 32 {
		return nil, errors.New("not a TGA file")
	}
	p := 18 + int(b[0])
	var pal [][4]uint8
	if b[1] == 1 {
		n, bits := int(le.Uint16(b[5:])), int(b[7])
		if bits != 24 && bits != 32 || p+n*bits/8 > len(b) {
			return nil, errShort
		}
		for i := 0; i < n; i++ {
			q := b[p+i*bits/8:]
			pal = append(pal, [4]uint8{q[2], q[1], q[0], 255})
		}
		p += n * bits / 8
	}
	im, err := sized(w, h)
	if err != nil {
		return nil, err
	}
	px := func() (c [4]uint8, ok bool) {
		n := bpp / 8
		if p+n > len(b) {
			return c, false
		}
		q := b[p : p+n]
		p += n
		switch {
		case n == 1 && len(pal) > 0:
			if int(q[0]) < len(pal) {
				c = pal[q[0]]
			}
		case n == 1:
			c = [4]uint8{q[0], q[0], q[0], 255}
		case n == 3:
			c = [4]uint8{q[2], q[1], q[0], 255}
		default:
			c = [4]uint8{q[2], q[1], q[0], q[3]}
		}
		return c, true
	}
	var c [4]uint8
	run, raw := 0, 0
	for i := 0; i < w*h; i++ {
		ok := true
		switch {
		case kind&8 == 0:
			c, ok = px()
		case run > 0:
			run--
		case raw > 0:
			raw--
			c, ok = px()
		default:
			if p >= len(b) {
				return nil, errShort
			}
			n := int(b[p])
			p++
			c, ok = px()
			if n&128 != 0 {
				run = n & 127
			} else {
				raw = n
			}
		}
		if !ok {
			return nil, errShort
		}
		y := h - 1 - i/w
		if b[17]&32 != 0 {
			y = i / w
		}
		copy(im.Pix[y*im.Stride+i%w*4:], c[:])
	}
	return im, nil
}

// Image converts the picture back; see-through pixels stay see-through.
func (p *Picture) Image() *image.NRGBA {
	im := image.NewNRGBA(image.Rect(0, 0, p.W, p.H))
	for i, c := range p.P {
		if c.Ok() {
			r, g, b := c.RGB()
			im.Pix[i*4], im.Pix[i*4+1], im.Pix[i*4+2], im.Pix[i*4+3] = r, g, b, 255
		}
	}
	return im
}

// Over fills the see-through parts with a colour.
func (p *Picture) Over(c col.C) *Picture {
	q := &Picture{p.W, p.H, append([]col.C(nil), p.P...)}
	for i, v := range q.P {
		if !v.Ok() {
			q.P[i] = c
		}
	}
	return q
}
