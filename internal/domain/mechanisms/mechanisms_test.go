package mechanisms

import (
	"testing"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/outlines"
)

// FR-024, FR-028: a mechanism has its steps by the stage they are told of and its drawing.
func TestAMechanism(t *testing.T) {
	t.Parallel()
	step := func(s string, stages ...int) Step { return Step{cited.Words{Sentences: []string{s}}, stages} }
	l := New([]Mechanism{{ID: "led", Steps: []Step{step("a", 1), step("b", 1, 2), step("c")}, Stages: 2}, {ID: "crt", Display: true}}, map[string][]Stage{"led": {{Name: "first"}, {Name: "then"}}})
	m := l.One("led")
	if got := m.At(1); len(got) != 2 || len(m.At(2)) != 1 || len(m.At(3)) != 0 {
		t.Errorf("%d steps at the first stage", len(got))
	}
	if len(l.Drawn("led")) != m.Stages || l.Drawn("crt") != nil {
		t.Error("the wrong mechanism is drawn")
	}
	if got := l.Of(true); len(got) != 1 || got[0].ID != "crt" {
		t.Errorf("%d of displays", len(got))
	}
}

// NFR-COLOUR-004: a style of its own tells what moves; the box of a drawing holds its surfaces and lines.
func TestADrawing(t *testing.T) {
	t.Parallel()
	moving := 0
	for _, s := range Styles {
		if s.Moves() {
			moving++
		}
	}
	if moving != 4 || Wire.Moves() {
		t.Errorf("%d styles move", moving)
	}
	s := Stage{
		Surfaces: []Surface{{Shapes: []outlines.Shape{{Outline: []outlines.Point{{2, 3}, {6, 3}, {6, 5}}}}}},
		Lines:    []Line{{Points: []outlines.Point{{1, 4}, {4, 9}}}},
	}
	if got := s.Box(); got != [4]float64{1, 3, 6, 9} {
		t.Errorf("%v", got)
	}
	if got := (Stage{}).Box(); got != [4]float64{} {
		t.Errorf("an empty drawing takes %v", got)
	}
}
