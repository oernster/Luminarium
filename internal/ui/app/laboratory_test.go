package app

import (
	"slices"
	"strings"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
)

func (p drawn) Laboratory(h worded.Head, of application.LaboratoryPage) atlas.Drawn {
	said := []string{of.View.String()}
	for _, k := range of.Settings {
		said = append(said, k.Value)
	}
	for _, g := range of.Prism.Glasses {
		if g.On {
			said = append(said, g.Name)
		}
	}
	return p.Said(p.Painter.Laboratory(h, of), "laboratory: %s", strings.Join(said, ", "))
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestLaboratoryOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	r.Sees("laboratory: ")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("laboratory: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-070 to FR-072, FR-079: a card opens its experiment, whose arrows turn its settings and whose
// buttons lead on; Reset gives back those of the one showing and a glass is chosen by its name.
func TestTheExperimentsAnswerTaps(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Laboratory)
	see := func(v application.LaboratoryView) { r.Does(paint.SeeExperiment, int(v)) }
	r.Sees("laboratory: Laboratory")
	see(application.GlowingBody)
	r.Sees("laboratory: Glowing body, 3,000 K, 550 nm")
	r.Does(paint.StepMore, int(application.KnobTemperature))
	r.Sees("laboratory: Glowing body, 3,100 K, 550 nm")
	see(application.Refraction)
	r.Sees("laboratory: Refraction, 1.00, air, 1.50, 30°")
	r.Does(paint.StepLess, int(application.KnobComes))
	r.Sees("laboratory: Refraction, 1.00, air, 1.50, 29°")
	r.Does(paint.ResetExperiment, 0)
	r.Sees("laboratory: Refraction, 1.00, air, 1.50, 30°")
	see(application.ThePrism)
	r.Sees("laboratory: Prism, 590 nm, N-BK7")
	const flint = 2 // its place in the list
	r.Does(paint.ChooseGlass, flint)
	r.Sees("laboratory: Prism, 590 nm, F2")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, slices.Index(application.Subjects, application.Laboratory))
	r.Sees("laboratory: Laboratory")
	see(application.GlowingBody)
	r.Sees("laboratory: Glowing body, 3,100 K, 550 nm")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("laboratory: Laboratory")
	see(application.LEDColour)
	r.Sees("laboratory: Colour of an LED, 2.00 eV, 2.00 eV")
	r.Does(paint.StepLess, int(application.KnobGapCoarse))
	r.Sees("laboratory: Colour of an LED, 1.50 eV, 1.50 eV")
}
