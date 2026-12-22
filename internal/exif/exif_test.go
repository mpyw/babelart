package exif_test

import (
	"encoding/binary"
	"testing"

	"github.com/mpyw/babelart/internal/exif"
)

// file builds the start of a JPEG file with one EXIF entry.
func file(order binary.AppendByteOrder, mark string, tag, value uint16) []byte {
	tiff := order.AppendUint16([]byte(mark), 42)
	tiff = order.AppendUint32(tiff, 8) // the directory follows the header
	tiff = order.AppendUint16(tiff, 2) // entries
	for _, e := range [][2]uint16{{0x0100, 640}, {tag, value}} {
		tiff = order.AppendUint16(tiff, e[0])
		tiff = order.AppendUint16(tiff, 3) // SHORT
		tiff = order.AppendUint32(tiff, 1)
		tiff = order.AppendUint16(tiff, e[1])
		tiff = order.AppendUint16(tiff, 0)
	}
	body := append([]byte("Exif\x00\x00"), tiff...)
	out := []byte{0xff, 0xd8, 0xff, 0xe0, 0, 4, 0, 0} // JFIF comes first
	out = append(out, 0xff, 0xe1)
	out = binary.BigEndian.AppendUint16(out, uint16(len(body)+2))
	out = append(out, body...)
	return append(out, 0xff, 0xda, 0, 2)
}

func TestOrientation(t *testing.T) {
	const tag = 0x0112
	badOffset := file(binary.BigEndian, "MM", tag, 6)
	copy(badOffset[8+4+6+4:], []byte{0xff, 0xff, 0xff, 0xff})
	for name, tt := range map[string]struct {
		data []byte
		want int
	}{
		"big endian":           {file(binary.BigEndian, "MM", tag, 6), 6},
		"little endian":        {file(binary.LittleEndian, "II", tag, 8), 8},
		"no orientation entry": {file(binary.BigEndian, "MM", 0x0101, 6), 1},
		"value out of range":   {file(binary.BigEndian, "MM", tag, 9), 1},
		"offset out of range":  {badOffset, 1},
		"no EXIF":              {[]byte{0xff, 0xd8, 0xff, 0xda, 0, 2}, 1},
		"not a JPEG":           {[]byte("GIF89a"), 1},
		"empty":                {nil, 1},
		"EXIF without content": {append([]byte{0xff, 0xd8, 0xff, 0xe1, 0, 8}, "Exif\x00\x00"...), 1},
	} {
		if got := exif.Orientation(tt.data); got != tt.want {
			t.Errorf("%s: orientation = %d, want %d", name, got, tt.want)
		}
	}
}

func FuzzOrientation(f *testing.F) {
	whole := file(binary.LittleEndian, "II", 0x0112, 6)
	for n := range whole {
		f.Add(whole[:n])
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if got := exif.Orientation(data); got < 1 || got > 8 {
			t.Errorf("orientation = %d", got)
		}
	})
}
