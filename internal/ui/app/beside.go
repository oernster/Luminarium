package app

import (
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// besides are the things of a subject that stand side by side, as its taps ask for them: to is the ID
// of the one at a place of the list to pick from, see opens the one in a place and asks whether that
// list is showing.
type besides struct {
	application.Sides
	acts paint.BesideActs
	to   func(at int) string
	see  func(i int)
	asks func() bool
}

// besideTap answers a tap on one of the pages of things side by side after what the subject's own acts
// did. Whatever answers a question lets go of it; what there is to pick from opens at the group of what
// is compared.
func (a *pages) besideTap(s atlas.Spot, of besides) {
	asked := a.view.asks
	a.view.asks = application.NothingAsked
	a.Turn(0)
	switch s.Act {
	case of.acts.Change:
		a.view.asks = application.WhichChanges
	case of.acts.TakeOut:
		a.view.asks = application.WhichGoes
	case of.acts.Back:
		of.Back()
	case of.acts.Add:
		of.PickFor(application.MostBeside)
	case of.acts.Pick:
		of.Picked(of.to(s.At))
	case of.acts.Tap:
		switch asked {
		case application.WhichChanges:
			of.PickFor(s.At)
		case application.WhichGoes:
			of.TakeOut(s.At)
		default:
			of.see(s.At)
		}
	}
	if of.asks() {
		a.Turn(loop.LastLookedAt)
	}
}
