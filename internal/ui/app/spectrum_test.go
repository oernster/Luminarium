package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/ui/paint"
)

func (p drawn) Spectrum(h worded.Head, of application.SpectrumPage) atlas.Drawn {
	return p.Said(p.Painter.Spectrum(h, of), "spectrum: %s %s, %s", of.Named, of.Value, of.Marked)
}

func (p drawn) Band(h worded.Head, of application.BandPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Band(h, of, says), "band: %s", of.Name)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestSpectrumOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Spectrum)
	r.Sees("spectrum: ", "550 nm")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("spectrum: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-030, FR-031, FR-034: the marks change, a tap on the axis or on the strip goes to the wavelength
// that stands there and the two arrows go a step.
func TestAlongTheSpectrum(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Spectrum)
	r.Sees("550 nm", spectrum.Wavelength.String())
	r.Does(paint.StepAxis, 1)
	r.Sees("560 nm")
	r.Does(paint.StepAxis, 0)
	r.Sees("550 nm")
	r.Along(paint.TapStrip, 0)
	r.Sees("380 nm")
	r.Along(paint.TapAxis, 0)
	r.Sees("1 pm")
	r.Does(paint.MarkAxis, int(spectrum.Energy))
	r.Sees(spectrum.Energy.String())
	r.Screen.Turn(t, surface.Landscape)
	r.Along(paint.TapStrip, 0)
	r.Sees("spectrum: ", spectrum.Energy.String())
}

// FR-032: a band opens from its button and leads to those beside it; the way back is the axis.
func TestABandOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Spectrum)
	r.Sees("spectrum: ")
	r.Does(paint.SeeBandAt, 0)
	r.Sees("band: Gamma rays")
	r.Does(atlas.Move, -1)
	r.Sees("band: X-rays")
	r.Does(paint.FollowBand, 0)
	r.Sees("person: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}
