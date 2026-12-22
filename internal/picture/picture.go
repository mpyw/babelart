// Package picture decodes image files into frames.
package picture

import (
	"bytes"
	"image"
	"image/draw"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"

	"github.com/mpyw/babelart/internal/exif"
)

// Decode returns the frames of one file. Only a GIF can have more than one.
func Decode(data []byte) ([]image.Image, error) {
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if format == "jpeg" {
		img = upright(img, exif.Orientation(data))
	}
	if format != "gif" {
		return []image.Image{img}, nil
	}
	g, err := gif.DecodeAll(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return compose(g), nil
}

// upright undoes the rotation and mirroring that an EXIF orientation describes.
func upright(img image.Image, orientation int) image.Image {
	if orientation == exif.Upright {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	// Orientations 5 to 8 lie on their side.
	size := image.Rect(0, 0, w, h)
	if orientation >= 5 {
		size = image.Rect(0, 0, h, w)
	}
	out := image.NewRGBA(size)
	for y := range size.Dy() {
		for x := range size.Dx() {
			from := [...]image.Point{
				2: {X: w - 1 - x, Y: y},
				3: {X: w - 1 - x, Y: h - 1 - y},
				4: {X: x, Y: h - 1 - y},
				5: {X: y, Y: x},
				6: {X: y, Y: h - 1 - x},
				7: {X: w - 1 - y, Y: h - 1 - x},
				8: {X: w - 1 - y, Y: x},
			}[orientation].Add(b.Min)
			out.Set(x, y, img.At(from.X, from.Y))
		}
	}
	return out
}

// compose returns what a viewer shows at each step. A GIF frame may hold only
// the part that changed since the frame before it.
func compose(g *gif.GIF) []image.Image {
	screen := image.NewRGBA(image.Rect(0, 0, g.Config.Width, g.Config.Height))
	frames := make([]image.Image, 0, len(g.Image))
	for i, part := range g.Image {
		before := clone(screen)
		draw.Draw(screen, part.Bounds(), part, part.Bounds().Min, draw.Over)
		frames = append(frames, clone(screen))
		switch g.Disposal[i] {
		case gif.DisposalBackground:
			draw.Draw(screen, part.Bounds(), image.Transparent, image.Point{}, draw.Src)
		case gif.DisposalPrevious:
			screen = before
		}
	}
	return frames
}

func clone(img *image.RGBA) *image.RGBA {
	c := *img
	c.Pix = bytes.Clone(img.Pix)
	return &c
}
