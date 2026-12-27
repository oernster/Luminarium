package shot

import (
	"remarkablepro-common/domain/keyed"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// collectionShots are the pages of the collection but an object's: the choices are those of the
// approved drawing.
func collectionShots(add adds, p *paint.Painter, d *application.Desk) {
	const last = -1 // the page that has the object last looked at
	d.SeeObject(besideIt)
	d.Show(application.Collection)
	add("collection", p.Collection(d.Head(), d.TheCollection(), last))
	names := func(all ...string) (of keyed.Names) {
		for _, n := range all {
			of = of.Turned(n)
		}
		return of
	}
	d.SeeObjectsOf(application.Choice{
		Family: names("flame-and-oil", "candles"), Region: names("North America"), Century: names("18th", "19th"),
		Museum: names("The Metropolitan Museum of Art", "National Museum of American History"),
	})
	d.StartChoosing()
	add("choose", p.Choose(d.Head(), d.TheChoices(), 0))
	d.ClearChoices()
}
