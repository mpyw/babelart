// Package exif reads the orientation that cameras store in JPEG files.
package exif

import (
	"bytes"
	"encoding/binary"
)

// Upright is the orientation of a picture that needs no change.
const Upright = 1

// Orientation returns the EXIF orientation of a JPEG file, from 1 to 8. It
// returns Upright when the file has none or when the data is damaged, because
// the picture itself can still be read.
func Orientation(jpeg []byte) int {
	if !bytes.HasPrefix(jpeg, []byte{0xff, 0xd8}) {
		return Upright
	}
	// Each segment is a 2-byte marker and a 2-byte length that includes itself.
	for rest := jpeg[2:]; len(rest) >= 4 && rest[0] == 0xff; {
		marker, size := rest[1], int(binary.BigEndian.Uint16(rest[2:]))
		const startOfScan = 0xda
		if marker == startOfScan || size < 2 || len(rest) < 2+size {
			break
		}
		const app1 = 0xe1
		if tiff, ok := bytes.CutPrefix(rest[4:2+size], []byte("Exif\x00\x00")); ok && marker == app1 {
			return fromTIFF(tiff)
		}
		rest = rest[2+size:]
	}
	return Upright
}

func fromTIFF(tiff []byte) int {
	if len(tiff) < 8 {
		return Upright
	}
	var order binary.ByteOrder = binary.BigEndian
	if tiff[0] == 'I' {
		order = binary.LittleEndian
	}
	start := uint64(order.Uint32(tiff[4:]))
	if start+2 > uint64(len(tiff)) {
		return Upright
	}
	count := int(order.Uint16(tiff[start:]))
	entries := tiff[start+2:]
	const entrySize = 12
	for i := 0; i < count && len(entries) >= entrySize; i++ {
		const orientationTag = 0x0112
		if order.Uint16(entries) == orientationTag {
			if v := int(order.Uint16(entries[8:])); v >= 1 && v <= 8 {
				return v
			}
			return Upright
		}
		entries = entries[entrySize:]
	}
	return Upright
}
