// Package art turns images into pages of text.
package art

import (
	"errors"
	"fmt"
	"image"
	"math"
	"runtime"
	"sync"

	"github.com/mpyw/babelart/internal/glyph"
	"github.com/mpyw/babelart/internal/page"
	"github.com/mpyw/babelart/internal/raster"
)

// Options controls the conversion. The zero value removes the background,
// draws no outlines and fills every page.
type Options struct {
	// KeepBackground prints the background instead of leaving it blank.
	KeepBackground bool
	// Invert prints light areas as dense text.
	Invert bool
	// Layout says which pages show the frames.
	Layout Layout
	// Outline is the ink of outlines, from 0 (none) to 1 (darkest).
	Outline float64
}

// ErrEmpty means that background removal left nothing to draw.
var ErrEmpty = errors.New("everything looks like background")

// Each cell covers cellW x cellH canvas pixels. The ratio is close to
// page.CellAspect, so canvas pixels are practically square on the page.
const (
	cellW   = 2 * glyph.Width
	cellH   = 4 * glyph.Height
	canvasH = page.Rows * cellH
)

// Convert draws the frames in order on the pages that opt.Layout selects. The
// subject is as large as possible and centered. All frames share one scale,
// position and tone range, because an animation would otherwise jump and
// flicker between pages.
func Convert(frames []image.Image, opt Options) (page.Book, error) {
	to := placements[opt.Layout]
	pages := to.first(len(frames)-1) + to.width
	if pages > page.MaxPages {
		return nil, fmt.Errorf("%d frames need %d pages, but a book has %d", len(frames), pages, page.MaxPages)
	}
	for _, f := range frames {
		if got, want := f.Bounds().Size(), frames[0].Bounds().Size(); got != want {
			return nil, fmt.Errorf("frames differ in size: %v and %v", want, got)
		}
	}

	// Rasters are large, so they are built twice instead of kept for all frames.
	load := func(i int) *raster.Raster {
		r := raster.New(frames[i])
		if !opt.KeepBackground {
			r.RemoveBackground()
		}
		return r
	}
	surveys := make([]raster.Survey, len(frames))
	each(len(frames), func(i int) { surveys[i] = load(i).Survey() })
	var all raster.Survey
	for i := range surveys {
		all.Add(&surveys[i])
	}
	if all.Box.Empty() {
		return nil, ErrEmpty
	}

	tone := all.Toner(opt.Invert)
	book := page.NewBook(pages)
	each(len(frames), func(i int) {
		ink := draw(load(i), all.Box, to.width*page.Cols, tone, opt.Outline)
		for row := range page.Rows {
			for col := range to.width * page.Cols {
				book[to.first(i)+col/page.Cols][row][col%page.Cols] = glyph.Nearest(ink.patch(col, row))
			}
		}
	})
	return book, nil
}

// Layout says which pages show the frames. A wide screen shows facing pages at
// the same time. A phone shows one page at a time.
type Layout int

const (
	// EveryPage puts one frame on each page and leaves none blank.
	EveryPage Layout = iota
	// RightPages leaves left pages blank. On a wide screen, every frame gets a
	// turn of its own and the picture stays in one place.
	RightPages
	// Spreads draws each frame across two facing pages. Page 1 stays blank,
	// because no page faces it.
	Spreads
)

var placements = [...]placement{
	EveryPage:  {start: 0, width: 1, step: 1},
	RightPages: {start: 0, width: 1, step: 2},
	Spreads:    {start: 1, width: 2, step: 2},
}

// placement is the arithmetic of a Layout.
type placement struct {
	// start is the index of the first page with a picture.
	start int
	// width is the number of pages that one frame covers.
	width int
	// step is the number of pages from one frame to the next.
	step int
}

func (p placement) first(frame int) int { return p.start + p.step*frame }

// each calls f for 0..n-1 in parallel and waits for all calls.
func each(n int, f func(int)) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	for i := range n {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			f(i)
		})
	}
	wg.Wait()
}

// canvas is the ink wanted at every canvas pixel.
type canvas [canvasH][]float64

func (c *canvas) patch(col, row int) glyph.Patch {
	const w, h = cellW / glyph.Width, cellH / glyph.Height
	var p glyph.Patch
	for y := range cellH {
		for x := range cellW {
			p[y/h][x/w] += c[row*cellH+y][col*cellW+x] / (w * h)
		}
	}
	return p
}

const (
	// outlineReach is how far apart, in canvas pixels, two points are compared.
	outlineReach = 2
	// outlineColor is the smallest CIELAB distance that counts as a border.
	outlineColor = 11
	// outlineTone is the largest ink difference that readers would miss.
	// Borders with more contrast are visible without an outline.
	outlineTone = 0.12
)

func draw(src *raster.Raster, box image.Rectangle, cols int, tone func(raster.Lab) float64, outline float64) *canvas {
	canvasW := cols * cellW
	scale := min(float64(canvasW)/float64(box.Dx()), canvasH/float64(box.Dy()))
	left := (float64(canvasW) - float64(box.Dx())*scale) / 2
	top := (canvasH - float64(box.Dy())*scale) / 2
	at := func(x, y int) raster.Pixel {
		p := image.Pt(
			box.Min.X+int(math.Floor((float64(x)+0.5-left)/scale)),
			box.Min.Y+int(math.Floor((float64(y)+0.5-top)/scale)),
		)
		if !p.In(box) {
			return raster.Pixel{Outside: true}
		}
		return src.At(p.X, p.Y)
	}

	var c canvas
	for y := range canvasH {
		c[y] = make([]float64, canvasW)
		for x := range canvasW {
			here := at(x, y)
			if here.Blank() {
				continue
			}
			c[y][x] = tone(here.Color)
			for _, d := range [...]image.Point{{X: outlineReach}, {X: -outlineReach}, {Y: outlineReach}, {Y: -outlineReach}} {
				if isBorder(here, at(x+d.X, y+d.Y), tone) {
					c[y][x] = max(c[y][x], outline)
					break
				}
			}
		}
	}
	return &c
}

// isBorder reports whether an outline is needed between two pixels. The frame
// of the picture is not a border, because a cropped subject has no edge there.
func isBorder(here, there raster.Pixel, tone func(raster.Lab) float64) bool {
	switch {
	case there.Outside:
		return false
	case there.Background:
		return true
	default:
		return here.Color.Distance(there.Color) > outlineColor &&
			math.Abs(tone(here.Color)-tone(there.Color)) < outlineTone
	}
}
