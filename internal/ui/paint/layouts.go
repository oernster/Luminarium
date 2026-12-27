package paint

import (
	"image"
	"math"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/domain/pixels"
	"luminarium/internal/ui/theme"
)

// clipped is the part of the frame within r: nothing drawn on it leaves r.
func (s *sheet) clipped(r image.Rectangle) canvas.Canvas {
	part, _ := s.Img.SubImage(r).(*image.RGBA)
	return canvas.Over(s.fonts, part)
}

// letter is that of a coloured part with the middle of where it stands.
type letter struct {
	at   [2]float64
	name string
}

// pixels draws so many of a layout's pixels across and down in the middle of r, dark between the
// parts, with the letter of its colour on each part that has all its room for it (FR-029). It
// answers the box it took with how large a pixel is, for the line round one.
func (s *sheet) pixels(of *pixels.Layout, r image.Rectangle, shown [2]float64, grain float64, letterPx int) (box image.Rectangle, k float64) {
	const thin, edge = 1, 4
	k = math.Min(float64(r.Dx())/shown[0], float64(r.Dy())/shown[1])
	size := image.Pt(int(shown[0]*k), int(shown[1]*k))
	from := r.Min.Add(r.Size().Sub(size).Div(2))
	box = image.Rectangle{Min: from, Max: from.Add(size)}
	s.Fill(box, theme.Black)
	c := s.clipped(box)
	var letters []letter
	// A cell more on each side: a part may stand on the edge of its own.
	for row := -1; row <= int(math.Ceil(shown[1]/of.Cell[1])); row++ {
		for column := -1; column <= int(math.Ceil(shown[0]/of.Cell[0])); column++ {
			at := func(q outlines.Point) [2]float64 {
				return [2]float64{float64(from.X) + (q[0]+float64(column)*of.Cell[0])*k, float64(from.Y) + (q[1]+float64(row)*of.Cell[1])*k}
			}
			for _, p := range of.Parts {
				fill := patterned(p.Colour, mechanisms.Pattern(p.Pattern), grain)
				for _, g := range p.Shapes {
					ring := mapped(g.Outline, at)
					if !canvas.Bounds(ring).Overlaps(box) {
						continue
					}
					shaped(c, g, at, fill, thin)
					if m := middle(ring); image.Pt(int(m[0]), int(m[1])).In(box.Inset(letterPx * 3 / 5)) {
						letters = append(letters, letter{m, p.Letter()})
					}
				}
			}
		}
	}
	for _, l := range letters {
		s.lettered(l, letterPx)
	}
	framed(c, box, 2*edge) // whose outer half is clipped
	return box, k
}

// lettered writes a letter on a white square.
func (s *sheet) lettered(l letter, px int) {
	const beside, drop, wide = 4, .36, .42
	aside := max(s.StyledWidth(l.name, px, canvas.SansBold)/2+beside, int(wide*float64(px)))
	x, y := int(l.at[0]), int(l.at[1])
	s.Fill(image.Rect(x-aside, y-px/2, x+aside, y+px/2), theme.White)
	s.Say(l.name, image.Pt(x, y+int(drop*float64(px))), px, canvas.SansBold, theme.Black, canvas.Middle)
}

// middle is the centre of a shape's area.
func middle(of points) [2]float64 {
	var area, x, y float64
	for i, a := range of {
		b := of[(i+1)%len(of)]
		cross := a[0]*b[1] - b[0]*a[1]
		area, x, y = area+cross/2, x+(a[0]+b[0])*cross/6, y+(a[1]+b[1])*cross/6
	}
	return [2]float64{x / area, y / area}
}
