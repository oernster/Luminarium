package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// objectPainter draws an object's page, the objects side by side and those to pick from.
type objectPainter interface {
	Object(h worded.Head, of application.ObjectPage) atlas.Drawn
	Compare(h worded.Head, of application.ObjectsCompared) atlas.Drawn
	Pick(h worded.Head, of application.ObjectsToPick, page int) atlas.Drawn
}

func (a *pages) object(p Painter, _ string) atlas.Drawn {
	switch h := a.desk.Head(); a.desk.Page().Collection.View {
	case application.SideBySide:
		return p.Compare(h, a.desk.TheCompare(a.view.asks))
	case application.PickObject:
		return p.Pick(h, a.desk.ThePick(), a.view.page)
	default:
		return p.Object(h, a.desk.TheObject())
	}
}

// objectTap answers a tap on one of them.
func (a *pages) objectTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.CompareIt:
		a.desk.StartCompare()
	case paint.ObjectLeadsOn:
		a.desk.FollowObject(s.At)
	}
	a.besideTap(s, besides{
		Sides: a.desk.ObjectsBeside(), acts: paint.ObjectsBeside,
		to:   func(at int) string { return a.desk.ThePick().ID(at) },
		see:  func(i int) { a.desk.SeeObject(a.desk.TheCompare(application.NothingAsked).Of[i].ID) },
		asks: func() bool { return a.desk.Page().Collection.View == application.PickObject },
	})
}
