package paint

import (
	"fmt"
	"image"
	"math"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/pixels"
	"luminarium/internal/ui/theme"
)

// PixelsShow shows a layout by its place.
const PixelsShow = PixelsActs

// Pixels draws the page of the layouts of pixels (FR-028).
func (p *Painter) Pixels(h worded.Head, of application.PixelsPage) atlas.Drawn {
	s := p.head(h)
	for i, r := range p.g.Pixels.Tiles {
		if i < len(of.All) {
			s.pixelsChoice(&of.All[i], r, i == of.At)
			s.Spot(r, PixelsShow, i)
		}
	}
	l := &of.All[of.At]
	wide := s.pixelsLarge(l)
	s.pixelsTold(of, l, wide)
	const placePx = 48
	s.Arrow(p.g.Pixels.Ends[0], -1, true, atlas.Move, -1)
	s.Arrow(p.g.Pixels.Ends[1], 1, true, atlas.Move, 1)
	s.Say(of.Place, p.g.Pixels.Place, placePx, canvas.SansBold, theme.Black, canvas.Middle)
	return s.Finish(h)
}

// pixelsChoice draws the tile of a layout, white on black where it is the one showing.
func (s *sheet) pixelsChoice(of *pixels.Layout, r image.Rectangle, on bool) {
	const grain, letterPx, frame, air, from, step = .7, 30, 5, 14, 36, 32
	g := s.g.Pixels
	ink := theme.Black
	if on {
		s.Fill(r, theme.Black)
		ink = theme.White
	} else {
		s.Card(r)
	}
	at := r.Inset(g.Inside)
	at.Max.Y = r.Max.Y - g.Foot
	box, _ := s.pixels(of, at, of.Shown, grain, letterPx)
	if on {
		s.Outline(box, frame, theme.White)
	}
	room := r.Dx() - 2*air
	px := s.Fitting(of.Name, room, canvas.SansBold, from, atlas.LeastPx)
	lines := []string{of.Name}
	if s.WidthOf(of.Name, px, canvas.SansBold) > room {
		lines = s.Broken(of.Name, room, px, canvas.SansBold)
	}
	first := r.Max.Y - g.Foot/2 - (len(lines)-1)*step/2 + screens.LabelDrop(px)
	for i, l := range lines {
		y := first + i*step
		if s.WidthOf(l, px, canvas.SansBold) > room || y > r.Max.Y {
			s.Cut = append(s.Cut, of.Name)
		}
		s.Say(l, image.Pt(r.Min.X+r.Dx()/2, y), px, canvas.SansBold, ink, canvas.Middle)
	}
}

// pixelsLarge draws the layout showing with the line round one pixel; it answers how many pixels of the
// tablet are within that line.
func (s *sheet) pixelsLarge(of *pixels.Layout) int {
	const grain, letterPx, under, over = 1, 48, 16, 9
	g := s.g.Pixels
	box, k := s.pixels(of, g.Large, g.Showing, grain, letterPx)
	least, most := math.Inf(1), math.Inf(-1)
	line := mapped(of.Outline, func(q outlines.Point) [2]float64 {
		least, most = min(least, q[0]), max(most, q[0])
		return [2]float64{float64(box.Min.X) + q[0]*k, float64(box.Min.Y) + q[1]*k}
	})
	c := s.clipped(box)
	screens.Strokes(c, theme.Black, under, closed(line))
	screens.Strokes(c, theme.White, over, closed(line))
	return int(math.Round((most - least) * k))
}

// pixelsTold is what is said of the layout, the key of its colours and what of the drawing was chosen
// here. A layout with much to tell has it in a smaller hand.
func (s *sheet) pixelsTold(of application.PixelsPage, l *pixels.Layout, wide int) {
	const wholePx, down, headPx, notePx, noteStep, key, side, after, note, least, lines = 44, 56, 36, 34, 42, 24, 50, 76, 44, 34, 20
	g := s.g.Pixels
	c := g.Whole
	s.Shrunk(l.Whole, image.Pt(c.X, c.TitleY), c.Room, canvas.SansBold, canvas.Start, wholePx, atlas.AxisPx)
	words := strings.Join(of.Told, " ")
	chosen := strings.Join([]string{of.Chosen, fmt.Sprintf(of.Outline, wide), of.Panel}, " ")
	tail := key + side + after + note + len(s.Broken(chosen, c.Room, notePx, canvas.Sans))*noteStep - noteStep
	px, step := atlas.KeyPx, g.Step
	for px > least && c.TitleY+down+len(s.Broken(words, c.Room, px, canvas.Sans))*step-step+tail > s.g.End() {
		px, step = px-1, step-1
	}
	y := s.Para(words, image.Pt(c.X, c.TitleY+down), c.Room, lines, px, step) - step + key
	colours := l.Colours()
	for i, r := range atlas.Grid(image.Rect(c.X, y, c.X+c.Room, y+side), len(colours), 1, 0) {
		s.pixelsKey(colours[i], image.Rect(r.Min.X, r.Min.Y, r.Min.X+side, r.Max.Y), r.Dx())
	}
	y += side + after
	s.Say(of.Heads, image.Pt(c.X, y-note/4), headPx, canvas.SansBold, theme.Black, canvas.Start)
	if y = s.Para(chosen, image.Pt(c.X, y+note-note/4), c.Room, lines, notePx, noteStep); y-noteStep > s.g.End() {
		s.Cut = append(s.Cut, "what is told of "+l.Name)
	}
}

// pixelsKey is one colour of the key: its pattern, its letter and its name.
func (s *sheet) pixelsKey(of pixels.Part, r image.Rectangle, room int) {
	const grain, edge, toWords, px = 1, 4, 12, 34
	square := outlines.Shape{Outline: []outlines.Point{{0, 0}, {1, 0}, {1, 1}, {0, 1}}}
	shaped(s.Canvas, square, func(q outlines.Point) [2]float64 {
		return [2]float64{float64(r.Min.X) + q[0]*float64(r.Dx()), float64(r.Min.Y) + q[1]*float64(r.Dy())}
	}, patterned(of.Colour, mechanisms.Pattern(of.Pattern), grain), edge)
	at := image.Pt(r.Max.X+toWords, r.Min.Y+r.Dy()/2+screens.LabelDrop(px))
	s.Label(of.Letter()+" "+of.Name, at, room-r.Dx()-toWords, px, canvas.SansBold, canvas.Start)
}
