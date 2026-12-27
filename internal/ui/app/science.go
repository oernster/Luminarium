package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// sciencePainter draws the pages of the science.
type sciencePainter interface {
	Science(h worded.Head, of application.SciencePage, page int) atlas.Drawn
	Principle(h worded.Head, of application.PrinciplePage, says string) atlas.Drawn
}

// scienceView is what of those pages the desk does not keep: that the list has been opened, so that
// it opens on the page of the principle last looked at.
type scienceView struct{ listed bool }

func (a *pages) science(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	if a.desk.Page().Science.View == application.OnePrinciple {
		return p.Principle(h, a.desk.ThePrinciple(), says)
	}
	of := a.desk.TheScience()
	if !a.view.science.listed {
		a.view.science.listed, a.view.page = true, of.Chosen
	}
	return p.Science(h, of, a.view.page)
}

// scienceTap answers a tap on one of them. Each leads to another page, so what the view has goes.
func (a *pages) scienceTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.SeePrinciple:
		a.desk.SeePrincipleAt(s.At)
	case paint.FollowPrinciple:
		a.desk.FollowPrinciple(s.At)
	case paint.TryIt:
		a.desk.TryIt()
	}
}
