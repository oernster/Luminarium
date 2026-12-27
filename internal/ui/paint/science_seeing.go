package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"

	"luminarium/internal/ui/theme"
)

// polarisedSketches are of light that swings one way.
var polarisedSketches = map[string]principleSketch{
	"polarisation": func(c canvas.Canvas) {
		wave := sketchWave(-130, 100, 0, -50, 2)
		for i := 5; i < len(wave); i += 10 {
			c.Line(wave[i][0], 0, wave[i][0], wave[i][1], sketchFine, theme.Blue)
		}
		sketchLines(c, theme.Blue, sketchLine, wave)
		pointed(c, sketchAt{-136, 0}, sketchAt{138, 0}, sketchFine, sketchHead, theme.Black)
	},
	"malus": func(c canvas.Canvas) {
		// Half of the light passes the first, half of that one at 45 degrees to it.
		const whole = 16
		for i, x := range []float64{-134, -36, 62} {
			pointed(c, sketchAt{x, 0}, sketchAt{x + 72, 0}, whole/math.Pow(2, float64(i)), 26, theme.Orange)
		}
		for i, x := range []float64{-49, 49} {
			sketchBox(c, x-14, -60, 28, 120, theme.White)
			for y := -44.; y <= 44; y += 22 {
				if i == 0 {
					c.Line(x, y-7, x, y+7, sketchFine, theme.Black)
				} else {
					c.Line(x-7, y+7, x+7, y-7, sketchFine, theme.Black)
				}
			}
		}
	},
	"brewster": func(c canvas.Canvas) {
		// What is sent back and what goes on stand at a right angle.
		const long = 72
		brewster := math.Atan(1.5)
		sin, cos := math.Sincos(brewster)
		sketchGlass(c, 0)
		back, on := sketchAt{long * sin, -long * cos}, sketchAt{long * cos, long * sin}
		sketchRay(c, sketchAt{-long * sin, -long * cos}, sketchAt{0, 0}, theme.Comes)
		sketchRay(c, sketchAt{0, 0}, back, theme.Back)
		sketchRay(c, sketchAt{0, 0}, on, theme.GoesOn)
		const corner = .28
		sketchLines(c, theme.Black, sketchFine, points{
			{back[0] * corner, back[1] * corner}, {(back[0] + on[0]) * corner, (back[1] + on[1]) * corner}, {on[0] * corner, on[1] * corner},
		})
	},
	"birefringence": func(c canvas.Canvas) {
		const apart = 34
		edged(c, points{{-46, -60}, {62, -60}, {46, 60}, {-62, 60}}, theme.Glass, sketchFine)
		sketchLines(c, theme.Black, sketchBold, points{{-134, 14}, {-54, 14}})
		pointed(c, sketchAt{-54, 14}, sketchAt{134, 14}, sketchBold, sketchHead+4, theme.Red)
		sketchDashes(c, theme.Blue, sketchBold, points{{-54, 14}, {58, 14 - apart}})
		pointed(c, sketchAt{58, 14 - apart}, sketchAt{134, 14 - apart}, sketchBold, sketchHead+4, theme.Blue)
	},
	"liquid-crystal": func(c canvas.Canvas) {
		const half, quarter = 26, math.Pi / 2
		for _, x := range []float64{-128, 114} {
			sketchBox(c, x, -56, 14, 112, theme.Grey)
		}
		for i := range 6 { // each turned a little from the one before
			x := -85 + 34*float64(i)
			sin, cos := math.Sincos(quarter * float64(i) / 5)
			for _, w := range []struct {
				width float64
				col   color.Color
			}{{18, theme.Black}, {10, theme.Yellow}} {
				c.Line(x-half*sin, -half*cos, x+half*sin, half*cos, w.width, w.col)
			}
		}
	},
}

// sketchCone is how much one kind of cone answers to light along a sketch: a round top at mid.
func sketchCone(mid float64) points {
	const wide, high, foot = 34, 88, 59
	return sketchCurve(-106, 112, func(x float64) float64 { return high*math.Exp(-math.Pow((x-mid)/wide, 2)) - foot })
}

// seeingSketches are of the eye.
var seeingSketches = map[string]principleSketch{
	"day-night": func(c canvas.Canvas) {
		sketchSource(c, sketchAt{-70, 0}, 30, theme.Yellow)
		c.Fill(image.Rect(14, -60, 128, 60), theme.Black)
		c.Disc(66, 0, 34, theme.White)
		c.Disc(82, -10, 30, theme.Black)
	},
	"trichromacy": func(c canvas.Canvas) {
		sketchAxes(c)
		for _, k := range []struct {
			mid  float64
			name string
			hue  color.Color
		}{{-66, "S", theme.Blue}, {24, "M", theme.Green}, {62, "L", theme.Red}} {
			line := sketchCone(k.mid)
			sketchLines(c, theme.Black, sketchLine+4, line)
			sketchLines(c, k.hue, sketchLine, line)
			sketchWord(c, k.name, int(k.mid), -36, 32, canvas.SansBold)
		}
	},
	"metamerism": func(c canvas.Canvas) {
		for _, light := range []struct {
			y    float64
			bars map[float64]color.Color
		}{{-34, map[float64]color.Color{-54: theme.Yellow}}, {34, map[float64]color.Color{-76: theme.Green, -28: theme.Red}}} {
			sketchPlain(c, -130, light.y-24, 160, 48, theme.Black)
			for x, hue := range light.bars {
				sketchPlain(c, x, light.y-22, 12, 44, hue)
			}
			sketchArrow(c, sketchAt{40, light.y}, sketchAt{80, light.y})
			sketchDot(c, sketchAt{108, light.y}, 24, theme.Yellow)
		}
	},
	"additive": func(c canvas.Canvas) {
		const round, apart = 58, 72
		discs := []struct{ at, hue float64 }{{-apart, 0}, {0, 1}, {apart, 2}}
		c.Paint(image.Rect(-apart-round, -round, apart+round, round), func(x, y float64) (hue color.RGBA, lit bool) {
			var in [3]bool
			for i, d := range discs {
				in[i] = math.Hypot(x-d.at, y) <= round
			}
			switch in {
			case [3]bool{true, false, false}:
				return theme.Red, true
			case [3]bool{true, true, false}:
				return theme.Yellow, true
			case [3]bool{false, true, false}:
				return theme.Green, true
			case [3]bool{false, true, true}:
				return theme.BlueGreen, true
			case [3]bool{false, false, true}:
				return theme.Blue, true
			}
			return hue, false
		})
		for _, d := range discs {
			c.Ring(d.at, 0, round, sketchFine, theme.Black)
		}
	},
	"colour-temperature": func(c canvas.Canvas) {
		for i, hue := range []color.Color{theme.Red, theme.Orange, theme.Yellow, theme.White, theme.BlueGreen} {
			sketchDot(c, sketchAt{-104 + 52*float64(i), -24}, 22, hue)
		}
		pointed(c, sketchAt{-130, 34}, sketchAt{90, 34}, sketchLine, sketchHead+4, theme.Black)
		sketchWord(c, "K", 116, 50, 44, canvas.SansBold)
	},
	"colour-rendering": func(c canvas.Canvas) {
		// The same three things under a light of all colours and under one of a single colour.
		for _, lit := range []struct {
			x    float64
			lamp color.Color
			seen []color.Color
		}{{-70, theme.White, []color.Color{theme.Red, theme.Green, theme.Blue}}, {70, theme.Yellow, []color.Color{theme.Black, theme.Yellow, theme.Black}}} {
			sketchSource(c, sketchAt{lit.x, -30}, 15, lit.lamp)
			for i, hue := range lit.seen {
				sketchBox(c, lit.x-60+40*float64(i), 20, 40, 42, hue)
			}
		}
	},
	"flicker": func(c canvas.Canvas) {
		const on, off = -40, 34
		x, line := -132., points{{-132, off}}
		for _, w := range []float64{26, 20, 15, 10, 6} {
			line = append(line, sketchAt{x, on}, sketchAt{x + w, on}, sketchAt{x + w, off}, sketchAt{x + w + w, off})
			x += w + w
		}
		sketchLines(c, theme.Black, sketchThin, append(line, sketchAt{x, 0}))
		c.Line(x, 0, 134, 0, sketchBold+2, theme.Orange)
	},
}
