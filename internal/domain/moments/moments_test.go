package moments

import "testing"

// FR-046, FR-048, FR-049, FR-052: a moment is found by its kind, its people and the stories it is
// in; one of two parts of the world stands in both.
func TestTheMoments(t *testing.T) {
	t.Parallel()
	l := New([]Moment{{ID: "maser", Kinds: []string{"ammonia-maser"}, People: []string{"townes"}}, {ID: "laser", People: []string{"maiman"}}}, []Story{{ID: "maser-and-laser", Moments: []string{"maser", "laser"}}, {ID: "displays"}})
	if got := l.Of("ammonia-maser"); len(got) != 1 || got[0].ID != "maser" {
		t.Errorf("%d of a kind", len(got))
	}
	if got := l.With("maiman"); len(got) != 1 || got[0].ID != "laser" {
		t.Errorf("%d of a person", len(got))
	}
	if got := (&Moment{Region: "Europe and North America"}).Parts(); len(got) != 2 || got[0] != Regions[0] || got[1] != Regions[3] {
		t.Errorf("it stands in %v", got)
	}
	if got := l.Told("laser"); len(got) != 1 || got[0].ID != "maser-and-laser" {
		t.Errorf("%d stories", len(got))
	}
}
