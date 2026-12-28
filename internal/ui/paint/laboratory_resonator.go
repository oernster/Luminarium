package paint

import (
	"fmt"
	"image"
	"image/color"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// resonatorPage draws waves that fit between two ends and the modes on a scale of frequency (FR-097).
func (s *sheet) resonatorPage(g layout.Experiment, page application.LaboratoryPage) {
	s.fitting(g.Drawing, page.Resonator)
	s.modes(g.Aside, page.Resonator)
	s.fittedWaves(page.Resonator.Waves, g.Table)
}

// cavity draws a wave of so many half waves that stands between two ends, both of its turns.
func (s *sheet) cavity(r image.Rectangle, halves int, wide float64, col color.Color) {
	const swing, edge, back, on, off, end, over = .42, 5, 4, 14, 10, 20, 6
	const whole = 2 // half waves to a turn
	middle, w := float64(r.Min.Y+r.Max.Y)/2, float64(r.Dx())
	// A wave of an odd number of half waves is a longer one cut off where it ends.
	turns := halves
	for _, way := range []float64{1, -1} {
		line := waving([2]float64{float64(r.Min.X), middle}, [2]float64{float64(r.Min.X) + whole*w, middle}, -way*swing*float64(r.Dy()), turns)
		line = line[:len(line)/whole+1]
		if way < 0 {
			s.Dashed(line, back, screens.Dashes{On: on, Off: off}, theme.Black)
			continue
		}
		screens.Strokes(s.Canvas, theme.Black, wide+edge, line)
		screens.Strokes(s.Canvas, col, wide, line)
	}
	for _, x := range []int{r.Min.X - end, r.Max.X} {
		s.Fill(image.Rect(x, r.Min.Y-over, x+end, r.Max.Y+over), theme.Black)
	}
}

// fitting shows the waves, each with how many halves it has, over the length between the ends.
func (s *sheet) fitting(r image.Rectangle, of application.ResonatorDrawing) {
	const (
		in, out, down            = 320, 60, 76
		lyingTall, lyingApart    = 92, 26
		standTall, standApart    = 72, 18
		lyingUnder, standUnder   = 36, 34
		wave, namesDown, toFrame = 8, 12, 34
		line, head, broad        = 4, 22, 11
		around, half, saysDown   = 14, 20, 13
		lyingFoot, standFoot     = 20, 16
	)
	s.drawing(r)
	const title = "Waves that fit"
	s.Label(title, r.Min.Add(image.Pt(boxIn, boxDown)), r.Dx(), atlas.KeyPx, canvas.SansBold, canvas.Start)
	drawn, tall, apart, under, foot := "drawn with few half waves", lyingTall, lyingApart, lyingUnder, lyingFoot
	if !s.g.Wide() {
		drawn, tall, apart, under, foot = "three modes, "+drawn, standTall, standApart, standUnder, standFoot
	}
	s.Label(drawn, image.Pt(r.Max.X-boxIn, r.Min.Y+boxDown), r.Dx()-boxIn-boxIn-s.WidthOf(title, atlas.KeyPx, canvas.SansBold), atlas.AxisPx, canvas.Sans, canvas.End)
	box := image.Rect(r.Min.X+in, r.Min.Y+down, r.Max.X-out, r.Min.Y+down+tall)
	for i, n := range of.Halves {
		s.cavity(box, n, wave, theme.Standing[i%len(theme.Standing)])
		s.Label(fmt.Sprintf("%d half waves", n), image.Pt(r.Min.X+boxIn, (box.Min.Y+box.Max.Y)/2+namesDown), in-toFrame-boxIn, atlas.AsidePx, canvas.SansBold, canvas.Start)
		box = box.Add(image.Pt(0, tall+apart))
	}
	y := box.Min.Y - apart + under
	a, b := float64(box.Min.X), float64(box.Max.X)
	s.Line(a, float64(y), b, float64(y), line, theme.Black)
	for _, v := range [][2]float64{{a, head}, {b, -head}} {
		s.Polygon(points{{v[0], float64(y)}, {v[0] + v[1], float64(y - broad)}, {v[0] + v[1], float64(y + broad)}}, theme.Black)
	}
	long := "length " + of.Long
	middle, wide := (box.Min.X+box.Max.X)/2, s.WidthOf(long, atlas.AsidePx, canvas.SansBold)/2+around
	s.Fill(image.Rect(middle-wide, y-half, middle+wide, y+half), theme.White)
	s.Say(long, image.Pt(middle, y+saysDown), atlas.AsidePx, canvas.SansBold, theme.Black, canvas.Middle)
	s.Label("A wave that fits whole half waves in is a mode.", image.Pt(r.Min.X+boxIn, r.Max.Y-foot), r.Dx()-boxIn, atlas.AxisPx, canvas.Sans, canvas.Start)
}

// modes shows them on the scale, how far apart the first two lie measured over them.
func (s *sheet) modes(r image.Rectangle, of application.ResonatorDrawing) {
	const (
		in, out               = 60, 70
		lyingTop, lyingFoot   = 166, 164
		standTop, standFoot   = 130, 112
		tick, figures, line   = 14, 52, 4
		wide, edge            = 5, 2
		axis, past            = 5, 16
		up, saysIn, saysDown  = 28, 20, 13
		acrossDown, wordsLast = 92, 20
	)
	s.drawing(r)
	s.Label("How far apart they lie", r.Min.Add(image.Pt(boxIn, boxDown)), r.Dx(), atlas.KeyPx, canvas.SansBold, canvas.Start)
	top, foot, across := r.Min.Y+lyingTop, r.Max.Y-lyingFoot, of.Brief
	if !s.g.Wide() {
		top, foot, across = r.Min.Y+standTop, r.Max.Y-standFoot, of.Across
	}
	x0, w := float64(r.Min.X+in), float64(r.Dx()-in-out)
	at := func(v float64) float64 { return x0 + of.Scale.Part(v)*w }
	for _, m := range of.Scale.Marks {
		x := at(m.At)
		s.Line(x, float64(foot), x, float64(foot+tick), line, theme.Black)
		s.Say(m.Says, image.Pt(int(x), foot+figures), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	for i, m := range of.Modes {
		col := theme.Others
		if i < 2 {
			col = theme.Apart
		}
		x, a, b := at(m), float64(top), float64(foot)
		edged(s.Canvas, points{{x - wide, a}, {x + wide, a}, {x + wide, b}, {x - wide, b}}, col, edge)
	}
	s.Line(x0-past, float64(foot), x0+w+past, float64(foot), axis, theme.Black)
	a, b, y := at(of.Modes[0]), at(of.Modes[1]), float64(top-up)
	s.Line(a, y, b, y, line, theme.Black)
	for _, x := range []float64{a, b} {
		s.Line(x, y-tick, x, y+tick, line, theme.Black)
	}
	s.Label(of.Apart, image.Pt(int(b)+saysIn, top-up+saysDown), r.Max.X-int(b)-saysIn, atlas.LabelPx, canvas.SansBold, canvas.Start)
	s.Label(across, image.Pt((r.Min.X+r.Max.X)/2, foot+acrossDown), r.Dx(), atlas.AxisPx, canvas.Sans, canvas.Middle)
	if s.g.Wide() {
		s.Label("Each line is a mode; the first two are red.", image.Pt(r.Min.X+boxIn, r.Max.Y-wordsLast), r.Dx(), atlas.AxisPx, canvas.Sans, canvas.Start)
	}
}

// fittedWaves is the table of a wave of light and a longer one.
func (s *sheet) fittedWaves(of []application.FittedWave, at atlas.Column) {
	const frequencyAt, step, apart = .72, 46, 22
	y := s.tabled("Two waves in the same box", at)
	mid, right := at.X+int(frequencyAt*float64(at.Room)), at.X+at.Room-tableIn
	s.Say("frequency", image.Pt(mid, y), atlas.AxisPx, canvas.Sans, theme.Black, canvas.End)
	s.Say("spacings in it", image.Pt(right, y), atlas.AxisPx, canvas.Sans, theme.Black, canvas.End)
	y += step
	for _, w := range of {
		name := s.Say(w.Name, image.Pt(at.X+tableIn, y), atlas.AxisPx, canvas.SansBold, theme.Black, canvas.Start)
		end := s.Say(w.Long, image.Pt(name+apart, y), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Start)
		s.Label(w.Frequency, image.Pt(mid, y), mid-end, atlas.AxisPx, canvas.Sans, canvas.End)
		s.Label(w.Spacings, image.Pt(right, y), right-mid, atlas.AxisPx, canvas.SansBold, canvas.End)
		y = s.ruledOff(at, y)
	}
}

// resonatorCard shows two waves between their ends.
func (s *sheet) resonatorCard(r image.Rectangle, halves []int) {
	const in, wide, down, apart, line = .12, .76, 6, 14, 7
	w := float64(r.Dx())
	x := r.Min.X + int(in*w)
	for i, box := range atlas.Grid(image.Rect(x, r.Min.Y+down, x+int(wide*w), r.Max.Y-down), 1, len(halves), apart) {
		s.cavity(box, halves[i], line, theme.Standing[i*2%len(theme.Standing)])
	}
}
