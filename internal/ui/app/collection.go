package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// collectionPainter draws the pages of the collection but an object's.
type collectionPainter interface {
	Collection(h worded.Head, of application.CollectionPage, page int) atlas.Drawn
	Choose(h worded.Head, of application.ChoosePage, page int) atlas.Drawn
}

func (a *pages) collection(p Painter, _ string) atlas.Drawn {
	if a.desk.Page().Collection.View == application.Choosing {
		return p.Choose(a.desk.Head(), a.desk.TheChoices(), a.view.page)
	}
	return p.Collection(a.desk.Head(), a.desk.TheCollection(), a.view.page)
}

// collectionTap answers a tap on one of them. A choice leaves the page of the museums where it is.
func (a *pages) collectionTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.CollectionObject:
		a.desk.SeeObjectAt(s.At)
	case paint.ToChoose:
		a.desk.StartChoosing()
	case paint.ShowChosen:
		a.desk.ShowChosen()
	case paint.ClearChoices:
		a.desk.ClearChoices()
	default:
		a.desk.Choose(application.ChoiceBy(s.Act-paint.ChooseFamily), s.At)
		return
	}
	a.Turn(0)
}
