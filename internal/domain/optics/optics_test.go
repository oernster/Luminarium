package optics

import (
	"testing"

	"luminarium/internal/domain/science"
)

// FR-090: a component shows the formula of the principle it names; one that names none shows none.
func TestTheFormulaOfAComponent(t *testing.T) {
	t.Parallel()
	of := New([]Part{{ID: "lens", Shows: "thin"}, {ID: "mirror"}})
	from := science.New([]science.Principle{{ID: "thin", Formula: &science.Formula{Text: "1 / f"}}}, nil)
	if got := of.One("lens").FormulaOf(from); got == nil || got.Text != "1 / f" {
		t.Errorf("the lens shows %v", got)
	}
	if got := of.One("mirror").FormulaOf(from); got != nil {
		t.Errorf("the mirror shows %v", got)
	}
}

// FR-091: a band has the detectors that name it; one that serves few others stands before one that
// serves many.
func TestTheDetectorsOfABand(t *testing.T) {
	t.Parallel()
	l := NewDetectors([]Detector{{ID: "film", Bands: []string{"visible", "x-rays"}}, {ID: "aerial", Bands: []string{"radio"}}, {ID: "counter", Bands: []string{"x-rays"}}}, []Saying{{ID: "raw"}})
	got := l.Serving("x-rays")
	if len(got) != 2 || got[0].ID != "counter" || got[1].ID != "film" {
		t.Errorf("%d detectors serve X-rays", len(got))
	}
	if len(l.Serving("infrared")) != 0 || l.One("aerial").Serves("visible") || l.Said.One("raw") == nil {
		t.Error("a detector serves a band it does not name")
	}
}
