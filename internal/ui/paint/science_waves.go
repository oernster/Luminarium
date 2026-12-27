package paint

import (
	"math"

	"remarkablepro-common/ui/canvas"

	"luminarium/internal/ui/theme"
)

// waveSketches are of waves and photons.
var waveSketches = map[string]principleSketch{
	"em-wave": func(c canvas.Canvas) {
		const leansOut, leansDown = .7, .5 // how the second field lies, seen from the side
		sketchLines(c, theme.Red, sketchLine, sketchWave(-130, 100, 0, -52, 2))
		second := sketchWave(-130, 100, 0, -46, 2)
		for i, p := range second {
			second[i] = sketchAt{p[0] - p[1]*leansOut, -p[1] * leansDown}
		}
		sketchDashes(c, theme.Blue, sketchLine, second)
		pointed(c, sketchAt{-136, 0}, sketchAt{138, 0}, sketchFine, sketchHead, theme.Black)
	},
	"spectrum": func(c canvas.Canvas) {
		const from, each = -42, 12
		sketchBox(c, -130, -34, 260, 68, theme.White)
		for i, h := range theme.LightHues {
			sketchPlain(c, from+float64(each*i), -34, each, 68, h)
		}
		for _, x := range []float64{from, -from} {
			c.Line(x, -34, x, 34, sketchFine, theme.Black)
		}
		for _, x := range []float64{-108, -86, -64, 64, 86, 108} {
			c.Line(x, 20, x, 34, sketchFine-1, theme.Black)
		}
	},
	"wavelength": func(c canvas.Canvas) {
		const first, second, up, head = -97.5, 32.5, -44, 15 // the tops of two waves
		sketchLines(c, theme.Blue, sketchBold, sketchWave(-130, 130, 16, -40, 2))
		for _, x := range []float64{first, second} {
			c.Line(x, -56, x, -28, sketchFine-1, theme.Black)
			pointed(c, sketchAt{(first + second) / 2, up}, sketchAt{x, up}, sketchFine, head, theme.Black)
		}
		sketchWord(c, "λ", 66, -28, 46, canvas.SerifBold)
	},
	"speed": func(c canvas.Canvas) {
		sketchDot(c, sketchAt{-104, 20}, 22, theme.Yellow)
		pointed(c, sketchAt{-74, 20}, sketchAt{132, 20}, 8, 30, theme.Black)
		sketchWord(c, "c", 24, -6, 70, canvas.SerifBold)
	},
	"photon-energy": func(c canvas.Canvas) {
		const swing = 18
		photon(c, sketchAt{-130, -30}, sketchAt{60, -30}, sketchLine, swing, 8, theme.Violet)
		photon(c, sketchAt{-130, 34}, sketchAt{60, 34}, sketchLine, swing, 3, theme.Red)
		sketchBox(c, 84, -60, 40, 58, theme.Violet)
		sketchBox(c, 84, 34, 40, 26, theme.Red)
	},
	"duality": func(c canvas.Canvas) {
		sketchLines(c, theme.Blue, sketchBold, sketchWave(-130, -2, 0, -36, 2))
		for i, y := range []float64{-12, 12, -12, 12} {
			sketchDot(c, sketchAt{26 + 32*float64(i), y}, 11, theme.Blue)
		}
	},
	"photoelectric": func(c canvas.Canvas) {
		sketchBox(c, -110, 30, 220, 30, theme.Grey)
		sketchPhoton(c, sketchAt{-110, -56}, sketchAt{-20, 26}, 5, theme.Violet)
		sketchArrow(c, sketchAt{16, 14}, sketchAt{66, -34})
		sketchElectron(c, sketchAt{82, -46})
	},
}

// sketchBodyAt is how the light of a glowing body is spread over the wavelengths by Planck's law, as
// a share of its most: at is a place as a share of the axis, peak where the most is.
func sketchBodyAt(at, peak float64) float64 {
	const (
		most  = 4.965 // h c / λ k T where the curve is highest, by Wien's law
		power = 5
		far   = 600 // more than an exponential holds
	)
	u := at / peak
	if u <= 0 || most/u > far {
		return 0
	}
	return math.Pow(u, -power) * math.Expm1(most) / math.Expm1(most/u)
}

// sketchBody is that curve on the axes of a sketch, so high at its most.
func sketchBody(peak, high float64) points {
	const from, wide, foot = -108, 216, 59
	return sketchCurve(from, from+wide, func(x float64) float64 { return high*sketchBodyAt((x-from)/wide, peak) - foot })
}
