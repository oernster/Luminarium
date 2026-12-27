package paint

import (
	"image"
	"image/color"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/ui/theme"
)

// How much of the way to the next lamp one takes: lit, waiting for its row and dark.
const (
	matrixLit   = .4
	matrixWaits = .36
	matrixDark  = .18
)

// matrixGrid draws the board with what is done to it (FR-081). The board answers as a whole: the page
// asks for the lamp nearest to where it was tapped.
func (s *sheet) matrixGrid(of application.MatrixGrid, told application.MatrixTold) {
	g := s.g.Matrix.Grid
	first, side, board := g.Lamps(of.Across, of.Down)
	s.Fill(board, theme.Black)
	at := func(column, row int) [2]float64 {
		return [2]float64{float64(first.X) + (float64(column)+.5)*side, float64(first.Y) + (float64(row)+.5)*side}
	}
	for i, hue := range of.Lamps {
		if p := at(i%of.Across, i/of.Across); hue == "" {
			s.Disc(p[0], p[1], matrixDark*side, theme.Grey)
		} else {
			s.Disc(p[0], p[1], matrixLit*side, theme.Named(hue))
		}
	}
	const wide = 5
	c, reach := at(of.Column, of.Row), side/2
	screens.Strokes(s.Canvas, theme.White, wide, closed(points{{c[0] - reach, c[1] - reach}, {c[0] + reach, c[1] - reach}, {c[0] + reach, c[1] + reach}, {c[0] - reach, c[1] + reach}}))
	s.Spot(board, MatrixLamp, 0)
	s.matrixControls(of)
	const step, px, up = 62, 40, 60
	s.Rows(of.Facts, g.Facts, g.Facts.TitleY, step, g.Told.TitleY-up+atlas.LeastPx, px)
	as := matrixHand{formula: 40, words: 34, step: 42}
	if !s.g.Wide() {
		as = matrixHand{formula: 42, words: 36, step: 44}
	}
	s.matrixTold(told, as, g.Told)
}

// matrixControls are the frame's four arrows, the next lamp's channels, the glyphs and the boards.
func (s *sheet) matrixControls(of application.MatrixGrid) {
	const px = 38
	g := s.g.Matrix.Grid
	s.Arrow(g.Moves[0], -1, of.Column > 0, MatrixRight, -1)
	s.Arrow(g.Moves[1], 1, of.Column < of.Across-1, MatrixRight, 1)
	s.matrixUpright(g.Moves[2], -1, of.Row > 0)
	s.matrixUpright(g.Moves[3], 1, of.Row < of.Down-1)
	label := "Set this lamp"
	if of.Glyph >= 0 {
		label = "Place the glyph here"
	}
	s.Choice(g.Set, label, false, MatrixSet, 0)
	s.Say("Set the next lamp to:", g.Next, px, canvas.SansBold, theme.Black, canvas.Start)
	for i, c := range of.Next {
		// The third colour's: the two before are those of the page of mixing.
		place := atlas.Asks{Act: MatrixMore, At: 2*len(of.Next) + i}
		s.Stepper(g.Channels[i].Arrows, c.Code, atlas.Asks{Act: MatrixLess, At: place.At}, place)
		s.matrixBar(g.Channels[i].Bar, i, c.Light)
	}
	s.Say("Or tap a glyph, then a place for it:", g.Choose, px, canvas.SansBold, theme.Black, canvas.Start)
	for i, r := range g.Glyphs {
		s.matrixGlyph(r, of.Glyphs[matrixGlyphs[i]], matrixGlyphs[i] == of.Glyph)
		s.Spot(r, MatrixGlyph, matrixGlyphs[i])
	}
	for i, name := range application.MatrixBoards {
		s.Choice(g.Under[i], name, of.Large == (i == 1), MatrixSize, i)
	}
	s.Choice(g.Under[2], "Clear the grid", false, MatrixClear, 0)
}

// matrixUpright is an arrow up for -1 or down for 1, as large as those to the sides.
func (s *sheet) matrixUpright(r image.Rectangle, points int, leads bool) {
	const tall, tip, back, half = 104.0, 30, 22, 36
	k, ink := float64(r.Dy())/tall, screens.InkOf(leads)
	s.Panel(r, 0, screens.ButtonEdge, theme.White, ink)
	x, y, way := float64(r.Min.X+r.Dx()/2), float64(r.Min.Y+r.Dy()/2), float64(points)
	s.Polygon([][2]float64{{x, y + way*tip*k}, {x - half*k, y - way*back*k}, {x + half*k, y - way*back*k}}, ink)
	if leads {
		s.Spot(r, MatrixDown, points)
	}
}

// matrixGlyph draws the button of one, white on black where it is chosen.
func (s *sheet) matrixGlyph(r image.Rectangle, of laboratory.Glyph, on bool) {
	const most, part, air = 14.5, .42, 14
	var ink color.Color = theme.Black
	if on {
		s.Fill(r, theme.Black)
		ink = theme.White
	} else {
		s.Card(r)
	}
	// Its middle is that of the lamps it has, which may leave a row or a column free.
	var box image.Rectangle
	each := func(do func(column, row int)) {
		for row, lamps := range of.Rows {
			for column, lit := range lamps {
				if lit == '1' {
					do(column, row)
				}
			}
		}
	}
	each(func(column, row int) { box = box.Union(image.Rect(column, row, column+1, row+1)) })
	pitch := min(most, float64(r.Dx()-air)/float64(box.Dx()))
	x := float64(r.Min.X+r.Max.X)/2 - float64(box.Min.X+box.Max.X)/2*pitch
	y := float64(r.Min.Y+r.Max.Y)/2 - float64(box.Min.Y+box.Max.Y)/2*pitch
	each(func(column, row int) {
		s.Disc(x+(float64(column)+.5)*pitch, y+(float64(row)+.5)*pitch, part*pitch, ink)
	})
}
