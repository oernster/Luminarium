package pixels

import (
	"testing"

	"remarkablepro-common/domain/outlines"
)

// FR-029, NFR-COLOUR-004: a layout names each of its colours once; a letter tells each.
func TestTheColoursOfALayout(t *testing.T) {
	t.Parallel()
	l := New([]Layout{{ID: "pentile", Parts: []Part{{Name: "red"}, {Name: "green"}, {Name: "blue"}, {Name: "green"}}}}).One("pentile")
	got := l.Colours()
	if len(got) != 3 || got[1].Name != "green" || got[2].Letter() != "B" {
		t.Errorf("%v", got)
	}
}

// FR-028: an outline is said to be one pixel only where it is; that of a tile which serves four is not.
func TestWhatTheOutlineGoesRound(t *testing.T) {
	t.Parallel()
	square := func(side float64) []outlines.Point {
		return []outlines.Point{{side, 0}, {side, side}, {0, side}, {0, 0}}
	}
	for side, one := range map[float64]bool{1: true, 1.1: true, 2: false} {
		l := Layout{Cell: [2]float64{2, 2}, Pixels: 4, Outline: square(side)}
		if l.OutlinesOne() != one {
			t.Errorf("a square of %v", side)
		}
	}
}
