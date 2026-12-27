package fit

import (
	"testing"

	"remarkablepro-common/domain/keyed"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
)

// FR-038, FR-040, FR-042: every page of the objects by date holds its cards, whose photographs are
// all held; so do those of a choice and what is said where nothing fits.
func TestCollectionFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Collection)
		for _, c := range r.TheCollection().Of {
			r.Letters(c.ID, c.Name+c.Date+c.Museum)
			if !c.Held {
				r.Errorf("%s has no photograph", c.ID)
			}
		}
		pages := func(what string) {
			r.EachPage(what, func(page int) atlas.Drawn { return r.p.Collection(r.Head(), r.TheCollection(), page) })
		}
		pages("the objects by date")
		r.StartChoosing()
		for by := range application.ChoicesBy { // the two last under each, with the longest names
			of := r.TheChoices().Of[by]
			for _, o := range of[len(of)-2:] {
				r.Choose(by, o.At)
			}
			pages("some of them")
		}
	})
}

// FR-039: the choices hold their names with none taken, with each and with all; so does every page
// of the museums.
func TestChoosingFits(t *testing.T) {
	over(t, func(r rig) {
		r.StartChoosing()
		pages := func(what string) {
			r.EachPage(what, func(page int) atlas.Drawn { return r.p.Choose(r.Head(), r.TheChoices(), page) })
		}
		pages("nothing chosen")
		for by := range application.ChoicesBy {
			of := r.TheChoices().Of[by]
			for i := range of {
				r.Choose(by, i)
			}
			pages("all of a heading")
		}
		for _, k := range r.Kinds.Kinds.All() {
			r.SeeObjectsOf(application.Choice{Kind: keyed.Names(k.ID)})
			r.StartChoosing()
			r.Fits("of the kind "+k.ID, r.p.Choose(r.Head(), r.TheChoices(), 0))
			r.ShowChosen()
			r.Fits("the objects of the kind "+k.ID, r.p.Collection(r.Head(), r.TheCollection(), 0))
		}
	})
}
