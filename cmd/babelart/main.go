// Command babelart turns images into a search query for the-library.ls8h.com.
package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"runtime/debug"

	"github.com/urfave/cli/v3"

	"github.com/mpyw/babelart/internal/art"
	"github.com/mpyw/babelart/internal/picture"
)

const description = `Each image is a PNG, JPEG, GIF, WebP or BMP file. Use - to read standard input.
Every image, and every frame of an animated GIF, becomes one picture in the book.
The pictures fill the pages in order. A wide screen shows two pages at a time.
Use --right-pages to play an animation there by turning pages.`

// version is set by the release build.
var version string

func currentVersion() string {
	if version != "" {
		return version
	}
	// go install records the module version.
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "devel"
}

func main() {
	if err := newCommand(os.Stdin, os.Stdout, os.Stderr).Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "babelart:", err)
		os.Exit(1)
	}
}

func newCommand(stdin io.Reader, stdout, stderr io.Writer) *cli.Command {
	var opt art.Options
	var preview, fill, rightPages, spread bool
	return &cli.Command{
		Name:        "babelart",
		Usage:       "turn images into a search query for https://the-library.ls8h.com/",
		Version:     currentVersion(),
		ArgsUsage:   "<image>...",
		Description: description,
		Reader:      stdin,
		Writer:      stdout,
		ErrWriter:   stderr,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "preview", Usage: "also print the pages to standard error", Destination: &preview},
			&cli.BoolFlag{Name: "fill", Usage: "add blank pages up to the end of the book", Destination: &fill},
			&cli.BoolFlag{Name: "keep-background", Usage: "print the background instead of leaving it blank", Destination: &opt.KeepBackground},
			&cli.BoolFlag{Name: "invert", Usage: "print light areas as dense text", Destination: &opt.Invert},
			&cli.Float64Flag{
				Name: "outline", Usage: "darkness of outlines, from 0 (none) to 1", Value: 1, Destination: &opt.Outline,
				Validator: func(v float64) error {
					if !(v >= 0 && v <= 1) {
						return fmt.Errorf("must be from 0 to 1, got %v", v)
					}
					return nil
				},
			},
		},
		MutuallyExclusiveFlags: []cli.MutuallyExclusiveFlags{{Flags: [][]cli.Flag{
			{&cli.BoolFlag{Name: "right-pages", Usage: "draw on right pages only and leave left pages blank", Destination: &rightPages}},
			{&cli.BoolFlag{Name: "spread", Usage: "draw each picture across two facing pages", Destination: &spread}},
		}}},
		// The default prints the help text to standard output, where it would
		// end up in the query.
		OnUsageError: func(_ context.Context, _ *cli.Command, err error, _ bool) error { return err },
		Action: func(_ context.Context, cmd *cli.Command) error {
			names := cmd.Args().Slice()
			if len(names) == 0 {
				return errors.New("no image given; see babelart --help")
			}
			switch {
			case rightPages:
				opt.Layout = art.RightPages
			case spread:
				opt.Layout = art.Spreads
			}
			previewTo := io.Discard
			if preview {
				previewTo = stderr
			}
			return convert(names, opt, fill, stdin, stdout, previewTo)
		},
	}
}

func convert(names []string, opt art.Options, fill bool, stdin io.Reader, stdout, preview io.Writer) error {
	var frames []image.Image
	for _, name := range names {
		data, err := read(name, stdin)
		if err != nil {
			return err
		}
		f, err := picture.Decode(data)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		frames = append(frames, f...)
	}
	book, err := art.Convert(frames, opt)
	if errors.Is(err, art.ErrEmpty) {
		return fmt.Errorf("%w; try --keep-background", err)
	}
	if err != nil {
		return err
	}
	for i := range book {
		if _, err := fmt.Fprintf(preview, "page %d\n%s", i+1, book[i].String()); err != nil {
			return err
		}
	}
	// No line break at the end: the output is pasted into the search box as is.
	_, err = io.WriteString(stdout, book.Query(fill))
	return err
}

func read(name string, stdin io.Reader) ([]byte, error) {
	if name == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(name)
}
