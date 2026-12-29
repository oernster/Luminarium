package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

func (p drawn) Optics(h worded.Head, of []application.OpticCell, chosen, page int) atlas.Drawn {
	return p.Said(p.Painter.Optics(h, of, chosen, page), "optics: %d, page %d", chosen, page)
}

func (p drawn) Optic(h worded.Head, of application.OpticPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Optic(h, of, says), "optic: %s", of.ID)
}

func (p drawn) Detectors(h worded.Head, of application.DetectorsPage) atlas.Drawn {
	return p.Said(p.Painter.Detectors(h, of), "detectors: %d", len(of.Rows))
}

func (p drawn) Detector(h worded.Head, of application.DetectorPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Detector(h, of, says), "detector: %s", of.ID)
}

func (p drawn) Given(h worded.Head, of application.GivenPage) atlas.Drawn {
	return p.Said(p.Painter.Given(h, of), "given: %d", of.Most)
}

// FR-090: the list turns its pages, a component opens from it, the arrows go to its neighbours, it leads
// to its principles; the list opens again on the page of the component last looked at.
func TestAComponentOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Optics)
	r.Sees("optics: 0, page -1")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("optics: ")
	r.Does(atlas.Turn, 1)
	r.Sees("page 1")
	const polariser = 13
	r.Does(paint.SeeOptic, polariser)
	r.Sees("optic: polariser")
	r.Does(atlas.Move, 1)
	r.Sees("optic: waveplate")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("optics: 14, page -1")
	r.Does(paint.SeeOptic, polariser)
	r.Sees("optic: polariser")
	r.Does(paint.FollowOptic, 0)
	r.Sees("principle: malus")
}

// FR-091: a detector opens from the list, the arrows go to its neighbours and it leads to its
// principles; what a detector gives has its own page, which leads back to the list.
func TestADetectorOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Detectors)
	r.Sees("detectors: 20")
	r.Does(paint.SeeGiven, 0)
	r.Sees("given: 99")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("given: 99")
	r.Does(paint.SeeDetectors, 0)
	r.Sees("detectors: 20")
	r.Does(paint.SeeDetector, 1)
	r.Sees("detector: photographic-film")
	r.Does(atlas.Move, 1)
	r.Sees("detector: phototube")
	r.Does(paint.FollowDetector, 0)
	r.Sees("principle: ")
}

// FR-091: a band leads to the detectors that serve it and to the list of all of them.
func TestABandLeadsToItsDetectors(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Spectrum)
	r.Sees("spectrum: ")
	r.Does(paint.SeeBandAt, 0)
	r.Sees("band: Gamma rays")
	r.Does(paint.FollowFinder, 0)
	r.Sees("detector: scintillation")

	const infrared = 4 // has more of them than its page holds
	r = opened(t, application.Spectrum)
	r.Sees("spectrum: ")
	r.Does(paint.SeeBandAt, infrared)
	r.Sees("band: Infrared")
	r.Does(paint.AllFinders, 0)
	r.Sees("detectors: 20")
}
