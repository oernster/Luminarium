package paint

import (
	"image/color"
	"math"
	"strconv"

	"remarkablepro-common/ui/canvas"

	"luminarium/internal/ui/theme"
)

// A detectorSketch is the drawing of one detector, about its middle in a room of detectorWide by
// detectorTall. The numbers in one are places in that room. None is to scale (FR-091).
type detectorSketch = func(c canvas.Canvas)

const detectorWide, detectorTall = 400, 340

// stepped is the number of a step of how a detector works, in a ring.
func stepped(c canvas.Canvas, n int, x, y float64) {
	const round, px, down = 14, 20, 7
	sketchDot(c, sketchAt{x, y}, round, theme.White)
	sketchWord(c, strconv.Itoa(n), int(x), int(y)+down, px, canvas.SansBold)
}

// hole is what an electron leaves behind: a round thing with a plus.
func hole(c canvas.Canvas, at sketchAt) {
	const round, half = 15, 7
	sketchDot(c, at, round, theme.White)
	c.Line(at[0]-half, at[1], at[0]+half, at[1], sketchFine, theme.Black)
	c.Line(at[0], at[1]-half, at[0], at[1]+half, sketchFine, theme.Black)
}

// falling is light that comes down on something at each of some places.
func falling(c canvas.Canvas, from, to float64, at ...float64) {
	const turns, lean = 3, 26
	for _, x := range at {
		sketchPhoton(c, sketchAt{x - lean, from}, sketchAt{x, to}, turns, theme.Photon)
	}
}

// pulse is a line that is level but for one rise at a place.
func pulse(from, at, to, y, high, wide float64) points {
	return points{{from, y}, {at - wide, y}, {at, y - high}, {at + wide, y}, {to, y}}
}

// emulsion draws a layer with grains twice: as light falls on some of them and after its bath.
func emulsion(c canvas.Canvas, layer func(top float64), grain func(at sketchAt, lit, dark bool)) {
	const across, down, step, left, first, second = 9, 2, 34, -136, -58, 76
	for _, y := range []float64{first, second} {
		layer(y)
		for i := range across {
			for j := range down {
				lit := i < across/2 && (i+j)%3 != 2
				grain(sketchAt{left + step*float64(i), y + 18 + 28*float64(j)}, lit, y == second)
			}
		}
	}
	falling(c, -160, first-8, -130, -90, -50)
	sketchArrow(c, sketchAt{0, first + 82}, sketchAt{0, second - 8})
	stepped(c, 1, 0, -120)
	stepped(c, 2, -180, first+30)
	stepped(c, 3, -180, second+30)
}

// grainCol is the colour of a grain that light has met or not, before the bath or after it.
func grainCol(lit, dark bool) color.Color {
	switch {
	case lit && dark:
		return theme.Black
	case lit:
		return theme.Yellow
	}
	return theme.White
}

// tubeSketches are the detectors on film and in vacuum.
var tubeSketches = map[string]detectorSketch{
	"photographic-plate": func(c canvas.Canvas) {
		emulsion(c, func(top float64) {
			sketchBox(c, -156, top, 312, 62, theme.Rule)
			sketchBox(c, -156, top+62, 312, 18, theme.Glass)
		}, func(at sketchAt, lit, dark bool) { sketchDot(c, at, 11, grainCol(lit, dark)) })
	},
	"photographic-film": func(c canvas.Canvas) {
		emulsion(c, func(top float64) {
			const hole, holes, step = 12, 10, 34
			sketchBox(c, -166, top-14, 332, 90, theme.Orange)
			sketchPlain(c, -164, top+2, 328, 58, theme.Rule)
			for i := range holes {
				for _, y := range []float64{top - 11, top + 62} {
					sketchPlain(c, step*float64(i)-160, y, hole+4, hole-2, theme.White)
				}
			}
		}, func(at sketchAt, lit, dark bool) {
			const half = 11
			edged(c, points{{at[0], at[1] - half}, {at[0] + half + 2, at[1] + half - 3}, {at[0] - half - 2, at[1] + half - 3}}, grainCol(lit, dark), sketchFine)
		})
	},
	"phototube": func(c canvas.Canvas) {
		var bulb points
		for _, p := range sketchArc(sketchAt{0, 0}, 1, -60, 240) {
			bulb = append(bulb, sketchAt{104 * p[0], 116*p[1] - 38})
		}
		edged(c, append(bulb, sketchAt{-52, 96}, sketchAt{52, 96}), theme.White, sketchThin)
		sketchLines(c, theme.Black, 12, sketchArc(sketchAt{0, -40}, 76, 105, 255))
		sketchLines(c, theme.Black, 7, points{{22, -110}, {22, 124}}, points{{-20, 34}, {-20, 124}})
		sketchBox(c, -56, 96, 112, 30, theme.Grey)
		sketchPhoton(c, sketchAt{190, -92}, sketchAt{-54, -64}, 6, theme.Photon)
		for _, y := range []float64{-26, 4} {
			sketchElectron(c, sketchAt{-46, y})
			sketchArrow(c, sketchAt{-28, y}, sketchAt{16, y})
		}
		sketchLines(c, theme.Black, sketchThin, points{{-20, 126}, {-20, 150}, {-90, 150}}, points{{22, 126}, {22, 150}})
		sketchArrow(c, sketchAt{22, 150}, sketchAt{120, 150})
		stepped(c, 1, 160, -120)
		stepped(c, 2, -126, -50)
		stepped(c, 3, 144, 150)
	},
	"photomultiplier": func(c canvas.Canvas) {
		const top, foot = -92, 76
		sketchBox(c, -166, top, 336, foot-top, theme.White)
		sketchPlain(c, -166, top, 12, foot-top, theme.Glass)
		sketchLines(c, theme.Black, 8, points{{-148, top + 6}, {-148, foot - 6}})
		plates := []sketchAt{{-84, 40}, {-34, -56}, {16, 40}, {66, -56}, {116, 40}}
		from, many := sketchAt{-140, -20}, 1
		for i, p := range plates {
			lean := 16.
			if i%2 == 1 {
				lean = -16
			}
			for k := range many {
				off := (float64(k) - float64(many-1)/2) * 6
				sketchLines(c, theme.Orange, 3, points{{from[0] + off, from[1]}, {p[0] + off, p[1]}})
			}
			sketchLines(c, theme.Black, 10, points{{p[0] - 24, p[1] - lean/2}, {p[0] + 24, p[1] + lean/2}})
			from, many = p, min(many+2, 9)
		}
		sketchElectron(c, sketchAt{-122, -8})
		for k := range many {
			off := (float64(k) - float64(many-1)/2) * 6
			sketchLines(c, theme.Orange, 3, points{{from[0], from[1]}, {150, -20 + off}})
		}
		sketchLines(c, theme.Black, 8, points{{154, -56}, {154, 16}})
		sketchPhoton(c, sketchAt{-198, -60}, sketchAt{-152, -24}, 2, theme.Photon)
		sketchLines(c, theme.Black, sketchThin, points{{156, -20}, {190, -20}, {190, 144}}, pulse(-20, 70, 190, 144, 52, 16))
		stepped(c, 1, -182, -110)
		stepped(c, 2, -122, 100)
		stepped(c, 3, 16, 100)
		stepped(c, 4, 108, 108)
	},
	"intensifier": func(c canvas.Canvas) {
		const top, foot = -110, 110
		sketchBox(c, -120, top, 244, foot-top, theme.White)
		sketchBox(c, -120, top, 14, foot-top, theme.Orange)
		sketchBox(c, -30, top, 52, foot-top, theme.Rule)
		for y := top + 14.; y < foot-10; y += 22 {
			sketchLines(c, theme.Black, sketchThin, points{{-28, y}, {20, y + 10}})
		}
		sketchBox(c, 110, top, 14, foot-top, theme.Green)
		for _, y := range []float64{-62, 6, 60} {
			sketchPhoton(c, sketchAt{-196, y}, sketchAt{-124, y}, 3, theme.Photon)
			sketchElectron(c, sketchAt{-88, y})
			sketchArrow(c, sketchAt{-70, y}, sketchAt{-32, y})
			for _, off := range []float64{-14, 0, 14} {
				sketchLines(c, theme.Black, 3, points{{24, y + 6}, {106, y + 6 + off}})
			}
			sketchElectron(c, sketchAt{58, y + 6})
			for _, off := range []float64{-12, 12} {
				sketchPhoton(c, sketchAt{128, y + 6 + off}, sketchAt{196, y + 6 + off}, 3, theme.Green)
			}
		}
		stepped(c, 1, -160, -134)
		stepped(c, 2, -74, -134)
		stepped(c, 3, -4, -134)
		stepped(c, 4, 117, -134)
	},
	"camera-tube": func(c canvas.Canvas) {
		sketchPlain(c, -186, -20, 8, 70, theme.Black)
		edged(c, points{{-182, -56}, {-166, -14}, {-198, -14}}, theme.Black, 1)
		var lens points
		for _, side := range []float64{1, -1} {
			for i := -10; i <= 10; i++ {
				k := side * float64(i) / 10
				lens = append(lens, sketchAt{-126 + side*16*(1-k*k), 70 * k})
			}
		}
		edged(c, lens, theme.Glass, sketchFine)
		sketchLines(c, theme.Red, sketchFine, points{{-180, -50}, {-126, -50}, {-56, 40}}, points{{-180, 46}, {-126, 46}, {-56, -44}})
		sketchBox(c, -66, -84, 252, 168, theme.White)
		sketchBox(c, -56, -72, 16, 144, theme.Orange)
		for i := range 5 {
			y := -60 + 26*float64(i)
			sketchDashes(c, theme.Black, 3, points{{136, 0}, {-34, y}})
		}
		sketchLines(c, theme.Black, sketchLine, points{{136, 0}, {-36, -8}})
		sketchBox(c, 136, -26, 40, 52, theme.Grey)
		var line points
		for i, high := range []float64{0, 4, 30, 34, 12, 40, 18, 6, 0} {
			line = append(line, sketchAt{-40 + 26*float64(i), 150 - high})
		}
		sketchLines(c, theme.Black, sketchThin, points{{-48, 72}, {-48, 150}, {-40, 150}}, line)
		stepped(c, 1, -126, -94)
		stepped(c, 2, -48, -108)
		stepped(c, 3, 60, -108)
		stepped(c, 4, 184, 128)
	},
	"scintillation": func(c canvas.Canvas) {
		const x, y = -66, -14
		sketchBox(c, -124, -88, 112, 148, theme.Glass)
		sketchPhoton(c, sketchAt{-198, -90}, sketchAt{x - 14, y - 8}, 5, theme.Violet)
		for a := 0.; a < 360; a += 45 {
			sin, cos := math.Sincos(a * math.Pi / 180)
			c.Line(x+14*cos, y+14*sin, x+38*cos, y+38*sin, sketchThin, theme.Black)
		}
		sketchDot(c, sketchAt{x, y}, 12, theme.Yellow)
		sketchPhoton(c, sketchAt{-26, y}, sketchAt{12, y}, 2, theme.Blue)
		sketchBox(c, 16, -60, 132, 92, theme.Grey)
		sketchLines(c, theme.Black, sketchThin, points{{148, y}, {184, y}, {184, 146}}, pulse(-60, 50, 184, 146, 60, 18))
		stepped(c, 1, -172, -124)
		stepped(c, 2, -66, -112)
		stepped(c, 3, 82, -84)
	},
	"geiger": func(c canvas.Canvas) {
		sketchBox(c, -170, -92, 330, 130, theme.White)
		sketchPlain(c, -170, -92, 330, 12, theme.Grey)
		sketchPlain(c, -170, 26, 330, 12, theme.Grey)
		sketchLines(c, theme.Red, sketchLine, points{{-170, -27}, {186, -27}, {186, 80}})
		sketchPhoton(c, sketchAt{-60, -166}, sketchAt{-10, 100}, 9, theme.Violet)
		sketchElectron(c, sketchAt{-54, -58})
		sketchElectron(c, sketchAt{16, 6})
		for _, x := range []float64{54, 78, 102, 126} {
			sketchElectron(c, sketchAt{x, -52})
			sketchElectron(c, sketchAt{x - 8, -4})
		}
		sketchArrow(c, sketchAt{-34, -58}, sketchAt{34, -56})
		sketchLines(c, theme.Black, sketchThin, pulse(-150, -96, -40, 146, 50, 14), pulse(-40, 14, 70, 146, 50, 14), pulse(70, 124, 180, 146, 50, 14))
		stepped(c, 1, -96, -128)
		stepped(c, 2, -92, -52)
		stepped(c, 3, 90, -116)
	},
}
