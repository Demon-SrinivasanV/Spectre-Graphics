package font

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/Demon-SrinivasanV/Spectre-Graphics/v2/internal/grid"
)

// unwoff checks the bookkeeping of a WOFF file and returns its tables.
func unwoff(t *testing.T, b []byte) (ts []table) {
	t.Helper()
	u32 := func(b []byte) int { return int(binary.BigEndian.Uint32(b)) }
	if len(b) < 44 || string(b[:4]) != "wOFF" || u32(b[8:]) != len(b) || len(b)%4 != 0 {
		t.Fatalf("not a WOFF file: %q", b[:min(44, len(b))])
	}
	n := int(binary.BigEndian.Uint16(b[12:]))
	end, last := 44+20*n, ""
	for i := 0; i < n; i++ {
		e := b[44+20*i:]
		tag, at, size, full := string(e[:4]), u32(e[4:]), u32(e[8:]), u32(e[12:])
		if tag <= last || at != end || size > full {
			t.Fatalf("table %s starts at %d with %d of %d bytes, %s ended at %d", tag, at, size, full, last, end)
		}
		d := b[at : at+size]
		if size < full {
			r, err := zlib.NewReader(bytes.NewReader(d))
			if err != nil {
				t.Fatal(tag, err)
			}
			if d, err = io.ReadAll(r); err != nil {
				t.Fatal(tag, err)
			}
		}
		sum := append([]byte(nil), d...)
		if tag == "head" { // counted without the checksum of the whole
			copy(sum[8:], []byte{0, 0, 0, 0})
		}
		if len(d) != full || int(checksum(sum)) != u32(e[16:]) {
			t.Errorf("%s: %d bytes of %d, or a wrong checksum", tag, len(d), full)
		}
		ts = append(ts, table{tag, d})
		end, last = at+(size+3)&^3, tag
	}
	if end != len(b) {
		t.Errorf("%d bytes left over", len(b)-end)
	}
	return ts
}

// The letters that pictures carry have to be those of the whole font.
func TestMonoFont(t *testing.T) {
	text := []rune("AZaz09 @#%&\\|/_~éßÄЖπΩ…–─│┌╬╭█░▀⣿♥★←✓日本ｱ👻")
	b, err := MonoFont(text)
	if err != nil {
		t.Fatal(err)
	}
	f, err := parseTTF(sfnt(unwoff(t, b)), 0)
	if err != nil {
		t.Fatal(err)
	}
	m := monospace()
	cell := m.advance(m.gid('0'))
	fromBits := 0
	for _, r := range text {
		g, was := f.gid(r), m.gid(r)
		switch {
		case g == 0:
			t.Errorf("%q is missing", r)
		case was != 0:
			if !reflect.DeepEqual(f.outline(g, 0), m.outline(was, 0)) || f.advance(g) != m.advance(was) {
				t.Errorf("%q has changed", r)
			}
		default:
			fromBits++
			if len(f.outline(g, 0)) == 0 || f.advance(g) != cell*grid.RuneWidth(r) {
				t.Errorf("%q has %d outlines and is %d wide", r, len(f.outline(g, 0)), f.advance(g))
			}
		}
	}
	if fromBits < 3 || f.gid('Q') != 0 || len(b) > 12000 {
		t.Errorf("%d characters from the bitmap fonts, Q is glyph %d, %d bytes", fromBits, f.gid('Q'), len(b))
	}
	if n := sfntString(f.tab["name"], 0); !strings.Contains(n, "Bitstream") || strings.Count(n, "Cut from") != 1 {
		t.Errorf("the note about the makers says %q", n)
	}
}
