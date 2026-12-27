package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/domain/outlines"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/ui/theme"
)

// stage draws one of a mechanism in the middle of r as large as fits, with no words: its surfaces,
// then its lines (FR-023). grain is how coarse the patterns and how thick the lines are, 1 on a page
// of its own. It answers where a place of the drawing stands on the page.
func (s *sheet) stage(of *mechanisms.Stage, r image.Rectangle, grain float64) func(outlines.Point) [2]float64 {
	const edge = 4
	box := of.Box()
	wide, tall := box[2]-box[0], box[3]-box[1]
	k := math.Min(float64(r.Dx())/wide, float64(r.Dy())/tall)
	left, top := float64(r.Min.X)+(float64(r.Dx())-wide*k)/2, float64(r.Min.Y)+(float64(r.Dy())-tall*k)/2
	at := func(q outlines.Point) [2]float64 {
		return [2]float64{left + (q[0]-box[0])*k, top + (q[1]-box[1])*k}
	}
	for _, v := range of.Surfaces {
		fill := patterned(v.Colour, v.Pattern, grain)
		for _, g := range v.Shapes {
			shaped(s.Canvas, g, at, fill, edge*grain)
		}
	}
	for _, l := range of.Lines {
		s.lined(l, mapped(l.Points, at), grain)
	}
	return at
}

// drawn is how a style is drawn: how wide, how wide the paler line under it is, where there is one,
// and its dashes.
type drawn struct {
	width, casing float64
	dashes        screens.Dashes
	waves         bool // on a straight way
}

var styles = map[mechanisms.Style]drawn{
	mechanisms.Wire:    {width: 4.5},
	mechanisms.Thin:    {width: 2.5, dashes: screens.Dashes{On: 12, Off: 10}},
	mechanisms.Light:   {width: 5, casing: 11, waves: true},
	mechanisms.Hidden:  {width: 5, casing: 11, dashes: screens.Dashes{On: 12, Off: 8}, waves: true},
	mechanisms.Charge:  {width: 5, casing: 11, dashes: screens.Dashes{On: 6, Off: 7}},
	mechanisms.Current: {width: 8, casing: 14},
}

// lined draws a line in its style. One that moves ends in an arrow.
func (s *sheet) lined(l mechanisms.Line, of points, grain float64) {
	const (
		head, most, broad, headEdge = 24, .6, .5, 2
		swing, turn                 = 7, 34
	)
	as, col, under := styles[l.Style], theme.Named(l.Colour), theme.White
	line := func(of points, width float64, col color.Color, d screens.Dashes) {
		if d.On == 0 {
			screens.Strokes(s.Canvas, col, width*grain, of)
			return
		}
		screens.Dashed(s.Canvas, of, width*grain, screens.Dashes{On: d.On * grain, Off: d.Off * grain}, col)
	}
	if !l.Style.Moves() {
		line(of, as.width, col, as.dashes)
		return
	}
	if col == theme.White {
		under = theme.Black
	}
	last, tip := of[len(of)-2], of[len(of)-1]
	_, _, long := along(last, tip)
	shape, base := headed(last, tip, math.Min(head*grain, long*most), broad)
	body := append(of[:len(of)-1:len(of)-1], base)
	if as.waves && len(of) == 2 {
		_, _, long = along(last, base)
		body = waving(last, base, swing*grain, max(1, int(math.Round(long/(turn*grain)))))
	}
	line(body, as.casing, under, screens.Dashes{})
	line(body, as.width, col, as.dashes)
	s.Polygon(shape, col)
	screens.Strokes(s.Canvas, under, headEdge*grain, closed(shape))
}
