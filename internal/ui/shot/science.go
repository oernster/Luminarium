package shot

import (
	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// scienceShots are the pages of the science.
func scienceShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Science)
	add("science", p.Science(d.Head(), d.TheScience(), 0))
	d.SeePrinciple("total-internal-reflection")
	add("principle", p.Principle(d.Head(), d.ThePrinciple(), ""))
}
