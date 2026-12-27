package paint

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

const upright = 90 // degrees: along the normal

// borderPage draws light at a border at its true angles and charts them (FR-076, FR-077).
func (s *sheet) borderPage(g layout.Experiment, page application.LaboratoryPage) {
	s.atTheBorder(g.Drawing, page.Border)
	c := s.scales(g, page.Chart)
	of := page.Border
	if of.HasEdge {
		s.nothingBeyond(c, float64(of.Edge), of.Nothing)
	}
	c.curves()
	c.names()
	s.passage(of.Notes, image.Pt(g.Note.X, g.Note.TitleY), g.Note.Room)
}

// nothingBeyond hatches the angles at which no light goes on, with words where they have room.
func (s *sheet) nothingBeyond(c charted, edge float64, words string) {
	const (
		line                = 5
		inside, step, over  = 14, 44, 20
		down, percent, side = 36, 100, 3
		most                = 2 // lines
	)
	from, r := c.at([2]float64{edge, 0})[0], c.r
	s.hatch(image.Rect(int(from), r.Min.Y, r.Max.X, r.Max.Y))
	s.Line(from, float64(r.Min.Y), from, float64(r.Max.Y), line, theme.Black)
	c.keep(points{{from, float64(r.Min.Y)}, {from, float64(r.Max.Y)}})
	room := r.Max.X - int(from) - inside - inside
	lines := s.Broken(words, room-over, atlas.AxisPx, canvas.Sans)
	if len(lines) > most {
		return // the note beside the chart says it
	}
	for narrow := room - over; len(lines) == most; narrow -= over { // both lines as long as can be
		other := s.Broken(words, narrow, atlas.AxisPx, canvas.Sans)
		if len(other) > most {
			break
		}
		lines = other
	}
	box := screens.Rect(int(from)+inside, r.Min.Y+r.Dy()*down/percent, room, step*len(lines)+over)
	s.Panel(box, 0, side, theme.White, theme.Black)
	for i, l := range lines {
		s.Say(l, image.Pt((box.Min.X+box.Max.X)/2, box.Min.Y+step*(i+1)), atlas.AxisPx, canvas.Sans, theme.Black, canvas.Middle)
	}
	c.hold(box)
}

// hatch fills a part of a chart with slanted lines.
func (s *sheet) hatch(r image.Rectangle) {
	const apart, wide = 40, 5
	for x := r.Min.X; x < r.Max.X+r.Dy(); x += apart {
		// It rises from the foot to the right; what stands outside is cut off.
		low, high := max(x-r.Dy(), r.Min.X), min(x, r.Max.X)
		if low < high {
			s.Line(float64(low), float64(r.Min.Y+x-low), float64(high), float64(r.Min.Y+x-high), wide, theme.Rule)
		}
	}
}

// atTheBorder draws the three rays with their letters and their angles.
func (s *sheet) atTheBorder(r image.Rectangle, of application.BorderDrawing) {
	const (
		line, normal, inside, short = 7, 4, 6, 40
		round, angleAt, tick, edge  = 88, 178, 6, 5
		aside, up, down             = 20, 22, 52
		letter                      = 27
	)
	s.drawing(r)
	x, y := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	at := [2]float64{x, y}
	dense := image.Rect(r.Min.X, int(y), r.Max.X, r.Max.Y)
	if of.From > of.Beyond {
		dense = image.Rect(r.Min.X, r.Min.Y, r.Max.X, int(y))
	}
	if of.From != of.Beyond {
		s.Fill(dense, theme.Glass)
		framed(s.Canvas, r, screens.ButtonEdge)
	}
	s.Line(float64(r.Min.X), y, float64(r.Max.X), y, line, theme.Black)
	s.Dashed(points{{x, float64(r.Min.Y + inside)}, {x, float64(r.Max.Y - inside)}}, normal, dashed, theme.Black)
	long, angle := float64(r.Dy())/2-short, float64(of.Angle)
	l := s.labelling(r)
	l.keep(points{{float64(r.Min.X), y}, {float64(r.Max.X), y}})
	comes, back := polar(at, long, upright+angle), polar(at, long, upright-angle)
	l.keep(points{comes, at}, points{at, back})
	past := !of.Goes
	if past { // where the last ray that goes on would come from
		s.Dashed(points{at, polar(at, long, upright+float64(of.Edge))}, edge, dotted, theme.Black)
		l.keep(points{at, polar(at, long, upright+float64(of.Edge))})
		s.critical(l, at, long, of)
	}
	s.rays(at, long, of.Border)
	bent := float64(of.Bent)
	if of.Goes {
		l.keep(points{at, polar(at, long, bent-upright)})
	}
	// Each letter stands beside its ray, away from the normal where that has room.
	name := func(words string, ray, away float64) {
		for _, far := range []float64{.8, .92, .65, 1.16} {
			for _, by := range []float64{away, -away, away * 1.25, -away * 1.25, away * 1.5, -away * 1.5, away * 2, -away * 2, 0} {
				q := polar(at, long*far, ray+by)
				if box := about(q, letter+4); l.free(box) && (q[1] < y) == (words != "C") {
					s.tagged(q, words)
					l.hold(box)
					return
				}
			}
		}
		s.Cut = append(s.Cut, "no clear place for the letter "+words)
	}
	name("A", upright+angle, 10)
	name("B", upright-angle, -10)
	if of.Goes {
		name("C", bent-upright, 11)
	}
	l.keep(points{{x, float64(r.Min.Y)}, {x, float64(r.Max.Y)}})
	for _, a := range []float64{angle, -angle} {
		s.stroke(arc(at, round, upright, upright+a), edge)
		q := polar(at, angleAt, upright+a/2)
		l.put(of.Comes, image.Pt(int(q[0]), int(q[1])+10), namePx, canvas.SansBold, canvas.Middle)
	}
	if of.Goes {
		s.stroke(arc(at, round, -upright, bent-upright), edge)
		foot := y + round + tick
		l.put(of.On, image.Pt(int(x)-16, int(foot)), namePx, canvas.SansBold, canvas.End)
	} else {
		s.nothingGoes(l, at, of)
	}
	l.put(of.Above, image.Pt(r.Min.X+aside, int(y)-up), atlas.KeyPx, canvas.SansBold, canvas.Start)
	l.put(of.Below, image.Pt(r.Min.X+aside, int(y)+down), atlas.KeyPx, canvas.SansBold, canvas.Start)
	l.put("normal", image.Pt(int(x)+12, r.Max.Y-aside), atlas.AppNamePx, canvas.Sans, canvas.Start)
}

// critical names the last ray that goes on.
func (s *sheet) critical(l *labels, at [2]float64, long float64, of application.BorderDrawing) {
	const down, aside, foot, line = 40, 20, 14, 3
	end, words, right := polar(at, long, upright+float64(of.Edge)), "critical angle "+of.Critical, int(at[0])-aside
	px := s.Fitting(words, right-l.in.Min.X-aside/2, canvas.Sans, toldPx, atlas.LeastPx)
	said := l.put(words, image.Pt(right, l.in.Min.Y+down), px, canvas.Sans, canvas.End)
	if end[1] > float64(said.Max.Y+foot) && end[0] > float64(said.Min.X) && end[0] < float64(said.Max.X) {
		s.Line(end[0], end[1], end[0], float64(said.Max.Y+line), line, theme.Black)
	}
}

// nothingGoes says that all of the light is sent back.
func (s *sheet) nothingGoes(l *labels, at [2]float64, of application.BorderDrawing) {
	const wholePx, down, under = 54, 128, 184
	x, y := int(at[0]), int(at[1])
	// These two stand across the normal, which their halo cuts.
	l.write(of.Whole, l.boxed(of.Whole, image.Pt(x, y+down), wholePx, canvas.SansBold, canvas.Middle), wholePx, canvas.SansBold)
	l.write(of.Nothing, l.boxed(of.Nothing, image.Pt(x, y+under), atlas.KeyPx, canvas.Sans, canvas.Middle), atlas.KeyPx, canvas.Sans)
}
