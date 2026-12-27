package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// detectorsPainter draws the pages of the detectors.
type detectorsPainter interface {
	Detectors(h worded.Head, of application.DetectorsPage) atlas.Drawn
	Detector(h worded.Head, of application.DetectorPage, says string) atlas.Drawn
	Given(h worded.Head, of application.GivenPage) atlas.Drawn
}

func (a *pages) detectors(p Painter, says string) atlas.Drawn {
	h := a.desk.Head()
	switch a.desk.Page().Detectors.View {
	case application.OneDetector:
		return p.Detector(h, a.desk.TheDetector(), says)
	case application.WhatIsGiven:
		return p.Given(h, a.desk.WhatADetectorGives())
	}
	return p.Detectors(h, a.desk.TheDetectors())
}

// detectorsTap answers a tap on one of them.
func (a *pages) detectorsTap(_ Painter, s atlas.Spot, _ image.Point) {
	a.Leave()
	switch s.Act {
	case paint.SeeDetector:
		a.desk.SeeDetectorAt(s.At)
	case paint.SeeGiven:
		a.desk.SeeWhatIsGiven()
	case paint.FollowDetector:
		a.desk.FollowDetector(s.At)
	case paint.SeeDetectors:
		a.desk.Show(application.Detectors)
	}
}
