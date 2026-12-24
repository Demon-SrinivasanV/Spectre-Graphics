package pix

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"image/gif"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/col"
	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

func sample(shift int) *grid.Grid {
	g := grid.New(24, 4)
	g.Put(0, 0, "Say \"hi\" \\ #{x} ??/ $5 `q`", col.Hex(0xff8a3a))
	for x := 0; x < 24; x++ {
		g.Set(x, 1, []rune("█▓▒░▀▄▌▐")[(x+shift)%8], col.HSL(float64(x)/24, 0.8, 0.6))
	}
	g.Put(2, 2, "日本 é", col.Hex(0x3affaa), grid.Bold)
	g.SetBG(20, 2, col.Hex(0x223366))
	g.Put(0, 3, "<b>&amp;</script>", 0)
	return g
}

func shot(n int) *Shot {
	s := &Shot{Look: Look{Scale: 1, Pad: 4, FG: col.Hex(0xc8ccd8), BG: col.Hex(0x101018)}, Depth: col.True, Title: `A "test" <1>`, By: "me"}
	for i := 0; i < n; i++ {
		s.Frames, s.Delay = append(s.Frames, sample(i)), append(s.Delay, 0.05)
	}
	return s
}

func save(t *testing.T, name string, s *Shot) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := FormatFor(name).Write(&b, s); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if d := os.Getenv("SPECTRE_KEEP"); d != "" { // for checking with other programs
		k := "still"
		if len(s.Frames) > 1 {
			k = "moving"
		}
		os.WriteFile(filepath.Join(d, k+"."+name), b.Bytes(), 0o644)
	}
	return b.Bytes()
}

func TestExport(t *testing.T) {
	for _, f := range Formats() {
		for _, n := range []int{1, 5} {
			if len(save(t, f.Name, shot(n))) < 20 {
				t.Errorf("%s: suspiciously short", f.Name)
			}
		}
	}
	want := sample(4).String()

	if got := string(save(t, "txt", shot(5))); got != want {
		t.Errorf("txt:\n%s\nwant\n%s", got, want)
	}
	r, err := OpenPage(save(t, "ansi", shot(5)), "x.ansi", 0)
	if err != nil || r.G.String() != want {
		t.Errorf("ansi does not read back (%v):\n%s\nwant\n%s", err, r.G, want)
	}
	for i, c := range r.G.Row(1) {
		if w := sample(4).Row(1)[i]; c.FG != w.FG {
			t.Errorf("ansi colour %d: %v, want %v", i, c.FG, w.FG)
		}
	}
	r, err = OpenPage(save(t, "ans", shot(1)), "x.ans", 0)
	if err != nil || r.Sauce == nil || r.Sauce.Title != `A "test" <1>` || r.Sauce.Author != "me" || r.Sauce.W != 80 {
		t.Errorf("ans: %+v %v", r.Sauce, err)
	}
	if got, w := strings.Split(r.G.String(), "\n")[1], strings.Split(sample(0).String(), "\n")[1]; got != w {
		t.Errorf("ans row: %s want %s", got, w)
	}

	a, err := gif.DecodeAll(bytes.NewReader(save(t, "gif", shot(5))))
	if err != nil || len(a.Image) != 5 || a.Delay[0] != 5 {
		t.Fatalf("gif: %v", err)
	}
	f, err := Decode(save(t, "gif", shot(5)))
	if err != nil {
		t.Fatal(err)
	}
	im := shot(5).Look.Image(sample(4))
	for i, c := range f.Frames[4].P {
		r, g, b := c.RGB()
		if d := abs(int(r)-int(im.Pix[i*4])) + abs(int(g)-int(im.Pix[i*4+1])) + abs(int(b)-int(im.Pix[i*4+2])); d > 12 {
			t.Fatalf("gif pixel %d is %v, want %v", i, c, im.Pix[i*4:i*4+3])
		}
	}
	p, err := png.Decode(bytes.NewReader(save(t, "png", shot(5)))) // plain readers see the first frame
	if err != nil || p.Bounds() != shot(1).Look.Image(sample(0)).Bounds() {
		t.Fatalf("png: %v", err)
	}
	for _, clear := range []bool{false, true} {
		s := shot(5)
		s.Look.Clear = clear
		b := save(t, "png", s)
		if bytes.Count(b, []byte("fcTL")) != 5 || bytes.Count(b, []byte("fdAT")) < 4 {
			t.Error("png: frames missing")
		}
		save(t, "gif", s)
	}
	d := xml.NewDecoder(bytes.NewReader(save(t, "svg", shot(5))))
	for {
		if _, err := d.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("svg: %v", err)
		}
	}
	if h := string(save(t, "html", shot(5))); strings.Count(h, "</script>") != 1 || strings.Contains(h, "<b>&amp;<") {
		t.Error("html: text escaped badly")
	}
	c, err := NewReel(save(t, "cast", shot(5)), "x.cast", 0)
	if err != nil || len(c.Marks) != 6 {
		t.Fatalf("cast: %v", err)
	}
	for c.Step(1000) {
	}
	if c.G.String() != want {
		t.Errorf("cast ends with\n%s\nwant\n%s", c.G, want)
	}
	var j struct {
		Width  int
		Frames []struct{ Text []string }
	}
	if err := json.Unmarshal(save(t, "json", shot(5)), &j); err != nil || j.Width != 24 || len(j.Frames) != 5 || j.Frames[4].Text[0] != strings.Split(want, "\n")[0] {
		t.Errorf("json: %v %+v", err, j)
	}
}

// Older programs read a file without a mark, or without anything beyond ASCII, in whatever
// encoding the computer is set to.
func TestPlainSource(t *testing.T) {
	ps := string(save(t, "ps1", shot(5)))
	if !strings.HasPrefix(ps, "\ufeff#") {
		t.Errorf("ps1 begins with %.20q", ps)
	}
	if n := strings.Count(ps, "${e}[K"); n != 5*4 {
		t.Errorf("ps1: %d lines wipe what was there before, want %d", n, 5*4)
	}
	for _, want := range []string{"m`\"hi`\"${e}", "m`$5${e}", "m``${e}"} {
		if !strings.Contains(ps, want) {
			t.Errorf("ps1: %q is missing from\n%s", want, ps)
		}
	}
	for _, name := range []string{"cs", "java", "c"} {
		if s := string(save(t, name, shot(1))); strings.IndexFunc(s, func(r rune) bool { return r > 126 }) >= 0 {
			t.Errorf("%s is more than ASCII:\n%s", name, s)
		}
	}
}

func abs(v int) int { return max(v, -v) }

// Broken files must give errors, never panics or endless loops.
func TestBroken(t *testing.T) {
	seeds := map[string][]byte{}
	for _, f := range Formats() {
		seeds["x."+f.Name] = save(t, f.Name, shot(2))
	}
	seeds["x.bmp"] = append([]byte("BM\x00\x00\x00\x00\x00\x00\x00\x00\x36\x00\x00\x00\x28\x00\x00\x00\x02\x00\x00\x00\x02\x00\x00\x00\x01\x00\x18\x00\x00\x00\x00\x00\x10\x00\x00\x00"), make([]byte, 40)...)
	seeds["x.ppm"] = []byte("P6 2 2 255\n0123456789ab")
	seeds["x.pbm"] = []byte("P1\n# note\n3 2\n101\n010\n")
	seeds["x.qoi"] = append([]byte("qoif\x00\x00\x00\x02\x00\x00\x00\x02\x04\x00\xfe\x10\x20\x30\xc2"), 0, 0, 0, 0, 0, 0, 0, 1)
	seeds["x.tga"] = append([]byte("\x00\x00\x0a\x00\x00\x00\x00\x00\x00\x00\x00\x00\x02\x00\x02\x00\x18\x20"), 0x83, 1, 2, 3)
	seeds["x.xb"] = []byte("XBIN\x1a\x04\x00\x02\x00\x10\x04\xc1A\x1f\x41B\x2f\x2e\x81\x4fCD\x01E\x07F\x07")
	seeds["x.tnd"] = []byte("\x18TUNDRA24\x02A\x00\x10\x20\x30BC\x01\x00\x00\x00\x02\x00\x00\x00\x05D")
	seeds["x.pcb"] = []byte("@X1FHello @X4Eworld@CLS@!\r\n")
	seeds["x.adf"] = make([]byte, 4289+320)
	seeds["x.ico"] = append([]byte("\x00\x00\x01\x00\x01\x00\x01\x01\x00\x00\x01\x00\x20\x00\x30\x00\x00\x00\x16\x00\x00\x00\x28\x00\x00\x00\x01\x00\x00\x00\x02\x00\x00\x00\x01\x00\x20\x00"), make([]byte, 40)...)
	for name, b := range seeds {
		try := func(b []byte) {
			defer func() {
				if e := recover(); e != nil {
					t.Fatalf("%s: panic %v on %q", name, e, b[:min(len(b), 120)])
				}
			}()
			Decode(b)
			OpenPage(b, name, 0)
			if r, err := NewReel(b, name, 40); err == nil {
				for i := 0; i < 200 && r.Step(50); i++ {
				}
			}
		}
		try(b)
		step := max(1, len(b)/60)
		for n := 0; n < len(b); n += step {
			try(b[:n])
		}
		seed := uint32(1)
		for k := 0; k < 150; k++ {
			c := append([]byte(nil), b...)
			for j := 0; j < 1+k%5; j++ {
				seed = seed*1664525 + 1013904223
				c[int(seed>>8)%min(len(c), 400)] = byte(seed >> 24)
			}
			try(c)
		}
	}
	for name, size := range map[string][2]int{"x.bmp": {2, 2}, "x.ppm": {2, 2}, "x.pbm": {3, 2}, "x.qoi": {2, 2}, "x.tga": {2, 2}, "x.ico": {1, 1}} {
		f, err := Decode(seeds[name])
		if err != nil || f.Frames[0].W != size[0] || f.Frames[0].H != size[1] {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, want := range map[string]string{"x.xb": "AABB\nCDEF", "x.tnd": "ABC", "x.pcb": "Hello world!"} {
		r, err := OpenPage(seeds[name], name, 0)
		if err != nil || !strings.HasPrefix(r.G.String(), want) {
			t.Errorf("%s: %v %q", name, err, r.G)
		}
	}
}
