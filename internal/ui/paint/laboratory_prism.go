package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// lean is how far each long side of the prism leans from upright, so also how far its normal lies
// from the level.
const lean = float64(laboratory.Apex) / 2

// prismPage draws the path of each colour through a prism with the fan of them beside it (FR-078).
func (s *sheet) prismPage(g layout.Experiment, page application.LaboratoryPage) {
	const apart = 16
	of := page.Prism
	s.prism(g.Drawing, of)
	s.fan(g.Aside, of)
	var glasses []atlas.Button
	for _, v := range of.Glasses {
		glasses = append(glasses, atlas.Button{Label: v.Name, Act: ChooseGlass, At: v.At, On: v.On})
	}
	s.Pressed(atlas.Grid(g.Glasses, len(glasses), 1, apart), glasses...)
	s.spreads(g.Table, of)
}

// prism draws it at its true angles, both sides with their normals.
func (s *sheet) prism(r image.Rectangle, of application.PrismDrawing) {
	const (
		line, normal, ray, white   = 6, 4, 4, 8
		aside, titleDown, footUp   = 20, 46, 24
		overFoot                   = 72
		arcAt, words, letter       = .62, 16, 6
		nameUp, apexDown, onNormal = 20, 86, 14
	)
	// A tall page has a narrower drawing.
	side, right, foot, normals, tail, came, goes := 420., 30., 80., .42, .75, .86, 1.
	if !s.g.Wide() {
		side, right, foot, normals, came, goes = 370, 0, 130, .4, .66, .7
	}
	s.drawing(r)
	x, y := float64(r.Min.X+r.Max.X)/2-right, float64(r.Max.Y)-foot
	at := func(u, v float64) [2]float64 { return [2]float64{x + u*side, y - v*side} }
	tall := math.Sqrt(3) / 2 // of a side of 1
	edged(s.Canvas, points{at(0, tall), at(-.5, 0), at(.5, 0)}, theme.Glass, line)
	enters, leaves := at(-.25, tall/2), at(.25, tall/2)
	for _, n := range []struct {
		at  [2]float64
		out float64
	}{{enters, 180 - lean}, {leaves, lean}} {
		s.Dashed(points{polar(n.at, side*normals, n.out), polar(n.at, side*normals*tail, n.out+180)}, normal, fine, theme.Black)
	}
	comes := 180 - lean + float64(of.Comes)
	cased(s.Canvas, polar(enters, side*came, comes), enters, white, screens.Dashes{}, theme.White)
	out := side * goes
	for _, v := range of.Rays { // all of them end over the words at the foot
		out = math.Min(out, (float64(r.Max.Y-overFoot)-leaves[1])/sine(float64(v.Leaves)-lean))
	}
	for _, v := range of.Rays {
		up := math.Tan((float64(v.Inside) - lean) * math.Pi / 180) // how steeply the ray rises inside
		u := (tall/2 - up/4) / (2*tall + up)
		hit := at(u, tall-2*tall*u)
		colour := theme.Named(v.Colour)
		screens.Strokes(s.Canvas, colour, ray, points{enters, hit})
		screens.Strokes(s.Canvas, colour, ray+1, points{hit, polar(hit, out, lean-float64(v.Leaves))})
	}
	round := side * normals * arcAt
	s.stroke(arc(enters, round, 180-lean, comes), ray+1)
	q := polar(enters, round+words, 180-lean+float64(of.Comes)/2)
	s.Haloed(of.Enters, image.Pt(int(q[0]), int(q[1])+12), namePx, canvas.SansBold, canvas.End)
	s.stroke(arc(leaves, round, lean, lean-float64(of.Rays[len(of.Rays)-1].Leaves)), ray+1)
	q = polar(leaves, round+words+2, letter)
	s.Say("e", image.Pt(int(q[0]), int(q[1])+12), namePx, canvas.SansBold, theme.Black, canvas.Start)
	middle := (r.Min.X + r.Max.X) / 2
	s.Label(of.Leaves, image.Pt(middle, r.Max.Y-footUp), r.Dx()-aside, toldPx, canvas.Sans, canvas.Middle)
	s.Say(of.Name, image.Pt(int(x), int(y)-nameUp), atlas.SmallPx, canvas.SansBold, theme.Black, canvas.Middle)
	s.Say("At its true angles", image.Pt(r.Min.X+aside, r.Min.Y+titleDown), toldPx, canvas.SansBold, theme.Black, canvas.Start)
	q = polar(leaves, side*normals, lean)
	s.Say("normal", image.Pt(int(q[0])+aside/2, int(q[1])+letter), atlas.AppNamePx, canvas.Sans, theme.Black, canvas.Start)
	q = polar(enters, side*normals, 180-lean)
	s.Say("normal", image.Pt(int(q[0]), int(q[1])-onNormal), atlas.AppNamePx, canvas.Sans, theme.Black, canvas.Middle)
	top := at(0, tall)
	s.Say(of.Apex, image.Pt(int(top[0]), int(top[1])+apexDown), atlas.LeastPx, canvas.Sans, theme.Black, canvas.Middle)
}

// fan draws the colours that leave the prism, each turned from the red so many times as far as it
// is. The red goes its true way.
func (s *sheet) fan(r image.Rectangle, of application.PrismDrawing) {
	const (
		aside, titleDown, footUp = 20, 46, 24
		startX, words, overFoot  = 24, 274, 64
		casing, line, thin, own  = 13, 8, 3, 4
		drop, first, last, gapTo = 12, 116, 80, 6
		room                     = words - 6
	)
	startY, toWords, gap := 66, 110, 46
	if !s.g.Wide() {
		startY, toWords, gap = 90, 90, 50
	}
	s.drawing(r)
	s.Label(of.Fan, image.Pt(r.Min.X+aside, r.Min.Y+titleDown), r.Dx()-aside, toldPx, canvas.SansBold, canvas.Start)
	from := [2]float64{float64(r.Min.X + startX), float64(r.Min.Y + startY)}
	wordsX := r.Max.X - words
	red := float64(of.Rays[0].Leaves)
	slope := func(v application.PrismRay) float64 {
		leaves := float64(v.Leaves)
		return math.Tan((leaves - lean + float64(of.Larger-1)*(leaves-red)) * math.Pi / 180)
	}
	steepest := math.Max(slope(of.Rays[len(of.Rays)-1]), slope(of.Own))
	reach := math.Min(float64(wordsX-toWords)-from[0], float64(r.Dy()-startY-overFoot)/steepest)
	end := func(v application.PrismRay) [2]float64 { return [2]float64{from[0] + reach, from[1] + slope(v)*reach} }
	var ends []float64
	for _, v := range of.Rays {
		ends = append(ends, end(v)[1])
	}
	lines := spaced(ends, float64(r.Min.Y+first), float64(r.Max.Y-last), float64(gap))
	for i, v := range of.Rays {
		to := end(v)
		s.stroke(points{from, to}, casing)
		screens.Strokes(s.Canvas, theme.Named(v.Colour), line, points{from, to})
		s.Line(to[0]+gapTo, to[1], float64(wordsX-gapTo-4), lines[i], thin, theme.Black)
		s.Label(v.Says, image.Pt(wordsX, int(lines[i])+drop), room, toldPx, canvas.Sans, canvas.Start)
	}
	s.Dashed(points{from, end(of.Own)}, own, screens.Dashes{On: 12, Off: 10}, theme.Black)
	s.Label(of.Dashed, image.Pt(r.Min.X+aside, r.Max.Y-footUp), r.Dx()-aside, toldPx, canvas.Sans, canvas.Start)
}

// spaced are heights as near to those wanted as so much space between them allows, from one height
// to another.
func spaced(wanted []float64, low, high, apart float64) []float64 {
	out := make([]float64, len(wanted))
	for i, y := range wanted {
		if out[i] = math.Max(y, low); i > 0 {
			out[i] = math.Max(y, out[i-1]+apart)
		}
	}
	for i := len(out) - 1; i >= 0; i-- {
		out[i] = math.Min(out[i], high)
		high = out[i] - apart
	}
	return out
}

// spreads draws how far each glass spreads the same colours.
func (s *sheet) spreads(at atlas.Column, of application.PrismDrawing) {
	const (
		bar, first, step, drop  = 52, 70, 56, 36
		inside, kind, from, end = 8, 170, 400, 180
		over, tall, edge, apart = 4, 38, 3, 14
	)
	s.Barred(image.Rect(at.X, at.TitleY, at.X+at.Room, at.TitleY+bar), of.SpreadName)
	most := 0.
	for _, v := range of.Spread {
		most = math.Max(most, float64(v.Degrees))
	}
	y := at.TitleY + first
	for _, v := range of.Spread {
		s.Label(v.Name, image.Pt(at.X+inside, y+drop), kind-inside, namePx, canvas.SansBold, canvas.Start)
		s.Label(v.Kind, image.Pt(at.X+kind, y+drop), from-kind, toldPx, canvas.Sans, canvas.Start)
		fill := theme.Rule
		if v.On {
			fill = theme.Black
		}
		box := screens.Rect(at.X+from, y+over, int(float64(v.Degrees)/most*float64(at.Room-from-end)), tall)
		s.Panel(box, 0, edge, fill, theme.Black)
		s.Label(v.Says, image.Pt(box.Max.X+apart, y+drop), end-apart, namePx, canvas.SansBold, canvas.Start)
		y += step
	}
}
