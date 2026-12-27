package shot

import (
	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// spectrumShots are the pages of the spectrum.
func spectrumShots(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Spectrum)
	add("spectrum", p.Spectrum(d.Head(), d.TheSpectrum()))
	d.SeeBand("x-rays")
	add("band", p.Band(d.Head(), d.TheBand(), ""))
}
