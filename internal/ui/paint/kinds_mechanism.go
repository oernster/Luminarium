package paint

import (
	"fmt"
	"image"
	"slices"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/theme"
)

const (
	moreWays   = "More"
	stripApart = 16 // from a button of the strip to the next
	arrowWide  = 110
)

// Mechanism draws how a thing works. One set out in stages has its drawing first; the pages after
// those of its ways are its words. One that was not has its words alone, with no arrows (FR-024).
func (p *Painter) Mechanism(h worded.Head, of application.MechanismPage, page int, says string) atlas.Drawn {
	s := p.head(h)
	if of.Drawn == nil {
		p.worded(s, of, page, says)
		return s.Finish(h)
	}
	m := s.g.Kinds.Mechanism
	ways := wayPages{across: m.Ways, rows: m.WayRows, names: of.Ways}
	for ways.across*(ways.rows-1) > 1 && !s.allTold(of, ways) {
		ways.rows--
	}
	drawings := ways.pages(ways.pages(false) > 1)
	if page < drawings {
		s.staged(of, ways, page, drawings, says)
	} else {
		s.told(of, page-drawings, drawings, says)
	}
	return s.Finish(h)
}

// stageTall is how tall a stage is in their list.
const stageTall = 72

// toldRoom is what the words of a stage have between the list of the stages and the ways to other
// pages.
func (s *sheet) toldRoom(of application.MechanismPage, ways wayPages, more bool) atlas.Flow {
	const over, apart = 48, 24 // the words under the stages; over the ways
	m := s.g.Kinds.Mechanism
	rows := (len(of.Stages) + m.Stages - 1) / m.Stages
	foot := s.g.End()
	if at := s.g.WayRows(m.Side, ways.seats(more), m.Ways); len(at) > 0 {
		foot = at[0].Min.Y - apart
	}
	top := m.Side.TitleY + atlas.HeadBar + rows*stageTall
	return atlas.Flow{Beside: atlas.Column{X: m.Side.X, Room: m.Side.Room, TitleY: top + over}, Foot: foot}
}

// allTold is whether a sentence told of the stage has room over the ways.
func (s *sheet) allTold(of application.MechanismPage, ways wayPages) bool {
	room := s.toldRoom(of, ways, ways.pages(false) > 1)
	return len(of.Said) == 0 || slices.ContainsFunc(of.Said, func(said string) bool {
		return s.FlowEnd([]atlas.Said{{Words: said}}, room, atlas.AxisPx) <= room.Foot
	})
}

// staged draws the stage showing with its parts named, the list of the stages and what is told of
// this one (FR-023). A stage no source allTold of has its name alone.
func (s *sheet) staged(of application.MechanismPage, ways wayPages, page, pages int, says string) {
	const (
		inside, down, least = 14, 12, 150 // the names from the edge, from the top and from the foot
		notesUp, notesStep  = 20, 42      // the last of the notes from the foot
		notePx              = atlas.AppNamePx
		toldWide, toldTall  = 40, 38
	)
	m := s.g.Kinds.Mechanism
	r := m.Plate
	s.Card(r)
	var notes []string
	for _, l := range of.Notes {
		notes = append(notes, s.Broken(l, r.Dx()-inside-inside, notePx, canvas.Sans)...)
	}
	for i, l := range notes {
		s.Label(l, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-notesUp-(len(notes)-1-i)*notesStep), r.Dx(), notePx, canvas.Sans, canvas.Middle)
	}
	up := max(least, notesUp+len(notes)*notesStep+down)
	as := naming{left: m.Left, right: m.Right, mostLeft: m.NamesL, mostRight: m.NamesR, px: atlas.AsidePx, step: 40}
	s.named(of.Drawn, image.Rect(r.Min.X+inside, r.Min.Y+down, r.Max.X-inside, r.Max.Y-up), as)

	c, px := m.Side, toldWide
	if !s.g.Wide() {
		px = toldTall
	}
	s.Barred(image.Rect(c.X, c.TitleY, c.X+c.Room, c.TitleY+atlas.HeadBar), of.Title)
	s.stages(of, c.TitleY+atlas.HeadBar)
	s.tell(of.Said, s.toldRoom(of, ways, pages > 1), px, atlas.AxisPx)
	s.ways(ways, c, page, pages, moreWays)

	x, w := s.g.Across()
	strip := s.g.Along(1)[0]
	s.Arrow(image.Rect(x, strip.Min.Y, x+arrowWide, strip.Max.Y), -1, true, atlas.Move, -1)
	s.Arrow(image.Rect(m.Split-arrowWide, strip.Min.Y, m.Split, strip.Max.Y), 1, true, atlas.Move, 1)
	const placePx = 48
	s.Shrunk(fmt.Sprintf("Stage %d of %d", of.Stage+1, len(of.Stages)), image.Pt((x+m.Split)/2, strip.Min.Y+strip.Dy()/2+screens.LabelDrop(placePx)),
		m.Split-x-2*arrowWide, canvas.SansBold, canvas.Middle, placePx, atlas.AxisPx)
	rest := image.Rect(m.Split+stripApart, strip.Min.Y, x+w, strip.Max.Y)
	if s.g.Wide() {
		rest.Min.X = c.X
	}
	s.strip(rest, []atlas.Button{{Label: "All its words", Act: atlas.Turn, At: pages}}, of.Article, says)
}

// strip draws buttons side by side, then the one to the article where there is one, which is wide
// enough for what comes of asking.
func (s *sheet) strip(r image.Rectangle, own []atlas.Button, article bool, says string) {
	const asked = 392 // is how wide that is
	if article {
		at := r
		at.Min.X = r.Max.X - asked
		s.ReadIt(at, says)
		r.Max.X = at.Min.X - stripApart
	}
	s.Pressed(atlas.Grid(r, len(own), 1, stripApart), own...)
}

// stages lists them, the one showing with its number on black; a tap shows another.
func (s *sheet) stages(of application.MechanismPage, top int) {
	const words, right, px = 78, 10, atlas.AxisPx
	const reach = atlas.NumberReach
	m := s.g.Kinds.Mechanism
	rows := (len(of.Stages) + m.Stages - 1) / m.Stages
	at := atlas.Grid(image.Rect(m.Side.X, top, m.Side.X+m.Side.Room, top+rows*stageTall), m.Stages, rows, 0)
	for i, name := range of.Stages {
		r := at[i]
		mid, st := image.Pt(r.Min.X+reach+right, r.Min.Y+stageTall/2), canvas.Sans
		if i == of.Stage {
			st = canvas.SansBold
			s.Disc(float64(mid.X), float64(mid.Y), reach, theme.Black)
			s.Say(strconv.Itoa(i+1), mid.Add(image.Pt(0, screens.LabelDrop(px))), px, canvas.SansBold, theme.White, canvas.Middle)
		} else {
			s.Numbered(mid, i+1)
		}
		s.InTwo(name, image.Pt(r.Min.X+words, mid.Y), r.Dx()-words-right, px, st, canvas.Start)
		s.Spot(r, SeeStage, i)
		if m.Stages == 1 {
			s.Ruled(r.Min.X, r.Max.X, r.Max.Y)
		}
	}
}

// columns are those of the words of a page.
func (s *sheet) columns() []atlas.Column {
	x, w := s.g.Across()
	n := 1
	if s.g.Wide() {
		n = 2
	}
	return atlas.Columned(image.Rect(x, atlas.PageTop, x+w, s.g.End()), n)
}

// told draws all that is told of a mechanism set out in stages; before are the pages of its drawing.
func (s *sheet) told(of application.MechanismPage, page, before int, says string) {
	at := s.Sheets(of.Words, s.columns(), s.g.End(), page)
	own := []atlas.Button{{Label: "The stages", Act: atlas.Turn}}
	if at.Pages > 1 {
		next := (at.Page + 1) % at.Pages
		own = append(own, atlas.Button{Label: fmt.Sprintf("To page %d of %d", next+1, at.Pages), Act: atlas.Turn, At: before + next})
	}
	s.strip(s.g.Along(1)[0], own, of.Article, says)
}

// worded draws a mechanism that was not set out in stages: its words over the ways to other pages.
func (p *Painter) worded(s *sheet, of application.MechanismPage, page int, says string) {
	const over = 16
	k := s.g.Kinds.Kind
	x, w := s.g.Across()
	in, ways := atlas.Column{X: x, Room: w}, wayPages{across: k.Ways, rows: k.MostRows, names: of.Ways}
	foot := func(more bool) int {
		if at := s.g.WayRows(in, ways.seats(more), k.Ways); len(at) > 0 {
			return at[0].Min.Y - over
		}
		return s.g.End()
	}
	spare := p.over(p.Blank()) // only to count the pages of the words
	count := func(more bool) int {
		return max(spare.Sheets(of.Words, s.columns(), foot(more), 0).Pages, ways.pages(more))
	}
	pages := count(false)
	if pages > 1 {
		pages = count(true)
	}
	page = min(max(0, page), pages-1)
	s.Sheets(of.Words, s.columns(), foot(pages > 1), page)
	s.ways(ways, in, page, pages, moreWays)
	if of.Article {
		s.ReadIt(s.g.Along(1)[0], says)
		return
	}
	s.Pressed(s.g.Along(1), atlas.Button{Label: worded.FiguresName, Act: atlas.Behind})
}
