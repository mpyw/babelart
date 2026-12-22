// Package glyph picks the character whose printed shape is closest to a
// wanted patch of ink.
package glyph

import "math"

// A cell is compared on a grid of Width x Height samples.
const (
	Width  = 3
	Height = 4
)

// Patch is the wanted ink of one cell. 0 is bare paper and 1 is the darkest
// tone that a character can print.
type Patch [Height][Width]float64

type entry struct {
	char byte
	ink  [Height][Width]uint8
}

// densityWeight favors the right overall darkness over the right shape.
// Without it, thin strokes win in evenly shaded areas and the shading is lost.
const densityWeight = 4

// darkest is the mean ink of the densest character.
var darkest = func() float64 {
	var highest float64
	for _, e := range table {
		highest = max(highest, e.density())
	}
	return highest
}()

func (e entry) density() float64 {
	var sum float64
	for _, row := range e.ink {
		for _, v := range row {
			sum += float64(v) / 255
		}
	}
	return sum / (Width * Height)
}

// Nearest returns the character that prints closest to p.
func Nearest(p Patch) byte {
	var want float64
	for _, row := range p {
		for _, v := range row {
			want += v * darkest / (Width * Height)
		}
	}
	best, bestCost := byte(' '), math.Inf(1)
	for _, e := range table {
		var shape float64
		for y, row := range e.ink {
			for x, v := range row {
				d := float64(v)/255 - p[y][x]*darkest
				shape += d * d / (Width * Height)
			}
		}
		d := e.density() - want
		if cost := shape + densityWeight*d*d; cost < bestCost {
			best, bestCost = e.char, cost
		}
	}
	return best
}

// table holds the ink of every character the site can print. The values were
// measured on a screenshot of the site, so they follow its own font.
// 0 is bare paper and 255 is solid ink.
var table = []entry{
	{' ', [Height][Width]uint8{{0, 0, 0}, {0, 0, 0}, {0, 0, 0}, {0, 0, 0}}},
	{',', [Height][Width]uint8{{0, 0, 0}, {0, 0, 0}, {0, 127, 1}, {1, 44, 0}}},
	{'.', [Height][Width]uint8{{0, 0, 0}, {0, 0, 0}, {1, 99, 5}, {0, 0, 0}}},
	{':', [Height][Width]uint8{{0, 0, 0}, {0, 106, 5}, {0, 102, 5}, {1, 0, 0}}},
	{'a', [Height][Width]uint8{{0, 2, 0}, {46, 174, 101}, {96, 134, 128}, {1, 2, 1}}},
	{'b', [Height][Width]uint8{{86, 27, 1}, {93, 128, 122}, {101, 118, 111}, {0, 0, 0}}},
	{'c', [Height][Width]uint8{{0, 3, 1}, {73, 108, 117}, {66, 102, 63}, {0, 1, 0}}},
	{'d', [Height][Width]uint8{{0, 30, 91}, {88, 102, 138}, {77, 99, 136}, {0, 1, 0}}},
	{'e', [Height][Width]uint8{{0, 6, 1}, {73, 186, 142}, {66, 127, 79}, {0, 1, 0}}},
	{'f', [Height][Width]uint8{{0, 100, 69}, {31, 181, 38}, {26, 145, 33}, {0, 0, 0}}},
	{'g', [Height][Width]uint8{{0, 4, 1}, {82, 105, 160}, {59, 111, 146}, {27, 90, 64}}},
	{'h', [Height][Width]uint8{{93, 18, 1}, {95, 120, 100}, {96, 56, 114}, {0, 0, 0}}},
	{'i', [Height][Width]uint8{{0, 61, 1}, {16, 143, 4}, {22, 140, 60}, {0, 0, 0}}},
	{'j', [Height][Width]uint8{{0, 27, 42}, {16, 109, 84}, {1, 37, 94}, {29, 106, 38}}},
	{'k', [Height][Width]uint8{{71, 28, 0}, {61, 152, 103}, {79, 159, 114}, {1, 1, 1}}},
	{'l', [Height][Width]uint8{{21, 108, 2}, {1, 104, 3}, {26, 137, 56}, {0, 0, 0}}},
	{'m', [Height][Width]uint8{{1, 3, 3}, {139, 170, 139}, {125, 127, 127}, {1, 1, 1}}},
	{'n', [Height][Width]uint8{{1, 2, 1}, {103, 132, 101}, {89, 76, 127}, {0, 0, 0}}},
	{'o', [Height][Width]uint8{{0, 4, 0}, {71, 107, 118}, {64, 100, 104}, {0, 0, 0}}},
	{'p', [Height][Width]uint8{{0, 1, 0}, {126, 113, 111}, {115, 110, 105}, {92, 45, 0}}},
	{'q', [Height][Width]uint8{{0, 2, 1}, {81, 113, 148}, {85, 107, 141}, {0, 29, 121}}},
	{'r', [Height][Width]uint8{{0, 0, 1}, {40, 170, 79}, {42, 133, 23}, {1, 0, 0}}},
	{'s', [Height][Width]uint8{{0, 2, 0}, {83, 165, 78}, {91, 155, 108}, {1, 4, 1}}},
	{'t', [Height][Width]uint8{{0, 42, 0}, {41, 174, 44}, {1, 127, 69}, {0, 0, 0}}},
	{'u', [Height][Width]uint8{{1, 0, 1}, {110, 50, 107}, {66, 116, 126}, {0, 2, 1}}},
	{'v', [Height][Width]uint8{{1, 1, 1}, {94, 96, 142}, {13, 159, 37}, {0, 2, 0}}},
	{'w', [Height][Width]uint8{{1, 0, 1}, {130, 99, 149}, {71, 169, 136}, {0, 0, 1}}},
	{'x', [Height][Width]uint8{{1, 1, 1}, {66, 175, 113}, {63, 153, 110}, {1, 0, 0}}},
	{'y', [Height][Width]uint8{{1, 1, 1}, {85, 108, 144}, {2, 169, 33}, {42, 72, 0}}},
	{'z', [Height][Width]uint8{{0, 2, 1}, {69, 170, 83}, {50, 158, 95}, {1, 1, 0}}},
}
