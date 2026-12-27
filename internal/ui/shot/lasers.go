package shot

import (
	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// lasersShots draws the masers and lasers and the ruby laser.
func lasersShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Lasers)
	add("lasers", p.Lasers(d.Head(), d.TheLasers(), ""))
	d.SeeLaser("ruby")
	add("laser", p.Lasers(d.Head(), d.TheLasers(), ""))
	d.Show(application.Lasers)
}
