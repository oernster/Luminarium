package paint

import (
	"image"
	"image/color"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// What the boxes of the two youngest experiments share: how far their words stand in and down.
const boxIn, boxDown = 24, 46

// ledPage draws the gap of a semiconductor with the photon that crosses it and where its light lies
// on the spectrum (FR-096).
func (s *sheet) ledPage(g layout.Experiment, page application.LaboratoryPage) {
	s.ledBands(g.Drawing, page.LED)
	s.ledLight(g.Aside, page.LED)
	s.gaps(page.LED.Materials, g.Table)
}

// gapAt is where a drawing of two bands has the edges of the gap and the tip of its photon.
type gapAt struct{ high, low, middle, tip float64 }

// bands draws the two bands, the gap between them to scale; an electron drops across it and a photon
// leaves. One that nobody sees is black and broken.
func (s *sheet) bands(r image.Rectangle, of application.LEDDrawing) gapAt {
	const (
		thick, dropAt, edge      = .13, .3, 4 // the first two of the height and of the width
		round, most, ring        = .34, 17, 5
		line, head, broad, clear = 6, 24, 13, 2 // of the arrow
		apart, turns             = 34, 6
		swing, least, largest    = .3, 9, 20
		long, side               = 34, 19 // the head of the photon
		seen, under, unseen      = 8, 15, 7
		on, off                  = 16, 10
	)
	x, y, w, h := float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy())
	deep := h * thick
	low := y + h - deep
	high := low - of.Gap/of.Most*(h-deep-deep)
	box := func(top float64, fill color.Color) {
		edged(s.Canvas, points{{x, top}, {x + w, top}, {x + w, top + deep}, {x, top + deep}}, fill, edge)
	}
	box(low, theme.Valence)
	box(high-deep, theme.Conduction)

	drop, dot := x+w*dropAt, min(most, deep*round)
	from, to := high-deep/2, low+deep/2
	tip := to - dot - clear
	s.Line(drop, from, drop, tip-head+clear, line, theme.Black)
	s.Polygon(points{{drop, tip}, {drop - broad, tip - head}, {drop + broad, tip - head}}, theme.Black)
	s.Disc(drop, from, dot, theme.Black)
	screens.Dot(s.Canvas, [2]float64{drop, to}, dot, ring, theme.White, theme.Black)

	middle, end := (high+low)/2, x+w
	wave := waving([2]float64{drop + apart, middle}, [2]float64{end, middle}, min(largest, max(least, (low-high)*swing)), turns)
	fill := color.Color(theme.Black)
	if of.Hue != nil {
		fill = theme.Named(of.Hue.Colour)
		screens.Strokes(s.Canvas, theme.Black, under, wave)
		screens.Strokes(s.Canvas, fill, seen, wave)
	} else {
		s.Dashed(wave, unseen, screens.Dashes{On: on, Off: off}, theme.Black)
	}
	edged(s.Canvas, points{{end + long, middle}, {end, middle - side}, {end, middle + side}}, fill, edge)
	return gapAt{high, low, middle, end + long}
}

// ledBands names the bands, the gap and the photon.
func (s *sheet) ledBands(r image.Rectangle, of application.LEDDrawing) {
	const (
		lyingIn, lyingWide       = 320, 250 // where the bands start in the box and how wide they are
		standingIn, standingWide = 420, 560
		over, under              = 46, 34
		names, valenceDown       = 18, 44
		conductionUp, highest    = 26, 112
		rule, tick, inside, line = 60, 16, 3, 5
		saysIn, spare            = 88, 60 // of the gap: how far in; the least height that holds two lines
		gapDown, aloneDown       = 42, 13
		photonIn, oneUp, down    = 14, 8, 36
	)
	s.drawing(r)
	s.Label("Bands of a semiconductor", r.Min.Add(image.Pt(boxIn, boxDown)), r.Dx(), atlas.KeyPx, canvas.SansBold, canvas.Start)
	in, wide := lyingIn, lyingWide
	if !s.g.Wide() {
		in, wide = standingIn, standingWide
	}
	x := r.Min.X + in
	at := s.bands(image.Rect(x, r.Min.Y+over, x+wide, r.Max.Y-under), of)
	room := in - names
	s.Label("valence band", image.Pt(x-names, int(at.low)+valenceDown), room, atlas.AxisPx, canvas.Sans, canvas.End)
	s.Label("conduction band", image.Pt(x-names, max(int(at.high)-conductionUp, r.Min.Y+highest)), room, atlas.AxisPx, canvas.Sans, canvas.End)

	bar := float64(x - rule)
	s.stroke(points{{bar, at.high + inside}, {bar, at.low - inside}}, line)
	for _, y := range []float64{at.high, at.low} {
		s.stroke(points{{bar - tick, y}, {bar + tick, y}}, line)
	}
	middle, says := int(at.middle), x-saysIn
	if room = in - saysIn; at.low-at.high > spare {
		s.Label("band gap", image.Pt(says, middle), room, atlas.AxisPx, canvas.Sans, canvas.End)
		s.Label(of.GapSays, image.Pt(says, middle+gapDown), room, atlas.LabelPx, canvas.SansBold, canvas.End)
	} else {
		s.Label(of.GapSays, image.Pt(says, middle+aloneDown), room, atlas.KeyPx, canvas.SansBold, canvas.End)
	}
	beside := int(at.tip) + photonIn
	room = r.Max.X - beside
	s.Label("one photon", image.Pt(beside, middle-oneUp), room, atlas.AxisPx, canvas.Sans, canvas.Start)
	s.Label(of.Says, image.Pt(beside, middle+down), room, atlas.KeyPx, canvas.SansBold, canvas.Start)
}

// ledLight marks where the light lies on an axis of wavelengths; what the eye sees of it stands on a
// line of its own where the box is tall, else beside the title.
func (s *sheet) ledLight(r image.Rectangle, of application.LEDDrawing) {
	const (
		aside, tall            = 40, 86
		lyingDown, lyingSays   = 150, 136
		standDown, standSays   = 112, 130
		edge, thin, tick, up   = 4, 3, 12, 16
		figures                = 48
		mark, over             = 6, 8
		tipDown, footDown, bar = 66, 94, 18
		inside, seesDown       = 20, 198
	)
	s.drawing(r)
	title := r.Min.Add(image.Pt(boxIn, boxDown))
	s.Label("Where its light lies, in nm", title, r.Dx(), atlas.KeyPx, canvas.SansBold, canvas.Start)
	down, says := lyingDown, lyingSays
	if !s.g.Wide() {
		down, says = standDown, standSays
	}
	on := ruler{image.Rect(r.Min.X+aside, r.Min.Y+down, r.Max.X-aside, r.Min.Y+down+tall), of.Axis}
	top, foot := on.r.Min.Y, on.r.Max.Y
	for _, part := range of.Parts {
		from, to := on.at(part.Axis.From), on.at(part.Axis.To)
		box := image.Rect(int(from+.5), top, int(to+.5), foot)
		s.Fill(box, theme.Rule)
		framed(s.Canvas, box, edge)
		s.Label(part.Name, image.Pt(int(from+to)/2, top-up), r.Dx(), atlas.AsidePx, canvas.SansBold, canvas.Middle)
	}
	s.visible(on.r, on.axis, of.Hues, thin)
	for i, f := range of.Figures {
		a := canvas.Middle
		switch i {
		case 0:
			a = canvas.Start
		case len(of.Figures) - 1:
			a = canvas.End
		}
		x := on.at(laboratory.Metres(f.At))
		s.Line(x, float64(foot), x, float64(foot+tick), edge, theme.Black)
		s.Say(f.Says, image.Pt(int(x), foot+figures), atlas.AxisPx, canvas.Sans, theme.Black, a)
	}
	x := on.at(of.At)
	lies := image.Rect(int(x)-mark, top-over, int(x)+mark, foot+over)
	s.Fill(lies, theme.White)
	framed(s.Canvas, lies, edge)
	s.Polygon(points{{x, float64(foot + tipDown)}, {x - bar, float64(foot + footDown)}, {x + bar, float64(foot + footDown)}}, theme.Black)
	half := s.WidthOf(of.Says, atlas.LabelPx, canvas.SansBold) / 2
	middle := min(max(int(x), r.Min.X+inside+half), r.Max.X-inside-half)
	s.Say(of.Says, image.Pt(middle, foot+says), atlas.LabelPx, canvas.SansBold, theme.Black, canvas.Middle)
	if s.g.Wide() {
		s.Label(of.Sees, image.Pt(title.X, foot+seesDown), r.Dx()-boxIn-boxIn, atlas.SmallPx, canvas.SansBold, canvas.Start)
		return
	}
	s.Label(of.Sees, image.Pt(r.Max.X-boxIn, title.Y), r.Dx()/2, atlas.KeyPx, canvas.SansBold, canvas.End)
}

// gaps is the table of real materials.
func (s *sheet) gaps(of []application.Material, at atlas.Column) {
	const gapAt, kindAt, apart = .4, .525, 14
	across := func(share float64) int { return at.X + int(share*float64(at.Room)) }
	y := s.tabled("Gaps of real materials, in eV", at)
	for _, m := range of {
		name := s.Say(m.Name, image.Pt(at.X+tableIn, y), atlas.AxisPx, canvas.SansBold, theme.Black, canvas.Start)
		kind := across(kindAt)
		gap := max(name+apart, across(gapAt))
		s.Label(m.Gap, image.Pt(gap, y), kind-gap, atlas.AxisPx, canvas.Sans, canvas.Start)
		end := s.Say(m.Kind, image.Pt(kind, y), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Start)
		s.Label(m.Gives, image.Pt(at.X+at.Room-tableIn, y), at.X+at.Room-tableIn-end, atlas.AxisPx, canvas.Sans, canvas.End)
		y = s.ruledOff(at, y)
	}
}

// tableIn is how far the words of the tables stand in.
const tableIn = 5

// tabled draws the heading of a table under the results; it answers the first baseline.
func (s *sheet) tabled(title string, at atlas.Column) int {
	const bar, first = 52, 92
	s.Barred(image.Rect(at.X, at.TitleY, at.X+at.Room, at.TitleY+bar), title)
	return at.TitleY + first
}

// ruledOff draws the rule under a row; it answers the baseline of the next.
func (s *sheet) ruledOff(at atlas.Column, y int) int {
	const down, step = 13, 48
	s.Ruled(at.X, at.X+at.Room, y+down)
	return y + step
}

// ledCard shows the bands alone.
func (s *sheet) ledCard(r image.Rectangle, of application.LEDDrawing) {
	const in, wide = .12, .62
	w := float64(r.Dx())
	x := r.Min.X + int(in*w)
	s.bands(image.Rect(x, r.Min.Y, x+int(wide*w), r.Max.Y), of)
}
