package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// peoplePainter draws the pages of the people and the institutions.
type peoplePainter interface {
	People(h worded.Head, of application.PeoplePage, page int) atlas.Drawn
	Person(h worded.Head, of application.PersonPage, says string) atlas.Drawn
}

func (a *pages) people(p Painter, says string) atlas.Drawn {
	if a.desk.Page().People.View == application.OnePerson {
		return p.Person(a.desk.Head(), a.desk.ThePerson(), says)
	}
	return p.People(a.desk.Head(), a.desk.ThePeople(), a.view.page)
}

// peopleTap answers a tap on one of them.
func (a *pages) peopleTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Turn(0)
	switch s.Act {
	case paint.OpenPerson:
		a.desk.SeePersonAt(s.At)
	case paint.FollowPerson:
		a.desk.FollowPerson(s.At)
	case paint.OpenTheirMoment:
		a.desk.SeeMomentAt(s.At)
	}
}
