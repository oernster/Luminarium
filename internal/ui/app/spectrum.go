package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/domain/spectrum"
	"luminarium/internal/ui/paint"
)

// spectrumPainter draws the pages of the spectrum.
type spectrumPainter interface {
	Spectrum(h worded.Head, of application.SpectrumPage) atlas.Drawn
	Band(h worded.Head, of application.BandPage, says string) atlas.Drawn
}

func (a *pages) spectrum(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	if a.desk.Page().Spectrum.View == application.OneBand {
		return p.Band(h, a.desk.TheBand(), says)
	}
	return p.Spectrum(h, a.desk.TheSpectrum())
}

// spectrumTap answers a tap on one of them. One on the axis or on the strip goes to the wavelength
// that stands there.
func (a *pages) spectrumTap(p Painter, s atlas.Spot, at image.Point) {
	along := func(r image.Rectangle, axis spectrum.Axis) {
		a.desk.GoTo(axis.At(float64(at.X-r.Min.X) / float64(r.Dx())))
	}
	switch g := p.Geometry().Spectrum; s.Act {
	case paint.MarkAxis:
		a.desk.Mark(spectrum.Marked(s.At))
	case paint.TapAxis:
		along(g.Axis, spectrum.Whole)
	case paint.TapStrip:
		along(g.Strip, spectrum.Seen)
	case paint.StepAxis:
		a.desk.GoAlong(s.At + s.At - 1)
	case paint.SeeBandAt:
		a.Leave()
		a.desk.SeeBandAt(s.At)
	case paint.FollowFinder:
		a.Leave()
		a.desk.FollowFinder(s.At)
	case paint.AllFinders:
		a.Leave()
		a.desk.Show(application.Detectors)
	case paint.FollowBand:
		a.Leave()
		a.desk.FollowBand(s.At)
	}
}
