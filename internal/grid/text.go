package grid

import (
	"bytes"
	"encoding/binary"
	"unicode/utf16"
)

// UTF8 turns text into plain UTF-8 that carries a mark at its beginning, as programs in
// Windows like to save it. With UTF-16, which is what > writes in PowerShell 5, every
// character is converted. Text without a mark is returned as it is.
func UTF8(b []byte) []byte {
	var order binary.ByteOrder = binary.LittleEndian
	switch {
	case bytes.HasPrefix(b, []byte("\xef\xbb\xbf")):
		return b[3:]
	case bytes.HasPrefix(b, []byte("\xfe\xff")):
		order = binary.BigEndian
	case !bytes.HasPrefix(b, []byte("\xff\xfe")):
		return b
	}
	u := make([]uint16, len(b)/2-1)
	for i := range u {
		u[i] = order.Uint16(b[2*i+2:])
	}
	return []byte(string(utf16.Decode(u)))
}
