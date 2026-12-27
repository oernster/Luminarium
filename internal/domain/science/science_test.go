package science

import "testing"

// FR-060, FR-061: the seven groups have names of their own; a principle is found by its group, a
// mechanism that shows it and the experiment for it.
func TestThePrinciples(t *testing.T) {
	t.Parallel()
	l := New([]Principle{{ID: "refraction", Group: Bending, Experiment: "refraction"}, {ID: "discharge", Group: Giving, Mechanisms: []string{"neon"}}}, []Figure{{ID: "candle-1"}})
	if got := l.Of(Giving); len(got) != 1 || got[0].ID != "discharge" {
		t.Errorf("%d in the group", len(got))
	}
	if got := l.In("neon"); len(got) != 1 || len(l.Shown("refraction")) != 1 || len(l.Shown("size")) != 0 {
		t.Errorf("%d in the mechanism", len(got))
	}
	if l.Figures.One("candle-1") == nil {
		t.Error("a figure is lost")
	}
	names := map[string]bool{}
	for g := range Groups {
		names[g.String()] = true
	}
	if len(names) != int(Groups) || Groups != 7 {
		t.Errorf("%d names of %d groups", len(names), Groups)
	}
}
