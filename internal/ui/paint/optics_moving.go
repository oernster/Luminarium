package paint

import (
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/ui/theme"
)

// movingOptics change while they work or lead light along more than one way.
var movingOptics = map[string]opticSketch{
	"michelson": func(c canvas.Canvas) {
		const x, y, top, right, foot, half, off, back, marks = -40, 10, -76, 150, 66, 40, 7, 16, 6
		beam(c, theme.Yellow, sketchAt{-opticWide / 2, y}, sketchAt{x, y})
		beam(c, theme.Orange, sketchAt{x - off, y}, sketchAt{x - off, top + 5})
		beam(c, theme.Red, sketchAt{x, y}, sketchAt{right - 5, y})
		beam(c, theme.Orange, sketchAt{x - off, y}, sketchAt{x - off, foot})
		traced(c, theme.Red, sketchBold, longDashes, false, sketchAt{x + off, y}, sketchAt{x + off, foot})
		backed(c, sketchAt{x - half, top}, sketchAt{x + half, top}, sketchAt{-back / 2, -back}, marks)
		backed(c, sketchAt{right, y - half}, sketchAt{right, y + half}, sketchAt{back, -back / 2}, marks)
		c.Line(x-half*.8, y+half*.8, x+half*.8, y-half*.8, sketchBold, theme.Black)
		sketchBox(c, x-30, foot, 60, 30, theme.Black)
	},
	"adaptive": func(c canvas.Canvas) {
		const lane, half, waves, apart, mirror = 48, 40, 4, 26, 140
		for i := range waves {
			const from, swing, turns = -190, 8, 1.5
			var bent points
			x := from + apart*float64(i)
			for y := -half; y <= half; y += 2 {
				bent = append(bent, sketchAt{x + swing*math.Sin(2*math.Pi*turns*float64(y+half)/(half+half)+float64(i)/2), float64(y - lane)})
			}
			sketchLines(c, theme.Blue, sketchLine, bent)
			out := -40 + apart*float64(i)
			sketchLines(c, theme.Blue, sketchLine, points{{out, lane - half}, {out, lane + half}})
		}
		sketchArrow(c, sketchAt{-88, -lane}, sketchAt{mirror - 34, -lane})
		sketchArrow(c, sketchAt{mirror - 34, lane}, sketchAt{64, lane})
		sketchArrow(c, sketchAt{-54, lane}, sketchAt{-114, lane})
		var sheet points
		for y := -90; y <= 78; y += 2 {
			sheet = append(sheet, sketchAt{mirror + 7*math.Sin(float64(y)/14), float64(y)})
		}
		for i := 4; i < len(sheet); i += 12 {
			c.Line(sheet[i][0], sheet[i][1], mirror+34, sheet[i][1], sketchThin, theme.Black)
		}
		sketchPlain(c, mirror+34, -92, 14, 172, theme.Grey)
		sketchLines(c, theme.Black, 9, sheet)
		sketchBox(c, -186, lane-26, 68, 52, theme.Yellow)
		pointed(c, sketchAt{-152, 90}, sketchAt{mirror + 41, 90}, sketchFine, 0.1, theme.Black)
		sketchLines(c, theme.Black, sketchFine, points{{-152, lane + 26}, {-152, 90}}, points{{mirror + 41, 90}, {mirror + 41, 80}})
	},
	"deformable": func(c canvas.Canvas) {
		const movers, apart, wide, base, middle, swing = 9, 42, 16, 74, 14, 20
		at := func(x float64) float64 { return middle + swing*math.Sin(x/38) }
		sketchBox(c, -188, base, 376, 22, theme.Grey)
		for i := range movers {
			x := apart * float64(i-movers/2)
			sketchBox(c, x-wide/2, at(x), wide, base-at(x), theme.Orange)
		}
		sketchLines(c, theme.Black, 11, sketchCurve(-184, 184, func(x float64) float64 { return -at(x) }))
		for _, x := range []float64{-120, 0, 120} {
			beamTo(c, theme.Yellow, sketchAt{x - 24, -96}, sketchAt{x - 24, at(x-24) - 10})
		}
	},
	"dmd": func(c canvas.Canvas) {
		const tilt, y, half, post, long, mirror = 12, 56, 36, 88, 144, 9
		sketchPlain(c, -190, post, 380, 9, theme.Black)
		for _, of := range []struct{ x, tilt float64 }{{-112, tilt}, {6, -tilt}, {124, tilt}} {
			at := sketchAt{of.x, y}
			c.Line(of.x, y, of.x, post, sketchBold, theme.Black)
			a, b := polar(at, half, of.tilt), polar(at, -half, of.tilt)
			c.Line(a[0], a[1], b[0], b[1], mirror, theme.Black)
			hit := sketchAt{of.x, y - mirror}
			beam(c, theme.Yellow, polar(hit, long, upright+tilt+tilt), hit)
			// It leaves as far to the other side of the mirror's upright as it came.
			out := upright + of.tilt + of.tilt - tilt - tilt
			if of.tilt > 0 {
				beamTo(c, theme.Red, hit, polar(hit, long, out))
			} else {
				traced(c, theme.Orange, sketchBold, shortDashes, true, hit, polar(hit, long*.72, out))
			}
		}
	},
	"acousto": func(c canvas.Canvas) {
		const half, top, foot, lines, turned = 48, -92, 66, 9, 12
		sketchBox(c, -half, top, half+half, foot-top, theme.Glass)
		for i := range lines {
			y := top + 12 + float64(i)*(foot-top-10)/lines
			sketchLines(c, theme.Blue, sketchFine, points{{-half + 5, y}, {half - 5, y}})
		}
		sketchBox(c, -half, foot, half+half, 28, theme.Orange)
		in := sketchAt{0, -8}
		beam(c, theme.Yellow, sketchAt{-opticWide / 2, in[1]}, in)
		traced(c, theme.Yellow, sketchBold, longDashes, true, in, sketchAt{188, in[1]})
		beamTo(c, theme.Red, in, polar(in, 190, turned+turned))
		sketchLines(c, theme.Black, sketchThin, screens.Curve([2]float64{half, foot + 14}, [6]float64{half + 30, foot + 14, half + 20, foot + 28, half + 50, foot + 20}))
	},
}
