package art_test

import (
	"errors"
	"flag"
	"image"
	"image/color"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/mpyw/babelart/internal/art"
	"github.com/mpyw/babelart/internal/page"
)

// disc draws a filled circle on a plain 200x200 picture.
func disc(cx, cy, radius int, fill, back color.Color) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	for y := range 200 {
		for x := range 200 {
			c := back
			if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= radius*radius {
				c = fill
			}
			img.Set(x, y, c)
		}
	}
	return img
}

func convert(t *testing.T, opt art.Options, frames ...image.Image) page.Book {
	t.Helper()
	book, err := art.Convert(frames, opt)
	if err != nil {
		t.Fatal(err)
	}
	return book
}

// bounds returns the printed area of a page.
func bounds(p page.Page) image.Rectangle {
	var box image.Rectangle
	for y, row := range p {
		for x, c := range row {
			if c != ' ' {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}

func TestQueryFitsTheSite(t *testing.T) {
	d := disc(100, 100, 50, color.Black, color.White)
	q := convert(t, art.Options{}, d, d).Query(false)
	if len(q) != 6400 {
		t.Errorf("length = %d, want 6400", len(q))
	}
	if rest := strings.Trim(q, "abcdefghijklmnopqrstuvwxyz ,.:"); rest != "" {
		t.Errorf("query has characters outside the alphabet: %q", rest)
	}
	if q[0] == ' ' || q[len(q)-1] == ' ' {
		t.Error("query starts or ends with a space, which a search box may trim")
	}
	if q[3199] != ' ' || q[3200] != ' ' {
		t.Error("only the ends of the query should be pinned")
	}
}

func TestSubjectIsRoundCenteredAndFillsThePage(t *testing.T) {
	// The disc is off center in the picture.
	box := bounds(convert(t, art.Options{}, disc(60, 70, 40, color.Black, color.White))[0])
	if box.Dx() < page.Cols-2 {
		t.Errorf("width = %d, want about %d", box.Dx(), page.Cols)
	}
	if want := float64(box.Dx()) / page.CellAspect; math.Abs(float64(box.Dy())-want) > 2 {
		t.Errorf("height = %d rows, want about %.1f for a round shape", box.Dy(), want)
	}
	if above, below := box.Min.Y, page.Rows-box.Max.Y; above-below > 1 || below-above > 1 {
		t.Errorf("blank rows above = %d, below = %d", above, below)
	}
}

func TestBackground(t *testing.T) {
	// A dark ring keeps its dark core, which has the color of the background.
	img := disc(100, 100, 80, color.White, color.Black).(*image.RGBA)
	for y := 80; y < 120; y++ {
		for x := 80; x < 120; x++ {
			img.Set(x, y, color.Black)
		}
	}
	removed := convert(t, art.Options{}, img)[0]
	if removed[5][1] != ' ' {
		t.Errorf("background printed as %q", removed[5][1])
	}
	if removed[20][40] == ' ' {
		t.Error("background color inside the subject was removed")
	}
	if kept := convert(t, art.Options{KeepBackground: true}, img)[0]; kept[6][1] == ' ' {
		t.Error("KeepBackground left the background blank")
	}
}

func TestInvert(t *testing.T) {
	img := disc(100, 100, 50, color.Black, color.White)
	opt := art.Options{KeepBackground: true}
	if c := convert(t, opt, img)[0][20][40]; c == ' ' {
		t.Error("dark center is blank")
	}
	opt.Invert = true
	if c := convert(t, opt, img)[0][20][40]; c != ' ' {
		t.Errorf("inverted dark center = %q, want blank", c)
	}
}

func TestTransparentPixelsAreBackground(t *testing.T) {
	box := bounds(convert(t, art.Options{}, disc(100, 100, 50, color.Black, color.Transparent))[0])
	if box.Dx() < page.Cols-2 {
		t.Errorf("width = %d, want the disc to fill the page", box.Dx())
	}
}

func TestOutlineSeparatesColorsOfEqualTone(t *testing.T) {
	// Both halves have a CIELAB lightness of about 60. The bar adds a tone range.
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	for y := range 200 {
		for x := range 200 {
			switch {
			case y < 20:
				img.Set(x, y, color.Black)
			case y < 40:
				img.Set(x, y, color.White)
			case x < 100:
				img.Set(x, y, color.RGBA{R: 230, G: 95, B: 95, A: 255})
			default:
				img.Set(x, y, color.RGBA{R: 60, G: 155, B: 90, A: 255})
			}
		}
	}
	middle := func(outline float64) string {
		row := convert(t, art.Options{KeepBackground: true, Outline: outline}, img)[0][25]
		return string(row[36:44])
	}
	if with, without := middle(1), middle(0); with == without {
		t.Errorf("outline changed nothing: %q", with)
	}
}

func TestFramesShareOnePosition(t *testing.T) {
	book := convert(t, art.Options{},
		disc(50, 100, 30, color.Black, color.White),
		disc(150, 100, 30, color.Black, color.White),
	)
	left, right := bounds(book[0]), bounds(book[1])
	if left.Max.X > right.Min.X {
		t.Errorf("movement was lost: %v then %v", left, right)
	}
	if d := left.Dx() - right.Dx(); d < -1 || d > 1 {
		t.Errorf("size changed: %v then %v", left, right)
	}
}

func TestLayoutSelectsThePages(t *testing.T) {
	// The book opens as 1] [2 3] [4 5].
	d := disc(100, 100, 50, color.Black, color.White)
	for name, tt := range map[string]struct {
		opt     art.Options
		printed []bool
	}{
		"every page":  {art.Options{}, []bool{true, true, true}},
		"right pages": {art.Options{Layout: art.RightPages}, []bool{true, false, true, false, true}},
		"spreads":     {art.Options{Layout: art.Spreads}, []bool{false, true, true, true, true, true, true}},
	} {
		t.Run(name, func(t *testing.T) {
			book := convert(t, tt.opt, d, d, d)
			if len(book) != len(tt.printed) {
				t.Fatalf("pages = %d, want %d", len(book), len(tt.printed))
			}
			for i, want := range tt.printed {
				if got := !bounds(book[i]).Empty(); got != want {
					t.Errorf("page %d printed = %v, want %v", i+1, got, want)
				}
			}
		})
	}
}

func TestSpreadJoinsAtTheFold(t *testing.T) {
	book := convert(t, art.Options{Layout: art.Spreads}, disc(60, 100, 40, color.Black, color.White))
	left, right := bounds(book[1]), bounds(book[2])
	if left.Max.X != page.Cols || right.Min.X != 0 {
		t.Errorf("picture does not reach the fold: %v and %v", left, right)
	}
	if d := left.Dx() - right.Dx(); d < -1 || d > 1 {
		t.Errorf("picture is not centered on the fold: %v and %v", left, right)
	}
}

func TestErrors(t *testing.T) {
	blank := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if _, err := art.Convert([]image.Image{blank}, art.Options{}); !errors.Is(err, art.ErrEmpty) {
		t.Errorf("blank picture: err = %v, want ErrEmpty", err)
	}
	small := image.NewRGBA(image.Rect(0, 0, 5, 5))
	if _, err := art.Convert([]image.Image{blank, small}, art.Options{}); err == nil {
		t.Error("frames of different sizes were accepted")
	}
	for layout, most := range map[art.Layout]int{art.EveryPage: 410, art.RightPages: 205, art.Spreads: 204} {
		frames := make([]image.Image, most+1)
		for i := range frames {
			frames[i] = blank
		}
		if _, err := art.Convert(frames[:most], art.Options{Layout: layout}); !errors.Is(err, art.ErrEmpty) {
			t.Errorf("layout %d: %d frames: err = %v, want them to fit", layout, most, err)
		}
		if _, err := art.Convert(frames, art.Options{Layout: layout}); err == nil || errors.Is(err, art.ErrEmpty) {
			t.Errorf("layout %d: %d frames: err = %v, want too many", layout, most+1, err)
		}
	}
}

var update = flag.Bool("update", false, "rewrite the golden file")

// hexagons draws hexagonal rooms that recede into the distance.
func hexagons() image.Image {
	const w, h = 240, 321
	img := image.NewGray(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			dx, dy := float64(x)-w/2+0.5, float64(y)-h/2+0.5
			angle := math.Mod(math.Atan2(dy, dx)+4*math.Pi, math.Pi/3) - math.Pi/6
			distance := math.Hypot(dx, dy) * math.Cos(angle)
			_, depth := math.Modf(math.Log(max(distance, 9)/9) / math.Log(1.75))
			gray := 255.0
			switch {
			case distance < 9, depth < 0.22, (math.Pi/6-math.Abs(angle))*distance < 2.5:
				gray = 0
			case depth < 0.5:
				gray = 115
			case depth < 0.6:
				gray = 191
			}
			img.SetGray(x, y, color.Gray{Y: uint8(gray)})
		}
	}
	return img
}

// TestGolden guards the look of the output. Review the picture in the golden
// file after go test ./internal/art -update.
func TestGolden(t *testing.T) {
	const path = "testdata/hexagons.txt"
	img := hexagons()
	opt := art.Options{KeepBackground: true, Outline: 1}
	got := convert(t, opt, img)[0].String()
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("output changed:\n%s", got)
	}
	for i, p := range convert(t, opt, img, img, img) {
		if i%2 == 0 && p.String() != got {
			t.Errorf("page %d differs from the same picture converted alone", i+1)
		}
	}
}
