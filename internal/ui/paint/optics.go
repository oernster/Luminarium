package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/theme"
)

// What a tap on these pages asks for. The comment says what a Spot's At is.
const (
	SeeOptic    = OpticsActs + iota // the component's place among all of them
	FollowOptic                     // the way's place on the page
)

// Optics draws a page of the list of the components, the one of the component last looked at where
// page is less than nought (FR-090).
func (p *Painter) Optics(h worded.Head, of []application.OpticCell, chosen, page int) atlas.Drawn {
	s := p.head(h)
	cards := p.g.Optics.Cards
	at := atlas.PlaceIn(len(of), len(cards), page, chosen)
	for i, c := range of[at.From:at.To] {
		s.opticCard(c, cards[i])
		s.Spot(cards[i], SeeOptic, at.From+i)
	}
	s.Turning(at)
	return s.Finish(h)
}

// opticCard draws a component over its name and what it does.
func (s *sheet) opticCard(of application.OpticCell, r image.Rectangle) {
	const (
		namePx, leastPx, px, step = 42, 31, atlas.AxisPx, 42
		words, firstUp            = 72, 32 // what the name takes of the foot; its line under the drawing
		aside, down, side, up     = 26, 24, 12, 10
	)
	s.Card(r)
	room, x := r.Dx()-side-side, (r.Min.X+r.Max.X)/2
	lines := s.Broken(of.Short, room, px, canvas.Sans)
	foot := r.Max.Y - words - step*len(lines)
	s.opticSketched(of.ID, image.Rect(r.Min.X+aside, r.Min.Y+down, r.Max.X-aside, foot-up))
	s.Shrunk(of.Name, image.Pt(x, foot+firstUp), room, canvas.SansBold, canvas.Middle, namePx, leastPx)
	for i, l := range lines {
		s.Label(l, image.Pt(x, foot+firstUp+step*(i+1)), room, px, canvas.Sans, canvas.Middle)
	}
}

// Optic draws one component: its drawing, its facts, its formula where it has one, what its article
// says and where it leads (FR-090). Says is what came of asking for the article.
func (p *Painter) Optic(h worded.Head, of application.OpticPage, says string) atlas.Drawn {
	const under = 54
	s := p.head(h)
	at := p.g.Optics
	links, foot := s.linksUp(of.Also, s.g.End())
	const overLinks = 20
	foot -= overLinks
	facts, r := at.Facts, at.Alone
	if of.Grating != nil {
		r = at.Drawing
	}
	if !p.g.Wide() {
		facts.TitleY += r.Max.Y
	}
	end := s.opticFormula(of, s.Record(of.Facts, facts, at.Names, at.Set), facts)
	if p.g.Wide() {
		end = max(end, r.Max.Y)
	}
	if of.Grating != nil {
		s.gratingDrawn(r, of.Grating)
		end = s.gratingTable(of.Grating, end)
		s.opticColumns(of.Told, end+under, foot)
	} else {
		s.opticDrawn(of, r)
		s.principleTold(of.Told, atlas.Flow{Beside: atlas.Column{X: at.Told.X, Room: at.Told.Room, TitleY: end + under}, Foot: foot})
	}
	s.link(links, of.Also, FollowOptic)
	s.Footed(nil, of.Article, says)
	return s.Finish(h)
}

// opticDrawn shows the drawing on a card over what its colours and lines are.
func (s *sheet) opticDrawn(of application.OpticPage, r image.Rectangle) {
	const inside = 30
	s.Card(r)
	s.opticSketched(of.ID, image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, s.keyed(of.Key, r)))
}

// keyed writes what the marks of a drawing are at the foot of its card; it answers where the drawing
// has to end.
func (s *sheet) keyed(key string, r image.Rectangle) int {
	const inside, px, step, up, over = 24, 32, 40, 24, 44
	lines := s.Broken(key, r.Dx()-inside-inside, px, canvas.Sans)
	y := r.Max.Y - up - step*(len(lines)-1)
	for i, l := range lines {
		s.Label(l, image.Pt((r.Min.X+r.Max.X)/2, y+step*i), r.Dx()-inside-inside, px, canvas.Sans, canvas.Middle)
	}
	return y - over
}

// opticFormula writes the formula from a baseline on with what its letters are under it or beside it; it
// answers how far down it reaches.
func (s *sheet) opticFormula(of application.OpticPage, y int, at atlas.Column) int {
	if of.Formula == nil {
		return y - s.g.Optics.Set.Step
	}
	const down, px, tall, letters, wide, apart = 26, 52, 140, 34, 520, 30
	most := s.formulaDrawn(of.Formula.Of, image.Point{}, px, false)
	if of.Grating != nil {
		const step, toLetters = 43, 84
		s.formulaDrawn(of.Formula.Of, image.Pt(at.X, y+down), px, true)
		if s.g.Optics.Beside {
			const up = 14
			return max(y+down, s.Para(of.Grating.Letters, image.Pt(at.X+most+apart, y+down-up), at.Room-most-apart, 2, letters, step)-step) + down
		}
		return s.Para(of.Grating.Letters, image.Pt(at.X, y+down+toLetters), at.Room, 2, letters, step)
	}
	if s.g.Optics.Beside {
		s.formulaIn(of.Formula.Of, image.Rect(at.X, y-down, at.X+wide, y+tall))
		return max(y+tall-down, s.formulaLetters(of.Formula, atlas.Column{X: at.X + wide + apart, Room: at.Room - wide - apart, TitleY: y + down/2}, letters, true))
	}
	const higher, under = 156, 30 // it stands over its letters here
	s.formulaIn(of.Formula.Of, image.Rect(at.X, y-down, at.X+at.Room, y-down+higher))
	return s.formulaLetters(of.Formula, atlas.Column{X: at.X, Room: at.Room, TitleY: y + tall + under}, letters, true)
}

// opticColumns writes the sentences under a table: side by side where there are two columns.
func (s *sheet) opticColumns(of []string, y, foot int) {
	at := s.g.Optics
	c := atlas.Column{X: at.Told.X, Room: at.Told.Room, TitleY: y}
	if at.Between == 0 {
		var said []atlas.Said
		for _, t := range of {
			said = append(said, atlas.Said{Words: t})
		}
		s.Flowed(said, atlas.Flow{Beside: c, Foot: foot}, at.Px, atlas.AxisPx)
		return
	}
	c.Room = (c.Room - at.Between*(len(of)-1)) / len(of)
	for _, t := range of {
		s.Flowed([]atlas.Said{{Words: t}}, atlas.Flow{Beside: c, Foot: foot}, at.Px, atlas.AxisPx)
		c.X += c.Room + at.Between
	}
}

// orderDashes tell the colours of a grating apart where the panel's colours do not; those of the
// first colour are whole.
var orderDashes = []screens.Dashes{{}, {On: 30, Off: 12}, {On: 10, Off: 12}}

// gratingDrawn draws white light on a grating with every order of some colours at its true angle.
func (s *sheet) gratingDrawn(r image.Rectangle, of *application.GratingPage) {
	const (
		in, up, white, ray, half = 250, 10, 11, 8, 9
		edge, right, least       = 4, 270, 20
		marks, top, spare, gap   = 23, 40, 100, 8
		px, whitePx, whiteUp     = atlas.AppNamePx, atlas.AxisPx, 40
	)
	const first, second, beyond = .9, .73, 34 // how long the rays of the two orders are against the drawing
	longs := []float64{first * float64(r.Dy()), second * float64(r.Dy())}
	s.Card(r)
	at := [2]float64{float64(r.Min.X + in), float64(r.Min.Y+r.Max.Y)/2 - up}
	c := s.clipped(r.Inset(edge))
	traced(c, theme.White, white, screens.Dashes{}, false, [2]float64{float64(r.Min.X + least), at[1]}, at)
	for i := len(of.Of) - 1; i >= 0; i-- {
		for n, angle := range of.Of[i].To {
			for _, side := range []float64{1, -1} {
				traced(c, theme.Named(of.Of[i].Colour), ray, orderDashes[i], false, at, polar(at, longs[n], side*float64(angle)))
			}
		}
	}
	straight := [2]float64{float64(r.Max.X - right), at[1]}
	traced(c, theme.White, white, screens.Dashes{}, false, at, straight)
	each := float64(r.Dy()-spare) / marks
	for i := range marks {
		y := float64(r.Min.Y+top) + each*float64(i)
		s.Fill(image.Rect(int(at[0])-half, int(y), int(at[0])+half, int(y+each)-gap), theme.Black)
	}
	const besideLine, drop = 16, 13
	s.Label(of.Straight, image.Pt(int(straight[0])+besideLine, int(at[1])+drop), right-besideLine, px, canvas.SansBold, canvas.Start)
	s.Haloed(of.White, image.Pt(r.Min.X+least, int(at[1])-whiteUp), whitePx, canvas.Sans, canvas.Start)
	least1 := of.Of[len(of.Of)-1].To // the colour turned the least has the most room beside it
	for n, name := range of.Orders {
		q := polar(at, longs[n]+beyond, float64(least1[n]))
		s.Haloed(name, image.Pt(int(q[0]), int(q[1])+drop), px, canvas.SansBold, canvas.Start)
	}
	s.gratingKey(r, of)
}

// gratingKey is a strip along the foot of the drawing with a line of each colour before its name.
func (s *sheet) gratingKey(r image.Rectangle, of *application.GratingPage) {
	const edge, tall, inside, long, apart, after, up, lineUp, px, line = 4, 62, 24, 84, 12, 36, 22, 12, 32, 8
	s.Fill(image.Rect(r.Min.X+edge, r.Max.Y-tall, r.Max.X-edge, r.Max.Y-edge), theme.White)
	x, y := r.Min.X+inside, r.Max.Y-up
	for i, o := range of.Of {
		at := float64(y - lineUp)
		traced(s.Canvas, theme.Named(o.Colour), line, orderDashes[i], false, [2]float64{float64(x), at}, [2]float64{float64(x + long), at})
		x = s.Label(o.Name, image.Pt(x+long+apart, y), r.Max.X-x-long-apart, px, canvas.Sans, canvas.Start) + after
	}
}

// gratingTable is what the angles are, a cell for each colour; it answers where it ends.
func (s *sheet) gratingTable(of *application.GratingPage, y int) int {
	const over, nameDown, saysDown, edge, inside = 18, 48, 98, 3, 16
	x, w := s.g.Across()
	bar := image.Rect(x, y+over, x+w, y+over+atlas.HeadBar)
	s.Barred(bar, of.Title)
	for i, r := range atlas.Grid(image.Rect(x, bar.Max.Y, x+w, bar.Max.Y+s.g.Optics.Cell), len(of.Of), 1, 0) {
		framed(s.Canvas, r, edge)
		middle, room := (r.Min.X+r.Max.X)/2, r.Dx()-inside
		s.Label(of.Of[i].Name, image.Pt(middle, r.Min.Y+nameDown), room, atlas.KeyPx, canvas.SansBold, canvas.Middle)
		s.Label(of.Of[i].Says, image.Pt(middle, r.Min.Y+saysDown), room, atlas.KeyPx, canvas.Sans, canvas.Middle)
	}
	return bar.Max.Y + s.g.Optics.Cell
}

// linked are the places of buttons that lead on, each as wide as its name asks with a share of what is
// left: row under row in a room from x, y on.
func (s *sheet) linked(names []string, x, y, room, tall, apart int) (out []image.Rectangle) {
	const asks = 86 // beside a name: the edges and the sign that it leads on
	var rows [][]int
	left := 0
	for _, n := range names {
		wide := s.WidthOf(n, atlas.AxisPx, canvas.Sans) + asks
		if len(rows) == 0 || wide+apart > left {
			rows, left = append(rows, nil), room+apart
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], wide)
		left -= wide + apart
	}
	for _, row := range rows {
		spare := room - apart*(len(row)-1)
		for _, wide := range row {
			spare -= wide
		}
		if len(rows) > 1 && len(row) == 1 {
			spare = min(spare, asks)
		}
		at := x
		for _, wide := range row {
			wide += spare / len(row)
			out = append(out, image.Rect(at, y, at+wide, y+tall))
			at += wide + apart
		}
		y += tall + apart
	}
	return out
}

// linksUp are those places along the foot of a page, the last row ending at a height; top is where
// the first begins.
func (s *sheet) linksUp(names []string, end int) (at []image.Rectangle, top int) {
	const apart = 14
	x, w := s.g.Across()
	at = s.linked(names, x, 0, w, atlas.LeadTall, apart)
	if len(at) == 0 {
		return nil, end
	}
	down := image.Pt(0, end-at[len(at)-1].Max.Y)
	for i := range at {
		at[i] = at[i].Add(down)
	}
	return at, at[0].Min.Y
}

// link draws such buttons.
func (s *sheet) link(at []image.Rectangle, names []string, act atlas.Act) {
	for i, r := range at {
		s.Linked(r, names[i], act, i)
	}
}
