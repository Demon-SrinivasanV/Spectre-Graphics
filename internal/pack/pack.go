// Package pack reads and writes the single archive that carries every bundled
// font and piece of art. Entries are grouped into deflated blocks of a few
// hundred kilobytes: small enough to open instantly, large enough to compress.
package pack

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"sync"
)

const magic = "SPK2"

// Entry describes one item in the archive.
type Entry struct {
	NS           byte // 'f' font, 's' sprite, 'l' logo, 'd' document, 'g' glyph page
	ID, Name     string
	Kind, Height uint8
	Flags        uint32
	Meta         string
	Block        int
	Off, Len     int
}

type block struct{ off, comp, raw int }

// Pack is an open archive.
type Pack struct {
	data    string
	blocks  []block
	Entries []Entry
	mu      sync.Mutex
	cache   map[int][]byte
	order   []int
}

type rd struct {
	b   []byte
	err bool
}

func (r *rd) u() int {
	v, n := binary.Uvarint(r.b)
	if n <= 0 || v > 1<<32-1 {
		r.err, r.b = true, nil
		return 0
	}
	r.b = r.b[n:]
	return int(v)
}

func (r *rd) s() string {
	n := r.u()
	if n < 0 || n > len(r.b) {
		r.err = true
		return ""
	}
	v := string(r.b[:n])
	r.b = r.b[n:]
	return v
}

// Open parses the index; nothing else is unpacked until it is asked for.
func Open(data string) (*Pack, error) {
	if len(data) < 8 || data[:4] != magic {
		return nil, errors.New("not a Spectre archive")
	}
	n := int(binary.LittleEndian.Uint32([]byte(data[4:8])))
	if n < 0 || n > len(data)-8 {
		return nil, errors.New("archive is cut short")
	}
	idx, err := io.ReadAll(flate.NewReader(strings.NewReader(data[8 : 8+n])))
	if err != nil {
		return nil, err
	}
	p := &Pack{data: data, cache: map[int][]byte{}}
	r := &rd{b: idx}
	off := 8 + n
	for i := r.u(); i > 0 && !r.err; i-- {
		c, w := r.u(), r.u()
		if c < 0 || c > len(data)-off || w < 0 || w > 1<<28 {
			r.err = true
			break
		}
		p.blocks = append(p.blocks, block{off, c, w})
		off += c
	}
	count := r.u()
	if count < 0 || count > len(r.b) { // every entry takes some bytes
		return nil, errors.New("archive index is damaged")
	}
	p.Entries = make([]Entry, 0, count)
	blk, pos := 0, 0
	for ; count > 0 && !r.err; count-- {
		var e Entry
		e.NS = byte(r.u())
		e.ID, e.Name = r.s(), r.s()
		if e.Name == "" {
			e.Name = e.ID
		}
		e.Kind, e.Height, e.Flags = uint8(r.u()), uint8(r.u()), uint32(r.u())
		e.Meta = r.s()
		if d := r.u(); d > 0 {
			blk += d
			pos = 0
		}
		e.Block, e.Off, e.Len = blk, pos, r.u()
		pos += e.Len
		p.Entries = append(p.Entries, e)
	}
	if r.err {
		return nil, errors.New("archive index is damaged")
	}
	return p, nil
}

// Read unpacks one entry. The slice must not be modified.
func (p *Pack) Read(e *Entry) ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	b, ok := p.cache[e.Block]
	if !ok {
		if e.Block >= len(p.blocks) {
			return nil, errors.New("archive entry points nowhere")
		}
		k := p.blocks[e.Block]
		b = make([]byte, k.raw)
		if _, err := io.ReadFull(flate.NewReader(strings.NewReader(p.data[k.off:k.off+k.comp])), b); err != nil {
			return nil, err
		}
		if len(p.order) >= 24 { // enough for browsing without hoarding memory
			delete(p.cache, p.order[0])
			p.order = p.order[1:]
		}
		p.cache[e.Block] = b
		p.order = append(p.order, e.Block)
	}
	if e.Off < 0 || e.Off > len(b) || e.Len < 0 || e.Len > len(b)-e.Off {
		return nil, errors.New("archive entry is damaged")
	}
	return b[e.Off : e.Off+e.Len], nil
}

// Builder assembles an archive.
type Builder struct {
	// BlockSize is the raw size at which a new block starts.
	BlockSize int
	ents      []Entry
	data      [][]byte
}

// Add appends an entry.
func (w *Builder) Add(e Entry, data []byte) {
	w.ents = append(w.ents, e)
	w.data = append(w.data, data)
}

// Len is the number of entries so far.
func (w *Builder) Len() int { return len(w.ents) }

// Bytes produces the finished archive.
func (w *Builder) Bytes() []byte {
	var idx, body []byte
	var blocks [][]byte
	cur := []byte{}
	start := []bool{}
	for i, d := range w.data {
		fresh := i == 0 || len(cur)+len(d) > w.BlockSize || w.ents[i].NS != w.ents[i-1].NS
		if fresh && i > 0 {
			blocks = append(blocks, cur)
			cur = nil
		}
		start = append(start, fresh && i > 0)
		cur = append(cur, d...)
	}
	blocks = append(blocks, cur)
	comp := make([][]byte, len(blocks))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for i := range blocks {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer func() { <-sem; wg.Done() }()
			var b bytes.Buffer
			f, _ := flate.NewWriter(&b, 9)
			f.Write(blocks[i])
			f.Close()
			comp[i] = b.Bytes()
		}(i)
	}
	wg.Wait()
	idx = binary.AppendUvarint(idx, uint64(len(blocks)))
	for i := range blocks {
		idx = binary.AppendUvarint(idx, uint64(len(comp[i])))
		idx = binary.AppendUvarint(idx, uint64(len(blocks[i])))
		body = append(body, comp[i]...)
	}
	str := func(s string) {
		idx = binary.AppendUvarint(idx, uint64(len(s)))
		idx = append(idx, s...)
	}
	idx = binary.AppendUvarint(idx, uint64(len(w.ents)))
	for i, e := range w.ents {
		idx = binary.AppendUvarint(idx, uint64(e.NS))
		str(e.ID)
		if e.Name == e.ID {
			str("")
		} else {
			str(e.Name)
		}
		idx = binary.AppendUvarint(idx, uint64(e.Kind))
		idx = binary.AppendUvarint(idx, uint64(e.Height))
		idx = binary.AppendUvarint(idx, uint64(e.Flags))
		str(e.Meta)
		d := uint64(0)
		if start[i] {
			d = 1
		}
		idx = binary.AppendUvarint(idx, d)
		idx = binary.AppendUvarint(idx, uint64(len(w.data[i])))
	}
	var z bytes.Buffer
	f, _ := flate.NewWriter(&z, 9)
	f.Write(idx)
	f.Close()
	out := append([]byte(magic), 0, 0, 0, 0)
	binary.LittleEndian.PutUint32(out[4:], uint32(z.Len()))
	return append(append(out, z.Bytes()...), body...)
}
