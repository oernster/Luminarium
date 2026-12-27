package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/ui/theme"
)

// laserMarks are the wavelengths written over the axis, three powers of ten apart.
var laserMarks = []string{"1 pm", "1 nm", "1 µm", "1 mm", "1 m", "1 km"}

// laserAxis is the whole axis with its bands. Where the family lies stands under it.
func (s *sheet) laserAxis(of application.LaserPage, hues []spectrum.Hue) {
	const (
		edge, thin, markPx, markUp    = 5, 4, 38, 36
		tick, least, every, namePx    = 20, 12, 3, 34
		leastPx, air, two, inTwo, end = 30, 14, 16, 32, 2
	)
	r := s.g.Lasers.One.Axis
	s.Panel(r, 0, edge, theme.White, theme.Black)
	x := func(m laboratory.Metres) int { return r.Min.X + int(of.Axis.Share(m)*float64(r.Dx())+.5) }
	powers := (len(laserMarks) - 1) * every
	for i := range powers + 1 {
		at, tall := float64(r.Min.X)+float64(i*r.Dx())/float64(powers), least
		if i%every == 0 {
			tall = tick
			a := canvas.Middle
			switch i {
			case 0:
				a = canvas.Start
			case powers:
				a = canvas.End
			}
			s.Say(laserMarks[i/every], image.Pt(int(at), r.Min.Y-markUp), markPx, canvas.SansBold, theme.Black, a)
		}
		s.Line(at, float64(r.Min.Y-tall), at, float64(r.Min.Y), thin, theme.Black)
	}
	s.visible(r, of.Axis, hues, 0)
	here := s.laserHere(of, x)
	for _, b := range of.Bands {
		box := image.Rect(x(b.Axis.From), r.Min.Y, x(b.Axis.To), r.Max.Y)
		framed(s.Canvas, box, thin)
		if b.Name == "" {
			continue
		}
		mid, room := image.Pt(box.Min.X+box.Dx()/2, r.Min.Y+r.Dy()/2), box.Dx()-air
		if px := s.Fitting(b.Name, room, canvas.Sans, namePx, leastPx); s.WidthOf(b.Name, px, canvas.Sans) <= room {
			s.Say(b.Name, mid.Add(image.Pt(0, screens.LabelDrop(px))), px, canvas.Sans, theme.Black, canvas.Middle)
			continue
		}
		if lines := s.Broken(b.Name, room, leastPx, canvas.Sans); len(lines) == end && max(s.WidthOf(lines[0], leastPx, canvas.Sans), s.WidthOf(lines[1], leastPx, canvas.Sans)) <= room {
			for i, l := range lines {
				s.Say(l, mid.Add(image.Pt(0, screens.LabelDrop(leastPx)-two+i*inTwo)), leastPx, canvas.Sans, theme.Black, canvas.Middle)
			}
			continue
		}
		s.laserUnder(b.Name, mid, here)
	}
	framed(s.Canvas, r, edge)
}

// laserUnder writes the name of a band with no room for it under the axis, with a line from the band to
// it, clear of the words on where the family lies.
func (s *sheet) laserUnder(name string, from image.Point, here image.Rectangle) {
	const px, down, dot, wide, drop, air = 32, 38, 8, 3, 6, 14
	r := s.g.Lasers.One.Axis
	long := s.WidthOf(name, px, canvas.Sans)
	at := image.Pt(max(r.Min.X, from.X-long/2), r.Max.Y+down)
	box := func() image.Rectangle { return image.Rect(at.X-air, r.Max.Y, at.X+long+air, at.Y+1) }
	if box().Overlaps(here) {
		at.X = here.Min.X - long - air
	}
	if at.X < r.Min.X {
		s.Cut = append(s.Cut, name)
	}
	s.Disc(float64(from.X), float64(from.Y+dot), dot, theme.Black)
	s.Line(float64(from.X), float64(from.Y+dot), float64(min(max(from.X, at.X+dot), at.X+long-dot)), float64(r.Max.Y+drop), wide, theme.Black)
	s.Label(name, at, r.Dx(), px, canvas.Sans, canvas.Start)
}

// laserHere marks where the family lies: a mark for each wavelength and a bracket for a stretch. The words
// stand beside them. It answers the room it took.
func (s *sheet) laserHere(of application.LaserPage, x func(laboratory.Metres) int) image.Rectangle {
	const px, down, reach, tall, gap, beside, bracket, narrow = 34, 34, 15, 26, 5, 14, 6, 12
	r := s.g.Lasers.One.Axis
	top, foot := float64(r.Max.Y+gap), float64(r.Max.Y+gap+tall)
	from, to := r.Max.X, r.Min.X
	for _, a := range of.Lies {
		left, right := float64(x(a.From)), float64(x(a.To))
		if right-left < narrow {
			mid := (left + right) / 2
			s.Polygon(points{{mid, top}, {mid - reach, foot}, {mid + reach, foot}}, theme.Black)
			left, right = mid-reach, mid+reach
		} else {
			screens.Strokes(s.Canvas, theme.Black, bracket, points{{left, top}, {left, foot}, {right, foot}, {right, top}})
		}
		from, to = min(from, int(left)), max(to, int(right))
	}
	long := s.WidthOf(of.Here, px, canvas.SansBold)
	if len(of.Lies) == 0 {
		from, to = r.Max.X-long, r.Max.X-long-beside
	}
	at := image.Pt(to+beside, r.Max.Y+down)
	if at.X+long > r.Max.X {
		at.X = from - beside - long
	}
	s.Label(of.Here, at, r.Dx(), px, canvas.SansBold, canvas.Start)
	return image.Rect(min(from, at.X)-beside, r.Max.Y, max(to, at.X+long), at.Y)
}
