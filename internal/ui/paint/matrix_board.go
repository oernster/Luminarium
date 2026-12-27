package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/theme"
)

// matrixBoard draws what the driver of a board on sale does, apart from the ideal matrix (FR-083).
func (s *sheet) matrixBoard(of application.MatrixBoard) {
	const namePx, px, step, most = 44, 36, 44, 2
	g := s.g.Matrix.Board
	s.Label(of.Name, image.Pt(g.Name.X, g.Name.TitleY), g.Name.Room, namePx, canvas.SansBold, canvas.Start)
	s.Para(of.Which, image.Pt(g.Which.X, g.Which.TitleY), g.Which.Room, most, px, step)
	for i, r := range g.Rates {
		s.matrixRate(of.Rates[i], r)
	}
	title := of.Turn
	if !s.g.Wide() {
		title = of.Short
	}
	s.Barred(g.Turn, title)
	s.matrixClocks(of)
	for i, words := range [][2]string{of.DarkKey, of.LitKey} {
		const side, up, keyPx, toWords, air = 42, 34, 34, 54, 20
		at, room := g.Keys[i], g.KeyRoom-air
		if i == 1 {
			room = g.Bar.Max.X - at.X
		}
		fill := []string{"a0a0a0", "ffff00"}[i]
		s.Panel(screens.Rect(at.X, at.Y-up, side, side), 0, 3, theme.Named(fill), theme.Black)
		say := words[0]
		if !s.g.Wide() {
			say = words[1]
		}
		s.Label(say, at.Add(image.Pt(toWords, 0)), room-toWords, keyPx, canvas.Sans, canvas.Start)
	}
	s.matrixFacts(of)
}

// matrixRate draws one of the two rates in a box of its own.
func (s *sheet) matrixRate(of application.MatrixRate, r image.Rectangle) {
	const head, edge, ratePx, leastPx, rateDown, wordsDown, inside, px, step, most = 52, 4, 52, 40, 112, 164, 24, 34, 42, 4
	s.Panel(r, 0, edge, theme.White, theme.Black)
	s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+head), of.Head)
	room := r.Dx() - 2*inside
	s.Shrunk(of.Rate, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+rateDown), room, canvas.SansBold, canvas.Middle, ratePx, leastPx)
	s.Para(of.Words, image.Pt(r.Min.X+inside, r.Min.Y+wordsDown), room, most, px, step)
}

// matrixClocks is the turn of one row: dark while a bit is pushed in, then lit for it.
func (s *sheet) matrixClocks(of application.MatrixBoard) {
	const thin, edge, px, air = 2, 4, 34, 10
	r := s.g.Matrix.Board.Bar
	all := of.Dark * len(of.Lit)
	for _, lit := range of.Lit {
		all += lit
	}
	c, gone := s.clipped(r), 0
	part := func(clocks int, colour string) image.Rectangle {
		box := r
		box.Min.X, box.Max.X = r.Min.X+gone*r.Dx()/all, r.Min.X+(gone+clocks)*r.Dx()/all
		gone += clocks
		s.Fill(box, theme.Named(colour))
		framed(c, box, thin)
		return box
	}
	for bit, lit := range of.Lit {
		part(of.Dark, "a0a0a0")
		box := part(lit, "ffff00")
		if name := fmt.Sprintf("bit %d", bit); s.WidthOf(name, px, canvas.Sans)+air <= box.Dx() {
			s.Say(name, image.Pt(box.Min.X+box.Dx()/2, box.Min.Y+box.Dy()/2+screens.LabelDrop(px)), px, canvas.Sans, theme.Black, canvas.Middle)
		}
	}
	framed(s.Canvas, r, edge)
}

// matrixFacts are the facts, each with the word for whether it was read or counted, in as many columns as
// the page has, then what those words mean and what is left out.
func (s *sheet) matrixFacts(of application.MatrixBoard) {
	const wide, tall, up, toWords, least, most = 186, 48, 36, 206, 34, 2
	g := s.g.Matrix.Board
	px, step := least, 41
	if !s.g.Wide() {
		px, step = 36, 44
	}
	each, foot := (len(of.Facts)+len(g.Facts)-1)/len(g.Facts), 0
	for i, c := range g.Facts {
		y := c.TitleY
		for _, f := range of.Facts[min(i*each, len(of.Facts)):min((i+1)*each, len(of.Facts))] {
			tag := screens.Rect(c.X, y-up, wide, tall)
			ink := theme.Black
			if f.Counted {
				s.Fill(tag, theme.Black)
				ink = theme.White
			} else {
				s.Card(tag)
			}
			s.Say(f.Mark(), image.Pt(tag.Min.X+wide/2, tag.Min.Y+tall/2+screens.LabelDrop(least)), least, canvas.SansBold, ink, canvas.Middle)
			end := s.Para(f.Words, image.Pt(c.X+toWords, y), c.Room-toWords, most, px, step)
			y = max(y+g.Fact, end-step+g.Clear)
		}
		foot = max(foot, y)
	}
	c := atlas.Column{X: g.Name.X, Room: g.Name.Room}
	for _, words := range []string{of.Marks, of.Leaves} {
		foot = s.Para(words, image.Pt(c.X, foot), c.Room, most, px, step+2)
		if !s.g.Wide() {
			const apart = 16
			foot += apart
		}
	}
	if foot-step > g.End {
		s.Cut = append(s.Cut, "what is left out of the board")
	}
}
