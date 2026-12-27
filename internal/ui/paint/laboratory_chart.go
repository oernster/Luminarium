package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// charted is a chart whose scales are drawn, ready for its curves.
type charted struct {
	*labels
	r  image.Rectangle
	of application.Chart
}

// at is where a point of the chart stands on the page.
func (c charted) at(p [2]float64) [2]float64 {
	return [2]float64{float64(c.r.Min.X) + c.of.X.Part(p[0])*float64(c.r.Dx()), float64(c.r.Max.Y) - c.of.Y.Part(p[1])*float64(c.r.Dy())}
}

func (c charted) line(of [][2]float64) (out points) {
	for _, p := range of {
		out = append(out, c.at(p))
	}
	return out
}

// The dashes of a chart's lines and of the drawings.
var (
	dashed = screens.Dashes{On: 18, Off: 12}
	dotted = screens.Dashes{On: 6, Off: 10}
	fine   = screens.Dashes{On: 14, Off: 10}
)

// scales draws a chart's title and its scales.
func (s *sheet) scales(g layout.Experiment, of application.Chart) charted {
	const (
		px, step, rule              = atlas.AxisPx, 42, 2
		beside, drop, below, across = 14, 12, 43, 82
		air                         = 12
	)
	y := g.Title.TitleY
	for _, l := range s.Broken(of.Title, g.Title.Room, px, canvas.SansBold) {
		s.Label(l, image.Pt(g.Title.X, y), g.Title.Room, px, canvas.SansBold, canvas.Start)
		y += step
	}
	c := charted{labels: s.labelling(g.Chart), r: g.Chart, of: of}
	every, last := 1, of.X.Marks[len(of.X.Marks)-1]
	if (s.WidthOf(last.Says, px, canvas.Sans)+air)*(len(of.X.Marks)-1) > c.r.Dx() {
		every = 2 // only every second line of the scale has room for its figure
	}
	for i, m := range of.X.Marks {
		x := int(c.at([2]float64{m.At, 0})[0])
		s.Fill(image.Rect(x-rule/2, c.r.Min.Y, x+rule/2, c.r.Max.Y), theme.Rule)
		if i%every == 0 {
			s.Say(m.Says, image.Pt(x, c.r.Max.Y+below), px, canvas.Sans, theme.Black, canvas.Middle)
		}
	}
	room := c.r.Min.X - beside - atlas.LeastPx/2 // a wide figure may stand in the margin of the page
	for _, m := range of.Y.Marks {
		y := int(c.at([2]float64{of.X.Least, m.At})[1])
		s.Fill(image.Rect(c.r.Min.X, y-rule/2, c.r.Max.X, y+rule/2), theme.Rule)
		s.Shrunk(m.Says, image.Pt(c.r.Min.X-beside, y+drop), room, canvas.Sans, canvas.End, px, atlas.LeastPx)
	}
	if of.Across != "" {
		s.Label(of.Across, image.Pt((c.r.Min.X+c.r.Max.X)/2, c.r.Max.Y+across), c.r.Dx(), px, canvas.Sans, canvas.Middle)
	}
	return c
}

// curves draws the lines of a chart in its frame.
func (c charted) curves() {
	const solid, other, edge = 9, 6, 5
	framed(c.s.Canvas, c.r, edge)
	for _, v := range c.of.Curves {
		line := c.line(v.Points)
		c.keep(line)
		switch v.Stroke {
		case application.Dashed:
			c.s.Dashed(line, other, dashed, theme.Black)
		case application.Faint:
			c.s.Dashed(line, other-1, fine, theme.Rule)
		case application.Dotted:
			c.s.Dashed(line, other, dotted, theme.Black)
		default:
			c.s.stroke(line, solid)
		}
	}
}

// names draws the names of the curves (that of the solid one is bold) and what is read at each point.
func (c charted) names() {
	const own, other, edge, px, apart = 17, 14, 5, atlas.KeyPx, 8
	for _, p := range c.of.Points {
		c.hold(about(c.at(p.At), own+apart/2))
	}
	for _, p := range c.of.Points {
		at, round, fill := c.at(p.At), float64(other), theme.White
		if p.Own {
			round, fill = own, theme.Own
		}
		screens.Dot(c.s.Canvas, at, round, edge, fill, theme.Black)
		if p.Says != "" {
			c.near(p.Says, at, px, canvas.SansBold, round+apart)
		}
	}
	for _, v := range c.of.Curves {
		if v.Name == "" {
			continue
		}
		size, st := atlas.AxisPx, canvas.Sans
		if v.Stroke == application.Solid {
			st = canvas.SansBold
		}
		c.near(v.Name, c.at(v.Named), size, st, apart)
	}
}

// chart draws all of one.
func (s *sheet) chart(g layout.Experiment, of application.Chart) charted {
	c := s.scales(g, of)
	c.curves()
	c.names()
	return c
}

func sine(degrees float64) float64   { return math.Sin(degrees * math.Pi / 180) }
func cosine(degrees float64) float64 { return math.Cos(degrees * math.Pi / 180) }
