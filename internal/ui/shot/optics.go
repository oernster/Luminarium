package shot

import (
	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// opticsShots are the pages of the optical components and of the detectors that the approved drawings
// show.
func opticsShots(add adds, p *paint.Painter, d *application.Desk) {
	const first = 0
	d.Show(application.Optics)
	all, chosen := d.TheOptics()
	add("optics", p.Optics(d.Head(), all, chosen, first))
	for i, of := range all {
		if of.ID == "grating" {
			d.SeeOpticAt(i)
		}
	}
	add("optic", p.Optic(d.Head(), d.TheOptic(), ""))
	d.Show(application.Detectors)
	add("detectors", p.Detectors(d.Head(), d.TheDetectors()))
	d.SeeWhatIsGiven()
	add("reading", p.Given(d.Head(), d.WhatADetectorGives()))
	for i := range d.TheDetectors().Rows {
		if d.SeeDetectorAt(i); d.TheDetector().ID == "ccd" {
			add("detector", p.Detector(d.Head(), d.TheDetector(), ""))
		}
	}
}
