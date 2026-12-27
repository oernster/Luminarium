package laboratory

import (
	"math"
	"testing"
)

// FR-092: the light behind one slit and two, against the figures of the research; straight ahead is
// exactly 1.
func TestTheLightBehindASlit(t *testing.T) {
	t.Parallel()
	one := Slits{Width: 1e-4, Wavelength: 500e-9}
	two := one
	two.Apart = 2.5e-4
	if one.Share(0) != 1 || two.Share(0) != 1 {
		t.Errorf("straight ahead is %v and %v", one.Share(0), two.Share(0))
	}
	for _, c := range []struct {
		at              Degrees
		single, coupled float64
	}{
		{0.14323959799088459923, 0.40528473456935108578, 0.20264236728467554289},
		{0.40975330114666502644, 0.047190449225811277947, 0.0026218696024718466659},
		{0.12689492034117898195, 0.5, 0.44523896455090684555},
	} {
		close(t, "one slit", one.Share(c.at), c.single)
		close(t, "two slits", two.Share(c.at), c.coupled)
	}
	close(t, "the first dark place", one.Dark(), 0.28648009124091369176)
	close(t, "that of two", two.Dark(), math.Asin(0.001)*180/math.Pi)
	if dark := two.Share(two.Dark()) + one.Share(one.SlitDark()); dark > 1e-20 {
		t.Errorf("a dark place has %g", dark)
	}
	close(t, "between the bright lines", two.Between(), math.Asin(0.002)*180/math.Pi)
	at, share := one.Beside()
	close(t, "the line beside", at, 0.40975330114666502644)
	close(t, "how bright it is", share, 0.047190449225811277947)
	close(t, "how far the screen is", one.Far(), 0.02)
}

// FR-090: a grating sends each wavelength its own way, in as many orders as there is room for.
func TestTheOrdersOfAGrating(t *testing.T) {
	t.Parallel()
	red := Orders(600, 650e-9)
	if len(red) != 2 {
		t.Fatalf("%d orders", len(red))
	}
	close(t, "the first", red[0], math.Asin(0.39)*180/math.Pi)
	close(t, "the second", red[1], math.Asin(0.78)*180/math.Pi)
	if n := len(Orders(3000, 500e-9)); n != 0 {
		t.Errorf("lines closer than the wavelength send %d", n)
	}
}

// FR-093: a quarter of polarised light passes at 60 degrees, an eighth of the other; none at 90.
func TestThePolarisers(t *testing.T) {
	t.Parallel()
	for at, want := range map[Degrees]float64{0: 1, 10: 0.96984631039295419203, 30: 0.75, 60: 0.25, 80: 0.030153689607045807973, 90: 0, 120: 0.25, 180: 1} {
		close(t, "polarised light", Passes(at), want)
		close(t, "the other", PassesBoth(at), want/2)
	}
}

// FR-094, FR-095: what a fibre keeps in, against the figures of the research; none where the core's
// index is not above the cladding's.
func TestAFibre(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		Fibre
		na, widest, wall float64
	}{
		{Fibre{1.48, 1.46, 1}, 0.24248711305964282109, 14.033378410321711912, 80.569992092103569651},
		{Fibre{1.48, 1.46, 1.333}, 0.24248711305964282109, 10.481079051842864528, 80.569992092103569651},
		{Fibre{1.5, 1, 1}, 1.1180339887498948482, 90, 41.810314895778598066},
		{Fibre{1.45, 1.445, 1}, 0.12031209415515964661, 6.9101147552274621286, 85.240476148762470597},
	} {
		na, _ := c.Aperture()
		widest, _ := c.Widest()
		close(t, "the aperture", na, c.na)
		close(t, "the widest angle", widest, c.widest)
		wall, inside := c.Wall(widest)
		critical, _ := wall.Critical()
		close(t, "the critical angle", critical, c.wall)
		if c.widest < 90 { // the ray at the edge meets the wall at the critical angle
			close(t, "where it meets the wall", wall.Angle, c.wall)
			close(t, "how it goes on inside", inside, 90-c.wall)
		}
	}
	for _, f := range []Fibre{{1.46, 1.46, 1}, {1.45, 1.46, 1}} {
		if _, ok := f.Widest(); ok {
			t.Errorf("%v keeps light in", f)
		}
	}
}

// FR-072, FR-092: two slits never overlap; a set past a limit does not hold.
func TestTheSettingsOfTheRays(t *testing.T) {
	t.Parallel()
	for width, least := range map[int]int{2: 10, 10: 10, 11: 15, 20: 20, 50: 50} {
		if got := ApartFrom(width).Least; got != least {
			t.Errorf("slits of %d are %d apart at least, not %d", width, got, least)
		}
	}
	if !FirstSlits.Holds() || !FirstPolariser.Holds() || !FirstFibre.Holds() {
		t.Error("a first setting does not hold")
	}
	if (SlitSet{20, 15, 500}).Holds() || (SlitSet{}).Holds() || (PolariserSet{}).Holds() || (PolariserSet{185, true}).Holds() || (FibreSet{1480, 1605, 1000}).Holds() {
		t.Error("a setting past its limit holds")
	}
}
