package shot

import (
	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// What those of one thing show: the family, the kind and the mechanism of the approved drawings, the
// last at the stage where the twist leads the light out.
const (
	shownFamily    = "discharge-in-a-gas"
	shownKind      = "oled"
	shownMechanism = "twisted_nematic"
	shownStage     = 1
	pickFrom       = 3 // the page of the list to pick from: the liquid crystals
)

// besideKinds are the displays side by side of the approved drawings.
var besideKinds = []string{shownKind, "tn-lcd", "electrophoretic"}

// kindsShots are the pages of the light sources and of the displays.
func kindsShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Light)
	add("sources", p.Kinds(d.Head(), d.TheKinds()))
	d.Show(application.Displays)
	add("displays", p.Kinds(d.Head(), d.TheKinds()))
	d.SeeFamily(shownFamily)
	add("family", p.Family(d.Head(), d.TheFamily()))
	d.SeeKind(shownKind)
	add("kind", p.Kind(d.Head(), d.TheKind(), 0, ""))
	d.SeeMechanism(shownMechanism)
	d.SeeStage(shownStage)
	add("mechanism", p.Mechanism(d.Head(), d.TheMechanism(), 0, ""))
	d.SeeKind(besideKinds[0])
	d.CompareKinds()
	add("kinds-pick", p.PickKinds(d.Head(), d.TheKindsToPick(), pickFrom))
	for _, id := range besideKinds[1:] {
		d.KindsBeside().PickFor(application.MostBeside)
		d.KindsBeside().Picked(id)
	}
	add("kinds-compare", p.CompareKinds(d.Head(), d.TheKindsCompared(application.NothingAsked)))
}
