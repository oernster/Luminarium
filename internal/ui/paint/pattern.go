package paint

import (
	"image/color"
	"math"
	"slices"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/ui/theme"
)

// A pattern is drawn on squares of this side, times how coarse it is to be; half is that of one of
// its lines.
const (
	square = 20
	half   = 1.5
)

// striped says that v is on a line at one of the places on a side of a square.
func striped(v float64, at ...float64) bool {
	return slices.ContainsFunc(at, func(p float64) bool { return math.Abs(v-p) <= half })
}

// slanted is striped for lines that rise to the right, each by where it meets the side.
func slanted(x, y float64, at ...float64) bool {
	return slices.ContainsFunc(at, func(p float64) bool { return math.Abs(x+y-p) <= half*math.Sqrt2 })
}

func up(x, y float64) bool   { return slanted(x, y, 0, square, 2*square) }
func down(x, y float64) bool { return up(square-x, y) }

// marks say where the ink of each pattern is on a square (NFR-COLOUR-004).
var marks = map[mechanisms.Pattern]func(x, y float64) bool{
	"up":      up,
	"down":    down,
	"cross":   func(x, y float64) bool { return up(x, y) || down(x, y) },
	"level":   func(_, y float64) bool { return striped(y, 5, 15) },
	"upright": func(x, _ float64) bool { return striped(x, 5, 15) },
	"grid":    func(x, y float64) bool { return striped(x, 10) || striped(y, 10) },
	"dots":    func(x, y float64) bool { return math.Hypot(x-5, y-5) <= 2.6 || math.Hypot(x-15, y-15) <= 2.6 },
	"dashes":  func(x, y float64) bool { return striped(y, 5) && x <= 11 || striped(y, 15) && x >= 10 },
	"waves":   func(x, y float64) bool { return striped(y, 10-3.5*math.Sin(x*math.Pi/10)) },
	"wide_up": func(x, y float64) bool { return up(x, y) || slanted(x, y, 8, 32) },
	"checks":  func(x, y float64) bool { return (x < 10) == (y < 10) },
}

// patterned is what a surface of a colour has at each place of the page: the colour with its
// pattern in whichever of black and white reads best on it.
func patterned(colour string, of mechanisms.Pattern, grain float64) func(x, y float64) color.RGBA {
	ground := theme.Named(colour)
	mark, ok := marks[of]
	if !ok {
		return func(float64, float64) color.RGBA { return ground }
	}
	line, side := theme.On(ground), square*grain
	return func(x, y float64) color.RGBA {
		if mark(math.Mod(x, side)/grain, math.Mod(y, side)/grain) {
			return line
		}
		return ground
	}
}

// mapped are the points of an outline where they stand on the page.
func mapped(of []outlines.Point, at func(outlines.Point) [2]float64) (out points) {
	for _, q := range of {
		out = append(out, at(q))
	}
	return out
}

// crossings are where a level line crosses the rings, from the left.
func crossings(rings []points, y float64) (out []float64) {
	for _, ring := range rings {
		for i, a := range ring {
			b := ring[(i+1)%len(ring)]
			if (a[1] > y) != (b[1] > y) {
				out = append(out, a[0]+(y-a[1])/(b[1]-a[1])*(b[0]-a[0]))
			}
		}
	}
	slices.Sort(out)
	return out
}

// shaped fills a shape but for its holes and draws a line round it and round them.
func shaped(c canvas.Canvas, of outlines.Shape, at func(outlines.Point) [2]float64, fill func(x, y float64) color.RGBA, edge float64) {
	rings := []points{mapped(of.Outline, at)}
	for _, h := range of.Holes {
		rings = append(rings, mapped(h, at))
	}
	// A row of pixels has one level, so its crossings are looked for once.
	level, across := math.NaN(), []float64(nil)
	c.Paint(canvas.Bounds(rings[0]), func(x, y float64) (color.RGBA, bool) {
		if y != level {
			level, across = y, crossings(rings, y)
		}
		left, _ := slices.BinarySearch(across, x)
		return fill(x, y), left%2 == 1
	})
	for _, ring := range rings {
		screens.Strokes(c, theme.Black, edge, closed(ring))
	}
}
