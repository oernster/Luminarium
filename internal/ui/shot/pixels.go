package shot

import (
	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// pixelsShots draws the page of the layouts of pixels at the one of the approved drawing.
func pixelsShots(add adds, p *paint.Painter, d *application.Desk) {
	d.SeePixels()
	d.ShowLayout(d.Pixels.Place("woled"))
	add("pixels", p.Pixels(d.Head(), d.ThePixels()))
}
