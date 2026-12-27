package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"

	"luminarium/internal/ui/theme"
)

// givingSketches are of what gives light.
var givingSketches = map[string]principleSketch{
	"black-body": func(c canvas.Canvas) {
		sketchPlain(c, -110, -60, 130, 120, theme.Black)
		sketchPlain(c, -92, -42, 94, 84, theme.Orange)
		sketchPlain(c, -4, -12, 26, 24, theme.Orange)
		photon(c, sketchAt{26, 0}, sketchAt{126, 0}, sketchBold, 11, 4, theme.Orange)
	},
	"planck": func(c canvas.Canvas) {
		sketchAxes(c)
		sketchLines(c, theme.Orange, 8, sketchBody(.3, 104))
	},
	"wien": func(c canvas.Canvas) {
		const from, wide, foot = -108, 216, 59
		sketchAxes(c)
		hot, cool := sketchAt{.22, 112}, sketchAt{.42, 46}
		sketchLines(c, theme.Blue, sketchBold, sketchBody(hot[0], hot[1]))
		sketchDashes(c, theme.Red, sketchBold, sketchBody(cool[0], cool[1]))
		for _, p := range []sketchAt{hot, cool} {
			c.Disc(from+wide*p[0], foot-p[1], 8, theme.Black)
		}
	},
	"stefan-boltzmann": func(c canvas.Canvas) {
		const base, most, wide, twice = 22, 84, 76, 16 // twice as hot sends out 2⁴ times as much
		sketchBox(c, -64-wide/2, base-most/twice, wide, most/twice, theme.Red)
		sketchBox(c, 56-wide/2, base-most, wide, most, theme.Yellow)
		sketchWord(c, "T", -64, 60, 36, canvas.SerifBold)
		sketchWord(c, "2T", 56, 60, 36, canvas.SerifBold)
		sketchWord(c, "1", -64, 4, 34, canvas.SansBold)
		sketchWord(c, "16", 56, -8, 34, canvas.SansBold)
	},
	"spontaneous": func(c canvas.Canvas) {
		const x, half, level = -46, 75, 48
		for _, y := range []float64{-level, level} {
			c.Line(x-half, y, x+half, y, sketchLine, theme.Black)
		}
		sketchArrow(c, sketchAt{x, -32}, sketchAt{x, 26})
		sketchDot(c, sketchAt{x, -level}, 14, theme.Atom)
		photon(c, sketchAt{-18, 0}, sketchAt{128, 0}, sketchLine, 11, 4, theme.Photon)
	},
	"stimulated": stimulatedSketch,
	"fluorescence": func(c canvas.Canvas) {
		photon(c, sketchAt{-130, 0}, sketchAt{-46, 0}, sketchLine, 11, 5, theme.Violet)
		sketchBox(c, -38, -46, 70, 92, theme.Yellow)
		for _, x := range []float64{-20, -3, 14} {
			for _, y := range []float64{-26, 0, 26} {
				c.Disc(x, y, 5, theme.Black)
			}
		}
		photon(c, sketchAt{40, 0}, sketchAt{132, 0}, sketchBold, 11, 2, theme.Green)
	},
	"electroluminescence": func(c canvas.Canvas) {
		sketchJunction(c, -8)
		for _, d := range []float64{-38, 6, 50} { // out of where the two meet, spreading
			photon(c, sketchAt{-12 + d*.6, -14}, sketchAt{-12 + d*1.5, -64}, sketchThin, 7, 2, theme.Photon)
		}
	},
	"spectral-lines": func(c canvas.Canvas) {
		sketchPlain(c, -130, -40, 260, 80, theme.Black)
		for i, x := range []float64{-100, -68, -42, 12, 40, 102} {
			hue := theme.LightHues[i]
			if i == len(theme.LightHues)-2 {
				hue = theme.Red
			}
			sketchPlain(c, x, -38, 8, 76, hue)
		}
	},
	"discharge": func(c canvas.Canvas) {
		c.Panel(image.Rect(-106, -36, 106, 36), 36, sketchThin, theme.Orange, theme.Black)
		for _, x := range []float64{-56, -28, 0, 28, 56} {
			for _, y := range []float64{-13, 13} {
				sketchDot(c, sketchAt{x, y}, 6, theme.White)
			}
		}
		for _, side := range []float64{-1, 1} {
			c.Line(side*134, 0, side*82, 0, sketchBold, theme.Black)
			c.Line(side*82, -18, side*82, 18, 9, theme.Black)
		}
	},
	"accelerated-charge": func(c canvas.Canvas) {
		way := sketchArc(sketchAt{-20, 62}, 100, 180, 84)
		sketchDashes(c, theme.Black, sketchThin, way)
		at := way[len(way)-1]
		sketchPhoton(c, sketchAt{at[0] + 22, at[1]}, sketchAt{at[0] + 142, at[1] + 8}, 4, theme.Blue)
		sketchElectron(c, at)
	},
}

// sketchJunction is a diode: two kinds of a semiconductor that meet, from y on.
func sketchJunction(c canvas.Canvas, y int) {
	const wide, tall, down, px, left = 110, 58, 44, 40, -122
	sketchBox(c, left, float64(y), wide, tall, theme.BlueGreen)
	sketchBox(c, left+wide, float64(y), wide, tall, theme.White)
	sketchWord(c, "p", left+wide/2, y+down, px, canvas.SansBold)
	sketchWord(c, "n", left+wide+wide/2, y+down, px, canvas.SansBold)
}
