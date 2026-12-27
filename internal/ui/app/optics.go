package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// opticsPainter draws the pages of the optical components.
type opticsPainter interface {
	Optics(h worded.Head, of []application.OpticCell, chosen, page int) atlas.Drawn
	Optic(h worded.Head, of application.OpticPage, says string) atlas.Drawn
}

// opticsView is what of those pages the desk does not keep: that the list has been opened, so that it
// opens on the page of the component last looked at.
type opticsView struct{ listed bool }

func (a *pages) optics(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	if a.desk.Page().Optics.View == application.OneOptic {
		return p.Optic(h, a.desk.TheOptic(), says)
	}
	all, chosen := a.desk.TheOptics()
	if !a.view.optics.listed {
		a.view.optics.listed, a.view.page = true, -1
	}
	return p.Optics(h, all, chosen, a.view.page)
}

// opticsTap answers a tap on one of them. Each leads to another page, so what the view has goes.
func (a *pages) opticsTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.SeeOptic:
		a.desk.SeeOpticAt(s.At)
	case paint.FollowOptic:
		a.desk.FollowOptic(s.At)
	}
}
