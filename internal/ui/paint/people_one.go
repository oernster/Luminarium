package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
	"luminarium/internal/ui/layout"
)

// Person draws somebody or an institution: the portrait where one is held, the dates, what is told,
// what is disputed, the moments and what they lead to (FR-053 to FR-055). says is what came of
// asking for the article.
func (p *Painter) Person(h worded.Head, of application.PersonPage, says string) atlas.Drawn {
	const (
		lifePx, rolePx, px, leastName = 46, 40, 36, 34
		lifeY, roleY, toldY           = 188, 242, 262
		apart, leastList              = 16, 600
	)
	s, at := p.head(h), p.g.People.Person
	foot := s.Over(of.Also, at.Leads)
	flow := atlas.Flow{Foot: foot, Beside: atlas.Column{X: at.X, Room: at.Room, TitleY: toldY}}
	told := []part{{ToldBy: application.ToldBy{Words: of.Told}}}
	if of.Note != "" {
		told = append(told, part{ToldBy: application.ToldBy{Words: of.Note}})
	}
	for i, c := range of.Credit {
		one := part{ToldBy: c}
		if i == 0 {
			one.bar = of.Disputed
		}
		told = append(told, one)
	}
	beside := len(of.Moments) > 0 && at.Row == 0
	if beside {
		flow.Beside.Room = at.Left
	}
	if of.Held {
		flow.Under, flow.Turn = flow.Beside, at.Photo.Max.Y+apart
		flow.Beside.X = at.Photo.Max.X + at.Aside
		flow.Beside.Room -= flow.Beside.X - at.X
		p.portrait(s, of.PersonCard, at.Photo)
	}
	c := flow.Beside
	s.Shrunk(of.Life, image.Pt(c.X, lifeY), c.Room, canvas.SansBold, canvas.Start, lifePx, leastName)
	for i, l := range s.Broken(of.Role, c.Room, s.Fitting(of.Role, c.Room, canvas.SerifItalic, rolePx, leastName), canvas.SerifItalic) {
		if i > 0 {
			flow.Beside.TitleY += rolePx
		}
		s.Shrunk(l, image.Pt(c.X, roleY+i*rolePx), c.Room, canvas.SerifItalic, canvas.Start, rolePx, leastName)
	}
	switch n := len(of.Moments); {
	case beside:
		list := at.Moments
		list.Max.Y = foot
		for list.Dx() > leastList && s.telling(told, flow, layout.LeastPx, false) > foot { // it gives way to the words
			list.Min.X += apart
			flow.Beside.Room += apart
			if of.Held {
				flow.Under.Room += apart
			}
		}
		s.theirMoments(of.Moments, list, 0)
	case n > 0:
		row := at.Row
		for flow.Foot = foot - atlas.HeadBar - row*n - apart; row > at.RowLeast && s.telling(told, flow, layout.LeastPx, false) > flow.Foot; flow.Foot = foot - atlas.HeadBar - row*n - apart {
			row-- // the list gives way to the words
		}
		s.theirMoments(of.Moments, image.Rect(at.X, flow.Foot+apart, at.X+at.Room, foot), row)
	}
	s.tells(told, flow, px)
	s.LeadOn(of.Also, at.Leads, FollowPerson)
	s.Footed(nil, of.Article, says)
	return s.Finish(h)
}

// portrait draws somebody's portrait in its box, over what has to be said of it.
func (p *Painter) portrait(s *sheet, of application.PersonCard, box image.Rectangle) {
	const inside, step, up = 14, 40, 10
	s.Card(box)
	photo := box.Inset(inside)
	if of.Under != "" {
		photo.Max.Y -= step
		s.Shrunk(of.Under, image.Pt(box.Min.X+box.Dx()/2, box.Max.Y-inside-up), photo.Dx(), canvas.Sans, canvas.Middle, atlas.AxisPx, atlas.LeastPx)
	}
	s.Photographs(p.photographs, false, false, atlas.Shown{Key: of.Photograph, Held: true, Box: photo})
}

// theirMoments lists somebody's moments: each on one row so high, else in a cell with its date over
// its name.
func (s *sheet) theirMoments(of []worded.Happened, r image.Rectangle, row int) {
	const (
		aside, datePx, namePx         = 6, 36, 40
		sortPx, rowSortPx             = 34, 32
		most, dateY, nameMiddle       = 150, 42, 38 // how high a cell may be; the date from its top, the name under the middle of the rest
		dateRoom, nameX, sortRoom, to = 306, 322, 250, 16
	)
	s.Barred(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+atlas.HeadBar), "Moments")
	y := r.Min.Y + atlas.HeadBar
	step := row
	if row == 0 {
		step = min(most, (r.Max.Y-y)/len(of))
	}
	for _, m := range of {
		box := image.Rect(r.Min.X, y, r.Max.X, y+step)
		left, right, mid := r.Min.X+aside, r.Max.X-aside, y+step/2
		if row > 0 {
			s.dateIn(m.Date, image.Pt(left, mid), dateRoom, datePx)
			s.labelled(m.Label, r.Min.X+nameX, mid, right-sortRoom-r.Min.X-nameX, namePx, step)
			s.Shrunk(m.Sort, image.Pt(right, mid+screens.LabelDrop(rowSortPx)), sortRoom-to, canvas.SerifItalic, canvas.End, rowSortPx, atlas.LeastPx)
		} else {
			end := s.Label(m.Date, image.Pt(left, y+dateY), r.Dx(), datePx, canvas.Sans, canvas.Start)
			s.Shrunk(m.Sort, image.Pt(right, y+dateY), right-end-to, canvas.SerifItalic, canvas.End, sortPx, atlas.LeastPx)
			s.labelled(m.Label, left, y+(step+dateY)/2+to/2, right-left, namePx, step-nameMiddle)
		}
		s.Spot(box, OpenTheirMoment, m.At)
		y += step
		s.Ruled(r.Min.X, r.Max.X, y)
	}
}
