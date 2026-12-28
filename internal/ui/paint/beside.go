package paint

import (
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"

	"luminarium/internal/application"
)

// BesideActs are what the places on the pages of things side by side ask for: Change and TakeOut ask
// which one, Back lets a question go, Add asks for one more, Pick takes the one at a place in the
// whole list and Tap is on one that stands there.
type BesideActs struct{ Change, TakeOut, Back, Add, Pick, Tap atlas.Act }

// compared draws things side by side with the buttons under them; thing is what one is called and
// stands how it is shown.
func compared[T any](p *Painter, s *sheet, of application.ComparePage[T], at atlas.Abreast, thing string, acts BesideActs, stands func(T) atlas.Standing) {
	standing := make([]atlas.Standing, len(of.Of))
	for i, o := range of.Of {
		standing[i] = stands(o)
	}
	add := atlas.Button{Label: "Add " + thing, Act: acts.Add}
	buttons := []atlas.Button{{Label: "Change " + thing, Act: acts.Change}}
	switch {
	case of.Asks != "": // one of them answers it or nothing does
		add = atlas.Button{}
		buttons = []atlas.Button{{Label: screens.BackLabel, Act: acts.Back}}
	case of.Fewer:
		buttons = append(buttons, atlas.Button{Label: "Take one out", Act: acts.TakeOut})
	}
	s.Abreast(p.photographs, standing, of.Rows, at, acts.Tap, of.Asks, add)
	s.Pressed(s.g.Along(len(buttons)), buttons...)
}

// picking draws a page of the things to pick one from, under the groups to go to. page is that of
// the list; below 0 it is the first of the group of what is compared.
func picking[T any](p *Painter, s *sheet, of application.PickPage[T], page int, at atlas.Picking, acts BesideActs, card func(T) atlas.Pickable) {
	groups := make([]atlas.PickGroup, len(of.Groups))
	for i, g := range of.Groups {
		groups[i].Name = g.Name
		for _, o := range g.Of {
			groups[i].Of = append(groups[i].Of, card(o))
		}
	}
	s.Picking(p.photographs, of.Asks, groups, at, of.Near, page, acts.Pick, atlas.Button{Label: screens.BackLabel, Act: acts.Back})
}
