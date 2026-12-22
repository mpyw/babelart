package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/image/bmp"
)

func run(t *testing.T, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	t.Helper()
	return newCommand(stdin, stdout, stderr).Run(t.Context(), append([]string{"babelart"}, args...))
}

// partialGIF has a left bar in frame 1. Frame 2 stores only a right bar.
func partialGIF(t *testing.T, disposal byte) io.Reader {
	t.Helper()
	pal := color.Palette{color.White, color.Black}
	first := image.NewPaletted(image.Rect(0, 0, 80, 106), pal)
	second := image.NewPaletted(image.Rect(60, 0, 80, 106), pal)
	for y := range 106 {
		for x := range 20 {
			first.SetColorIndex(x, y, 1)
			second.SetColorIndex(60+x, y, 1)
		}
	}
	var b bytes.Buffer
	err := gif.EncodeAll(&b, &gif.GIF{
		Image:    []*image.Paletted{first, second},
		Delay:    []int{1, 1},
		Disposal: []byte{disposal, gif.DisposalNone},
	})
	if err != nil {
		t.Fatal(err)
	}
	return &b
}

func TestAnimatedGIF(t *testing.T) {
	for name, tt := range map[string]struct {
		disposal byte
		keepsBar bool
	}{
		"none":       {gif.DisposalNone, true},
		"background": {gif.DisposalBackground, false},
		"previous":   {gif.DisposalPrevious, false},
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := run(t, []string{"--keep-background", "-"}, partialGIF(t, tt.disposal), &out, io.Discard); err != nil {
				t.Fatal(err)
			}
			q := out.String()
			if len(q) != 2*3200 {
				t.Fatalf("length = %d, want 6400", len(q))
			}
			row := q[3200+20*80:][:80]
			if got := row[5] != ' '; got != tt.keepsBar {
				t.Errorf("left bar on page 2 = %v, want %v: %q", got, tt.keepsBar, row)
			}
			if row[75] == ' ' {
				t.Errorf("right bar is missing on page 2: %q", row)
			}
		})
	}
}

func TestFillAddsBlankPages(t *testing.T) {
	var plain, filled bytes.Buffer
	if err := run(t, []string{"-"}, partialGIF(t, gif.DisposalNone), &plain, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := run(t, []string{"--fill", "-"}, partialGIF(t, gif.DisposalNone), &filled, io.Discard); err != nil {
		t.Fatal(err)
	}
	q := filled.String()
	if len(q) != 410*3200 {
		t.Fatalf("length = %d, want a full book of 1312000", len(q))
	}
	if rest := strings.TrimSpace(q[2*3200 : len(q)-1]); rest != "" {
		t.Errorf("added pages are not blank: %.80q", rest)
	}
	if n := 2*3200 - 1; q[:n] != plain.String()[:n] {
		t.Error("--fill changed the pages of the animation")
	}
}

func TestLayoutFlags(t *testing.T) {
	for flag, pages := range map[string]int{"--right-pages": 3, "--spread": 5} {
		var out bytes.Buffer
		if err := run(t, []string{flag, "-"}, partialGIF(t, gif.DisposalNone), &out, io.Discard); err != nil {
			t.Fatal(err)
		}
		if out.Len() != pages*3200 {
			t.Errorf("%s: length = %d, want %d pages", flag, out.Len(), pages)
		}
	}
}

func TestOnePictureIsOnePage(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 30, 40))
	var in, out bytes.Buffer
	if err := png.Encode(&in, img); err != nil {
		t.Fatal(err)
	}
	if err := run(t, []string{"--keep-background", "-"}, &in, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 3200 {
		t.Errorf("length = %d, want 3200", out.Len())
	}
}

func TestPreviewStaysOutOfTheQuery(t *testing.T) {
	var out, preview bytes.Buffer
	if err := run(t, []string{"--preview", "-"}, partialGIF(t, gif.DisposalNone), &out, &preview); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "\n") {
		t.Error("query has a line break")
	}
	if n := strings.Count(preview.String(), "\n"); n != 2*41 {
		t.Errorf("preview has %d lines, want 82", n)
	}
}

func TestFormats(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 30, 40))
	encode := func(f func(io.Writer, image.Image) error) []byte {
		var b bytes.Buffer
		if err := f(&b, img); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	// Go has no WebP encoder, so this is a 1x1 file.
	webp, err := base64.StdEncoding.DecodeString("UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"png":  encode(png.Encode),
		"jpeg": encode(func(w io.Writer, m image.Image) error { return jpeg.Encode(w, m, nil) }),
		"gif":  encode(func(w io.Writer, m image.Image) error { return gif.Encode(w, m, nil) }),
		"bmp":  encode(bmp.Encode),
		"webp": webp,
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := run(t, []string{"--keep-background", "-"}, bytes.NewReader(data), &out, io.Discard); err != nil {
				t.Fatal(err)
			}
			if out.Len() != 3200 {
				t.Fatalf("length = %d, want 3200", out.Len())
			}
			if c := out.String()[20*80+40]; c == ' ' {
				t.Error("a solid picture left the middle of the page blank")
			}
		})
	}
}

func TestFlagsMayFollowTheFile(t *testing.T) {
	var out, preview bytes.Buffer
	if err := run(t, []string{"-", "--preview"}, partialGIF(t, gif.DisposalNone), &out, &preview); err != nil {
		t.Fatal(err)
	}
	if preview.Len() == 0 {
		t.Error("--preview after the file name was ignored")
	}
}

func TestBadInputLeavesTheQueryEmpty(t *testing.T) {
	for name, args := range map[string][]string{
		"no image":        nil,
		"unknown flag":    {"--nope", "-"},
		"outline too big": {"--outline", "2", "-"},
		"outline NaN":     {"--outline", "NaN", "-"},
		"two layouts":     {"--right-pages", "--spread", "-"},
		"not an image":    {"-"},
		"missing file":    {"testdata/missing.png"},
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := run(t, args, strings.NewReader("not an image"), &out, io.Discard); err == nil {
				t.Error("no error")
			}
			if out.Len() != 0 {
				t.Errorf("standard output = %q, want nothing", out.String())
			}
		})
	}
}

func TestVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run(t, []string{"--version"}, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "babelart version ") {
		t.Errorf("output = %q", out.String())
	}
}

func TestOutlineIsAdjustable(t *testing.T) {
	query := func(outline string) string {
		var out bytes.Buffer
		if err := run(t, []string{"--outline", outline, "-"}, partialGIF(t, gif.DisposalNone), &out, io.Discard); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if len(query("0.5")) != len(query("1")) {
		t.Error("--outline changed the length of the query")
	}
}

func TestBlankPictureSuggestsKeepBackground(t *testing.T) {
	var in bytes.Buffer
	if err := png.Encode(&in, image.NewGray(image.Rect(0, 0, 30, 40))); err != nil {
		t.Fatal(err)
	}
	err := run(t, []string{"-"}, &in, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "--keep-background") {
		t.Errorf("err = %v, want a hint about --keep-background", err)
	}
}

func TestSeveralFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, w, h int) string {
		path := filepath.Join(dir, name)
		var b bytes.Buffer
		if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	a, b, small := write("a.png", 30, 40), write("b.png", 30, 40), write("small.png", 15, 20)

	var out bytes.Buffer
	if err := run(t, []string{"--keep-background", a, b}, nil, &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	if q := out.String(); q[20*80+40] == ' ' || q[3200+20*80+40] == ' ' {
		t.Error("the two pictures should be on pages 1 and 2")
	}
	if err := run(t, []string{"--keep-background", a, small}, nil, io.Discard, io.Discard); err == nil {
		t.Error("pictures of different sizes were accepted")
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWriteErrorsAreReported(t *testing.T) {
	if err := run(t, []string{"-"}, partialGIF(t, gif.DisposalNone), brokenWriter{}, io.Discard); !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("query: err = %v", err)
	}
	if err := run(t, []string{"--preview", "-"}, partialGIF(t, gif.DisposalNone), io.Discard, brokenWriter{}); !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("preview: err = %v", err)
	}
}
