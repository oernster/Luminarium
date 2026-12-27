package paint

import (
	"image"
	"math"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/pixels"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/ui/theme"
)

// tileGrain is how coarse the patterns and the lines of a drawing on a tile are.
const tileGrain = .8

// tile draws what a subject is about.
func (p *Painter) tile(s *sheet, of application.Subject, r image.Rectangle, page application.FrontPage) {
	const apart, faces = 14, 12
	switch of {
	case application.Light:
		p.photographed(s, page.Lamps, r, apart)
	case application.Displays:
		s.pixelsTile(r, page.Pixels)
	case application.Spectrum:
		s.axisTile(r, page.Hues)
	case application.Lasers:
		if page.Laser != nil {
			s.stage(page.Laser, r, tileGrain)
		}
	case application.Collection:
		p.photographed(s, page.Objects, r, apart)
	case application.Timeline:
		s.timelineTile(r, page.Years)
	case application.People:
		p.photographed(s, page.Faces, r, faces)
	case application.Science:
		s.scienceTile(r)
	case application.Optics:
		s.component(opticLens, r)
	case application.Detectors:
		s.sensorTile(r)
	case application.Laboratory:
		const between = 50
		halves := atlas.Grid(r, 2, 1, between)
		s.laboratoryTile(halves[0], page.Border)
		s.slitsCard(halves[1], page.Slits, page.Reach)
	}
}

// photographed shows small photographs side by side.
func (p *Painter) photographed(s *sheet, keys []string, r image.Rectangle, apart int) {
	var shown []atlas.Shown
	for i, box := range atlas.Grid(r, len(keys), 1, apart) {
		shown = append(shown, atlas.Shown{Key: keys[i], Held: true, Box: box})
	}
	s.Photographs(p.photographs, true, false, shown...)
}

func (s *sheet) pixelsTile(r image.Rectangle, of *pixels.Layout) {
	const down, letterPx = 2, 34
	if of != nil {
		s.pixels(of, r, [2]float64{down * float64(r.Dx()) / float64(r.Dy()), down}, tileGrain, letterPx)
	}
}

// visible draws the hues of the light that eyes see on an axis that r shows, with a line of width
// edge round each; none for 0.
func (s *sheet) visible(r image.Rectangle, axis spectrum.Axis, hues []spectrum.Hue, edge float64) {
	x := func(nm int) int {
		return r.Min.X + int(axis.Share(laboratory.Metres(nm)*laboratory.Nanometre)*float64(r.Dx())+.5)
	}
	for _, h := range hues {
		box := image.Rect(x(h.From), r.Min.Y, x(h.To), r.Max.Y)
		if s.Fill(box, theme.Named(h.Colour)); edge > 0 {
			framed(s.Canvas, box, edge)
		}
	}
}

// axisTile shows the whole axis with the visible part at its true width, then that part magnified.
func (s *sheet) axisTile(r image.Rectangle, hues []spectrum.Hue) {
	const (
		over, bar, low, strip = 20, 22, 66, 30 // in hundredths of the height
		edge, tick, wide      = 4, 12, 3
		large, every          = 22, 3
		powers                = 15 // of ten along the axis
	)
	down := func(hundredths int) int { return r.Min.Y + r.Dy()*hundredths/hundred }
	whole := image.Rect(r.Min.X, down(over), r.Max.X, down(over+bar))
	s.Panel(whole, 0, edge, theme.White, theme.Black)
	for i := 1; i < powers; i++ {
		x, tall := float64(r.Min.X)+float64(r.Dx()*i)/powers, tick
		if i%every == 0 {
			tall = large
		}
		s.Line(x, float64(whole.Max.Y), x, float64(whole.Max.Y-tall), wide, theme.Black)
	}
	s.visible(whole, spectrum.Whole, hues, 0)
	foot := down(low)
	for from, to := range map[laboratory.Metres]int{spectrum.Seen.From: r.Min.X, spectrum.Seen.To: r.Max.X} {
		s.Line(float64(r.Min.X)+spectrum.Whole.Share(from)*float64(r.Dx()), float64(whole.Max.Y), float64(to), float64(foot), wide, theme.Black)
	}
	s.visible(image.Rect(r.Min.X, foot, r.Max.X, down(low+strip)), spectrum.Seen, hues, wide)
}

// timelineTile shows a mark for each moment.
func (s *sheet) timelineTile(r image.Rectangle, years []int) {
	const (
		aside, down, tall = 4, 66, 42 // the last two in hundredths of the height
		low, high         = 1000, 2025
		wide, line        = 4, 5
		tick, wordsDown   = 14, 50
	)
	x, w := float64(r.Min.X+aside), float64(r.Dx()-aside-aside)
	y := float64(r.Min.Y + r.Dy()*down/hundred)
	at := func(year int) float64 { return x + float64(year-low)/(high-low)*w }
	for _, v := range years {
		s.Line(at(v), y-float64(r.Dy()*tall/hundred), at(v), y, wide, theme.Dated)
	}
	s.Line(x, y, x+w, y, line, theme.Black)
	for _, v := range []struct {
		year int
		name string
		a    canvas.Anchor
	}{{low, "1000", canvas.Start}, {1500, "1500", canvas.Middle}, {2000, "2000", canvas.End}} {
		s.Line(at(v.year), y, at(v.year), y+tick, line, theme.Black)
		s.Say(v.name, image.Pt(int(at(v.year)), int(y)+wordsDown), atlas.LeastPx, canvas.Sans, theme.Black, v.a)
	}
}

// sensorTile shows the pixels of a detector, darker where less light fell.
func (s *sheet) sensorTile(r image.Rectangle) {
	const across, down, edge = 6, 4, 4
	side := min(r.Dx()/across, r.Dy()/down)
	at := r.Min.Add(image.Pt((r.Dx()-side*across)/2, (r.Dy()-side*down)/2))
	for i, cell := range atlas.Grid(image.Rectangle{Min: at, Max: at.Add(image.Pt(side*across, side*down))}, across, down, 0) {
		const wide, midX, midY = 5., 2, 1.4
		x, y := float64(i%across)-midX, float64(i/across)-midY
		s.Panel(cell, 0, edge, theme.Shade(math.Exp(-(x*x+y*y)/wide)), theme.Black)
	}
}
