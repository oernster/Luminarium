package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/ui/theme"
)

// What a tap on these pages asks for. The comment says what a Spot's At is.
const (
	MarkAxis     = SpectrumActs + iota // what to mark the axis in
	TapAxis                            // nothing: the place is where it was tapped
	TapStrip                           // the same
	StepAxis                           // 0 to the left, 1 to the right
	SeeBandAt                          // the band's place along the axis
	FollowBand                         // the way's place on the page
	FollowFinder                       // the detector's place among those that serve the band
	AllFinders                         // nothing
)

// Spectrum draws the whole axis with the visible part of it magnified and one place told (FR-030,
// FR-031, FR-034).
func (p *Painter) Spectrum(h worded.Head, of application.SpectrumPage) atlas.Drawn {
	s := p.head(h)
	at := p.g.Spectrum
	s.Say(application.MarkedIn, at.Marked, atlas.SmallPx, canvas.Sans, theme.Black, canvas.Start)
	for m, r := range at.Choices {
		s.Choice(r, spectrum.Marked(m).String(), spectrum.Marked(m) == of.Marked, MarkAxis, m)
	}
	s.axisNotAll(at.Axis, at.NotAll)
	s.axisMarks(at.Axis, spectrum.Whole, of.Marks, at.Small)
	s.bandsOnAxis(of)
	s.hueStrip(of)
	s.Stepper(at.Stepper, worded.Stepper{Label: of.Named, Value: of.Value, Less: of.Place > spectrum.Whole.From, More: of.Place < spectrum.Whole.To}, atlas.Asks{Act: StepAxis}, atlas.Asks{Act: StepAxis, At: 1})
	const factStep, factDown = 62, 20
	foot := at.Facts.TitleY + len(of.Facts)*factStep
	s.Rows(of.Facts, at.Facts, at.Facts.TitleY, factStep, foot, atlas.SmallPx)
	told := []atlas.Said{{Words: of.Words}, {Words: of.Panel}, {Words: of.Agreed}}
	if at.Agreed.Room > 0 {
		told = told[:2]
		s.Shrunk(of.Agreed, image.Pt(at.Agreed.X, at.Agreed.TitleY), at.Agreed.Room, canvas.Sans, canvas.Start, atlas.AsidePx, atlas.LeastPx)
	}
	if of.Words == "" {
		told = told[1:]
	}
	s.Flowed(told, atlas.Flow{Beside: at.Told, Foot: at.Foot}, at.Px, atlas.AxisPx)
	s.bandButtons(of.Bands, at.Bands)
	return s.Finish(h)
}

// bandButtons are the ways to the bands, all in letters of one size.
func (s *sheet) bandButtons(of []application.BandOnAxis, at []image.Rectangle) {
	const air = 14
	px, room := atlas.LongPx, at[0].Dx()-air-air
	for _, b := range of {
		px = min(px, s.Fitting(b.Short, room, canvas.SansBold, atlas.LongPx, atlas.LeastPx))
	}
	for i, b := range of {
		if s.WidthOf(b.Short, px, canvas.SansBold) > room {
			s.Cut = append(s.Cut, b.Short)
		}
		screens.Button(s.Canvas, at[i], b.Short, px)
		s.Spot(at[i], SeeBandAt, i)
	}
}

// axisNotAll says by both ends of an axis that there is more beyond them.
func (s *sheet) axisNotAll(axis image.Rectangle, y int) {
	const near, far, words, up, width, head = 4, 62, 78, 12, 6, 22
	for _, end := range []struct {
		x, in int
		a     canvas.Anchor
	}{{axis.Min.X, 1, canvas.Start}, {axis.Max.X, -1, canvas.End}} {
		pointed(s.Canvas, [2]float64{float64(end.x + end.in*far), float64(y - up)}, [2]float64{float64(end.x + end.in*near), float64(y - up)}, width, head, theme.Black)
		s.Say(application.NotAll, image.Pt(end.x+end.in*words, y), atlas.AsidePx, canvas.SerifItalic, theme.Black, end.a)
	}
}

// alongAxis is where a share of a box from its left is.
func alongAxis(r image.Rectangle, share float64) float64 {
	return float64(r.Min.X) + share*float64(r.Dx())
}

// axisSpan is the room a word has taken on a line.
type axisSpan struct{ from, to int }

// axisMarks draws the powers of ten over a box with their names; the small ones have names where small
// says so and there is room for them.
func (s *sheet) axisMarks(r image.Rectangle, axis spectrum.Axis, of []application.AxisMark, small bool) {
	const (
		large, little       = 22, 12
		largeLine, thinLine = 5, 3
		up, air             = 34, 14
	)
	var taken []axisSpan
	for _, big := range []bool{true, false} {
		for _, m := range of {
			if m.Large != big {
				continue
			}
			tall, line, px, st := float64(large), float64(largeLine), atlas.KeyPx, canvas.SansBold
			if !big {
				tall, line, px, st = little, thinLine, atlas.LeastPx, canvas.Sans
			}
			x, top := alongAxis(r, axis.Share(m.At)), float64(r.Min.Y)
			s.Line(x, top-tall, x, top, line, theme.Black)
			if !big && !small {
				continue
			}
			wide := s.WidthOf(m.Label, px, st)
			from := min(max(int(x)-wide/2, r.Min.X), r.Max.X-wide)
			free := true
			for _, t := range taken {
				free = free && (from > t.to+air || from+wide < t.from-air)
			}
			if big || free {
				taken = append(taken, axisSpan{from, from + wide})
				s.Say(m.Label, image.Pt(from, r.Min.Y-up), px, st, theme.Black, canvas.Start)
			}
		}
	}
}

// bandsOnAxis draws the bands in a row along the axis, one that shares the places of others under them. A
// name that has no room in its box stands under it.
func (s *sheet) bandsOnAxis(of application.SpectrumPage) {
	const (
		edge, inside, px            = 4, 12, atlas.AsidePx
		dotUp, dot, below, down, by = 30, 6, 18, 48, 6
		thin                        = 3
	)
	at := s.g.Spectrum
	row, under := at.Axis, false
	box := func(b application.BandOnAxis) image.Rectangle {
		r := image.Rect(int(alongAxis(row, spectrum.Whole.Share(b.Axis.From))), row.Min.Y, int(alongAxis(row, spectrum.Whole.Share(b.Axis.To))), row.Max.Y)
		if b.Beside {
			r.Min.Y, r.Max.Y = row.Max.Y, row.Max.Y+at.Beside
		}
		return r
	}
	beside := image.Rectangle{}
	for _, b := range of.Bands {
		if b.Beside {
			beside = box(b)
		}
	}
	for _, b := range of.Bands {
		r := box(b)
		if b.Seen {
			s.visible(row, spectrum.Whole, of.Hues, 0)
			framed(s.Canvas, r, edge)
			s.axisFan(r, edge)
			continue
		}
		s.Fill(r, theme.White)
		framed(s.Canvas, r, edge)
		room, mid := r.Dx()-inside, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(px))
		under = !b.Beside && (beside.Empty() || r.Max.X <= beside.Min.X)
		if s.WidthOf(b.Short, px, canvas.SansBold) > room && under {
			x, wide := float64(mid.X), s.WidthOf(b.Short, px, canvas.SansBold)
			s.Line(x, float64(r.Max.Y-dotUp), x, float64(r.Max.Y+below), thin, theme.Black)
			s.Disc(x, float64(r.Max.Y-dotUp), dot, theme.Black)
			s.Say(b.Short, image.Pt(max(row.Min.X, min(mid.X-wide/2, r.Max.X-by-wide)), r.Max.Y+down), px, canvas.SansBold, theme.Black, canvas.Start)
			continue
		}
		st := canvas.SansBold
		if b.Beside || s.WidthOf(b.Short, atlas.LeastPx, st) > room {
			st = canvas.Sans
		}
		s.Shrunk(b.Short, mid, room, st, canvas.Middle, px, atlas.LeastPx)
	}
	s.Spot(row, TapAxis, 0)
	if !spectrum.Seen.Holds(of.Place) {
		s.axisMarker(alongAxis(row, spectrum.Whole.Share(of.Place)), row.Min.Y, row.Min.Y+dotUp, -1)
	}
}

// axisMarker shows a place on a box from top to foot: a line across it with a point outside, under it for
// 1 and over it for -1.
func (s *sheet) axisMarker(x float64, top, foot, way int) {
	const width, over, half, tall = 8, 2, 17, 27
	s.Line(x, float64(top-over), x, float64(foot+over), width, theme.Black)
	tip := float64(foot)
	if way < 0 {
		tip = float64(top)
	}
	s.Polygon(points{{x, tip}, {x - half, tip + float64(way*tall)}, {x + half, tip + float64(way*tall)}}, theme.Black)
}

// axisFan draws the lines from the visible part on the axis to the strip that shows it magnified.
func (s *sheet) axisFan(seen image.Rectangle, width float64) {
	at := s.g.Spectrum
	for from, to := range map[int]int{seen.Min.X: at.Strip.Min.X, seen.Max.X: at.Strip.Max.X} {
		screens.Strokes(s.Canvas, theme.Black, width-1, points{{float64(from), float64(seen.Max.Y)}, {float64(from), float64(at.Low)}, {float64(to), float64(at.Strip.Min.Y)}})
	}
}

// hueStrip draws the part that eyes see, magnified, with the names of its colours, where they begin and
// end and the place chosen (FR-034).
func (s *sheet) hueStrip(of application.SpectrumPage) {
	const (
		edge, px, least, air        = 4, atlas.AsidePx, 33, 8
		dotUp, dot, below, down, by = 24, 6, 70, 100, 3
	)
	at := s.g.Spectrum
	r := at.Strip
	s.Say(of.Magnify, at.Named, px, canvas.SansBold, theme.Black, canvas.Middle)
	s.visible(r, spectrum.Seen, of.Hues, edge)
	place, seen := alongAxis(r, spectrum.Seen.Share(of.Place)), spectrum.Seen.Holds(of.Place)
	for i, h := range of.Hues {
		from, to := alongAxis(r, spectrum.Seen.Share(of.Borders[i].At)), alongAxis(r, spectrum.Seen.Share(of.Borders[i+1].At))
		mid := (from + to) / 2
		if s.WidthOf(h.Name, least, canvas.SansBold) > int(to-from)-air {
			s.Line(mid, float64(r.Max.Y-dotUp), mid, float64(r.Max.Y+below), by, theme.Black)
			s.Disc(mid, float64(r.Max.Y-dotUp), dot, theme.Black)
			s.Say(h.Name, image.Pt(int(mid), r.Max.Y+down), px, canvas.SansBold, theme.Black, canvas.Middle)
			continue
		}
		// The name keeps clear of the place, on the side that has more room.
		if seen && place > from && place < to {
			if place-from > to-place {
				to = place
			} else {
				from = place
			}
		}
		ink := theme.On(theme.Named(h.Colour))
		size := s.Fitting(h.Name, int(to-from)-air-air, canvas.SansBold, px, atlas.LeastPx)
		s.Say(h.Name, image.Pt(int(from+to)/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(size)), size, canvas.SansBold, ink, canvas.Middle)
	}
	s.hueBorderNames(r, of.Borders)
	if seen {
		s.axisMarker(place, r.Min.Y, r.Max.Y, 1)
	}
	s.Spot(r, TapStrip, 0)
}

// hueBorderNames says where the names of the colours begin and end; two that stand close lean away from
// each other.
func (s *sheet) hueBorderNames(r image.Rectangle, of []application.AxisMark) {
	const down, px, push, air = 54, 32, 4, 20
	near := func(i int) bool {
		if i < 0 || i+1 >= len(of) {
			return false
		}
		gap := alongAxis(r, spectrum.Seen.Share(of[i+1].At)) - alongAxis(r, spectrum.Seen.Share(of[i].At))
		return gap < float64((s.WidthOf(of[i].Label, px, canvas.Sans)+s.WidthOf(of[i+1].Label, px, canvas.Sans))/2+air)
	}
	for i, b := range of {
		x, a := int(alongAxis(r, spectrum.Seen.Share(b.At))), canvas.Middle
		switch {
		case i == 0:
			a = canvas.Start
		case i == len(of)-1:
			a = canvas.End
		case near(i):
			x, a = x-push, canvas.End
		case near(i - 1):
			x, a = x+push, canvas.Start
		}
		s.Say(b.Label, image.Pt(x, r.Max.Y+down), px, canvas.Sans, theme.Black, a)
	}
}
