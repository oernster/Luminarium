package paint

import (
	"math"

	"remarkablepro-common/ui/canvas"

	"luminarium/internal/domain/laboratory"
	"luminarium/internal/ui/theme"
)

// sketchGlass is a glass with its border at y, with the normal at the middle.
func sketchGlass(c canvas.Canvas, y float64) {
	sketchPlain(c, -130, y, 260, 64-y, theme.Glass)
	c.Line(-130, y, 130, y, sketchThin, theme.Black)
	sketchDashes(c, theme.Black, sketchFine-1, points{{0, max(y-56, -62)}, {0, min(y+56, 62)}})
}

// sketchBent is where a ray that comes from the upper left at an angle goes in a glass, as far down
// as the sketch has room; the angle is that of Snell's law.
func sketchBent(angle laboratory.Degrees, down float64) sketchAt {
	const air, glass = 1, 1.5
	bent, _ := laboratory.Border{From: air, Beyond: glass, Angle: angle}.Bent()
	return sketchAt{down * math.Tan(inRadians(bent)), down}
}

// bendingSketches are of light that is sent back, bent or spread.
var bendingSketches = map[string]principleSketch{
	"reflection": func(c canvas.Canvas) {
		const mirror = 40
		sketchBox(c, -120, mirror, 240, 18, theme.Grey)
		sketchDashes(c, theme.Black, sketchFine-1, points{{0, -60}, {0, mirror}})
		sketchRay(c, sketchAt{-110, -52}, sketchAt{0, mirror - 6}, theme.Comes)
		sketchRay(c, sketchAt{0, mirror - 6}, sketchAt{110, -52}, theme.Back)
	},
	"refraction": func(c canvas.Canvas) {
		const angle, up = 50, 60
		sketchGlass(c, 0)
		sketchRay(c, sketchAt{-up * math.Tan(inRadians(angle)), -up}, sketchAt{0, 0}, theme.Comes)
		sketchRay(c, sketchAt{0, 0}, sketchBent(angle, up), theme.GoesOn)
	},
	"dispersion": func(c canvas.Canvas) {
		in := sketchAt{-27, 8}
		sketchLines(c, theme.Black, sketchBold, points{{-134, 34}, in})
		sketchFan(c, in, sketchAt{24, 0}, 130, 14, 60)
		sketchLines(c, theme.Black, sketchThin, closed(points{{-58, 60}, {58, 60}, {0, -58}}))
	},
	"total-internal-reflection": func(c canvas.Canvas) {
		const y = -18
		sketchGlass(c, y)
		sketchRay(c, sketchAt{-112, 50}, sketchAt{0, y + 4}, theme.GoesOn)
		sketchRay(c, sketchAt{0, y + 4}, sketchAt{112, 50}, theme.GoesOn)
		sketchDot(c, sketchAt{-112, 50}, 10, theme.White)
	},
	"lens": func(c canvas.Canvas) {
		const far, high, tall, bulge = 110, 40, 60, 15 // a thing twice as far as the focus: its image as far
		edge := func(side float64) (out points) {
			for i := range hundred / 5 {
				y := side * tall * (float64(i)/10 - 1)
				out = append(out, sketchAt{side * bulge * (1 - y*y/tall/tall), y})
			}
			return out
		}
		edged(c, append(edge(1), edge(-1)...), theme.Glass, sketchFine)
		c.Line(-138, 0, 138, 0, sketchFine-1, theme.Black)
		sketchLines(c, theme.Red, sketchFine, points{{-far, -high}, {0, -high}, {far, high}}, points{{-far, -high}, {far, high}})
		for _, x := range []float64{-far, far} {
			pointed(c, sketchAt{x, 0}, sketchAt{x, x / far * high}, sketchBold, sketchHead, theme.Black)
		}
	},
	"interference": func(c canvas.Canvas) {
		const x, apart, wide = -90, 22, 50
		for r := 34.; r <= 200; r += 34 {
			reach := min(wide, math.Asin(min(1, 40/r))*180/math.Pi)
			sketchLines(c, theme.Blue, sketchFine, sketchArc(sketchAt{x, -apart}, r, -reach, reach))
			sketchDashes(c, theme.Red, sketchFine, sketchArc(sketchAt{x, apart}, r, -reach, reach))
		}
		for _, y := range []float64{-apart, apart} {
			sketchDot(c, sketchAt{x, y}, 11, theme.Yellow)
		}
	},
	"thin-film": func(c canvas.Canvas) {
		const top, foot = 14, 48
		sketchPlain(c, -130, top, 260, foot-top, theme.Glass)
		sketchLines(c, theme.Black, sketchThin, points{{-130, top}, {130, top}}, points{{-130, foot}, {130, foot}})
		sketchLines(c, theme.Red, sketchThin, points{{-40, top}, {-20, foot}, {0, top}})
		sketchRay(c, sketchAt{-104, -58}, sketchAt{-40, top}, theme.Comes)
		sketchRay(c, sketchAt{-40, top}, sketchAt{24, -58}, theme.Back)
		sketchRay(c, sketchAt{0, top}, sketchAt{64, -58}, theme.GoesOn)
	},
	"coherence": func(c canvas.Canvas) {
		const up, down, swing = -34, 34, 24
		sketchLines(c, theme.Blue, sketchLine, sketchWave(-130, 130, up, swing, 6))
		way := 1.
		for x := -130.; x < 130; x += 65 { // each piece out of step with the one before
			sketchLines(c, theme.Red, sketchLine, sketchWave(x, x+54, down, way*swing, 1))
			way = -way
		}
	},
	"diffraction": func(c canvas.Canvas) {
		const wall, gap, wide = -44, 14, 70
		for _, x := range []float64{-128, -102, -76} {
			c.Line(x, -58, x, 58, sketchThin, theme.Blue)
		}
		c.Line(wall, -64, wall, -gap, 10, theme.Black)
		c.Line(wall, gap, wall, 64, 10, theme.Black)
		for r := 26.; r <= 170; r += 26 {
			reach := min(wide, math.Asin(min(1, 60/r))*180/math.Pi)
			sketchLines(c, theme.Blue, sketchThin, sketchArc(sketchAt{wall, 0}, r, -reach, reach))
		}
	},
	"resolution": func(c canvas.Canvas) {
		const half, high, foot, side = 27, 104, 59, 130 // the first dark place of one lies on the top of the other
		spot := func(mid float64) points {
			return sketchCurve(-side, side, func(x float64) float64 {
				u := (x - mid) / (half + half) * math.Pi
				if u == 0 {
					return high - foot
				}
				return high*math.Pow(math.Sin(u)/u, 2) - foot
			})
		}
		c.Line(-side, foot+3, side, foot+3, sketchThin, theme.Black)
		sketchLines(c, theme.Blue, sketchLine, spot(-half))
		sketchDashes(c, theme.Red, sketchLine, spot(half))
	},
	"rayleigh": func(c canvas.Canvas) {
		const y = -14
		sketchPhoton(c, sketchAt{-134, 50}, sketchAt{134, 50}, 5, theme.Red)
		sketchPhoton(c, sketchAt{-134, y}, sketchAt{-20, y}, 5, theme.Blue)
		for _, to := range []sketchAt{{36, -58}, {58, y}, {36, 28}, {-24, -62}} {
			pointed(c, sketchAt{to[0] / 4, y + (to[1]-y)/4}, to, sketchLine, sketchHead, theme.Blue)
		}
		sketchDot(c, sketchAt{0, y}, 12, theme.White)
	},
}

// sketchFan spreads a white light from where it goes into a prism, through the other side at out,
// to a line of places at x from top to foot: red is bent least.
func sketchFan(c canvas.Canvas, in, out sketchAt, x, top, foot float64) {
	const spread = 5
	for i := range theme.LightHues {
		hue, gone := theme.LightHues[len(theme.LightHues)-1-i], float64(i)/float64(len(theme.LightHues)-1)
		side := sketchAt{out[0] + spread*gone, out[1] + 2*spread*gone}
		sketchLines(c, hue, sketchThin, points{in, side, {x, top + (foot-top)*gone}})
	}
}
