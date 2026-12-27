package paint

import (
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"

	"luminarium/internal/ui/theme"
)

// layeredDiode is a diode in three layers with its wires; the middle one has no free charge.
func layeredDiode(c canvas.Canvas, top, middle, foot float64) {
	const left, wide, thin = -110, 220, 34
	sketchBox(c, left, top, wide, thin, theme.Orange)
	sketchBox(c, left, top+thin, wide, middle, theme.White)
	sketchBox(c, left, top+thin+middle, wide, foot, theme.Glass)
}

// chipSketches are the detectors made of a solid.
var chipSketches = map[string]detectorSketch{
	"photoresistor": func(c canvas.Canvas) {
		c.Disc(0, 10, 112, theme.Black)
		c.Disc(0, 10, 107, theme.Rule)
		track := points{{-84, 40}}
		for i := range 8 {
			x := -70 + 20*float64(i)
			if i%2 == 0 {
				track = append(track, sketchAt{x, 62}, sketchAt{x, -42})
			} else {
				track = append(track, sketchAt{x, -42}, sketchAt{x, 62})
			}
		}
		track = append(track, sketchAt{84, 62}, sketchAt{84, 40})
		sketchLines(c, theme.Black, 15, track)
		sketchLines(c, theme.Orange, 8, track)
		sketchLines(c, theme.Black, sketchLine, points{{-84, 40}, {-84, 156}}, points{{84, 40}, {84, 156}})
		falling(c, -164, -50, -40, 0, 40)
		sketchElectron(c, sketchAt{-10, 14})
		sketchElectron(c, sketchAt{30, 34})
		sketchArrow(c, sketchAt{-160, 150}, sketchAt{-92, 150})
		sketchArrow(c, sketchAt{92, 150}, sketchAt{170, 150})
		stepped(c, 1, 84, -130)
		stepped(c, 2, -50, 84)
		stepped(c, 3, 150, 118)
	},
	"photodiode": func(c canvas.Canvas) {
		layeredDiode(c, -84, 96, 70)
		sketchPhoton(c, sketchAt{-60, -166}, sketchAt{-20, -20}, 5, theme.Photon)
		electron, left := sketchAt{34, 8}, sketchAt{8, -14}
		sketchElectron(c, electron)
		hole(c, left)
		sketchArrow(c, sketchAt{34, 26}, sketchAt{34, 70})
		sketchArrow(c, sketchAt{8, -32}, sketchAt{8, -76})
		sketchLines(c, theme.Black, sketchThin, points{{0, 116}, {0, 150}, {170, 150}, {170, -120}, {40, -120}, {40, -86}})
		sketchDot(c, sketchAt{170, 14}, 26, theme.Yellow)
		sketchArrow(c, sketchAt{170, 28}, sketchAt{170, -4})
		stepped(c, 1, -92, -128)
		stepped(c, 2, -28, 14)
		stepped(c, 3, 78, 40)
	},
	"avalanche": func(c canvas.Canvas) {
		layeredDiode(c, -112, 178, 50)
		sketchPhoton(c, sketchAt{-90, -168}, sketchAt{-44, -50}, 4, theme.Photon)
		hole(c, sketchAt{-54, -34})
		row := []sketchAt{{-16, -34}}
		for level := range 3 {
			y := float64(level)*40 + 6
			var next []sketchAt
			for _, from := range row {
				spread := 34 / math.Pow(2, float64(level))
				for _, side := range []float64{-1, 1} {
					to := sketchAt{from[0] + side*spread + 6, y}
					sketchLines(c, theme.Black, 3, points{from, to})
					next = append(next, to)
				}
			}
			for _, at := range row {
				sketchDot(c, at, 9, theme.Yellow)
			}
			row = next
		}
		for _, at := range row {
			sketchDot(c, at, 7, theme.Yellow)
		}
		sketchLines(c, theme.Black, sketchThin, points{{110, -96}, {156, -96}, {156, -30}}, points{{110, 128}, {156, 128}, {156, 60}})
		sketchWord(c, "−", 156, -4, 44, canvas.SansBold)
		sketchWord(c, "+", 156, 52, 44, canvas.SansBold)
		stepped(c, 1, -120, -132)
		stepped(c, 2, 182, 12)
		stepped(c, 3, -88, 60)
	},
	"single-photon": func(c canvas.Canvas) {
		const strikes, high, brink, low = -40, -70, -36, -8
		sketchLines(c, theme.Black, sketchThin, points{{-184, -120}, {-184, 14}, {190, 14}}, points{{-184, 44}, {-184, 146}, {190, 146}})
		sketchDashes(c, theme.Black, sketchFine, points{{-184, brink}, {190, brink}})
		up := points{{-184, high}, {strikes, high}, {strikes + 12, low}, {70, low}}
		for x := 74.; x <= 190; x += 4 {
			up = append(up, sketchAt{x, high + (low-high)*math.Exp(-(x-70)/24)})
		}
		sketchLines(c, theme.Blue, sketchBold, up)
		sketchLines(c, theme.Red, sketchBold, points{{-184, 140}, {strikes, 140}, {strikes + 10, 64}, {strikes + 22, 72}, {strikes + 48, 140}, {190, 140}})
		sketchPhoton(c, sketchAt{strikes - 60, -164}, sketchAt{strikes, -82}, 3, theme.Photon)
		stepped(c, 1, -140, high-24)
		stepped(c, 2, strikes+44, 72)
		stepped(c, 3, 100, -96)
	},
	"nanowire": func(c canvas.Canvas) {
		wire := points{{-190, 30}, {-130, 30}}
		for i := range 7 {
			y := 30 - 22*float64(i)
			if i%2 == 0 {
				wire = append(wire, sketchAt{-130, y}, sketchAt{130, y})
			} else {
				wire = append(wire, sketchAt{130, y}, sketchAt{-130, y})
			}
		}
		wire = append(wire, sketchAt{190, -102})
		sketchLines(c, theme.Black, 13, wire)
		sketchLines(c, theme.Glass, 7, wire)
		sketchLines(c, theme.Black, 13, points{{4, -36}, {52, -36}})
		sketchLines(c, theme.Red, 7, points{{4, -36}, {52, -36}})
		sketchPhoton(c, sketchAt{-36, -166}, sketchAt{26, -46}, 5, theme.Photon)
		line := points{{-180, 146}, {-60, 146}, {-50, 80}}
		for x := -46.; x <= 180; x += 4 {
			line = append(line, sketchAt{x, 146 - 66*math.Exp(-(x+50)/40)})
		}
		sketchLines(c, theme.Black, sketchThin, line)
		stepped(c, 1, -160, 58)
		stepped(c, 2, 66, -130)
		stepped(c, 3, -84, 92)
		stepped(c, 4, 60, 112)
	},
	"ccd": func(c canvas.Canvas) {
		const n, side, left, top = 4, 46, -112, -106
		counts := [n][n]int{{1, 2, 1, 0}, {2, 5, 3, 1}, {1, 4, 6, 2}, {0, 1, 2, 1}}
		for j, row := range counts {
			for i, many := range row {
				x, y := left+side*float64(i), top+side*float64(j)
				sketchBox(c, x, y, side, side, theme.Glass)
				for k := range many {
					const across, first, step = 3, 11, 12
					c.Disc(x+first+step*float64(k%across), y+first+4+step*1.4*float64(k/across), 4.5, theme.Black)
				}
			}
		}
		const low, tall = top + n*side + 20, 38
		for i := range n {
			x := left + side*float64(i)
			sketchPhoton(c, sketchAt{x - 2, -166}, sketchAt{x + side/2, top - 4}, 3, theme.Photon)
			sketchBox(c, x, low, side, tall, theme.Yellow)
			sketchArrow(c, sketchAt{x + side/2, low - 28}, sketchAt{x + side/2, low + 6})
		}
		const end = left + n*side
		sketchArrow(c, sketchAt{left + 12, low + tall/2}, sketchAt{end + 24, low + tall/2})
		edged(c, points{{end + 26, low - 8}, {end + 26, low + tall + 8}, {end + 76, low + tall/2}}, theme.White, sketchFine)
		sketchArrow(c, sketchAt{end + 76, low + tall/2}, sketchAt{end + 118, low + tall/2})
		stepped(c, 1, left-26, -142)
		stepped(c, 2, left-26, top+1.5*side)
		stepped(c, 3, left-26, low-12)
		stepped(c, 4, left-26, low+tall-4)
		stepped(c, 5, end+50, low-32)
	},
	"cmos": func(c canvas.Canvas) {
		const n, side, left, top = 3, 74, -134, -90
		for j := range n {
			for i := range n {
				x, y := left+side*float64(i), top+side*float64(j)
				sketchBox(c, x, y, side, side, theme.Glass)
				sketchBox(c, x+8, y+8, 42, 40, theme.Yellow)
				sketchBox(c, x+46, y+50, 20, 16, theme.Orange)
				for k := range (i+2*j)%4 + 1 {
					c.Disc(x+18+11*float64(k%3), y+20+13*float64(k/3), 4, theme.Black)
				}
			}
		}
		falling(c, -166, top+14, left+36, left+36+side, left+36+2*side)
		for i := range n {
			x := left + side*float64(i) + 60
			sketchLines(c, theme.Blue, sketchLine, points{{x, top + 60}, {x, 152}})
		}
		sketchLines(c, theme.Blue, sketchLine, points{{left + 57, 152}, {120, 152}})
		sketchArrow(c, sketchAt{120, 152}, sketchAt{186, 152})
		stepped(c, 1, left-28, -130)
		stepped(c, 2, left-28, top+28)
		stepped(c, 3, 116, top+58)
		stepped(c, 4, 152, 122)
	},
	"thermopile": func(c canvas.Canvas) {
		const pairs, apart, hot, cool = 4, 76, -40, 90
		sketchPlain(c, -170, hot-22, 330, 22, theme.Black)
		sketchBox(c, -170, cool, 330, 28, theme.Glass)
		for i := range pairs {
			x := -146 + apart*float64(i)
			for _, of := range []struct {
				line points
				col  color.Color
			}{{points{{x, cool}, {x + 26, hot}}, theme.Red}, {points{{x + 26, hot}, {x + apart, cool}}, theme.Blue}} {
				sketchLines(c, theme.Black, 14, of.line)
				sketchLines(c, of.col, 8, of.line)
			}
		}
		falling(c, -164, hot-28, -100, -20, 60)
		sketchLines(c, theme.Black, sketchThin, points{{-146, cool}, {-184, cool}, {-184, 150}, {-30, 150}}, points{{158, cool}, {184, cool}, {184, 150}, {30, 150}})
		sketchDot(c, sketchAt{0, 146}, 22, theme.Yellow)
		sketchWord(c, "V", 0, 156, 28, canvas.SansBold)
		stepped(c, 1, 118, -106)
		stepped(c, 2, 180, 62)
		stepped(c, 3, -156, 20)
		stepped(c, 4, 60, 134)
	},
	"bolometer": func(c canvas.Canvas) {
		sketchPlain(c, -96, -30, 192, 16, theme.Black)
		sketchBox(c, -10, -14, 20, 74, theme.Orange)
		sketchBox(c, -120, 60, 240, 40, theme.Glass)
		falling(c, -160, -36, -60, 0, 60)
		sketchLines(c, theme.Black, sketchThin, points{{-96, -22}, {-176, -22}, {-176, 146}, {-24, 146}}, points{{96, -22}, {176, -22}, {176, 146}, {24, 146}})
		sketchDot(c, sketchAt{0, 142}, 22, theme.Yellow)
		sketchWord(c, "Ω", 0, 152, 28, canvas.SansBold)
		sketchArrow(c, sketchAt{26, -4}, sketchAt{26, 54})
		stepped(c, 1, 104, -120)
		stepped(c, 2, -124, -50)
		stepped(c, 3, 62, 126)
		stepped(c, 4, 62, 26)
	},
	"microbolometer": func(c canvas.Canvas) {
		sketchBox(c, -120, 76, 200, 34, theme.Glass)
		sketchPlain(c, -120, 4, 200, 14, theme.Black)
		for _, x := range []float64{-114, 62} {
			sketchBox(c, x, 18, 12, 58, theme.Orange)
		}
		falling(c, -164, -4, -80, -20, 40)
		sketchLines(c, theme.Black, sketchThin, points{{-20, 110}, {-20, 148}})
		sketchArrow(c, sketchAt{-20, 148}, sketchAt{94, 148})
		const n, side, left, top = 5, 17, 106, -62
		for j := range n {
			for i := range n {
				col := theme.Blue
				if off := math.Hypot(float64(i)-2, float64(j)-2); off < 1 {
					col = theme.Red
				} else if off < 2 {
					col = theme.Yellow
				}
				sketchBox(c, left+side*float64(i), top+side*float64(j), side, side, col)
			}
		}
		stepped(c, 1, 80, -120)
		stepped(c, 2, -146, 10)
		stepped(c, 3, -146, 94)
		stepped(c, 4, 148, 46)
	},
	"motion": func(c canvas.Canvas) {
		sketchDot(c, sketchAt{-150, -112}, 17, theme.Red)
		edged(c, points{{-172, -90}, {-128, -90}, {-134, -10}, {-166, -10}}, theme.Red, sketchFine)
		sketchArrow(c, sketchAt{-170, 16}, sketchAt{-96, 16})
		edged(c, sketchArc(sketchAt{60, 60}, 104, 100, 260), theme.Glass, sketchThin)
		sketchPhoton(c, sketchAt{-118, -64}, sketchAt{-40, 6}, 4, theme.Photon)
		sketchPhoton(c, sketchAt{-118, -34}, sketchAt{-46, 40}, 4, theme.Photon)
		sketchLines(c, theme.Red, sketchFine, points{{-36, 14}, {78, 26}}, points{{-42, 50}, {78, 30}})
		sketchBox(c, 78, -4, 26, 62, theme.Yellow)
		sketchBox(c, 78, 62, 26, 62, theme.White)
		sketchWord(c, "+", 91, 38, 34, canvas.SansBold)
		sketchWord(c, "−", 91, 104, 34, canvas.SansBold)
		sketchLines(c, theme.Black, sketchThin, sketchCurve(116, 196, func(x float64) float64 { return -60 + 36*math.Sin((x-116)/80*2*math.Pi) }))
		stepped(c, 1, -104, -112)
		stepped(c, 2, -6, -46)
		stepped(c, 3, 91, -28)
		stepped(c, 4, 156, 4)
	},
	"aerial": func(c canvas.Canvas) {
		sketchLines(c, theme.Red, sketchBold, sketchWave(-196, -34, -40, 40, 2))
		sketchArrow(c, sketchAt{-140, 24}, sketchAt{-54, 24})
		sketchPlain(c, -8, -150, 16, 124, theme.Black)
		sketchPlain(c, -8, -14, 16, 124, theme.Black)
		sketchElectron(c, sketchAt{34, -60})
		sketchArrow(c, sketchAt{34, -80}, sketchAt{34, -136})
		sketchArrow(c, sketchAt{34, -40}, sketchAt{34, 64})
		sketchLines(c, theme.Black, sketchThin, points{{8, -28}, {96, -28}}, points{{8, -12}, {96, -12}})
		sketchBox(c, 92, -54, 72, 68, theme.Yellow)
		sketchLines(c, theme.Black, sketchThin, points{{128, 14}, {128, 60}})
		sketchLines(c, theme.Black, sketchThin, sketchWave(60, 196, 104, 40, 2))
		stepped(c, 1, -120, -104)
		stepped(c, 2, 66, -110)
		stepped(c, 3, 128, -82)
	},
}
