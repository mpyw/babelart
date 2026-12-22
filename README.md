# babelart

[![Go Reference](https://pkg.go.dev/badge/github.com/mpyw/babelart.svg)](https://pkg.go.dev/github.com/mpyw/babelart)
[![CI](https://github.com/mpyw/babelart/actions/workflows/ci.yml/badge.svg)](https://github.com/mpyw/babelart/actions/workflows/ci.yml)
[![Codecov](https://codecov.io/gh/mpyw/babelart/graph/badge.svg)](https://codecov.io/gh/mpyw/babelart)
[![Release](https://img.shields.io/github/v/release/mpyw/babelart)](https://github.com/mpyw/babelart/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
<!-- TODO(#3): restore after the first npm release
[![npm](https://img.shields.io/npm/v/@mpyw/babelart)](https://www.npmjs.com/package/@mpyw/babelart)
-->

Find your picture in the Library of Babel.

[the-library.ls8h.com](https://the-library.ls8h.com/) holds every possible book, and it has a search box. `babelart` turns an image into the text to search for. An animated GIF becomes a flipbook.

## Install

| Tool | Platform | Command |
| --- | --- | --- |
| [mise](https://mise.jdx.dev/) | All | `mise use -g "github:mpyw/babelart"` |
| [Homebrew](https://brew.sh/) | macOS, Linux | `brew install mpyw/tap/babelart` |
| [Scoop](https://scoop.sh/) | Windows | `scoop bucket add mpyw https://github.com/mpyw/scoop-bucket.git` and then `scoop install babelart` |
| Go | All | `go install github.com/mpyw/babelart/cmd/babelart@latest` |
<!-- TODO(#3): restore after the first npm release
| [npm](https://www.npmjs.com/package/@mpyw/babelart) | All | `npm install -g @mpyw/babelart` |
-->

Prebuilt binaries for macOS, Linux and Windows are on the [releases page](https://github.com/mpyw/babelart/releases). Each one comes for x64 and arm64.

<!-- TODO(#3): restore after the first npm release
To try it without installing:

```sh
npx @mpyw/babelart cat.png
```
-->

## Usage

```sh
babelart cat.png | pbcopy
```

Paste the result into the search box. `pbcopy` is for macOS.

| Input | Result |
| --- | --- |
| One PNG, JPEG, WebP or BMP | One picture |
| An animated GIF | One picture per frame |
| Several images of the same size | One picture per image, in order |
| `-` | Reads one image from standard input |

| Flag | Default | Effect |
| --- | --- | --- |
| `--preview` | off | Also prints the pages to standard error |
| `--keep-background` | off | Prints the background instead of leaving it blank |
| `--invert` | off | Prints light areas as dense text |
| `--right-pages` | off | Draws on right pages only and leaves left pages blank |
| `--spread` | off | Draws each picture across two facing pages |
| `--fill` | off | Adds blank pages up to page 410 |
| `--outline` | `1` | Sets the darkness of outlines, from 0 (none) to 1 |

> [!NOTE]
> An animated WebP is not supported. Convert it to a GIF first.

## Page Layout

On a wide screen, page 1 stands alone. After that, two pages face each other. A phone shows one page at a time.

| Layout | Page 1 | Pages 2 and 3 | Pages 4 and 5 | Most pictures |
| --- | --- | --- | --- | --- |
| Default | Picture 1 | Pictures 2 and 3 | Pictures 4 and 5 | 410 |
| `--right-pages` | Picture 1 | Blank, picture 2 | Blank, picture 3 | 205 |
| `--spread` | Blank | Picture 1 | Picture 2 | 204 |

| Use | Layout |
| --- | --- |
| A collection of images | Default. A wide screen shows two pictures side by side |
| An animation on a phone | Default. No blank page comes between pictures |
| An animation on a wide screen | `--right-pages`. Each turn shows one picture in the same place |
| One large picture on a wide screen | `--spread` |

`--right-pages` and `--spread` cannot be used together.

The site fills the pages after the query with random text. Use `--fill` to make them blank. The query then always has 1,312,000 characters.

## How It Works

| Step | What happens |
| --- | --- |
| Background | The most common edge color is removed where it touches the edge |
| Layout | The subject is centered and made as large as the layout allows |
| Tone | The lightness of the subject is stretched over the full range of ink |
| Outline | A line is added where two colors would print equally dark |
| Characters | Each cell gets the character with the closest shape and darkness |

All pictures in a book share one scale, one position and one tone range. That keeps an animation from jumping between pages.

## Limits

| Item | Value |
| --- | --- |
| Page | 80 columns x 40 rows |
| Book | 410 pages |
| Characters | `a-z`, space, `,`, `.` and `:` |

> [!NOTE]
> A `.` is printed in the first or last cell when that cell is blank. It protects the layout if the search box trims spaces.
