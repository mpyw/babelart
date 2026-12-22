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
| An animated GIF | One frame per turn of a page |
| Several images of the same size | One image per turn of a page, in order |
| `-` | Reads one image from standard input |

| Flag | Default | Effect |
| --- | --- | --- |
| `--preview` | off | Also prints the pages to standard error |
| `--keep-background` | off | Prints the background instead of leaving it blank |
| `--invert` | off | Prints light areas as dense text |
| `--spread` | off | Draws across two facing pages |
| `--fill` | off | Adds blank pages up to page 410 |
| `--outline` | `1` | Sets the darkness of outlines, from 0 (none) to 1 |

> [!NOTE]
> An animated WebP is not supported. Convert it to a GIF first.

## Page Layout

Page 1 stands alone. After that, two pages face each other. Every frame gets its own turn, so turning pages plays the animation.

| Layout | Page 1 | Pages 2 and 3 | Pages 4 and 5 | Most frames |
| --- | --- | --- | --- | --- |
| Default | Frame 1 | Blank, frame 2 | Blank, frame 3 | 205 |
| `--spread` | Blank | Frame 1 | Frame 2 | 204 |

The site fills the pages after the query with random text. Use `--fill` to make them blank. The query then always has 1,312,000 characters.

## How It Works

| Step | What happens |
| --- | --- |
| Background | The most common edge color is removed where it touches the edge |
| Layout | The subject is centered and made as large as the layout allows |
| Tone | The lightness of the subject is stretched over the full range of ink |
| Outline | A line is added where two colors would print equally dark |
| Characters | Each cell gets the character with the closest shape and darkness |

All frames of a flipbook share one layout and one tone range. That keeps the picture from jumping between pages.

## Limits

| Item | Value |
| --- | --- |
| Page | 80 columns x 40 rows |
| Book | 410 pages |
| Characters | `a-z`, space, `,`, `.` and `:` |

> [!NOTE]
> A `.` is printed in the first or last cell when that cell is blank. It protects the layout if the search box trims spaces.
