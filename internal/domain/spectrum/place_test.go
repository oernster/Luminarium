package spectrum

import (
	"math"
	"testing"

	"luminarium/internal/domain/laboratory"
)

// near says that two numbers agree to all but the last digits a machine holds.
func near(a, b float64) bool { return math.Abs(a/b-1) < 1e-9 }

// FR-030, FR-031: a place is on the axis whatever is asked for; a step goes to the next one of two
// digits and stays at an end.
func TestPlacesAlongTheAxis(t *testing.T) {
	t.Parallel()
	const nm Place = 1e6
	if !near(float64(FirstPlace.Metres()), 550e-9) || !FirstPlace.Holds() || Place(0).Holds() || Place(2e18).Holds() {
		t.Error("the first place or the ends of the axis")
	}
	for _, c := range []struct {
		from Place
		way  int
		want Place
	}{
		{550 * nm, 1, 560 * nm}, {550 * nm, -1, 540 * nm}, {553 * nm, 1, 560 * nm}, {553 * nm, -1, 550 * nm}, {99 * nm, 1, 100 * nm}, {100 * nm, -1, 99 * nm}, {100 * nm, 1, 110 * nm},
		{shortestPlace, -1, shortestPlace}, {longestPlace, 1, longestPlace}, {longestPlace, -1, 99e16},
	} {
		if got := c.from.Step(c.way); got != c.want {
			t.Errorf("from %d by %d is %d, not %d", c.from, c.way, got, c.want)
		}
	}
	for _, c := range []struct {
		at     laboratory.Metres
		digits int
		want   Place
	}{{553.4e-9, 3, 553 * nm}, {553.4e-9, StepDigits, 550 * nm}, {999.6e-9, 3, 1000 * nm}, {1e-13, StepDigits, shortestPlace}, {1e4, StepDigits, longestPlace}} {
		if got := PlaceNear(c.at, c.digits); got != c.want {
			t.Errorf("near %v is %d, not %d", c.at, got, c.want)
		}
	}
}

// FR-031: marked in frequency or in energy the numbers grow the other way than in wavelength; each
// mark stands at the wavelength it is of.
func TestTheMarksOfTheAxis(t *testing.T) {
	t.Parallel()
	for m, want := range map[Marked]struct {
		many, large int
		rises       bool
	}{Wavelength: {16, 6, true}, Frequency: {15, 5, false}, Energy: {15, 5, false}} {
		all, large := Whole.Ticks(m), 0
		for i, tick := range all {
			if !near(m.Of(tick.At), tick.Value) || Whole.Share(tick.At) < -1e-9 || Whole.Share(tick.At) > 1+1e-9 {
				t.Errorf("%s: %v at %v", m, tick.Value, tick.At)
			}
			if i > 0 && (tick.At > all[i-1].At) != want.rises {
				t.Errorf("%s: the numbers grow the wrong way", m)
			}
			if tick.Large {
				large++
			}
		}
		if len(all) != want.many || large != want.large {
			t.Errorf("%s: %d marks, %d large", m, len(all), large)
		}
	}
	if Wavelength.Unit() != "m" || Frequency.Unit() != "Hz" || Energy.Unit() != "eV" {
		t.Error("a unit")
	}
}

// FR-033: the chart of a band holds every end a source gives; it shows how far they differ and no
// stretch where only one source gives an end.
func TestHowFarTheSourcesDiffer(t *testing.T) {
	t.Parallel()
	of := []Called{{Border: Border{Axis: Axis{1e-11, 1e-8}}}, {Border: Border{Axis: Axis{3e-11, 3e-9}}}, {Border: Border{Axis: Axis{From: 1e-12}}}}
	if a := Around(of); !near(float64(a.From), 1e-12) || !near(float64(a.To), 1e-8) {
		t.Errorf("round them is %v", a)
	}
	begin, end := Differ(of)
	if (begin != Axis{1e-12, 3e-11}) || (end != Axis{3e-9, 1e-8}) {
		t.Errorf("they differ from %v to %v", begin, end)
	}
	if begin, end := Differ(of[2:]); begin.From != begin.To || end != (Axis{}) {
		t.Errorf("one source differs from itself: %v, %v", begin, end)
	}
}
