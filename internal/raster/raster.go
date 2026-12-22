// Package raster holds a picture in the form that drawing needs: small, in a
// perceptual color space, and with the background marked.
package raster

import (
	"image"
	"math"
)

// maxSide bounds the working size. The canvas is at most 960x640, so more detail than
// this hardly reaches the page.
const maxSide = 800

// Lab is a CIELAB color. Distances in it follow what people see.
type Lab struct{ l, a, b float64 }

func (c Lab) Distance(d Lab) float64 {
	return math.Sqrt((c.l-d.l)*(c.l-d.l) + (c.a-d.a)*(c.a-d.a) + (c.b-d.b)*(c.b-d.b))
}

// Pixel is one point of a picture.
type Pixel struct {
	Color      Lab
	Background bool
	// Outside marks a point beyond the frame of the picture.
	Outside bool
}

// Blank reports whether there is nothing to draw.
func (p Pixel) Blank() bool { return p.Background || p.Outside }

// Raster is a picture scaled down to a working size.
type Raster struct {
	w, h int
	pix  []Pixel
}

// At returns the pixel at x, y.
func (r *Raster) At(x, y int) Pixel { return r.pix[y*r.w+x] }

// New scales img down to at most maxSide by averaging. Pixels that are
// mostly transparent become background.
func New(img image.Image) *Raster {
	b := img.Bounds()
	shrink := max(1, float64(max(b.Dx(), b.Dy()))/maxSide)
	r := &Raster{
		w: max(1, int(float64(b.Dx())/shrink)),
		h: max(1, int(float64(b.Dy())/shrink)),
	}
	r.pix = make([]Pixel, 0, r.w*r.h)
	for y := range r.h {
		y0, y1 := y*b.Dy()/r.h, (y+1)*b.Dy()/r.h
		for x := range r.w {
			x0, x1 := x*b.Dx()/r.w, (x+1)*b.Dx()/r.w
			r.pix = append(r.pix, average(img, image.Rect(x0, y0, x1, y1).Add(b.Min)))
		}
	}
	return r
}

func average(img image.Image, area image.Rectangle) Pixel {
	var red, green, blue, alpha float64
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			red += float64(r)
			green += float64(g)
			blue += float64(b)
			alpha += float64(a)
		}
	}
	if alpha < 0.5*0xffff*float64(area.Dx()*area.Dy()) {
		return Pixel{Background: true}
	}
	// RGBA is premultiplied, so dividing by alpha restores the color.
	return Pixel{Color: toLab(red/alpha, green/alpha, blue/alpha)}
}

// toLab converts sRGB components in 0..1 with the D65 white point.
func toLab(r, g, b float64) Lab {
	linear := func(v float64) float64 {
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	f := func(v float64) float64 {
		if v > 216.0/24389 {
			return math.Cbrt(v)
		}
		return (24389.0/27*v + 16) / 116
	}
	r, g, b = linear(r), linear(g), linear(b)
	x := f((0.4124*r + 0.3576*g + 0.1805*b) / 0.9505)
	y := f(0.2126*r + 0.7152*g + 0.0722*b)
	z := f((0.0193*r + 0.1192*g + 0.9505*b) / 1.089)
	return Lab{116*y - 16, 500 * (x - y), 200 * (y - z)}
}

// backgroundTolerance is the CIELAB distance that still counts as background.
const backgroundTolerance = 12

// RemoveBackground marks the area that has the most common edge color and is
// connected to the edge. The same color inside the subject stays.
func (r *Raster) RemoveBackground() {
	var edge []int
	for x := range r.w {
		edge = append(edge, x, (r.h-1)*r.w+x)
	}
	for y := range r.h {
		edge = append(edge, y*r.w, y*r.w+r.w-1)
	}

	const bucket = 8
	count := map[[3]int]int{}
	var common Lab
	best := 0
	for _, i := range edge {
		if r.pix[i].Background {
			continue
		}
		c := r.pix[i].Color
		key := [3]int{int(math.Round(c.l / bucket)), int(math.Round(c.a / bucket)), int(math.Round(c.b / bucket))}
		count[key]++
		if count[key] > best {
			best, common = count[key], c
		}
	}
	// A picture that is transparent along most of its edge is already cut out.
	if 2*best < len(edge)-r.countVisible(edge) {
		return
	}

	for stack := edge; len(stack) > 0; {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if r.pix[i].Background || r.pix[i].Color.Distance(common) > backgroundTolerance {
			continue
		}
		r.pix[i].Background = true
		if x := i % r.w; x > 0 {
			stack = append(stack, i-1)
		}
		if x := i % r.w; x < r.w-1 {
			stack = append(stack, i+1)
		}
		if i >= r.w {
			stack = append(stack, i-r.w)
		}
		if i < len(r.pix)-r.w {
			stack = append(stack, i+r.w)
		}
	}
}

func (r *Raster) countVisible(indexes []int) int {
	n := 0
	for _, i := range indexes {
		if !r.pix[i].Background {
			n++
		}
	}
	return n
}

// lightnessBins splits the lightness range 0..100 into steps of 0.1.
const lightnessBins = 1001

// Survey is what must be known about all frames before one can be drawn.
type Survey struct {
	// Box is the smallest rectangle around everything to draw.
	Box       image.Rectangle
	lightness [lightnessBins]int
}

// Survey measures one frame.
func (r *Raster) Survey() Survey {
	var s Survey
	for i, p := range r.pix {
		if p.Background {
			continue
		}
		x, y := i%r.w, i/r.w
		s.Box = s.Box.Union(image.Rect(x, y, x+1, y+1))
		s.lightness[min(lightnessBins-1, max(0, int(math.Round(p.Color.l*10))))]++
	}
	return s
}

// Add includes the measurements of another frame.
func (s *Survey) Add(t *Survey) {
	s.Box = s.Box.Union(t.Box)
	for i, n := range t.lightness {
		s.lightness[i] += n
	}
}

// percentile returns the lightness that a share q of all pixels stays below.
// It needs at least one pixel and q < 1.
func (s *Survey) percentile(q float64) float64 {
	total := 0
	for _, n := range s.lightness {
		total += n
	}
	i := 0
	for seen := s.lightness[0]; float64(seen) <= q*float64(total); seen += s.lightness[i] {
		i++
	}
	return float64(i) / 10
}

// flatRange is the lightness range below which a subject has no shading.
const flatRange = 10

// Toner maps colors to ink. It stretches the lightness of the subject over the
// full range, and ignores the outermost 1% as noise. A subject without shading
// is printed solid, because its shape is all there is to show.
func (s *Survey) Toner(invert bool) func(Lab) float64 {
	dark, light := s.percentile(0.01), s.percentile(0.99)
	if light-dark < flatRange {
		return func(Lab) float64 { return 1 }
	}
	return func(c Lab) float64 {
		ink := min(1, max(0, (light-c.l)/(light-dark)))
		if invert {
			return 1 - ink
		}
		return ink
	}
}
