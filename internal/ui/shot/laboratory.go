package shot

import (
	"luminarium/internal/application"
	"luminarium/internal/domain/laboratory"
	"luminarium/internal/ui/paint"
)

// laboratoryShots are the pages of the laboratory but those of the matrix.
func laboratoryShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Laboratory)
	take := func(name string) { add(name, p.Laboratory(d.Head(), d.TheLaboratory())) }
	take("laboratory")
	first := d.Page().Laboratory
	for _, of := range []struct {
		name string
		view application.LaboratoryView
		set  func(*application.LaboratoryAt)
	}{
		{"photon", application.OnePhoton, nil}, {"body", application.GlowingBody, nil}, {"refraction", application.Refraction, nil},
		// From glass into air, past the critical angle.
		{"reflection", application.Refraction, func(at *application.LaboratoryAt) { at.Border.From, at.Border.Beyond, at.Border.Angle = 1500, 1000, 45 }},
		{"prism", application.ThePrism, nil},
		{"surface", application.OnASurface, func(at *application.LaboratoryAt) { at.Surface.Tilt = 60 }},
		{"size", application.DisplaySize, nil},
		{"slit", application.OneSlit, nil}, {"slits", application.TwoSlits, nil},
		{"polarisers", application.Polarisers, nil}, {"fibre", application.Fibre, nil},
		{"led", application.LEDColour, nil},
		// The least gap: its light is infrared.
		{"led-unseen", application.LEDColour, func(at *application.LaboratoryAt) { at.LED.Gap = laboratory.GapHundredths.Least }},
		{"resonator", application.Modes, nil},
		{"resonator-short", application.Modes, func(at *application.LaboratoryAt) { at.Modes = laboratory.ResonatorSet{Length: 1, Group: 35} }},
	} {
		d.SeeExperiment(of.view)
		if of.set != nil {
			d.Set(of.set)
		}
		take(of.name)
		d.Set(func(at *application.LaboratoryAt) { *at = first })
	}
}
