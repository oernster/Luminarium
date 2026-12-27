package paint

import (
	"image"
	"math"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// shining draws a small lamp: a disc with rays round it.
func (s *sheet) shining(at [2]float64, round float64) {
	const rays, turn, from, to, line, edge = 12, 360 / 12, 1.35, 1.8, 6, 5
	for i := range rays {
		way := float64(turn*i) + turn/2
		s.stroke(points{polar(at, round*from, way), polar(at, round*to, way)}, line)
	}
	screens.Dot(s.Canvas, at, round+edge/2, edge, theme.Lamp, theme.Black)
}

// between is an arrow at each end of a line that measures something, with a stop past each.
func (s *sheet) between(from, to, y float64) {
	const line, head, stop, wide = 5, 22, 26, 4
	middle := [2]float64{(from + to) / 2, y}
	for _, x := range []float64{from, to} {
		pointed(s.Canvas, middle, [2]float64{x, y}, line, head, theme.Black)
		s.Line(x, y-stop, x, y+stop, wide, theme.Black)
	}
}

// surfacePage draws a surface that a lamp shines on (tilted as it is set) and charts its light
// (FR-084).
func (s *sheet) surfacePage(g layout.Experiment, page application.LaboratoryPage) {
	const (
		lampX, lampDown, percent = 110, 52, 100
		half, normal, round      = 190, 210, 100
		line, casing, white      = 4, 22, 12
		lampRound, lampUp        = 38, 96
		toDistance, under        = 74, 50
		angleAt, drop            = 142, 14
		aside, down, beside      = 20, 50, 16
	)
	r, of := g.Drawing, page.Surface
	surfaceX := 270
	if !s.g.Wide() {
		surfaceX = 230
	}
	s.drawing(r)
	lamp := [2]float64{float64(r.Min.X + lampX), float64(r.Min.Y + r.Dy()*lampDown/percent)}
	at, tilt := [2]float64{float64(r.Max.X - surfaceX), lamp[1]}, float64(of.Tilt)
	top, foot := polar(at, half, upright-tilt), polar(at, half, -upright-tilt)
	s.Polygon(points{lamp, top, foot}, theme.Lamp)
	s.stroke(points{top, lamp, foot}, line)
	s.Dashed(points{{at[0], at[1] - half}, {at[0], at[1] + half}}, line, fine, theme.Black)
	s.stroke(points{top, foot}, casing)
	screens.Strokes(s.Canvas, theme.White, white, points{top, foot})
	stands := polar(at, normal, 180-tilt)
	pointed(s.Canvas, at, stands, line+1, casing, theme.Black)
	s.stroke(arc(at, round, 180-tilt, 180), line+1)
	s.shining(lamp, lampRound)

	l := s.labelling(r)
	y := float64(r.Max.Y - toDistance)
	l.keep(points{top, foot}, points{at, stands}, arc(at, round, 180-tilt, 180), points{{lamp[0], y}, {at[0], y}})
	l.hold(about(lamp, lampRound*2))
	l.put(of.Intensity, image.Pt(int(lamp[0]), int(lamp[1])-lampUp), atlas.KeyPx, canvas.SansBold, canvas.Middle)
	s.between(lamp[0], at[0], y)
	l.put(of.Distance, image.Pt(int(lamp[0]+at[0])/2, int(y)+under), atlas.KeyPx, canvas.SansBold, canvas.Middle)
	said := of.Whole
	if s.WidthOf(said, atlas.AppNamePx, canvas.Sans) > r.Dx()-2*aside {
		said = of.Brief
	}
	l.put(said, image.Pt(r.Max.X-aside, r.Min.Y+down), atlas.AppNamePx, canvas.Sans, canvas.End)
	q := polar(at, angleAt, 180-tilt/2)
	l.put(of.Tilted, image.Pt(int(q[0]), int(q[1])+drop), atlas.KeyPx, canvas.SansBold, canvas.Middle)
	l.put(of.Normal, image.Pt(int(stands[0])-drop, int(stands[1])+4), atlas.AppNamePx, canvas.Sans, canvas.End)
	// What the dashed line shows stands at its top; it stands at its foot where the surface is in the way.
	const step, high, low = 42, 8, -58
	facing, x := s.Broken(of.Facing, surfaceX-beside-aside, atlas.AppNamePx, canvas.Sans), int(at[0])+beside
	first := int(at[1]) - half + high
	for i, words := range facing {
		if !l.free(l.boxed(words, image.Pt(x, first+step*i), atlas.AppNamePx, canvas.Sans, canvas.Start)) {
			first = int(at[1]) + half + low
			break
		}
	}
	for i, words := range facing {
		l.put(words, image.Pt(x, first+step*i), atlas.AppNamePx, canvas.Sans, canvas.Start)
	}
	s.chart(g, page.Chart)
}

// sizePage draws a display with one of its pixels, the angle that takes up and what an ideal lens
// tells apart (FR-085).
func (s *sheet) sizePage(g layout.Experiment, page application.LaboratoryPage) {
	r, of := g.Drawing, page.Size
	s.drawing(r)
	places := struct {
		panel      image.Rectangle // the most a display may take up
		toSize     int             // from one line under it to the next
		pixelX     int
		pixelRoom  int
		pixelY     int
		lensY      int
		px         int
		angleDrop  int
		smallDrop  int
		scaleX, up int
		scale      canvas.Anchor
	}{screens.Rect(r.Min.X+96, r.Min.Y+44, 300, 400), 38, r.Min.X + 500, 470, r.Min.Y + 112, r.Min.Y + 380, atlas.AxisPx, 44, 126, r.Max.X - 20, 14, canvas.End}
	if !s.g.Wide() {
		places.panel, places.toSize = screens.Rect(r.Min.X+84, r.Min.Y+170, 255, 340), 42
		places.pixelX, places.pixelRoom, places.pixelY, places.lensY = r.Min.X+384, 362, r.Min.Y+144, r.Min.Y+500
		places.px, places.angleDrop, places.smallDrop = atlas.LeastPx, 92, 174
		places.scaleX, places.up, places.scale = r.Min.X+20, 22, canvas.Start
	}
	s.display(places.panel, places.toSize, of)

	const (
		pixel, line, eye     = 96, 5, 14
		over, under, end     = 20, 44, 20
		lensAt, spread, mark = .52, 60, 12
		lensTall, bulge      = 90, 17
		left, anglePx, parts = 4, 40, 12
	)
	x, y := places.pixelX, places.pixelY
	room, angleX := r.Max.X-x-6, x+places.pixelRoom-end
	box := screens.Rect(x, y-pixel/2, pixel, pixel)
	tip := [2]float64{float64(angleX), float64(y)}
	s.Panel(box, 0, line, theme.Pixel, theme.Black)
	s.stroke(points{{float64(box.Max.X), float64(box.Min.Y)}, tip, {float64(box.Max.X), float64(box.Max.Y)}}, line)
	s.Disc(tip[0], tip[1], eye, theme.Black)
	s.over(of.Pixel, image.Pt(x-left, box.Min.Y-over), room, places.px)
	away := of.Away
	if places.angleDrop == under && s.WidthOf(away, places.px, canvas.Sans)+s.WidthOf(of.Angle, anglePx, canvas.SansBold)+under > places.pixelRoom {
		away = of.Far // the two share a line
	}
	s.Label(away, image.Pt(x-left, box.Max.Y+under), room, places.px, canvas.Sans, canvas.Start)
	s.Label(of.Angle, image.Pt(angleX+6, box.Max.Y+places.angleDrop), places.pixelRoom, anglePx, canvas.SansBold, canvas.End)

	ly := float64(places.lensY)
	lens := float64(x) + float64(places.pixelRoom)*lensAt
	for _, k := range []float64{-1, 1} {
		start := [2]float64{float64(x), ly - k*spread}
		way := points{start, {float64(angleX), ly + k*spread*(float64(angleX)-lens)/(lens-float64(x))}}
		if k > 0 {
			s.stroke(way, line-1)
		} else {
			s.Dashed(way, line-1, fine, theme.Black)
		}
		screens.Dot(s.Canvas, [2]float64{start[0] + 6, start[1]}, mark+2, line-1, theme.Lamp, theme.Black)
	}
	var glass points
	for _, side := range []float64{1, -1} {
		for i := -parts; i <= parts; i++ {
			v := side * float64(i) / parts // of its height, from its middle
			glass = append(glass, [2]float64{lens + side*bulge*(1-v*v), ly + lensTall*v})
		}
	}
	edged(s.Canvas, glass, theme.Glass, line)
	s.over(of.Opening, image.Pt(x-left, places.lensY-lensTall-end+left), room, places.px)
	s.Label(of.Lens, image.Pt(x-left, places.lensY+lensTall+namePx), room, places.px, canvas.Sans, canvas.Start)
	s.Label(of.Smallest, image.Pt(angleX+6, places.lensY+places.smallDrop), places.pixelRoom, anglePx, canvas.SansBold, canvas.End)
	s.Label(of.Scale, image.Pt(places.scaleX, r.Max.Y-places.up), room, atlas.LeastPx, canvas.Sans, places.scale)
	s.chart(g, page.Chart)
}

// over writes words whose last line stands at a baseline, on two lines where one is too short: they
// part after their comma.
func (s *sheet) over(words string, at image.Point, room, px int) {
	const step = 38
	lines := []string{words}
	if s.WidthOf(words, px, canvas.Sans) > room {
		lines = strings.SplitAfter(words, ", ")
	}
	for i, l := range lines {
		s.Label(l, at.Sub(image.Pt(0, step*(len(lines)-1-i))), room, px, canvas.Sans, canvas.Start)
	}
}

// display draws one in its own shape as large as r lets it be, with its sizes beside it.
func (s *sheet) display(r image.Rectangle, step int, of application.SizeDrawing) {
	const edge, line, thinnest, below, aside, px = 8, 5, 12, 46, 28, 36
	fits := math.Min(float64(r.Dx())/float64(of.Across), float64(r.Dy())/float64(of.Down))
	w, h := max(thinnest, int(fits*float64(of.Across))), max(thinnest, int(fits*float64(of.Down)))
	box := screens.Rect(r.Min.X, r.Min.Y+(r.Dy()-h)/2, w, h)
	s.Fill(box, theme.White)
	under := max(s.WidthOf(of.Wide, px, canvas.Sans), s.WidthOf(of.Broad, toldPx, canvas.Sans))
	x, y := r.Min.X+max(w, under)/2, box.Max.Y+below
	diagonal := points{{float64(box.Min.X), float64(box.Max.Y)}, {float64(box.Max.X), float64(box.Min.Y)}}
	at := image.Pt(box.Min.X+w/2, box.Min.Y+h/2+14)
	if wide := s.WidthOf(of.Diagonal, atlas.SmallPx, canvas.SansBold); wide+edge > w || h < atlas.SmallPx+edge {
		// It has no room within, so it stands beside or over what it measures.
		at.Y = box.Min.Y - 18
		if h > w {
			at = image.Pt(box.Max.X+aside+wide/2, box.Min.Y+h/2)
		}
	}
	s.Dashed(diagonal, line, screens.Dashes{On: 16, Off: 12}, theme.Black)
	framed(s.Canvas, box, edge)
	s.Haloed(of.Diagonal, at, atlas.SmallPx, canvas.SansBold, canvas.Middle)
	room := r.Dx() + aside + aside
	s.Shrunk(of.Wide, image.Pt(x, y), room, canvas.Sans, canvas.Middle, px, atlas.LeastPx)
	s.Shrunk(of.Broad, image.Pt(x, y+step), room, canvas.Sans, canvas.Middle, toldPx, atlas.LeastPx)
	s.upward(of.Tall+", "+of.High, image.Pt(box.Min.X-aside, r.Min.Y+r.Dy()/2), r.Dy()+aside+aside)
}

// upward draws words that are read from below to above, at is the middle of their baseline.
func (s *sheet) upward(words string, at image.Point, room int) {
	const over, under, percent = 78, 24, 100
	px := s.Fitting(words, room, canvas.Sans, toldPx, atlas.LeastPx)
	w, up, down := s.WidthOf(words, px, canvas.Sans), px*over/percent, px*under/percent
	if w > room {
		s.Cut = append(s.Cut, words)
	}
	level := canvas.NewWhite(s.fonts, w, up+down)
	level.StyledText(words, 0, up, px, canvas.Sans, theme.Black, canvas.Start)
	turned := image.NewRGBA(image.Rect(0, 0, up+down, w))
	for y := range up + down {
		for x := range w {
			turned.SetRGBA(y, w-1-x, level.Img.RGBAAt(x, y))
		}
	}
	s.Picture(turned, screens.Rect(at.X-up, at.Y-w/2, up+down, w))
}
