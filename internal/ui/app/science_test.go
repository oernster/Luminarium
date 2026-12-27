package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/atlas"

	"luminarium/internal/application"
	"luminarium/internal/ui/paint"
	"luminarium/testkit"
)

func (p drawn) Science(h worded.Head, of application.SciencePage, page int) atlas.Drawn {
	return p.Said(p.Painter.Science(h, of, page), "science: %s", of.Pages[page][0].Name)
}

func (p drawn) Principle(h worded.Head, of application.PrinciplePage, says string) atlas.Drawn {
	return p.Said(p.Painter.Principle(h, of, says), "principle: %s", of.ID)
}

// FR-001, FR-008: the subject opens from its tile, turns with the tablet and leads back to the
// front page.
func TestScienceOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Science)
	r.Sees("science: Waves and photons")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("science: ")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-060, FR-061: the list turns, a principle opens from it and leads to others and to its
// experiment; the list opens again on the page that has the principle last looked at.
func TestAPrincipleOpens(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Science)
	r.Sees("science: ")
	r.Does(atlas.Turn, 1)
	r.Sees("science: Bending and spreading")
	place := testkit.Sources().Science.Place
	r.Does(paint.SeePrinciple, place("reflection"))
	r.Sees("principle: reflection")
	r.Does(atlas.Move, 1)
	r.Sees("principle: refraction")
	r.Does(paint.FollowPrinciple, 0)
	r.Sees("principle: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("science: Bending and spreading")
	r.Does(paint.SeePrinciple, place("refraction"))
	r.Sees("principle: refraction")
	r.Does(paint.TryIt, 0)
	r.Sees("laboratory: ")
}
