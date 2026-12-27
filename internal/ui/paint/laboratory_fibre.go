package paint

import (
	"image"
	"image/color"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// fibrePage draws the end of a fibre with its rays at their true angles and charts the widest that is
// kept in (FR-094). Where nothing is, it says so in place of the chart (FR-095).
func (s *sheet) fibrePage(g layout.Experiment, page application.LaboratoryPage) {
	of := page.Fibre
	s.fibreEnd(g.Drawing, of)
	if of.Not[0] != "" {
		s.notKept(g.Aside, of.Not)
		return
	}
	c := s.scales(g, page.Chart)
	if of.Note != "" {
		const line = 5
		edge := c.at([2]float64{of.Hatched, 0})[0]
		s.hatch(image.Rect(c.r.Min.X, c.r.Min.Y, int(edge), c.r.Max.Y))
		s.Line(edge, float64(c.r.Min.Y), edge, float64(c.r.Max.Y), line, theme.Black)
		c.keep(points{{edge, float64(c.r.Min.Y)}, {edge, float64(c.r.Max.Y)}})
		s.passage(of.Note, image.Pt(g.Note.X, g.Note.TitleY), g.Note.Room)
	}
	c.curves()
	c.names()
}

// notKept says that the fibre keeps no light in and what to do.
func (s *sheet) notKept(r image.Rectangle, words [2]string) {
	const edge, aside, title, down, mostPx, leastPx, px, step, most = 5, 30, 70, 136, 56, 44, atlas.SmallPx, 52, 4
	s.Panel(r, 0, edge, theme.Listed, theme.Black)
	room := r.Dx() - aside - aside
	s.Shrunk(words[0], image.Pt(r.Min.X+aside, r.Min.Y+title), room, canvas.SansBold, canvas.Start, mostPx, leastPx)
	s.Para(words[1], image.Pt(r.Min.X+aside, r.Min.Y+down), room, most, px, step)
}

// fibreBody is a fibre from its end on: where its middle line is, half as wide as its core is and how
// deep its cladding.
type fibreBody struct {
	end, right float64
	y          float64
	half, coat float64
}

// fibreEnd draws the end of the fibre with the rays that come to it.
func (s *sheet) fibreEnd(r image.Rectangle, of application.FibreDrawing) {
	const (
		endAt, half, coat, in = .34, 74, 90, 4
		edge, line            = 4, 3
		aside, over           = 20, 48
		namedIn, besideWall   = 40, 32
		wordsUp, two, up      = 62, 2, 110 // up is from the foot to the lowest that a ray may come from
		px                    = atlas.AxisPx
	)
	s.drawing(r)
	f := fibreBody{end: float64(r.Min.X) + endAt*float64(r.Dx()), right: float64(r.Max.X - in), y: float64(r.Min.Y+r.Max.Y) / 2, half: half, coat: coat}
	for _, y := range []float64{f.y - half - coat, f.y + half} {
		edged(s.Canvas, points{{f.end, y}, {f.right, y}, {f.right, y + coat}, {f.end, y + coat}}, theme.Rule, edge)
	}
	edged(s.Canvas, points{{f.end, f.y - half}, {f.right, f.y - half}, {f.right, f.y + half}, {f.end, f.y + half}}, theme.Glass, edge)
	s.Dashed(points{{float64(r.Min.X + aside), f.y}, {f.right, f.y}}, line, dotted, theme.Black)
	for i := len(of.Rays) - 1; i >= 0; i-- { // the one that stays in is drawn over the other
		// The one that stays in comes from above; so does one alone.
		s.intoTheFibre(f, of.Rays[i], i == 0, f.y-float64(r.Min.Y)-up)
	}
	right := r.Max.X - aside
	say := func(words string, x int, y float64, a canvas.Anchor) {
		s.Haloed(words, image.Pt(x, int(y)), px, canvas.SansBold, a)
	}
	say(of.Outside, r.Min.X+aside, float64(r.Min.Y+over), canvas.Start)
	say(of.Core, right, f.y-half+namedIn, canvas.End)
	if of.Not[0] == "" {
		say(of.Cladding, right, f.y+half+coat-besideWall, canvas.End)
	} else {
		say(of.Cladding, right, f.y-half-besideWall, canvas.End)
	}
	s.Para(of.Told, image.Pt(r.Min.X+aside, r.Max.Y-wordsUp), r.Dx()-aside-aside, two, px, toldStep)
}

// intoTheFibre follows a ray from outside until the wall lets it go or the fibre leaves the page.
func (s *sheet) intoTheFibre(f fibreBody, ray application.FibreRay, down bool, room float64) {
	const width, long, letterAt, beside, stop = 8, 330, .72, 46, 30
	col, dash := color.Color(theme.Orange), screens.Dashes{On: 26, Off: 14}
	if ray.Kept {
		col, dash = theme.Red, screens.Dashes{}
	}
	way := -1. // up
	if down {
		way = 1
	}
	at := [2]float64{f.end, f.y}
	reach := min(long, room/max(sine(float64(ray.Comes)), room/long))
	from := polar(at, reach, 2*upright-way*float64(ray.Comes))
	cased(s.Canvas, from, at, width, dash, col)
	letter := polar(at, reach*letterAt, 2*upright-way*float64(ray.Comes))
	defer s.tagged(polar(letter, beside, upright*way), ray.Tag)

	rises := sine(float64(ray.Inside)) / cosine(float64(ray.Inside))
	last := f.right - stop
	line := points{at}
	for {
		here := line[len(line)-1]
		x := here[0] + (f.half-(here[1]-f.y)*way)/rises
		if x >= last {
			line = append(line, [2]float64{last, here[1] + way*rises*(last-here[0])})
			break
		}
		line = append(line, [2]float64{x, f.y + way*f.half})
		if !ray.Kept {
			slope := sine(float64(ray.Beyond)) / cosine(float64(ray.Beyond))
			run := min(f.coat/slope, last-x)
			line = append(line, [2]float64{x + run, f.y + way*(f.half+run*slope)})
			break
		}
		way = -way
	}
	traced(s.Canvas, col, width, dash, true, line...)
}
