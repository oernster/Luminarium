package paint

import (
	"image"
	"image/color"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
	"luminarium/internal/ui/theme"
)

// The squares of the years round a moment, one for each that happened in a year.
const (
	squareSide, squareApart = 30, 5
	squareEdge              = 2
)

// Moment draws one moment: a picture of who or what it is about, its words with whose they are, the
// years about it and what it leads to (FR-049, FR-050). says is what came of asking for its article.
func (p *Painter) Moment(h worded.Head, of application.MomentPage, says string) atlas.Drawn {
	const toYears, underPhoto = 28, 20
	s, at := p.head(h), p.g.Timeline.Moment
	foot := s.Over(of.Also, at.Leads)
	tall := s.yearsTall(of)
	photo, beside := at.Photo, at.Beside
	flow := atlas.Flow{Foot: foot}
	if at.Close { // the years stand under the picture
		top := photo.Min.Y
		if of.Shown != nil {
			photo.Max.Y = min(photo.Max.Y, foot-tall-toYears)
			top = photo.Max.Y + toYears
		}
		s.yearsAbout(of, image.Rect(photo.Min.X, top, photo.Max.X, top+tall))
	} else {
		flow.Foot = foot - tall - toYears
		s.yearsAbout(of, image.Rect(at.X, foot-tall, at.X+at.Room, foot))
	}
	switch {
	case of.Shown != nil:
		p.likeness(s, *of.Shown, photo)
		if at.Under {
			flow.Under, flow.Turn = atlas.Column{X: at.X, Room: at.Room}, photo.Max.Y+underPhoto
		}
	case at.Under: // its words have the whole width
		beside.X, beside.Room = at.X, at.Room
	}
	flow.Beside = beside
	s.dated(of.MomentTold, beside)
	told := partsOf(of.MomentTold)
	if of.Record != "" {
		told = append(told, part{ToldBy: application.ToldBy{Words: of.Record}})
	}
	s.tells(told, flow, atlas.KeyPx)
	s.LeadOn(of.Also, at.Leads, FollowMoment)
	s.Footed(nil, of.Article, says)
	return s.Finish(h)
}

// dated writes when a moment was with what sort of event it is and where.
func (s *sheet) dated(of application.MomentTold, c atlas.Column) {
	const px, least, sortPx, placePx, leastPlace, beside = 72, 40, 42, 42, 34, 30
	sort := s.WidthOf(of.Sort, sortPx, canvas.SerifItalic) + beside
	end := s.Shrunk(of.Date, image.Pt(c.X, layout.DateY), c.Room-sort, canvas.SerifBold, canvas.Start, px, least)
	s.Label(of.Sort, image.Pt(end+beside, layout.SortY), sort, sortPx, canvas.SerifItalic, canvas.Start)
	s.Shrunk(of.Place, image.Pt(c.X, layout.PlaceY), c.Room, canvas.Sans, canvas.Start, placePx, leastPlace)
}

// aboutIt are the years round a moment with how many others happened in each and how high the most
// of them stand with its own.
func (s *sheet) aboutIt(of application.MomentPage) (first, last int, others map[int]int, most int) {
	first, last = of.About(s.g.Timeline.Moment.About)
	others = map[int]int{}
	for _, y := range of.Years {
		if y >= first && y <= last {
			others[y]++
			most = max(most, others[y])
		}
	}
	for _, y := range of.Mine {
		most = max(most, others[y]+1)
	}
	return first, last, others, most
}

// What stands over the squares and under them.
const (
	overSquares, overClose = 48, 92
	underSquares           = 44
)

// yearsTall is how high they are drawn.
func (s *sheet) yearsTall(of application.MomentPage) int {
	_, _, _, most := s.aboutIt(of)
	over := overSquares
	if s.g.Timeline.Moment.Close {
		over = overClose
	}
	return over + most*(squareSide+squareApart) + underSquares
}

// yearsAbout draws the years round a moment: a yellow square with a thick edge for each year its
// sources give it, a red one for each other moment.
func (s *sheet) yearsAbout(of application.MomentPage, r image.Rectangle) {
	const (
		px, keyPx, titleDown, keyDown     = 38, 32, 28, 74
		toKey, toWords, between, keyUp    = 60, 10, 40, 25
		thick, line, mark, reach          = 4, 4, 3, 10
		overLine, nameDown, mineTitle     = 6, 38, "The years about it"
		thisMoment, others1, othersInFull = "this moment", "others", "the other moments held here"
	)
	first, last, others, _ := s.aboutIt(of)
	end := s.Label(mineTitle, image.Pt(r.Min.X, r.Min.Y+titleDown), r.Dx(), px, canvas.SansBold, canvas.Start)
	x, y, name := end+toKey, r.Min.Y+titleDown, othersInFull
	if s.g.Timeline.Moment.Close {
		x, y, name = r.Min.X, r.Min.Y+keyDown, others1
	}
	square := func(x, y, edge int, col color.Color) {
		box := image.Rect(x, y, x+squareSide, y+squareSide)
		s.Fill(box, theme.Black)
		s.Fill(box.Inset(edge), col)
	}
	square(x, y-keyUp, thick, theme.Listed)
	x = s.Label(thisMoment, image.Pt(x+squareSide+toWords, y), r.Dx(), keyPx, canvas.Sans, canvas.Start) + between
	square(x, y-keyUp, squareEdge, theme.Dated)
	x += squareSide + toWords
	s.Label(name, image.Pt(x, y), r.Max.X-x, keyPx, canvas.Sans, canvas.Start)

	base := r.Max.Y - underSquares
	each := float64(r.Dx()) / float64(last-first+1)
	s.Fill(image.Rect(r.Min.X, base, r.Max.X, base+line), theme.Black)
	for v := first; v <= last; v++ {
		left := float64(r.Min.X) + each*float64(v-first)
		mid, st, foot := int(left+each/2), canvas.Sans, base-overLine-squareSide
		for _, own := range of.Mine {
			if own == v {
				st = canvas.SansBold
				square(mid-squareSide/2, foot, thick, theme.Listed)
				foot -= squareSide + squareApart
				break
			}
		}
		for range others[v] {
			square(mid-squareSide/2, foot, squareEdge, theme.Dated)
			foot -= squareSide + squareApart
		}
		s.Line(left, float64(base), left, float64(base+reach), mark, theme.Black)
		s.Label(strconv.Itoa(v), image.Pt(mid, base+nameDown), int(each), atlas.LeastPx, st, canvas.Middle)
	}
	s.Line(float64(r.Max.X), float64(base), float64(r.Max.X), float64(base+reach), mark, theme.Black)
}
