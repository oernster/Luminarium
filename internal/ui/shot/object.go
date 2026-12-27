package shot

import (
	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// shown is the object of the pictures: the one the approved drawings show.
const shown = "cleveland-museum-of-art-2017-13"

// The object whose page the approved drawing shows and those it has side by side.
const (
	stopper   = "national-museum-of-american-em-252624"
	firstOf   = "cleveland-museum-of-art-1951-539"
	besideIt  = "the-metropolitan-museum-of-2002-391-1a-e"
	besideTwo = "national-museum-of-african-2017-111-5"
)

// objectShots are the pages of one object and of the objects side by side.
func objectShots(add adds, p *paint.Painter, d *application.Desk) {
	d.SeeObject(stopper)
	add("object", p.Object(d.Head(), d.TheObject()))
	for _, id := range []string{firstOf, besideIt, besideTwo} {
		d.SeeObject(id)
		d.StartCompare()
	}
	add("compare", p.Compare(d.Head(), d.TheCompare(application.NothingAsked)))
}
