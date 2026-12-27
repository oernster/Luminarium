package paint

import (
	"image"
	"image/color"
	"maps"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/domain/laboratory"
	"luminarium/internal/ui/theme"
)

// An opticSketch is the drawing of one component, about its middle in a room of opticWide by
// opticTall. The numbers in one are places in that room. None is to scale (FR-090).
type opticSketch = func(c canvas.Canvas)

const opticWide, opticTall = 400, 200

// opticSketches are the drawings by the ID of their component.
var opticSketches = func() map[string]opticSketch {
	all := map[string]opticSketch{}
	for _, of := range []map[string]opticSketch{bendingOptics, layeredOptics, polarOptics, movingOptics} {
		maps.Copy(all, of)
	}
	return all
}()

// opticSketched draws the component with an ID in a box.
func (s *sheet) opticSketched(id string, r image.Rectangle) {
	draw := opticSketches[id]
	if draw == nil {
		s.Cut = append(s.Cut, "the drawing of "+id)
		return
	}
	s.component(draw, r)
}

// component draws one as large as its box lets it be.
func (s *sheet) component(draw opticSketch, r image.Rectangle) {
	k := min(float64(r.Dx())/opticWide, float64(r.Dy())/opticTall)
	draw(s.Within(k, r.Min.Add(r.Size().Div(2))))
}

// traced draws a way in a black edge, in dashes where they have a length, with the head of an arrow
// at its end where it has one.
func traced(c canvas.Canvas, col color.Color, width float64, d screens.Dashes, head bool, way ...[2]float64) {
	const edge, size, broad, headEdge, under = 6, 26, .5, 4, 16
	from, tip := way[max(0, len(way)-2)], way[len(way)-1]
	if long := math.Hypot(tip[0]-from[0], tip[1]-from[1]); head && long > under {
		// The line ends under the head, not past its tip.
		way = append(way[:len(way)-1:len(way)-1], [2]float64{tip[0] - (tip[0]-from[0])*under/long, tip[1] - (tip[1]-from[1])*under/long})
	}
	for _, v := range []struct {
		width float64
		col   color.Color
	}{{width + edge, theme.Black}, {width, col}} {
		if d.On > 0 {
			screens.Dashed(c, way, v.width, d, v.col)
		} else {
			screens.Strokes(c, v.col, v.width, way)
		}
	}
	if head {
		shape, _ := headed(from, tip, size, broad)
		edged(c, shape, col, headEdge)
	}
}

// The dashes that tell the rays of a drawing apart where their colours do.
var (
	longDashes  = screens.Dashes{On: 26, Off: 12}
	shortDashes = screens.Dashes{On: 10, Off: 12}
)

// beam is a ray on its way; beamTo ends in an arrow.
func beam(c canvas.Canvas, col color.Color, way ...[2]float64) {
	traced(c, col, sketchBold, screens.Dashes{}, false, way...)
}

func beamTo(c canvas.Canvas, col color.Color, way ...[2]float64) {
	traced(c, col, sketchBold, screens.Dashes{}, true, way...)
}

// backed is a mirror from a to b: a thick line with its back hatched towards side.
func backed(c canvas.Canvas, a, b, side sketchAt, marks int) {
	const line, mark = 8, 3
	for i := range marks {
		gone := (float64(i) + .5) / float64(marks)
		x, y := a[0]+(b[0]-a[0])*gone, a[1]+(b[1]-a[1])*gone
		c.Line(x, y, x+side[0], y+side[1], mark, theme.Black)
	}
	c.Line(a[0], a[1], b[0], b[1], line, theme.Black)
}

// focus is where rays meet.
func focus(c canvas.Canvas, at sketchAt) { sketchDot(c, at, 10, theme.Red) }

// gathered draws three level rays that bend at a line and go on through a focus.
func gathered(c canvas.Canvas, line, round, at float64) {
	const share, past = .62, 40
	for _, k := range []float64{-share, 0, share} {
		y := round * k
		beam(c, theme.Yellow, sketchAt{-opticWide / 2, y}, sketchAt{line, y}, sketchAt{at + past, -y * past / (at - line)})
	}
}

// bendingOptics send light another way.
var bendingOptics = map[string]opticSketch{
	"lens": opticLens,
	"fresnel": func(c canvas.Canvas) {
		const line, round, at, rings, back, deep = -40, 90, 144, 4, 14, 9
		half := points{}
		for i := rings; i > 0; i-- {
			half = append(half, sketchAt{line + back, -round / rings * float64(i)}, sketchAt{line + back + deep*float64(i), -round / rings * float64(i-1)})
		}
		shape := append(points{{line, -round}}, half...)
		for i := len(half) - 1; i >= 0; i-- {
			shape = append(shape, sketchAt{half[i][0], -half[i][1]})
		}
		gathered(c, line, round, at)
		edged(c, append(shape, sketchAt{line, round}), theme.Glass, sketchFine)
		focus(c, sketchAt{at, 0})
	},
	"prism": func(c canvas.Canvas) {
		const middle, foot, tall, down, end = -30, 88, 176, 46, 194
		half := tall / math.Sqrt(3)
		edged(c, points{{middle, foot - tall}, {middle + half, foot}, {middle - half, foot}}, theme.Glass, sketchFine)
		in := sketchAt{middle - half/2, foot - tall/2}
		beam(c, theme.White, sketchAt{-opticWide / 2, in[1] + down}, in)
		for i, of := range []struct {
			col  color.Color
			dash screens.Dashes
		}{{theme.Red, screens.Dashes{}}, {theme.Green, longDashes}, {theme.Violet, shortDashes}} {
			const aside, lower, slope, more = 4, 7, 34, 26
			k := float64(i)
			out := sketchAt{middle + half/2 + aside*k, foot - tall/2 + lower*k}
			traced(c, of.col, sketchLine, of.dash, false, in, out, sketchAt{end, out[1] + slope + more*k})
		}
	},
	"mirror": func(c canvas.Canvas) {
		const line, half, back, marks, normal, high, over = 64, 160, 24, 14, 3, 148, 6
		backed(c, sketchAt{-half, line}, sketchAt{half, line}, sketchAt{-back * 2 / 3, back}, marks)
		screens.Dashed(c, points{{0, line}, {0, line - high - over}}, normal, sketchDash, theme.Black)
		beam(c, theme.Yellow, sketchAt{-high, line - high}, sketchAt{0, line - over})
		beamTo(c, theme.Yellow, sketchAt{0, line - over}, sketchAt{high, line - high})
	},
	"curved": func(c canvas.Canvas) {
		const top, focal, round, parts, share, over = 120, 130, 92, 10, .8, 6
		at := func(k float64) sketchAt { y := round * k; return sketchAt{top - y*y/(4*focal), y} }
		var shape points
		for i := -parts; i <= parts; i++ {
			shape = append(shape, at(float64(i)/parts))
		}
		sketchLines(c, theme.Black, 12, shape)
		for _, k := range []float64{-share, share} {
			hit := at(k)
			beam(c, theme.Yellow, sketchAt{-opticWide / 2, hit[1]}, sketchAt{hit[0] - over, hit[1]}, sketchAt{top - focal, 0})
		}
		focus(c, sketchAt{top - focal, 0})
	},
	"retro": func(c canvas.Canvas) {
		const corner, long, back, marks, off = 90, 92, 24, 8, 42
		backed(c, sketchAt{corner - long, -long}, sketchAt{corner, 0}, sketchAt{back, -back / 3}, marks)
		backed(c, sketchAt{corner, 0}, sketchAt{corner - long, long}, sketchAt{back, back / 3}, marks)
		beamTo(c, theme.Yellow, sketchAt{-opticWide / 2, -off}, sketchAt{corner - off, -off}, sketchAt{corner - off, off}, sketchAt{-opticWide / 2, off})
	},
	"splitter": func(c canvas.Canvas) {
		const x, y, half, end = -20, 32, 60, 188
		sketchBox(c, x-half, y-half, half+half, half+half, theme.Glass)
		beamTo(c, theme.Yellow, sketchAt{-opticWide / 2, y}, sketchAt{end, y})
		beamTo(c, theme.Orange, sketchAt{x, y}, sketchAt{x, 6 - opticTall/2})
		c.Line(x-half, y+half, x+half, y-half, sketchBold, theme.Black)
	},
}

// opticLens gathers level rays.
func opticLens(c canvas.Canvas) {
	const line, round, deep, at, parts = -40, 92, 31, 144, 20
	var shape points
	for _, side := range []float64{1, -1} {
		for i := -parts; i <= parts; i++ {
			k := side * float64(i) / parts
			shape = append(shape, sketchAt{line + side*deep*(1-k*k), round * k})
		}
	}
	edged(c, shape, theme.Glass, sketchFine)
	gathered(c, line, round, at)
	focus(c, sketchAt{at, 0})
}

// layeredOptics work by thin layers and fine lines.
var layeredOptics = map[string]opticSketch{
	"dielectric": func(c canvas.Canvas) {
		const left, wide, top, deep, layers, step, up, sent = -170, 340, -24, 20, 6, 44, 70, 4
		for i := range layers {
			col := theme.Glass
			if i%2 == 1 {
				col = theme.White
			}
			sketchBox(c, left, top+deep*float64(i), wide, deep, col)
		}
		const in = -56
		beam(c, theme.Yellow, sketchAt{in - up, top - up}, sketchAt{in, top})
		at := func(i int) sketchAt { return sketchAt{in + step*float64(i), top + deep*float64(i)} }
		for i := range sent {
			out := sketchAt{at(i)[0] + deep*float64(i), top}
			if i > 0 {
				sketchLines(c, theme.Black, sketchFine, points{at(i - 1), at(i), out})
			}
			traced(c, theme.Yellow, sketchFine, screens.Dashes{}, true, out, sketchAt{out[0] + up, top - up})
		}
	},
	"coating": func(c canvas.Canvas) {
		const left, wide, top, film, glass, in, first, second = -180, 360, 4, 30, 62, -96, 16, 96
		const swing, turns, wave, over = 15, 2, 6, 6
		sketchBox(c, left, top, wide, film, theme.Yellow)
		sketchBox(c, left, top+film, wide, glass, theme.Glass)
		beamTo(c, theme.Blue, sketchAt{in, -opticTall / 2}, sketchAt{in, opticTall/2 - over})
		from, to := sketchAt{first, top - over}, sketchAt{first, over - opticTall/2}
		screens.Dashed(c, waving(from, to, swing, turns), wave, screens.Dashes{On: 14, Off: 8}, theme.Blue)
		sketchLines(c, theme.Red, wave, waving(sketchAt{second, from[1]}, sketchAt{second, to[1]}, -swing, turns))
	},
	"filter": func(c canvas.Canvas) {
		const middle, half, px, down, from, end, word = -16, 15, 32, 11, -88, 188, -148
		for i, of := range []struct {
			name string
			col  color.Color
		}{{"red", theme.Red}, {"green", theme.Green}, {"blue", theme.Blue}} {
			y := 64 * float64(i-1)
			sketchWord(c, of.name, word, int(y)+down, px, canvas.Sans)
			beamTo(c, of.col, sketchAt{from, y}, sketchAt{middle - half - 2, y})
			if of.name == "green" {
				beamTo(c, of.col, sketchAt{middle + half, y}, sketchAt{end, y})
			}
		}
		sketchBox(c, middle-half, 2-opticTall/2, half+half, opticTall-4, theme.Green)
	},
	"grating": func(c canvas.Canvas) {
		const x, long, marks, end, half = -56, 190, 11, 170, 7
		beam(c, theme.White, sketchAt{-opticWide / 2, 0}, sketchAt{x, 0})
		for _, of := range []struct {
			col   color.Color
			angle float64
			dash  screens.Dashes
		}{{theme.Blue, 15.66, shortDashes}, {theme.Red, 22.95, screens.Dashes{}}} {
			for _, side := range []float64{1, -1} {
				traced(c, of.col, sketchLine, of.dash, false, sketchAt{x, 0}, polar(sketchAt{x, 0}, long, side*of.angle))
			}
		}
		beam(c, theme.White, sketchAt{x, 0}, sketchAt{end, 0})
		const each = float64(opticTall) / marks
		for i := range marks {
			sketchPlain(c, x-half, each*float64(i)+3-opticTall/2, half+half, each-7, theme.Black)
		}
	},
	"etalon": func(c canvas.Canvas) {
		const a, b, half, drop, turns, end, beside, top = -72, 72, 9, 26, 6, 184, .8, -64
		for _, x := range []float64{a, b} {
			sketchBox(c, x-half, 4-opticTall/2, half+half, opticTall-8, theme.Grey)
		}
		way := points{{-opticWide / 2, top - drop}}
		for i := range turns {
			x := float64(a)
			if i%2 == 1 {
				x = b
			}
			way = append(way, sketchAt{x, top + drop*float64(i)})
		}
		beam(c, theme.Yellow, way...)
		for i := 2; i < len(way); i += 2 {
			beamTo(c, theme.Yellow, way[i], sketchAt{end, way[i][1] + drop*beside})
		}
	},
	"crystal": func(c canvas.Canvas) {
		const step, round, across, down, turn = 40, 13, 10, 5, 5
		for i := range across {
			for j := range down {
				if j == down/2 && i <= turn || i == turn && j <= down/2 {
					continue
				}
				sketchDot(c, sketchAt{step*float64(i) - step*(across-1)/2, step * float64(j-down/2)}, round, theme.Glass)
			}
		}
		const x = step*turn - step*(across-1)/2.
		beamTo(c, theme.Yellow, sketchAt{-opticWide / 2, 0}, sketchAt{x, 0}, sketchAt{x, 4 - opticTall/2})
	},
	"metasurface": func(c canvas.Canvas) {
		const x, shapes, tall, at, spread, waves, first, apart = -60, 13, 11, 130, 28, 4, 60, 34
		for i := range waves {
			from := -190 + apart*float64(i)
			sketchLines(c, theme.Blue, sketchLine, points{{from, -88}, {from, 88}})
			sketchLines(c, theme.Blue, sketchLine, arc(sketchAt{at, 0}, first+apart*float64(i), 2*upright-spread, 2*upright+spread))
		}
		sketchBox(c, x-10, -94, 10, 188, theme.Glass)
		for i := range shapes {
			// The middle holds the wave back the most; past a whole wave it starts anew.
			const least, more, whole = 7, 26, .9
			off := math.Abs(float64(i - shapes/2))
			late := math.Mod(shapes-off*off/shapes*2, whole*shapes/2) / shapes
			sketchPlain(c, x, 14*(float64(i)-shapes/2)-tall/2, least+more*late, tall, theme.Black)
		}
		focus(c, sketchAt{at, 0})
	},
}

// throughAPlate draws the dashed way of a light through something, with the direction it vibrates in
// before and after it.
func throughAPlate(c canvas.Canvas, before, after laboratory.Degrees) {
	const at, long, dash = 146, 60, 4
	screens.Dashed(c, points{{-opticWide / 2, 0}, {opticWide / 2, 0}}, dash, fine, theme.Grey)
	vibrating(c, sketchAt{-at, 0}, long, before, theme.Red, sketchLine)
	vibrating(c, sketchAt{at, 0}, long, after, theme.Red, sketchLine)
}

// polarOptics choose or turn the direction that light vibrates in or guide it.
var polarOptics = map[string]opticSketch{
	"polariser": func(c canvas.Canvas) {
		const at, long, ways, round = 138, 54, 4, 70
		screens.Dashed(c, points{{-opticWide / 2, 0}, {opticWide / 2, 0}}, sketchFine, fine, theme.Grey)
		for k := range ways {
			vibrating(c, sketchAt{-at, 0}, long, laboratory.Degrees(2*upright*k/ways), theme.Yellow, sketchLine)
		}
		passing(c, sketchAt{0, 0}, round, 0, theme.Glass)
		vibrating(c, sketchAt{at, 0}, long, 0, theme.Red, sketchLine)
	},
	"waveplate": func(c canvas.Canvas) {
		const half, tall, turn = 34, 172, 45
		throughAPlate(c, turn, -turn)
		sketchBox(c, -half, -tall/2, half+half, tall, theme.Glass)
		sketchDashes(c, theme.Black, sketchFine, points{{0, -tall / 2}, {0, tall / 2}})
	},
	"electro": func(c canvas.Canvas) {
		const half, tall, strip, turn, wire, px = 78, 84, 14, 60, 88, 44
		throughAPlate(c, 0, turn)
		sketchLines(c, theme.Black, sketchThin, points{{0, -tall/2 - strip}, {0, -wire}, {half, -wire}}, points{{0, tall/2 + strip}, {0, wire}, {half, wire}})
		sketchBox(c, -half, -tall/2, half+half, tall, theme.Glass)
		sketchPlain(c, -half, -tall/2-strip, half+half, strip, theme.Black)
		sketchPlain(c, -half, tall/2, half+half, strip, theme.Black)
		sketchWord(c, "+", half+20, 14-wire, px, canvas.SansBold)
		sketchWord(c, "−", half+20, wire+6, px, canvas.SansBold)
	},
	"fibre": opticFibre,
	"chip": func(c canvas.Canvas) {
		const guide, arm, in, out = 7, 46, -76, 84
		sketchBox(c, -180, -88, 360, 176, theme.Glass)
		way := func(side float64) points {
			return points{{-150, 0}, {in, 0}, {in + 40, side * arm}, {out - 40, side * arm}, {out, 0}, {150, 0}}
		}
		beam(c, theme.White, way(1)...)
		beam(c, theme.White, way(-1)...)
		sketchLines(c, theme.White, guide, way(1))
		sketchBox(c, -160, -20, 52, 40, theme.Yellow)
		sketchBox(c, -28, -arm-15, 64, 30, theme.Orange)
		sketchBox(c, 108, -20, 52, 40, theme.Black)
	},
}

// opticFibre shows light that keeps to the core of a fibre.
func opticFibre(c canvas.Canvas) {
	const core, clad, first, step = 36, 76, -160, 80
	sketchBox(c, 2-opticWide/2, -clad, opticWide-4, clad+clad, theme.Rule)
	sketchBox(c, 2-opticWide/2, -core, opticWide-4, core+core, theme.Glass)
	const over = 5 // half the ray's width stays in the core
	beamTo(c, theme.Red, sketchAt{-opticWide / 2, 0}, sketchAt{first, over - core}, sketchAt{first + step, core - over}, sketchAt{first + 2*step, over - core}, sketchAt{first + 3*step, core - over}, sketchAt{first + 4*step, over - core}, sketchAt{188, -8})
}
