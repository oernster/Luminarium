package kinds

import "testing"

// FR-020, FR-021, FR-027: a light source and a display are two branches; a kind is found by its
// family, what it works by, the principle behind it and the laser it is.
func TestTheKinds(t *testing.T) {
	t.Parallel()
	l := New(
		[]Family{{ID: "discharge"}, {ID: "laser"}, {ID: "tubes", Branch: Displays, Way: Emits}, {ID: "crystal", Branch: Displays, Way: LetsThrough}},
		[]Kind{
			{ID: "neon", Family: "discharge", Mechanisms: []string{"neon"}, Principles: []string{"discharge"}}, {ID: "ruby-laser", Family: "laser", Lasers: []string{"ruby"}},
			{ID: "nixie", Family: "tubes", Mechanisms: []string{"nixie"}, Principles: []string{"discharge"}}, {ID: "lost", Family: "none"},
		},
	)
	if f := l.FamiliesOf(Displays); len(f) != 2 || f[0].ID != "tubes" {
		t.Errorf("%d families of displays", len(f))
	}
	if f := l.InWay(LetsThrough); len(f) != 1 || f[0].ID != "crystal" {
		t.Errorf("%d families let light through", len(f))
	}
	if got := l.Of("tubes"); len(got) != 1 || got[0].ID != "nixie" {
		t.Errorf("%d kinds of tube", len(got))
	}
	if got := l.In(Displays); len(got) != 1 || l.BranchOf("nixie") != Displays || l.BranchOf("neon") != Sources || l.BranchOf("lost") != Sources || l.BranchOf("") != Sources {
		t.Errorf("%d displays", len(got))
	}
	if got := l.WorkingBy("nixie"); len(got) != 1 || len(l.Behind("discharge")) != 2 {
		t.Errorf("%d kinds by one mechanism", len(got))
	}
	if k := l.Laser("ruby"); k == nil || k.ID != "ruby-laser" || l.Laser("neon") != nil {
		t.Error("the wrong kind is a ruby laser")
	}
	if None.String() != "" || Emits.String() == LetsThrough.String() || SendsBack.String() == Throws.String() {
		t.Error("two ways have one heading")
	}
}

// A photograph's key tells what it is of from an object, whose key is its ID.
func TestTheKeyOfAPhotograph(t *testing.T) {
	t.Parallel()
	if got := (&Kind{ID: "a"}).Photograph(); got != "kind-a" {
		t.Errorf("%q", got)
	}
}
