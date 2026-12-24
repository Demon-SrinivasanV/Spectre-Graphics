package pack

import (
	"bytes"
	"fmt"
	"math/rand"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	b := &Builder{BlockSize: 5000}
	var in []Entry
	var data [][]byte
	for i := 0; i < 300; i++ {
		d := make([]byte, r.Intn(900))
		for j := range d {
			d[j] = byte(r.Intn(40))
		}
		e := Entry{NS: "fsl"[i/100], ID: fmt.Sprint("id", i), Name: []string{"", "Nice Name", "日本"}[i%3], Kind: uint8(i), Height: uint8(i * 3), Flags: r.Uint32(), Meta: []string{"", "x\x1fy"}[i%2]}
		b.Add(e, d)
		in, data = append(in, e), append(data, d)
	}
	raw := string(b.Bytes())
	p, err := Open(raw)
	if err != nil || len(p.Entries) != 300 {
		t.Fatal(err, len(p.Entries))
	}
	for _, i := range r.Perm(300) {
		e := p.Entries[i]
		d, err := p.Read(&e)
		if err != nil || !bytes.Equal(d, data[i]) {
			t.Fatalf("entry %d: %v", i, err)
		}
		if in[i].Name == "" {
			in[i].Name = in[i].ID
		}
		e.Block, e.Off, e.Len = 0, 0, 0
		if e != in[i] {
			t.Errorf("%+v became %+v", in[i], e)
		}
	}
	// Damage must give errors, never a crash.
	for i := 0; i < 3000; i++ {
		c := []byte(raw)
		if i%2 == 0 {
			c = c[:r.Intn(len(c))]
		}
		for k := 0; k < 3 && len(c) > 8; k++ {
			c[4+r.Intn(min(600, len(c)-4))] ^= byte(1 + r.Intn(255))
		}
		if p, err := Open(string(c)); err == nil {
			for n := range p.Entries {
				p.Read(&p.Entries[n])
			}
		}
	}
}
