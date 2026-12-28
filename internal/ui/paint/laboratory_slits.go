package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// slitsPage draws light at a wall with one slit or two as seen from above, the shades it leaves on
// the screen and the chart of them (FR-092).
func (s *sheet) slitsPage(g layout.Experiment, page application.LaboratoryPage) {
	of := page.Slits
	s.atTheWall(g.Drawing, of)
	s.Label(of.Told, image.Pt(g.Title.X, g.Title.TitleY), g.Title.Room, atlas.AxisPx, canvas.SansBold, canvas.Start)
	s.shades(g.Aside, of.Shades)
	s.chart(g, page.Chart)
	x, y := g.Note.X, g.Note.TitleY
	for _, note := range of.Notes {
		const apart, step = 40, 44
		if end := g.Note.X + g.Note.Room; x > g.Note.X && x+s.WidthOf(note, atlas.AxisPx, canvas.Sans) > end {
			x, y = g.Note.X, y+step
		}
		x = s.Label(note, image.Pt(x, y), g.Note.X+g.Note.Room-x, atlas.AxisPx, canvas.Sans, canvas.Start) + apart
	}
}

// shades are the light on the screen as greys, stronger than they are so that the faint lines show.
func (s *sheet) shades(r image.Rectangle, of []float64) {
	const stronger, edge = .4, 4
	at := func(i int) int { return r.Min.X + r.Dx()*i/len(of) }
	for i, share := range of {
		s.Fill(image.Rect(at(i), r.Min.Y, at(i+1), r.Max.Y), theme.Shade(math.Pow(share, stronger)))
	}
	framed(s.Canvas, r, edge)
}

// atTheWall draws the waves before the slits and behind them. The slits stand far wider than they are.
func (s *sheet) atTheWall(r image.Rectangle, of application.SlitsDrawing) {
	const (
		wallAt, middleAt, farIn  = .42, .52, 60 // the first two of the width and the height
		waves, first, apart      = 6, 40, 38
		over, under              = 54, 18
		gap, off, half           = 26, 40, 9
		inner, spread            = 50, 36 // of the arcs: the least and the angle to each side
		wave, bent, edge, screen = 6, 5, 4, 8
		aside, words, px         = 20, 40, atlas.AppNamePx
	)
	s.drawing(r)
	x, top, foot := float64(r.Min.X), float64(r.Min.Y+over), float64(r.Max.Y-under)
	wall, y := x+wallAt*float64(r.Dx()), float64(r.Min.Y)+middleAt*float64(r.Dy())
	far := float64(r.Max.X - farIn)
	for i := range waves {
		at := x + first + apart*float64(i)
		s.Line(at, top, at, foot, wave, theme.Wave)
	}
	holes := []float64{y}
	if of.Two {
		holes = []float64{y - off, y + off}
	}
	open := image.Rect(int(wall), int(top), int(far)-screen, int(foot))
	from := top
	for _, hole := range holes {
		for round := float64(inner); round < float64(r.Dx()); round += apart {
			for _, line := range inside(arc([2]float64{wall + half, hole}, round, -spread, spread), open) {
				screens.Strokes(s.Canvas, theme.Wave, bent, line)
			}
		}
		s.Fill(image.Rect(int(wall)-half, int(from), int(wall)+half, int(hole-gap/2)), theme.Black)
		from = hole + gap/2
	}
	s.Fill(image.Rect(int(wall)-half, int(from), int(wall)+half, int(foot)), theme.Black)
	edged(s.Canvas, points{{far - screen, top}, {far + screen, top}, {far + screen, foot}, {far - screen, foot}}, theme.Lamp, edge)
	line := r.Min.Y + words
	s.Say(of.Comes, image.Pt(r.Min.X+aside, line), px, canvas.Sans, theme.Black, canvas.Start)
	s.Say(of.Wall, image.Pt(int(wall), line), px, canvas.SansBold, theme.Black, canvas.Middle)
	s.Say(of.Far, image.Pt(r.Max.X-aside, line), px, canvas.Sans, theme.Black, canvas.End)
}

// inside are the pieces of a line whose points are in r.
func inside(line points, r image.Rectangle) (out []points) {
	var piece points
	for _, p := range line {
		if image.Pt(int(p[0]), int(p[1])).In(r) {
			piece = append(piece, p)
			continue
		}
		if len(piece) > 1 {
			out = append(out, piece)
		}
		piece = nil
	}
	if len(piece) > 1 {
		out = append(out, piece)
	}
	return out
}

// slitsCard shows the light of two slits under that of one.
func (s *sheet) slitsCard(r image.Rectangle, of []application.Curve, reach float64) {
	const foot, headroom, line, other, edge = 6, 20, 7, 6, 5
	for _, c := range of {
		var way points
		for _, p := range c.Points {
			way = append(way, [2]float64{float64(r.Min.X) + (p[0]/reach+1)/2*float64(r.Dx()), float64(r.Max.Y-foot) - p[1]*float64(r.Dy()-headroom)})
		}
		if c.Stroke == application.Faint {
			s.Dashed(way, other, fine, theme.Grey)
		} else {
			screens.Strokes(s.Canvas, theme.Wave, line, way)
		}
	}
	y := float64(r.Max.Y - foot)
	s.stroke(points{{float64(r.Min.X), y}, {float64(r.Max.X), y}}, edge)
}

// passing is a polariser seen face on: its lines show the direction that it passes, so many degrees
// from upright.
func passing(c canvas.Canvas, at [2]float64, round float64, turn laboratory.Degrees, col color.Color) {
	const edge, line, lines, apart, in = 6, 4, 3, 3.8, 10
	c.Disc(at[0], at[1], round+edge/2, theme.Black)
	c.Disc(at[0], at[1], round-edge/2, col)
	along := upright - float64(turn)
	for k := -lines; k <= lines; k++ {
		off := round * float64(k) / apart
		mid, long := polar(at, off, along+upright), math.Sqrt(round*round-off*off)-in
		a, b := polar(mid, long, along), polar(mid, -long, along)
		c.Line(a[0], a[1], b[0], b[1], line, theme.Black)
	}
}

// vibrating is the direction that light vibrates in, so many degrees from upright: an arrow each way.
// One too short for its heads is not drawn.
func vibrating(c canvas.Canvas, at [2]float64, long float64, turn laboratory.Degrees, col color.Color, width float64) {
	const least = 14
	if long < least {
		return
	}
	for _, way := range []float64{long, -long} {
		traced(c, col, width, screens.Dashes{}, true, at, polar(at, way, upright-float64(turn)))
	}
}

// polarisersPage draws both kinds of light at their polarisers and charts what passes (FR-093).
func (s *sheet) polarisersPage(g layout.Experiment, page application.LaboratoryPage) {
	const over, under = 166, 140 // the rows from the top and from the foot
	of, r := page.Polarisers, g.Drawing
	s.drawing(r)
	s.throughPolarisers(r, r.Min.Y+over, of.One, of)
	s.throughPolarisers(r, r.Max.Y-under, of.Both, of)
	s.chart(g, page.Chart)
	s.passage(of.Note, image.Pt(g.Note.X, g.Note.TitleY), g.Note.Room)
}

// throughPolarisers draws one row: the light, what it goes through and what is left of it. The arrows
// are as long as the light vibrates wide, so their squares are its share.
func (s *sheet) throughPolarisers(r image.Rectangle, y int, row application.Passing, of application.PolarisersDrawing) {
	const (
		round, long, width    = 84, 66, 6
		nameUp, down, aside   = 128, 120, 20
		dash, past, all, name = 5, 30, 1., atlas.KeyPx
	)
	at := func(share float64) [2]float64 {
		return [2]float64{float64(r.Min.X) + share*float64(r.Dx()), float64(y)}
	}
	from, first, half, second, end := at(.12), at(.34), at(.56), at(.76), at(.93)
	say := func(at [2]float64, words string, px int, st canvas.Style) {
		s.Say(words, image.Pt(int(at[0]), y+down), px, st, theme.Black, canvas.Middle)
	}
	s.Label(row.Name, image.Pt(r.Min.X+aside, y-nameUp), r.Dx()-aside-aside, name, canvas.SansBold, canvas.Start)
	s.Dashed(points{from, {end[0] + past, end[1]}}, dash, fine, theme.Grey)
	say(from, of.Arrives, name, canvas.SansBold)
	if row.Halve {
		const ways = 4 // of light that vibrates in all of them
		for k := range ways {
			vibrating(s.Canvas, from, long, laboratory.Degrees(2*upright*k/ways), theme.Yellow, width)
		}
		passing(s.Canvas, first, round, 0, theme.White)
		vibrating(s.Canvas, half, long*math.Sqrt(all/2), 0, theme.Red, width)
		say(first, of.Upright, atlas.AxisPx, canvas.Sans)
		say(half, of.Halved, name, canvas.SansBold)
	} else {
		vibrating(s.Canvas, from, long, 0, theme.Red, width)
	}
	passing(s.Canvas, second, round, of.Turn, theme.Glass)
	vibrating(s.Canvas, end, long*math.Sqrt(row.Share), of.Turn, theme.Red, width)
	say(second, of.Turned, atlas.AxisPx, canvas.Sans)
	say(end, row.Says, name, canvas.SansBold)
}

// polarisersCard shows two sheets, one turned against the other.
func (s *sheet) polarisersCard(r image.Rectangle, turn laboratory.Degrees) {
	const tall, wide, dash, left, right = .46, .17, 5, .28, .72 // the sheets clear of one another
	round, y := min(float64(r.Dy())*tall, float64(r.Dx())*wide), float64(r.Min.Y+r.Max.Y)/2
	at := func(share float64) [2]float64 { return [2]float64{float64(r.Min.X) + share*float64(r.Dx()), y} }
	s.Dashed(points{at(0), at(1)}, dash, fine, theme.Grey)
	passing(s.Canvas, at(left), round, 0, theme.White)
	passing(s.Canvas, at(right), round, turn, theme.Glass)
}
