package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/theme"
)

// What the pages of mixing, the matrix, row by row and the real board ask for. MatrixPages shows one
// of the four by its place; the pair for a channel has its place in At, after those of the first
// colour for the second.
const (
	MatrixPages = MatrixActs + iota
	MatrixReset
	MatrixLess
	MatrixMore
	MatrixTapBy
	MatrixLamp // a tap on the board itself
	MatrixRight
	MatrixDown
	MatrixSet
	MatrixGlyph
	MatrixSize
	MatrixClear
	MatrixStep
	MatrixBits
	MatrixValue
)

// matrixNames are the labels of the four, in their order.
var matrixNames = map[application.LaboratoryView]string{
	application.Mixing: "Mixing", application.TheMatrix: "Matrix", application.RowByRow: "Row by row", application.RealBoard: "Real board",
}

// Matrix draws the pages of mixing, the matrix, row by row and the real board.
func (p *Painter) Matrix(h worded.Head, of application.MatrixPage) atlas.Drawn {
	s := p.head(h)
	if joined := h.Credit + " " + of.Told.Panel; of.Told.Panel != "" && s.WidthOf(joined, atlas.LeastPx, canvas.Sans) <= p.g.Room() {
		h.Credit = joined
	} else {
		of.Told.Leaves = strings.TrimSpace(of.Told.Leaves + " " + of.Told.Panel)
	}
	switch of.View {
	case application.Mixing:
		s.matrixMixing(of.Mixed, of.Told)
	case application.TheMatrix:
		s.matrixGrid(of.Grid, of.Told)
	case application.RowByRow:
		s.matrixTurns(of.Turns, of.Told)
	default:
		s.matrixBoard(of.Board)
	}
	var own []atlas.Button
	for i, v := range application.MatrixViews {
		own = append(own, atlas.Button{Label: matrixNames[v], Act: MatrixPages, At: i, On: v == of.View})
	}
	if of.View != application.RealBoard { // which has no settings (FR-083)
		own = append(own, atlas.Button{Label: "Reset", Act: MatrixReset})
	}
	s.Pressed(p.g.Along(len(own)), own...)
	return s.Finish(h)
}

// matrixHand is the sizes of what stands beside a result.
type matrixHand struct{ formula, words, step int }

// The headings over it.
const (
	matrixHeadPx = 36
	matrixUnder  = 44 // from a heading to what is under it
	matrixAfter  = 12 // over the next heading
	matrixLetter = 34
)

// matrixFormulas writes them under their heading with what their letters are. Where one line holds them all
// they stand on one.
func (s *sheet) matrixFormulas(of application.MatrixTold, c atlas.Column, as matrixHand) (y int) {
	const under, apart, between, step = 10, 12, "     ", 42
	s.Label("Formula", image.Pt(c.X, c.TitleY), c.Room, matrixHeadPx, canvas.SansBold, canvas.Start)
	lines := of.Formulas
	if one := strings.Join(lines, between); s.WidthOf(one, as.formula, canvas.Sans) <= c.Room {
		lines = []string{one}
	}
	y = c.TitleY + as.formula + under
	for _, l := range lines {
		s.Shrunk(l, image.Pt(c.X, y), c.Room, canvas.Sans, canvas.Start, as.formula, matrixLetter)
		y += as.formula + apart
	}
	if of.Letters != "" {
		const up, most = 4, 3
		y = s.Para(of.Letters, image.Pt(c.X, y-up), c.Room, most, matrixLetter, step)
	}
	return y + matrixAfter
}

// matrixSaid writes some words under a heading; it answers where the next heading stands.
func (s *sheet) matrixSaid(head, words string, c atlas.Column, as matrixHand) int {
	const most = 6
	s.Label(head, image.Pt(c.X, c.TitleY), c.Room, matrixHeadPx, canvas.SansBold, canvas.Start)
	return s.Para(words, image.Pt(c.X, c.TitleY+matrixUnder), c.Room, most, as.words, as.step) + matrixAfter
}

// matrixTold is all three under one another. With more than one column each has its own.
func (s *sheet) matrixTold(of application.MatrixTold, as matrixHand, at ...atlas.Column) {
	c := at[0]
	c.TitleY = s.matrixFormulas(of, c, as)
	for i, v := range [][2]string{{"Taken for granted", of.Granted}, {"What it leaves out", of.Leaves}} {
		if len(at) > 1 {
			c = at[i+1]
		}
		c.TitleY = s.matrixSaid(v[0], v[1], c, as)
	}
	if end := s.g.End(); c.TitleY-as.step-matrixAfter > end {
		s.Cut = append(s.Cut, "what stands beside the result")
	}
}

// The bars of the light of a channel, each in its own hue.
var matrixHues = [3]string{"ff0000", "00ff00", "0000ff"}

// matrixBar is how much of a channel's full light a code stands for.
func (s *sheet) matrixBar(r image.Rectangle, channel int, light float64) {
	const edge = 3
	s.Fill(r, theme.White)
	full := r
	full.Max.X = r.Min.X + int(light*float64(r.Dx())+.5)
	s.Fill(full, theme.Named(matrixHues[channel]))
	if light > 0 && light < 1 {
		s.Fill(image.Rect(full.Max.X, r.Min.Y, full.Max.X+edge, r.Max.Y), theme.Black)
	}
	framed(s.Canvas, r, edge)
}

// matrixMixing draws two colours with what they are together (FR-080).
func (s *sheet) matrixMixing(of application.MatrixMixing, told application.MatrixTold) {
	const headPx, namePx, valuePx, sumPx, sharePx, valueDown, limitDown, sumDown, sides, clear, arrow = 38, 44, 50, 56, 36, 48, 84, 64, 112, 66, 96
	g := s.g.Matrix.Mixing
	for i, name := range []string{"First colour", "Second colour", "Both together"} {
		r := g.Heads[i]
		s.Fill(r, theme.Black)
		s.Say(name, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(headPx)), headPx, canvas.SansBold, theme.White, canvas.Middle)
	}
	beside := g.Heads[0].Min.X - g.Names[0].X
	if g.Closer { // the names stand over their rows
		beside = g.Heads[0].Dx()
	}
	for channel, row := range g.Rows {
		s.Shrunk(application.MatrixChannels[channel], g.Names[channel], beside, canvas.SansBold, canvas.Start, namePx, atlas.AxisPx)
		for i, at := range row {
			v, r := of.Colours[i][channel], at.Arrows
			s.matrixBar(at.Bar, channel, v.Light)
			s.Shrunk(v.Share, at.Share, at.Share.X-at.Bar.Max.X, canvas.SansBold, canvas.End, sharePx, atlas.LeastPx)
			middle := image.Pt(r.Min.X+r.Dx()/2, r.Min.Y)
			if i == len(row)-1 {
				s.Label(v.Code.Value, middle.Add(image.Pt(0, sumDown)), r.Dx(), sumPx, canvas.SansBold, canvas.Middle)
				if of.Cut[channel] {
					s.Label("cut to 255", image.Pt(r.Max.X, r.Min.Y+sumDown), r.Dx()/2-clear, atlas.LeastPx, canvas.Sans, canvas.End)
				}
				continue
			}
			left, right := atlas.Ends(r, arrow)
			s.Arrow(left, -1, v.Code.Less, MatrixLess, i*len(g.Rows)+channel)
			s.Arrow(right, 1, v.Code.More, MatrixMore, i*len(g.Rows)+channel)
			s.Label(v.Code.Value, middle.Add(image.Pt(0, valueDown)), r.Dx()-2*sides, valuePx, canvas.SansBold, canvas.Middle)
			s.Label(v.Code.Under, middle.Add(image.Pt(0, limitDown)), r.Dx()-2*sides, atlas.LeastPx, canvas.Sans, canvas.Middle)
		}
	}
	taps, each := "One tap changes a code by", "Each bar is the share of that channel's full light."
	if g.Closer {
		taps = "One tap:"
	}
	s.Label(taps, g.Tap, g.Taps[0].Min.X-g.Tap.X, atlas.KeyPx, canvas.Sans, canvas.Start)
	s.Para(each, image.Pt(g.Each.X, g.Each.TitleY), g.Each.Room, 1, matrixLetter, atlas.LongPx)
	for i, by := range application.MatrixTaps {
		s.Choice(g.Taps[i], worded.Count(by), of.Coarse == (i == 1), MatrixTapBy, i)
	}
	s.matrixCurve(of, g.Chart)
	as := matrixHand{formula: 40, words: 34, step: 42}
	if g.Closer {
		as.formula = 37
	}
	s.matrixTold(told, as, g.Told)
}

// matrixCurve is the light of every code with the places that are marked on it.
func (s *sheet) matrixCurve(of application.MatrixMixing, r image.Rectangle) {
	const titleUp, titlePx, edge, thin, wide, markPx, quarters, below, beside, round, ring, last = 30, 36, 4, 2, 9, 34, 4, 42, 16, 17, 5, 255
	s.Label("Share of the light, against the code", image.Pt(r.Min.X-r.Min.X/2-beside, r.Min.Y-titleUp), r.Max.X, titlePx, canvas.SansBold, canvas.Start)
	at := func(code int, light float64) [2]float64 {
		return [2]float64{float64(r.Min.X) + float64(code*r.Dx())/last, float64(r.Max.Y) - light*float64(r.Dy())}
	}
	for i := range quarters + 1 {
		code, part := min(i*(last+1)/quarters, last), float64(i)/quarters
		x, y := at(code, 0)[0], at(0, part)[1]
		s.Line(x, float64(r.Min.Y), x, float64(r.Max.Y), thin, theme.Grey)
		s.Line(float64(r.Min.X), y, float64(r.Max.X), y, thin, theme.Grey)
		s.Say(worded.Count(code), image.Pt(int(x), r.Max.Y+below), markPx, canvas.Sans, theme.Black, canvas.Middle)
		s.Say(worded.Count(i*hundred/quarters)+"%", image.Pt(r.Min.X-beside, int(y)+screens.LabelDrop(markPx)), markPx, canvas.Sans, theme.Black, canvas.End)
	}
	framed(s.Canvas, r, edge)
	var line points
	for code, light := range of.Curve {
		line = append(line, at(code, light))
	}
	screens.Strokes(s.Canvas, theme.Black, wide, line)
	marks := []string{"ff0000", "ffff00"}
	for i, m := range of.Marks {
		p := at(m.Code, m.Light)
		const up, left, px = 20, 26, 38
		s.Haloed(m.Words, image.Pt(int(p[0])-left, int(p[1])-up), px, canvas.SansBold, canvas.End)
		screens.Dot(s.Canvas, p, round, ring, theme.Named(marks[i%len(marks)]), theme.Black)
	}
}

// matrixGlyphs is the order of their buttons: that of the approved drawing.
var matrixGlyphs = []int{0, 1, 2, 3, 4, 5, 7, 8, 6}
