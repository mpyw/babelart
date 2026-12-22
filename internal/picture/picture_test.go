package picture_test

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"testing"

	"github.com/mpyw/babelart/internal/picture"
)

// quadrants draws a w x h picture with one gray level per corner:
// top left, top right, bottom left, bottom right.
func quadrants(w, h int, gray [4]uint8) image.Image {
	img := image.NewGray(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			i := 0
			if x >= w/2 {
				i++
			}
			if y >= h/2 {
				i += 2
			}
			img.SetGray(x, y, color.Gray{Y: gray[i]})
		}
	}
	return img
}

// withOrientation inserts an EXIF segment after the start marker of a JPEG.
func withOrientation(data []byte, orientation byte) []byte {
	segment := append([]byte{0xff, 0xe1, 0, 34}, "Exif\x00\x00MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00"...)
	segment = append(segment, orientation, 0, 0, 0, 0, 0, 0)
	return append(append(bytes.Clone(data[:2]), segment...), data[2:]...)
}

func TestJPEGIsTurnedUpright(t *testing.T) {
	// EXIF says which visible side the first stored row and column are on.
	// The visible picture is always 32x48 with these corners.
	want := [4]uint8{0, 80, 160, 240}
	for orientation, stored := range map[byte][4]uint8{
		1: {0, 80, 160, 240}, // top, left
		2: {80, 0, 240, 160}, // top, right
		3: {240, 160, 80, 0}, // bottom, right
		4: {160, 240, 0, 80}, // bottom, left
		5: {0, 160, 80, 240}, // left, top
		6: {80, 240, 0, 160}, // right, top
		7: {240, 80, 160, 0}, // right, bottom
		8: {160, 0, 240, 80}, // left, bottom
	} {
		w, h := 32, 48
		if orientation >= 5 {
			w, h = h, w
		}
		var b bytes.Buffer
		if err := jpeg.Encode(&b, quadrants(w, h, stored), &jpeg.Options{Quality: 100}); err != nil {
			t.Fatal(err)
		}
		frames, err := picture.Decode(withOrientation(b.Bytes(), orientation))
		if err != nil {
			t.Fatal(err)
		}
		img := frames[0]
		if size := img.Bounds().Size(); size != image.Pt(32, 48) {
			t.Errorf("orientation %d: size = %v, want 32x48", orientation, size)
			continue
		}
		for i, p := range []image.Point{{X: 4, Y: 4}, {X: 28, Y: 4}, {X: 4, Y: 44}, {X: 28, Y: 44}} {
			got := color.GrayModel.Convert(img.At(p.X, p.Y)).(color.Gray).Y
			if d := int(got) - int(want[i]); d < -5 || d > 5 {
				t.Errorf("orientation %d: gray at %v = %d, want %d", orientation, p, got, want[i])
			}
		}
	}
}

func TestTruncatedAnimationIsAnError(t *testing.T) {
	frame := image.NewPaletted(image.Rect(0, 0, 8, 8), color.Palette{color.White, color.Black})
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{0, 0}}); err != nil {
		t.Fatal(err)
	}
	if _, err := picture.Decode(b.Bytes()[:b.Len()-4]); err == nil {
		t.Error("no error, so the missing frames would go unnoticed")
	}
}
