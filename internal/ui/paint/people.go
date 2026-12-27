package paint

import (
	"image"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"

	"luminarium/internal/application"
)

// What the pages of this subject ask for; the comment says what a Spot's At is.
const (
	OpenPerson      = PeopleActs + iota // the place in the list, the institutions after the people
	FollowPerson                        // the place of the way on
	OpenTheirMoment                     // the place of the moment among all
)

// peopleRows are how many rows of two a page of the list has.
const peopleRows = 6

// People draws a page of the people in the order they lived, then the institutions in the order
// they were founded (FR-052). A page less than nought is the one with whoever was last looked at.
func (p *Painter) People(h worded.Head, of application.PeoplePage, page int) atlas.Drawn {
	const across, each, between = 2, 2 * peopleRows, 14
	s, at := p.head(h), p.g.People
	lives := len(of.People)
	first := lives + lives%across // the cell of the first institution, which starts a row
	chosen := of.Chosen
	if chosen >= lives {
		chosen += first - lives
	}
	place := atlas.PlaceIn(first+len(of.Houses), each, page, chosen)
	place.Onward = "Later"

	head := func(y int, title string) int {
		s.Barred(image.Rect(at.All.Min.X, y, at.All.Max.X, y+atlas.HeadBar), title)
		return y + atlas.HeadBar
	}
	y, wide := at.All.Min.Y, (at.All.Dx()-at.Apart)/across
	rowsOf := func(cells int) int { return (cells + across - 1) / across }
	living := max(0, min(place.To, first)-place.From)
	step := at.HouseRow
	if living > 0 {
		free := at.All.Dy() - atlas.HeadBar
		if place.To > first {
			free -= between + atlas.HeadBar + at.HouseRow*(peopleRows-rowsOf(living))
		}
		step = free / rowsOf(living)
		y = head(y, "People, in the order they lived")
	}
	var photos []atlas.Shown
	for i := place.From; i < place.To; i++ {
		if i == first {
			if living > 0 {
				y += between
			}
			y, step = head(y, "Institutions, in the order they were founded"), at.HouseRow
		}
		x := at.All.Min.X + i%across*(wide+at.Apart)
		cell := image.Rect(x, y, x+wide, y+step)
		switch {
		case i < lives:
			photos = append(photos, s.personCell(of.People[i], cell, at.Portrait))
			s.Spot(cell, OpenPerson, i)
		case i >= first:
			s.personCell(of.Houses[i-first], cell, 0)
			s.Spot(cell, OpenPerson, i-first+lives)
		}
		if i%across == across-1 || i == place.To-1 {
			y += step
			s.Ruled(at.All.Min.X, at.All.Max.X, y)
		}
	}
	s.Photographs(p.photographs, true, false, photos...)
	s.Turning(place)
	return s.Finish(h)
}

// personCell writes who somebody is beside the place of their portrait, which it answers; one of
// no width is that of an institution.
func (s *sheet) personCell(of application.PersonCard, cell image.Rectangle, portrait int) atlas.Shown {
	const (
		over, aside                    = 7, 24
		namePx, leastName, px, pitch   = 42, 36, 34, 41
		up                             = 10 // from the foot of a line to its baseline
		until                          = " to "
		laterPx, laterStep, laterUnder = atlas.LeastPx, 34, 4
		underRoom                      = 200 // what stands under a portrait asks for so much
	)
	photo := image.Rect(cell.Min.X, cell.Min.Y+over, cell.Min.X+portrait, cell.Max.Y-over)
	x := cell.Min.X
	if portrait > 0 {
		x = photo.Max.X + aside
	}
	room := cell.Max.X - x
	var notice []string
	switch {
	case of.Under == "":
	case portrait < underRoom: // it stands under who that is
		notice = []string{"Portrait: " + of.Under}
	default:
		photo.Max.Y -= laterStep
		s.Label(of.Under, image.Pt(photo.Min.X+portrait/2, photo.Max.Y+laterStep-laterUnder), portrait+aside, laterPx, canvas.Sans, canvas.Middle)
	}
	name, size := s.InLines(of.Name, room, namePx, leastName, 1)
	life := []string{of.Life}
	if cut := strings.Index(of.Life, until); cut >= 0 && s.WidthOf(of.Life, px, canvas.Sans) > room {
		life = []string{of.Life[:cut+len(until)-1], of.Life[cut+len(until):]}
	}
	who := s.Broken(of.Role, room, px, canvas.SerifItalic)
	lines := len(name) + len(life) + len(who) + len(notice)
	each := min(pitch, cell.Dy()/lines)
	y := cell.Min.Y + (cell.Dy()-each*lines)/2 + each - up
	for _, some := range []struct {
		of []string
		px int
		st canvas.Style
	}{{name, size, canvas.SansBold}, {life, px, canvas.Sans}, {who, px, canvas.SerifItalic}, {notice, laterPx, canvas.Sans}} {
		for _, l := range some.of {
			s.Label(l, image.Pt(x, y), room, some.px, some.st, canvas.Start)
			y += each
		}
	}
	return atlas.Shown{Key: of.Photograph, Held: of.Held, Box: photo, Otherwise: s.noPortrait}
}
