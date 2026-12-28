package paint

import (
	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
)

// ObjectsBeside are what the pages of the objects side by side ask for.
var ObjectsBeside = BesideActs{Change: ChangeBeside, TakeOut: TakeOneOut, Back: BackToBeside, Add: AddBeside, Pick: PickIt, Tap: TapBeside}

// shownBeside is what shows an object in a list.
func (s *sheet) shownBeside(o application.BesideObject) atlas.Shown {
	return atlas.Shown{Key: o.ID, Held: o.Held, Otherwise: s.objectWithout}
}

// Compare draws the objects side by side (FR-044).
func (p *Painter) Compare(h worded.Head, of application.ObjectsCompared) atlas.Drawn {
	s := p.head(h)
	compared(p, s, of, p.g.Object.Beside, "an object", ObjectsBeside, func(o application.BesideObject) atlas.Standing {
		return atlas.Standing{Shown: s.shownBeside(o), Name: o.Name, Tag: o.Notice}
	})
	return s.Controls(h, atlas.Contents, atlas.ToList)
}

// Pick draws a page of the objects to pick one from, under the families to go to.
func (p *Painter) Pick(h worded.Head, of application.ObjectsToPick, page int) atlas.Drawn {
	s := p.head(h)
	picking(p, s, of, page, p.g.Object.Pick, ObjectsBeside, func(o application.BesideObject) atlas.Pickable {
		return atlas.Pickable{Shown: s.shownBeside(o), Name: o.Name, Tag: o.Notice, Under: o.Under}
	})
	return s.Controls(h, atlas.Contents, atlas.ToList)
}
