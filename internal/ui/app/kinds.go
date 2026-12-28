package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// kindsPainter draws the pages of the light sources and of the displays. page is that of what takes
// more than one; says is what came of asking for the article.
type kindsPainter interface {
	Kinds(h worded.Head, of application.KindsPage) atlas.Drawn
	Family(h worded.Head, of application.FamilyPage) atlas.Drawn
	Kind(h worded.Head, of application.KindPage, page int, says string) atlas.Drawn
	Mechanism(h worded.Head, of application.MechanismPage, page int, says string) atlas.Drawn
	CompareKinds(h worded.Head, of application.KindsCompared) atlas.Drawn
	PickKinds(h worded.Head, of application.KindsToPick, page int) atlas.Drawn
}

func (a *pages) kinds(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.KindsShowing() {
	case application.OneFamily:
		return p.Family(h, a.desk.TheFamily())
	case application.OneKind:
		return p.Kind(h, a.desk.TheKind(), a.view.page, says)
	case application.OneMechanism:
		return p.Mechanism(h, a.desk.TheMechanism(), a.view.page, says)
	case application.SideBySideKinds:
		return p.CompareKinds(h, a.desk.TheKindsCompared(a.view.asks))
	case application.PickKind:
		return p.PickKinds(h, a.desk.TheKindsToPick(), a.view.page)
	}
	return p.Kinds(h, a.desk.TheKinds())
}

// kindsTap answers a tap on one of them. Every page it leads to is seen from its start.
func (a *pages) kindsTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.view = view{asks: a.view.asks}
	switch s.Act {
	case paint.SeeFamily:
		a.desk.OpenFamily(s.At)
	case paint.SeeKind:
		a.desk.OpenKind(s.At)
	case paint.SeeKindsStory:
		a.desk.SeeKindsStory()
	case paint.SeeLayouts:
		a.desk.SeePixels()
	case paint.SeeFamilyPieces:
		a.desk.SeeObjectsOfFamily()
	case paint.SeeKindPieces:
		a.desk.SeeObjectsOfKind()
	case paint.SeeKindPhoto:
		a.desk.SeePictured()
	case paint.SeeKindDrawing:
		a.desk.SeeDrawn()
	case paint.FollowKind:
		a.desk.FollowKind(s.At)
	case paint.SeeStage:
		a.desk.SeeStage(s.At)
	case paint.CompareKind:
		a.desk.CompareKinds()
	}
	a.besideTap(s, besides{
		Sides: a.desk.KindsBeside(), acts: paint.KindsBeside,
		to:   func(at int) string { return a.desk.TheKindsToPick().ID(at) },
		see:  func(i int) { a.desk.SeeKind(a.desk.TheKindsCompared(application.NothingAsked).Of[i].ID) },
		asks: func() bool { return a.desk.KindsShowing() == application.PickKind },
	})
}
