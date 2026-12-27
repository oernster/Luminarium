package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/canvas"

	"luminarium/internal/ui/theme"
)

// measuringSketches are of measuring light.
var measuringSketches = map[string]principleSketch{
	"luminous-flux": func(c canvas.Canvas) {
		const round, half = 60, 32
		edged(c, append(sketchArc(sketchAt{0, 0}, round, -half, half), sketchAt{0, 0}), theme.Yellow, sketchFine)
		sketchDashes(c, theme.Black, sketchFine, sketchArc(sketchAt{0, 0}, round, half, 360-half))
		for a := 72.; a < 300; a += 36 {
			line := sketchArc(sketchAt{0, 0}, 1, a, a)[0]
			pointed(c, sketchAt{line[0] * 22, line[1] * 22}, sketchAt{line[0] * 48, line[1] * 48}, sketchFine, 14, theme.Black)
		}
		sketchDot(c, sketchAt{0, 0}, 14, theme.Orange)
		sketchWord(c, "1 sr", 100, 12, 34, canvas.SansBold)
	},
	"illuminance": func(c canvas.Canvas) {
		// The same light falls on one square, on four at twice the distance, on nine at three times.
		const x, step, side, lean = -122, 76, 38, .4
		sketchLines(c, theme.Black, sketchFine-1, points{{x + 3*step, -1.5 * side}, {x, 0}, {x + 3*step, 1.5 * side}})
		for n := 1; n <= 3; n++ {
			mid, whole := x+step*float64(n), side*float64(n)
			place := func(i, k int) sketchAt { // the corner i across and k down, seen from the side
				a := (float64(i)/float64(n) - .5) * whole * lean
				return sketchAt{mid + a, (float64(k)/float64(n)-.5)*whole - a/2}
			}
			for i := range n {
				for k := range n {
					edged(c, points{place(i, k), place(i+1, k), place(i+1, k+1), place(i, k+1)}, theme.Yellow, sketchFine-1)
				}
			}
		}
		sketchDot(c, sketchAt{x, 0}, 12, theme.Orange)
	},
	"luminance": func(c canvas.Canvas) {
		const eye, half, lid = 92, 40, 26
		sketchBox(c, -126, -60, 54, 120, theme.Yellow)
		sketchDashes(c, theme.Black, sketchFine, points{{-72, -34}, {eye - half, 0}, {-72, 34}})
		lids := func(way float64) points {
			return sketchCurve(eye-half, eye+half, func(x float64) float64 { return way * lid * (1 - math.Pow((x-eye)/half, 2)) })
		}
		sketchLines(c, theme.Black, sketchThin, lids(1), lids(-1))
		sketchDot(c, sketchAt{eye, 0}, 15, theme.Blue)
		c.Disc(eye, 0, 6, theme.Black)
	},
	"efficacy": func(c canvas.Canvas) {
		sketchWord(c, "W", -112, 16, 46, canvas.SansBold)
		sketchArrow(c, sketchAt{-84, 0}, sketchAt{-46, 0})
		sketchSource(c, sketchAt{0, 0}, 24, theme.Yellow)
		sketchArrow(c, sketchAt{46, 0}, sketchAt{78, 0})
		sketchWord(c, "lm", 112, 16, 46, canvas.SansBold)
	},
	"spectroscopy": func(c canvas.Canvas) {
		in := sketchAt{-58, 4}
		sketchLines(c, theme.Black, sketchThin, points{{-134, 22}, in})
		sketchFan(c, in, sketchAt{-22, 0}, 84, -40, 40)
		sketchLines(c, theme.Black, sketchThin, closed(points{{-84, 44}, {0, 44}, {-42, -40}}))
		c.Line(-112, -30, -112, 12, sketchBold, theme.Black)
		c.Line(-112, 24, -112, 60, sketchBold, theme.Black)
		sketchPlain(c, 84, -64, 44, 128, theme.Black)
		for i, y := range []float64{-46, -14, 22, 44} {
			sketchPlain(c, 86, y, 40, 7, theme.LightHues[len(theme.LightHues)-1-2*i])
		}
	},
}

// detectingSketches are of what light does to a detector.
var detectingSketches = map[string]principleSketch{
	"photodiode": func(c canvas.Canvas) {
		for _, x := range []float64{-50, 6} {
			sketchPhoton(c, sketchAt{x - 10, -66}, sketchAt{x + 10, -14}, 2, theme.Photon)
		}
		sketchJunction(c, -10)
		sketchLines(c, theme.Black, sketchThin, points{{98, 19}, {126, 19}, {126, 62}, {40, 62}})
		sketchLines(c, theme.Black, sketchThin, points{{-122, 19}, {-134, 19}, {-134, 62}, {-60, 62}})
		sketchArrow(c, sketchAt{40, 62}, sketchAt{-62, 62})
	},
	"photomultiplier": func(c canvas.Canvas) {
		const top, foot = -34, 34
		c.Panel(image.Rect(-86, -58, 134, 58), 24, sketchThin, theme.White, theme.Black)
		sketchPhoton(c, sketchAt{-138, 0}, sketchAt{-90, 0}, 2, theme.Violet)
		places := []sketchAt{{-82, 0}, {-46, foot}, {-6, top}, {34, foot}, {74, top}, {116, 0}}
		for i := 1; i < len(places); i++ { // one becomes two, then more at every plate
			a, b := places[i-1], places[i]
			for k := range i {
				off := (float64(k) - float64(i-1)/2) * 6
				c.Line(a[0]+off, a[1], b[0]+off, b[1], 3, theme.Blue)
			}
		}
		for _, p := range places[1 : len(places)-1] {
			y := p[1] + math.Copysign(8, p[1])
			c.Line(p[0]-18, y, p[0]+18, y, 11, theme.Black)
		}
		c.Line(116, -24, 116, 24, 9, theme.Black)
	},
	"bolometer": func(c canvas.Canvas) {
		const x = 104
		sketchPhoton(c, sketchAt{-134, -26}, sketchAt{-52, -26}, 2, theme.Red)
		sketchPlain(c, -46, -52, 92, 50, theme.Black)
		c.Line(0, -2, 0, 34, sketchBold+2, theme.Black)
		sketchBox(c, -70, 34, 140, 26, theme.Grey)
		c.Panel(image.Rect(x-11, -62, x+11, 40), 11, sketchFine, theme.White, theme.Black)
		sketchDot(c, sketchAt{x, 42}, 18, theme.Red)
		c.Line(x, 42, x, -20, sketchBold+2, theme.Red)
	},
	"quantum-efficiency": func(c canvas.Canvas) {
		sketchBox(c, -120, -10, 240, 30, theme.Grey)
		for i, x := range []float64{-84, -28, 28, 84} {
			sketchPhoton(c, sketchAt{x, -66}, sketchAt{x, -12}, 2, theme.Blue)
			if i == 2 { // one that is lost
				sketchDashes(c, theme.Black, sketchFine, sketchArc(sketchAt{x, 44}, 15, 0, 360))
				continue
			}
			sketchElectron(c, sketchAt{x, 44})
		}
	},
}
