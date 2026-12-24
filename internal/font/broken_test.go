package font

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// samples are small files of every format that can be loaded from disk.
func samples(t *testing.T) map[string][]byte {
	o := map[string][]byte{}
	p, err := Archive()
	if err != nil {
		t.Fatal(err)
	}
	outlines, cffs := 0, 0
	for i := range p.Entries {
		e := &p.Entries[i]
		if e.NS != 'f' {
			continue
		}
		switch k := Kind(e.Kind); {
		case e.ID == "small" || e.ID == "slant" || e.ID == "smblock":
		case k == Outline && e.Len < 120000 && (outlines < 3 || cffs < 1):
		default:
			continue
		}
		b, err := p.Read(e)
		if err != nil {
			t.Fatal(err)
		}
		b = append([]byte(nil), b...)
		switch {
		case Kind(e.Kind) != Outline:
			o[e.ID+".flf"] = b
		case string(b[:4]) == "OTTO":
			cffs++
			o[e.ID+".otf"] = b
		default:
			outlines++
			o[e.ID+".ttf"] = b
		}
	}
	var hex, bdf, jhf, svg strings.Builder
	bdf.WriteString("STARTFONT 2.1\nFONTBOUNDINGBOX 8 16 0 -2\nSTARTPROPERTIES 3\nFAMILY_NAME \"Test\"\nFONT_ASCENT 14\nFONT_DESCENT 2\nENDPROPERTIES\nCHARS 95\n")
	svg.WriteString(`<svg><defs><font horiz-adv-x="500"><font-face font-family="Test" units-per-em="1000"/>`)
	psf := []byte{0x72, 0xb5, 0x4a, 0x86, 0, 0, 0, 0, 32, 0, 0, 0, 1, 0, 0, 0, 128, 0, 0, 0, 16, 0, 0, 0, 16, 0, 0, 0, 8, 0, 0, 0}
	var names []byte
	for r := rune(0); r < 128; r++ {
		b, _ := Bits(max(r, 32))
		row := ""
		for _, v := range b {
			psf = append(psf, byte(v>>8))
			row += fmt.Sprintf("%02X", v>>8)
		}
		names = append(names, byte(r), 0xff)
		if r < 32 {
			continue
		}
		fmt.Fprintf(&hex, "%04X:%s\n", r, row)
		fmt.Fprintf(&bdf, "STARTCHAR c%d\nENCODING %d\nDWIDTH 8 0\nBBX 8 16 0 -2\nBITMAP\n", r, r)
		for i := 0; i < len(row); i += 2 {
			bdf.WriteString(row[i:i+2] + "\n")
		}
		bdf.WriteString("ENDCHAR\n")
		jhf.WriteString("12345  6H\\JZR[ RL[T[\n")
		fmt.Fprintf(&svg, `<glyph unicode="&#%d;" horiz-adv-x="400" d="M 10 0 L 10 700 L 300 700 M 10 300 L 200 300"/>`, r)
	}
	bdf.WriteString("ENDFONT\n")
	svg.WriteString("</font></defs></svg>")
	o["x.hex"], o["x.bdf"], o["x.jhf"] = []byte(hex.String()), []byte(bdf.String()), []byte(jhf.String())
	o["x.svg"], o["x.psf"] = []byte(svg.String()), append(psf, names...)
	for typ := byte(0); typ < 3; typ++ {
		b := append([]byte(tdfMagic), 0x55, 0xaa, 0, 0xff, 4)
		b = append(append(b, "Test"...), make([]byte, 12)...)
		glyph := []byte("\x03\x02ABC\rD E\x00")
		if typ == tdfColor {
			glyph = []byte("\x03\x02A\x1eB\x1fC\x4c\rD\x0eE\x0c\x00")
		}
		b = append(b, typ, 1)
		b = binary.LittleEndian.AppendUint16(b, uint16(len(glyph)*2))
		for i := 0; i < 94; i++ {
			b = binary.LittleEndian.AppendUint16(b, uint16(i%2*len(glyph)))
		}
		o[fmt.Sprintf("x%d.tdf", typ)] = append(append(b, glyph...), glyph...)
	}
	return o
}

// Broken files must give errors or odd letters, never panics, endless loops or
// letters as large as a house.
func TestBroken(t *testing.T) {
	var began atomic.Int64
	var doing atomic.Value
	stop := make(chan bool)
	defer close(stop)
	go func() {
		for {
			select {
			case <-stop:
				return
			case <-time.After(200 * time.Millisecond):
			}
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			if d := time.Now().UnixNano() - began.Load(); began.Load() != 0 && d > 5e9 || m.HeapAlloc > 1<<30 {
				b := make([]byte, 1<<16)
				fmt.Fprintf(os.Stderr, "stopped: %v took %.1f s, %d MB\n%s\n", doing.Load(), float64(d)/1e9, m.HeapAlloc>>20, b[:runtime.Stack(b, true)])
				os.Exit(3)
			}
		}
	}()
	rounds, _ := strconv.Atoi(os.Getenv("SPECTRE_ROUNDS")) // more, for a longer search
	for name, b := range samples(t) {
		fails := 0
		try := func(what string, b []byte) (n int) {
			if fails > 2 {
				return 0
			}
			doing.Store(name + " " + what)
			began.Store(time.Now().UnixNano())
			defer func() {
				if e := recover(); e != nil {
					fails++
					at := make([]byte, 4000)
					at = at[:runtime.Stack(at, false)]
					if i := bytes.Index(at, []byte("panic(")); i > 0 {
						at = at[i:]
					}
					t.Errorf("%s, %s: panic %v\n%s", name, what, e, at)
				}
			}()
			fs, err := Parse(b, name)
			if err != nil {
				return 0
			}
			for _, f := range fs[:min(len(fs), 3)] {
				o := Defaults()
				for _, k := range []Opts{{Scale: 1, Smush: -1, Weight: 1}, {Scale: 1.7, Smush: -1, Weight: 1.5, Slant: 0.4}, {Scale: 1, Rows: 5, Smush: 0, Weight: 1, Gap: 2, Mode: o.Mode}} {
					k := k
					g := f.Line(Number([]rune("Ag ~é")), &k)
					if g.W > 1<<16 || g.H > 1<<12 {
						fails++
						t.Errorf("%s, %s: draws %d×%d", name, what, g.W, g.H)
					}
				}
				Analyse(f)
				Notes(f)
			}
			return len(fs)
		}
		if try("whole", b) == 0 {
			t.Errorf("%s: could not be read", name)
		}
		for i := 0; i < 40; i++ {
			try(fmt.Sprintf("first %d bytes", len(b)*i/40), b[:len(b)*i/40])
		}
		for n := 0; n < 48; n++ {
			try(fmt.Sprintf("first %d bytes", n), b[:n])
		}
		seed := uint32(7)
		next := func(n int) int {
			seed = seed*1664525 + 1013904223
			return int(seed>>8) % n
		}
		for k := 0; k < max(rounds, 60); k++ {
			c := append([]byte(nil), b...)
			for j := 0; j <= k%6; j++ {
				at := next(len(c))
				if k%2 == 0 { // the header matters most
					at = next(min(len(c), 600))
				}
				c[at] = []byte{0, 0xff, 0x7f, 0x80, '-', '9', ' ', '\n', byte(next(256)), byte(next(256))}[next(10)]
			}
			try(fmt.Sprintf("damage %d", k), c)
		}
	}
	began.Store(0)
}

func TestBrokenHeaders(t *testing.T) {
	for _, s := range []string{
		"flf2", "flf2\n", "flf2a", "flf2a\n", "flf2a$", "flf2a$ 2 1 5 0 -9\n", "flf2a$ 2 1 5 0 99999999999\n", "flf2a$ 500 1 5 0 0\n@\n@@\n", "tlf2a\xff 1 1 1 1 1\n",
		"flf2a$ 1 1 5 0 0\n", "PK\x03\x04", "STARTFONT 2.1\nSTARTCHAR a\nENCODING 65\nBBX -9 -9 0 0\nBITMAP\nFF\nENDCHAR\n",
		"STARTFONT 2.1\nFONT_ASCENT 999999999\nSTARTCHAR a\nENCODING 65\nBBX 8 1 99999999 -99999999\nBITMAP\nFF\nENDCHAR\n",
		"STARTFONT 2.1\nSTARTCHAR a\nENCODING 65\nDWIDTH 999999999 0\nBBX 999999999 1 0 0\nBITMAP\nFF\nENDCHAR\n",
	} {
		fs, err := Parse([]byte(s), "x")
		if err != nil {
			continue
		}
		for _, f := range fs {
			o := Defaults()
			if g := f.Line(Number([]rune("A b")), &o.Opts); g.W > 1<<16 || g.H > 1<<12 {
				t.Errorf("%q draws %d×%d", s, g.W, g.H)
			}
		}
	}
}
