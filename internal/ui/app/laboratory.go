package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

// laboratoryPainter draws the pages of the laboratory but those of the matrix.
type laboratoryPainter interface {
	Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn
}

func (a *pages) laboratory(p Painter, _ string) atlas.Drawn {
	return p.Laboratory(a.desk.Head(), a.desk.TheLaboratory())
}

// laboratoryTap answers a tap on one of them (FR-070 to FR-072).
func (a *pages) laboratoryTap(_ Painter, s atlas.Spot, _ image.Point) {
	switch s.Act {
	case paint.SeeExperiment:
		a.desk.SeeExperiment(application.LaboratoryView(s.At))
	case paint.StepLess:
		a.desk.Change(application.Knob(s.At), -1)
	case paint.StepMore:
		a.desk.Change(application.Knob(s.At), 1)
	case paint.ResetExperiment:
		a.desk.Reset()
	case paint.ChooseGlass:
		a.desk.ChooseGlass(s.At)
	case paint.SeeOnward:
		a.desk.SeeOnward()
	}
}
