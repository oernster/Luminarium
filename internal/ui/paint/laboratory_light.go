package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// ruler is a part of the axis as wide as r.
type ruler struct {
	r    image.Rectangle
	axis spectrum.Axis
}

func (r ruler) at(m laboratory.Metres) float64 {
	return float64(r.r.Min.X) + r.axis.Share(m)*float64(r.r.Dx())
}

// photonPage draws the place of a photon on the axis with the visible part larger beneath (FR-073).
func (s *sheet) photonPage(g layout.Experiment, page application.LaboratoryPage) {
	const (
		aside, down, tall = 55, 150, 80 // the whole axis in its box
		low, high         = 338, 70     // the visible part
		titleX, titleY    = 24, 48
		noteUp, noteIn    = 22, 40
		px                = atlas.AxisPx
	)
	of, box := page.Photon, g.Drawing
	s.drawing(box)
	s.Label("Its place on the spectrum", box.Min.Add(image.Pt(titleX, titleY)), box.Dx(), atlas.KeyPx, canvas.SansBold, canvas.Start)
	s.Label("not all there is", image.Pt(box.Max.X-titleX, box.Min.Y+titleY), box.Dx(), px, canvas.Sans, canvas.End)
	whole := ruler{image.Rect(box.Min.X+aside, box.Min.Y+down, box.Max.X-aside, box.Min.Y+down+tall), spectrum.Whole}
	wide := int((whole.at(spectrum.Seen.To) - whole.at(spectrum.Seen.From)) * float64(of.Larger))
	x := box.Min.X + (box.Dx()-wide)/2
	seen := ruler{image.Rect(x, box.Min.Y+low, x+wide, box.Min.Y+low+high), spectrum.Seen}
	s.wholeAxis(whole, seen, of)
	s.seenAxis(seen, of)
	note := of.Note
	if s.WidthOf(note, atlas.AppNamePx, canvas.Sans) > box.Dx()-noteIn {
		note = of.Brief
	}
	s.Label(note, image.Pt((box.Min.X+box.Max.X)/2, box.Max.Y-noteUp), box.Dx()-noteIn, atlas.AppNamePx, canvas.Sans, canvas.Middle)
	s.others(of.Others, g.Table)
}

// marks are the figures under a ruler. The one of the reader's own is bold and in the place of those
// it would touch.
func (s *sheet) marks(r ruler, figures []application.Mark, down int, own string, at laboratory.Metres) {
	const px, edge, mark, over = atlas.AxisPx, 4, 10, 6
	l := s.labelling(image.Rect(0, r.r.Min.Y, s.g.Width, r.r.Max.Y+down+px))
	if own != "" {
		x := r.at(at)
		box := image.Rect(int(x)-mark/2, r.r.Min.Y-over, int(x)+mark/2, r.r.Max.Y+over+over)
		s.Panel(box, 0, edge, theme.White, theme.Black)
		s.Panel(box.Inset(-edge/2), 0, edge, nil, theme.Black)
		wide := s.WidthOf(own, atlas.KeyPx, canvas.SansBold) / 2
		middle := min(max(int(x), r.r.Min.X-atlas.LeastPx+wide), r.r.Max.X+atlas.LeastPx-wide)
		l.put(own, image.Pt(middle, r.r.Max.Y+down), atlas.KeyPx, canvas.SansBold, canvas.Middle)
	}
	for _, f := range figures {
		p := image.Pt(int(r.at(laboratory.Metres(f.At))), r.r.Max.Y+down)
		if box := l.boxed(f.Says, p, px, canvas.Sans, canvas.Middle); l.free(box) {
			l.write(f.Says, box, px, canvas.Sans)
		}
	}
}

// wholeAxis draws the bands with the visible part at its true width and lines from its ends to
// where it is drawn larger.
func (s *sheet) wholeAxis(r, seen ruler, of application.PhotonDrawing) {
	const (
		px, inside, drop, above  = atlas.AxisPx, 10, 53, 16
		edge, tick, line, beside = 4, 14, 3, 14
		figures, toSeen          = 48, 6
	)
	mark := noMark
	if !of.Seen {
		mark = int(r.at(of.At))
	}
	last := r.r.Min.X - aroundAxis // where the last name over the axis ends
	for i, b := range of.Bands {
		from, to := int(r.at(b.Axis.From)+.5), int(r.at(b.Axis.To)+.5)
		box := image.Rect(from, r.r.Min.Y, to, r.r.Max.Y)
		if b.Name == "" {
			s.visible(r.r, r.axis, of.Hues, 0)
			framed(s.Canvas, box, line)
			last = s.Say("Visible", image.Pt(to+toSeen, box.Min.Y-above), px, canvas.SansBold, theme.Black, canvas.Start) + beside
			continue
		}
		fill := theme.White
		if i%2 == 0 {
			fill = theme.Rule
		}
		s.Fill(box, fill)
		framed(s.Canvas, box, edge)
		if middle, ok := clearOf(from, to, s.WidthOf(b.Name, px, canvas.Sans)+inside, mark); ok {
			s.Haloed(b.Name, image.Pt(middle, box.Min.Y+drop), px, canvas.Sans, canvas.Middle)
			continue
		}
		half := s.WidthOf(b.Name, atlas.AppNamePx, canvas.Sans) / 2
		s.Say(b.Name, image.Pt(max((from+to)/2, last+half), box.Min.Y-above), atlas.AppNamePx, canvas.Sans, theme.Black, canvas.Middle)
	}
	for from, to := range map[laboratory.Metres]int{spectrum.Seen.From: seen.r.Min.X, spectrum.Seen.To: seen.r.Max.X} {
		x, foot := r.at(from), float64(r.r.Max.Y)
		s.Dashed(points{{x, foot + edge/2}, {x, foot + beside}, {float64(to), float64(seen.r.Min.Y)}}, line, screens.Dashes{On: 10, Off: 8}, theme.Black)
	}
	var said []application.Mark
	for _, m := range axisFigures {
		x := r.at(laboratory.Metres(m.At))
		s.Line(x, float64(r.r.Max.Y), x, float64(r.r.Max.Y+tick), edge, theme.Black)
		said = append(said, m)
	}
	own := of.Says
	if of.Seen { // its mark is on the larger part
		own = ""
	}
	s.marks(r, said, figures, own, of.At)
}

const (
	aroundAxis = 41 // how far a name may stand out over the axis
	noMark     = -1
)

// clearOf is the middle of a name so wide in a part of an axis, off the mark there; false says that
// it has no room.
func clearOf(from, to, wide, mark int) (int, bool) {
	const around = 9 // the mark
	middle := (from + to) / 2
	switch left, right := mark-around-from, to-mark-around; {
	case wide > to-from:
		return middle, false
	case mark+around <= middle-wide/2 || mark-around >= middle+wide/2:
		return middle, true
	case left >= right:
		return from + left/2, left >= wide
	default:
		return to - right/2, right >= wide
	}
}

// The figures under the two axes, in metres.
var (
	axisFigures = []application.Mark{{At: 1e-12, Says: "1 pm"}, {At: 1e-9, Says: "1 nm"}, {At: 1e-6, Says: "1 µm"}, {At: 1e-3, Says: "1 mm"}, {At: 1, Says: "1 m"}, {At: 1e3, Says: "1 km"}}
	seenFigures = []application.Mark{{At: 380e-9, Says: "380"}, {At: 450e-9, Says: "450"}, {At: 550e-9, Says: "550"}, {At: 600e-9, Says: "600"}, {At: 700e-9, Says: "700"}, {At: 780e-9, Says: "780"}}
)

// seenAxis draws the part that eyes see with the names of its colours.
func (s *sheet) seenAxis(r ruler, of application.PhotonDrawing) {
	const drop, above, edge, tick, figures, inside = 47, 22, 3, 10, 45, 4
	s.visible(r.r, r.axis, of.Hues, edge)
	mark := noMark
	if of.Seen {
		mark = int(r.at(of.At))
	}
	last := 0 // where the last name over them ends
	for _, h := range of.Hues {
		from, to := r.at(laboratory.Metres(h.From)*laboratory.Nanometre), r.at(laboratory.Metres(h.To)*laboratory.Nanometre)
		middle, room := int(from+to)/2, int(to-from)-inside
		px := s.Fitting(h.Name, room, canvas.Sans, atlas.AppNamePx, atlas.LeastPx)
		if at, ok := clearOf(int(from), int(to), s.WidthOf(h.Name, px, canvas.Sans)+inside, mark); ok {
			s.Say(h.Name, image.Pt(at, r.r.Min.Y+drop), px, canvas.Sans, theme.On(theme.Named(h.Colour)), canvas.Middle)
		} else {
			half := s.WidthOf(h.Name, atlas.AppNamePx, canvas.Sans) / 2
			middle = max(middle, last+half)
			s.Haloed(h.Name, image.Pt(middle, r.r.Min.Y-above), atlas.AppNamePx, canvas.Sans, canvas.Middle)
			last = middle + half + tick
		}
	}
	for _, m := range seenFigures {
		x := r.at(laboratory.Metres(m.At))
		s.Line(x, float64(r.r.Max.Y), x, float64(r.r.Max.Y+tick), edge+1, theme.Black)
	}
	own := of.Says
	if !of.Seen {
		own = ""
	}
	s.marks(r, seenFigures, figures, own, of.At)
}

// others draws the table of photons to hold the reader's against.
func (s *sheet) others(of []application.OtherPhoton, at atlas.Column) {
	const bar, first, step, inside, band, energy, down = 52, 94, 49, 8, 152, 322, 14
	s.Barred(image.Rect(at.X, at.TitleY, at.X+at.Room, at.TitleY+bar), "Other photons")
	y := at.TitleY + first
	for _, o := range of {
		s.Say(o.Wavelength, image.Pt(at.X+inside, y), namePx, canvas.SansBold, theme.Black, canvas.Start)
		end := s.Say(o.Band, image.Pt(at.X+band, y), atlas.AppNamePx, canvas.Sans, theme.Black, canvas.Start)
		s.Label(o.Frequency, image.Pt(at.X+at.Room-energy, y), at.X+at.Room-energy-end, atlas.AppNamePx, canvas.Sans, canvas.End)
		s.Label(o.Energy, image.Pt(at.X+at.Room, y), energy-inside, atlas.AppNamePx, canvas.Sans, canvas.End)
		s.Ruled(at.X, at.X+at.Room, y+down)
		y += step
	}
}

// under fills what lies under the curve of a glowing body, each part in the colour of its light's
// name.
func (s *sheet) under(of application.BodyDrawing, at func([2]float64) [2]float64) {
	const edge = 2
	for _, part := range of.Parts {
		first, last := part.Points[0], part.Points[len(part.Points)-1]
		shape := points{at([2]float64{first[0], 0})}
		for _, p := range part.Points {
			shape = append(shape, at(p))
		}
		edged(s.Canvas, append(shape, at([2]float64{last[0], 0})), theme.Named(part.Colour), edge)
	}
}

// bodyPage charts what a glowing body gives off (FR-074).
func (s *sheet) bodyPage(g layout.Experiment, page application.LaboratoryPage) {
	const (
		line, thin, round, edge = 4, 3, 17, 5
		beside, down, head      = 12, 42, 18
		apart, far              = 10, 40
	)
	c, of := s.scales(g, page.Chart), page.Body
	s.under(of, c.at)
	foot, top := float64(c.r.Max.Y), float64(c.r.Min.Y)
	from, to := c.at([2]float64{of.From, 0})[0], c.at([2]float64{of.To, 0})[0]
	for _, x := range []float64{from, to} {
		s.Line(x, top, x, foot, thin, theme.Black)
	}
	peak, read := c.at(of.Peak.At), c.at(of.Line.At)
	s.Dashed(points{{peak[0], foot}, peak}, line, screens.Dashes{On: 10, Off: 8}, theme.Black)
	c.curves()
	c.hold(about(peak, round), about(read, round))
	c.keep(points{{peak[0], foot}, peak})
	screens.Dot(s.Canvas, peak, round, edge, theme.Own, theme.Black)
	screens.Dot(s.Canvas, read, round, edge, theme.Read, theme.Black)
	seen := c.put(of.Names, image.Pt(int(to)+beside, c.r.Min.Y+down), toldPx, canvas.Sans, canvas.Start)
	if middle, y := (from+to)/2, float64(seen.Min.Y+seen.Max.Y)/2; float64(seen.Min.X) > middle+far {
		pointed(s.Canvas, [2]float64{float64(seen.Min.X), y}, [2]float64{middle - beside, y}, line, head, theme.Black)
	}
	c.near(of.Peak.Says, peak, atlas.KeyPx, canvas.SansBold, round+apart)
	s.led(c.labels, of.Line.Says, read, round)
	c.names()
}

// led writes what is read at a point, with a line to it where it cannot stand beside it.
func (s *sheet) led(l *labels, words string, at [2]float64, round float64) {
	const apart, far, line = 10, 30, 4
	r := l.near(words, at, atlas.KeyPx, canvas.SansBold, round+apart)
	to := [2]float64{math.Min(math.Max(at[0], float64(r.Min.X)), float64(r.Max.X)), math.Min(math.Max(at[1], float64(r.Min.Y)), float64(r.Max.Y))}
	if cos, sin, long := along(at, to); long > round+far {
		s.Line(at[0]+cos*round, at[1]+sin*round, to[0], to[1], line, theme.Black)
	}
}
