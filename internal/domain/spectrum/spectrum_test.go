package spectrum

import (
	"math"
	"testing"

	"luminarium/internal/domain/laboratory"
)

// FR-030, FR-031: the visible part is 2.08% of the axis from 1 pm to 1 km; a place and its
// wavelength lead to each other.
func TestTheAxis(t *testing.T) {
	t.Parallel()
	const near = 1e-12
	seen := Whole.Share(Seen.To) - Whole.Share(Seen.From)
	if math.Abs(seen-0.0208) > .00005 {
		t.Errorf("what is seen takes %v", seen)
	}
	for _, at := range []laboratory.Metres{Shortest, 500 * laboratory.Nanometre, 1, Longest} {
		if back := Whole.At(Whole.Share(at)); math.Abs(float64(back/at)-1) > near {
			t.Errorf("%v comes back as %v", at, back)
		}
	}
	if !Whole.Holds(1) || Seen.Holds(1) || Whole.Holds(2*Longest) || Whole.Share(Shortest) != 0 || Whole.Share(Longest) != 1 {
		t.Error("the ends of an axis")
	}
	if Wavelength.String() == Frequency.String() || Energy.String() == Frequency.String() {
		t.Error("two marks have one name")
	}
}

// FR-033, FR-034: each source keeps its own borders; a colour has a name only where it is seen.
func TestBordersAndColours(t *testing.T) {
	t.Parallel()
	l := New([]Band{{ID: "x-rays"}}, []Borders{
		{Name: "one", Of: []Border{{Band: "x-rays", Given: "a"}, {Band: "radio"}}}, {Name: "two"}, {Name: "three", Of: []Border{{Band: "x-rays", Given: "b"}}},
	}, []Hue{{"violet", "8000ff", 380, 435}, {"red", "ff0000", 435, 780}})
	if got := l.Of("x-rays"); len(got) != 2 || got[0].By.Name != "one" || got[1].Given != "b" {
		t.Errorf("%v", got)
	}
	for nm, want := range map[laboratory.Metres]string{380: "violet", 434.9: "violet", 435: "red", 780: "red"} {
		if h := l.Hue(nm * laboratory.Nanometre); h == nil || h.Name != want {
			t.Errorf("%v nm is %v", nm, h)
		}
	}
	if l.Hue(379*laboratory.Nanometre) != nil || l.Hue(1) != nil {
		t.Error("a colour that nobody sees")
	}
	if l.One("x-rays") == nil {
		t.Error("a band is lost")
	}
}
