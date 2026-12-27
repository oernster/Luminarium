package fit

import (
	"image"
	"testing"

	"remarkablepro-common/domain/outlines"

	"luminarium/internal/domain/mechanisms"
	"luminarium/internal/ui/layout"
	"luminarium/testkit"
)

// drawnLine is how wide the line round a part is on a page, in pixels.
const drawnLine = 3

// deepest is how deep the surfaces of a stage lie in one another, pair by pair, in the units of the
// drawing. Parts of one body are not compared, so each surface is a body of its own.
func deepest(s mechanisms.Stage, tell func(a, b string, deep float64)) (compared int) {
	for i, p := range s.Surfaces {
		for _, q := range s.Surfaces[i+1:] {
			compared++
			two := outlines.Stage{Parts: []outlines.Part{{Name: p.Name, Body: "one", Shapes: p.Shapes}, {Name: q.Name, Body: "other", Shapes: q.Shapes}}}
			if deep, _, _ := two.Clash(); deep > 0 {
				tell(p.Name, q.Name, deep)
			}
		}
	}
	return compared
}

// NFR-GEOMETRY-001: at every stage of every drawing no part lies over another by more than the line
// round it is wide, on the largest that a page could show it.
func TestNoPartLiesOverAnother(t *testing.T) {
	t.Parallel()
	all, compared := testkit.Sources().Mechanisms, 0
	for _, m := range all.All() {
		for _, s := range all.Drawn(m.ID) {
			box, unit := s.Box(), 0.0
			for _, plate := range []image.Rectangle{layout.Landscape.Kinds.Mechanism.Plate, layout.Portrait.Kinds.Mechanism.Plate} {
				unit = max(unit, min(float64(plate.Dx())/(box[2]-box[0]), float64(plate.Dy())/(box[3]-box[1])))
			}
			compared += deepest(s, func(a, b string, deep float64) {
				if deep*unit > drawnLine {
					t.Errorf("%s, %s: %s lies in %s by %.1f px", m.ID, s.Name, a, b, deep*unit)
				}
			})
		}
	}
	if compared == 0 {
		t.Error("nothing was compared")
	}
}

// NFR-GEOMETRY-001: a part moved into another is found.
func TestAPartInAnotherIsFound(t *testing.T) {
	t.Parallel()
	block := func(name string, x, y float64) mechanisms.Surface {
		return mechanisms.Surface{Name: name, Shapes: []outlines.Shape{{Outline: []outlines.Point{{x, y}, {x + 4, y}, {x + 4, y + 4}, {x, y + 4}}}}}
	}
	found := 0.0
	deepest(mechanisms.Stage{Surfaces: []mechanisms.Surface{block("a", 0, 0), block("b", 3, 1)}}, func(_, _ string, deep float64) { found = deep })
	if found != 1 {
		t.Errorf("a part 1 deep in another lies %g deep", found)
	}
}
