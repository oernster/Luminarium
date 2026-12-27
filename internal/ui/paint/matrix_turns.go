package paint

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/theme"
)

// matrixLamp is one of the page row by row: a disc on the smaller board, taller than it is wide on the
// larger, whose rows stand further apart.
func (s *sheet) matrixLamp(at [2]float64, right, under, part, edge float64, fill, round color.Color) {
	const near = 1.2 // the most that the two may differ for a disc
	if under < right*near {
		s.Disc(at[0], at[1], part*right, round)
		s.Disc(at[0], at[1], part*right-edge, fill)
		return
	}
	const wide = .45
	box := func(in float64) image.Rectangle {
		x, y := wide*right-in, part*under-in
		return image.Rect(int(at[0]-x+.5), int(at[1]-y+.5), int(at[0]+x+.5), int(at[1]+y+.5))
	}
	s.Fill(box(0), round)
	s.Fill(box(max(1, edge/2)), fill)
}

// matrixTurns draws one step of a frame (FR-082).
func (s *sheet) matrixTurns(of application.MatrixTurns, told application.MatrixTold) {
	g := s.g.Matrix.Turns
	s.matrixRows(of)
	s.matrixKey(of)
	s.Arrow(g.Earlier, -1, of.Less, MatrixStep, -1)
	s.Arrow(g.Later, 1, of.More, MatrixStep, 1)
	const stepPx, herePx, under, air = 60, 40, 56, 40
	between := g.Later.Min.X - g.Earlier.Max.X - air
	s.Shrunk(of.Step, g.Step, between, canvas.SansBold, canvas.Middle, stepPx, atlas.LabelPx)
	s.Label(of.Here, g.Step.Add(image.Pt(0, under)), between, herePx, canvas.Sans, canvas.Middle)
	for i, name := range application.MatrixBoards {
		s.Choice(g.Boards[i], name, of.Large == (i == 1), MatrixSize, i)
	}
	s.Stepper(g.Bits, of.Bits, atlas.Asks{Act: MatrixBits, At: -1}, atlas.Asks{Act: MatrixBits, At: 1})
	s.Stepper(g.Value, of.Value, atlas.Asks{Act: MatrixValue, At: -1}, atlas.Asks{Act: MatrixValue, At: 1})
	if g.Notes != (image.Point{}) {
		const px, step = 36, 46
		for i, words := range []string{of.Each, of.Own} {
			s.Label(words, g.Notes.Add(image.Pt(0, i*step)), g.Boards[1].Max.X-g.Boards[0].Min.X, px, canvas.Sans, canvas.Middle)
		}
	}
	const rowStep, rowPx = 56, 40
	s.Rows(of.Facts, g.Facts, g.Facts.TitleY, rowStep+(s.g.Height-s.g.Width)/s.g.Width*4, g.FactsEnd, rowPx)
	s.matrixTurn(of)
	s.Barred(g.Whole, of.Whole)
	for i, r := range atlas.Grid(g.Frame, of.Down, 1, 0) {
		const px, thin = 34, 3
		name, at := fmt.Sprintf("row %d", i+1), image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(px))
		if i == of.Row {
			s.Fill(r, theme.Black)
			s.Say(name, at, px, canvas.SansBold, theme.White, canvas.Middle)
			continue
		}
		framed(s.Canvas, r, thin)
		s.Label(name, at, r.Dx(), px, canvas.Sans, canvas.Middle)
	}
	as := matrixHand{formula: 38, words: 34, step: 42}
	if !s.g.Wide() {
		as.formula = 40
	}
	s.matrixTold(told, as, g.Told...)
}

// matrixRows is the board at this step: the row that is lit on white, its lamps lit where their value
// has the bit; the lamps drawn in the other rows wait.
func (s *sheet) matrixRows(of application.MatrixTurns) {
	const edge, ring, frame, numberPx, aside = 5, 5, 6, 36, 36
	g := s.g.Matrix.Turns
	first, right, under, board := g.Lamps(of.Across, of.Down)
	s.Fill(board, theme.Black)
	top := float64(first.Y) + float64(of.Row)*under
	row := image.Rect(board.Min.X, int(top), board.Max.X, int(top+under))
	s.Fill(row, theme.White)
	framed(s.Canvas, row, frame)
	for i, hue := range of.Lamps {
		at := [2]float64{float64(first.X) + (float64(i%of.Across)+.5)*right, float64(first.Y) + (float64(i/of.Across)+.5)*under}
		switch here := i/of.Across == of.Row; {
		case hue == "":
			const dark = .13
			s.Disc(at[0], at[1], max(dark*right, 2), theme.Grey)
		case here && of.Lit:
			s.matrixLamp(at, right, under, matrixLit, edge, theme.Named(hue), theme.Black)
		case here:
			s.matrixLamp(at, right, under, matrixLit, edge, theme.White, theme.Black)
		default:
			s.matrixLamp(at, right, under, matrixWaits, ring, theme.Black, theme.Named(hue))
		}
	}
	for i := range of.Down {
		st := canvas.Sans
		if i == of.Row {
			st = canvas.SansBold
		}
		y := float64(first.Y) + (float64(i)+.5)*under
		s.Say(fmt.Sprint(i+1), image.Pt(first.X-aside, int(y)+screens.LabelDrop(numberPx)), numberPx, st, theme.Black, canvas.End)
	}
}

// matrixKey says under the board which lamp is which, in the middle and as large as fits.
func (s *sheet) matrixKey(of application.MatrixTurns) {
	const round, edge, toWords, apart, from, up = 19, 5, 14, 30, 34, 12
	g, yellow := s.g.Matrix.Turns, theme.Named("ffff00")
	now, waits := "lit now", "waits for its row"
	if of.Lit && !s.g.Wide() {
		waits = "lit when its row's turn comes"
	}
	if !of.Lit {
		now = "dark in this bit"
	}
	px := s.Fitting(now+waits, g.KeyRoom-2*(2*round+toWords)-apart, canvas.Sans, from, atlas.LeastPx)
	wide := 2*(2*round+toWords) + apart + s.WidthOf(now, px, canvas.Sans) + s.WidthOf(waits, px, canvas.Sans)
	if wide > g.KeyRoom {
		s.Cut = append(s.Cut, now+waits)
	}
	x := g.Key.X - wide/2
	for i, words := range []string{now, waits} {
		at := [2]float64{float64(x + round), float64(g.Key.Y - up)}
		switch {
		case i == 1:
			screens.Dot(s.Canvas, at, round, edge, yellow, theme.Black)
			s.Disc(at[0], at[1], round/2., theme.Black)
		case of.Lit:
			screens.Dot(s.Canvas, at, round, edge, yellow, theme.Black)
		default:
			screens.Dot(s.Canvas, at, round, edge, theme.White, theme.Black)
		}
		x = s.Say(words, image.Pt(x+2*round+toWords, g.Key.Y), px, canvas.Sans, theme.Black, canvas.Start) + apart
	}
}

// matrixTurn is the turn of the lit row: each bit as wide as it lasts, lit or dark, the one showing in a
// thick frame. Those with no room for their name are listed under it, from the left.
func (s *sheet) matrixTurn(of application.MatrixTurns) {
	const px, thin, thick, air, high, low = 34, 3, 9, 12, 36, 74
	g := s.g.Matrix.Turns
	s.Barred(g.Turn, of.Turn)
	all := 0
	for _, b := range of.Of {
		all += b.Parts
	}
	gone, unnamed := 0, []string(nil)
	var here image.Rectangle
	for i, b := range of.Of {
		r := g.Bar
		r.Min.X, r.Max.X = g.Bar.Min.X+gone*g.Bar.Dx()/all, g.Bar.Min.X+(gone+b.Parts)*g.Bar.Dx()/all
		gone += b.Parts
		fill, says, bit := theme.White, "0, dark", "0"
		if b.On {
			fill, says, bit = theme.Named("ffff00"), "1, lit", "1"
		}
		s.Fill(r, fill)
		framed(s.clipped(g.Bar), r, thin)
		name := canvas.Sans
		if i == of.Bit {
			name, here = canvas.SansBold, r
		}
		if s.WidthOf(b.Name, px, canvas.SansBold)+air > r.Dx() || s.WidthOf(says, px, canvas.Sans)+air > r.Dx() {
			unnamed = append(unnamed, bit)
			continue
		}
		mid := r.Min.X + r.Dx()/2
		s.Say(b.Name, image.Pt(mid, r.Min.Y+high), px, name, theme.Black, canvas.Middle)
		s.Say(says, image.Pt(mid, r.Min.Y+low), px, canvas.Sans, theme.Black, canvas.Middle)
	}
	framed(s.Canvas, g.Bar, thin)
	framed(s.clipped(g.Bar.Inset(-thick)), here, thick)
	s.matrixSum(of, unnamed)
}

// matrixSum says which bits have no name on the bar and what those that are lit come to: bit by bit
// where a line holds that, else all together.
func (s *sheet) matrixSum(of application.MatrixTurns, unnamed []string) {
	const px, sumPx, apart = 34, 38, 40
	g := s.g.Matrix.Turns
	left := ""
	if n := len(unnamed); n == 1 {
		left = "On the left, bit 0: " + unnamed[0]
	} else if n > 1 {
		left = fmt.Sprintf("On the left, from bit 0 to bit %d: %s", n-1, strings.Join(unnamed, ", "))
	}
	room := g.Bar.Dx()
	if left != "" {
		s.Label(left, g.Under, room, px, canvas.Sans, canvas.Start)
		room -= s.WidthOf(left, px, canvas.Sans) + apart
	}
	sum := of.Sum
	if s.WidthOf(sum, px, canvas.SansBold) > room {
		sum = of.Total
	}
	s.Shrunk(sum, image.Pt(g.Bar.Max.X, g.Under.Y), room, canvas.SansBold, canvas.End, sumPx, atlas.LeastPx)
}
